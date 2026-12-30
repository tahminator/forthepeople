package handler

import (
	"time"
	"uuid"

	"github.com/danielgtaylor/huma/v2"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/internal/httpkit"
)

type DraftAttachment struct {
	ID        uuid.UUID `json:"id"`
	Filename  string    `json:"filename"`
	MIMEType  string    `json:"mimeType"`
	SizeBytes int64     `json:"sizeBytes"`
}

func newDraftAttachment(attachment domain.DraftAttachment) DraftAttachment {
	return DraftAttachment{
		ID:        attachment.ID,
		Filename:  attachment.Filename,
		MIMEType:  attachment.MIMEType,
		SizeBytes: attachment.SizeBytes,
	}
}

type DraftSummary struct {
	ID        uuid.UUID  `json:"id"`
	MailboxID uuid.UUID  `json:"mailboxId"`
	ThreadID  *uuid.UUID `json:"threadId"`
	Mode      string     `json:"mode" enum:"new,reply,reply_all,forward"`
	To        []Address  `json:"to" nullable:"false"`
	Subject   string     `json:"subject"`
	Snippet   string     `json:"snippet" doc:"Start of the plain-text body"`
	UpdatedAt time.Time  `json:"updatedAt"`
}

const draftSnippetRunes = 140

func newDraftSummary(draft domain.Draft) DraftSummary {
	snippet := []rune(draft.BodyText)

	if len(snippet) > draftSnippetRunes {
		snippet = snippet[:draftSnippetRunes]
	}

	return DraftSummary{
		ID:        draft.ID,
		MailboxID: draft.MailboxID,
		ThreadID:  draft.ThreadID,
		Mode:      string(draft.Mode),
		To:        newAddresses(draft.To),
		Subject:   draft.Subject,
		Snippet:   string(snippet),
		UpdatedAt: draft.UpdatedAt,
	}
}

type Draft struct {
	ID               uuid.UUID         `json:"id"`
	MailboxID        uuid.UUID         `json:"mailboxId"`
	ThreadID         *uuid.UUID        `json:"threadId"`
	ReplyToMessageID *uuid.UUID        `json:"replyToMessageId"`
	Mode             string            `json:"mode" enum:"new,reply,reply_all,forward"`
	To               []Address         `json:"to" nullable:"false"`
	Cc               []Address         `json:"cc" nullable:"false"`
	Bcc              []Address         `json:"bcc" nullable:"false"`
	Subject          string            `json:"subject"`
	BodyHTML         string            `json:"bodyHtml" doc:"Sanitized HTML written in the composer"`
	BodyText         string            `json:"bodyText"`
	Version          int               `json:"version" doc:"Send back on save; a stale version answers 409"`
	NeedsSync        bool              `json:"needsSync" doc:"The mail server's copy is behind; the next save retries"`
	Attachments      []DraftAttachment `json:"attachments" nullable:"false"`
	UpdatedAt        time.Time         `json:"updatedAt"`
}

func newDraft(detail domain.DraftDetail) Draft {
	draft := detail.Draft

	return Draft{
		ID:               draft.ID,
		MailboxID:        draft.MailboxID,
		ThreadID:         draft.ThreadID,
		ReplyToMessageID: draft.ReplyToMessageID,
		Mode:             string(draft.Mode),
		To:               newAddresses(draft.To),
		Cc:               newAddresses(draft.Cc),
		Bcc:              newAddresses(draft.Bcc),
		Subject:          draft.Subject,
		BodyHTML:         draft.BodyHTML,
		BodyText:         draft.BodyText,
		Version:          draft.Version,
		NeedsSync:        draft.NeedsSync,
		Attachments:      httpkit.MapItems(detail.Attachments, newDraftAttachment),
		UpdatedAt:        draft.UpdatedAt,
	}
}

type DraftOutput struct {
	Body Draft
}

type DraftPathInput struct {
	DraftID string `path:"draftId" format:"uuid"`
}

type ListDraftsInput struct {
	Mailbox string `query:"mailbox" default:"all" doc:"A mailbox ID, or all"`
	Cursor  string `query:"cursor" maxLength:"200"`
}

type CreateDraftBody struct {
	MailboxID *uuid.UUID `json:"mailboxId,omitempty" required:"false" doc:"Defaults to the mailbox that received the original, then the default mailbox"`
	Mode      string     `json:"mode,omitempty" required:"false" default:"new" enum:"new,reply,reply_all,forward"`
	MessageID *uuid.UUID `json:"messageId,omitempty" required:"false" doc:"The message to reply to or forward; required unless mode is new"`
}

type CreateDraftInput struct {
	Body CreateDraftBody
}

type SaveDraftBody struct {
	Version   int       `json:"version" minimum:"1"`
	MailboxID uuid.UUID `json:"mailboxId" doc:"The From mailbox"`
	To        []Address `json:"to" maxItems:"100" nullable:"false"`
	Cc        []Address `json:"cc" maxItems:"100" nullable:"false"`
	Bcc       []Address `json:"bcc" maxItems:"100" nullable:"false"`
	Subject   string    `json:"subject" maxLength:"998"`
	BodyHTML  string    `json:"bodyHtml" maxLength:"2000000"`
	BodyText  string    `json:"bodyText" maxLength:"1000000"`
}

type SaveDraftInput struct {
	DraftPathInput
	Body SaveDraftBody
}

type DraftAttachmentForm struct {
	File huma.FormFile `form:"file" required:"true"`
}

type AddDraftAttachmentInput struct {
	DraftPathInput
	RawBody huma.MultipartFormFiles[DraftAttachmentForm]
}

type UploadDraftAttachmentForm struct {
	File []huma.FormFile `form:"file" required:"true"`
}

type UploadDraftAttachmentInput struct {
	RawBody huma.MultipartFormFiles[UploadDraftAttachmentForm]
}

type DraftAttachmentOutput struct {
	Body DraftAttachment
}

type DraftAttachmentPathInput struct {
	DraftPathInput
	AttachmentID string `path:"attachmentId" format:"uuid"`
}

type SendDraftResult struct {
	MailboxID uuid.UUID  `json:"mailboxId"`
	ThreadID  *uuid.UUID `json:"threadId" doc:"The thread the sent message belongs to, once it has synced"`
}

type SendDraftOutput struct {
	Body SendDraftResult
}

type ContactsInput struct {
	Q string `query:"q" maxLength:"320"`
}

type Contact struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

type ContactList struct {
	Items []Contact `json:"items" nullable:"false"`
}

type ContactListOutput struct {
	Body ContactList
}
