package postgres

import (
	"context"
	"errors"
	"fmt"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/pgkit"
)

type MessageRepository struct {
	pool *pgxpool.Pool
}

func NewMessageRepository(pool *pgxpool.Pool) *MessageRepository {
	return &MessageRepository{pool: pool}
}

const selectMessageWithLocations = `
SELECT` + messageColumns + `,
    t.external_key AS thread_key,
    COALESCE(
        (
            SELECT jsonb_agg(
                jsonb_build_object('folderExternalId', f.external_id, 'role', f.role, 'uid', mf.uid)
                ORDER BY f.external_id
            )
            FROM message_folders AS mf
            JOIN folders AS f ON f.id = mf.folder_id
            WHERE mf.message_id = m.id
        ),
        '[]'::jsonb
    ) AS locations
FROM messages AS m
JOIN threads AS t ON t.id = m.thread_id
`

const upsertMessage = `
INSERT INTO messages AS m (
    user_id,
    mailbox_id,
    thread_id,
    external_id,
    message_id_header,
    in_reply_to,
    "references",
    from_name,
    from_email,
    "to",
    cc,
    reply_to,
    subject,
    snippet,
    sent_at,
    received_at,
    is_read,
    is_starred,
    has_attachments,
    size_bytes
)
SELECT
    t.user_id,
    t.mailbox_id,
    t.id,
    $4,
    $5,
    $6,
    $7,
    $8,
    $9,
    $10::jsonb,
    $11::jsonb,
    $12::jsonb,
    $13,
    $14,
    $15,
    $16,
    $17,
    $18,
    $19,
    $20
FROM threads AS t
WHERE t.user_id = $1
  AND t.mailbox_id = $2
  AND t.id = $3
ON CONFLICT (mailbox_id, external_id) DO UPDATE
SET message_id_header = EXCLUDED.message_id_header,
    in_reply_to       = EXCLUDED.in_reply_to,
    "references"      = EXCLUDED."references",
    from_name         = EXCLUDED.from_name,
    from_email        = EXCLUDED.from_email,
    "to"              = EXCLUDED."to",
    cc                = EXCLUDED.cc,
    reply_to          = EXCLUDED.reply_to,
    subject           = EXCLUDED.subject,
    snippet           = EXCLUDED.snippet,
    sent_at           = EXCLUDED.sent_at,
    received_at       = EXCLUDED.received_at,
    is_read           = EXCLUDED.is_read,
    is_starred        = EXCLUDED.is_starred,
    has_attachments   = EXCLUDED.has_attachments,
    size_bytes        = EXCLUDED.size_bytes
RETURNING m.id;
`

func (r *MessageRepository) Upsert(ctx context.Context, userID, mailboxID uuid.UUID, messages []domain.SyncedMessage) error {
	if len(messages) == 0 {
		return nil
	}

	var batch pgx.Batch

	for _, synced := range messages {
		message := synced.Message
		references := message.References

		if references == nil {
			references = []string{}
		}

		batch.Queue(upsertMessage,
			userID,
			mailboxID,
			message.ThreadID,
			message.ExternalID,
			message.MessageIDHeader,
			message.InReplyTo,
			references,
			message.FromName,
			message.FromEmail,
			newAddressList(message.To),
			newAddressList(message.Cc),
			newAddressList(message.ReplyTo),
			message.Subject,
			message.Snippet,
			message.SentAt,
			message.ReceivedAt,
			message.IsRead,
			message.IsStarred,
			message.HasAttachments,
			message.SizeBytes,
		)
	}

	results := r.pool.SendBatch(ctx, &batch)
	ids := make([]uuid.UUID, len(messages))

	for i := range messages {
		if err := results.QueryRow().Scan(&ids[i]); err != nil {
			_ = results.Close()

			return pgkit.NotFound(fmt.Errorf("upsert message: %w", err))
		}
	}

	if err := results.Close(); err != nil {
		return fmt.Errorf("close upsert batch: %w", err)
	}

	var linksBatch pgx.Batch

	queued := 0

	for i, synced := range messages {
		folderIDs, uids := folderParams(synced.Folders)

		linksBatch.Queue(setMessageFolders, userID, ids[i], folderIDs, uids)
		queued++

		if len(synced.Attachments) == 0 {
			continue
		}

		externalIDs, filenames, mimeTypes, sizes, contentIDs, inline := attachmentParams(synced.Attachments)

		linksBatch.Queue(saveAttachments, userID, ids[i], externalIDs, filenames, mimeTypes, sizes, contentIDs, inline)
		queued++
	}

	linkResults := r.pool.SendBatch(ctx, &linksBatch)

	for range queued {
		if _, err := linkResults.Exec(); err != nil {
			_ = linkResults.Close()

			return fmt.Errorf("upsert message links: %w", err)
		}
	}

	if err := linkResults.Close(); err != nil {
		return fmt.Errorf("close message links batch: %w", err)
	}

	return nil
}

