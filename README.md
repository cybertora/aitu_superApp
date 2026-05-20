# AITU SuperApp

Production-grade microservices web application for **Astana IT University (AITU)** students, teachers and admins.

> **Team:** Rasul · Serik · Dinmukhamed

---

## 🏗 Architecture

```mermaid
flowchart LR
  FE[Next.js 14 Frontend<br/>:3000] -->|REST /api/v1/*| GW[API Gateway<br/>Fiber :8080]

  GW -->|gRPC :50051| EDU[Education Service]
  GW -->|gRPC :50052| ADM[Admin & Finance Service]
  GW -->|gRPC :50053| COM[Community Service]

  EDU --- PGE[(Postgres<br/>education_db)]
  EDU --- RDE[(Redis edu)]
  ADM --- PGA[(Postgres<br/>admin_db)]
  ADM --- RDA[(Redis adm)]
  COM --- PGC[(Postgres<br/>community_db)]
  COM --- RDC[(Redis com)]

  EDU -.->|edu.attendance.marked<br/>edu.grade.posted| NATS((NATS JetStream))
  COM -.->|comm.feedback.new| NATS
  ADM -.->|fin.payment.success| NATS
  NATS -.-> ADM
  NATS -.-> COM

  ADM -->|SMTP Gmail| MAIL[r.tokatov@gmail.com]

  EDU & ADM & COM & GW -. OTLP .-> OC[OTel Collector]
  OC --> TEMPO[Tempo]
  OC --> PROM[Prometheus]
  OC --> LOKI[Loki]
  TEMPO & PROM & LOKI --> GRAF[Grafana :3001]
```

---

## 📦 Tech Stack

| Layer | Tech |
|---|---|
| Language | Go 1.22 + |
| HTTP (Gateway) | Fiber v2 |
| RPC (services) | gRPC + protobuf (buf) |
| Message Queue | NATS JetStream |
| DB | PostgreSQL 16 (one per service) + pgx/v5 + sqlc |
| Migrations | golang-migrate |
| Cache / Locks | Redis 7 (one per service) + redsync |
| Auth | JWT (HS256) access + refresh, refresh stored in Redis |
| SMTP | Gmail (App Password) via gomail.v2 |
| Logging | zerolog (JSON + trace_id) |
| Validation | go-playground/validator/v10 |
| Observability | OpenTelemetry → Tempo / Prometheus / Loki / Grafana |
| Frontend | Next.js 14 + TypeScript + TailwindCSS + shadcn/ui + Zustand + TanStack Query |
| Containers | Docker · docker-compose · Kubernetes |
| CI/CD | GitHub Actions → GHCR |

---

## 🗂 Monorepo Layout

```
aitu-superapp/
├── proto/                # .proto files (buf-managed)
├── pkg/                  # Shared Go libraries
├── gateway/              # Fiber API Gateway (REST -> gRPC)
├── services/
│   ├── education/        # Education micro-service (gRPC)
│   ├── admin/            # Admin + Finance + Auth (gRPC)
│   └── community/        # Campus Community (gRPC)
├── frontend/             # Next.js 14 App Router
├── observability/        # OTel / Grafana / Prom / Loki / Tempo configs
├── k8s/                  # Kubernetes manifests
├── tests/e2e/            # End-to-end tests
└── .github/workflows/    # CI/CD pipelines
```

---

## 🚀 Quick Start

### 1. Clone and configure
```bash
git clone https://github.com/your-org/aitu-superapp.git
cd aitu-superapp
cp .env.example .env
# Edit .env — set SMTP_PASSWORD to your Gmail App Password
```

### 2. Generate a Gmail App Password
Visit <https://myaccount.google.com/apppasswords>, create an app password for **AITU SuperApp**, paste it into `SMTP_PASSWORD` in `.env`.

### 3. Start the whole stack (core + observability)
```bash
make docker-up
# or:
docker compose --profile core -f docker-compose.yml -f docker-compose.observability.yml up -d --build
```

### 4. Open the apps
| URL | What |
|---|---|
| <http://localhost:3000> | Frontend (Next.js) |
| <http://localhost:8080> | API Gateway |
| <http://localhost:8080/swagger> | API docs |
| <http://localhost:8222> | NATS monitoring |
| <http://localhost:3001> | Grafana (admin / admin) |
| <http://localhost:9090> | Prometheus |
| <http://localhost:3100> | Loki |
| <http://localhost:3200> | Tempo |

### 5. Common Make targets
```bash
make run                # Run all services with docker-compose
make test               # Unit + integration
make test-coverage      # HTML coverage report
make lint               # golangci-lint
make proto-gen          # Regenerate protobuf
make sqlc-gen           # Regenerate sqlc
make migrate-up         # Run migrations for all services
make docker-up          # Start docker-compose
make docker-down        # Stop docker-compose
make k8s-apply          # Apply k8s manifests
```

