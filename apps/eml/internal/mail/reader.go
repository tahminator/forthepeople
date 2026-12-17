package mail

import (
	"context"
	"errors"
	"time"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
)

var (
	ErrHistoryExpired = errors.New("sync cursor expired")
	ErrNotFound       = errors.New("message not found on the server")
	ErrScopeMissing   = errors.New("mailbox access does not cover this action")
)

type MailProvider interface {
	Provider
	Sync(ctx context.Context, account Account, request SyncRequest, sink SyncSink) (SyncCursor, error)
	Body(ctx context.Context, account Account, message MessageRef) (RemoteBody, error)
	Attachment(ctx context.Context, account Account, message MessageRef, attachmentExternalID string) ([]byte, error)
	Modify(ctx context.Context, account Account, request ModifyRequest) error
	Delete(ctx context.Context, account Account, messages []MessageRef) error
	Send(ctx context.Context, account Account, message Outgoing) (SentMessage, error)
	SaveDraft(ctx context.Context, account Account, draft DraftRequest) (string, error)
	DeleteDraft(ctx context.Context, account Account, draft DraftRef) error
}

type FolderCursor struct {
	ExternalID    string
	UIDValidity   *string
	LastUID       *string
	HighestModSeq *string
}

type SyncCursor struct {
	HistoryID *string
	Folders   []FolderCursor
}

type SyncRequest struct {
	Cursor           SyncCursor
	Since            time.Time
	Max              int
	Full             bool
	KnownExternalIDs map[string]struct{}
}

type RemoteFolder struct {
	ExternalID string
	Name       string
	Role       domain.FolderRole
}

type FolderMembership struct {
	FolderExternalID string
	UID              *string
}

type RemoteAttachment struct {
	ExternalID string
	Filename   string
	MIMEType   string
	SizeBytes  int64
	ContentID  *string
	IsInline   bool
}

type RemoteMessage struct {
	ExternalID      string
	ThreadKey       *string
	MessageIDHeader *string
	InReplyTo       *string
	References      []string
	From            domain.Address
	To              []domain.Address
	Cc              []domain.Address
	ReplyTo         []domain.Address
	Subject         string
	Snippet         string
	SentAt          *time.Time
	ReceivedAt      time.Time
	IsRead          bool
	IsStarred       bool
	SizeBytes       int64
	Folders         []FolderMembership
	Attachments     []RemoteAttachment
}

type FlagChange struct {
	ExternalID string
	IsRead     *bool
	IsStarred  *bool
	Folders    []FolderMembership
}

type SyncSink interface {
	Folders(ctx context.Context, folders []RemoteFolder) error
	Messages(ctx context.Context, messages []RemoteMessage) error
	Flags(ctx context.Context, changes []FlagChange) error
	Deleted(ctx context.Context, externalIDs []string) error
}

type MessageRef struct {
	ExternalID string
	ThreadKey  string
	Folders    []FolderMembership
}

type RemoteBody struct {
	HTML        *string
	Text        *string
	CalendarICS *string
	Attachments []RemoteAttachment
	Unsubscribe *domain.ListUnsubscribe
}

type ModifyRequest struct {
	Messages []MessageRef
	Folders  []RemoteFolder
	Read     *bool
	Starred  *bool
	MoveTo   *domain.FolderRole
}

type OutgoingAttachment struct {
	Filename string
	MIMEType string
	Content  []byte
}

type Outgoing struct {
	From        domain.Address
	To          []domain.Address
	Cc          []domain.Address
	Bcc         []domain.Address
	Subject     string
	HTML        string
	Text        string
	InReplyTo   *string
	References  []string
	ThreadKey   *string
	Attachments []OutgoingAttachment
	Folders     []RemoteFolder
	Date        time.Time
}

type SentMessage struct {
	ExternalID *string
	ThreadKey  *string
}

type DraftRequest struct {
	Message  Outgoing
	Previous *DraftRef
}

type DraftRef struct {
	ProviderDraftID string
	Folders         []RemoteFolder
}
