package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/aitu-superapp/aitu-superapp/services/admin/internal/domain"
)

// FinanceRepo is the Postgres implementation of FinanceRepository.
// Uses a real transaction for the create+balance update path.
type FinanceRepo struct{ pool *pgxpool.Pool }

func NewFinanceRepo(p *pgxpool.Pool) *FinanceRepo { return &FinanceRepo{pool: p} }

func (r *FinanceRepo) EnsureAccount(ctx context.Context, userID string) error {
	_, err := r.pool.Exec(ctx,
		`INSERT INTO finance_accounts(user_id) VALUES ($1) ON CONFLICT DO NOTHING`,
		userID)
	return err
}

func (r *FinanceRepo) CreatePendingTransaction(ctx context.Context, t domain.Transaction) (string, error) {
	var id string
	err := r.pool.QueryRow(ctx,
		`INSERT INTO transactions(user_id,amount,purpose,status) VALUES ($1,$2,$3,'pending') RETURNING id`,
		t.UserID, t.Amount, t.Purpose).Scan(&id)
	return id, err
}

func (r *FinanceRepo) MarkTransactionSuccess(ctx context.Context, id string) error {
	tx, err := r.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var userID string
	var amount int64
	err = tx.QueryRow(ctx,
		`UPDATE transactions SET status='success', updated_at=NOW() WHERE id=$1 RETURNING user_id, amount`,
		id).Scan(&userID, &amount)
	if err != nil {
		return err
	}
	if _, err := tx.Exec(ctx,
		`UPDATE finance_accounts SET balance = balance + $1, updated_at=NOW() WHERE user_id=$2`,
		amount, userID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *FinanceRepo) Balance(ctx context.Context, userID string) (domain.FinanceAccount, error) {
	var fa domain.FinanceAccount
	fa.UserID = userID
	err := r.pool.QueryRow(ctx,
		`SELECT balance, currency FROM finance_accounts WHERE user_id=$1`,
		userID).Scan(&fa.Balance, &fa.Currency)
	if err == pgx.ErrNoRows {
		// Auto-create + return zero.
		_ = r.EnsureAccount(ctx, userID)
		return domain.FinanceAccount{UserID: userID, Balance: 0, Currency: "KZT"}, nil
	}
	return fa, err
}
