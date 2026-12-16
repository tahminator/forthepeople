package gmail

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"golang.org/x/oauth2"
	gmailapi "google.golang.org/api/gmail/v1"
	"google.golang.org/api/googleapi"
	"google.golang.org/api/option"

	"github.com/tahminator/forthepeople/apps/eml/internal/mail"
	"github.com/tahminator/forthepeople/apps/eml/internal/mail/mime"
)

type Provider struct {
	oauth   *OAuth
	options []option.ClientOption
	build   func(message mail.Outgoing, options mime.Options) ([]byte, error)
}

func NewProvider(oauth *OAuth) *Provider {
	return &Provider{oauth: oauth, build: mime.Build}
}

func (p *Provider) clientOptions(ctx context.Context, account mail.Account) []option.ClientOption {
	var options []option.ClientOption

	if p.oauth != nil {
		options = append(options, option.WithTokenSource(p.oauth.tokenSource(ctx, account.RefreshToken)))
	}

	return append(options, p.options...)
}

func (p *Provider) service(ctx context.Context, account mail.Account) (*gmailapi.Service, error) {
	service, err := gmailapi.NewService(ctx, p.clientOptions(ctx, account)...)
	if err != nil {
		return nil, fmt.Errorf("create gmail client: %w", err)
	}

	return service, nil
}

func (p *Provider) Verify(ctx context.Context, account mail.Account) (mail.Identity, error) {
	service, err := p.service(ctx, account)
	if err != nil {
		return mail.Identity{}, err
	}

	profile, err := retry(ctx, func() (*gmailapi.Profile, error) {
		return service.Users.GetProfile("me").Context(ctx).Do()
	})
	if err != nil {
		return mail.Identity{}, classify(err)
	}

	return mail.Identity{Email: profile.EmailAddress}, nil
}

func apiReasons(apiErr *googleapi.Error) []string {
	reasons := make([]string, 0, len(apiErr.Errors))

	for _, item := range apiErr.Errors {
		if item.Reason != "" {
			reasons = append(reasons, item.Reason)
		}
	}

	return reasons
}

func isTransientReason(reason string) bool {
	switch reason {
	case "rateLimitExceeded",
		"userRateLimitExceeded",
		"dailyLimitExceeded",
		"quotaExceeded",
		"sharingRateLimitExceeded",
		"concurrentLimitExceeded",
		"backendError",
		"accessNotConfigured":
		return true
	}

	return false
}

func isRetryableReason(reason string) bool {
	switch reason {
	case "rateLimitExceeded",
		"userRateLimitExceeded",
		"concurrentLimitExceeded",
		"backendError":
		return true
	}

	return false
}

func isRetryable(err error) bool {
	var apiErr *googleapi.Error
	if !errors.As(err, &apiErr) {
		return false
	}

	if apiErr.Code == http.StatusTooManyRequests || apiErr.Code >= http.StatusInternalServerError {
		return true
	}

	if apiErr.Code != http.StatusForbidden {
		return false
	}

	for _, reason := range apiReasons(apiErr) {
		if isRetryableReason(reason) {
			return true
		}
	}

	return false
}

func formatGoogleError(sentinel error, apiErr *googleapi.Error) error {
	reasons := apiReasons(apiErr)
	detail := strings.TrimSpace(apiErr.Message)

	switch {
	case len(reasons) > 0 && detail != "":
		return fmt.Errorf("%w: gmail answered HTTP %d (%s): %s", sentinel, apiErr.Code, strings.Join(reasons, ","), detail)
	case len(reasons) > 0:
		return fmt.Errorf("%w: gmail answered HTTP %d (%s)", sentinel, apiErr.Code, strings.Join(reasons, ","))
	case detail != "":
		return fmt.Errorf("%w: gmail answered HTTP %d: %s", sentinel, apiErr.Code, detail)
	default:
		return fmt.Errorf("%w: gmail answered HTTP %d", sentinel, apiErr.Code)
	}
}

func classify(err error) error {
	var retrieveErr *oauth2.RetrieveError

	if errors.As(err, &retrieveErr) && retrieveErr.ErrorCode == "invalid_grant" {
		return fmt.Errorf("%w: google revoked eml's access", mail.ErrReauthRequired)
	}

	var apiErr *googleapi.Error

	if errors.As(err, &apiErr) {
		reasons := apiReasons(apiErr)

		if apiErr.Code == http.StatusTooManyRequests || apiErr.Code >= http.StatusInternalServerError {
			return formatGoogleError(mail.ErrUnavailable, apiErr)
		}

		if apiErr.Code == http.StatusForbidden {
			for _, reason := range reasons {
				if isTransientReason(reason) {
					return formatGoogleError(mail.ErrUnavailable, apiErr)
				}

				if reason == "domainPolicy" {
					return formatGoogleError(mail.ErrAdminPolicy, apiErr)
				}
			}

			return formatGoogleError(mail.ErrReauthRequired, apiErr)
		}

		if apiErr.Code == http.StatusUnauthorized {
			return formatGoogleError(mail.ErrReauthRequired, apiErr)
		}
	}

	return fmt.Errorf("%w: gmail: %w", mail.ErrUnavailable, err)
}

func isNotFound(err error) bool {
	var apiErr *googleapi.Error

	return errors.As(err, &apiErr) && apiErr.Code == http.StatusNotFound
}

func classifyMessage(err error) error {
	if isNotFound(err) {
		return fmt.Errorf("%w: gmail answered HTTP 404", mail.ErrNotFound)
	}

	return classify(err)
}
