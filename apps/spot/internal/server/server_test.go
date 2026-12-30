package server

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/tahminator/forthepeople/apps/spot/internal/settings"
	"github.com/tahminator/forthepeople/apps/spot/internal/spotify"
)

type fakeAuth struct {
	Auth

	signInErr error
	tokenErr  error
}

func (fakeAuth) Session() spotify.Session {
	return spotify.Session{Status: spotify.StatusSignedOut}
}

func (f fakeAuth) SignIn(string) error {
	return f.signInErr
}

func (f fakeAuth) AccessToken() (string, error) {
	return "token", f.tokenErr
}

type fakePlayer struct {
	err error
}

func (f fakePlayer) Play(context.Context, string, string) error {
	return f.err
}

type memorySettings struct {
	saved settings.Settings
}

func (m *memorySettings) Load() (settings.Settings, error) {
	return m.saved, nil
}

func (m *memorySettings) Save(saved settings.Settings) error {
	m.saved = saved

	return nil
}

func TestServer(t *testing.T) {
	tests := map[string]struct {
		auth       fakeAuth
		player     fakePlayer
		method     string
		path       string
		body       string
		wantStatus int
		wantBody   string
		wantSaved  string
	}{
		"session":           {method: "GET", path: "/api/session", wantStatus: 200, wantBody: spotify.RedirectURI},
		"sign in":           {method: "POST", path: "/api/session", body: `{"clientId":" abc "}`, wantStatus: 204, wantSaved: "abc"},
		"bad client ID":     {auth: fakeAuth{signInErr: spotify.ErrInvalidClientID}, method: "POST", path: "/api/session", body: `{"clientId":"x"}`, wantStatus: 422, wantBody: "Client ID"},
		"token":             {method: "POST", path: "/api/token", wantStatus: 200, wantBody: "token"},
		"signed out":        {auth: fakeAuth{tokenErr: spotify.ErrSignedOut}, method: "POST", path: "/api/token", wantStatus: 401, wantBody: "sign in"},
		"play":              {method: "POST", path: "/api/play", body: `{}`, wantStatus: 204},
		"Spotify said no":   {player: fakePlayer{err: &spotify.APIError{Status: 403, Message: "Premium"}}, method: "POST", path: "/api/play", body: `{}`, wantStatus: 502, wantBody: "403: Premium"},
		"broken body":       {method: "POST", path: "/api/play", body: `{`, wantStatus: 400, wantBody: "request"},
		"unknown API route": {method: "GET", path: "/api/nothing", wantStatus: 404},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			store := &memorySettings{}
			handler := New(Options{Auth: test.auth, Player: test.player, Settings: store, WebDir: t.TempDir()})
			request := httptest.NewRequestWithContext(t.Context(), test.method, test.path, strings.NewReader(test.body))
			response := httptest.NewRecorder()

			handler.ServeHTTP(response, request)

			if response.Code != test.wantStatus || !strings.Contains(response.Body.String(), test.wantBody) {
				t.Fatalf("answered %d %s, want %d with %q", response.Code, response.Body, test.wantStatus, test.wantBody)
			}

			if store.saved.ClientID != test.wantSaved {
				t.Fatalf("saved Client ID %q, want %q", store.saved.ClientID, test.wantSaved)
			}
		})
	}
}
