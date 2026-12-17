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
	"github.com/tahminator/forthepeople/internal/pgkit"
)

const duplicateMailbox = "this mailbox is already connected"

type MailboxRepository struct {
	pool *pgxpool.Pool
}

func NewMailboxRepository(pool *pgxpool.Pool) *MailboxRepository {
	return &MailboxRepository{pool: pool}
}

const selectMailbox = `
SELECT
    m.id,
    m.user_id,
    m.kind,
    m.email,
    m.display_name,
    m.sender_name,
    m.color,
    m.position,
    m.status,
    m.google_sub,
    m.google_hosted_domain,
    m.refresh_token_ciphertext,
    m.imap_host,
    m.imap_port,
    m.imap_security,
    m.smtp_host,
    m.smtp_port,
    m.smtp_security,
    m.username,
    m.password_ciphertext,
    m.last_synced_at,
    m.last_error,
    m.created_at,
    COALESCE(u.default_mailbox_id = m.id, false) AS is_default
FROM mailboxes AS m
JOIN users AS u ON u.id = m.user_id
`

const listMailboxes = selectMailbox + `
WHERE m.user_id = $1
ORDER BY m.position, m.created_at, m.id;
`

func (r *MailboxRepository) List(ctx context.Context, userID uuid.UUID) ([]domain.Mailbox, error) {
	rows, err := r.pool.Query(ctx, listMailboxes, userID)
	if err != nil {
		return nil, fmt.Errorf("query mailboxes: %w", err)
	}

	mailboxes, err := pgx.CollectRows(rows, pgx.RowToStructByName[domain.Mailbox])
	if err != nil {
		return nil, fmt.Errorf("collect mailboxes: %w", err)
	}

	return mailboxes, nil
}

const findMailbox = selectMailbox + `
WHERE m.user_id = $1
  AND m.id = $2;
`

func (r *MailboxRepository) Find(ctx context.Context, userID, id uuid.UUID) (domain.Mailbox, error) {
	return r.findOne(ctx, findMailbox, userID, id)
}

const findMailboxByEmail = selectMailbox + `
WHERE m.user_id = $1
  AND lower(m.email) = lower($2);
`

func (r *MailboxRepository) FindByEmail(ctx context.Context, userID uuid.UUID, email string) (domain.Mailbox, error) {
	return r.findOne(ctx, findMailboxByEmail, userID, email)
}

const createMailbox = `
INSERT INTO mailboxes (
    id,
    user_id,
    kind,
    email,
    display_name,
    color,
    position,
    google_sub,
    google_hosted_domain,
    refresh_token_ciphertext,
    imap_host,
    imap_port,
    imap_security,
    smtp_host,
    smtp_port,
    smtp_security,
    username,
    password_ciphertext
)
SELECT
    $1,
    $2,
    $3,
    $4,
    $5,
    $6,
    COALESCE((
        SELECT max(p.position) + 1
        FROM mailboxes AS p
        WHERE p.user_id = $2
    ), 0),
    $7,
    $8,
    $9,
    $10,
    $11,
    $12,
    $13,
    $14,
    $15,
    $16,
    $17
WHERE (
    SELECT count(*)
    FROM mailboxes AS c
    WHERE c.user_id = $2
) < $18
RETURNING id;
`

const setDefaultMailboxIfUnset = `
UPDATE users
SET default_mailbox_id = $2
WHERE id = $1
  AND default_mailbox_id IS NULL;
`

func (r *MailboxRepository) Create(ctx context.Context, userID uuid.UUID, mailbox domain.NewMailbox, limit int) (domain.Mailbox, error) {
	credentials := mailbox.Credentials

	var id uuid.UUID

	err := r.pool.QueryRow(
		ctx,
		createMailbox,
		mailbox.ID,
		userID,
		mailbox.Kind,
		mailbox.Email,
		mailbox.DisplayName,
		mailbox.Color,
		credentials.GoogleSub,
		credentials.GoogleHostedDomain,
		credentials.RefreshTokenCiphertext,
		credentials.IMAPHost,
		credentials.IMAPPort,
		credentials.IMAPSecurity,
		credentials.SMTPHost,
		credentials.SMTPPort,
		credentials.SMTPSecurity,
		credentials.Username,
		credentials.PasswordCiphertext,
		limit,
	).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Mailbox{}, domain.ErrMailboxLimit
	}

	if err != nil {
		return domain.Mailbox{}, pgkit.Conflict(fmt.Errorf("create mailbox: %w", err), duplicateMailbox)
	}

	if _, err := r.pool.Exec(ctx, setDefaultMailboxIfUnset, userID, id); err != nil {
		return domain.Mailbox{}, fmt.Errorf("set default mailbox: %w", err)
	}

	return r.Find(ctx, userID, id)
}

const updateMailbox = `
UPDATE mailboxes
SET display_name = CASE WHEN $3::boolean THEN NULLIF($4, '') ELSE display_name END,
    sender_name  = CASE WHEN $5::boolean THEN NULLIF($6, '') ELSE sender_name END,
    color        = COALESCE($7, color),
    position     = COALESCE($8, position)
WHERE user_id = $1
  AND id = $2;
`

