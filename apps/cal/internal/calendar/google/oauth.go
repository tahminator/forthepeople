package google

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
	calendarapi "google.golang.org/api/calendar/v3"
	peopleapi "google.golang.org/api/people/v1"
	tasksapi "google.golang.org/api/tasks/v1"

	"github.com/tahminator/forthepeople/apps/cal/internal/calendar"
	"github.com/tahminator/forthepeople/internal/secret"
)

const (
	googleIssuer = "https://accounts.google.com"
	revokeURL    = "https://oauth2.googleapis.com/revoke"
)

var requiredScopes = []string{
	calendarapi.CalendarEventsScope,
	calendarapi.CalendarCalendarlistReadonlyScope,
}

type OAuth struct {
	oauth      *oauth2.Config
	verifier   *oidc.IDTokenVerifier
	httpClient *http.Client
}

func NewOAuth(ctx context.Context, httpClient *http.Client, clientID, clientSecret, redirectURL string) (*OAuth, error) {
	provider, err := oidc.NewProvider(oidc.ClientContext(ctx, httpClient), googleIssuer)
	if err != nil {
		return nil, fmt.Errorf("discover google oidc: %w", err)
	}

	scopes := []string{
		oidc.ScopeOpenID,
		"email",
		"profile",
		peopleapi.ContactsReadonlyScope,
		peopleapi.ContactsOtherReadonlyScope,
		peopleapi.DirectoryReadonlyScope,
		calendarapi.CalendarFreebusyScope,
		tasksapi.TasksScope,
	}

	return &OAuth{
		oauth: &oauth2.Config{
			ClientID:     clientID,
			ClientSecret: clientSecret,
			RedirectURL:  redirectURL,
			Endpoint:     provider.Endpoint(),
			Scopes:       append(scopes, requiredScopes...),
		},
		verifier:   provider.Verifier(&oidc.Config{ClientID: clientID}),
		httpClient: httpClient,
	}, nil
}

func (o *OAuth) RequiredScopes() []string {
	return append([]string(nil), requiredScopes...)
}

func (o *OAuth) AuthCodeURL(state, nonce, verifier, loginHint string) string {
	options := []oauth2.AuthCodeOption{
		oidc.Nonce(nonce),
		oauth2.S256ChallengeOption(verifier),
		oauth2.AccessTypeOffline,
		oauth2.SetAuthURLParam("prompt", "consent select_account"),
	}

	if loginHint != "" {
		options = append(options, oauth2.SetAuthURLParam("login_hint", loginHint))
	}

	return o.oauth.AuthCodeURL(state, options...)
}

type googleClaims struct {
	Email         string `json:"email"`
	EmailVerified bool   `json:"email_verified"`
	HostedDomain  string `json:"hd"`
}

func (o *OAuth) Exchange(ctx context.Context, code, verifier, nonce string) (calendar.GoogleGrant, error) {
	ctx = oidc.ClientContext(ctx, o.httpClient)

	token, err := o.oauth.Exchange(ctx, code, oauth2.VerifierOption(verifier))
	if err != nil {
		return calendar.GoogleGrant{}, fmt.Errorf("exchange code: %w", err)
	}

	rawIDToken, ok := token.Extra("id_token").(string)
	if !ok {
		return calendar.GoogleGrant{}, errors.New("token response has no id_token")
	}

	idToken, err := o.verifier.Verify(ctx, rawIDToken)
	if err != nil {
		return calendar.GoogleGrant{}, fmt.Errorf("verify id token: %w", err)
	}

	if idToken.Nonce != nonce {
		return calendar.GoogleGrant{}, errors.New("id token nonce mismatch")
	}

	var claims googleClaims

	if err := idToken.Claims(&claims); err != nil {
		return calendar.GoogleGrant{}, fmt.Errorf("parse id token claims: %w", err)
	}

	grant := calendar.GoogleGrant{
		Subject:       idToken.Subject,
		Email:         claims.Email,
		EmailVerified: claims.EmailVerified,
		RefreshToken:  secret.New(token.RefreshToken),
	}

	if claims.HostedDomain != "" {
		grant.HostedDomain = &claims.HostedDomain
	}

	if scope, ok := token.Extra("scope").(string); ok {
		grant.Scopes = strings.Fields(scope)
	}

	return grant, nil
}

func (o *OAuth) Revoke(ctx context.Context, refreshToken secret.String) error {
	body := strings.NewReader(url.Values{"token": {refreshToken.Reveal()}}.Encode())

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, revokeURL, body)
	if err != nil {
		return fmt.Errorf("build revoke request: %w", err)
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := o.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("revoke token: %w", err)
	}

	defer func() {
		_ = resp.Body.Close()
	}()

	_, _ = io.Copy(io.Discard, resp.Body)

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("revoke token: google answered HTTP %d", resp.StatusCode)
	}

	return nil
}

func (o *OAuth) tokenSource(ctx context.Context, refreshToken secret.String) oauth2.TokenSource {
	return o.oauth.TokenSource(context.WithValue(ctx, oauth2.HTTPClient, o.httpClient), &oauth2.Token{RefreshToken: refreshToken.Reveal()})
}
