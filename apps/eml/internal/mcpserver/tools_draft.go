package mcpserver

import (
	"context"
	"unicode/utf8"
	"uuid"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/internal/mcpkit"
)

const (
	maxDraftBodyRunes = 100000
	draftNote         = "Saved as a draft. Nothing was sent: the person must review and send it in eml."
)

type DraftOutput struct {
	DraftID   string `json:"draft_id"`
	MailboxID string `json:"mailbox_id"`
	Version   int    `json:"version"`
	Link      string `json:"link" jsonschema:"Link to the draft in eml; give it to the person to review and send"`
	Note      string `json:"note"`
}

func (t *toolset) draftOutput(detail domain.DraftDetail) DraftOutput {
	return DraftOutput{
		DraftID:   detail.Draft.ID.String(),
		MailboxID: detail.Draft.MailboxID.String(),
		Version:   detail.Draft.Version,
		Link:      t.draftLink(detail.Draft.ID),
		Note:      draftNote,
	}
}

func validateDraftText(subject, body *string) error {
	if subject != nil && utf8.RuneCountInString(*subject) > domain.MaxDraftSubjectRunes {
		return mcpkit.InvalidParams("subject may be at most %d characters", domain.MaxDraftSubjectRunes)
	}

	if body != nil && utf8.RuneCountInString(*body) > maxDraftBodyRunes {
		return mcpkit.InvalidParams("body may be at most %d characters", maxDraftBodyRunes)
	}

	return nil
}

type CreateDraftInput struct {
	MailboxID string   `json:"mailbox_id,omitempty" jsonschema:"Mailbox to send from (ID from list_mailboxes). Defaults to the person's default mailbox."`
	To        []string `json:"to,omitempty" jsonschema:"Recipients, as name@example.com or Name <name@example.com>."`
	Cc        []string `json:"cc,omitempty"`
	Bcc       []string `json:"bcc,omitempty"`
	Subject   string   `json:"subject,omitempty"`
	Body      string   `json:"body,omitempty" jsonschema:"Plain text body."`
}

func (t *toolset) createDraft(ctx context.Context, input CreateDraftInput) (DraftOutput, error) {
	mailboxID, err := parseOptionalID("mailbox_id", input.MailboxID)
	if err != nil {
		return DraftOutput{}, err
	}

	to, err := parseAddresses("the to field", input.To)
	if err != nil {
		return DraftOutput{}, err
	}

	cc, err := parseAddresses("the cc field", input.Cc)
	if err != nil {
		return DraftOutput{}, err
	}

	bcc, err := parseAddresses("the bcc field", input.Bcc)
	if err != nil {
		return DraftOutput{}, err
	}

	if err := validateDraftText(&input.Subject, &input.Body); err != nil {
		return DraftOutput{}, err
	}

	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	created, err := t.deps.Drafts.NewDraft(ctx, t.user(), mailboxID)
	if err != nil {
		return DraftOutput{}, err
	}

	content := domain.DraftContent{
		MailboxID: created.Draft.MailboxID,
		To:        to,
		Cc:        cc,
		Bcc:       bcc,
		Subject:   input.Subject,
		BodyText:  input.Body,
		BodyHTML:  textToHTML(input.Body),
	}

	saved, err := t.deps.Drafts.SaveDraft(ctx, t.user(), created.Draft.ID, created.Draft.Version, content)
	if err != nil {
		return DraftOutput{}, err
	}

	return t.draftOutput(saved), nil
}

type UpdateDraftInput struct {
	DraftID   string    `json:"draft_id" jsonschema:"ID returned by create_draft"`
	MailboxID *string   `json:"mailbox_id,omitempty" jsonschema:"Mailbox to send from. Omit to keep the current one."`
	To        *[]string `json:"to,omitempty" jsonschema:"Replaces the recipients; an empty list clears them. Omit to keep them."`
	Cc        *[]string `json:"cc,omitempty" jsonschema:"Replaces Cc; an empty list clears it. Omit to keep it."`
	Bcc       *[]string `json:"bcc,omitempty" jsonschema:"Replaces Bcc; an empty list clears it. Omit to keep it."`
	Subject   *string   `json:"subject,omitempty" jsonschema:"Omit to keep the current subject."`
	Body      *string   `json:"body,omitempty" jsonschema:"Plain text body that replaces the current one. Omit to keep it."`
}

func (t *toolset) updateDraft(ctx context.Context, input UpdateDraftInput) (DraftOutput, error) {
	id, err := parseID("draft_id", input.DraftID)
	if err != nil {
		return DraftOutput{}, err
	}

	if err := validateDraftText(input.Subject, input.Body); err != nil {
		return DraftOutput{}, err
	}

	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	current, err := t.deps.Drafts.GetDraft(ctx, t.user(), id)
	if err != nil {
		return DraftOutput{}, err
	}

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

	saved, err := t.deps.Drafts.SaveDraft(ctx, t.user(), id, current.Draft.Version, content)
	if err != nil {
		return DraftOutput{}, err
	}

	return t.draftOutput(saved), nil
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

	if input.Body != nil {
		content.BodyText = *input.Body
		content.BodyHTML = textToHTML(*input.Body)
	}

	return nil
}
