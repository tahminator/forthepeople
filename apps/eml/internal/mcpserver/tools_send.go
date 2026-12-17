package mcpserver

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"
	"uuid"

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
	MailboxID        string   `json:"mailbox_id,omitempty" jsonschema:"Mailbox to send from (ID from list_mailboxes). Defaults to the person's default mailbox, or the original message's mailbox for replies."`
	To               []string `json:"to,omitempty" jsonschema:"Recipients, as name@example.com or Name <name@example.com>. Required for new emails; optional for replies."`
	Cc               []string `json:"cc,omitempty"`
	Bcc              []string `json:"bcc,omitempty"`
	Subject          string   `json:"subject,omitempty" jsonschema:"Subject line. Optional for replies."`
	Body             string   `json:"body" jsonschema:"Plain text body."`
	ReplyToMessageID string   `json:"reply_to_message_id,omitempty" jsonschema:"Message ID from get_thread to reply to."`
	Mode             string   `json:"mode,omitempty" jsonschema:"new, reply, or reply_all. Defaults to reply when reply_to_message_id is set, otherwise new."`
}

type SendDraftInput struct {
	DraftID string `json:"draft_id" jsonschema:"ID returned by create_draft"`
	Version *int   `json:"version,omitempty" jsonschema:"Optional draft version to verify before sending"`
}

type parsedSendEmail struct {
	mailboxID *uuid.UUID
	replyToID *uuid.UUID
	mode      domain.DraftMode
	to        []domain.Address
	cc        []domain.Address
	bcc       []domain.Address
}

func (t *toolset) sendEmail(ctx context.Context, input SendEmailInput) (SendOutput, error) {
	parsed, err := parseSendEmailInput(input)
	if err != nil {
		return SendOutput{}, err
	}

	ctx, cancel := context.WithTimeout(ctx, sendTimeout)
	defer cancel()

	created, err := t.deps.Sender.StartDraft(ctx, t.user(), parsed.mailboxID, parsed.mode, parsed.replyToID)
	if err != nil {
		return SendOutput{}, err
	}

	content := buildSendContent(created.Draft, parsed, input.Subject, input.Body)

	saved, err := t.deps.Sender.SaveDraft(ctx, t.user(), created.Draft.ID, created.Draft.Version, content)
	if err != nil {
		t.cleanupDraft(ctx, created.Draft.ID)

		return SendOutput{}, err
	}

	result, err := t.deps.Sender.SendDraft(ctx, t.user(), saved.Draft.ID)
	if err != nil {
		t.cleanupDraft(ctx, saved.Draft.ID)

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

func parseSendEmailInput(input SendEmailInput) (parsedSendEmail, error) {
	mailboxID, err := parseOptionalID("mailbox_id", input.MailboxID)
	if err != nil {
		return parsedSendEmail{}, err
	}

	replyToID, err := parseOptionalID("reply_to_message_id", input.ReplyToMessageID)
	if err != nil {
		return parsedSendEmail{}, err
	}

	mode, err := parseSendMode(input.Mode, replyToID != nil)
	if err != nil {
		return parsedSendEmail{}, err
	}

	to, err := parseAddresses("the to field", input.To)
	if err != nil {
		return parsedSendEmail{}, err
	}

	cc, err := parseAddresses("the cc field", input.Cc)
	if err != nil {
		return parsedSendEmail{}, err
	}

	bcc, err := parseAddresses("the bcc field", input.Bcc)
	if err != nil {
		return parsedSendEmail{}, err
	}

	if mode == domain.DraftModeNew && len(to)+len(cc)+len(bcc) == 0 {
		return parsedSendEmail{}, mcpkit.InvalidParams("add at least one recipient in to, cc, or bcc")
	}

	if strings.TrimSpace(input.Body) == "" {
		return parsedSendEmail{}, mcpkit.InvalidParams("body is required")
	}

	if err := validateDraftText(&input.Subject, &input.Body); err != nil {
		return parsedSendEmail{}, err
	}

	return parsedSendEmail{
		mailboxID: mailboxID,
		replyToID: replyToID,
		mode:      mode,
		to:        to,
		cc:        cc,
		bcc:       bcc,
	}, nil
}

func parseSendMode(raw string, hasReplyTo bool) (domain.DraftMode, error) {
	if raw == "" {
		if hasReplyTo {
			return domain.DraftModeReply, nil
		}

		return domain.DraftModeNew, nil
	}

	mode := domain.DraftMode(raw)

	switch mode {
	case domain.DraftModeNew:
		if hasReplyTo {
			return "", mcpkit.InvalidParams("reply_to_message_id cannot be used with mode new")
		}

		return mode, nil
	case domain.DraftModeReply, domain.DraftModeReplyAll:
		if !hasReplyTo {
			return "", mcpkit.InvalidParams("reply_to_message_id is required when mode is %s", raw)
		}

		return mode, nil
	case domain.DraftModeForward:
		return "", mcpkit.InvalidParams("mode must be new, reply, or reply_all")
	}

	return "", mcpkit.InvalidParams("mode must be new, reply, or reply_all")
}

func buildSendContent(draft domain.Draft, parsed parsedSendEmail, subject, body string) domain.DraftContent {
	content := domain.DraftContent{
		MailboxID: draft.MailboxID,
		To:        draft.To,
		Cc:        draft.Cc,
		Bcc:       draft.Bcc,
		Subject:   draft.Subject,
		BodyText:  body + draft.BodyText,
		BodyHTML:  textToHTML(body) + draft.BodyHTML,
	}

	if parsed.mailboxID != nil {
		content.MailboxID = *parsed.mailboxID
	}

	if len(parsed.to) > 0 {
		content.To = parsed.to
	}

	if len(parsed.cc) > 0 {
		content.Cc = parsed.cc
	}

	if len(parsed.bcc) > 0 {
		content.Bcc = parsed.bcc
	}

	if subject != "" {
		content.Subject = subject
	}

	return content
}

func (t *toolset) cleanupDraft(ctx context.Context, draftID uuid.UUID) {
	cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), queryTimeout)
	defer cancel()

	if err := t.deps.Sender.DeleteDraft(cleanupCtx, t.user(), draftID); err != nil {
		slog.WarnContext(cleanupCtx, "cleanup failed mcp send draft", "draft_id", draftID, "err", err)
	}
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
