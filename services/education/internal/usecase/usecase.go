// Package usecase contains the business logic for the Education service.
// It depends only on /domain interfaces — no infrastructure imports.
package usecase

import (
	"context"
	"errors"
	"fmt"

	"github.com/aitu-superapp/aitu-superapp/services/education/internal/domain"
)

// Education orchestrates use cases. All dependencies are injected.
type Education struct {
	repo      domain.Repository
	cache     domain.Cache
	publisher domain.Publisher
}

// New constructs the Education usecase.
func New(repo domain.Repository, cache domain.Cache, pub domain.Publisher) *Education {
	return &Education{repo: repo, cache: cache, publisher: pub}
}

// ============================================================
// GPA
// ============================================================

// GPAResult is the GPA aggregate returned to the gRPC layer.
type GPAResult struct {
	GPA          float64
	TotalCredits int32
	Items        []domain.Grade
}

// GetStudentGPA computes a credit-weighted GPA on the 4.0 US scale
// (mapped from the 100-point grade stored in the DB).
func (u *Education) GetStudentGPA(ctx context.Context, studentID string) (*GPAResult, error) {
	if studentID == "" {
		return nil, errors.New("usecase: empty student id")
	}

	// Try cache first.
	if u.cache != nil {
		if items, ok, _ := u.cache.GetGrades(ctx, studentID); ok {
			return aggregate(items), nil
		}
	}

	items, err := u.repo.GradesByStudent(ctx, studentID)
	if err != nil {
		return nil, fmt.Errorf("usecase: load grades: %w", err)
	}
	if u.cache != nil {
		_ = u.cache.SetGrades(ctx, studentID, items)
	}
	return aggregate(items), nil
}

func aggregate(items []domain.Grade) *GPAResult {
	if len(items) == 0 {
		return &GPAResult{GPA: 0, TotalCredits: 0, Items: items}
	}
	var weightedSum float64
	var creditSum int32
	for _, g := range items {
		gpa4 := to4Scale(g.Grade)
		weightedSum += gpa4 * float64(g.Credits)
		creditSum += g.Credits
	}
	gpa := 0.0
	if creditSum > 0 {
		gpa = weightedSum / float64(creditSum)
	}
	return &GPAResult{GPA: round2(gpa), TotalCredits: creditSum, Items: items}
}

// to4Scale converts a 0..100 grade to a 0..4 GPA value using the AITU table.
func to4Scale(g float64) float64 {
	switch {
	case g >= 95:
		return 4.0
	case g >= 90:
		return 3.67
	case g >= 85:
		return 3.33
	case g >= 80:
		return 3.0
	case g >= 75:
		return 2.67
	case g >= 70:
		return 2.33
	case g >= 65:
		return 2.0
	case g >= 60:
		return 1.67
	case g >= 55:
		return 1.33
	case g >= 50:
		return 1.0
	default:
		return 0.0
	}
}

func round2(f float64) float64 {
	return float64(int64(f*100+0.5)) / 100
}

// ============================================================
// Attendance
// ============================================================

// AttendanceResult is what's returned to the gRPC layer.
type AttendanceResult struct {
	AttendanceID string
	Rate         float64 // 0..1
}

// SubmitAttendance writes the row, recomputes the rate and publishes the
// edu.attendance.marked event.
func (u *Education) SubmitAttendance(ctx context.Context, rec domain.AttendanceRecord) (*AttendanceResult, error) {
	if rec.StudentID == "" || rec.ScheduleID == "" {
		return nil, errors.New("usecase: missing identifiers")
	}
	if rec.Status == "" {
		rec.Status = "PRESENT"
	}

	id, present, total, err := u.repo.InsertAttendance(ctx, rec)
	if err != nil {
		return nil, fmt.Errorf("usecase: insert attendance: %w", err)
	}

	rate := 0.0
	if total > 0 {
		rate = float64(present) / float64(total)
	}

	if u.publisher != nil {
		_ = u.publisher.PublishAttendanceMarked(ctx, domain.AttendanceMarkedEvent{
			StudentID:  rec.StudentID,
			ScheduleID: rec.ScheduleID,
			Status:     rec.Status,
			Rate:       rate,
		})
	}

	return &AttendanceResult{AttendanceID: id, Rate: rate}, nil
}

// ============================================================
// Enrollment
// ============================================================

// EnrollResult is returned to gRPC.
type EnrollResult struct {
	EnrollmentID string
	SeatsLeft    int32
}

// EnrollToCourse delegates the locking transaction to the repository,
// invalidates the student's GPA cache and returns the new seat count.
func (u *Education) EnrollToCourse(ctx context.Context, studentID, courseID string) (*EnrollResult, error) {
	if studentID == "" || courseID == "" {
		return nil, errors.New("usecase: missing identifiers")
	}
	id, left, err := u.repo.EnrollStudent(ctx, courseID, studentID)
	if err != nil {
		return nil, err
	}
	if u.cache != nil {
		_ = u.cache.InvalidateGrades(ctx, studentID)
	}
	return &EnrollResult{EnrollmentID: id, SeatsLeft: left}, nil
}

// ============================================================
// Exam schedule
// ============================================================

// GetExamSchedule returns upcoming exams for the student.
func (u *Education) GetExamSchedule(ctx context.Context, studentID string) ([]domain.Exam, error) {
	if studentID == "" {
		return nil, errors.New("usecase: empty student id")
	}
	return u.repo.ExamScheduleForStudent(ctx, studentID)
}
