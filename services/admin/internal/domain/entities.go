// Package domain holds Admin & Finance entities + ports.
package domain

import (
	"context"
	"errors"
	"time"
)

// ----- Entities -----

type User struct {
	ID           string
	Email        string
	PasswordHash string
	FullName     string
	Role         string // student | teacher | admin
	Status       string // pending | active | blocked
	Phone        string
	AvatarURL    string
	CreatedAt    time.Time
}

type Transaction struct {
	ID        string
	UserID    string
	Amount    int64
	Purpose   string
	Status    string
	CreatedAt time.Time
}

type DocumentRequest struct {
	ID        string
	UserID    string
	Type      string
	Status    string
	CreatedAt time.Time
}

type FinanceAccount struct {
	UserID   string
	Balance  int64
	Currency string
}

type SupportTicket struct {
	ID     string
	UserID string
	Text   string
}

// ----- Errors -----

var (
	ErrNotFound         = errors.New("not found")
	ErrEmailTaken       = errors.New("email already used")
	ErrInvalidCreds     = errors.New("invalid credentials")
	ErrEmailNotVerified = errors.New("email not verified")
	ErrBadVerifyCode    = errors.New("bad verification code")
)

// ----- Ports -----

// UserRepository persists user accounts.
type UserRepository interface {
	CreateUser(ctx context.Context, u User) (User, error)
	GetByEmail(ctx context.Context, email string) (*User, error)
	GetByID(ctx context.Context, id string) (*User, error)
	SetStatus(ctx context.Context, id, status string) error
	UpdateProfile(ctx context.Context, id, fullName, phone, avatar string) error
}

// FinanceRepository handles payments and balances.
type FinanceRepository interface {
	EnsureAccount(ctx context.Context, userID string) error
	CreatePendingTransaction(ctx context.Context, t Transaction) (string, error)
	MarkTransactionSuccess(ctx context.Context, id string) error
	Balance(ctx context.Context, userID string) (FinanceAccount, error)
}

// DocumentRepository handles certificate requests.
type DocumentRepository interface {
	Create(ctx context.Context, r DocumentRequest) (string, error)
}

// SupportRepository persists support tickets.
type SupportRepository interface {
	Create(ctx context.Context, t SupportTicket) (string, error)
}

// VerificationStore lives in Redis (TTL-backed codes + rate-limit).
type VerificationStore interface {
	SaveCode(ctx context.Context, email, code string, ttl time.Duration) error
	GetCode(ctx context.Context, email string) (string, error)
	DeleteCode(ctx context.Context, email string) error

	SaveRefresh(ctx context.Context, userID, jti string, ttl time.Duration) error
	RefreshExists(ctx context.Context, userID, jti string) (bool, error)
	DeleteRefresh(ctx context.Context, userID, jti string) error
}

// Mailer delivers transactional email.
type Mailer interface {
	SendVerification(to, name, code string) error
	SendNotification(to, title, body string) error
}

// Publisher emits Admin-side NATS events.
type Publisher interface {
	PublishPaymentSuccess(ctx context.Context, userID string, amount int64) error
}
