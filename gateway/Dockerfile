# syntax=docker/dockerfile:1.7
FROM golang:1.25-alpine AS build

RUN apk add --no-cache git ca-certificates

WORKDIR /src

# ── 1) Workspace metadata: go.work + go.mod/go.sum всех модулей ───────
COPY go.work ./

COPY pkg/go.mod                  pkg/go.mod
COPY pkg/go.sum                  pkg/go.sum
COPY gateway/go.mod              gateway/go.mod
COPY gateway/go.sum              gateway/go.sum
COPY services/education/go.mod   services/education/go.mod
COPY services/education/go.sum   services/education/go.sum
COPY services/admin/go.mod       services/admin/go.mod
COPY services/admin/go.sum       services/admin/go.sum
COPY services/community/go.mod   services/community/go.mod
COPY services/community/go.sum   services/community/go.sum
COPY tests/go.mod                tests/go.mod

# proto/gen НЕ в go.work — копируем его исходники целиком чуть ниже
# вместе с pkg

# ── 2) Общие исходники ────────────────────────────────────────────────
COPY pkg        pkg
COPY proto/gen  proto/gen

# ── 3) Исходники конкретного сервиса ──────────────────────────────────
COPY gateway    gateway

# ── 4) Сборка ─────────────────────────────────────────────────────────
WORKDIR /src/gateway
RUN go mod download
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/gateway ./cmd

# ─── Runtime ──────────────────────────────────────────────────────────
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/gateway /gateway
USER nonroot:nonroot
EXPOSE 8080
ENTRYPOINT ["/gateway"]
