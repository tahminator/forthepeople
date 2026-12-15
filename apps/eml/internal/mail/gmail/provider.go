package gmail

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"golang.org/x/oauth2"
	gmailapi "google.golang.org/api/gmail/v1"
	"google.golang.org/api/googleapi"
	"google.golang.org/api/option"

	"github.com/tahminator/eml/internal/mail"
)

type Provider struct {
	oauth *OAuth
}

func NewProvider(oauth *OAuth) *Provider {
	return &Provider{oauth: oauth}
}

func (p *Provider) Verify(ctx context.Context, account mail.Account) (mail.Identity, error) {
	service, err := gmailapi.NewService(ctx, option.WithTokenSource(p.oauth.tokenSource(ctx, account.RefreshToken)))
	if err != nil {
		return mail.Identity{}, fmt.Errorf("create gmail client: %w", err)
	}

	profile, err := service.Users.GetProfile("me").Context(ctx).Do()
	if err != nil {
		return mail.Identity{}, classify(err)
	}

	return mail.Identity{Email: profile.EmailAddress}, nil
}

func classify(err error) error {
	var retrieveErr *oauth2.RetrieveError

	if errors.As(err, &retrieveErr) && retrieveErr.ErrorCode == "invalid_grant" {
		return fmt.Errorf("%w: google revoked eml's access", mail.ErrReauthRequired)
	}

	var apiErr *googleapi.Error

	if errors.As(err, &apiErr) && (apiErr.Code == http.StatusUnauthorized || apiErr.Code == http.StatusForbidden) {
		return fmt.Errorf("%w: gmail answered HTTP %d", mail.ErrReauthRequired, apiErr.Code)
	}

	return fmt.Errorf("%w: gmail: %w", mail.ErrUnavailable, err)
}
