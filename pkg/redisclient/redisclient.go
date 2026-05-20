// Package redisclient wraps redis/go-redis with a simple distributed-lock
// implementation built on top of SETNX + lua-based safe release.
//
// This avoids a heavy redsync dependency while still giving us the same
// guarantees (mutual exclusion + safe release via random token).
package redisclient

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// Connect dials Redis and verifies the connection with PING.
func Connect(ctx context.Context, addr string) (*redis.Client, error) {
	cli := redis.NewClient(&redis.Options{Addr: addr, DialTimeout: 5 * time.Second})
	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := cli.Ping(pingCtx).Err(); err != nil {
		_ = cli.Close()
		return nil, fmt.Errorf("redis: ping: %w", err)
	}
	return cli, nil
}

// ErrLockNotAcquired is returned when Acquire could not obtain the lock
// within the configured wait time.
var ErrLockNotAcquired = errors.New("redis: lock not acquired")

// Locker offers a minimal distributed mutex.
type Locker struct {
	cli *redis.Client
}

// NewLocker creates a Locker on top of a Redis client.
func NewLocker(cli *redis.Client) *Locker { return &Locker{cli: cli} }

// Lock is a held lock token returned by Acquire and released via Release.
type Lock struct {
	Key   string
	Token string
}

// Acquire tries to grab the lock for the given key and TTL.
// Retries with 50 ms back-off up to wait.
func (l *Locker) Acquire(ctx context.Context, key string, ttl, wait time.Duration) (*Lock, error) {
	token, err := randomToken()
	if err != nil {
		return nil, err
	}
	deadline := time.Now().Add(wait)
	for {
		ok, err := l.cli.SetNX(ctx, key, token, ttl).Result()
		if err != nil {
			return nil, err
		}
		if ok {
			return &Lock{Key: key, Token: token}, nil
		}
		if time.Now().After(deadline) {
			return nil, ErrLockNotAcquired
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(50 * time.Millisecond):
		}
	}
}

// luaUnlock atomically deletes the lock key iff the value matches token —
// classical pattern, prevents accidentally releasing someone else's lock.
const luaUnlock = `
if redis.call("GET", KEYS[1]) == ARGV[1] then
  return redis.call("DEL", KEYS[1])
else
  return 0
end`

// Release frees the lock.
func (l *Locker) Release(ctx context.Context, lock *Lock) error {
	if lock == nil {
		return nil
	}
	_, err := l.cli.Eval(ctx, luaUnlock, []string{lock.Key}, lock.Token).Result()
	if errors.Is(err, redis.Nil) {
		return nil
	}
	return err
}

func randomToken() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
