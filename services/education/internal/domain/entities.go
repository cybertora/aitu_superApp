// Package domain holds pure entities + repository interfaces for the
// Education bounded context. It must NOT import pgx, redis, grpc or fiber.
package domain

import (
	"context"
	"errors"
	"time"
)

// ----- Entities -----

type Subject struct {
	ID      string
	Code    string
	Name    string
	Credits int32
}

type Grade struct {
	ID          string
	StudentID   string
	SubjectID   string
	SubjectName string
	Credits     int32
	Grade       float64
	Letter      string
	CreatedAt   time.Time
}

type AttendanceRecord struct {
	ID         string
	StudentID  string
	ScheduleID string
	Status     string
}

type Course struct {
	ID        string
	SubjectID string
	Semester  string
	Capacity  int32
	Enrolled  int32
}

type Exam struct {
	ID          string
	SubjectName string
	ExamAt      time.Time
	Room        string
	Examiner    string
}

// ----- Domain errors -----

var (
	ErrNotFound         = errors.New("not found")
	ErrCourseFull       = errors.New("course full")
	ErrAlreadyEnrolled  = errors.New("already enrolled")
)

// ----- Repository interface -----

// Repository is the persistence port — implemented by /repository/postgres.
type Repository interface {
	GradesByStudent(ctx context.Context, studentID string) ([]Grade, error)

	// InsertAttendance + returns total attendance counters for the student.
	InsertAttendance(ctx context.Context, rec AttendanceRecord) (id string, presentCount, totalCount int64, err error)

	// EnrollStudent is a single-transaction "lock the course → check capacity → insert enrollment → increment counter".
	EnrollStudent(ctx context.Context, courseID, studentID string) (enrollmentID string, seatsLeft int32, err error)

	ExamScheduleForStudent(ctx context.Context, studentID string) ([]Exam, error)
}

// Cache is the optional read-through layer.
type Cache interface {
	GetGrades(ctx context.Context, studentID string) ([]Grade, bool, error)
	SetGrades(ctx context.Context, studentID string, items []Grade) error
	InvalidateGrades(ctx context.Context, studentID string) error
}

// Publisher is the event publisher port (NATS in production, mock in tests).
type Publisher interface {
	PublishAttendanceMarked(ctx context.Context, evt AttendanceMarkedEvent) error
	PublishGradePosted(ctx context.Context, evt GradePostedEvent) error
}

// ----- Events -----

type AttendanceMarkedEvent struct {
	StudentID  string  `json:"student_id"`
	ScheduleID string  `json:"schedule_id"`
	Status     string  `json:"status"`
	Rate       float64 `json:"rate"`
}

type GradePostedEvent struct {
	StudentID   string  `json:"student_id"`
	SubjectName string  `json:"subject_name"`
	Grade       float64 `json:"grade"`
	Letter      string  `json:"letter"`
}
