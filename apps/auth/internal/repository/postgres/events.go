package postgres

import (
	"context"
	"fmt"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/tahminator/forthepeople/apps/auth/internal/domain"
	"github.com/tahminator/forthepeople/apps/auth/internal/repository"
	"github.com/tahminator/forthepeople/internal/pgkit"
)

type EventRepository struct {
	pool *pgxpool.Pool
}

func NewEventRepository(pool *pgxpool.Pool) *EventRepository {
	return &EventRepository{pool: pool}
}

func (r *EventRepository) Create(ctx context.Context, events []domain.Event) ([]domain.Event, error) {
	var created []domain.Event

	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		var err error
		created, err = createEvents(ctx, tx, events)

		return err
	})

	return created, err
}

const createEvent = `
INSERT INTO sso_events (
    app,
    kind,
    session_id,
    email,
    is_admin
)
VALUES ($1, $2, $3, $4, $5)
RETURNING id;
`

func createEvents(ctx context.Context, db pgkit.DB, events []domain.Event) ([]domain.Event, error) {
	created := make([]domain.Event, 0, len(events))

	for _, event := range events {
		if err := db.QueryRow(ctx, createEvent, event.App, event.Kind, event.SessionID, event.Email, event.IsAdmin).Scan(&event.ID); err != nil {
			return nil, fmt.Errorf("create sso event: %w", err)
		}

		created = append(created, event)
	}

	return created, nil
}

const listDueApps = `
SELECT DISTINCT e.app
FROM sso_events AS e
WHERE e.next_attempt_at <= now()
ORDER BY e.app;
`

func (r *EventRepository) DueApps(ctx context.Context) ([]string, error) {
	rows, err := r.pool.Query(ctx, listDueApps)
	if err != nil {
		return nil, fmt.Errorf("query apps with due sso events: %w", err)
	}

	apps, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, fmt.Errorf("collect apps with due sso events: %w", err)
	}

	return apps, nil
}

const lockAppEvents = `
SELECT pg_advisory_xact_lock(hashtextextended('sso_events:' || $1, 0));
`

const listDueAppEvents = `
SELECT
    e.id,
    e.app,
    e.kind,
    e.session_id,
    e.email,
    e.is_admin,
    e.attempts,
    e.next_attempt_at
FROM sso_events AS e
WHERE e.app = $1
  AND e.next_attempt_at <= now()
  AND ($2::uuid IS NULL OR e.id <= $2::uuid)
  AND NOT EXISTS (
      SELECT 1
      FROM sso_events AS earlier
      WHERE earlier.app = e.app
        AND earlier.id < e.id
        AND earlier.next_attempt_at > now()
  )
ORDER BY e.id
LIMIT $3;
`

const deleteEvent = `
DELETE FROM sso_events
WHERE id = $1;
`

const postponeEvent = `
UPDATE sso_events
SET attempts        = attempts + 1,
    next_attempt_at = $2
WHERE id = $1;
`

func (r *EventRepository) Deliver(ctx context.Context, app string, through *uuid.UUID, limit int, send repository.EventSender) error {
	return pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, lockAppEvents, app); err != nil {
			return fmt.Errorf("lock %s's sso events: %w", app, err)
		}

		rows, err := tx.Query(ctx, listDueAppEvents, app, through, limit)
		if err != nil {
			return fmt.Errorf("query sso events: %w", err)
		}

		due, err := pgx.CollectRows(rows, pgx.RowToStructByName[domain.Event])
		if err != nil {
			return fmt.Errorf("collect sso events: %w", err)
		}

		for _, event := range due {
			retryAt, failed := send(ctx, event)
			if failed {
				if _, err := tx.Exec(ctx, postponeEvent, event.ID, retryAt); err != nil {
					return fmt.Errorf("postpone sso event: %w", err)
				}

				return nil
			}

			if _, err := tx.Exec(ctx, deleteEvent, event.ID); err != nil {
				return fmt.Errorf("delete sso event: %w", err)
			}
		}

		return nil
	})
}
