package server

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/tahminator/forthepeople/apps/spot/cmd/desktop/internal/settings"
	"github.com/tahminator/forthepeople/apps/spot/cmd/desktop/internal/signin"
	"github.com/tahminator/forthepeople/apps/spot/internal/spotify"
	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/secret"
)

type fakeAuth struct {
	signInErr error
	tokenErr  error
}

func (fakeAuth) Session() signin.Session {
	return signin.Session{Status: signin.StatusSignedIn, Account: &settings.Account{ID: "ada", DisplayName: "Ada"}}
}

func (f fakeAuth) SignIn(clientID string) error {
	if clientID == "" {
		return signin.ErrNoClientID
	}

	if clientID != "abc" {
		return signin.ErrInvalidClientID
	}

	return f.signInErr
}

func (fakeAuth) SignOut() error {
	return nil
}

func (f fakeAuth) AccessToken(context.Context) (spotify.Tokens, error) {
	return spotify.Tokens{Access: secret.New("token")}, f.tokenErr
}

func TestServer(t *testing.T) {
	tests := map[string]struct {
		auth       fakeAuth
		method     string
		path       string
		body       string
		wantStatus int
		wantBody   string
	}{
		"me":                {method: "GET", path: "/api/me", wantStatus: 200, wantBody: `"termsAccepted":true`},
		"version":           {method: "GET", path: "/version", wantStatus: 200, wantBody: "Mac app"},
		"spotify":           {method: "GET", path: "/api/spotify", wantStatus: 200, wantBody: `"displayName":"Ada"`},
		"sign-in status":    {method: "GET", path: "/api/desktop/sign-in", wantStatus: 200, wantBody: signin.RedirectURI},
		"sign in":           {method: "POST", path: "/api/desktop/sign-in", body: `{"clientId":" abc "}`, wantStatus: 204},
		"bad client ID":     {method: "POST", path: "/api/desktop/sign-in", body: `{"clientId":"x"}`, wantStatus: 422, wantBody: "Client ID"},
		"no client ID":      {method: "POST", path: "/api/desktop/sign-in", body: `{}`, wantStatus: 503, wantBody: "own Client ID"},
		"broken body":       {method: "POST", path: "/api/desktop/sign-in", body: `{`, wantStatus: 400, wantBody: "request"},
		"disconnect":        {method: "DELETE", path: "/api/spotify", wantStatus: 204},
		"token":             {method: "POST", path: "/api/spotify/token", wantStatus: 200, wantBody: `"accessToken":"token"`},
		"signed out":        {auth: fakeAuth{tokenErr: signin.ErrSignedOut}, method: "POST", path: "/api/spotify/token", wantStatus: 404, wantBody: "connect Spotify"},
		"Spotify is down":   {auth: fakeAuth{tokenErr: errs.ErrUnavailable}, method: "POST", path: "/api/spotify/token", wantStatus: 502, wantBody: "unavailable"},
		"unknown API route": {method: "GET", path: "/api/nothing", wantStatus: 404},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			handler := New(Options{Auth: test.auth, WebDir: t.TempDir(), Version: "Mac app"})
			request := httptest.NewRequestWithContext(t.Context(), test.method, test.path, strings.NewReader(test.body))
			response := httptest.NewRecorder()

			handler.ServeHTTP(response, request)

			if response.Code != test.wantStatus || !strings.Contains(response.Body.String(), test.wantBody) {
				t.Fatalf("answered %d %s, want %d with %q", response.Code, response.Body, test.wantStatus, test.wantBody)
			}
		})
	}
}
