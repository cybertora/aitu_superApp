// Package postgres implements domain.Repository on top of pgx/v5.
//
// All multi-row writes use pgx.Tx with `defer tx.Rollback`. The hot path
// (EnrollStudent) uses SELECT ... FOR UPDATE to avoid race conditions on
// the course capacity counter.
package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/aitu-superapp/aitu-superapp/services/education/internal/domain"
)

// Repo is the Postgres-backed implementation.
type Repo struct {
	pool *pgxpool.Pool
}

// New wires the repo.
func New(p *pgxpool.Pool) *Repo { return &Repo{pool: p} }

// ----- GradesByStudent -----

func (r *Repo) GradesByStudent(ctx context.Context, studentID string) ([]domain.Grade, error) {
	const q = `
SELECT g.id, g.subject_id, s.name, s.credits, g.grade, g.letter, g.created_at
FROM grades g
JOIN subjects s ON s.id = g.subject_id
WHERE g.student_id = $1
ORDER BY g.created_at DESC`
	rows, err := r.pool.Query(ctx, q, studentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []domain.Grade
	for rows.Next() {
		var g domain.Grade
		g.StudentID = studentID
		if err := rows.Scan(&g.ID, &g.SubjectID, &g.SubjectName, &g.Credits, &g.Grade, &g.Letter, &g.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, g)
	}
	return out, rows.Err()
}

// ----- InsertAttendance (in a transaction) -----

func (r *Repo) InsertAttendance(ctx context.Context, rec domain.AttendanceRecord) (string, int64, int64, error) {
	tx, err := r.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
	if err != nil {
		return "", 0, 0, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var id string
	if err := tx.QueryRow(ctx,
		`INSERT INTO attendance (student_id, schedule_id, status) VALUES ($1,$2,$3) RETURNING id`,
		rec.StudentID, rec.ScheduleID, rec.Status,
	).Scan(&id); err != nil {
		return "", 0, 0, err
	}

	var present, total int64
	if err := tx.QueryRow(ctx,
		`SELECT COUNT(*) FILTER (WHERE status='PRESENT'), COUNT(*) FROM attendance WHERE student_id=$1`,
		rec.StudentID,
	).Scan(&present, &total); err != nil {
		return "", 0, 0, err
	}

	if err := tx.Commit(ctx); err != nil {
		return "", 0, 0, err
	}
	return id, present, total, nil
}

// ----- EnrollStudent (SELECT FOR UPDATE) -----

func (r *Repo) EnrollStudent(ctx context.Context, courseID, studentID string) (string, int32, error) {
	tx, err := r.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
	if err != nil {
		return "", 0, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	// 1) Lock the course row.
	var capacity, enrolled int32
	err = tx.QueryRow(ctx,
		`SELECT capacity, enrolled FROM courses WHERE id=$1 FOR UPDATE`,
		courseID,
	).Scan(&capacity, &enrolled)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", 0, domain.ErrNotFound
	}
	if err != nil {
		return "", 0, fmt.Errorf("lock course: %w", err)
	}
	if enrolled >= capacity {
		return "", 0, domain.ErrCourseFull
	}

	// 2) Insert enrollment.
	var enrollmentID string
	err = tx.QueryRow(ctx,
		`INSERT INTO course_enrollments (course_id, student_id) VALUES ($1,$2)
		 ON CONFLICT (course_id, student_id) DO NOTHING RETURNING id`,
		courseID, studentID,
	).Scan(&enrollmentID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", 0, domain.ErrAlreadyEnrolled
	}
	if err != nil {
		return "", 0, fmt.Errorf("insert enrollment: %w", err)
	}

	// 3) Bump counter.
	if _, err := tx.Exec(ctx,
		`UPDATE courses SET enrolled = enrolled + 1, updated_at = NOW() WHERE id=$1`,
		courseID,
	); err != nil {
		return "", 0, fmt.Errorf("update course: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return "", 0, fmt.Errorf("commit: %w", err)
	}
	return enrollmentID, capacity - enrolled - 1, nil
}

// ----- Exam schedule -----

func (r *Repo) ExamScheduleForStudent(ctx context.Context, studentID string) ([]domain.Exam, error) {
	const q = `
SELECT es.id, s.name, es.exam_at, es.room, es.examiner
FROM exam_schedule es
JOIN subjects s ON s.id = es.subject_id
WHERE EXISTS (
    SELECT 1 FROM course_enrollments ce
    JOIN courses c ON c.id = ce.course_id
    WHERE ce.student_id = $1 AND c.subject_id = es.subject_id
)
ORDER BY es.exam_at`

	rows, err := r.pool.Query(ctx, q, studentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []domain.Exam
	for rows.Next() {
		var e domain.Exam
		if err := rows.Scan(&e.ID, &e.SubjectName, &e.ExamAt, &e.Room, &e.Examiner); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}
