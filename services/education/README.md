# Education Service

Internal-only **gRPC** microservice responsible for the academic side of AITU.

## RPCs

| Method | Purpose | Tx? |
|---|---|---|
| `GetStudentGPA(student_id)` | Returns weighted GPA + breakdown | — |
| `SubmitAttendance(student_id, schedule_id, status)` | Inserts row, recomputes rate | ✅ pgx Tx |
| `EnrollToCourse(student_id, course_id)` | Capacity-checked enrollment | ✅ `SELECT FOR UPDATE` |
| `GetExamSchedule(student_id)` | Exam dates for currently-enrolled subjects | — |

## NATS

| Subject | Direction | When |
|---|---|---|
| `edu.attendance.marked` | publish | After SubmitAttendance |
| `edu.grade.posted`      | publish | After a teacher posts a grade |

## DB

`education_db` (Postgres). See [migrations/](./migrations) for schema.

## Cache

`edu:grades:{student_id}` → JSON grade snapshot, TTL 1h, invalidated on enroll/drop.

## Local run

```bash
EDUCATION_DB_DSN=postgres://postgres:postgres@localhost:5433/education_db?sslmode=disable \
EDUCATION_REDIS_ADDR=localhost:6380 \
NATS_URL=nats://localhost:4222 \
GRPC_PORT=50051 \
go run ./cmd
```
