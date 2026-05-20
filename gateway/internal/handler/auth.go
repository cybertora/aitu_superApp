// Package handler holds the Fiber HTTP handlers that proxy to gRPC services.
package handler

import (
	"github.com/gofiber/fiber/v2"

	"github.com/aitu-superapp/aitu-superapp/pkg/httperr"
	"github.com/aitu-superapp/aitu-superapp/pkg/middleware"
	"github.com/aitu-superapp/aitu-superapp/pkg/validator"

	adminv1 "github.com/aitu-superapp/aitu-superapp/proto/gen/admin/v1"
	"github.com/aitu-superapp/aitu-superapp/gateway/internal/client"
)

// AuthHandler proxies auth REST endpoints to the Admin gRPC service.
type AuthHandler struct{ c *client.Clients }

// NewAuth wires the handler.
func NewAuth(c *client.Clients) *AuthHandler { return &AuthHandler{c: c} }

// ----- /register -----

type registerReq struct {
	Email    string `json:"email"    validate:"required,aitu_email"`
	Password string `json:"password" validate:"required,strong_password"`
	FullName string `json:"full_name" validate:"required,min=2,max=120"`
}

func (h *AuthHandler) Register(c *fiber.Ctx) error {
	var r registerReq
	if err := c.BodyParser(&r); err != nil {
		return httperr.BadRequest("invalid JSON")
	}
	if err := validator.Get().Struct(&r); err != nil {
		return httperr.BadRequest(err.Error())
	}
	res, err := h.c.Admin.Register(c.UserContext(), &adminv1.RegisterRequest{
		Email: r.Email, Password: r.Password, FullName: r.FullName,
	})
	if err != nil {
		return httperr.BadRequest(err.Error())
	}
	return c.Status(fiber.StatusCreated).JSON(res)
}

// ----- /verify-email -----

type verifyReq struct {
	Email string `json:"email" validate:"required,aitu_email"`
	Code  string `json:"code"  validate:"required,len=6"`
}

func (h *AuthHandler) Verify(c *fiber.Ctx) error {
	var r verifyReq
	if err := c.BodyParser(&r); err != nil {
		return httperr.BadRequest("invalid JSON")
	}
	if err := validator.Get().Struct(&r); err != nil {
		return httperr.BadRequest(err.Error())
	}
	res, err := h.c.Admin.VerifyEmail(c.UserContext(), &adminv1.VerifyEmailRequestExplicit{
		Email: r.Email, Code: r.Code,
	})
	if err != nil {
		return httperr.BadRequest(err.Error())
	}
	return c.JSON(res)
}

// ----- /login -----

type loginReq struct {
	Email    string `json:"email"    validate:"required,aitu_email"`
	Password string `json:"password" validate:"required,min=1"`
}

func (h *AuthHandler) Login(c *fiber.Ctx) error {
	var r loginReq
	if err := c.BodyParser(&r); err != nil {
		return httperr.BadRequest("invalid JSON")
	}
	if err := validator.Get().Struct(&r); err != nil {
		return httperr.BadRequest(err.Error())
	}
	res, err := h.c.Admin.Login(c.UserContext(), &adminv1.LoginRequest{
		Email: r.Email, Password: r.Password,
	})
	if err != nil {
		return httperr.Unauthorized("invalid credentials")
	}
	// Refresh in httpOnly cookie, access in body.
	c.Cookie(&fiber.Cookie{
		Name: "refresh_token", Value: res.RefreshToken,
		HTTPOnly: true, SameSite: "Lax", Path: "/api/v1/auth",
	})
	return c.JSON(res)
}

// ----- /refresh -----

func (h *AuthHandler) Refresh(c *fiber.Ctx) error {
	tok := c.Cookies("refresh_token")
	if tok == "" {
		var body struct{ RefreshToken string `json:"refresh_token"` }
		_ = c.BodyParser(&body)
		tok = body.RefreshToken
	}
	if tok == "" {
		return httperr.Unauthorized("no refresh token")
	}
	res, err := h.c.Admin.Refresh(c.UserContext(), &adminv1.RefreshRequest{RefreshToken: tok})
	if err != nil {
		return httperr.Unauthorized(err.Error())
	}
	c.Cookie(&fiber.Cookie{
		Name: "refresh_token", Value: res.RefreshToken,
		HTTPOnly: true, SameSite: "Lax", Path: "/api/v1/auth",
	})
	return c.JSON(res)
}

// ----- /logout -----

func (h *AuthHandler) Logout(c *fiber.Ctx) error {
	uid, _ := c.Locals(middleware.CtxUserIDKey).(string)
	jti, _ := c.Locals(middleware.CtxJTIKey).(string)
	_, _ = h.c.Admin.Logout(c.UserContext(), &adminv1.LogoutRequest{UserID: uid, JTI: jti})
	c.ClearCookie("refresh_token")
	return c.JSON(fiber.Map{"ok": true})
}

// ----- /me -----

func (h *AuthHandler) Me(c *fiber.Ctx) error {
	uid, _ := c.Locals(middleware.CtxUserIDKey).(string)
	if uid == "" {
		return httperr.Unauthorized("no identity")
	}
	u, err := h.c.Admin.Me(c.UserContext(), &adminv1.MeRequest{UserID: uid})
	if err != nil {
		return httperr.NotFound(err.Error())
	}
	return c.JSON(u)
}
