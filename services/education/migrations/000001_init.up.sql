-- ============================================================
-- Education service schema (v1)
-- ============================================================

CREATE EXTENSION IF NOT EXISTS pgcrypto;

-- Subjects taught at AITU.
CREATE TABLE subjects (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    code         VARCHAR(32) UNIQUE NOT NULL,
    name         TEXT NOT NULL,
    credits      INT NOT NULL CHECK (credits > 0),
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Teachers (replicated from Admin's users by email; minimal projection here).
CREATE TABLE teachers (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email        VARCHAR(255) UNIQUE NOT NULL,
    full_name    TEXT NOT NULL,
    department   TEXT NOT NULL DEFAULT '',
    office_hours TEXT NOT NULL DEFAULT '',
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Weekly class schedule.
CREATE TABLE schedule (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    subject_id   UUID NOT NULL REFERENCES subjects(id) ON DELETE CASCADE,
    teacher_id   UUID REFERENCES teachers(id) ON DELETE SET NULL,
    day_of_week  SMALLINT NOT NULL CHECK (day_of_week BETWEEN 1 AND 7),
    starts_at    TIME NOT NULL,
    ends_at      TIME NOT NULL,
    room         TEXT NOT NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_schedule_day ON schedule(day_of_week);

-- Courses (offered each semester with limited capacity).
CREATE TABLE courses (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    subject_id   UUID NOT NULL REFERENCES subjects(id),
    semester     VARCHAR(16) NOT NULL,
    capacity     INT NOT NULL,
    enrolled     INT NOT NULL DEFAULT 0,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Student enrollments.
CREATE TABLE course_enrollments (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    course_id    UUID NOT NULL REFERENCES courses(id) ON DELETE CASCADE,
    student_id   UUID NOT NULL,
    status       VARCHAR(16) NOT NULL DEFAULT 'active',
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (course_id, student_id)
);

-- Grades (per student × subject).
CREATE TABLE grades (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    student_id   UUID NOT NULL,
    subject_id   UUID NOT NULL REFERENCES subjects(id),
    grade        NUMERIC(4,2) NOT NULL CHECK (grade >= 0 AND grade <= 100),
    letter       VARCHAR(4) NOT NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_grades_student ON grades(student_id);

-- Attendance records.
CREATE TABLE attendance (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    student_id   UUID NOT NULL,
    schedule_id  UUID NOT NULL REFERENCES schedule(id),
    status       VARCHAR(16) NOT NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_attendance_student ON attendance(student_id);

-- Exam schedule.
CREATE TABLE exam_schedule (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    subject_id   UUID NOT NULL REFERENCES subjects(id),
    exam_at      TIMESTAMPTZ NOT NULL,
    room         TEXT NOT NULL,
    examiner     TEXT NOT NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_exam_schedule_date ON exam_schedule(exam_at);

-- Seed data so the UI has something to render out of the box.
INSERT INTO subjects(code,name,credits) VALUES
  ('CS101','Introduction to Programming',3),
  ('MATH201','Discrete Mathematics',4),
  ('SE301','Software Engineering',3),
  ('AI401','Artificial Intelligence',4);

INSERT INTO teachers(email,full_name,department,office_hours) VALUES
  ('a.smith@astanait.edu.kz','Alex Smith','Computer Science','Mon 14:00-16:00'),
  ('b.zhang@astanait.edu.kz','Bo Zhang','Mathematics','Tue 10:00-12:00');
