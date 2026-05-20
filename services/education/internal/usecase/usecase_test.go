package usecase_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/aitu-superapp/aitu-superapp/services/education/internal/domain"
	"github.com/aitu-superapp/aitu-superapp/services/education/internal/usecase"
)

// ---- Tiny hand-rolled mocks (avoids requiring mockery for tests to run) ----

type mockRepo struct {
	grades              []domain.Grade
	gradesErr           error
	insertAttID         string
	present, total      int64
	insertAttErr        error
	enrollmentID        string
	seatsLeft           int32
	enrollErr           error
	exams               []domain.Exam
}

func (m *mockRepo) GradesByStudent(_ context.Context, _ string) ([]domain.Grade, error) {
	return m.grades, m.gradesErr
}
func (m *mockRepo) InsertAttendance(_ context.Context, _ domain.AttendanceRecord) (string, int64, int64, error) {
	return m.insertAttID, m.present, m.total, m.insertAttErr
}
func (m *mockRepo) EnrollStudent(_ context.Context, _, _ string) (string, int32, error) {
	return m.enrollmentID, m.seatsLeft, m.enrollErr
}
func (m *mockRepo) ExamScheduleForStudent(_ context.Context, _ string) ([]domain.Exam, error) {
	return m.exams, nil
}

type mockCache struct {
	get   func() ([]domain.Grade, bool)
	set   []domain.Grade
	inval bool
}

func (m *mockCache) GetGrades(_ context.Context, _ string) ([]domain.Grade, bool, error) {
	if m.get != nil {
		g, ok := m.get()
		return g, ok, nil
	}
	return nil, false, nil
}
func (m *mockCache) SetGrades(_ context.Context, _ string, items []domain.Grade) error {
	m.set = items
	return nil
}
func (m *mockCache) InvalidateGrades(_ context.Context, _ string) error {
	m.inval = true
	return nil
}

type mockPub struct {
	att   *domain.AttendanceMarkedEvent
	grade *domain.GradePostedEvent
}

func (m *mockPub) PublishAttendanceMarked(_ context.Context, e domain.AttendanceMarkedEvent) error {
	m.att = &e
	return nil
}
func (m *mockPub) PublishGradePosted(_ context.Context, e domain.GradePostedEvent) error {
	m.grade = &e
	return nil
}

// ---- Tests ----

func TestGetStudentGPA(t *testing.T) {
	t.Run("empty id", func(t *testing.T) {
		uc := usecase.New(&mockRepo{}, nil, nil)
		_, err := uc.GetStudentGPA(context.Background(), "")
		assert.Error(t, err)
	})

	t.Run("aggregates", func(t *testing.T) {
		repo := &mockRepo{grades: []domain.Grade{
			{Credits: 3, Grade: 92}, // 3.67 * 3 = 11.01
			{Credits: 4, Grade: 80}, // 3.0  * 4 = 12.00
		}}
		uc := usecase.New(repo, nil, nil)
		got, err := uc.GetStudentGPA(context.Background(), "s1")
		require.NoError(t, err)
		assert.Equal(t, int32(7), got.TotalCredits)
		assert.InDelta(t, 3.29, got.GPA, 0.01)
	})

	t.Run("cache hit", func(t *testing.T) {
		cached := []domain.Grade{{Credits: 3, Grade: 95}}
		uc := usecase.New(&mockRepo{gradesErr: errors.New("should not be called")},
			&mockCache{get: func() ([]domain.Grade, bool) { return cached, true }},
			nil,
		)
		got, err := uc.GetStudentGPA(context.Background(), "s1")
		require.NoError(t, err)
		assert.Equal(t, 4.0, got.GPA)
	})
}

func TestSubmitAttendance(t *testing.T) {
	t.Run("publishes event", func(t *testing.T) {
		repo := &mockRepo{insertAttID: "a-1", present: 7, total: 10}
		pub := &mockPub{}
		uc := usecase.New(repo, nil, pub)
		res, err := uc.SubmitAttendance(context.Background(), domain.AttendanceRecord{
			StudentID: "s", ScheduleID: "sc", Status: "PRESENT",
		})
		require.NoError(t, err)
		assert.Equal(t, "a-1", res.AttendanceID)
		assert.InDelta(t, 0.7, res.Rate, 0.001)
		require.NotNil(t, pub.att)
		assert.Equal(t, "s", pub.att.StudentID)
	})

	t.Run("missing ids", func(t *testing.T) {
		uc := usecase.New(&mockRepo{}, nil, nil)
		_, err := uc.SubmitAttendance(context.Background(), domain.AttendanceRecord{})
		assert.Error(t, err)
	})
}

func TestEnrollToCourse(t *testing.T) {
	t.Run("invalidates cache", func(t *testing.T) {
		repo := &mockRepo{enrollmentID: "e1", seatsLeft: 2}
		cache := &mockCache{}
		uc := usecase.New(repo, cache, nil)
		_, err := uc.EnrollToCourse(context.Background(), "s1", "c1")
		require.NoError(t, err)
		assert.True(t, cache.inval)
	})

	t.Run("repository error propagates", func(t *testing.T) {
		repo := &mockRepo{enrollErr: domain.ErrCourseFull}
		uc := usecase.New(repo, nil, nil)
		_, err := uc.EnrollToCourse(context.Background(), "s", "c")
		assert.ErrorIs(t, err, domain.ErrCourseFull)
	})
}

func TestGetExamSchedule(t *testing.T) {
	repo := &mockRepo{exams: []domain.Exam{{ID: "1", SubjectName: "Math"}}}
	uc := usecase.New(repo, nil, nil)
	got, err := uc.GetExamSchedule(context.Background(), "s")
	require.NoError(t, err)
	assert.Len(t, got, 1)
}
