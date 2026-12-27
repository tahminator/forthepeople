package handler_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/humatest"

	"github.com/tahminator/forthepeople/apps/sklcreds/internal/domain"
	"github.com/tahminator/forthepeople/apps/sklcreds/internal/handler"
	"github.com/tahminator/forthepeople/apps/sklcreds/internal/service"
	"github.com/tahminator/forthepeople/internal/encryption"
	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/session"
	"github.com/tahminator/forthepeople/internal/users"
)

const (
	rfcBase32 = "GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ"
	password  = "correct horse battery staple"
)

type fakeCredentials struct {
	rows map[uuid.UUID]domain.Credentials
}

func (f *fakeCredentials) Find(_ context.Context, userID uuid.UUID) (domain.Credentials, error) {
	row, ok := f.rows[userID]
	if !ok {
		return domain.Credentials{}, errs.ErrNotFound
	}

	return row, nil
}

func (f *fakeCredentials) Upsert(_ context.Context, credentials domain.Credentials) (domain.Credentials, error) {
	credentials.UpdatedAt = time.Date(2026, time.December, 27, 15, 4, 5, 0, time.UTC)
	f.rows[credentials.UserID] = credentials

	return credentials, nil
}

func (f *fakeCredentials) Delete(_ context.Context, userID uuid.UUID) error {
	delete(f.rows, userID)

	return nil
}

func newAPI(t *testing.T) (humatest.TestAPI, *fakeCredentials) {
	t.Helper()

	cipher, err := encryption.New([]byte("0123456789abcdefghijklmnopqrstuv"))
	if err != nil {
		t.Fatal(err)
	}

	repo := &fakeCredentials{rows: map[uuid.UUID]domain.Credentials{}}
	credentials := service.NewCredentialService(repo, cipher, func() time.Time { return time.UnixMilli(59_000) })
	user := users.User{ID: uuid.New(), Email: "ada@example.com"}

	_, api := humatest.New(t)

	group := huma.NewGroup(api, "/api")
	group.UseMiddleware(func(ctx huma.Context, next func(huma.Context)) {
		next(session.WithSession(ctx, user, "token"))
	})

	handler.NewCredentialHandler(credentials).Register(group)

	return api, repo
}

func saveBody(email, authenticator string) map[string]any {
	return map[string]any{"email": email, "password": password, "authenticator": authenticator}
}

func assertNoSecrets(t *testing.T, rec *httptest.ResponseRecorder, repo *fakeCredentials) {
	t.Helper()

	body := rec.Body.String()
	secrets := []string{password, rfcBase32, strings.ToLower(rfcBase32)}

	for _, row := range repo.rows {
		secrets = append(secrets, row.PasswordCiphertext, row.TOTPSecretCiphertext)
	}

	for _, value := range secrets {
		if strings.Contains(body, value) {
			t.Fatalf("response leaks %q: %s", value, body)
		}
	}
}

func TestCredentialsLifecycle(t *testing.T) {
	api, repo := newAPI(t)

	empty := api.Get("/api/credentials")
	if empty.Code != http.StatusOK || compact(t, empty.Body.Bytes()) != "{}" {
		t.Fatalf("empty status = %d %s, want 200 {}", empty.Code, empty.Body.String())
	}

	saved := api.Put("/api/credentials", saveBody("ada@school.edu", "otpauth://totp/School:ada?secret="+rfcBase32+"&digits=8"))
	if saved.Code != http.StatusOK {
		t.Fatalf("save status = %d %s", saved.Code, saved.Body.String())
	}

	assertNoSecrets(t, saved, repo)

	want := `{"authenticator":{"algorithm":"SHA1","digits":8,"period":30},"authenticatorSet":true,"email":"ada@school.edu","passwordSet":true,"updatedAt":"2026-12-27T15:04:05Z"}`
	if got := compact(t, saved.Body.Bytes()); got != want {
		t.Errorf("saved = %s, want %s", got, want)
	}

	status := api.Get("/api/credentials")
	assertNoSecrets(t, status, repo)

	if got := compact(t, status.Body.Bytes()); got != `{"credentials":`+want+`}` {
		t.Errorf("status = %s", got)
	}

	login := api.Post("/api/credentials/test")
	if login.Code != http.StatusOK {
		t.Fatalf("test status = %d %s", login.Code, login.Body.String())
	}

	if got := compact(t, login.Body.Bytes()); got != `{"email":"ada@school.edu","password":"`+password+`","totp":{"code":"94287082","remainingMs":1000}}` {
		t.Errorf("test = %s", got)
	}

	deleted := api.Delete("/api/credentials")
	if deleted.Code != http.StatusNoContent {
		t.Fatalf("delete status = %d %s", deleted.Code, deleted.Body.String())
	}

	if after := api.Get("/api/credentials"); compact(t, after.Body.Bytes()) != "{}" {
		t.Errorf("status after delete = %s, want {}", after.Body.String())
	}

	if again := api.Delete("/api/credentials"); again.Code != http.StatusNoContent {
		t.Errorf("second delete status = %d, want 204", again.Code)
	}
}

func TestTestWithoutCredentialsIsNotFound(t *testing.T) {
	api, _ := newAPI(t)

	rec := api.Post("/api/credentials/test")

	if rec.Code != http.StatusNotFound || !strings.Contains(rec.Body.String(), "no school login is saved in sklcreds yet") {
		t.Fatalf("status = %d %s, want 404 saying nothing is saved", rec.Code, rec.Body.String())
	}
}

func TestSaveRejectsInvalidInput(t *testing.T) {
	tests := []struct {
		name   string
		body   map[string]any
		detail string
	}{
		{name: "email", body: saveBody("ada", rfcBase32), detail: "enter one school email address"},
		{name: "hotp", body: saveBody("ada@school.edu", "otpauth://hotp/ada?secret="+rfcBase32), detail: "counter-based (HOTP) authenticators aren't supported"},
		{name: "base32", body: saveBody("ada@school.edu", "not a key!"), detail: "the authenticator key isn't valid"},
		{name: "long period", body: saveBody("ada@school.edu", "otpauth://totp/ada?secret="+rfcBase32+"&period=900"), detail: "period must be a whole number of seconds"},
		{name: "missing password", body: map[string]any{"email": "ada@school.edu", "authenticator": rfcBase32}, detail: "password"},
		{name: "empty authenticator", body: saveBody("ada@school.edu", ""), detail: "authenticator"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			api, repo := newAPI(t)

			rec := api.Put("/api/credentials", tt.body)

			if rec.Code != http.StatusUnprocessableEntity || !strings.Contains(rec.Body.String(), tt.detail) {
				t.Fatalf("status = %d %s, want 422 mentioning %q", rec.Code, rec.Body.String(), tt.detail)
			}

			if len(repo.rows) != 0 {
				t.Errorf("stored %d sets after a refused save", len(repo.rows))
			}
		})
	}
}

func compact(t *testing.T, body []byte) string {
	t.Helper()

	var value map[string]any

	if err := json.Unmarshal(body, &value); err != nil {
		t.Fatalf("decode %q: %v", body, err)
	}

	delete(value, "$schema")

	encoded, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}

	return string(encoded)
}
