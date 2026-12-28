package session

import (
	"context"
	"fmt"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type AppliedEventRepository struct {
	pool *pgxpool.Pool
}

func NewAppliedEventRepository(pool *pgxpool.Pool) *AppliedEventRepository {
	return &AppliedEventRepository{pool: pool}
}

const recordAppliedEvent = `
INSERT INTO sso_applied_events (id)
VALUES ($1)
ON CONFLICT (id) DO NOTHING;
`

func (r *AppliedEventRepository) Apply(ctx context.Context, id uuid.UUID, apply func(ctx context.Context) error) (bool, error) {
	applied := false

	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, recordAppliedEvent, id)
		if err != nil {
			return fmt.Errorf("record sign-in event: %w", err)
		}

		if tag.RowsAffected() == 0 {
			return nil
		}

		if err := apply(ctx); err != nil {
			return err
		}

		applied = true

		return nil
	})

	return applied, err
}

const pruneAppliedEvents = `
DELETE FROM sso_applied_events
WHERE applied_at < $1;
`

func (r *AppliedEventRepository) Prune(ctx context.Context, before time.Time) error {
	if _, err := r.pool.Exec(ctx, pruneAppliedEvents, before); err != nil {
		return fmt.Errorf("prune applied sign-in events: %w", err)
	}

	return nil
}
