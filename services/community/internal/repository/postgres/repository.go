package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/aitu-superapp/aitu-superapp/services/community/internal/domain"
)

// Repo is the Postgres implementation of domain.Repository for Community.
type Repo struct{ pool *pgxpool.Pool }

// New wires the repo.
func New(p *pgxpool.Pool) *Repo { return &Repo{pool: p} }

// BookSpace inserts a booking iff there is no overlap.
func (r *Repo) BookSpace(ctx context.Context, b domain.Booking) (string, error) {
	tx, err := r.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return "", err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var clashes int
	err = tx.QueryRow(ctx,
		`SELECT COUNT(*) FROM coworking_bookings
		 WHERE space_id=$1 AND NOT (ends_at <= $2 OR starts_at >= $3)`,
		b.SpaceID, b.StartsAt, b.EndsAt,
	).Scan(&clashes)
	if err != nil {
		return "", err
	}
	if clashes > 0 {
		return "", domain.ErrTimeBusy
	}

	var id string
	err = tx.QueryRow(ctx,
		`INSERT INTO coworking_bookings(space_id,student_id,starts_at,ends_at)
		 VALUES ($1,$2,$3,$4) RETURNING id`,
		b.SpaceID, b.StudentID, b.StartsAt, b.EndsAt,
	).Scan(&id)
	if err != nil {
		return "", err
	}
	return id, tx.Commit(ctx)
}

// RegisterForEvent uses SELECT ... FOR UPDATE on the event row to make the
// capacity check race-safe.
func (r *Repo) RegisterForEvent(ctx context.Context, eventID, studentID string) (string, int32, bool, error) {
	tx, err := r.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return "", 0, false, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var capacity, registered int32
	var isPaid bool
	err = tx.QueryRow(ctx,
		`SELECT capacity, registered, is_paid FROM events WHERE id=$1 FOR UPDATE`, eventID,
	).Scan(&capacity, &registered, &isPaid)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", 0, false, domain.ErrNotFound
	}
	if err != nil {
		return "", 0, false, err
	}
	if registered >= capacity {
		return "", 0, false, domain.ErrEventFull
	}

	var regID string
	err = tx.QueryRow(ctx,
		`INSERT INTO event_registrations(event_id,student_id) VALUES ($1,$2)
		 ON CONFLICT (event_id, student_id) DO NOTHING RETURNING id`,
		eventID, studentID,
	).Scan(&regID)
	if errors.Is(err, pgx.ErrNoRows) {
		// already registered
		err = tx.QueryRow(ctx,
			`SELECT id FROM event_registrations WHERE event_id=$1 AND student_id=$2`,
			eventID, studentID).Scan(&regID)
		if err != nil {
			return "", 0, false, err
		}
		return regID, capacity - registered, isPaid, tx.Commit(ctx)
	}
	if err != nil {
		return "", 0, false, err
	}

	if _, err := tx.Exec(ctx,
		`UPDATE events SET registered = registered + 1, updated_at=NOW() WHERE id=$1`, eventID); err != nil {
		return "", 0, false, err
	}
	return regID, capacity - registered - 1, isPaid, tx.Commit(ctx)
}

func (r *Repo) CreateMarketplaceAd(ctx context.Context, sellerID, title string, price int64, desc string) (string, error) {
	var id string
	err := r.pool.QueryRow(ctx,
		`INSERT INTO marketplace_items(seller_id,title,price,description,status)
		 VALUES ($1,$2,$3,$4,'pending_moderation') RETURNING id`,
		sellerID, title, price, desc).Scan(&id)
	return id, err
}

func (r *Repo) InsertFeedback(ctx context.Context, studentID, text string, anon bool) (string, error) {
	var sid any
	if !anon && studentID != "" {
		sid = studentID
	}
	var id string
	err := r.pool.QueryRow(ctx,
		`INSERT INTO feedback(student_id,text,is_anonymous) VALUES ($1,$2,$3) RETURNING id`,
		sid, text, anon).Scan(&id)
	return id, err
}

func (r *Repo) MarkEventRegPaid(ctx context.Context, eventID, studentID string) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE event_registrations SET paid=TRUE, updated_at=NOW()
		 WHERE event_id=$1 AND student_id=$2`,
		eventID, studentID)
	return err
}
