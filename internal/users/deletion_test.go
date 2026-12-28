package users

import (
	"context"
	"net/http"
	"slices"
	"testing"
	"uuid"

	"github.com/danielgtaylor/huma/v2/humatest"
)

type deletableUsers struct {
	Accounts
	deleted []uuid.UUID
}

func (d *deletableUsers) Delete(_ context.Context, id uuid.UUID) error {
	d.deleted = append(d.deleted, id)

	return nil
}

func clearedSession() *http.Cookie {
	return &http.Cookie{Name: "app_session", Path: "/", MaxAge: -1, HttpOnly: true, Secure: true, SameSite: http.SameSiteStrictMode}
}

func newDeletionAPI(t *testing.T, users *deletableUsers) (humatest.TestAPI, uuid.UUID) {
	t.Helper()

	user := newTestUser()
	deletion := NewAccountDeletionHandler(NewService(users, &leaver{}), clearedSession)

	return newAPI(t, user, deletion), user.ID
}

func TestDeleteMeRemovesUserAndClearsCookie(t *testing.T) {
	users := &deletableUsers{}
	api, userID := newDeletionAPI(t, users)

	rec := api.Delete("/api/me", map[string]any{"confirmation": AccountDeletionPhrase})

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d; body %s", rec.Code, http.StatusNoContent, rec.Body.String())
	}

	if !slices.Equal(users.deleted, []uuid.UUID{userID}) {
		t.Fatalf("deleted %v, want %v", users.deleted, userID)
	}

	cookie, err := http.ParseSetCookie(rec.Header().Get("Set-Cookie"))
	if err != nil {
		t.Fatalf("parse Set-Cookie %q: %v", rec.Header().Get("Set-Cookie"), err)
	}

	if cookie.Name != "app_session" || cookie.Value != "" || cookie.MaxAge >= 0 {
		t.Errorf("cookie = %+v, want cleared app_session", cookie)
	}
}

func TestDeleteMeRequiresThePhrase(t *testing.T) {
	users := &deletableUsers{}
	api, _ := newDeletionAPI(t, users)

	rec := api.Delete("/api/me", map[string]any{"confirmation": "yes"})

	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want %d; body %s", rec.Code, http.StatusUnprocessableEntity, rec.Body.String())
	}

	if len(users.deleted) != 0 {
		t.Fatalf("deleted %v without confirmation", users.deleted)
	}

	if rec.Header().Get("Set-Cookie") != "" {
		t.Error("session cookie cleared on a refused deletion")
	}
}
