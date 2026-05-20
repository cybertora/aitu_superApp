// Package educationv1 contains generated stubs for the Education gRPC service.
package educationv1

import (
	"context"
	"time"

	"google.golang.org/grpc"
)

// AttendanceStatus mirrors education.v1.AttendanceStatus.
type AttendanceStatus int32

const (
	AttendanceStatusUnspecified AttendanceStatus = 0
	AttendanceStatusPresent     AttendanceStatus = 1
	AttendanceStatusAbsent      AttendanceStatus = 2
	AttendanceStatusLate        AttendanceStatus = 3
	AttendanceStatusExcused     AttendanceStatus = 4
)

func (s AttendanceStatus) String() string {
	switch s {
	case AttendanceStatusPresent:
		return "PRESENT"
	case AttendanceStatusAbsent:
		return "ABSENT"
	case AttendanceStatusLate:
		return "LATE"
	case AttendanceStatusExcused:
		return "EXCUSED"
	}
	return "UNSPECIFIED"
}

// ---- GPA ----
type GetStudentGPARequest struct {
	StudentID string `json:"student_id"`
}

type GpaBreakdownItem struct {
	SubjectID   string  `json:"subject_id"`
	SubjectName string  `json:"subject_name"`
	Credits     int32   `json:"credits"`
	Grade       float64 `json:"grade"`
}

type GetStudentGPAResponse struct {
	GPA          float64            `json:"gpa"`
	TotalCredits int32              `json:"total_credits"`
	Breakdown    []GpaBreakdownItem `json:"breakdown"`
}

// ---- Attendance ----
type SubmitAttendanceRequest struct {
	StudentID  string           `json:"student_id"`
	ScheduleID string           `json:"schedule_id"`
	Status     AttendanceStatus `json:"status"`
}

type SubmitAttendanceResponse struct {
	AttendanceID string  `json:"attendance_id"`
	CurrentRate  float64 `json:"current_rate"`
}

// ---- Enroll ----
type EnrollToCourseRequest struct {
	StudentID string `json:"student_id"`
	CourseID  string `json:"course_id"`
}
type EnrollToCourseResponse struct {
	EnrollmentID string `json:"enrollment_id"`
	SeatsLeft    int32  `json:"seats_left"`
}

// ---- Exam ----
type ExamItem struct {
	ID          string    `json:"id"`
	SubjectName string    `json:"subject_name"`
	ExamAt      time.Time `json:"exam_at"`
	Room        string    `json:"room"`
	Examiner    string    `json:"examiner"`
}

type GetExamScheduleRequest  struct{ StudentID string `json:"student_id"` }
type GetExamScheduleResponse struct{ Items []ExamItem `json:"items"` }

// ===================================================================
// gRPC server interface + registration
// ===================================================================

// EducationServiceServer is the server API for EducationService.
type EducationServiceServer interface {
	GetStudentGPA(context.Context, *GetStudentGPARequest) (*GetStudentGPAResponse, error)
	SubmitAttendance(context.Context, *SubmitAttendanceRequest) (*SubmitAttendanceResponse, error)
	EnrollToCourse(context.Context, *EnrollToCourseRequest) (*EnrollToCourseResponse, error)
	GetExamSchedule(context.Context, *GetExamScheduleRequest) (*GetExamScheduleResponse, error)
}

const ServiceName = "education.v1.EducationService"

// RegisterEducationServiceServer attaches the implementation to a gRPC server.
func RegisterEducationServiceServer(s *grpc.Server, impl EducationServiceServer) {
	s.RegisterService(&serviceDesc, impl)
}

var serviceDesc = grpc.ServiceDesc{
	ServiceName: ServiceName,
	HandlerType: (*EducationServiceServer)(nil),
	Methods: []grpc.MethodDesc{
		{MethodName: "GetStudentGPA",    Handler: _GetStudentGPA_Handler},
		{MethodName: "SubmitAttendance", Handler: _SubmitAttendance_Handler},
		{MethodName: "EnrollToCourse",   Handler: _EnrollToCourse_Handler},
		{MethodName: "GetExamSchedule",  Handler: _GetExamSchedule_Handler},
	},
	Streams:  []grpc.StreamDesc{},
	Metadata: "education/v1/education.proto",
}

