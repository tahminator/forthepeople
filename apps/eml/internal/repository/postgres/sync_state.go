package postgres

import (
	"context"
	"fmt"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/pgkit"
)

type SyncStateRepository struct {
	pool *pgxpool.Pool
}

func NewSyncStateRepository(pool *pgxpool.Pool) *SyncStateRepository {
	return &SyncStateRepository{pool: pool}
}

const findSyncState = `
SELECT
    s.mailbox_id,
    s.history_id,
    s.window_started_at,
    s.synced_at
FROM mailbox_sync_states AS s
JOIN mailboxes AS m ON m.id = s.mailbox_id
WHERE m.user_id = $1
  AND s.mailbox_id = $2;
`

func (r *SyncStateRepository) Find(ctx context.Context, userID, mailboxID uuid.UUID) (domain.MailboxSyncState, error) {
	rows, err := r.pool.Query(ctx, findSyncState, userID, mailboxID)
	if err != nil {
		return domain.MailboxSyncState{}, fmt.Errorf("query sync state: %w", err)
	}

	state, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[domain.MailboxSyncState])
	if err != nil {
		return domain.MailboxSyncState{}, pgkit.NotFound(err)
	}

	return state, nil
}

const saveSyncState = `
INSERT INTO mailbox_sync_states (
    mailbox_id,
    history_id,
    window_started_at,
    synced_at
)
SELECT
    m.id,
    $3,
    $4,
    $5
FROM mailboxes AS m
WHERE m.user_id = $1
  AND m.id = $2
ON CONFLICT (mailbox_id) DO UPDATE
SET history_id        = EXCLUDED.history_id,
    window_started_at = EXCLUDED.window_started_at,
    synced_at         = EXCLUDED.synced_at;
`

func (r *SyncStateRepository) Save(ctx context.Context, userID uuid.UUID, state domain.MailboxSyncState) error {
	tag, err := r.pool.Exec(ctx, saveSyncState, userID, state.MailboxID, state.HistoryID, state.WindowStartedAt, state.SyncedAt)
	if err != nil {
		return fmt.Errorf("save sync state: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return errs.ErrNotFound
	}

	return nil
}
