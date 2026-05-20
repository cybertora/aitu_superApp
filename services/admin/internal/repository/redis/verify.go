// Package redis implements domain.VerificationStore using go-redis.
package redis

import (
	"context"
	"errors"
	"time"

	goredis "github.com/redis/go-redis/v9"
)

// Store persists short-lived auth artifacts in Redis.
type Store struct{ cli *goredis.Client }

// New returns a Store.
func New(cli *goredis.Client) *Store { return &Store{cli: cli} }

func codeKey(email string) string                  { return "auth:verify:" + email }
func refreshKey(userID, jti string) string         { return "auth:refresh:" + userID + ":" + jti }

func (s *Store) SaveCode(ctx context.Context, email, code string, ttl time.Duration) error {
	return s.cli.Set(ctx, codeKey(email), code, ttl).Err()
}

func (s *Store) GetCode(ctx context.Context, email string) (string, error) {
	c, err := s.cli.Get(ctx, codeKey(email)).Result()
	if errors.Is(err, goredis.Nil) {
		return "", errors.New("no code")
	}
	return c, err
}

func (s *Store) DeleteCode(ctx context.Context, email string) error {
	return s.cli.Del(ctx, codeKey(email)).Err()
}

func (s *Store) SaveRefresh(ctx context.Context, userID, jti string, ttl time.Duration) error {
	return s.cli.Set(ctx, refreshKey(userID, jti), "valid", ttl).Err()
}

func (s *Store) RefreshExists(ctx context.Context, userID, jti string) (bool, error) {
	v, err := s.cli.Get(ctx, refreshKey(userID, jti)).Result()
	if errors.Is(err, goredis.Nil) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return v == "valid", nil
}

func (s *Store) DeleteRefresh(ctx context.Context, userID, jti string) error {
	return s.cli.Del(ctx, refreshKey(userID, jti)).Err()
}
