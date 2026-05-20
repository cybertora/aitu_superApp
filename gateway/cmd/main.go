// Command gateway is the AITU SuperApp REST API gateway built on Fiber v2.
//
// Responsibilities:
//   - JWT validation, header → gRPC metadata propagation
//   - Public-route whitelist (/auth/*, /health, /metrics, /swagger)
//   - Reverse-proxy to the 3 internal gRPC services
//   - Direct DB read access (BFF pattern) for list endpoints
package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v2"

	pkggrpc "github.com/aitu-superapp/aitu-superapp/pkg/grpcinterceptor"
	pkghttperr "github.com/aitu-superapp/aitu-superapp/pkg/httperr"
	pkgjwt "github.com/aitu-superapp/aitu-superapp/pkg/jwt"
	pkglogger "github.com/aitu-superapp/aitu-superapp/pkg/logger"
	pkgmiddleware "github.com/aitu-superapp/aitu-superapp/pkg/middleware"
	pkgotel "github.com/aitu-superapp/aitu-superapp/pkg/otel"

	"github.com/aitu-superapp/aitu-superapp/gateway/internal/client"
	"github.com/aitu-superapp/aitu-superapp/gateway/internal/handler"
	"github.com/aitu-superapp/aitu-superapp/gateway/internal/router"
)

func main() {
	log := pkglogger.New("gateway")
	pkggrpc.RegisterJSONCodec()

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	// OTel
	if shutdown, err := pkgotel.Setup(ctx, "gateway"); err == nil {
		defer func() {
			c, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			_ = shutdown(c)
		}()
	}

	// JWT
	access := os.Getenv("JWT_ACCESS_SECRET")
	refresh := os.Getenv("JWT_REFRESH_SECRET")
	accessTTL := durationOr("JWT_ACCESS_TTL", 15*time.Minute)
	refreshTTL := durationOr("JWT_REFRESH_TTL", 7*24*time.Hour)
	issuer, err := pkgjwt.New(access, refresh, accessTTL, refreshTTL)
	if err != nil {
		log.Fatal().Err(err).Msg("jwt")
	}

	// gRPC clients
	clients, err := client.Dial()
	if err != nil {
		log.Fatal().Err(err).Msg("dial services")
	}
	defer clients.Close()

	// PostgreSQL pools (BFF direct-DB access for list endpoints)
	if err := handler.InitDBPools(ctx); err != nil {
		log.Fatal().Err(err).Msg("init db pools")
	}
	defer handler.CloseDBPools()
	log.Info().Msg("gateway: db pools initialized")

	// Fiber
	app := fiber.New(fiber.Config{
		ErrorHandler: pkghttperr.Handler,
		AppName:      "AITU SuperApp Gateway",
	})
	app.Use(pkgmiddleware.RequestID())
	app.Use(pkgmiddleware.Recover(log))
	app.Use(pkgmiddleware.AccessLog(log))

	router.Register(app, clients, issuer)

	port := os.Getenv("GATEWAY_HTTP_PORT")
	if port == "" {
		port = "8080"
	}

	go func() {
		log.Info().Str("port", port).Msg("gateway HTTP listening")
		if err := app.Listen(":" + port); err != nil {
			log.Error().Err(err).Msg("fiber listen")
		}
	}()

	<-ctx.Done()
	log.Info().Msg("gateway: shutdown")
	_ = app.ShutdownWithTimeout(5 * time.Second)
}

func durationOr(env string, def time.Duration) time.Duration {
	if v := os.Getenv(env); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return def
}
