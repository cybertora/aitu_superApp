// Package domain holds the Community entities + ports.
package domain

import (
	"context"
	"errors"
	"time"
)

type Event struct {
	ID         string
	Title      string
	StartsAt   time.Time
	Capacity   int32
	Registered int32
	IsPaid     bool
}

type Booking struct {
	ID        string
	SpaceID   string
	StudentID string
	StartsAt  time.Time
	EndsAt    time.Time
}

var (
	ErrNotFound    = errors.New("not found")
	ErrEventFull   = errors.New("event full")
	ErrTimeBusy    = errors.New("time slot busy")
	ErrLockBusy    = errors.New("lock busy")
)

type Repository interface {
	BookSpace(ctx context.Context, b Booking) (string, error)
	RegisterForEvent(ctx context.Context, eventID, studentID string) (regID string, seatsLeft int32, isPaid bool, err error)
	CreateMarketplaceAd(ctx context.Context, sellerID, title string, price int64, desc string) (string, error)
	InsertFeedback(ctx context.Context, studentID, text string, anon bool) (string, error)
	MarkEventRegPaid(ctx context.Context, eventID, studentID string) error
}

type Locker interface {
	WithLock(ctx context.Context, key string, fn func(context.Context) error) error
}

type Publisher interface {
	PublishFeedback(ctx context.Context, studentID, text string, anon bool) error
}
