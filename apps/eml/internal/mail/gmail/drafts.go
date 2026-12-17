package gmail

import (
	"bytes"
	"context"

	gmailapi "google.golang.org/api/gmail/v1"
	"google.golang.org/api/googleapi"

	"github.com/tahminator/forthepeople/apps/eml/internal/mail"
)

func (p *Provider) SaveDraft(ctx context.Context, account mail.Account, draft mail.DraftRequest) (string, error) {
	upload, metadata, err := p.outgoing(draft.Message)
	if err != nil {
		return "", err
	}

	service, err := p.service(ctx, account)
	if err != nil {
		return "", err
	}

	body := &gmailapi.Draft{Message: metadata}

	if draft.Previous != nil {
		call := service.Users.Drafts.Update("me", draft.Previous.ProviderDraftID, body).Context(ctx)

		if upload != nil {
			call = call.Media(bytes.NewReader(upload), googleapi.ContentType("message/rfc822"))
		}

		updated, err := call.Do()
		if err == nil {
			return updated.Id, nil
		}

		if !isNotFound(err) {
			return "", classify(err)
		}
	}

	call := service.Users.Drafts.Create("me", body).Context(ctx)

	if upload != nil {
		call = call.Media(bytes.NewReader(upload), googleapi.ContentType("message/rfc822"))
	}

	created, err := call.Do()
	if err != nil {
		return "", classify(err)
	}

	return created.Id, nil
}

func (p *Provider) DeleteDraft(ctx context.Context, account mail.Account, draft mail.DraftRef) error {
	service, err := p.service(ctx, account)
	if err != nil {
		return err
	}

	err = service.Users.Drafts.Delete("me", draft.ProviderDraftID).Context(ctx).Do()
	if err != nil && !isNotFound(err) {
		return classify(err)
	}

	return nil
}
