package spotify

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/endpoints"

	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/secret"
)

var ErrRevoked = fmt.Errorf("%w: Spotify no longer accepts this sign-in", errs.ErrReauthRequired)

type Tokens struct {
	Access    secret.String
	Refresh   secret.String
	ExpiresAt time.Time
}

type OAuth struct {
	config oauth2.Config
	client *http.Client
}

func Endpoint(style oauth2.AuthStyle) oauth2.Endpoint {
	endpoint := endpoints.Spotify
	endpoint.AuthStyle = style

	return endpoint
}

func Scopes() []string {
	return []string{
		"streaming",
		"user-read-email",
		"user-read-private",
		"user-read-playback-state",
		"user-modify-playback-state",
		"user-read-currently-playing",
		"user-read-recently-played",
		"user-top-read",
		"user-library-read",
		"user-library-modify",
		"user-follow-read",
		"user-follow-modify",
		"playlist-read-private",
		"playlist-read-collaborative",
		"playlist-modify-private",
		"playlist-modify-public",
	}
}

func NewOAuth(client *http.Client, endpoint oauth2.Endpoint, clientID string, clientSecret secret.String, redirectURL string) *OAuth {
	return &OAuth{
		config: oauth2.Config{
			ClientID:     clientID,
			ClientSecret: clientSecret.Reveal(),
			Endpoint:     endpoint,
			RedirectURL:  redirectURL,
			Scopes:       Scopes(),
		},
		client: client,
	}
}

func (o *OAuth) AuthorizeURL(state string, options ...oauth2.AuthCodeOption) string {
	return o.config.AuthCodeURL(state, options...)
}

func (o *OAuth) Exchange(ctx context.Context, code string, options ...oauth2.AuthCodeOption) (Tokens, error) {
	token, err := o.config.Exchange(context.WithValue(ctx, oauth2.HTTPClient, o.client), code, options...)
	if err != nil {
		return Tokens{}, tokenError("exchange code", err)
	}

	return newTokens(token), nil
}

func (o *OAuth) Refresh(ctx context.Context, refresh secret.String) (Tokens, error) {
	source := o.config.TokenSource(
		context.WithValue(ctx, oauth2.HTTPClient, o.client),
		&oauth2.Token{RefreshToken: refresh.Reveal()},
	)

	token, err := source.Token()
	if err != nil {
		return Tokens{}, tokenError("refresh token", err)
	}

	return newTokens(token), nil
}

func newTokens(token *oauth2.Token) Tokens {
	return Tokens{
		Access:    secret.New(token.AccessToken),
		Refresh:   secret.New(token.RefreshToken),
		ExpiresAt: token.Expiry,
	}
}

func tokenError(action string, err error) error {
	var retrieveErr *oauth2.RetrieveError

	if !errors.As(err, &retrieveErr) {
		return fmt.Errorf("%s: %w: %w", action, errs.ErrUnavailable, err)
	}

	if retrieveErr.ErrorCode == "invalid_grant" {
		return fmt.Errorf("%s: %w", action, ErrRevoked)
	}

	if retrieveErr.Response != nil && (retrieveErr.Response.StatusCode == http.StatusTooManyRequests || retrieveErr.Response.StatusCode >= http.StatusInternalServerError) {
		return fmt.Errorf("%s: %w: Spotify answered %d", action, errs.ErrUnavailable, retrieveErr.Response.StatusCode)
	}

	return fmt.Errorf("%s: Spotify answered %q", action, retrieveErr.ErrorCode)
}
