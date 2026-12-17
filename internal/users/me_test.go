package users

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
	"uuid"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/humatest"
)

var testTermsUpdatedAt = time.Date(2026, time.December, 13, 0, 0, 0, 0, time.UTC)

type registrar interface {
	Register(api huma.API)
}

func newAPI(t *testing.T, user User, handler registrar) humatest.TestAPI {
	t.Helper()

	_, api := humatest.New(t)

	grp := huma.NewGroup(api, "/api")
	grp.UseMiddleware(func(ctx huma.Context, next func(huma.Context)) {
		next(WithCurrent(ctx, user))
	})

	handler.Register(grp)

	return api
}

func newTestUser() User {
	return User{ID: uuid.New(), Email: "ada@example.com"}
}

func decode[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()

	var out T

	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode %q: %v", rec.Body.String(), err)
	}

	return out
}

type meRegistrar struct {
	handler *MeHandler
}

func (m meRegistrar) Register(api huma.API) {
	m.handler.Register(api, "")
}

type acceptingUsers struct{}

func (acceptingUsers) AcceptTerms(_ context.Context, actor User) (User, error) {
	accepted := testTermsUpdatedAt.Add(time.Hour)
	actor.TermsAcceptedAt = &accepted

	return actor, nil
}

func TestMeReturnsSessionUser(t *testing.T) {
	user := newTestUser()
	user.Name = new("Ada Lovelace")
	user.GoogleSub = new("google-sub-1")
	api := newAPI(t, user, meRegistrar{NewMeHandler(acceptingUsers{}, testTermsUpdatedAt)})

	rec := api.Get("/api/me")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body %s", rec.Code, http.StatusOK, rec.Body.String())
	}

	body := decode[map[string]any](t, rec)

	want := map[string]any{"id": user.ID.String(), "email": "ada@example.com", "name": "Ada Lovelace", "termsAccepted": false}

	for key, value := range want {
		if body[key] != value {
			t.Errorf("%s = %#v, want %#v", key, body[key], value)
		}
	}

	if _, ok := body["googleSub"]; ok {
		t.Error("response exposes googleSub")
	}
}

func TestAcceptTermsMarksTheUserAsAccepted(t *testing.T) {
	api := newAPI(t, newTestUser(), meRegistrar{NewMeHandler(acceptingUsers{}, testTermsUpdatedAt)})

	rec := api.Put("/api/me/terms")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body %s", rec.Code, http.StatusOK, rec.Body.String())
	}

	if body := decode[map[string]any](t, rec); body["termsAccepted"] != true {
		t.Errorf("termsAccepted = %#v, want true", body["termsAccepted"])
	}
}

func TestAcceptedTermsSince(t *testing.T) {
	before := testTermsUpdatedAt.Add(-time.Second)

	tests := []struct {
		name     string
		accepted *time.Time
		want     bool
	}{
		{name: "never accepted", accepted: nil, want: false},
		{name: "accepted older terms", accepted: &before, want: false},
		{name: "accepted at the update", accepted: &testTermsUpdatedAt, want: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := (User{TermsAcceptedAt: tt.accepted}).AcceptedTermsSince(testTermsUpdatedAt); got != tt.want {
				t.Fatalf("AcceptedTermsSince = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSessionUserMissingFromContext(t *testing.T) {
	if got := Current(context.Background()); got != (User{}) {
		t.Errorf("Current(empty) = %+v, want zero user", got)
	}
}
