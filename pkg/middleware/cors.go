package middleware

import (
	"os"
	"strings"

	"github.com/gofiber/fiber/v2"
)

// CORS returns a permissive but env-driven CORS middleware.
// Reads `CORS_ORIGINS` (comma-separated). Defaults to "*".
func CORS() fiber.Handler {
	origins := os.Getenv("CORS_ORIGINS")
	if origins == "" {
		origins = "*"
	}
	allowed := strings.Split(origins, ",")
	for i := range allowed {
		allowed[i] = strings.TrimSpace(allowed[i])
	}

	return func(c *fiber.Ctx) error {
		origin := c.Get("Origin")
		if origin != "" {
			if origins == "*" {
				c.Set("Access-Control-Allow-Origin", "*")
			} else {
				for _, o := range allowed {
					if o == origin {
						c.Set("Access-Control-Allow-Origin", o)
						c.Set("Vary", "Origin")
						break
					}
				}
			}
		}
		c.Set("Access-Control-Allow-Credentials", "true")
		c.Set("Access-Control-Allow-Headers", "Authorization,Content-Type,X-Request-Id")
		c.Set("Access-Control-Allow-Methods", "GET,POST,PUT,DELETE,PATCH,OPTIONS")
		if c.Method() == fiber.MethodOptions {
			return c.SendStatus(fiber.StatusNoContent)
		}
		return c.Next()
	}
}
