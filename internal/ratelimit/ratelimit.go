package ratelimit

import (
	"context"
	"time"
)

type Scope string

type Limit struct {
	Scope  Scope
	Max    int
	Window time.Duration
}

func (l Limit) Enabled() bool {
	return l.Window > 0 && l.Max > 0
}

type Hit struct {
	Hits       int
	RetryAfter time.Duration
}

type Decision struct {
	Allowed    bool
	RetryAfter time.Duration
}

type Store interface {
	Hit(ctx context.Context, scope Scope, key string, window time.Duration) (Hit, error)
	Release(ctx context.Context, scope Scope, key string) error
	DeleteExpired(ctx context.Context) error
}
