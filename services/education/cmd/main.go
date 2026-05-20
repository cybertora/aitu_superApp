// Command education-service is the entry point for the Education microservice.
//
//	┌── postgres (education_db)
//	│
//	├── redis (cache)
//	├── nats (publisher only)
//	└── gRPC server :50051
package main

import (
	"context"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"google.golang.org/grpc"

	pkgctx "github.com/aitu-superapp/aitu-superapp/pkg/grpcinterceptor"
	pkglogger "github.com/aitu-superapp/aitu-superapp/pkg/logger"
	pkgmailer "github.com/aitu-superapp/aitu-superapp/pkg/mailer"
	pkgnats "github.com/aitu-superapp/aitu-superapp/pkg/natsclient"
	pkgotel "github.com/aitu-superapp/aitu-superapp/pkg/otel"
	pkgpg "github.com/aitu-superapp/aitu-superapp/pkg/postgres"
	pkgredis "github.com/aitu-superapp/aitu-superapp/pkg/redisclient"

	edupb "github.com/aitu-superapp/aitu-superapp/proto/gen/education/v1"
	deliverygrpc "github.com/aitu-superapp/aitu-superapp/services/education/internal/delivery/grpc"
	deliverynats "github.com/aitu-superapp/aitu-superapp/services/education/internal/delivery/nats"
	repopg "github.com/aitu-superapp/aitu-superapp/services/education/internal/repository/postgres"
	reporedis "github.com/aitu-superapp/aitu-superapp/services/education/internal/repository/redis"
	"github.com/aitu-superapp/aitu-superapp/services/education/internal/usecase"
)

func main() {
	log := pkglogger.New("education")

	pkgctx.RegisterJSONCodec()

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	// ---- OTel ----
	shutdownOTel, err := pkgotel.Setup(ctx, "education")
	if err != nil {
		log.Warn().Err(err).Msg("otel: disabled (collector unreachable)")
	} else {
		defer func() {
			ctx, c := context.WithTimeout(context.Background(), 5*time.Second)
			defer c()
			_ = shutdownOTel(ctx)
		}()
	}

	// ---- Postgres ----
	dsn := os.Getenv("EDUCATION_DB_DSN")
	pool, err := pkgpg.Connect(ctx, dsn)
	if err != nil {
		log.Fatal().Err(err).Msg("postgres: connect")
	}
	defer pool.Close()

	// ---- Redis ----
	rdb, err := pkgredis.Connect(ctx, os.Getenv("EDUCATION_REDIS_ADDR"))
	if err != nil {
		log.Fatal().Err(err).Msg("redis: connect")
	}
	defer rdb.Close()

	// ---- NATS ----
	nc, err := pkgnats.Connect(os.Getenv("NATS_URL"), log)
	if err != nil {
		log.Fatal().Err(err).Msg("nats: connect")
	}
	defer nc.Close()

	// ---- Wires ----
	repo := repopg.New(pool)
	cache := reporedis.New(rdb)
	pub := deliverynats.NewPublisher(nc)
	uc := usecase.New(repo, cache, pub)
	handler := deliverygrpc.New(uc)

	// Use mailer just to validate config (so a misconfigured deploy fails early).
	if _, err := pkgmailer.FromEnv(); err != nil {
		log.Warn().Err(err).Msg("mailer: not configured (education does not send mail)")
	}

	// ---- gRPC ----
	port := os.Getenv("GRPC_PORT")
	if port == "" {
		port = "50051"
	}
	lis, err := net.Listen("tcp", ":"+port)
	if err != nil {
		log.Fatal().Err(err).Msg("grpc: listen")
	}

	server := grpc.NewServer(
		grpc.UnaryInterceptor(chain(
			pkgctx.RecoverUnary(log),
			pkgctx.AuthUnary(),
			pkgctx.LogUnary(log),
		)),
	)
	edupb.RegisterEducationServiceServer(server, handler)

	go func() {
		log.Info().Str("port", port).Msg("education: gRPC listening")
		if err := server.Serve(lis); err != nil {
			log.Error().Err(err).Msg("grpc: serve")
		}
	}()

	<-ctx.Done()
	log.Info().Msg("education: shutdown signal received")
	server.GracefulStop()
}

// chain composes unary interceptors left-to-right.
func chain(ic ...grpc.UnaryServerInterceptor) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, h grpc.UnaryHandler) (any, error) {
		next := h
		for i := len(ic) - 1; i >= 0; i-- {
			cur := ic[i]
			n := next
			next = func(ctx context.Context, req any) (any, error) { return cur(ctx, req, info, n) }
		}
		return next(ctx, req)
	}
}
