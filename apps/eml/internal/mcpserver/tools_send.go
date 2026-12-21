package mcpserver

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/mcpkit"
)

const sendTimeout = 30 * time.Second

type SendOutput struct {
	Sent      bool    `json:"sent"`
	MailboxID string  `json:"mailbox_id"`
	ThreadID  *string `json:"thread_id,omitempty"`
	Note      string  `json:"note"`
}

type SendEmailInput struct {
	MailboxID        string            `json:"mailbox_id,omitempty" jsonschema:"Mailbox to send from (ID from list_mailboxes). Defaults to the person's default mailbox, or the original message's mailbox for replies and forwards."`
	To               []string          `json:"to,omitempty" jsonschema:"Recipients, as name@example.com or Name <name@example.com>. Required for new emails and forwards; optional for replies."`
	Cc               []string          `json:"cc,omitempty"`
	Bcc              []string          `json:"bcc,omitempty"`
	Subject          string            `json:"subject,omitempty" jsonschema:"Subject line. Optional for replies and forwards."`
	Body             string            `json:"body,omitempty" jsonschema:"Plain text body. Required unless body_html is given or the email is a forward."`
	BodyHTML         string            `json:"body_html,omitempty" jsonschema:"HTML body for formatted mail (paragraphs, bold, italic, lists, headings, links, tables); other markup is removed. When body is left out, the plain text version is made from it."`
	ReplyToMessageID string            `json:"reply_to_message_id,omitempty" jsonschema:"Message ID from get_thread to reply to or forward."`
	Mode             string            `json:"mode,omitempty" jsonschema:"new, reply, reply_all, or forward. Defaults to reply when reply_to_message_id is set, otherwise new. Forwards include the original's attachments."`
	Attachments      []AttachmentInput `json:"attachments,omitempty" jsonschema:"Files to attach"`
}

type SendDraftInput struct {
	DraftID string `json:"draft_id" jsonschema:"ID from create_draft or list_drafts"`
	Version *int   `json:"version,omitempty" jsonschema:"Optional draft version to verify before sending"`
}

func (t *toolset) sendEmail(ctx context.Context, input SendEmailInput) (SendOutput, error) {
	parsed, attachments, err := parseSendEmailInput(input)
	if err != nil {
		return SendOutput{}, err
	}

	ctx, cancel := context.WithTimeout(ctx, sendTimeout)
	defer cancel()

	created, err := t.deps.Sender.StartDraft(ctx, t.user(), parsed.mailboxID, parsed.mode, parsed.messageID)
	if err != nil {
		return SendOutput{}, err
	}

	saved, err := t.deps.Sender.SaveDraft(ctx, t.user(), created.Draft.ID, created.Draft.Version, buildContent(created.Draft, parsed))
	if err != nil {
		t.discardDraft(ctx, t.deps.Sender, created.Draft.ID)

		return SendOutput{}, err
	}

	if err := t.attachAll(ctx, t.deps.Sender, saved.Draft.ID, attachments); err != nil {
		t.discardDraft(ctx, t.deps.Sender, saved.Draft.ID)

		return SendOutput{}, err
	}

	result, err := t.deps.Sender.SendDraft(ctx, t.user(), saved.Draft.ID)
	if err != nil {
		t.discardDraft(ctx, t.deps.Sender, saved.Draft.ID)

		return SendOutput{}, err
	}

	return sendOutput(result), nil
}

func (t *toolset) sendDraft(ctx context.Context, input SendDraftInput) (SendOutput, error) {
	id, err := parseID("draft_id", input.DraftID)
	if err != nil {
		return SendOutput{}, err
	}

	ctx, cancel := context.WithTimeout(ctx, sendTimeout)
	defer cancel()

	if input.Version != nil {
		current, err := t.deps.Sender.GetDraft(ctx, t.user(), id)
		if err != nil {
			return SendOutput{}, err
		}

		if current.Draft.Version != *input.Version {
			return SendOutput{}, fmt.Errorf("%w: the draft changed since version %d; reload it before sending", errs.ErrConflict, *input.Version)
		}
	}

	result, err := t.deps.Sender.SendDraft(ctx, t.user(), id)
	if err != nil {
		return SendOutput{}, err
	}

	return sendOutput(result), nil
}

func parseSendEmailInput(input SendEmailInput) (composed, []attachmentSource, error) {
	mailboxID, err := parseOptionalID("mailbox_id", input.MailboxID)
	if err != nil {
		return composed{}, nil, err
	}

	messageID, err := parseOptionalID("reply_to_message_id", input.ReplyToMessageID)
	if err != nil {
		return composed{}, nil, err
	}

	mode, err := parseMode(input.Mode, messageID != nil)
	if err != nil {
		return composed{}, nil, err
	}

	parsed, err := parseRecipients(input.To, input.Cc, input.Bcc)
	if err != nil {
		return composed{}, nil, err
	}

	if (mode == domain.DraftModeNew || mode == domain.DraftModeForward) && parsed.count() == 0 {
		return composed{}, nil, mcpkit.InvalidParams("add at least one recipient in to, cc, or bcc")
	}

	if mode != domain.DraftModeForward && strings.TrimSpace(input.Body) == "" && strings.TrimSpace(input.BodyHTML) == "" {
		return composed{}, nil, mcpkit.InvalidParams("body is required")
	}

	if err := validateDraftText(&input.Subject, &input.Body, &input.BodyHTML); err != nil {
		return composed{}, nil, err
	}

	attachments, err := parseAttachments("attachments", input.Attachments)
	if err != nil {
		return composed{}, nil, err
	}

	return composed{
		mailboxID:  mailboxID,
		messageID:  messageID,
		mode:       mode,
		recipients: parsed,
		subject:    input.Subject,
		text:       input.Body,
		html:       input.BodyHTML,
	}, attachments, nil
}

func sendOutput(result SendResult) SendOutput {
	var threadID *string

	if result.ThreadID != nil {
		formatted := result.ThreadID.String()
		threadID = &formatted
	}

	return SendOutput{
		Sent:      true,
		MailboxID: result.MailboxID.String(),
		ThreadID:  threadID,
		Note:      "Email sent.",
	}
}
