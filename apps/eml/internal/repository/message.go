package repository

import (
	"context"
	"time"
	"uuid"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
)

type FolderRepository interface {
	List(ctx context.Context, userID, mailboxID uuid.UUID) ([]domain.Folder, error)
	Upsert(ctx context.Context, userID, mailboxID uuid.UUID, folders []domain.Folder) ([]domain.Folder, error)
	SaveCursor(ctx context.Context, userID uuid.UUID, folder domain.Folder) error
}

type SyncStateRepository interface {
	Find(ctx context.Context, userID, mailboxID uuid.UUID) (domain.MailboxSyncState, error)
	Save(ctx context.Context, userID uuid.UUID, state domain.MailboxSyncState) error
}

type ThreadRepository interface {
	Ensure(ctx context.Context, userID, mailboxID uuid.UUID, externalKey string) (uuid.UUID, error)
	KeyForMessageIDs(ctx context.Context, userID, mailboxID uuid.UUID, messageIDHeaders []string) (string, error)
	KeyForSubject(ctx context.Context, userID, mailboxID uuid.UUID, normalizedSubject string, since time.Time) (string, error)
	List(ctx context.Context, query domain.ThreadQuery) ([]domain.ThreadSummary, error)
	Find(ctx context.Context, userID, threadID uuid.UUID) (domain.ThreadDetail, error)
	Messages(ctx context.Context, userID, threadID uuid.UUID) ([]domain.MessageWithLocations, error)
	UnreadCounts(ctx context.Context, userID uuid.UUID) ([]domain.UnreadCount, error)
}

type MessageRepository interface {
	Upsert(ctx context.Context, userID, mailboxID uuid.UUID, messages []domain.SyncedMessage) error
	ListExternalIDs(ctx context.Context, userID, mailboxID uuid.UUID) ([]string, error)
	ApplyFlags(ctx context.Context, userID, mailboxID uuid.UUID, updates []domain.FlagUpdate) error
	DeleteByExternalIDs(ctx context.Context, userID, mailboxID uuid.UUID, externalIDs []string) error
	DeleteExcept(ctx context.Context, userID, mailboxID uuid.UUID, keepExternalIDs []string) error
	Find(ctx context.Context, userID, messageID uuid.UUID) (domain.MessageWithLocations, error)
	Attachments(ctx context.Context, userID, messageID uuid.UUID) ([]domain.Attachment, error)
	FindAttachment(ctx context.Context, userID, messageID, attachmentID uuid.UUID) (domain.Attachment, error)
	SaveAttachments(ctx context.Context, userID, messageID uuid.UUID, attachments []domain.Attachment) error
	SetThreadFlags(ctx context.Context, userID, threadID uuid.UUID, change domain.ThreadChange) error
	MoveThread(ctx context.Context, userID, threadID uuid.UUID, from []uuid.UUID, to *uuid.UUID) error
}

type ImageSenderRepository interface {
	Allowed(ctx context.Context, userID uuid.UUID, email string) (bool, error)
	Allow(ctx context.Context, userID uuid.UUID, email string) error
}
