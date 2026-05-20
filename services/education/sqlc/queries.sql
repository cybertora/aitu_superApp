-- Education service — sqlc queries (regenerate with `make sqlc-gen`).

-- name: ListSubjects :many
SELECT id, code, name, credits FROM subjects ORDER BY code;

-- name: GetGradesByStudent :many
SELECT g.id, g.subject_id, s.name AS subject_name, s.credits, g.grade, g.letter, g.created_at
FROM grades g
JOIN subjects s ON s.id = g.subject_id
WHERE g.student_id = $1
ORDER BY g.created_at DESC;

-- name: InsertAttendance :one
INSERT INTO attendance (student_id, schedule_id, status)
VALUES ($1, $2, $3)
RETURNING id;

-- name: CountAttendanceByStudent :one
SELECT
  COUNT(*) FILTER (WHERE status = 'PRESENT') AS present,
  COUNT(*) AS total
FROM attendance WHERE student_id = $1;

-- name: GetCourseForUpdate :one
SELECT id, subject_id, semester, capacity, enrolled
FROM courses WHERE id = $1
FOR UPDATE;

-- name: IncrementCourseEnrolled :exec
UPDATE courses SET enrolled = enrolled + 1, updated_at = NOW() WHERE id = $1;

-- name: InsertCourseEnrollment :one
INSERT INTO course_enrollments (course_id, student_id) VALUES ($1, $2)
ON CONFLICT (course_id, student_id) DO NOTHING
RETURNING id;

-- name: GetExamScheduleForStudent :many
-- The student inherits all exams for the subjects they're currently enrolled in.
SELECT es.id, s.name, es.exam_at, es.room, es.examiner
FROM exam_schedule es
JOIN subjects s ON s.id = es.subject_id
WHERE EXISTS (
    SELECT 1 FROM course_enrollments ce
    JOIN courses c ON c.id = ce.course_id
    WHERE ce.student_id = $1 AND c.subject_id = es.subject_id
)
ORDER BY es.exam_at;