func folderParams(links []domain.MessageFolderLink) ([]uuid.UUID, []*string) {
	folderIDs := make([]uuid.UUID, 0, len(links))
	uids := make([]*string, 0, len(links))

	for _, link := range links {
		folderIDs = append(folderIDs, link.FolderID)
		uids = append(uids, link.UID)
	}

	return folderIDs, uids
}

func attachmentParams(attachments []domain.Attachment) (
	[]string, []string, []string, []int64, []*string, []bool,
) {
	externalIDs := make([]string, 0, len(attachments))
	filenames := make([]string, 0, len(attachments))
	mimeTypes := make([]string, 0, len(attachments))
	sizes := make([]int64, 0, len(attachments))
	contentIDs := make([]*string, 0, len(attachments))
	inline := make([]bool, 0, len(attachments))

	for _, attachment := range attachments {
		externalIDs = append(externalIDs, attachment.ExternalID)
		filenames = append(filenames, attachment.Filename)
		mimeTypes = append(mimeTypes, attachment.MIMEType)
		sizes = append(sizes, attachment.SizeBytes)
		contentIDs = append(contentIDs, attachment.ContentID)
		inline = append(inline, attachment.IsInline)
	}

	return externalIDs, filenames, mimeTypes, sizes, contentIDs, inline
}

const setMessageFolders = `
WITH removed AS (
    DELETE FROM message_folders AS mf
    USING messages AS m
    WHERE m.id = mf.message_id
      AND m.user_id = $1
      AND mf.message_id = $2
      AND mf.folder_id <> ALL ($3::uuid[])
)
INSERT INTO message_folders (
    message_id,
    folder_id,
    uid
)
SELECT
    m.id,
    f.id,
    l.uid
FROM messages AS m
CROSS JOIN unnest($3::uuid[], $4::text[]) AS l (folder_id, uid)
JOIN folders AS f ON f.id = l.folder_id
    AND f.user_id = m.user_id
    AND f.mailbox_id = m.mailbox_id
WHERE m.user_id = $1
  AND m.id = $2
ON CONFLICT (message_id, folder_id) DO UPDATE
SET uid = EXCLUDED.uid;
`

func (r *MessageRepository) setFolders(ctx context.Context, userID, messageID uuid.UUID, links []domain.MessageFolderLink) error {
	folderIDs, uids := folderParams(links)

	if _, err := r.pool.Exec(ctx, setMessageFolders, userID, messageID, folderIDs, uids); err != nil {
		return fmt.Errorf("set message folders: %w", err)
	}

	return nil
}

const saveAttachments = `
INSERT INTO attachments AS a (
    message_id,
    external_id,
    filename,
    mime_type,
    size_bytes,
    content_id,
    is_inline
)
SELECT
    m.id,
    t.external_id,
    t.filename,
    t.mime_type,
    t.size_bytes,
    t.content_id,
    t.is_inline
FROM messages AS m
CROSS JOIN unnest($3::text[], $4::text[], $5::text[], $6::bigint[], $7::text[], $8::boolean[])
    AS t (external_id, filename, mime_type, size_bytes, content_id, is_inline)
WHERE m.user_id = $1
  AND m.id = $2
ON CONFLICT (message_id, external_id) DO UPDATE
SET filename   = EXCLUDED.filename,
    mime_type  = EXCLUDED.mime_type,
    size_bytes = EXCLUDED.size_bytes,
    content_id = EXCLUDED.content_id,
    is_inline  = EXCLUDED.is_inline;
`

