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

type ThreadRepository struct {
	pool *pgxpool.Pool
}

func NewThreadRepository(pool *pgxpool.Pool) *ThreadRepository {
	return &ThreadRepository{pool: pool}
}

const ensureThread = `
INSERT INTO threads AS t (
    user_id,
    mailbox_id,
    external_key
)
SELECT
    m.user_id,
    m.id,
    $3
FROM mailboxes AS m
WHERE m.user_id = $1
  AND m.id = $2
ON CONFLICT (mailbox_id, external_key) DO UPDATE
SET external_key = EXCLUDED.external_key
RETURNING t.id;
`

func (r *ThreadRepository) Ensure(ctx context.Context, userID, mailboxID uuid.UUID, externalKey string) (uuid.UUID, error) {
	var id uuid.UUID

	if err := r.pool.QueryRow(ctx, ensureThread, userID, mailboxID, externalKey).Scan(&id); err != nil {
		return uuid.UUID{}, pgkit.NotFound(fmt.Errorf("ensure thread: %w", err))
	}

	return id, nil
}

const keyForMessageIDs = `
SELECT t.external_key
FROM messages AS m
JOIN threads AS t ON t.id = m.thread_id
WHERE m.user_id = $1
  AND m.mailbox_id = $2
  AND (
      m.message_id_header = ANY ($3::text[])
      OR m.in_reply_to = ANY ($3::text[])
      OR m."references" && $3::text[]
  )
ORDER BY (m.message_id_header = ANY ($3::text[])) DESC, m.received_at DESC, m.id DESC
LIMIT 1;
`

func (r *ThreadRepository) KeyForMessageIDs(ctx context.Context, userID, mailboxID uuid.UUID, messageIDHeaders []string) (string, error) {
	if len(messageIDHeaders) == 0 {
		return "", nil
	}

	return r.optionalKey(ctx, keyForMessageIDs, userID, mailboxID, messageIDHeaders)
}

const keyForSubject = `
SELECT t.external_key
FROM messages AS m
JOIN threads AS t ON t.id = m.thread_id
WHERE m.user_id = $1
  AND m.mailbox_id = $2
  AND m.received_at >= $4
  AND btrim(regexp_replace(lower(m.subject), '^\s*((re|fwd?|aw|sv)\s*:\s*)+', '')) = $3
ORDER BY m.received_at DESC, m.id DESC
LIMIT 1;
`

func (r *ThreadRepository) KeyForSubject(ctx context.Context, userID, mailboxID uuid.UUID, normalizedSubject string, since time.Time) (string, error) {
	if normalizedSubject == "" {
		return "", nil
	}

	return r.optionalKey(ctx, keyForSubject, userID, mailboxID, normalizedSubject, since)
}

func (r *ThreadRepository) optionalKey(ctx context.Context, query string, args ...any) (string, error) {
	var key string

	err := r.pool.QueryRow(ctx, query, args...).Scan(&key)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}

	if err != nil {
		return "", fmt.Errorf("find thread key: %w", err)
	}

	return key, nil
}

const unreadCounts = `
SELECT
    mb.id AS mailbox_id,
    u.threads
FROM mailboxes AS mb
CROSS JOIN LATERAL (
    SELECT count(DISTINCT m.thread_id)::integer AS threads
    FROM messages AS m
    WHERE m.user_id = $1
      AND m.mailbox_id = mb.id
      AND NOT m.is_read
      AND EXISTS (
          SELECT 1
          FROM message_folders AS mf
          JOIN folders AS f ON f.id = mf.folder_id
          WHERE mf.message_id = m.id
            AND f.role = 'inbox'
      )
) AS u
WHERE mb.user_id = $1
ORDER BY mb.position, mb.created_at, mb.id;
`

func (r *ThreadRepository) UnreadCounts(ctx context.Context, userID uuid.UUID) ([]domain.UnreadCount, error) {
	rows, err := r.pool.Query(ctx, unreadCounts, userID)
	if err != nil {
		return nil, fmt.Errorf("query unread counts: %w", err)
	}

	counts, err := pgx.CollectRows(rows, pgx.RowToStructByName[domain.UnreadCount])
	if err != nil {
		return nil, fmt.Errorf("collect unread counts: %w", err)
	}

	return counts, nil
}

