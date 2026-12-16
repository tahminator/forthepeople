package handler

import (
	"context"
	"sync"
	"time"
)

const googleFinishReplayTTL = 10 * time.Minute

type googleFinish struct {
	done     chan struct{}
	location string
	expires  time.Time
}

type googleFinishes struct {
	mu       sync.Mutex
	finishes map[string]*googleFinish
	now      func() time.Time
	ttl      time.Duration
}

func newGoogleFinishes(now func() time.Time, ttl time.Duration) *googleFinishes {
	return &googleFinishes{finishes: map[string]*googleFinish{}, now: now, ttl: ttl}
}

func (g *googleFinishes) do(ctx context.Context, key string, run func(context.Context) string) (string, bool) {
	g.mu.Lock()
	g.prune()

	if finish, ok := g.finishes[key]; ok {
		g.mu.Unlock()

		select {
		case <-finish.done:
			return finish.location, true
		case <-ctx.Done():
			return "", false
		}
	}

	finish := &googleFinish{done: make(chan struct{})}
	g.finishes[key] = finish
	g.mu.Unlock()

	location := run(context.WithoutCancel(ctx))

	g.mu.Lock()
	finish.location = location
	finish.expires = g.now().Add(g.ttl)
	g.mu.Unlock()
	close(finish.done)

	return location, true
}

func (g *googleFinishes) prune() {
	now := g.now()

	for key, finish := range g.finishes {
		select {
		case <-finish.done:
			if now.After(finish.expires) {
				delete(g.finishes, key)
			}
		default:
		}
	}
}
