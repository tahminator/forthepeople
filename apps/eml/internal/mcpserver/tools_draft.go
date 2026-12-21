package mcpserver

import (
	"context"
	"uuid"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/internal/mcpkit"
)

const (
	maxDraftBodyRunes = 100000
	draftNote         = "Saved as a draft. Nothing was sent: the person must review and send it in eml."
)

type DraftAttachmentOutput struct {
	ID        string `json:"id" jsonschema:"Pass in remove_attachment_ids to take it off the draft"`
	Name      string `json:"name"`
	Type      string `json:"type"`
	SizeBytes int64  `json:"size_bytes"`
}

type DraftOutput struct {
	DraftID     string                  `json:"draft_id"`
	MailboxID   string                  `json:"mailbox_id"`
	Mode        string                  `json:"mode" jsonschema:"new, reply, reply_all or forward"`
	Version     int                     `json:"version"`
	Attachments []DraftAttachmentOutput `json:"attachments"`
	Link        string                  `json:"link" jsonschema:"Link to the draft in eml; give it to the person to review and send"`
	Note        string                  `json:"note"`
}

func (t *toolset) draftOutput(detail domain.DraftDetail) DraftOutput {
	return DraftOutput{
		DraftID:     detail.Draft.ID.String(),
		MailboxID:   detail.Draft.MailboxID.String(),
		Mode:        string(detail.Draft.Mode),
		Version:     detail.Draft.Version,
		Attachments: draftAttachments(detail.Attachments),
		Link:        t.draftLink(detail.Draft.ID),
		Note:        draftNote,
	}
}

func draftAttachments(attachments []domain.DraftAttachment) []DraftAttachmentOutput {
	output := make([]DraftAttachmentOutput, 0, len(attachments))

	for _, attachment := range attachments {
		output = append(output, DraftAttachmentOutput{
			ID:        attachment.ID.String(),
			Name:      attachment.Filename,
			Type:      attachment.MIMEType,
			SizeBytes: attachment.SizeBytes,
		})
	}

	return output
}

type CreateDraftInput struct {
	MailboxID        string            `json:"mailbox_id,omitempty" jsonschema:"Mailbox to send from (ID from list_mailboxes). Defaults to the person's default mailbox, or the original message's mailbox for replies and forwards."`
	Mode             string            `json:"mode,omitempty" jsonschema:"new, reply, reply_all, or forward. Defaults to reply when reply_to_message_id is set, otherwise new."`
	ReplyToMessageID string            `json:"reply_to_message_id,omitempty" jsonschema:"Message ID from get_thread to reply to or forward. Replies get the original's recipients, subject and a quote; forwards get the quote and the original's attachments."`
	To               []string          `json:"to,omitempty" jsonschema:"Recipients, as name@example.com or Name <name@example.com>. For replies, replaces the prefilled recipients."`
	Cc               []string          `json:"cc,omitempty"`
	Bcc              []string          `json:"bcc,omitempty"`
	Subject          string            `json:"subject,omitempty" jsonschema:"Subject line. Optional for replies and forwards."`
	Body             string            `json:"body,omitempty" jsonschema:"Plain text body. For replies and forwards it goes above the quoted original."`
	BodyHTML         string            `json:"body_html,omitempty" jsonschema:"HTML body for formatted mail (paragraphs, bold, italic, lists, headings, links, tables); other markup is removed. When body is left out, the plain text version is made from it."`
	Attachments      []AttachmentInput `json:"attachments,omitempty" jsonschema:"Files to attach"`
}

func (t *toolset) createDraft(ctx context.Context, input CreateDraftInput) (DraftOutput, error) {
	mailboxID, err := parseOptionalID("mailbox_id", input.MailboxID)
	if err != nil {
		return DraftOutput{}, err
	}

	messageID, err := parseOptionalID("reply_to_message_id", input.ReplyToMessageID)
	if err != nil {
		return DraftOutput{}, err
	}

	mode, err := parseMode(input.Mode, messageID != nil)
	if err != nil {
		return DraftOutput{}, err
	}

	parsed, err := parseRecipients(input.To, input.Cc, input.Bcc)
	if err != nil {
		return DraftOutput{}, err
	}

	if err := validateDraftText(&input.Subject, &input.Body, &input.BodyHTML); err != nil {
		return DraftOutput{}, err
	}

	attachments, err := parseAttachments("attachments", input.Attachments)
	if err != nil {
		return DraftOutput{}, err
	}

	ctx, cancel := context.WithTimeout(ctx, sendTimeout)
	defer cancel()

	created, err := t.deps.Drafts.StartDraft(ctx, t.user(), mailboxID, mode, messageID)
	if err != nil {
		return DraftOutput{}, err
	}

	content := buildContent(created.Draft, composed{
		mailboxID:  mailboxID,
		recipients: parsed,
		subject:    input.Subject,
		text:       input.Body,
		html:       input.BodyHTML,
	})

	saved, err := t.deps.Drafts.SaveDraft(ctx, t.user(), created.Draft.ID, created.Draft.Version, content)
	if err != nil {
		t.discardDraft(ctx, t.deps.Drafts, created.Draft.ID)

		return DraftOutput{}, err
	}

	if len(attachments) == 0 {
		return t.draftOutput(saved), nil
	}

	if err := t.attachAll(ctx, t.deps.Drafts, saved.Draft.ID, attachments); err != nil {
		t.discardDraft(ctx, t.deps.Drafts, saved.Draft.ID)

		return DraftOutput{}, err
	}

	return t.reloadDraft(ctx, saved.Draft.ID)
}

