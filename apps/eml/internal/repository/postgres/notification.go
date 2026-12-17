package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/internal/errs"
)

type NotificationRepository struct {
	pool *pgxpool.Pool
}

func NewNotificationRepository(pool *pgxpool.Pool) *NotificationRepository {
	return &NotificationRepository{pool: pool}
}

const selectShowPreviews = `
SELECT
    u.push_previews
FROM users AS u
WHERE u.id = $1;
`

const listMailboxNotifications = `
SELECT
    m.id AS mailbox_id,
    m.notify
FROM mailboxes AS m
WHERE m.user_id = $1
ORDER BY m.position, m.created_at, m.id;
`

func (r *NotificationRepository) Settings(ctx context.Context, userID uuid.UUID) (domain.NotificationSettings, error) {
	var settings domain.NotificationSettings

	err := r.pool.QueryRow(ctx, selectShowPreviews, userID).Scan(&settings.ShowPreviews)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.NotificationSettings{}, errs.ErrNotFound
	}

	if err != nil {
		return domain.NotificationSettings{}, fmt.Errorf("query notification settings: %w", err)
	}

	rows, err := r.pool.Query(ctx, listMailboxNotifications, userID)
	if err != nil {
		return domain.NotificationSettings{}, fmt.Errorf("query mailbox notifications: %w", err)
	}

	settings.Mailboxes, err = pgx.CollectRows(rows, pgx.RowToStructByName[domain.MailboxNotification])
	if err != nil {
		return domain.NotificationSettings{}, fmt.Errorf("collect mailbox notifications: %w", err)
	}

	return settings, nil
}

const updateShowPreviews = `
UPDATE users
SET push_previews = $2
WHERE id = $1;
`

func (r *NotificationRepository) SetShowPreviews(ctx context.Context, userID uuid.UUID, showPreviews bool) error {
	_, err := r.pool.Exec(ctx, updateShowPreviews, userID, showPreviews)
	if err != nil {
		return fmt.Errorf("update show previews: %w", err)
	}

	return nil
}

const updateMailboxNotify = `
UPDATE mailboxes
SET notify = $3
WHERE user_id = $1
  AND id = $2;
`

func (r *NotificationRepository) SetMailboxNotify(ctx context.Context, userID, mailboxID uuid.UUID, notify bool) error {
	tag, err := r.pool.Exec(ctx, updateMailboxNotify, userID, mailboxID, notify)
	if err != nil {
		return fmt.Errorf("update mailbox notify: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return errs.ErrNotFound
	}

	return nil
}

const lockMailboxForNotify = `
SELECT
    m.email,
    m.notify,
    m.notified_through,
    u.push_previews
FROM mailboxes AS m
JOIN users AS u ON u.id = m.user_id
WHERE m.user_id = $1
  AND m.id = $2
FOR UPDATE OF m;
`

const baselineNotifiedThrough = `
UPDATE mailboxes
SET notified_through = COALESCE(
    (
        SELECT max(msg.created_at)
        FROM messages AS msg
        WHERE msg.mailbox_id = $1
    ),
    now()
)
WHERE id = $1;
`

const selectNewInboxMail = `
SELECT
    msg.thread_id,
    msg.from_name,
    msg.from_email,
    msg.subject,
    msg.received_at,
    msg.is_read
FROM messages AS msg
WHERE msg.mailbox_id = $1
  AND msg.user_id = $2
  AND msg.created_at > $3
  AND EXISTS (
      SELECT 1
      FROM message_folders AS mf
      JOIN folders AS f ON f.id = mf.folder_id
      WHERE mf.message_id = msg.id
        AND f.role = 'inbox'
  )
ORDER BY msg.received_at DESC, msg.id DESC;
`

const advanceNotifiedThrough = `
UPDATE mailboxes
SET notified_through = COALESCE(
    (
        SELECT max(msg.created_at)
        FROM messages AS msg
        WHERE msg.mailbox_id = $1
          AND msg.created_at > $2
    ),
    $2
)
WHERE id = $1;
`

func (r *NotificationRepository) ClaimNewMail(ctx context.Context, userID, mailboxID uuid.UUID) (domain.NewMailClaim, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return domain.NewMailClaim{}, fmt.Errorf("begin notification claim: %w", err)
	}

	defer func() {
		_ = tx.Rollback(ctx)
	}()

	var (
		claim           domain.NewMailClaim
		notifiedThrough *time.Time
	)

	err = tx.QueryRow(ctx, lockMailboxForNotify, userID, mailboxID).Scan(&claim.MailboxEmail, &claim.Notify, &notifiedThrough, &claim.ShowPreviews)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.NewMailClaim{}, errs.ErrNotFound
	}

	if err != nil {
		return domain.NewMailClaim{}, fmt.Errorf("lock mailbox for notification: %w", err)
	}

	if notifiedThrough == nil {
		claim.Baseline = true

		if _, err := tx.Exec(ctx, baselineNotifiedThrough, mailboxID); err != nil {
			return domain.NewMailClaim{}, fmt.Errorf("baseline notified through: %w", err)
		}

		if err := tx.Commit(ctx); err != nil {
			return domain.NewMailClaim{}, fmt.Errorf("commit notification baseline: %w", err)
		}

		return claim, nil
	}

	rows, err := tx.Query(ctx, selectNewInboxMail, mailboxID, userID, *notifiedThrough)
	if err != nil {
		return domain.NewMailClaim{}, fmt.Errorf("query new inbox mail: %w", err)
	}

	claim.Messages, err = pgx.CollectRows(rows, pgx.RowToStructByName[domain.NewMail])
	if err != nil {
		return domain.NewMailClaim{}, fmt.Errorf("collect new inbox mail: %w", err)
	}

	if _, err := tx.Exec(ctx, advanceNotifiedThrough, mailboxID, *notifiedThrough); err != nil {
		return domain.NewMailClaim{}, fmt.Errorf("advance notified through: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return domain.NewMailClaim{}, fmt.Errorf("commit notification claim: %w", err)
	}

	return claim, nil
}

const countUnreadInboxThreads = `
SELECT
    count(DISTINCT msg.thread_id)
FROM messages AS msg
WHERE msg.user_id = $1
  AND NOT msg.is_read
  AND EXISTS (
      SELECT 1
      FROM message_folders AS mf
      JOIN folders AS f ON f.id = mf.folder_id
      WHERE mf.message_id = msg.id
        AND f.role = 'inbox'
  );
`

func (r *NotificationRepository) UnreadInboxThreads(ctx context.Context, userID uuid.UUID) (int, error) {
	var count int

	if err := r.pool.QueryRow(ctx, countUnreadInboxThreads, userID).Scan(&count); err != nil {
		return 0, fmt.Errorf("count unread inbox threads: %w", err)
	}

	return count, nil
}
