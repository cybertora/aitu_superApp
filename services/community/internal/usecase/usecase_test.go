package usecase_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/aitu-superapp/aitu-superapp/services/community/internal/domain"
	"github.com/aitu-superapp/aitu-superapp/services/community/internal/usecase"
)

type mockRepo struct {
	bookErr      error
	regID        string
	seatsLeft    int32
	isPaid       bool
	regErr       error
	adID         string
	fbID         string
	markPaidErr  error
	calledMark   int
}

func (m *mockRepo) BookSpace(_ context.Context, _ domain.Booking) (string, error) {
	return "b-1", m.bookErr
}
func (m *mockRepo) RegisterForEvent(_ context.Context, _, _ string) (string, int32, bool, error) {
	return m.regID, m.seatsLeft, m.isPaid, m.regErr
}
func (m *mockRepo) CreateMarketplaceAd(_ context.Context, _, _ string, _ int64, _ string) (string, error) {
	return m.adID, nil
}
func (m *mockRepo) InsertFeedback(_ context.Context, _, _ string, _ bool) (string, error) {
	return m.fbID, nil
}
func (m *mockRepo) MarkEventRegPaid(_ context.Context, _, _ string) error {
	m.calledMark++
	return m.markPaidErr
}

type mockLocker struct{ used bool }

func (m *mockLocker) WithLock(ctx context.Context, _ string, fn func(context.Context) error) error {
	m.used = true
	return fn(ctx)
}

type mockPub struct{ called bool }

func (m *mockPub) PublishFeedback(_ context.Context, _, _ string, _ bool) error {
	m.called = true
	return nil
}

func TestBookCoworkingSpace(t *testing.T) {
	t.Run("happy path uses lock", func(t *testing.T) {
		repo := &mockRepo{}
		lk := &mockLocker{}
		uc := usecase.New(repo, lk, nil)
		id, err := uc.BookCoworkingSpace(context.Background(), domain.Booking{
			SpaceID: "s", StudentID: "st",
			StartsAt: time.Now(), EndsAt: time.Now().Add(time.Hour),
		})
		require.NoError(t, err)
		assert.Equal(t, "b-1", id)
		assert.True(t, lk.used)
	})
	t.Run("validates time range", func(t *testing.T) {
		uc := usecase.New(&mockRepo{}, &mockLocker{}, nil)
		_, err := uc.BookCoworkingSpace(context.Background(), domain.Booking{
			SpaceID: "s", StudentID: "st",
			StartsAt: time.Now(), EndsAt: time.Now().Add(-time.Minute),
		})
		assert.Error(t, err)
	})
}

func TestRegisterForEvent(t *testing.T) {
	uc := usecase.New(&mockRepo{regID: "r-1", seatsLeft: 4, isPaid: true}, &mockLocker{}, nil)
	res, err := uc.RegisterForEvent(context.Background(), "e", "s")
	require.NoError(t, err)
	assert.True(t, res.NeedsPayment)
	assert.Equal(t, int32(4), res.SeatsLeft)
}

func TestSubmitFeedback_PublishesEvent(t *testing.T) {
	pub := &mockPub{}
	uc := usecase.New(&mockRepo{fbID: "f-1"}, &mockLocker{}, pub)
	id, err := uc.SubmitFeedback(context.Background(), "s", "all good", false)
	require.NoError(t, err)
	assert.Equal(t, "f-1", id)
	assert.True(t, pub.called)
}

func TestHandlePaymentSuccess(t *testing.T) {
	repo := &mockRepo{}
	uc := usecase.New(repo, &mockLocker{}, nil)
	require.NoError(t, uc.HandlePaymentSuccess(context.Background(), "e", "s"))
	assert.Equal(t, 1, repo.calledMark)
}
