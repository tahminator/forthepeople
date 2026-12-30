package domain

import (
	"time"
	"uuid"
)

const (
	MaxRecipients        = 100
	MaxMessageSizeBytes  = 25 << 20
	MaxDraftSubjectRunes = 998
)

type DraftMode string

const (
	DraftModeNew      DraftMode = "new"
	DraftModeReply    DraftMode = "reply"
	DraftModeReplyAll DraftMode = "reply_all"
	DraftModeForward  DraftMode = "forward"
)

func (m DraftMode) Valid() bool {
	switch m {
	case DraftModeNew, DraftModeReply, DraftModeReplyAll, DraftModeForward:
		return true
	}

	return false
}

type Draft struct {
	ID               uuid.UUID  `db:"id"`
	UserID           uuid.UUID  `db:"user_id"`
	MailboxID        uuid.UUID  `db:"mailbox_id"`
	ThreadID         *uuid.UUID `db:"thread_id"`
	ReplyToMessageID *uuid.UUID `db:"reply_to_message_id"`
	Mode             DraftMode  `db:"mode"`
	To               []Address  `db:"to"`
	Cc               []Address  `db:"cc"`
	Bcc              []Address  `db:"bcc"`
	Subject          string     `db:"subject"`
	BodyHTML         string     `db:"body_html"`
	BodyText         string     `db:"body_text"`
	InReplyTo        *string    `db:"in_reply_to"`
	References       []string   `db:"references"`
	ProviderDraftID  *string    `db:"provider_draft_id"`
	NeedsSync        bool       `db:"needs_sync"`
	Version          int        `db:"version"`
	CreatedAt        time.Time  `db:"created_at"`
	UpdatedAt        time.Time  `db:"updated_at"`
}

type DraftAttachment struct {
	ID                 uuid.UUID  `db:"id"`
	DraftID            uuid.UUID  `db:"draft_id"`
	Filename           string     `db:"filename"`
	MIMEType           string     `db:"mime_type"`
	SizeBytes          int64      `db:"size_bytes"`
	SourceAttachmentID *uuid.UUID `db:"source_attachment_id"`
	CreatedAt          time.Time  `db:"created_at"`
}

type DraftContent struct {
	MailboxID uuid.UUID
	To        []Address
	Cc        []Address
	Bcc       []Address
	Subject   string
	BodyHTML  string
	BodyText  string
}

type NewDraft struct {
	MailboxID        uuid.UUID
	ThreadID         *uuid.UUID
	ReplyToMessageID *uuid.UUID
	Mode             DraftMode
	InReplyTo        *string
	References       []string
	Content          DraftContent
}

type DraftCursor struct {
	UpdatedAt time.Time
	ID        uuid.UUID
}

type Contact struct {
	Name  string `db:"name"`
	Email string `db:"email"`
}

type NewDraftAttachment struct {
	Filename           string
	MIMEType           string
	Content            []byte
	SourceAttachmentID *uuid.UUID
}

type DraftDetail struct {
	Draft       Draft
	Attachments []DraftAttachment
}

type DraftUploadTicket struct {
	Value     string
	ExpiresAt time.Time
}

type DraftUploadGrant struct {
	UserID  uuid.UUID
	DraftID uuid.UUID
}
