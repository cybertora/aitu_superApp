# syntax=docker/dockerfile:1.7
FROM golang:1.25-alpine AS build

RUN apk add --no-cache git ca-certificates

WORKDIR /src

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

COPY pkg                pkg
COPY proto/gen          proto/gen
COPY services/education services/education

WORKDIR /src/services/education
RUN go mod download
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/education ./cmd

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/education /education
COPY --from=build /src/services/education/migrations /migrations
USER nonroot:nonroot
EXPOSE 50051
ENTRYPOINT ["/education"]
