package domain

import (
	"time"
	"uuid"
)

type FolderRole string

const (
	FolderRoleInbox   FolderRole = "inbox"
	FolderRoleSent    FolderRole = "sent"
	FolderRoleDrafts  FolderRole = "drafts"
	FolderRoleArchive FolderRole = "archive"
	FolderRoleTrash   FolderRole = "trash"
	FolderRoleSpam    FolderRole = "spam"
	FolderRoleStarred FolderRole = "starred"
	FolderRoleOther   FolderRole = "other"
)

func (r FolderRole) Valid() bool {
	switch r {
	case FolderRoleInbox, FolderRoleSent, FolderRoleDrafts, FolderRoleArchive,
		FolderRoleTrash, FolderRoleSpam, FolderRoleStarred, FolderRoleOther:
		return true
	}

	return false
}

type Address struct {
	Name  string
	Email string
}

type Folder struct {
	ID            uuid.UUID  `db:"id"`
	UserID        uuid.UUID  `db:"user_id"`
	MailboxID     uuid.UUID  `db:"mailbox_id"`
	ExternalID    string     `db:"external_id"`
	Name          string     `db:"name"`
	Role          FolderRole `db:"role"`
	UIDValidity   *string    `db:"uid_validity"`
	LastUID       *string    `db:"last_uid"`
	HighestModSeq *string    `db:"highest_modseq"`
}

type MailboxSyncState struct {
	MailboxID       uuid.UUID  `db:"mailbox_id"`
	HistoryID       *string    `db:"history_id"`
	WindowStartedAt *time.Time `db:"window_started_at"`
	SyncedAt        *time.Time `db:"synced_at"`
}

type Message struct {
	ID              uuid.UUID  `db:"id"`
	UserID          uuid.UUID  `db:"user_id"`
	MailboxID       uuid.UUID  `db:"mailbox_id"`
	ThreadID        uuid.UUID  `db:"thread_id"`
	ExternalID      string     `db:"external_id"`
	MessageIDHeader *string    `db:"message_id_header"`
	InReplyTo       *string    `db:"in_reply_to"`
	References      []string   `db:"references"`
	FromName        *string    `db:"from_name"`
	FromEmail       string     `db:"from_email"`
	To              []Address  `db:"to"`
	Cc              []Address  `db:"cc"`
	ReplyTo         []Address  `db:"reply_to"`
	Subject         string     `db:"subject"`
	Snippet         string     `db:"snippet"`
	SentAt          *time.Time `db:"sent_at"`
	ReceivedAt      time.Time  `db:"received_at"`
	IsRead          bool       `db:"is_read"`
	IsStarred       bool       `db:"is_starred"`
	HasAttachments  bool       `db:"has_attachments"`
	SizeBytes       int64      `db:"size_bytes"`
}

type MessageLocation struct {
	FolderExternalID string
	Role             FolderRole
	UID              *string
}

type MessageWithLocations struct {
	Message
	ThreadKey string
	Locations []MessageLocation
}

type Attachment struct {
	ID         uuid.UUID `db:"id"`
	MessageID  uuid.UUID `db:"message_id"`
	ExternalID string    `db:"external_id"`
	Filename   string    `db:"filename"`
	MIMEType   string    `db:"mime_type"`
	SizeBytes  int64     `db:"size_bytes"`
	ContentID  *string   `db:"content_id"`
	IsInline   bool      `db:"is_inline"`
}

type ThreadSummary struct {
	ThreadID       uuid.UUID
	MailboxID      uuid.UUID
	Latest         Message
	Participants   []Address
	MessageCount   int
	UnreadCount    int
	IsStarred      bool
	HasAttachments bool
}

type MessageCursor struct {
	ReceivedAt time.Time
	ID         uuid.UUID
}

type ThreadQuery struct {
	UserID    uuid.UUID
	MailboxID *uuid.UUID
	Role      FolderRole
	Search    Search
	Cursor    *MessageCursor
	Limit     int
}

type ThreadChange struct {
	Read    *bool
	Starred *bool
	MoveTo  *FolderRole
}

type AttendeeStatus string

const (
	AttendeeStatusAccepted    AttendeeStatus = "accepted"
	AttendeeStatusDeclined    AttendeeStatus = "declined"
	AttendeeStatusTentative   AttendeeStatus = "tentative"
	AttendeeStatusNeedsAction AttendeeStatus = "needs-action"
)

func (s AttendeeStatus) Valid() bool {
	switch s {
	case AttendeeStatusAccepted, AttendeeStatusDeclined, AttendeeStatusTentative, AttendeeStatusNeedsAction:
		return true
	}

	return false
}

type CalendarAttendee struct {
	Name     string
	Email    string
	Status   AttendeeStatus
	Optional bool
}

type CalendarEvent struct {
	UID           string
	Method        string
	Status        string
	Summary       string
	Description   string
	Location      string
	ConferenceURL string
	Start         time.Time
	End           time.Time
	AllDay        bool
	Timezone      string
	IsRecurring   bool
	Recurrence    string
	Organizer     *Address
	Attendees     []CalendarAttendee
}

type MessageBody struct {
	HTML            *string
	Text            *string
	HasRemoteImages bool
	ImagesAllowed   bool
	Attachments     []Attachment
	CalendarEvent   *CalendarEvent
	Unsubscribe     *ListUnsubscribe
}

type UnreadCount struct {
	MailboxID uuid.UUID `db:"mailbox_id"`
	Threads   int       `db:"threads"`
}

type ThreadMessage struct {
	Message
	Attachments []Attachment
}

type ThreadDetail struct {
	ID        uuid.UUID
	MailboxID uuid.UUID
	Key       string
	Subject   string
	IsStarred bool
	Messages  []ThreadMessage
}

type MessageFolderLink struct {
	FolderID uuid.UUID
	UID      *string
}

type SyncedMessage struct {
	Message     Message
	Folders     []MessageFolderLink
	Attachments []Attachment
}

type FlagUpdate struct {
	ExternalID string
	IsRead     *bool
	IsStarred  *bool
	Folders    []MessageFolderLink
}
