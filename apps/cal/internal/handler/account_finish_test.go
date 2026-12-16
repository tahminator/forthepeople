package handler

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestGoogleFinishesRunsOncePerKey(t *testing.T) {
	now := time.Date(2026, 12, 16, 7, 0, 0, 0, time.UTC)
	finishes := newGoogleFinishes(func() time.Time { return now }, time.Minute)

	var runs atomic.Int32

	release := make(chan struct{})
	started := make(chan struct{})

	run := func(context.Context) string {
		if runs.Add(1) == 1 {
			close(started)
		}

		<-release

		return "/settings/accounts/a?added=1"
	}

	var wg sync.WaitGroup

	results := make([]string, 3)

	wg.Go(func() {
		results[0], _ = finishes.do(t.Context(), "user.state", run)
	})

	<-started

	for i := 1; i < len(results); i++ {
		wg.Go(func() {
			results[i], _ = finishes.do(t.Context(), "user.state", run)
		})
	}

	close(release)
	wg.Wait()

	if got := runs.Load(); got != 1 {
		t.Fatalf("runs = %d, want 1", got)
	}

	for i, got := range results {
		if got != "/settings/accounts/a?added=1" {
			t.Errorf("results[%d] = %q", i, got)
		}
	}

	replay, ok := finishes.do(t.Context(), "user.state", run)
	if !ok || replay != "/settings/accounts/a?added=1" || runs.Load() != 1 {
		t.Errorf("replay = %q, %v, runs %d", replay, ok, runs.Load())
	}
}

func TestGoogleFinishesExpires(t *testing.T) {
	now := time.Date(2026, 12, 16, 7, 0, 0, 0, time.UTC)
	finishes := newGoogleFinishes(func() time.Time { return now }, time.Minute)

	var runs int

	run := func(context.Context) string {
		runs++

		return "/done"
	}

	finishes.do(t.Context(), "key", run)

	now = now.Add(2 * time.Minute)

	finishes.do(t.Context(), "key", run)

	if runs != 2 {
		t.Errorf("runs = %d, want 2", runs)
	}
}

func TestGoogleFinishesOutlivesCanceledRequest(t *testing.T) {
	finishes := newGoogleFinishes(time.Now, time.Minute)

	ctx, cancel := context.WithCancel(t.Context())

	var runErr error

	finishes.do(ctx, "key", func(ctx context.Context) string {
		cancel()

		runErr = ctx.Err()

		return "/done"
	})

	if runErr != nil {
		t.Errorf("run context err = %v, want nil", runErr)
	}
}

func TestGoogleFinishesWaiterGivesUpWithItsRequest(t *testing.T) {
	finishes := newGoogleFinishes(time.Now, time.Minute)
	release := make(chan struct{})
	started := make(chan struct{})

	go finishes.do(t.Context(), "key", func(context.Context) string {
		close(started)
		<-release

		return "/done"
	})

	<-started

	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	if _, ok := finishes.do(ctx, "key", func(context.Context) string { return "/other" }); ok {
		t.Error("ok = true, want false for a canceled waiter")
	}

	close(release)
}