func (t *toolset) reloadDraft(ctx context.Context, id uuid.UUID) (DraftOutput, error) {
	detail, err := t.deps.Drafts.GetDraft(ctx, t.user(), id)
	if err != nil {
		return DraftOutput{}, err
	}

	return t.draftOutput(detail), nil
}

type UpdateDraftInput struct {
	DraftID             string            `json:"draft_id" jsonschema:"ID from create_draft or list_drafts"`
	MailboxID           *string           `json:"mailbox_id,omitempty" jsonschema:"Mailbox to send from. Omit to keep the current one."`
	To                  *[]string         `json:"to,omitempty" jsonschema:"Replaces the recipients; an empty list clears them. Omit to keep them."`
	Cc                  *[]string         `json:"cc,omitempty" jsonschema:"Replaces Cc; an empty list clears it. Omit to keep it."`
	Bcc                 *[]string         `json:"bcc,omitempty" jsonschema:"Replaces Bcc; an empty list clears it. Omit to keep it."`
	Subject             *string           `json:"subject,omitempty" jsonschema:"Omit to keep the current subject."`
	Body                *string           `json:"body,omitempty" jsonschema:"Plain text body that replaces the whole current body, quote included. Omit to keep it."`
	BodyHTML            *string           `json:"body_html,omitempty" jsonschema:"HTML body that replaces the whole current body, quote included. When body is left out, the plain text version is made from it."`
	AddAttachments      []AttachmentInput `json:"add_attachments,omitempty" jsonschema:"Files to attach"`
	RemoveAttachmentIDs []string          `json:"remove_attachment_ids,omitempty" jsonschema:"Attachment IDs from the draft to take off"`
}

func (u UpdateDraftInput) changesContent() bool {
	return u.MailboxID != nil || u.To != nil || u.Cc != nil || u.Bcc != nil || u.Subject != nil || u.Body != nil || u.BodyHTML != nil
}

func (t *toolset) updateDraft(ctx context.Context, input UpdateDraftInput) (DraftOutput, error) {
	id, err := parseID("draft_id", input.DraftID)
	if err != nil {
		return DraftOutput{}, err
	}

	if err := validateDraftText(input.Subject, input.Body, input.BodyHTML); err != nil {
		return DraftOutput{}, err
	}

	attachments, err := parseAttachments("add_attachments", input.AddAttachments)
	if err != nil {
		return DraftOutput{}, err
	}

	removals := make([]uuid.UUID, 0, len(input.RemoveAttachmentIDs))

	for _, raw := range input.RemoveAttachmentIDs {
		removal, err := parseID("remove_attachment_ids", raw)
		if err != nil {
			return DraftOutput{}, err
		}

		removals = append(removals, removal)
	}

	ctx, cancel := context.WithTimeout(ctx, sendTimeout)
	defer cancel()

	current, err := t.deps.Drafts.GetDraft(ctx, t.user(), id)
	if err != nil {
		return DraftOutput{}, err
	}

	if input.changesContent() || (len(attachments) == 0 && len(removals) == 0) {
		content := domain.DraftContent{
			MailboxID: current.Draft.MailboxID,
			To:        current.Draft.To,
			Cc:        current.Draft.Cc,
			Bcc:       current.Draft.Bcc,
			Subject:   current.Draft.Subject,
			BodyText:  current.Draft.BodyText,
			BodyHTML:  current.Draft.BodyHTML,
		}

		if err := applyDraftChanges(&content, input); err != nil {
			return DraftOutput{}, err
		}

		if current, err = t.deps.Drafts.SaveDraft(ctx, t.user(), id, current.Draft.Version, content); err != nil {
			return DraftOutput{}, err
		}
	}

	if len(attachments) == 0 && len(removals) == 0 {
		return t.draftOutput(current), nil
	}

	for _, removal := range removals {
		if err := t.deps.Drafts.RemoveAttachment(ctx, t.user(), id, removal); err != nil {
			return DraftOutput{}, err
		}
	}

	if err := t.attachAll(ctx, t.deps.Drafts, id, attachments); err != nil {
		return DraftOutput{}, err
	}

	return t.reloadDraft(ctx, id)
}

func applyDraftChanges(content *domain.DraftContent, input UpdateDraftInput) error {
	if input.MailboxID != nil {
		mailboxID, err := uuid.Parse(*input.MailboxID)
		if err != nil {
			return mcpkit.InvalidParams("mailbox_id must be an ID returned by list_mailboxes")
		}

		content.MailboxID = mailboxID
	}

	for _, field := range []struct {
		name   string
		value  *[]string
		target *[]domain.Address
	}{
		{"the to field", input.To, &content.To},
		{"the cc field", input.Cc, &content.Cc},
		{"the bcc field", input.Bcc, &content.Bcc},
	} {
		if field.value == nil {
			continue
		}

		addresses, err := parseAddresses(field.name, *field.value)
		if err != nil {
			return err
		}

		*field.target = addresses
	}

	if input.Subject != nil {
		content.Subject = *input.Subject
	}

	if input.Body != nil || input.BodyHTML != nil {
		content.BodyText, content.BodyHTML = composeBody(deref(input.Body), deref(input.BodyHTML))
	}

	return nil
}

func deref(value *string) string {
	if value == nil {
		return ""
	}

	return *value
}