func _GetStudentGPA_Handler(srv interface{}, ctx context.Context, dec func(any) error, ic grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(GetStudentGPARequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if ic == nil {
		return srv.(EducationServiceServer).GetStudentGPA(ctx, in)
	}
	info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/" + ServiceName + "/GetStudentGPA"}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(EducationServiceServer).GetStudentGPA(ctx, req.(*GetStudentGPARequest))
	}
	return ic(ctx, in, info, handler)
}

func _SubmitAttendance_Handler(srv interface{}, ctx context.Context, dec func(any) error, ic grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(SubmitAttendanceRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if ic == nil {
		return srv.(EducationServiceServer).SubmitAttendance(ctx, in)
	}
	info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/" + ServiceName + "/SubmitAttendance"}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(EducationServiceServer).SubmitAttendance(ctx, req.(*SubmitAttendanceRequest))
	}
	return ic(ctx, in, info, handler)
}

func _EnrollToCourse_Handler(srv interface{}, ctx context.Context, dec func(any) error, ic grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(EnrollToCourseRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if ic == nil {
		return srv.(EducationServiceServer).EnrollToCourse(ctx, in)
	}
	info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/" + ServiceName + "/EnrollToCourse"}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(EducationServiceServer).EnrollToCourse(ctx, req.(*EnrollToCourseRequest))
	}
	return ic(ctx, in, info, handler)
}

func _GetExamSchedule_Handler(srv interface{}, ctx context.Context, dec func(any) error, ic grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(GetExamScheduleRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if ic == nil {
		return srv.(EducationServiceServer).GetExamSchedule(ctx, in)
	}
	info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/" + ServiceName + "/GetExamSchedule"}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(EducationServiceServer).GetExamSchedule(ctx, req.(*GetExamScheduleRequest))
	}
	return ic(ctx, in, info, handler)
}

// ===================================================================
// gRPC client
// ===================================================================

// EducationServiceClient is the client API for EducationService.
type EducationServiceClient interface {
	GetStudentGPA(ctx context.Context, in *GetStudentGPARequest, opts ...grpc.CallOption) (*GetStudentGPAResponse, error)
	SubmitAttendance(ctx context.Context, in *SubmitAttendanceRequest, opts ...grpc.CallOption) (*SubmitAttendanceResponse, error)
	EnrollToCourse(ctx context.Context, in *EnrollToCourseRequest, opts ...grpc.CallOption) (*EnrollToCourseResponse, error)
	GetExamSchedule(ctx context.Context, in *GetExamScheduleRequest, opts ...grpc.CallOption) (*GetExamScheduleResponse, error)
}

type educationServiceClient struct{ cc grpc.ClientConnInterface }

// NewEducationServiceClient creates a new EducationServiceClient.
func NewEducationServiceClient(cc grpc.ClientConnInterface) EducationServiceClient {
	return &educationServiceClient{cc}
}

func (c *educationServiceClient) GetStudentGPA(ctx context.Context, in *GetStudentGPARequest, opts ...grpc.CallOption) (*GetStudentGPAResponse, error) {
	out := new(GetStudentGPAResponse)
	err := c.cc.Invoke(ctx, "/"+ServiceName+"/GetStudentGPA", in, out, opts...)
	return out, err
}
func (c *educationServiceClient) SubmitAttendance(ctx context.Context, in *SubmitAttendanceRequest, opts ...grpc.CallOption) (*SubmitAttendanceResponse, error) {
	out := new(SubmitAttendanceResponse)
	err := c.cc.Invoke(ctx, "/"+ServiceName+"/SubmitAttendance", in, out, opts...)
	return out, err
}
func (c *educationServiceClient) EnrollToCourse(ctx context.Context, in *EnrollToCourseRequest, opts ...grpc.CallOption) (*EnrollToCourseResponse, error) {
	out := new(EnrollToCourseResponse)
	err := c.cc.Invoke(ctx, "/"+ServiceName+"/EnrollToCourse", in, out, opts...)
	return out, err
}
func (c *educationServiceClient) GetExamSchedule(ctx context.Context, in *GetExamScheduleRequest, opts ...grpc.CallOption) (*GetExamScheduleResponse, error) {
	out := new(GetExamScheduleResponse)
	err := c.cc.Invoke(ctx, "/"+ServiceName+"/GetExamSchedule", in, out, opts...)
	return out, err
}
