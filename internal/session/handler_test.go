package session

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/humatest"

	"github.com/tahminator/forthepeople/internal/errs"

	"github.com/tahminator/forthepeople/internal/identity"
	"github.com/tahminator/forthepeople/internal/telemetry"
	"github.com/tahminator/forthepeople/internal/token"
	"github.com/tahminator/forthepeople/internal/users"
)

const sessionToken = "token"

func newSessionAPI(t *testing.T, handler *AuthHandler) humatest.TestAPI {
	t.Helper()

	_, api := humatest.New(t)

	grp := huma.NewGroup(api, "/api")
	grp.UseMiddleware(func(ctx huma.Context, next func(huma.Context)) {
		next(WithSession(ctx, users.User{ID: uuid.New(), Email: "ada@example.com"}, sessionToken))
	})

	handler.Register(grp)

	return api
}

func newAuthHandler(sessions Store) *AuthHandler {
	auth := NewAuthService(nil, sessions, nil, telemetry.Noop{}, time.Hour)

	return NewAuthHandler(auth, CookieConfig{App: "app", Domain: "app.example.com", Secure: true})
}

func TestLogoutDeletesSessionAndClearsCookie(t *testing.T) {
	var deleted []byte

	sessions := &fakeSessions{
		findValidByTokenHash: func(context.Context, []byte) (Session, error) {
			return Session{}, errs.ErrNotFound
		},
		delete: func(_ context.Context, tokenHash []byte) error {
			deleted = tokenHash

			return nil
		},
	}
	api := newSessionAPI(t, newAuthHandler(sessions))

	rec := api.Post("/api/auth/logout")

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d; body %s", rec.Code, http.StatusNoContent, rec.Body.String())
	}

	if !bytes.Equal(deleted, token.Hash(sessionToken)) {
		t.Errorf("deleted hash = %x, want %x", deleted, token.Hash(sessionToken))
	}

	cookie, err := http.ParseSetCookie(rec.Header().Get("Set-Cookie"))
	if err != nil {
		t.Fatalf("parse Set-Cookie %q: %v", rec.Header().Get("Set-Cookie"), err)
	}

	if cookie.Name != CookieName("app") || cookie.Value != "" || cookie.MaxAge >= 0 || !cookie.HttpOnly || !cookie.Secure {
		t.Errorf("cookie = %+v, want cleared HttpOnly Secure %s", cookie, CookieName("app"))
	}

	if cookie.SameSite != http.SameSiteStrictMode || cookie.Path != "/" || cookie.Domain != "app.example.com" {
		t.Errorf("cookie = %+v, want SameSite=Strict Path=/ Domain=app.example.com", cookie)
	}
}

type loginIdentity struct {
	identity.IdentityProvider
}

func (loginIdentity) AuthCodeURL(state, _, _ string) string {
	return "https://accounts.example.com/auth?state=" + state
}

func login(t *testing.T, query string) *httptest.ResponseRecorder {
	t.Helper()

	handler := NewAuthHandler(NewAuthService(nil, nil, loginIdentity{}, telemetry.Noop{}, time.Hour), CookieConfig{App: "app"})
	rec := httptest.NewRecorder()

	handler.Login(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/auth/google/login"+query, nil))

	return rec
}

func TestRoutesLoginSetsPendingCookie(t *testing.T) {
	rec := login(t, "")

	if rec.Code != http.StatusFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusFound)
	}

	if location := rec.Header().Get("Location"); !strings.HasPrefix(location, "https://accounts.example.com/auth?state=") {
		t.Errorf("Location = %q, want identity provider URL", location)
	}

	cookie, err := http.ParseSetCookie(rec.Header().Get("Set-Cookie"))
	if err != nil {
		t.Fatalf("parse Set-Cookie %q: %v", rec.Header().Get("Set-Cookie"), err)
	}

	if cookie.Name != "app_oauth" || cookie.Path != "/auth/google/callback" || len(strings.Split(cookie.Value, ".")) != 3 {
		t.Errorf("cookie = %+v, want app_oauth on the callback path with state.nonce.verifier", cookie)
	}
}

func TestRoutesLoginCarriesOnlyValidConsentRequests(t *testing.T) {
	valid := strings.Repeat("a", 43)

	tests := []struct {
		query string
		parts int
	}{
		{query: "?consent=" + valid, parts: 4},
		{query: "?consent=https://evil.example.com", parts: 3},
		{query: "?consent=" + strings.Repeat("a", 42), parts: 3},
		{query: "?consent=" + strings.Repeat("$", 43), parts: 3},
	}

	for _, tt := range tests {
		rec := login(t, tt.query)

		cookie, err := http.ParseSetCookie(rec.Header().Get("Set-Cookie"))
		if err != nil {
			t.Fatalf("parse Set-Cookie: %v", err)
		}

		parts := strings.Split(cookie.Value, ".")
		if len(parts) != tt.parts {
			t.Errorf("%s: cookie has %d parts, want %d", tt.query, len(parts), tt.parts)
		}

		if tt.parts == 4 && parts[3] != valid {
			t.Errorf("%s: consent part = %q", tt.query, parts[3])
		}
	}
}
