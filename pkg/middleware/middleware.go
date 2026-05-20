// Package middleware contains the shared Fiber middlewares used by the
// gateway: JWT validation, request-id, structured access log, CORS,
// recovery and downstream metadata propagation.
package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"github.com/aitu-superapp/aitu-superapp/pkg/httperr"
	pkgjwt "github.com/aitu-superapp/aitu-superapp/pkg/jwt"
)

// CtxUserIDKey is the Fiber locals key holding the authenticated user's id.
const (
	CtxUserIDKey = "user_id"
	CtxRoleKey   = "user_role"
	CtxEmailKey  = "user_email"
	CtxJTIKey    = "jti"
)

// PublicRoutes is the whitelist of routes that bypass JWT validation.
var PublicRoutes = map[string]struct{}{
	"/health":                  {},
	"/metrics":                 {},
	"/swagger":                 {},
	"/api/v1/auth/register":    {},
	"/api/v1/auth/verify-email": {},
	"/api/v1/auth/login":       {},
	"/api/v1/auth/refresh":     {},
}

// RequestID assigns / forwards X-Request-Id.
func RequestID() fiber.Handler {
	return func(c *fiber.Ctx) error {
		id := c.Get("X-Request-Id")
		if id == "" {
			id = uuid.NewString()
		}
		c.Set("X-Request-Id", id)
		c.Locals("request_id", id)
		return c.Next()
	}
}

// AccessLog logs every request with status, latency and request id.
func AccessLog(log zerolog.Logger) fiber.Handler {
	return func(c *fiber.Ctx) error {
		err := c.Next()
		log.Info().
			Str("method", c.Method()).
			Str("path", c.Path()).
			Int("status", c.Response().StatusCode()).
			Str("ip", c.IP()).
			Str("request_id", c.GetRespHeader("X-Request-Id")).
			Msg("http")
		return err
	}
}

// JWTAuth verifies access tokens for non-public routes and stores claims
// in c.Locals().
func JWTAuth(issuer *pkgjwt.Issuer) fiber.Handler {
	return func(c *fiber.Ctx) error {
		if _, ok := PublicRoutes[c.Path()]; ok {
			return c.Next()
		}
		header := c.Get("Authorization")
		if header == "" {
			return httperr.Unauthorized("missing Authorization header")
		}
		parts := strings.SplitN(header, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			return httperr.Unauthorized("bad Authorization header")
		}
		claims, err := issuer.VerifyAccess(parts[1])
		if err != nil {
			return httperr.Unauthorized("invalid token")
		}
		c.Locals(CtxUserIDKey, claims.UserID)
		c.Locals(CtxRoleKey, claims.Role)
		c.Locals(CtxEmailKey, claims.Email)
		c.Locals(CtxJTIKey, claims.JTI)
		return c.Next()
	}
}

// Recover catches panics and converts them to a 500 JSON response.
func Recover(log zerolog.Logger) fiber.Handler {
	return func(c *fiber.Ctx) (err error) {
		defer func() {
			if r := recover(); r != nil {
				log.Error().Interface("panic", r).Str("path", c.Path()).Msg("panic recovered")
				err = httperr.Internal("internal server error")
			}
		}()
		return c.Next()
	}
}
