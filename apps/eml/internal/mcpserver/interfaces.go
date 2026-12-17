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

type DraftWriter interface {
	NewDraft(ctx context.Context, user users.User, mailboxID *uuid.UUID) (domain.DraftDetail, error)
	GetDraft(ctx context.Context, user users.User, draftID uuid.UUID) (domain.DraftDetail, error)
	SaveDraft(ctx context.Context, user users.User, draftID uuid.UUID, version int, content domain.DraftContent) (domain.DraftDetail, error)
}

type SendResult struct {
	MailboxID uuid.UUID
	ThreadID  *uuid.UUID
}

type MailSender interface {
	StartDraft(ctx context.Context, user users.User, mailboxID *uuid.UUID, mode domain.DraftMode, messageID *uuid.UUID) (domain.DraftDetail, error)
	GetDraft(ctx context.Context, user users.User, draftID uuid.UUID) (domain.DraftDetail, error)
	SaveDraft(ctx context.Context, user users.User, draftID uuid.UUID, version int, content domain.DraftContent) (domain.DraftDetail, error)
	SendDraft(ctx context.Context, user users.User, draftID uuid.UUID) (SendResult, error)
	DeleteDraft(ctx context.Context, user users.User, draftID uuid.UUID) error
}

type Unsubscriber interface {
	Unsubscribe(ctx context.Context, user users.User, messageID uuid.UUID) (domain.UnsubscribeResult, error)
}
