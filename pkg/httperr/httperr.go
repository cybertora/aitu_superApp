// Package httperr defines a unified HTTP error envelope used by the
// Gateway. The struct is wire-compatible with Fiber's default error
// handler so we can return it directly.
package httperr

import (
	"errors"
	"net/http"

	"github.com/gofiber/fiber/v2"
)

// Error is the standard JSON error returned to clients.
type Error struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Status  int    `json:"-"`
}

func (e *Error) Error() string { return e.Message }

// New constructs an Error.
func New(status int, code, msg string) *Error {
	return &Error{Status: status, Code: code, Message: msg}
}

var (
	BadRequest   = func(msg string) *Error { return New(http.StatusBadRequest, "bad_request", msg) }
	Unauthorized = func(msg string) *Error { return New(http.StatusUnauthorized, "unauthorized", msg) }
	Forbidden    = func(msg string) *Error { return New(http.StatusForbidden, "forbidden", msg) }
	NotFound     = func(msg string) *Error { return New(http.StatusNotFound, "not_found", msg) }
	Conflict     = func(msg string) *Error { return New(http.StatusConflict, "conflict", msg) }
	Internal     = func(msg string) *Error { return New(http.StatusInternalServerError, "internal", msg) }
	Unavailable  = func(msg string) *Error { return New(http.StatusServiceUnavailable, "unavailable", msg) }
)

// Handler is Fiber's central error handler.
func Handler(c *fiber.Ctx, err error) error {
	var e *Error
	if errors.As(err, &e) {
		return c.Status(e.Status).JSON(e)
	}
	var fe *fiber.Error
	if errors.As(err, &fe) {
		return c.Status(fe.Code).JSON(&Error{
			Code:    http.StatusText(fe.Code),
			Message: fe.Message,
		})
	}
	return c.Status(http.StatusInternalServerError).JSON(&Error{
		Code:    "internal",
		Message: err.Error(),
	})
}
