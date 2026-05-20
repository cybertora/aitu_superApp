package usecase_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	pkgjwt "github.com/aitu-superapp/aitu-superapp/pkg/jwt"
	"github.com/aitu-superapp/aitu-superapp/services/admin/internal/domain"
	"github.com/aitu-superapp/aitu-superapp/services/admin/internal/usecase"
)

// ----- minimal in-memory mocks -----

type memUsers struct {
	mu    sync.Mutex
	byID  map[string]domain.User
	byEm  map[string]domain.User
	count int
}

func newMemUsers() *memUsers {
	return &memUsers{byID: map[string]domain.User{}, byEm: map[string]domain.User{}}
}

func (m *memUsers) CreateUser(_ context.Context, u domain.User) (domain.User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.count++
	u.ID = "u-" + itoa(m.count)
	m.byID[u.ID] = u
	m.byEm[u.Email] = u
	return u, nil
}
func (m *memUsers) GetByEmail(_ context.Context, e string) (*domain.User, error) {
	m.mu.Lock(); defer m.mu.Unlock()
	if u, ok := m.byEm[e]; ok { return &u, nil }
	return nil, nil
}
func (m *memUsers) GetByID(_ context.Context, id string) (*domain.User, error) {
	m.mu.Lock(); defer m.mu.Unlock()
	if u, ok := m.byID[id]; ok { return &u, nil }
	return nil, nil
}
func (m *memUsers) SetStatus(_ context.Context, id, status string) error {
	m.mu.Lock(); defer m.mu.Unlock()
	u := m.byID[id]; u.Status = status; m.byID[id] = u; m.byEm[u.Email] = u
	return nil
}
func (m *memUsers) UpdateProfile(_ context.Context, id, fn, ph, av string) error {
	m.mu.Lock(); defer m.mu.Unlock()
	u := m.byID[id]
	u.FullName = fn; u.Phone = ph; u.AvatarURL = av
	m.byID[id] = u; m.byEm[u.Email] = u
	return nil
}

type memFinance struct {
	bal map[string]int64
}

func newMemFinance() *memFinance { return &memFinance{bal: map[string]int64{}} }

func (m *memFinance) EnsureAccount(_ context.Context, id string) error { m.bal[id] = 0; return nil }
func (m *memFinance) CreatePendingTransaction(_ context.Context, t domain.Transaction) (string, error) {
	return "tx-1", nil
}
func (m *memFinance) MarkTransactionSuccess(_ context.Context, _ string) error { return nil }
func (m *memFinance) Balance(_ context.Context, id string) (domain.FinanceAccount, error) {
	return domain.FinanceAccount{UserID: id, Balance: m.bal[id], Currency: "KZT"}, nil
}

type memVerify struct {
	codes   map[string]string
	refresh map[string]struct{}
}

func newMemVerify() *memVerify { return &memVerify{codes: map[string]string{}, refresh: map[string]struct{}{}} }

func (m *memVerify) SaveCode(_ context.Context, e, c string, _ time.Duration) error { m.codes[e] = c; return nil }
func (m *memVerify) GetCode(_ context.Context, e string) (string, error)            { c, ok := m.codes[e]; if !ok { return "", errors.New("nx") }; return c, nil }
func (m *memVerify) DeleteCode(_ context.Context, e string) error                   { delete(m.codes, e); return nil }
func (m *memVerify) SaveRefresh(_ context.Context, u, j string, _ time.Duration) error { m.refresh[u+":"+j] = struct{}{}; return nil }
func (m *memVerify) RefreshExists(_ context.Context, u, j string) (bool, error)      { _, ok := m.refresh[u+":"+j]; return ok, nil }
func (m *memVerify) DeleteRefresh(_ context.Context, u, j string) error              { delete(m.refresh, u+":"+j); return nil }

type memMailer struct{ last string }

func (m *memMailer) SendVerification(_, _, code string) error { m.last = code; return nil }
func (m *memMailer) SendNotification(_, _, _ string) error    { return nil }

func itoa(n int) string {
	if n == 0 { return "0" }
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}

// ----- tests -----

func TestAuthFlow(t *testing.T) {
	users := newMemUsers()
	fin := newMemFinance()
	verify := newMemVerify()
	mail := &memMailer{}
	iss, err := pkgjwt.New("aaaaaaaaaaaaaaaaaaaa", "bbbbbbbbbbbbbbbbbbbb", time.Minute, time.Hour)
	require.NoError(t, err)

	auth := usecase.NewAuth(users, fin, verify, mail, iss, time.Minute, time.Hour)

	ctx := context.Background()
	id, err := auth.Register(ctx, "rasul@astanait.edu.kz", "Strong123", "Rasul T.")
	require.NoError(t, err)
	require.NotEmpty(t, id)
	require.NotEmpty(t, mail.last) // code was sent

	// Login before verification → not active.
	_, err = auth.Login(ctx, "rasul@astanait.edu.kz", "Strong123")
	assert.ErrorIs(t, err, domain.ErrEmailNotVerified)

	// Verify with wrong code.
	err = auth.VerifyEmail(ctx, "rasul@astanait.edu.kz", "000000")
	assert.ErrorIs(t, err, domain.ErrBadVerifyCode)

	// Verify correctly.
	err = auth.VerifyEmail(ctx, "rasul@astanait.edu.kz", mail.last)
	require.NoError(t, err)

	// Login OK.
	lr, err := auth.Login(ctx, "rasul@astanait.edu.kz", "Strong123")
	require.NoError(t, err)
	assert.NotEmpty(t, lr.Pair.AccessToken)
	assert.NotEmpty(t, lr.Pair.RefreshToken)

	// Refresh rotation.
	lr2, err := auth.Refresh(ctx, lr.Pair.RefreshToken)
	require.NoError(t, err)
	assert.NotEqual(t, lr.Pair.RefreshJTI, lr2.Pair.RefreshJTI)

	// Old refresh is now revoked.
	_, err = auth.Refresh(ctx, lr.Pair.RefreshToken)
	assert.Error(t, err)

	// Logout.
	require.NoError(t, auth.Logout(ctx, lr2.User.ID, lr2.Pair.RefreshJTI))
	_, err = auth.Refresh(ctx, lr2.Pair.RefreshToken)
	assert.Error(t, err)
}

func TestRegister_EmailTaken(t *testing.T) {
	users := newMemUsers()
	iss, _ := pkgjwt.New("xxxxxxxxxxxxxxxxxxxx", "yyyyyyyyyyyyyyyyyyyy", time.Minute, time.Hour)
	auth := usecase.NewAuth(users, newMemFinance(), newMemVerify(), &memMailer{}, iss, time.Minute, time.Hour)
	ctx := context.Background()
	_, err := auth.Register(ctx, "x@astanait.edu.kz", "Strong123", "X")
	require.NoError(t, err)
	_, err = auth.Register(ctx, "x@astanait.edu.kz", "Strong123", "X")
	assert.ErrorIs(t, err, domain.ErrEmailTaken)
}
