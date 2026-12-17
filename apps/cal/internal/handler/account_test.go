package handler_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/tahminator/forthepeople/apps/cal/internal/domain"
	"github.com/tahminator/forthepeople/internal/session"
	"github.com/tahminator/forthepeople/internal/users"

	"github.com/tahminator/forthepeople/apps/cal/internal/handler"
)

func TestGoogleCallbackNavigatesImmediatelyWithContinueFallback(t *testing.T) {
	api := handler.NewAccountHandler(nil, nil, session.CookieConfig{})
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/accounts/google/callback?code=abc&state=xyz", nil)
	rec := httptest.NewRecorder()

	api.GoogleCallback(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	body := rec.Body.String()
	if !strings.Contains(body, `location.replace("/accounts/google/finish?code=abc&state=xyz")`) {
		t.Errorf("body lacks immediate redirect: %s", body)
	}
	if !strings.Contains(body, `href="/accounts/google/finish?code=abc&amp;state=xyz">Continue</a>`) {
		t.Errorf("body lacks Continue fallback: %s", body)
	}
}

func TestGoogleFinishUsesHandoffSessionWhenStrictCookieIsMissing(t *testing.T) {
	acceptedAt := domain.TermsUpdatedAt.Add(time.Second)
	user := users.User{ID: uuid.New(), TermsAcceptedAt: &acceptedAt}
	sessions := accountSessionResolver{token: "handoff-token", user: user}
	api := handler.NewAccountHandler(nil, sessions, session.CookieConfig{Secure: true})
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/accounts/google/finish?error=access_denied", nil)
	req.AddCookie(&http.Cookie{
		Name:     "cal_account_session",
		Value:    sessions.token,
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
	})
	rec := httptest.NewRecorder()

	api.GoogleFinish(rec, req)

	if rec.Code != http.StatusSeeOther {
		t.Fatalf("status = %d, want %d; body %s", rec.Code, http.StatusSeeOther, rec.Body.String())
	}
	if got := rec.Header().Get("Location"); got != "/settings/accounts/new?error=denied" {
		t.Errorf("Location = %q, want denied redirect", got)
	}

	for _, cookie := range rec.Result().Cookies() {
		if cookie.Name != "cal_account_session" {
			continue
		}
		if cookie.Path != "/accounts/google/finish" || cookie.MaxAge >= 0 || !cookie.HttpOnly || !cookie.Secure || cookie.SameSite != http.SameSiteLaxMode {
			t.Errorf("handoff cookie = %+v, want cleared, HttpOnly Secure Lax cookie scoped to finish", cookie)
		}
		return
	}

	t.Error("response did not clear the handoff cookie")
}

type accountSessionResolver struct {
	token string
	user  users.User
}

func (s accountSessionResolver) ResolveSession(_ context.Context, token string) (users.User, error) {
	if token != s.token {
		return users.User{}, session.ErrUnauthenticated
	}

	return s.user, nil
}
