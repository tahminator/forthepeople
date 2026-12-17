package service

import (
	"context"
	"fmt"
	"html"
	"log/slog"
	"slices"
	"strings"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/apps/eml/internal/sanitize"
	"github.com/tahminator/forthepeople/internal/users"
)

type prefill struct {
	to         []domain.Address
	cc         []domain.Address
	subject    string
	inReplyTo  *string
	references []string
}

func sender(message domain.Message) domain.Address {
	return domain.Address{Name: deref(message.FromName), Email: message.FromEmail}
}

func replyTarget(message domain.Message) []domain.Address {
	if len(message.ReplyTo) > 0 {
		return message.ReplyTo
	}

	return []domain.Address{sender(message)}
}

func ownAddresses(mailboxes []domain.Mailbox) map[string]bool {
	own := make(map[string]bool, len(mailboxes))

	for _, mailbox := range mailboxes {
		own[strings.ToLower(mailbox.Email)] = true
	}

	return own
}

func dedupe(addresses []domain.Address, skip map[string]bool) []domain.Address {
	seen := make(map[string]bool, len(skip)+len(addresses))

	for email := range skip {
		seen[email] = true
	}

	kept := make([]domain.Address, 0, len(addresses))

	for _, address := range addresses {
		key := strings.ToLower(strings.TrimSpace(address.Email))

		if key == "" || seen[key] {
			continue
		}

		seen[key] = true

		kept = append(kept, address)
	}

	return kept
}

func prefixOnce(subject, prefix string, aliases ...string) string {
	lower := strings.ToLower(strings.TrimSpace(subject))

	for _, alias := range aliases {
		if strings.HasPrefix(lower, alias) {
			return strings.TrimSpace(subject)
		}
	}

	return prefix + " " + strings.TrimSpace(subject)
}

func planPrefill(mode domain.DraftMode, message domain.Message, own map[string]bool) prefill {
	switch mode {
	case domain.DraftModeForward:
		return prefill{subject: prefixOnce(message.Subject, "Fwd:", "fwd:", "fw:")}
	case domain.DraftModeReply, domain.DraftModeReplyAll:
	case domain.DraftModeNew:
		return prefill{}
	}

	plan := prefill{subject: prefixOnce(message.Subject, "Re:", "re:")}

	plan.references = slices.Clone(message.References)

	if message.MessageIDHeader != nil && *message.MessageIDHeader != "" {
		id := *message.MessageIDHeader

		plan.inReplyTo = &id
		plan.references = append(plan.references, id)
	}

	recipients := replyTarget(message)

	if mode == domain.DraftModeReplyAll {
		recipients = append(slices.Clone(recipients), message.To...)
		plan.cc = dedupe(message.Cc, own)
	}

	plan.to = dedupe(recipients, own)

	if len(plan.to) == 0 {
		plan.to = dedupe(message.To, own)
	}

	if mode == domain.DraftModeReplyAll {
		plan.cc = dedupe(plan.cc, emailSet(plan.to))
	}

	return plan
}

func emailSet(addresses []domain.Address) map[string]bool {
	set := make(map[string]bool, len(addresses))

	for _, address := range addresses {
		set[strings.ToLower(address.Email)] = true
	}

	return set
}

func quoteHeader(message domain.Message) string {
	at := message.ReceivedAt

	if message.SentAt != nil {
		at = *message.SentAt
	}

	who := deref(message.FromName)

	if who == "" {
		who = message.FromEmail
	}

	return fmt.Sprintf("On %s, %s wrote:", at.UTC().Format("Mon, Jan 2, 2006 at 3:04 PM"), who)
}

func quoteText(header, body string) string {
	lines := strings.Split(strings.ReplaceAll(strings.TrimSpace(body), "\r\n", "\n"), "\n")

	for i, line := range lines {
		if line == "" {
			lines[i] = ">"

			continue
		}

		lines[i] = "> " + line
	}

	return "\n\n" + header + "\n" + strings.Join(lines, "\n")
}

func quoteHTML(header, body string) string {
	return sanitize.Composed("<p><br></p><p>" + html.EscapeString(header) + "</p><blockquote>" + body + "</blockquote>")
}

func (s *DraftService) quote(ctx context.Context, user users.User, message domain.MessageWithLocations) (string, string) {
	open, err := s.access.Open(ctx, user, message.MailboxID)
	if err != nil {
		slog.WarnContext(ctx, "open mailbox to quote", "message_id", message.ID, "err", err)

		return "", ""
	}

	body, err := open.Provider.Body(ctx, open.Account, MessageRef(message))
	if err != nil {
		slog.WarnContext(ctx, "fetch body to quote", "message_id", message.ID, "err", err)

		return "", ""
	}

	header := quoteHeader(message.Message)

	var (
		text      string
		htmlQuote string
	)

	switch {
	case body.HTML != nil:
		cleaned := sanitize.Composed(*body.HTML)

		htmlQuote = cleaned
		text = sanitize.PlainText(cleaned)

		if body.Text != nil {
			text = *body.Text
		}
	case body.Text != nil:
		text = *body.Text
		htmlQuote = strings.ReplaceAll(html.EscapeString(strings.TrimSpace(text)), "\n", "<br>")
	default:
		return "", ""
	}

	return quoteHTML(header, htmlQuote), quoteText(header, text)
}
