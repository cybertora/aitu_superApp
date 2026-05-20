// Package grpc converts protobuf DTOs to domain entities and delegates to
// the use-case layer. It contains no business logic.
package grpc

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/aitu-superapp/aitu-superapp/proto/gen/education/v1"
	"github.com/aitu-superapp/aitu-superapp/services/education/internal/domain"
	"github.com/aitu-superapp/aitu-superapp/services/education/internal/usecase"
)

// Handler is the gRPC server.
type Handler struct {
	uc *usecase.Education
}

// New wires the handler.
func New(uc *usecase.Education) *Handler { return &Handler{uc: uc} }

// ----- GetStudentGPA -----

func (h *Handler) GetStudentGPA(ctx context.Context, req *pb.GetStudentGPARequest) (*pb.GetStudentGPAResponse, error) {
	if req.StudentID == "" {
		return nil, status.Error(codes.InvalidArgument, "student_id required")
	}
	res, err := h.uc.GetStudentGPA(ctx, req.StudentID)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	items := make([]pb.GpaBreakdownItem, 0, len(res.Items))
	for _, g := range res.Items {
		items = append(items, pb.GpaBreakdownItem{
			SubjectID: g.SubjectID, SubjectName: g.SubjectName,
			Credits: g.Credits, Grade: g.Grade,
		})
	}
	return &pb.GetStudentGPAResponse{
		GPA: res.GPA, TotalCredits: res.TotalCredits, Breakdown: items,
	}, nil
}

// ----- SubmitAttendance -----

func (h *Handler) SubmitAttendance(ctx context.Context, req *pb.SubmitAttendanceRequest) (*pb.SubmitAttendanceResponse, error) {
	res, err := h.uc.SubmitAttendance(ctx, domain.AttendanceRecord{
		StudentID:  req.StudentID,
		ScheduleID: req.ScheduleID,
		Status:     req.Status.String(),
	})
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &pb.SubmitAttendanceResponse{AttendanceID: res.AttendanceID, CurrentRate: res.Rate}, nil
}

// ----- EnrollToCourse -----

func (h *Handler) EnrollToCourse(ctx context.Context, req *pb.EnrollToCourseRequest) (*pb.EnrollToCourseResponse, error) {
	res, err := h.uc.EnrollToCourse(ctx, req.StudentID, req.CourseID)
	if err != nil {
		switch err {
		case domain.ErrCourseFull:
			return nil, status.Error(codes.ResourceExhausted, "course full")
		case domain.ErrAlreadyEnrolled:
			return nil, status.Error(codes.AlreadyExists, "already enrolled")
		case domain.ErrNotFound:
			return nil, status.Error(codes.NotFound, "course not found")
		default:
			return nil, status.Error(codes.Internal, err.Error())
		}
	}
	return &pb.EnrollToCourseResponse{EnrollmentID: res.EnrollmentID, SeatsLeft: res.SeatsLeft}, nil
}

// ----- GetExamSchedule -----

func (h *Handler) GetExamSchedule(ctx context.Context, req *pb.GetExamScheduleRequest) (*pb.GetExamScheduleResponse, error) {
	exams, err := h.uc.GetExamSchedule(ctx, req.StudentID)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	out := make([]pb.ExamItem, 0, len(exams))
	for _, e := range exams {
		out = append(out, pb.ExamItem{
			ID: e.ID, SubjectName: e.SubjectName,
			ExamAt: e.ExamAt, Room: e.Room, Examiner: e.Examiner,
		})
	}
	return &pb.GetExamScheduleResponse{Items: out}, nil
}
