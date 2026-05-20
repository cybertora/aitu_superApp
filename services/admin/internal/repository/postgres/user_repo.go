package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/aitu-superapp/aitu-superapp/services/admin/internal/domain"
)

// UserRepo is the Postgres implementation of domain.UserRepository.
type UserRepo struct{ pool *pgxpool.Pool }

func NewUserRepo(p *pgxpool.Pool) *UserRepo { return &UserRepo{pool: p} }

func (r *UserRepo) CreateUser(ctx context.Context, u domain.User) (domain.User, error) {
	const q = `
INSERT INTO users (email, password_hash, full_name, role, status)
VALUES ($1,$2,$3,$4,$5)
RETURNING id, created_at`
	err := r.pool.QueryRow(ctx, q, u.Email, u.PasswordHash, u.FullName, u.Role, u.Status).
		Scan(&u.ID, &u.CreatedAt)
	if err != nil {
		return domain.User{}, err
	}
	return u, nil
}

func (r *UserRepo) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	return r.scanOne(ctx,
		`SELECT id,email,password_hash,full_name,role,status,phone,avatar_url,created_at FROM users WHERE email=$1`,
		email)
}

func (r *UserRepo) GetByID(ctx context.Context, id string) (*domain.User, error) {
	return r.scanOne(ctx,
		`SELECT id,email,password_hash,full_name,role,status,phone,avatar_url,created_at FROM users WHERE id=$1`,
		id)
}

func (r *UserRepo) scanOne(ctx context.Context, q string, arg any) (*domain.User, error) {
	var u domain.User
	err := r.pool.QueryRow(ctx, q, arg).
		Scan(&u.ID, &u.Email, &u.PasswordHash, &u.FullName, &u.Role, &u.Status, &u.Phone, &u.AvatarURL, &u.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *UserRepo) SetStatus(ctx context.Context, id, status string) error {
	_, err := r.pool.Exec(ctx, `UPDATE users SET status=$1, updated_at=NOW() WHERE id=$2`, status, id)
	return err
}

func (r *UserRepo) UpdateProfile(ctx context.Context, id, fullName, phone, avatar string) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE users SET full_name=$1, phone=$2, avatar_url=$3, updated_at=NOW() WHERE id=$4`,
		fullName, phone, avatar, id)
	return err
}
