package session_test

import (
	"context"
	"errors"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/tahminator/forthepeople/internal/session"
)

const testDatabaseURLEnv = "SESSION_TEST_DATABASE_URL"

func newAppliedEventRepository(t *testing.T) (*session.AppliedEventRepository, *pgxpool.Pool) {
	t.Helper()

	databaseURL := os.Getenv(testDatabaseURLEnv)
	if databaseURL == "" {
		t.Skipf("%s is not set", testDatabaseURLEnv)
	}

	ctx := context.Background()

	admin, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(admin.Close)

	setup := []string{
		"DROP SCHEMA IF EXISTS applied_events_test CASCADE",
		"CREATE SCHEMA applied_events_test",
		`CREATE TABLE applied_events_test.sso_applied_events (
    id         uuid        PRIMARY KEY,
    applied_at timestamptz NOT NULL DEFAULT now()
)`,
	}

	for _, statement := range setup {
		if _, err := admin.Exec(ctx, statement); err != nil {
			t.Fatal(err)
		}
	}

	t.Cleanup(func() {
		if _, err := admin.Exec(context.Background(), "DROP SCHEMA applied_events_test CASCADE"); err != nil {
			t.Error(err)
		}
	})

	config, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		t.Fatal(err)
	}

	config.ConnConfig.RuntimeParams["search_path"] = "applied_events_test"

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(pool.Close)

	return session.NewAppliedEventRepository(pool), pool
}

func TestAppliedEventRepositoryAppliesEachIDOnce(t *testing.T) {
	repo, pool := newAppliedEventRepository(t)
	id := uuid.New()

	var applied atomic.Int32
	apply := func(context.Context) error {
		applied.Add(1)
		time.Sleep(100 * time.Millisecond)

		return nil
	}

	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			if _, err := repo.Apply(t.Context(), id, apply); err != nil {
				t.Errorf("Apply: %v", err)
			}
		})
	}

	wg.Wait()

	restarted := session.NewAppliedEventRepository(pool)
	if ok, err := restarted.Apply(t.Context(), id, apply); err != nil || ok {
		t.Errorf("Apply after a restart = %t, %v; want the replay ignored", ok, err)
	}

	if got := applied.Load(); got != 1 {
		t.Errorf("applied %d times, want once", got)
	}
}

func TestAppliedEventRepositoryForgetsAFailedApply(t *testing.T) {
	repo, _ := newAppliedEventRepository(t)
	id := uuid.New()

	if _, err := repo.Apply(t.Context(), id, func(context.Context) error { return errors.New("boom") }); err == nil {
		t.Fatal("Apply succeeded, want the apply error")
	}

	ok, err := repo.Apply(t.Context(), id, func(context.Context) error { return nil })
	if err != nil || !ok {
		t.Errorf("retry = %t, %v; want it applied", ok, err)
	}
}

func TestAppliedEventRepositoryPrune(t *testing.T) {
	repo, pool := newAppliedEventRepository(t)
	old, recent := uuid.New(), uuid.New()

	if _, err := pool.Exec(t.Context(), "INSERT INTO sso_applied_events (id, applied_at) VALUES ($1, now() - interval '11 minutes'), ($2, now())", old, recent); err != nil {
		t.Fatal(err)
	}

	if err := repo.Prune(t.Context(), time.Now().Add(-10*time.Minute)); err != nil {
		t.Fatalf("Prune: %v", err)
	}

	var left []uuid.UUID
	rows, err := pool.Query(t.Context(), "SELECT id FROM sso_applied_events")
	if err != nil {
		t.Fatal(err)
	}

	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			t.Fatal(err)
		}

		left = append(left, id)
	}

	if len(left) != 1 || left[0] != recent {
		t.Errorf("left = %v, want only %v", left, recent)
	}
}
