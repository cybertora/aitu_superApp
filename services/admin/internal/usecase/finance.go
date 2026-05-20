package usecase

import (
	"context"
	"errors"

	"github.com/aitu-superapp/aitu-superapp/services/admin/internal/domain"
)

// Finance encapsulates payments, balances, certificates and profile updates.
type Finance struct {
	users     domain.UserRepository
	finance   domain.FinanceRepository
	docs      domain.DocumentRepository
	publisher domain.Publisher
}

// NewFinance builds the Finance usecase.
func NewFinance(u domain.UserRepository, f domain.FinanceRepository, d domain.DocumentRepository, p domain.Publisher) *Finance {
	return &Finance{users: u, finance: f, docs: d, publisher: p}
}

// InitiatePayment creates a pending transaction and publishes the success event.
// For demo purposes we auto-confirm immediately and publish fin.payment.success
// to NATS — in production this would be triggered by a payment-gateway webhook.
func (s *Finance) InitiatePayment(ctx context.Context, userID string, amount int64, purpose string) (string, string, error) {
	if userID == "" || amount <= 0 {
		return "", "", errors.New("usecase: bad payment params")
	}
	id, err := s.finance.CreatePendingTransaction(ctx, domain.Transaction{
		UserID: userID, Amount: amount, Purpose: purpose, Status: "pending",
	})
	if err != nil {
		return "", "", err
	}
	if err := s.finance.MarkTransactionSuccess(ctx, id); err != nil {
		return "", "", err
	}
	if s.publisher != nil {
		_ = s.publisher.PublishPaymentSuccess(ctx, userID, amount)
	}
	return id, "success", nil
}

// RequestCertificate persists the document request.
func (s *Finance) RequestCertificate(ctx context.Context, userID, certType string) (string, string, error) {
	if userID == "" || certType == "" {
		return "", "", errors.New("usecase: bad cert params")
	}
	id, err := s.docs.Create(ctx, domain.DocumentRequest{UserID: userID, Type: certType, Status: "pending"})
	if err != nil {
		return "", "", err
	}
	return id, "pending", nil
}

// UpdateProfile updates non-critical user fields.
func (s *Finance) UpdateProfile(ctx context.Context, id, fullName, phone, avatarURL string) error {
	if id == "" {
		return errors.New("usecase: empty user id")
	}
	return s.users.UpdateProfile(ctx, id, fullName, phone, avatarURL)
}

// Balance reads the user's current balance.
func (s *Finance) Balance(ctx context.Context, userID string) (domain.FinanceAccount, error) {
	return s.finance.Balance(ctx, userID)
}
