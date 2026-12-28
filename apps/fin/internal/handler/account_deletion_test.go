package handler_test

import (
	"context"
	"net/http"
	"slices"
	"testing"
	"uuid"

	"github.com/danielgtaylor/huma/v2/humatest"

	"github.com/tahminator/forthepeople/apps/fin/internal/domain"
	"github.com/tahminator/forthepeople/apps/fin/internal/handler"
	"github.com/tahminator/forthepeople/apps/fin/internal/repository"
	"github.com/tahminator/forthepeople/apps/fin/internal/service"
	"github.com/tahminator/forthepeople/internal/session"
	"github.com/tahminator/forthepeople/internal/users"
)

type deletableUsers struct {
	repository.UserRepository
	deleted []uuid.UUID
}

func (d *deletableUsers) Delete(_ context.Context, id uuid.UUID) error {
	d.deleted = append(d.deleted, id)

	return nil
}

type noLeaver struct{}

func (noLeaver) Leave(context.Context) error {
	return nil
}

type stubRevoker struct {
	unrevoked []string
}

func (s stubRevoker) RevokeAll(context.Context, uuid.UUID) ([]string, error) {
	return s.unrevoked, nil
}

func newDeletionAPI(t *testing.T, users *deletableUsers, unrevoked []string) (humatest.TestAPI, uuid.UUID) {
	t.Helper()

	user := newUser()
	deletion := handler.NewAccountDeletionHandler(
		service.NewUserService(users, noLeaver{}, stubRevoker{unrevoked: unrevoked}),
		session.CookieConfig{App: domain.App, Domain: "fin.example.com", Secure: true},
	)

	return newAPI(t, user, deletion), user.ID
}

func TestDeleteMeRemovesUserAndClearsCookie(t *testing.T) {
	deletable := &deletableUsers{}
	api, userID := newDeletionAPI(t, deletable, []string{"Chase"})

	rec := api.Delete("/api/me", map[string]any{"confirmation": users.AccountDeletionPhrase})

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body %s", rec.Code, http.StatusOK, rec.Body.String())
	}

	if !slices.Equal(deletable.deleted, []uuid.UUID{userID}) {
		t.Fatalf("deleted %v, want %v", deletable.deleted, userID)
	}

	body := decode[map[string][]string](t, rec)
	if !slices.Equal(body["unrevokedInstitutions"], []string{"Chase"}) {
		t.Errorf("unrevokedInstitutions = %v, want [Chase]", body["unrevokedInstitutions"])
	}

	cookie, err := http.ParseSetCookie(rec.Header().Get("Set-Cookie"))
	if err != nil {
		t.Fatalf("parse Set-Cookie %q: %v", rec.Header().Get("Set-Cookie"), err)
	}

	if cookie.Name != session.CookieName(domain.App) || cookie.Value != "" || cookie.MaxAge >= 0 {
		t.Errorf("cookie = %+v, want cleared %s", cookie, session.CookieName(domain.App))
	}
}

func TestDeleteMeRequiresThePhrase(t *testing.T) {
	deletable := &deletableUsers{}
	api, _ := newDeletionAPI(t, deletable, []string{})

	rec := api.Delete("/api/me", map[string]any{"confirmation": "yes"})

	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want %d; body %s", rec.Code, http.StatusUnprocessableEntity, rec.Body.String())
	}

	if len(deletable.deleted) != 0 {
		t.Fatalf("deleted %v without confirmation", deletable.deleted)
	}

	if rec.Header().Get("Set-Cookie") != "" {
		t.Error("session cookie cleared on a refused deletion")
	}
}
