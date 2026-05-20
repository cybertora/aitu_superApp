// Package usecase contains the Community business logic.
package usecase

import (
	"context"
	"errors"
	"fmt"

	"github.com/aitu-superapp/aitu-superapp/services/community/internal/domain"
)

// Community is the central use-case aggregate.
type Community struct {
	repo      domain.Repository
	locker    domain.Locker
	publisher domain.Publisher
}

// New wires the use case.
func New(r domain.Repository, l domain.Locker, p domain.Publisher) *Community {
	return &Community{repo: r, locker: l, publisher: p}
}

// BookCoworkingSpace acquires a Redis distributed lock per (space, day) and
// performs the booking inside the held lock.
func (u *Community) BookCoworkingSpace(ctx context.Context, b domain.Booking) (string, error) {
	if b.SpaceID == "" || b.StudentID == "" {
		return "", errors.New("usecase: missing identifiers")
	}
	if !b.EndsAt.After(b.StartsAt) {
		return "", errors.New("usecase: invalid time range")
	}
	key := fmt.Sprintf("lock:coworking:%s:%s", b.SpaceID, b.StartsAt.Format("2006-01-02"))
	var id string
	err := u.locker.WithLock(ctx, key, func(ctx context.Context) error {
		newID, err := u.repo.BookSpace(ctx, b)
		id = newID
		return err
	})
	return id, err
}

// RegisterResult is what gRPC returns.
type RegisterResult struct {
	RegistrationID string
	SeatsLeft      int32
	NeedsPayment   bool
}

// RegisterForEvent enrolls the student and reports whether payment is required.
func (u *Community) RegisterForEvent(ctx context.Context, eventID, studentID string) (*RegisterResult, error) {
	if eventID == "" || studentID == "" {
		return nil, errors.New("usecase: missing identifiers")
	}
	id, left, paid, err := u.repo.RegisterForEvent(ctx, eventID, studentID)
	if err != nil {
		return nil, err
	}
	return &RegisterResult{RegistrationID: id, SeatsLeft: left, NeedsPayment: paid}, nil
}

// AdResult ...
type AdResult struct {
	ItemID string
	Status string
}

// CreateMarketplaceAd inserts a row with status="pending_moderation".
func (u *Community) CreateMarketplaceAd(ctx context.Context, sellerID, title string, price int64, desc string) (*AdResult, error) {
	if sellerID == "" || title == "" || price < 0 {
		return nil, errors.New("usecase: bad ad params")
	}
	id, err := u.repo.CreateMarketplaceAd(ctx, sellerID, title, price, desc)
	if err != nil {
		return nil, err
	}
	return &AdResult{ItemID: id, Status: "pending_moderation"}, nil
}

// SubmitFeedback writes the row and publishes comm.feedback.new.
func (u *Community) SubmitFeedback(ctx context.Context, studentID, text string, anon bool) (string, error) {
	id, err := u.repo.InsertFeedback(ctx, studentID, text, anon)
	if err != nil {
		return "", err
	}
	if u.publisher != nil {
		_ = u.publisher.PublishFeedback(ctx, studentID, text, anon)
	}
	return id, nil
}

// HandlePaymentSuccess is called by the NATS subscriber on fin.payment.success.
func (u *Community) HandlePaymentSuccess(ctx context.Context, eventID, studentID string) error {
	return u.repo.MarkEventRegPaid(ctx, eventID, studentID)
}
