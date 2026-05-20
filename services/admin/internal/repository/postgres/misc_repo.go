package postgres

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/aitu-superapp/aitu-superapp/services/admin/internal/domain"
)

// DocumentRepo implements DocumentRepository.
type DocumentRepo struct{ pool *pgxpool.Pool }

func NewDocumentRepo(p *pgxpool.Pool) *DocumentRepo { return &DocumentRepo{pool: p} }

func (r *DocumentRepo) Create(ctx context.Context, d domain.DocumentRequest) (string, error) {
	var id string
	err := r.pool.QueryRow(ctx,
		`INSERT INTO document_requests(user_id,type,status) VALUES ($1,$2,$3) RETURNING id`,
		d.UserID, d.Type, d.Status).Scan(&id)
	return id, err
}

// SupportRepo implements SupportRepository (used by NATS subscriber).
type SupportRepo struct{ pool *pgxpool.Pool }

func NewSupportRepo(p *pgxpool.Pool) *SupportRepo { return &SupportRepo{pool: p} }

func (r *SupportRepo) Create(ctx context.Context, t domain.SupportTicket) (string, error) {
	var id string
	var uid any
	if t.UserID != "" {
		uid = t.UserID
	}
	err := r.pool.QueryRow(ctx,
		`INSERT INTO support_tickets(user_id,text) VALUES ($1,$2) RETURNING id`,
		uid, t.Text).Scan(&id)
	return id, err
}
