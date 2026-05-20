// Command admin-service is the entry point for the Admin & Finance + Auth
// microservice.
package main

import (
	"context"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"google.golang.org/grpc"

	pkggrpc "github.com/aitu-superapp/aitu-superapp/pkg/grpcinterceptor"
	pkgjwt "github.com/aitu-superapp/aitu-superapp/pkg/jwt"
	pkglogger "github.com/aitu-superapp/aitu-superapp/pkg/logger"
	pkgmailer "github.com/aitu-superapp/aitu-superapp/pkg/mailer"
	pkgnats "github.com/aitu-superapp/aitu-superapp/pkg/natsclient"
	pkgotel "github.com/aitu-superapp/aitu-superapp/pkg/otel"
	pkgpg "github.com/aitu-superapp/aitu-superapp/pkg/postgres"
	pkgredis "github.com/aitu-superapp/aitu-superapp/pkg/redisclient"

	adminpb "github.com/aitu-superapp/aitu-superapp/proto/gen/admin/v1"
	deliverygrpc "github.com/aitu-superapp/aitu-superapp/services/admin/internal/delivery/grpc"
	deliverynats "github.com/aitu-superapp/aitu-superapp/services/admin/internal/delivery/nats"
	repopg "github.com/aitu-superapp/aitu-superapp/services/admin/internal/repository/postgres"
	reporedis "github.com/aitu-superapp/aitu-superapp/services/admin/internal/repository/redis"
	"github.com/aitu-superapp/aitu-superapp/services/admin/internal/usecase"
)

func main() {
	log := pkglogger.New("admin")
	pkggrpc.RegisterJSONCodec()

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	// OTel
	shutdownOTel, err := pkgotel.Setup(ctx, "admin")
	if err != nil {
		log.Warn().Err(err).Msg("otel disabled")
	} else {
		defer func() {
			c, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			_ = shutdownOTel(c)
		}()
	}

	// Postgres
	pool, err := pkgpg.Connect(ctx, os.Getenv("ADMIN_DB_DSN"))
	if err != nil {
		log.Fatal().Err(err).Msg("postgres connect")
	}
	defer pool.Close()

	// Redis
	rdb, err := pkgredis.Connect(ctx, os.Getenv("ADMIN_REDIS_ADDR"))
	if err != nil {
		log.Fatal().Err(err).Msg("redis connect")
	}
	defer rdb.Close()

	// NATS
	nc, err := pkgnats.Connect(os.Getenv("NATS_URL"), log)
	if err != nil {
		log.Fatal().Err(err).Msg("nats connect")
	}
	defer nc.Close()

	// JWT
	access := os.Getenv("JWT_ACCESS_SECRET")
	refresh := os.Getenv("JWT_REFRESH_SECRET")
	accessTTL := durationOr("JWT_ACCESS_TTL", 15*time.Minute)
	refreshTTL := durationOr("JWT_REFRESH_TTL", 7*24*time.Hour)
	issuer, err := pkgjwt.New(access, refresh, accessTTL, refreshTTL)
	if err != nil {
		log.Fatal().Err(err).Msg("jwt issuer")
	}

	// Mailer
	mailer, err := pkgmailer.FromEnv()
	if err != nil {
		log.Warn().Err(err).Msg("mailer not configured — emails will only be logged")
		mailer = pkgmailer.New("smtp.local", 25, "u", "p", "noreply@local")
	}

	// Repos
	userRepo := repopg.NewUserRepo(pool)
	finRepo := repopg.NewFinanceRepo(pool)
	docRepo := repopg.NewDocumentRepo(pool)
	supRepo := repopg.NewSupportRepo(pool)
	verifyStore := reporedis.New(rdb)

	// Publisher + Subscriber
	publisher := deliverynats.NewPublisher(nc)
	subscriber := deliverynats.NewSubscriber(nc, userRepo, supRepo, mailer, log)
	if err := subscriber.Run(); err != nil {
		log.Fatal().Err(err).Msg("nats subscribers")
	}

	// Use-cases
	authUC := usecase.NewAuth(userRepo, finRepo, verifyStore, mailer, issuer, 10*time.Minute, refreshTTL)
	finUC := usecase.NewFinance(userRepo, finRepo, docRepo, publisher)

	// gRPC server
	handler := deliverygrpc.New(authUC, finUC)
	port := os.Getenv("GRPC_PORT")
	if port == "" {
		port = "50052"
	}
	lis, err := net.Listen("tcp", ":"+port)
	if err != nil {
		log.Fatal().Err(err).Msg("listen")
	}

	server := grpc.NewServer(grpc.UnaryInterceptor(chain(
		pkggrpc.RecoverUnary(log),
		pkggrpc.AuthUnary(),
		pkggrpc.LogUnary(log),
	)))
	adminpb.RegisterAdminServiceServer(server, handler)

	go func() {
		log.Info().Str("port", port).Msg("admin gRPC listening")
		if err := server.Serve(lis); err != nil {
			log.Error().Err(err).Msg("grpc serve")
		}
	}()
	<-ctx.Done()
	log.Info().Msg("admin: shutdown")
	server.GracefulStop()
}

func chain(ic ...grpc.UnaryServerInterceptor) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, h grpc.UnaryHandler) (any, error) {
		next := h
		for i := len(ic) - 1; i >= 0; i-- {
			cur := ic[i]
			n := next
			next = func(c context.Context, r any) (any, error) { return cur(c, r, info, n) }
		}
		return next(ctx, req)
	}
}

func durationOr(env string, def time.Duration) time.Duration {
	if v := os.Getenv(env); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return def
}
