package mcpserver

import (
	"strings"
	"unicode/utf8"
	"uuid"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/internal/mcpkit"
)

const maxDraftHTMLRunes = 500000

type recipients struct {
	to  []domain.Address
	cc  []domain.Address
	bcc []domain.Address
}

func (r recipients) count() int {
	return len(r.to) + len(r.cc) + len(r.bcc)
}

func parseRecipients(to, cc, bcc []string) (recipients, error) {
	var (
		parsed recipients
		err    error
	)

	if parsed.to, err = parseAddresses("the to field", to); err != nil {
		return recipients{}, err
	}

	if parsed.cc, err = parseAddresses("the cc field", cc); err != nil {
		return recipients{}, err
	}

	if parsed.bcc, err = parseAddresses("the bcc field", bcc); err != nil {
		return recipients{}, err
	}

	return parsed, nil
}

func validateDraftText(subject, body, bodyHTML *string) error {
	if subject != nil && utf8.RuneCountInString(*subject) > domain.MaxDraftSubjectRunes {
		return mcpkit.InvalidParams("subject may be at most %d characters", domain.MaxDraftSubjectRunes)
	}

	if body != nil && utf8.RuneCountInString(*body) > maxDraftBodyRunes {
		return mcpkit.InvalidParams("body may be at most %d characters", maxDraftBodyRunes)
	}

	if bodyHTML != nil && utf8.RuneCountInString(*bodyHTML) > maxDraftHTMLRunes {
		return mcpkit.InvalidParams("body_html may be at most %d characters", maxDraftHTMLRunes)
	}

	return nil
}

func composeBody(text, bodyHTML string) (string, string) {
	if strings.TrimSpace(bodyHTML) == "" {
		return text, textToHTML(text)
	}

	if strings.TrimSpace(text) == "" {
		text = htmlToText(bodyHTML)
	}

	return text, bodyHTML
}

func parseMode(raw string, hasMessage bool) (domain.DraftMode, error) {
	if raw == "" {
		if hasMessage {
			return domain.DraftModeReply, nil
		}

		return domain.DraftModeNew, nil
	}

	mode := domain.DraftMode(raw)

	switch mode {
	case domain.DraftModeNew:
		if hasMessage {
			return "", mcpkit.InvalidParams("reply_to_message_id cannot be used with mode new")
		}

		return mode, nil
	case domain.DraftModeReply, domain.DraftModeReplyAll, domain.DraftModeForward:
		if !hasMessage {
			return "", mcpkit.InvalidParams("reply_to_message_id is required when mode is %s", raw)
		}

		return mode, nil
	}

	return "", mcpkit.InvalidParams("mode must be new, reply, reply_all, or forward")
}

func draftModeNames() []any {
	return []any{string(domain.DraftModeNew), string(domain.DraftModeReply), string(domain.DraftModeReplyAll), string(domain.DraftModeForward)}
}

type composed struct {
	mailboxID  *uuid.UUID
	messageID  *uuid.UUID
	mode       domain.DraftMode
	recipients recipients
	subject    string
	text       string
	html       string
}

func buildContent(draft domain.Draft, input composed) domain.DraftContent {
	text, bodyHTML := "", ""

	if input.text != "" || input.html != "" {
		text, bodyHTML = composeBody(input.text, input.html)
	}

	content := domain.DraftContent{
		MailboxID: draft.MailboxID,
		To:        draft.To,
		Cc:        draft.Cc,
		Bcc:       draft.Bcc,
		Subject:   draft.Subject,
		BodyText:  text + draft.BodyText,
		BodyHTML:  bodyHTML + draft.BodyHTML,
	}

	if input.mailboxID != nil {
		content.MailboxID = *input.mailboxID
	}

	if len(input.recipients.to) > 0 {
		content.To = input.recipients.to
	}

	if len(input.recipients.cc) > 0 {
		content.Cc = input.recipients.cc
	}

	if len(input.recipients.bcc) > 0 {
		content.Bcc = input.recipients.bcc
	}

	if input.subject != "" {
		content.Subject = input.subject
	}

	return content
}
