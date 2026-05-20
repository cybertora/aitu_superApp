// Package usecase contains the business logic for Admin & Finance + Auth.
package usecase

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"os"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	pkgjwt "github.com/aitu-superapp/aitu-superapp/pkg/jwt"
	"github.com/aitu-superapp/aitu-superapp/services/admin/internal/domain"
)

// Auth encapsulates registration, verification and login flows.
type Auth struct {
	users    domain.UserRepository
	finance  domain.FinanceRepository
	verifyDB domain.VerificationStore
	mailer   domain.Mailer
	jwt      *pkgjwt.Issuer

	codeTTL    time.Duration
	refreshTTL time.Duration
}

// NewAuth wires the Auth usecase.
func NewAuth(u domain.UserRepository, f domain.FinanceRepository, v domain.VerificationStore, m domain.Mailer, j *pkgjwt.Issuer, codeTTL, refreshTTL time.Duration) *Auth {
	return &Auth{users: u, finance: f, verifyDB: v, mailer: m, jwt: j, codeTTL: codeTTL, refreshTTL: refreshTTL}
}

// Register creates a pending user, emails a 6-digit code and returns the new id.
func (a *Auth) Register(ctx context.Context, email, password, fullName string) (string, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if u, _ := a.users.GetByEmail(ctx, email); u != nil {
		return "", domain.ErrEmailTaken
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), 12)
	if err != nil {
		return "", fmt.Errorf("hash password: %w", err)
	}

	role := inferRole(email)
	user, err := a.users.CreateUser(ctx, domain.User{
		Email: email, PasswordHash: string(hash), FullName: fullName, Role: role, Status: "pending",
	})
	if err != nil {
		return "", err
	}
	if err := a.finance.EnsureAccount(ctx, user.ID); err != nil {
		return "", fmt.Errorf("ensure account: %w", err)
	}

	code, err := randomCode(6)
	if err != nil {
		return "", err
	}
	if err := a.verifyDB.SaveCode(ctx, email, code, a.codeTTL); err != nil {
		return "", fmt.Errorf("save code: %w", err)
	}
	// Best-effort: don't fail registration if SMTP is misconfigured locally.
	if err := a.mailer.SendVerification(email, fullName, code); err != nil {
		fmt.Fprintf(os.Stderr, "mailer warning: %v (dev code=%s)\n", err, code)
	}
	return user.ID, nil
}

// VerifyEmail consumes the code and flips status to active.
func (a *Auth) VerifyEmail(ctx context.Context, email, code string) error {
	email = strings.ToLower(strings.TrimSpace(email))
	stored, err := a.verifyDB.GetCode(ctx, email)
	if err != nil {
		return domain.ErrBadVerifyCode
	}
	if stored != code {
		return domain.ErrBadVerifyCode
	}
	u, err := a.users.GetByEmail(ctx, email)
	if err != nil || u == nil {
		return domain.ErrNotFound
	}
	if err := a.users.SetStatus(ctx, u.ID, "active"); err != nil {
		return err
	}
	_ = a.verifyDB.DeleteCode(ctx, email)
	return nil
}

// LoginResult is the token bundle returned by Login/Refresh.
type LoginResult struct {
	Pair pkgjwt.Pair
	User domain.User
}

// Login validates credentials and returns a fresh token pair.
func (a *Auth) Login(ctx context.Context, email, password string) (*LoginResult, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	u, err := a.users.GetByEmail(ctx, email)
	if err != nil || u == nil {
		return nil, domain.ErrInvalidCreds
	}
	if u.Status != "active" {
		return nil, domain.ErrEmailNotVerified
	}
	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)); err != nil {
		return nil, domain.ErrInvalidCreds
	}
	pair, err := a.jwt.IssuePair(u.ID, u.Email, u.Role)
	if err != nil {
		return nil, err
	}
	if err := a.verifyDB.SaveRefresh(ctx, u.ID, pair.RefreshJTI, a.refreshTTL); err != nil {
		return nil, fmt.Errorf("save refresh: %w", err)
	}
	return &LoginResult{Pair: pair, User: *u}, nil
}

// Refresh rotates a refresh token: validates it, deletes the old jti and
// issues a brand-new pair.
func (a *Auth) Refresh(ctx context.Context, refreshToken string) (*LoginResult, error) {
	claims, err := a.jwt.VerifyRefresh(refreshToken)
	if err != nil {
		return nil, errors.New("invalid refresh token")
	}
	ok, err := a.verifyDB.RefreshExists(ctx, claims.UserID, claims.JTI)
	if err != nil || !ok {
		return nil, errors.New("refresh revoked")
	}
	u, err := a.users.GetByID(ctx, claims.UserID)
	if err != nil || u == nil {
		return nil, domain.ErrNotFound
	}
	_ = a.verifyDB.DeleteRefresh(ctx, claims.UserID, claims.JTI)

	pair, err := a.jwt.IssuePair(u.ID, u.Email, u.Role)
	if err != nil {
		return nil, err
	}
	if err := a.verifyDB.SaveRefresh(ctx, u.ID, pair.RefreshJTI, a.refreshTTL); err != nil {
		return nil, err
	}
	return &LoginResult{Pair: pair, User: *u}, nil
}

// Logout deletes the refresh-jti binding.
func (a *Auth) Logout(ctx context.Context, userID, jti string) error {
	return a.verifyDB.DeleteRefresh(ctx, userID, jti)
}

// Me returns the current user (for `/auth/me`).
func (a *Auth) Me(ctx context.Context, userID string) (*domain.User, error) {
	u, err := a.users.GetByID(ctx, userID)
	if err != nil || u == nil {
		return nil, domain.ErrNotFound
	}
	return u, nil
}

// ---- helpers ----

func inferRole(email string) string {
	admins := strings.Split(os.Getenv("ALLOWED_ADMIN_EMAILS"), ",")
	for _, a := range admins {
		if strings.EqualFold(strings.TrimSpace(a), email) {
			return "admin"
		}
	}
	// "teacher.*@astanait.edu.kz" convention.
	if strings.HasPrefix(strings.ToLower(email), "teacher.") {
		return "teacher"
	}
	return "student"
}

func randomCode(n int) (string, error) {
	var b strings.Builder
	for i := 0; i < n; i++ {
		v, err := rand.Int(rand.Reader, big.NewInt(10))
		if err != nil {
			return "", err
		}
		b.WriteString(v.String())
	}
	return b.String(), nil
}
