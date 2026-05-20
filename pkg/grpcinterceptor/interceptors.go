package grpcinterceptor

import (
	"context"
	"runtime/debug"
	"time"

	"github.com/rs/zerolog"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

// Identity is what the auth interceptor extracts from gRPC metadata.
type Identity struct {
	UserID string
	Role   string
	Email  string
}

type identityKey struct{}

// IdentityFromContext returns the caller identity attached by AuthUnary.
func IdentityFromContext(ctx context.Context) (Identity, bool) {
	v, ok := ctx.Value(identityKey{}).(Identity)
	return v, ok
}

// AuthUnary reads the x-user-* metadata and stores it as Identity in ctx.
// Service handlers can fish it out via IdentityFromContext.
func AuthUnary() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, _ *grpc.UnaryServerInfo, h grpc.UnaryHandler) (any, error) {
		md, _ := metadata.FromIncomingContext(ctx)
		ident := Identity{
			UserID: first(md.Get("x-user-id")),
			Role:   first(md.Get("x-user-role")),
			Email:  first(md.Get("x-user-email")),
		}
		ctx = context.WithValue(ctx, identityKey{}, ident)
		return h(ctx, req)
	}
}

// RoleRequired enforces RBAC at the handler level.
//
//	srv.RegisterService(..., grpcinterceptor.WithRoles(impl, map[string][]string{
//	    "EnrollToCourse": {"student"},
//	}))
//
// Without that boilerplate, you can also call ctx-level helpers inline.
func RoleRequired(ctx context.Context, allowed ...string) error {
	ident, _ := IdentityFromContext(ctx)
	for _, r := range allowed {
		if r == ident.Role {
			return nil
		}
	}
	return status.Error(codes.PermissionDenied, "role not allowed")
}

// LogUnary writes structured access logs.
func LogUnary(log zerolog.Logger) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, h grpc.UnaryHandler) (any, error) {
		start := time.Now()
		resp, err := h(ctx, req)
		ev := log.Info()
		if err != nil {
			ev = log.Warn().Err(err)
		}
		ident, _ := IdentityFromContext(ctx)
		ev.Str("method", info.FullMethod).
			Dur("dur", time.Since(start)).
			Str("user_id", ident.UserID).
			Msg("grpc")
		return resp, err
	}
}

// RecoverUnary turns panics into gRPC INTERNAL errors.
func RecoverUnary(log zerolog.Logger) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, h grpc.UnaryHandler) (resp any, err error) {
		defer func() {
			if r := recover(); r != nil {
				log.Error().Interface("panic", r).Bytes("stack", debug.Stack()).Str("method", info.FullMethod).Msg("panic")
				err = status.Error(codes.Internal, "internal error")
			}
		}()
		return h(ctx, req)
	}
}

func first(s []string) string {
	if len(s) == 0 {
		return ""
	}
	return s[0]
}
