package spotify

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"golang.org/x/oauth2"

	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/secret"
)

func answer(t *testing.T, status int, body string, header http.Header) *httptest.Server {
	t.Helper()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		for key, values := range header {
			w.Header()[key] = values
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	}))
	t.Cleanup(server.Close)

	return server
}

func TestRefreshErrors(t *testing.T) {
	tests := []struct {
		name   string
		status int
		body   string
		want   error
	}{
		{name: "revoked", status: http.StatusBadRequest, body: `{"error":"invalid_grant"}`, want: ErrRevoked},
		{name: "down", status: http.StatusBadGateway, body: `oops`, want: errs.ErrUnavailable},
		{name: "busy", status: http.StatusTooManyRequests, body: `{}`, want: errs.ErrUnavailable},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := answer(t, tt.status, tt.body, nil)
			client := NewOAuth(server.Client(), oauth2.Endpoint{TokenURL: server.URL, AuthStyle: oauth2.AuthStyleInHeader}, "id", secret.New("s"), "")

			if _, err := client.Refresh(t.Context(), secret.New("r")); !errors.Is(err, tt.want) {
				t.Fatalf("Refresh() = %v, want %v", err, tt.want)
			}
		})
	}
}

func TestRefreshKeepsTheRefreshTokenWhenSpotifySendsNone(t *testing.T) {
	server := answer(t, http.StatusOK, `{"access_token":"a","token_type":"Bearer","expires_in":3600}`, nil)
	client := NewOAuth(server.Client(), oauth2.Endpoint{TokenURL: server.URL, AuthStyle: oauth2.AuthStyleInHeader}, "id", secret.New("s"), "")

	tokens, err := client.Refresh(t.Context(), secret.New("r"))
	if err != nil {
		t.Fatal(err)
	}

	if tokens.Access != secret.New("a") || tokens.Refresh != secret.New("r") {
		t.Fatal("Refresh() lost a token")
	}
}

func TestPlayerState(t *testing.T) {
	tests := []struct {
		name   string
		status int
		body   string
		want   string
	}{
		{name: "nothing playing", status: http.StatusNoContent},
		{name: "an ad has no item", status: http.StatusOK, body: `{"is_playing":true,"item":null}`},
		{name: "a song", status: http.StatusOK, body: `{"is_playing":true,"item":{"name":"Song"}}`, want: "Song"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := answer(t, tt.status, tt.body, nil)

			state, err := NewAPI(server.URL, server.Client()).PlayerState(t.Context(), secret.New("a"))
			if err != nil {
				t.Fatal(err)
			}

			if got := state != nil; got != (tt.want != "") {
				t.Fatalf("found a song = %v, want %q", got, tt.want)
			}

			if state != nil && state.Item.Name != tt.want {
				t.Fatalf("song = %q, want %q", state.Item.Name, tt.want)
			}
		})
	}
}

func TestProfileErrors(t *testing.T) {
	tests := []struct {
		name   string
		status int
		want   error
	}{
		{name: "not on the app's user list", status: http.StatusForbidden, want: ErrAccountNotAllowed},
		{name: "expired", status: http.StatusUnauthorized, want: ErrRevoked},
		{name: "busy", status: http.StatusTooManyRequests, want: errs.ErrThrottled},
		{name: "down", status: http.StatusInternalServerError, want: errs.ErrUnavailable},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := answer(t, tt.status, `{}`, http.Header{"Retry-After": {"7"}})

			_, err := NewAPI(server.URL, server.Client()).Profile(t.Context(), secret.New("a"))
			if !errors.Is(err, tt.want) {
				t.Fatalf("Profile() = %v, want %v", err, tt.want)
			}

			if throttled, ok := errors.AsType[*errs.ThrottledError](err); ok && throttled.RetryAfter != 7*time.Second {
				t.Fatalf("retry after %s, want 7s", throttled.RetryAfter)
			}
		})
	}
}