func (r *MessageRepository) SaveAttachments(ctx context.Context, userID, messageID uuid.UUID, attachments []domain.Attachment) error {
	if len(attachments) == 0 {
		return nil
	}

	externalIDs, filenames, mimeTypes, sizes, contentIDs, inline := attachmentParams(attachments)

	_, err := r.pool.Exec(ctx, saveAttachments, userID, messageID, externalIDs, filenames, mimeTypes, sizes, contentIDs, inline)
	if err != nil {
		return fmt.Errorf("save attachments: %w", err)
	}

	return nil
}

const listMessageExternalIDs = `
SELECT external_id
FROM messages
WHERE user_id = $1
  AND mailbox_id = $2;
`

func (r *MessageRepository) ListExternalIDs(ctx context.Context, userID, mailboxID uuid.UUID) ([]string, error) {
	rows, err := r.pool.Query(ctx, listMessageExternalIDs, userID, mailboxID)
	if err != nil {
		return nil, fmt.Errorf("list message external ids: %w", err)
	}

	ids, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, fmt.Errorf("collect message external ids: %w", err)
	}

	return ids, nil
}

const applyMessageFlags = `
UPDATE messages
SET is_read    = COALESCE($4, is_read),
    is_starred = COALESCE($5, is_starred)
WHERE user_id = $1
  AND mailbox_id = $2
  AND external_id = $3
RETURNING id;
`

func (r *MessageRepository) ApplyFlags(ctx context.Context, userID, mailboxID uuid.UUID, updates []domain.FlagUpdate) error {
	for _, update := range updates {
		var id uuid.UUID

		err := r.pool.QueryRow(ctx, applyMessageFlags, userID, mailboxID, update.ExternalID, update.IsRead, update.IsStarred).Scan(&id)
		if err != nil {
			if errors.Is(pgkit.NotFound(err), errs.ErrNotFound) {
				continue
			}

			return fmt.Errorf("apply message flags: %w", err)
		}

		if update.Folders == nil {
			continue
		}

		if err := r.setFolders(ctx, userID, id, update.Folders); err != nil {
			return err
		}
	}

	return nil
}

const deleteMessagesByExternalIDs = `
DELETE FROM messages
WHERE user_id = $1
  AND mailbox_id = $2
  AND external_id = ANY ($3::text[]);
`

const deleteMessagesExcept = `
DELETE FROM messages
WHERE user_id = $1
  AND mailbox_id = $2
  AND external_id <> ALL ($3::text[]);
`

const deleteOrphanThreads = `
DELETE FROM threads AS t
WHERE t.user_id = $1
  AND t.mailbox_id = $2
  AND t.created_at < now() - interval '1 minute'
  AND NOT EXISTS (
      SELECT 1
      FROM messages AS m
      WHERE m.thread_id = t.id
  );
`

func (r *MessageRepository) DeleteByExternalIDs(ctx context.Context, userID, mailboxID uuid.UUID, externalIDs []string) error {
	if len(externalIDs) == 0 {
		return nil
	}

	return r.deleteMessages(ctx, deleteMessagesByExternalIDs, userID, mailboxID, externalIDs)
}

func (r *MessageRepository) DeleteExcept(ctx context.Context, userID, mailboxID uuid.UUID, keepExternalIDs []string) error {
	if keepExternalIDs == nil {
		keepExternalIDs = []string{}
	}

	return r.deleteMessages(ctx, deleteMessagesExcept, userID, mailboxID, keepExternalIDs)
}

func (r *MessageRepository) deleteMessages(ctx context.Context, query string, userID, mailboxID uuid.UUID, externalIDs []string) error {
	if _, err := r.pool.Exec(ctx, query, userID, mailboxID, externalIDs); err != nil {
		return fmt.Errorf("delete messages: %w", err)
	}

	if _, err := r.pool.Exec(ctx, deleteOrphanThreads, userID, mailboxID); err != nil {
		return fmt.Errorf("delete orphan threads: %w", err)
	}

	return nil
}

