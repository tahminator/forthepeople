package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/pgkit"
)

type DraftRepository struct {
	pool *pgxpool.Pool
}

func NewDraftRepository(pool *pgxpool.Pool) *DraftRepository {
	return &DraftRepository{pool: pool}
}

type draftAddress struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

func encodeDraftAddresses(addresses []domain.Address) ([]byte, error) {
	rows := make([]draftAddress, 0, len(addresses))

	for _, address := range addresses {
		rows = append(rows, draftAddress{Name: address.Name, Email: address.Email})
	}

	encoded, err := json.Marshal(rows)
	if err != nil {
		return nil, fmt.Errorf("encode addresses: %w", err)
	}

	return encoded, nil
}

func decodeDraftAddresses(rows []draftAddress) []domain.Address {
	addresses := make([]domain.Address, 0, len(rows))

	for _, row := range rows {
		addresses = append(addresses, domain.Address{Name: row.Name, Email: row.Email})
	}

	return addresses
}

const draftColumns = `
    d.id,
    d.user_id,
    d.mailbox_id,
    d.thread_id,
    d.reply_to_message_id,
    d.mode,
    d."to",
    d.cc,
    d.bcc,
    d.subject,
    d.body_html,
    d.body_text,
    d.in_reply_to,
    d."references",
    d.provider_draft_id,
    d.needs_sync,
    d.version,
    d.created_at,
    d.updated_at`

func scanDraft(row pgx.CollectableRow) (domain.Draft, error) {
	var (
		draft             domain.Draft
		to, cc, bcc       []draftAddress
		references        []string
		createdAt, edited time.Time
	)

	err := row.Scan(
		&draft.ID,
		&draft.UserID,
		&draft.MailboxID,
		&draft.ThreadID,
		&draft.ReplyToMessageID,
		&draft.Mode,
		&to,
		&cc,
		&bcc,
		&draft.Subject,
		&draft.BodyHTML,
		&draft.BodyText,
		&draft.InReplyTo,
		&references,
		&draft.ProviderDraftID,
		&draft.NeedsSync,
		&draft.Version,
		&createdAt,
		&edited,
	)
	if err != nil {
		return domain.Draft{}, err
	}

	draft.To = decodeDraftAddresses(to)
	draft.Cc = decodeDraftAddresses(cc)
	draft.Bcc = decodeDraftAddresses(bcc)
	draft.References = references
	draft.CreatedAt = createdAt
	draft.UpdatedAt = edited

	if draft.References == nil {
		draft.References = []string{}
	}

	return draft, nil
}

func (r *DraftRepository) one(ctx context.Context, query string, args ...any) (domain.Draft, error) {
	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return domain.Draft{}, fmt.Errorf("query draft: %w", err)
	}

	draft, err := pgx.CollectExactlyOneRow(rows, scanDraft)
	if err != nil {
		return domain.Draft{}, pgkit.NotFound(err)
	}

	return draft, nil
}

const createDraft = `
INSERT INTO drafts AS d (
    user_id,
    mailbox_id,
    thread_id,
    reply_to_message_id,
    mode,
    "to",
    cc,
    bcc,
    subject,
    body_html,
    body_text,
    in_reply_to,
    "references"
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
RETURNING` + draftColumns + `;
`

func (r *DraftRepository) Create(ctx context.Context, userID uuid.UUID, draft domain.NewDraft) (domain.Draft, error) {
	to, cc, bcc, err := encodeRecipients(draft.Content)
	if err != nil {
		return domain.Draft{}, err
	}

	references := draft.References

	if references == nil {
		references = []string{}
	}

	return r.one(ctx, createDraft,
		userID,
		draft.MailboxID,
		draft.ThreadID,
		draft.ReplyToMessageID,
		draft.Mode,
		to,
		cc,
		bcc,
		draft.Content.Subject,
		draft.Content.BodyHTML,
		draft.Content.BodyText,
		draft.InReplyTo,
		references,
	)
}

