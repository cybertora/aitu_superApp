// Package redis adapts pkg/redisclient.Locker into domain.Locker.
package redis

import (
	"context"
	"errors"
	"time"

	"github.com/aitu-superapp/aitu-superapp/pkg/redisclient"
	"github.com/aitu-superapp/aitu-superapp/services/community/internal/domain"
)

// Locker is a thin adapter over pkg/redisclient.
type Locker struct {
	l *redisclient.Locker
}

// New wires the locker.
func New(l *redisclient.Locker) *Locker { return &Locker{l: l} }

// WithLock acquires the named lock, runs fn, then releases the lock.
func (l *Locker) WithLock(ctx context.Context, key string, fn func(context.Context) error) error {
	lock, err := l.l.Acquire(ctx, key, 30*time.Second, 5*time.Second)
	if err != nil {
		if errors.Is(err, redisclient.ErrLockNotAcquired) {
			return domain.ErrLockBusy
		}
		return err
	}
	defer func() { _ = l.l.Release(context.Background(), lock) }()
	return fn(ctx)
}