---

## 🔐 Authentication

1. **Register** — `POST /api/v1/auth/register` — email must match `^[a-zA-Z0-9._%+-]+@astanait\.edu\.kz$`, password ≥8 chars (upper+lower+digit). Sends a 6-digit code via SMTP.
2. **Verify** — `POST /api/v1/auth/verify-email` — body `{email, code}`. Sets `users.status='active'`.
3. **Login** — `POST /api/v1/auth/login` → `{access_token, refresh_token}`. Access TTL 15 min, refresh 7 days. Refresh JTI persisted in Redis.
4. **Refresh** — `POST /api/v1/auth/refresh` — rotates token pair.
5. **Logout** — `POST /api/v1/auth/logout` — deletes refresh JTI from Redis.

The Gateway middleware:
- Verifies the JWT signature + expiry.
- Injects `x-user-id`, `x-user-role`, `x-user-email` into outgoing gRPC metadata.
- Public routes whitelist: `/auth/register`, `/auth/verify-email`, `/auth/login`, `/auth/refresh`, `/health`, `/metrics`, `/swagger`.

---

## 🧩 gRPC Endpoints (12 total)

### Education
- `GetStudentGPA(student_id)`
- `SubmitAttendance(student_id, schedule_id, status)` — pgx transaction
- `EnrollToCourse(student_id, course_id)` — `SELECT ... FOR UPDATE` + transaction
- `GetExamSchedule(student_id)`

### Admin & Finance
- `InitiatePayment(user_id, amount, purpose)`
- `RequestCertificate(student_id, type)`
- `UpdateStudentProfile(user_id, fields...)`
- `GetAccountBalance(user_id)`

### Community
- `BookCoworkingSpace(...)` — Redis distributed lock (redsync) + transaction
- `RegisterForEvent(event_id, student_id)` — capacity check
- `CreateMarketplaceAd(...)`
- `SubmitFeedback(...)` — publishes `comm.feedback.new`

---

## 🌐 REST Endpoints (24 total — 8 per service)

See [docs/api.md](./docs/api.md) or hit `/swagger` after starting the stack.

---

## 📨 NATS Topics (JetStream)

| Topic | Publisher | Subscriber | Effect |
|---|---|---|---|
| `edu.attendance.marked` | Education | Admin | If attendance <70% → warning email |
| `edu.grade.posted` | Education | Admin | Email "new grade posted" |
| `comm.feedback.new` | Community | Admin | Creates `support_tickets` row |
| `fin.payment.success` | Admin | Community | Marks event/coworking as paid |

Streams: `EDU` (`edu.>`), `FIN` (`fin.>`), `COMM` (`comm.>`). Durable consumers with manual ACK, 3 retries, then `*.dlq`.

---

## 🧠 Design Decisions

- **Auth lives in Admin service** as a bounded context (matches "Admin/Finance owns users").
- **Single-process gateway** — easier RBAC and JWT validation; horizontal scaling via HPA.
- **Each service has its own Postgres + Redis** — true data ownership, no cross-service joins.
- **JetStream over plain NATS** — persistent + replay + DLQ.
- **sqlc + pgx** — no ORM tax, type-safe queries, fast.
- **distroless final images** — <30 MB per Go service.
- **Refresh in httpOnly cookie** + access in memory — XSS & CSRF balanced.
- **Role inference at register**:
  - email in `ALLOWED_ADMIN_EMAILS` env → `admin`
  - email exists in `teachers` table → `teacher`
  - otherwise → `student`

---

## ✅ Rubric coverage

| Item | Status | Where |
|---|---|---|
| Clean Architecture (20%) | ✅ | `services/*/internal/{domain,usecase,repository,delivery}` |
| ≥12 gRPC endpoints (20%) | ✅ | 4 + 4 + 4 = 12 |
| NATS message queue (20%) | ✅ | 4 topics, JetStream, durable consumers |
| DB + cache + migrations + tx (20%) | ✅ | 3× Postgres, 3× Redis, golang-migrate, pgx tx |
| Gmail SMTP (10%) | ✅ | `pkg/mailer` + Admin service handlers |
| Unit + Integration tests (10%) | ✅ | `tests/` + per-service `internal/usecase/*_test.go` |
| Bonus Frontend (10%) | ✅ | `frontend/` Next.js 14 |
| Bonus Observability (10%) | ✅ | `observability/` OTel + Prom + Loki + Tempo + Grafana |

**Target: 120%**

---

## License

MIT © AITU SuperApp Team
