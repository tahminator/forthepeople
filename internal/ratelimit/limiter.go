package ratelimit

import (
	"context"
	"log/slog"
	"sync"
	"time"
)

const sweepInterval = 10 * time.Minute

type Limiter struct {
	limits    Store
	now       func() time.Time
	mu        sync.Mutex
	lastSweep time.Time
}

func NewLimiter(limits Store) *Limiter {
	return &Limiter{limits: limits, now: time.Now}
}

func (l *Limiter) Allow(ctx context.Context, limit Limit, key string) (Decision, error) {
	if !limit.Enabled() {
		return Decision{Allowed: true}, nil
	}

	hit, err := l.limits.Hit(ctx, limit.Scope, key, limit.Window)
	if err != nil {
		return Decision{}, err
	}

	l.sweep(ctx)

	if hit.Hits <= limit.Max {
		return Decision{Allowed: true}, nil
	}

	return Decision{Allowed: false, RetryAfter: hit.RetryAfter}, nil
}

func (l *Limiter) Stamp(ctx context.Context, limit Limit, key string) error {
	if !limit.Enabled() {
		return nil
	}

	_, err := l.limits.Hit(ctx, limit.Scope, key, limit.Window)

	return err
}

func (l *Limiter) Release(ctx context.Context, limit Limit, key string) error {
	if !limit.Enabled() {
		return nil
	}

	return l.limits.Release(ctx, limit.Scope, key)
}

func (l *Limiter) sweep(ctx context.Context) {
	l.mu.Lock()

	now := l.now()
	due := now.Sub(l.lastSweep) >= sweepInterval

	if due {
		l.lastSweep = now
	}

	l.mu.Unlock()

	if !due {
		return
	}

	if err := l.limits.DeleteExpired(ctx); err != nil {
		slog.WarnContext(ctx, "delete expired rate limits", "err", err)
	}
}