const findThread = `
SELECT
    t.id,
    t.mailbox_id,
    t.external_key
FROM threads AS t
WHERE t.user_id = $1
  AND t.id = $2;
`

const threadMessages = `
SELECT` + messageColumns + `
FROM messages AS m
WHERE m.user_id = $1
  AND m.thread_id = $2
ORDER BY m.received_at, m.id;
`

const threadAttachments = `
SELECT
    a.id,
    a.message_id,
    a.external_id,
    a.filename,
    a.mime_type,
    a.size_bytes,
    a.content_id,
    a.is_inline
FROM attachments AS a
JOIN messages AS m ON m.id = a.message_id
WHERE m.user_id = $1
  AND m.thread_id = $2
ORDER BY a.id;
`

func (r *ThreadRepository) Find(ctx context.Context, userID, threadID uuid.UUID) (domain.ThreadDetail, error) {
	var detail domain.ThreadDetail

	err := r.pool.QueryRow(ctx, findThread, userID, threadID).Scan(&detail.ID, &detail.MailboxID, &detail.Key)
	if err != nil {
		return domain.ThreadDetail{}, pgkit.NotFound(fmt.Errorf("find thread: %w", err))
	}

	rows, err := r.pool.Query(ctx, threadMessages, userID, threadID)
	if err != nil {
		return domain.ThreadDetail{}, fmt.Errorf("query thread messages: %w", err)
	}

	messageRows, err := pgx.CollectRows(rows, pgx.RowToStructByName[messageRow])
	if err != nil {
		return domain.ThreadDetail{}, fmt.Errorf("collect thread messages: %w", err)
	}

	if len(messageRows) == 0 {
		return domain.ThreadDetail{}, errs.ErrNotFound
	}

	rows, err = r.pool.Query(ctx, threadAttachments, userID, threadID)
	if err != nil {
		return domain.ThreadDetail{}, fmt.Errorf("query thread attachments: %w", err)
	}

	attachmentRows, err := pgx.CollectRows(rows, pgx.RowToStructByName[attachmentRow])
	if err != nil {
		return domain.ThreadDetail{}, fmt.Errorf("collect thread attachments: %w", err)
	}

	byMessage := make(map[uuid.UUID][]domain.Attachment, len(messageRows))

	for _, attachment := range attachmentRows {
		byMessage[attachment.MessageID] = append(byMessage[attachment.MessageID], attachment.domain())
	}

	detail.Subject = messageRows[0].Subject
	detail.Messages = make([]domain.ThreadMessage, 0, len(messageRows))

	for _, row := range messageRows {
		attachments := byMessage[row.ID]
		if attachments == nil {
			attachments = []domain.Attachment{}
		}

		detail.IsStarred = detail.IsStarred || row.IsStarred
		detail.Messages = append(detail.Messages, domain.ThreadMessage{Message: row.domain(), Attachments: attachments})
	}

	return detail, nil
}

const threadMessagesWithLocations = selectMessageWithLocations + `
WHERE m.user_id = $1
  AND m.thread_id = $2
ORDER BY m.received_at, m.id;
`

func (r *ThreadRepository) Messages(ctx context.Context, userID, threadID uuid.UUID) ([]domain.MessageWithLocations, error) {
	rows, err := r.pool.Query(ctx, threadMessagesWithLocations, userID, threadID)
	if err != nil {
		return nil, fmt.Errorf("query thread messages: %w", err)
	}

	collected, err := pgx.CollectRows(rows, pgx.RowToStructByName[messageLocationRow])
	if err != nil {
		return nil, fmt.Errorf("collect thread messages: %w", err)
	}

	messages := make([]domain.MessageWithLocations, 0, len(collected))

	for _, row := range collected {
		messages = append(messages, row.domain())
	}

	return messages, nil
}
