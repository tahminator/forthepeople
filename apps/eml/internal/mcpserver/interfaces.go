package mcpserver

import (
	"context"
	"uuid"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/internal/users"
)

type MailboxLister interface {
	List(ctx context.Context, userID uuid.UUID) ([]domain.Mailbox, error)
}

type SearchRequest struct {
	MailboxID *uuid.UUID
	Role      domain.FolderRole
	Query     string
	Unread    bool
	Cursor    string
}

type SearchPage struct {
	Items      []domain.ThreadSummary
	NextCursor *string
}

type ThreadSearcher interface {
	SearchThreads(ctx context.Context, user users.User, request SearchRequest) (SearchPage, error)
}

type ThreadReader interface {
	Thread(ctx context.Context, user users.User, threadID uuid.UUID) (domain.ThreadDetail, error)
}

type BodyReader interface {
	Body(ctx context.Context, user users.User, messageID uuid.UUID, loadImages bool) (domain.MessageBody, error)
}

type UnreadCounter interface {
	UnreadCounts(ctx context.Context, user users.User) ([]domain.UnreadCount, error)
}

type AttachmentContent struct {
	Attachment domain.Attachment
	Data       []byte
}

type AttachmentReader interface {
	Attachment(ctx context.Context, user users.User, messageID, attachmentID uuid.UUID) (AttachmentContent, error)
}

type ThreadUpdater interface {
	UpdateThread(ctx context.Context, user users.User, threadID uuid.UUID, change domain.ThreadChange) error
}

type UploadStarter interface {
	StartUpload(ctx context.Context, user users.User, draftID uuid.UUID) (domain.DraftUploadTicket, error)
}

type DraftPage struct {
	Items      []domain.Draft
	NextCursor *string
}

type NewAttachment struct {
	Filename string
	MIMEType string
	Content  []byte
}

type DraftAttacher interface {
	AddAttachment(ctx context.Context, user users.User, draftID uuid.UUID, attachment NewAttachment) (domain.DraftAttachment, error)
	RemoveAttachment(ctx context.Context, user users.User, draftID, attachmentID uuid.UUID) error
}

type DraftWriter interface {
	DraftAttacher
	StartDraft(ctx context.Context, user users.User, mailboxID *uuid.UUID, mode domain.DraftMode, messageID *uuid.UUID) (domain.DraftDetail, error)
	ListDrafts(ctx context.Context, user users.User, mailboxID *uuid.UUID, cursor string) (DraftPage, error)
	GetDraft(ctx context.Context, user users.User, draftID uuid.UUID) (domain.DraftDetail, error)
	SaveDraft(ctx context.Context, user users.User, draftID uuid.UUID, version int, content domain.DraftContent) (domain.DraftDetail, error)
	DeleteDraft(ctx context.Context, user users.User, draftID uuid.UUID) error
}

type SendResult struct {
	MailboxID uuid.UUID
	ThreadID  *uuid.UUID
}

type MailSender interface {
	DraftAttacher
	StartDraft(ctx context.Context, user users.User, mailboxID *uuid.UUID, mode domain.DraftMode, messageID *uuid.UUID) (domain.DraftDetail, error)
	GetDraft(ctx context.Context, user users.User, draftID uuid.UUID) (domain.DraftDetail, error)
	SaveDraft(ctx context.Context, user users.User, draftID uuid.UUID, version int, content domain.DraftContent) (domain.DraftDetail, error)
	SendDraft(ctx context.Context, user users.User, draftID uuid.UUID) (SendResult, error)
	DeleteDraft(ctx context.Context, user users.User, draftID uuid.UUID) error
}

type Unsubscriber interface {
	Unsubscribe(ctx context.Context, user users.User, messageID uuid.UUID) (domain.UnsubscribeResult, error)
}
