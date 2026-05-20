# Admin & Finance + Auth Service

Internal-only **gRPC** microservice that owns the `users`, finance, document
requests, dormitory, laundry, library and support-ticket tables, plus the
**entire authentication subsystem** (registration / email verification /
login / refresh / logout / me).

## RPCs

| Method | Notes |
|---|---|
| `InitiatePayment(user_id, amount, purpose)` | Creates pending tx, publishes `fin.payment.success` |
| `RequestCertificate(student_id, type)` | Persists document_request |
| `UpdateStudentProfile(user_id, ...)` | Updates non-critical fields |
| `GetAccountBalance(user_id)` | Reads finance_accounts (auto-creates if missing) |
| `Register(email, password, full_name)` | Validates AITU email, sends 6-digit code via SMTP |
| `VerifyEmail(email, code)` | Activates account |
| `Login(email, password)` | Returns access + refresh tokens |
| `Refresh(refresh_token)` | Token rotation, old jti is revoked |
| `Logout(user_id, jti)` | Deletes refresh-jti binding |
| `Me(user_id)` | Returns User |

## NATS

| Subject | Direction | Effect |
|---|---|---|
| `fin.payment.success`     | publish   | Used by Community to unlock paid events |
| `edu.attendance.marked`   | subscribe | Sends warning email if rate < 70% |
| `edu.grade.posted`        | subscribe | Emails "new grade posted" |
| `comm.feedback.new`       | subscribe | Inserts row in `support_tickets` |

## DB

`admin_db` (Postgres). 10 tables, all with UUID PKs + created_at/updated_at.

## Redis keys

| Key | TTL | Purpose |
|---|---|---|
| `auth:verify:{email}` | 10 min | 6-digit code |
| `auth:refresh:{user_id}:{jti}` | 7 days | Active refresh token |
