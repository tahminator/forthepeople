package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/tahminator/forthepeople/apps/cal/internal/domain"
	"github.com/tahminator/forthepeople/internal/errs"
)

type EventNotificationRepository struct {
	pool *pgxpool.Pool
}

func NewEventNotificationRepository(pool *pgxpool.Pool) *EventNotificationRepository {
	return &EventNotificationRepository{pool: pool}
}

const selectNotificationPreferences = `
SELECT
    u.push_previews,
    u.reminder_minutes
FROM users AS u
WHERE u.id = $1;
`

const listAccountNotifications = `
SELECT
    a.id AS account_id,
    a.notify
FROM accounts AS a
WHERE a.user_id = $1
ORDER BY a.position, a.created_at, a.id;
`

func (r *EventNotificationRepository) Settings(ctx context.Context, userID uuid.UUID) (domain.EventNotificationSettings, error) {
	var settings domain.EventNotificationSettings

	err := r.pool.QueryRow(ctx, selectNotificationPreferences, userID).Scan(&settings.ShowPreviews, &settings.ReminderMinutes)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.EventNotificationSettings{}, errs.ErrNotFound
	}

	if err != nil {
		return domain.EventNotificationSettings{}, fmt.Errorf("query notification settings: %w", err)
	}

	rows, err := r.pool.Query(ctx, listAccountNotifications, userID)
	if err != nil {
		return domain.EventNotificationSettings{}, fmt.Errorf("query account notifications: %w", err)
	}

	settings.Accounts, err = pgx.CollectRows(rows, pgx.RowToStructByName[domain.AccountNotification])
	if err != nil {
		return domain.EventNotificationSettings{}, fmt.Errorf("collect account notifications: %w", err)
	}

	return settings, nil
}

const updatePushPreviews = `
UPDATE users
SET push_previews = $2
WHERE id = $1;
`

func (r *EventNotificationRepository) SetShowPreviews(ctx context.Context, userID uuid.UUID, showPreviews bool) error {
	return r.updateUser(ctx, updatePushPreviews, userID, showPreviews)
}

const updateReminderMinutes = `
UPDATE users
SET reminder_minutes = $2
WHERE id = $1;
`

func (r *EventNotificationRepository) SetReminderMinutes(ctx context.Context, userID uuid.UUID, minutes *int) error {
	return r.updateUser(ctx, updateReminderMinutes, userID, minutes)
}

