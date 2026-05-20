// Package redis implements domain.Cache.
package redis

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	goredis "github.com/redis/go-redis/v9"

	"github.com/aitu-superapp/aitu-superapp/services/education/internal/domain"
)

// Cache uses Redis with a 1h TTL for student grade snapshots.
type Cache struct {
	cli *goredis.Client
	ttl time.Duration
}

// New constructs the cache.
func New(cli *goredis.Client) *Cache {
	return &Cache{cli: cli, ttl: time.Hour}
}

func gradesKey(studentID string) string { return "edu:grades:" + studentID }

// GetGrades returns the cached slice (if any).
func (c *Cache) GetGrades(ctx context.Context, studentID string) ([]domain.Grade, bool, error) {
	raw, err := c.cli.Get(ctx, gradesKey(studentID)).Bytes()
	if errors.Is(err, goredis.Nil) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	var out []domain.Grade
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, false, err
	}
	return out, true, nil
}

// SetGrades stores the slice with the configured TTL.
func (c *Cache) SetGrades(ctx context.Context, studentID string, items []domain.Grade) error {
	b, err := json.Marshal(items)
	if err != nil {
		return err
	}
	return c.cli.Set(ctx, gradesKey(studentID), b, c.ttl).Err()
}

// InvalidateGrades removes the cache key.
func (c *Cache) InvalidateGrades(ctx context.Context, studentID string) error {
	return c.cli.Del(ctx, gradesKey(studentID)).Err()
}
