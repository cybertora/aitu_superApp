// Command community-service is the entry point for the Community microservice.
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
	pkglogger "github.com/aitu-superapp/aitu-superapp/pkg/logger"
	pkgnats "github.com/aitu-superapp/aitu-superapp/pkg/natsclient"
	pkgotel "github.com/aitu-superapp/aitu-superapp/pkg/otel"
	pkgpg "github.com/aitu-superapp/aitu-superapp/pkg/postgres"
	pkgredis "github.com/aitu-superapp/aitu-superapp/pkg/redisclient"

	compb "github.com/aitu-superapp/aitu-superapp/proto/gen/community/v1"
	deliverygrpc "github.com/aitu-superapp/aitu-superapp/services/community/internal/delivery/grpc"
	deliverynats "github.com/aitu-superapp/aitu-superapp/services/community/internal/delivery/nats"
	repopg "github.com/aitu-superapp/aitu-superapp/services/community/internal/repository/postgres"
	reporedis "github.com/aitu-superapp/aitu-superapp/services/community/internal/repository/redis"
	"github.com/aitu-superapp/aitu-superapp/services/community/internal/usecase"
)

func main() {
	log := pkglogger.New("community")
	pkggrpc.RegisterJSONCodec()

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	if shutdown, err := pkgotel.Setup(ctx, "community"); err == nil {
		defer func() {
			c, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			_ = shutdown(c)
		}()
	} else {
		log.Warn().Err(err).Msg("otel disabled")
	}

	pool, err := pkgpg.Connect(ctx, os.Getenv("COMMUNITY_DB_DSN"))
	if err != nil {
		log.Fatal().Err(err).Msg("postgres")
	}
	defer pool.Close()

	rdb, err := pkgredis.Connect(ctx, os.Getenv("COMMUNITY_REDIS_ADDR"))
	if err != nil {
		log.Fatal().Err(err).Msg("redis")
	}
	defer rdb.Close()

	nc, err := pkgnats.Connect(os.Getenv("NATS_URL"), log)
	if err != nil {
		log.Fatal().Err(err).Msg("nats")
	}
	defer nc.Close()

	repo := repopg.New(pool)
	locker := reporedis.New(pkgredis.NewLocker(rdb))
	publisher := deliverynats.NewPublisher(nc)
	uc := usecase.New(repo, locker, publisher)

	subscriber := deliverynats.NewSubscriber(nc, uc, log)
	if err := subscriber.Run(); err != nil {
		log.Fatal().Err(err).Msg("subscribe")
	}

	port := os.Getenv("GRPC_PORT")
	if port == "" {
		port = "50053"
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
	compb.RegisterCommunityServiceServer(server, deliverygrpc.New(uc))

	go func() {
		log.Info().Str("port", port).Msg("community gRPC listening")
		if err := server.Serve(lis); err != nil {
			log.Error().Err(err).Msg("serve")
		}
	}()
	<-ctx.Done()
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