func (r *EventNotificationRepository) updateUser(ctx context.Context, query string, userID uuid.UUID, value any) error {
	tag, err := r.pool.Exec(ctx, query, userID, value)
	if err != nil {
		return fmt.Errorf("update notification settings: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return errs.ErrNotFound
	}

	return nil
}

const updateAccountNotify = `
UPDATE accounts
SET notify = $3
WHERE user_id = $1
  AND id = $2;
`

func (r *EventNotificationRepository) SetAccountNotify(ctx context.Context, userID, accountID uuid.UUID, notify bool) error {
	tag, err := r.pool.Exec(ctx, updateAccountNotify, userID, accountID, notify)
	if err != nil {
		return fmt.Errorf("update account notify: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return errs.ErrNotFound
	}

	return nil
}

const lockAccountForNotify = `
SELECT
    a.email,
    a.notify,
    a.notified_through,
    u.push_previews
FROM accounts AS a
JOIN users AS u ON u.id = a.user_id
WHERE a.user_id = $1
  AND a.id = $2
FOR UPDATE OF a;
`

const baselineAccountNotifiedThrough = `
UPDATE accounts
SET notified_through = COALESCE(
    (
        SELECT max(e.created_at)
        FROM events AS e
        WHERE e.account_id = $1
    ),
    now()
)
WHERE id = $1;
`

const selectNewInvitations = `
SELECT` + eventColumns + `
FROM events AS e
WHERE e.account_id = $1
  AND e.user_id = $2
  AND e.created_at > $3
  AND e.self_status = 'needs-action'
  AND e.status <> 'cancelled'
  AND e.end_at > now()
  AND lower(COALESCE(e.organizer ->> 'email', '')) <> lower($4)
  AND NOT e.attendees @> '[{"self": true, "organizer": true}]'::jsonb
ORDER BY e.start_at, e.id;
`

const advanceAccountNotifiedThrough = `
UPDATE accounts
SET notified_through = COALESCE(
    (
        SELECT max(e.created_at)
        FROM events AS e
        WHERE e.account_id = $1
          AND e.created_at > $2
    ),
    $2
)
WHERE id = $1;
`

func (r *EventNotificationRepository) ClaimInvitations(ctx context.Context, userID, accountID uuid.UUID) (domain.InvitationClaim, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return domain.InvitationClaim{}, fmt.Errorf("begin invitation claim: %w", err)
	}

	defer func() {
		_ = tx.Rollback(ctx)
	}()

	var (
		claim           domain.InvitationClaim
		notifiedThrough *time.Time
	)

	err = tx.QueryRow(ctx, lockAccountForNotify, userID, accountID).Scan(&claim.AccountEmail, &claim.Notify, &notifiedThrough, &claim.ShowPreviews)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.InvitationClaim{}, errs.ErrNotFound
	}

	if err != nil {
		return domain.InvitationClaim{}, fmt.Errorf("lock account for notification: %w", err)
	}

	if notifiedThrough == nil {
		claim.Baseline = true

		if _, err := tx.Exec(ctx, baselineAccountNotifiedThrough, accountID); err != nil {
			return domain.InvitationClaim{}, fmt.Errorf("baseline notified through: %w", err)
		}

		if err := tx.Commit(ctx); err != nil {
			return domain.InvitationClaim{}, fmt.Errorf("commit invitation baseline: %w", err)
		}

		return claim, nil
	}

	rows, err := tx.Query(ctx, selectNewInvitations, accountID, userID, *notifiedThrough, claim.AccountEmail)
	if err != nil {
		return domain.InvitationClaim{}, fmt.Errorf("query new invitations: %w", err)
	}

	collected, err := pgx.CollectRows(rows, pgx.RowToStructByName[eventRow])
	if err != nil {
		return domain.InvitationClaim{}, fmt.Errorf("collect new invitations: %w", err)
	}

	claim.Events = eventsFromRows(collected)

	if _, err := tx.Exec(ctx, advanceAccountNotifiedThrough, accountID, *notifiedThrough); err != nil {
		return domain.InvitationClaim{}, fmt.Errorf("advance notified through: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return domain.InvitationClaim{}, fmt.Errorf("commit invitation claim: %w", err)
	}

	return claim, nil
}

const countPendingInvitations = `
SELECT
    count(DISTINCT (e.calendar_id, COALESCE(e.recurring_event_id, e.external_id)))
FROM events AS e
WHERE e.user_id = $1
  AND e.self_status = 'needs-action'
  AND e.status <> 'cancelled'
  AND e.end_at > now()
  AND NOT e.attendees @> '[{"self": true, "organizer": true}]'::jsonb;
`

func (r *EventNotificationRepository) PendingInvitationCount(ctx context.Context, userID uuid.UUID) (int, error) {
	var pending int

	if err := r.pool.QueryRow(ctx, countPendingInvitations, userID).Scan(&pending); err != nil {
		return 0, fmt.Errorf("count pending invitations: %w", err)
	}

	return pending, nil
}

const claimReminders = `
UPDATE events AS e
SET reminded_at = $1
FROM calendars AS c,
     accounts AS a,
     users AS u
WHERE c.id = e.calendar_id
  AND a.id = e.account_id
  AND u.id = e.user_id
  AND e.reminded_at IS NULL
  AND NOT e.all_day
  AND e.status <> 'cancelled'
  AND COALESCE(e.self_status, '') <> 'declined'
  AND c.visible
  AND a.notify
  AND u.reminder_minutes IS NOT NULL
  AND e.start_at <= $1::timestamptz + make_interval(mins => u.reminder_minutes)
  AND e.start_at > $2
RETURNING` + eventColumns + `,
    e.start_at >= $3 AS send,
    a.email AS account_email,
    u.push_previews AS show_previews,
    u.reminder_minutes;
`

type reminderRow struct {
	eventRow
	Send            bool   `db:"send"`
	AccountEmail    string `db:"account_email"`
	ShowPreviews    bool   `db:"show_previews"`
	ReminderMinutes int    `db:"reminder_minutes"`
}

func (r *EventNotificationRepository) ClaimReminders(ctx context.Context, now time.Time, grace, late time.Duration) ([]domain.ReminderClaim, error) {
	rows, err := r.pool.Query(ctx, claimReminders, now, now.Add(-grace), now.Add(-late))
	if err != nil {
		return nil, fmt.Errorf("claim reminders: %w", err)
	}

	collected, err := pgx.CollectRows(rows, pgx.RowToStructByName[reminderRow])
	if err != nil {
		return nil, fmt.Errorf("collect reminders: %w", err)
	}

	claims := make([]domain.ReminderClaim, 0, len(collected))

	for _, row := range collected {
		claims = append(claims, domain.ReminderClaim{
			Event:           row.domain(),
			Send:            row.Send,
			AccountEmail:    row.AccountEmail,
			ShowPreviews:    row.ShowPreviews,
			ReminderMinutes: row.ReminderMinutes,
		})
	}

	return claims, nil
}