func encodeRecipients(content domain.DraftContent) ([]byte, []byte, []byte, error) {
	to, err := encodeDraftAddresses(content.To)
	if err != nil {
		return nil, nil, nil, err
	}

	cc, err := encodeDraftAddresses(content.Cc)
	if err != nil {
		return nil, nil, nil, err
	}

	bcc, err := encodeDraftAddresses(content.Bcc)
	if err != nil {
		return nil, nil, nil, err
	}

	return to, cc, bcc, nil
}

const findDraft = `
SELECT` + draftColumns + `
FROM drafts AS d
WHERE d.user_id = $1
  AND d.id = $2;
`

func (r *DraftRepository) Find(ctx context.Context, userID, draftID uuid.UUID) (domain.Draft, error) {
	return r.one(ctx, findDraft, userID, draftID)
}

const listDrafts = `
SELECT` + draftColumns + `
FROM drafts AS d
WHERE d.user_id = $1
  AND ($2::uuid IS NULL OR d.mailbox_id = $2)
  AND ($3::timestamptz IS NULL OR (d.updated_at, d.id) < ($3, $4::uuid))
ORDER BY d.updated_at DESC, d.id DESC
LIMIT $5;
`

func (r *DraftRepository) List(ctx context.Context, userID uuid.UUID, mailboxID *uuid.UUID, cursor *domain.DraftCursor, limit int) ([]domain.Draft, error) {
	var (
		updatedAt *time.Time
		lastID    *uuid.UUID
	)

	if cursor != nil {
		updatedAt = &cursor.UpdatedAt
		lastID = &cursor.ID
	}

	rows, err := r.pool.Query(ctx, listDrafts, userID, mailboxID, updatedAt, lastID, limit)
	if err != nil {
		return nil, fmt.Errorf("query drafts: %w", err)
	}

	drafts, err := pgx.CollectRows(rows, scanDraft)
	if err != nil {
		return nil, fmt.Errorf("collect drafts: %w", err)
	}

	return drafts, nil
}

const updateDraft = `
UPDATE drafts AS d
SET mailbox_id = $4,
    "to"       = $5,
    cc         = $6,
    bcc        = $7,
    subject    = $8,
    body_html  = $9,
    body_text  = $10,
    version    = d.version + 1,
    updated_at = now()
WHERE d.user_id = $1
  AND d.id = $2
  AND d.version = $3
RETURNING` + draftColumns + `;
`

const draftExists = `
SELECT EXISTS (
    SELECT 1
    FROM drafts AS d
    WHERE d.user_id = $1
      AND d.id = $2
) AS found;
`

func (r *DraftRepository) Update(ctx context.Context, userID, draftID uuid.UUID, version int, content domain.DraftContent) (domain.Draft, error) {
	to, cc, bcc, err := encodeRecipients(content)
	if err != nil {
		return domain.Draft{}, err
	}

	draft, err := r.one(ctx, updateDraft,
		userID,
		draftID,
		version,
		content.MailboxID,
		to,
		cc,
		bcc,
		content.Subject,
		content.BodyHTML,
		content.BodyText,
	)
	if !errors.Is(err, errs.ErrNotFound) {
		return draft, err
	}

	var found bool

	if err := r.pool.QueryRow(ctx, draftExists, userID, draftID).Scan(&found); err != nil {
		return domain.Draft{}, fmt.Errorf("check draft: %w", err)
	}

	if found {
		return domain.Draft{}, fmt.Errorf("%w: this draft was changed on another device", errs.ErrConflict)
	}

	return domain.Draft{}, errs.ErrNotFound
}

const setDraftProviderState = `
UPDATE drafts AS d
SET provider_draft_id = $3,
    needs_sync        = $4
WHERE d.user_id = $1
  AND d.id = $2;
`