const findMessage = selectMessageWithLocations + `
WHERE m.user_id = $1
  AND m.id = $2;
`

func (r *MessageRepository) Find(ctx context.Context, userID, messageID uuid.UUID) (domain.MessageWithLocations, error) {
	rows, err := r.pool.Query(ctx, findMessage, userID, messageID)
	if err != nil {
		return domain.MessageWithLocations{}, fmt.Errorf("query message: %w", err)
	}

	row, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[messageLocationRow])
	if err != nil {
		return domain.MessageWithLocations{}, pgkit.NotFound(fmt.Errorf("collect message: %w", err))
	}

	return row.domain(), nil
}

const selectAttachment = `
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
`

const listAttachments = selectAttachment + `
WHERE m.user_id = $1
  AND a.message_id = $2
ORDER BY a.id;
`

func (r *MessageRepository) Attachments(ctx context.Context, userID, messageID uuid.UUID) ([]domain.Attachment, error) {
	rows, err := r.pool.Query(ctx, listAttachments, userID, messageID)
	if err != nil {
		return nil, fmt.Errorf("query attachments: %w", err)
	}

	collected, err := pgx.CollectRows(rows, pgx.RowToStructByName[attachmentRow])
	if err != nil {
		return nil, fmt.Errorf("collect attachments: %w", err)
	}

	attachments := make([]domain.Attachment, 0, len(collected))

	for _, row := range collected {
		attachments = append(attachments, row.domain())
	}

	return attachments, nil
}

const findAttachment = selectAttachment + `
WHERE m.user_id = $1
  AND a.message_id = $2
  AND a.id = $3;
`

func (r *MessageRepository) FindAttachment(ctx context.Context, userID, messageID, attachmentID uuid.UUID) (domain.Attachment, error) {
	rows, err := r.pool.Query(ctx, findAttachment, userID, messageID, attachmentID)
	if err != nil {
		return domain.Attachment{}, fmt.Errorf("query attachment: %w", err)
	}

	row, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[attachmentRow])
	if err != nil {
		return domain.Attachment{}, pgkit.NotFound(fmt.Errorf("collect attachment: %w", err))
	}

	return row.domain(), nil
}

const setThreadFlags = `
UPDATE messages
SET is_read    = COALESCE($3, is_read),
    is_starred = COALESCE($4, is_starred)
WHERE user_id = $1
  AND thread_id = $2;
`

func (r *MessageRepository) SetThreadFlags(ctx context.Context, userID, threadID uuid.UUID, change domain.ThreadChange) error {
	tag, err := r.pool.Exec(ctx, setThreadFlags, userID, threadID, change.Read, change.Starred)
	if err != nil {
		return fmt.Errorf("set thread flags: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return errs.ErrNotFound
	}

	return nil
}

const moveThread = `
WITH removed AS (
    DELETE FROM message_folders AS mf
    USING messages AS m
    WHERE m.id = mf.message_id
      AND m.user_id = $1
      AND m.thread_id = $2
      AND mf.folder_id = ANY ($3::uuid[])
)
INSERT INTO message_folders (
    message_id,
    folder_id
)
SELECT
    m.id,
    f.id
FROM messages AS m
JOIN folders AS f ON f.id = $4::uuid
    AND f.user_id = m.user_id
    AND f.mailbox_id = m.mailbox_id
WHERE m.user_id = $1
  AND m.thread_id = $2
ON CONFLICT (message_id, folder_id) DO NOTHING;
`

func (r *MessageRepository) MoveThread(ctx context.Context, userID, threadID uuid.UUID, from []uuid.UUID, to *uuid.UUID) error {
	if from == nil {
		from = []uuid.UUID{}
	}

	if _, err := r.pool.Exec(ctx, moveThread, userID, threadID, from, to); err != nil {
		return fmt.Errorf("move thread: %w", err)
	}

	return nil
}