func (r *MailboxRepository) Update(ctx context.Context, userID, id uuid.UUID, update domain.MailboxUpdate) (domain.Mailbox, error) {
	tag, err := r.pool.Exec(
		ctx,
		updateMailbox,
		userID,
		id,
		update.DisplayName != nil,
		update.DisplayName,
		update.SenderName != nil,
		update.SenderName,
		update.Color,
		update.Position,
	)
	if err != nil {
		return domain.Mailbox{}, fmt.Errorf("update mailbox: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return domain.Mailbox{}, errs.ErrNotFound
	}

	return r.Find(ctx, userID, id)
}

const reorderMailboxes = `
UPDATE mailboxes AS m
SET position = v.pos::integer - 1
FROM unnest($2::uuid[]) WITH ORDINALITY AS v(id, pos)
WHERE m.user_id = $1
  AND m.id = v.id;
`

func (r *MailboxRepository) Reorder(ctx context.Context, userID uuid.UUID, ids []uuid.UUID) error {
	if _, err := r.pool.Exec(ctx, reorderMailboxes, userID, ids); err != nil {
		return fmt.Errorf("reorder mailboxes: %w", err)
	}

	return nil
}

const reconnectMailbox = `
UPDATE mailboxes
SET status                   = 'active',
    last_error               = NULL,
    google_sub               = COALESCE($3, google_sub),
    google_hosted_domain     = COALESCE($4, google_hosted_domain),
    refresh_token_ciphertext = COALESCE($5, refresh_token_ciphertext),
    imap_host                = COALESCE($6, imap_host),
    imap_port                = COALESCE($7, imap_port),
    imap_security            = COALESCE($8, imap_security),
    smtp_host                = COALESCE($9, smtp_host),
    smtp_port                = COALESCE($10, smtp_port),
    smtp_security            = COALESCE($11, smtp_security),
    username                 = COALESCE($12, username),
    password_ciphertext      = COALESCE($13, password_ciphertext)
WHERE user_id = $1
  AND id = $2;
`

func (r *MailboxRepository) Reconnect(ctx context.Context, userID, id uuid.UUID, credentials domain.MailboxCredentials) (domain.Mailbox, error) {
	tag, err := r.pool.Exec(
		ctx,
		reconnectMailbox,
		userID,
		id,
		credentials.GoogleSub,
		credentials.GoogleHostedDomain,
		credentials.RefreshTokenCiphertext,
		credentials.IMAPHost,
		credentials.IMAPPort,
		credentials.IMAPSecurity,
		credentials.SMTPHost,
		credentials.SMTPPort,
		credentials.SMTPSecurity,
		credentials.Username,
		credentials.PasswordCiphertext,
	)
	if err != nil {
		return domain.Mailbox{}, fmt.Errorf("reconnect mailbox: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return domain.Mailbox{}, errs.ErrNotFound
	}

	return r.Find(ctx, userID, id)
}

const setDefaultMailbox = `
UPDATE users AS u
SET default_mailbox_id = $2
WHERE u.id = $1
  AND (
    $2::uuid IS NULL
    OR EXISTS (
        SELECT 1
        FROM mailboxes AS m
        WHERE m.user_id = $1
          AND m.id = $2
    )
  );
`

func (r *MailboxRepository) SetDefault(ctx context.Context, userID uuid.UUID, id *uuid.UUID) error {
	tag, err := r.pool.Exec(ctx, setDefaultMailbox, userID, id)
	if err != nil {
		return fmt.Errorf("set default mailbox: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return errs.ErrNotFound
	}

	return nil
}

const deleteMailbox = `
DELETE FROM mailboxes
WHERE user_id = $1
  AND id = $2;
`

func (r *MailboxRepository) Delete(ctx context.Context, userID, id uuid.UUID) error {
	tag, err := r.pool.Exec(ctx, deleteMailbox, userID, id)
	if err != nil {
		return fmt.Errorf("delete mailbox: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return errs.ErrNotFound
	}

	return nil
}

func (r *MailboxRepository) findOne(ctx context.Context, query string, args ...any) (domain.Mailbox, error) {
	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return domain.Mailbox{}, fmt.Errorf("query mailbox: %w", err)
	}

	mailbox, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[domain.Mailbox])
	if err != nil {
		return domain.Mailbox{}, pgkit.NotFound(err)
	}

	return mailbox, nil
}

const setMailboxSyncResult = `
UPDATE mailboxes
SET status         = $3,
    last_error     = $4,
    last_synced_at = COALESCE($5, last_synced_at)
WHERE user_id = $1
  AND id = $2;
`

func (r *MailboxRepository) SetSyncResult(ctx context.Context, userID, id uuid.UUID, result domain.SyncResult) error {
	tag, err := r.pool.Exec(ctx, setMailboxSyncResult, userID, id, result.Status, result.LastError, result.SyncedAt)
	if err != nil {
		return fmt.Errorf("set mailbox sync result: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return errs.ErrNotFound
	}

	return nil
}

const listSyncableMailboxes = selectMailbox + `
WHERE m.status <> 'needs_reauth'
  AND u.terms_accepted_at >= $1
ORDER BY m.user_id, m.position, m.created_at, m.id;
`

func (r *MailboxRepository) ListSyncable(ctx context.Context, termsAcceptedSince time.Time) ([]domain.Mailbox, error) {
	rows, err := r.pool.Query(ctx, listSyncableMailboxes, termsAcceptedSince)
	if err != nil {
		return nil, fmt.Errorf("query syncable mailboxes: %w", err)
	}

	mailboxes, err := pgx.CollectRows(rows, pgx.RowToStructByName[domain.Mailbox])
	if err != nil {
		return nil, fmt.Errorf("collect syncable mailboxes: %w", err)
	}

	return mailboxes, nil
}