func (r *DraftRepository) SetProviderState(ctx context.Context, userID, draftID uuid.UUID, providerDraftID *string, needsSync bool) error {
	tag, err := r.pool.Exec(ctx, setDraftProviderState, userID, draftID, providerDraftID, needsSync)
	if err != nil {
		return fmt.Errorf("set draft provider state: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return errs.ErrNotFound
	}

	return nil
}

const deleteDraft = `
DELETE FROM drafts AS d
WHERE d.user_id = $1
  AND d.id = $2;
`

func (r *DraftRepository) Delete(ctx context.Context, userID, draftID uuid.UUID) error {
	tag, err := r.pool.Exec(ctx, deleteDraft, userID, draftID)
	if err != nil {
		return fmt.Errorf("delete draft: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return errs.ErrNotFound
	}

	return nil
}

const draftAttachmentColumns = `
    a.id,
    a.draft_id,
    a.filename,
    a.mime_type,
    a.size_bytes,
    a.source_attachment_id,
    a.created_at`

const listDraftAttachments = `
SELECT` + draftAttachmentColumns + `
FROM draft_attachments AS a
JOIN drafts AS d ON d.id = a.draft_id
WHERE d.user_id = $1
  AND a.draft_id = $2
ORDER BY a.created_at, a.id;
`

func (r *DraftRepository) Attachments(ctx context.Context, userID, draftID uuid.UUID) ([]domain.DraftAttachment, error) {
	rows, err := r.pool.Query(ctx, listDraftAttachments, userID, draftID)
	if err != nil {
		return nil, fmt.Errorf("query draft attachments: %w", err)
	}

	attachments, err := pgx.CollectRows(rows, pgx.RowToStructByName[domain.DraftAttachment])
	if err != nil {
		return nil, fmt.Errorf("collect draft attachments: %w", err)
	}

	return attachments, nil
}

const draftAttachmentContent = `
SELECT
    a.content
FROM draft_attachments AS a
JOIN drafts AS d ON d.id = a.draft_id
WHERE d.user_id = $1
  AND a.draft_id = $2
  AND a.id = $3;
`

func (r *DraftRepository) AttachmentContent(ctx context.Context, userID, draftID, attachmentID uuid.UUID) ([]byte, error) {
	var content []byte

	err := r.pool.QueryRow(ctx, draftAttachmentContent, userID, draftID, attachmentID).Scan(&content)
	if err != nil {
		return nil, pgkit.NotFound(err)
	}

	return content, nil
}

const addDraftAttachment = `
INSERT INTO draft_attachments AS a (
    draft_id,
    filename,
    mime_type,
    size_bytes,
    content,
    source_attachment_id
)
SELECT
    d.id,
    $3,
    $4,
    COALESCE(
        octet_length($5::bytea),
        (
            SELECT s.size_bytes
            FROM attachments AS s
            JOIN messages AS m ON m.id = s.message_id
            WHERE s.id = $6
              AND m.user_id = $1
        ),
        0
    ),
    $5::bytea,
    $6
FROM drafts AS d
WHERE d.user_id = $1
  AND d.id = $2
RETURNING` + draftAttachmentColumns + `;
`

func (r *DraftRepository) AddAttachment(ctx context.Context, userID, draftID uuid.UUID, attachment domain.NewDraftAttachment) (domain.DraftAttachment, error) {
	rows, err := r.pool.Query(ctx, addDraftAttachment,
		userID,
		draftID,
		attachment.Filename,
		attachment.MIMEType,
		attachment.Content,
		attachment.SourceAttachmentID,
	)
	if err != nil {
		return domain.DraftAttachment{}, fmt.Errorf("insert draft attachment: %w", err)
	}

	added, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[domain.DraftAttachment])
	if err != nil {
		return domain.DraftAttachment{}, pgkit.NotFound(err)
	}

	return added, nil
}

const deleteDraftAttachment = `
DELETE FROM draft_attachments AS a
USING drafts AS d
WHERE d.id = a.draft_id
  AND d.user_id = $1
  AND a.draft_id = $2
  AND a.id = $3;
`

func (r *DraftRepository) DeleteAttachment(ctx context.Context, userID, draftID, attachmentID uuid.UUID) error {
	tag, err := r.pool.Exec(ctx, deleteDraftAttachment, userID, draftID, attachmentID)
	if err != nil {
		return fmt.Errorf("delete draft attachment: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return errs.ErrNotFound
	}

	return nil
}

func escapeLike(value string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(value)
}
