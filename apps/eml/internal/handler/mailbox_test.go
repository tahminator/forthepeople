package handler_test

import (
	"cmp"
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/apps/eml/internal/handler"
	"github.com/tahminator/forthepeople/apps/eml/internal/mail"
	"github.com/tahminator/forthepeople/apps/eml/internal/repository"
	"github.com/tahminator/forthepeople/apps/eml/internal/service"
	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/ratelimit"
	"github.com/tahminator/forthepeople/internal/session"
	"github.com/tahminator/forthepeople/internal/users"
)

type mailboxStore struct {
	repository.MailboxRepository
	rows []domain.Mailbox
}

func (s *mailboxStore) List(_ context.Context, userID uuid.UUID) ([]domain.Mailbox, error) {
	var out []domain.Mailbox

	for _, row := range s.rows {
		if row.UserID == userID {
			out = append(out, row)
		}
	}

	slices.SortStableFunc(out, func(a, b domain.Mailbox) int {
		return cmp.Compare(a.Position, b.Position)
	})

	return out, nil
}

func (s *mailboxStore) Find(_ context.Context, userID, id uuid.UUID) (domain.Mailbox, error) {
	for _, row := range s.rows {
		if row.UserID == userID && row.ID == id {
			return row, nil
		}
	}

	return domain.Mailbox{}, errs.ErrNotFound
}

func (s *mailboxStore) FindByEmail(_ context.Context, userID uuid.UUID, email string) (domain.Mailbox, error) {
	for _, row := range s.rows {
		if row.UserID == userID && strings.EqualFold(row.Email, email) {
			return row, nil
		}
	}

	return domain.Mailbox{}, errs.ErrNotFound
}

func (s *mailboxStore) Create(ctx context.Context, userID uuid.UUID, mailbox domain.NewMailbox, _ int) (domain.Mailbox, error) {
	s.rows = append(s.rows, domain.Mailbox{
		ID:                 mailbox.ID,
		UserID:             userID,
		Kind:               mailbox.Kind,
		Email:              mailbox.Email,
		Color:              mailbox.Color,
		Status:             domain.MailboxStatusActive,
		IMAPHost:           mailbox.Credentials.IMAPHost,
		IMAPPort:           mailbox.Credentials.IMAPPort,
		IMAPSecurity:       mailbox.Credentials.IMAPSecurity,
		SMTPHost:           mailbox.Credentials.SMTPHost,
		SMTPPort:           mailbox.Credentials.SMTPPort,
		SMTPSecurity:       mailbox.Credentials.SMTPSecurity,
		Username:           mailbox.Credentials.Username,
		PasswordCiphertext: mailbox.Credentials.PasswordCiphertext,
	})

	return s.Find(ctx, userID, mailbox.ID)
}

func (s *mailboxStore) Update(ctx context.Context, userID, id uuid.UUID, _ domain.MailboxUpdate) (domain.Mailbox, error) {
	return s.Find(ctx, userID, id)
}

func (s *mailboxStore) Reorder(_ context.Context, userID uuid.UUID, ids []uuid.UUID) error {
	positions := make(map[uuid.UUID]int, len(ids))

	for index, id := range ids {
		positions[id] = index
	}

	for index, row := range s.rows {
		if row.UserID != userID {
			continue
		}

		if pos, ok := positions[row.ID]; ok {
			row.Position = pos
			s.rows[index] = row
		}
	}

	return nil
}

func (s *mailboxStore) Delete(_ context.Context, userID, id uuid.UUID) error {
	for i, row := range s.rows {
		if row.UserID == userID && row.ID == id {
			s.rows = append(s.rows[:i], s.rows[i+1:]...)

			return nil
		}
	}

	return errs.ErrNotFound
}

type prefixSealer struct{}

func (prefixSealer) EncryptBound(plaintext, _ string) string {
	return "sealed:" + strings.ToUpper(plaintext)
}

func (prefixSealer) DecryptBound(encoded, _ string) (string, error) {
	return strings.ToLower(strings.TrimPrefix(encoded, "sealed:")), nil
}

type acceptingProvider struct{}

func (acceptingProvider) Verify(_ context.Context, account mail.Account) (mail.Identity, error) {
	return mail.Identity{Email: account.Email}, nil
}

type unusedGoogle struct {
	mail.GoogleAuthorizer
}

func (unusedGoogle) AuthCodeURL(state, _, _, _ string) string {
	return "https://accounts.google.com/o/oauth2/auth?state=" + state
}

type openRateLimits struct {
	ratelimit.Store
}

func (openRateLimits) Hit(context.Context, ratelimit.Scope, string, time.Duration) (ratelimit.Hit, error) {
	return ratelimit.Hit{Hits: 1}, nil
}

func (openRateLimits) DeleteExpired(context.Context) error {
	return nil
}

type staticSessions struct {
	user users.User
}

func (s staticSessions) ResolveSession(_ context.Context, token string) (users.User, error) {
	if token != sessionToken {
		return users.User{}, session.ErrUnauthenticated
	}

	return s.user, nil
}

func newMailboxHandler(store *mailboxStore, user users.User) *handler.MailboxHandler {
	mailboxes := service.NewMailboxService(
		store,
		prefixSealer{},
		unusedGoogle{},
		service.MailboxProviders{Google: acceptingProvider{}, IMAP: acceptingProvider{}},
		nil,
		ratelimit.NewLimiter(openRateLimits{}),
	)

	return handler.NewMailboxHandler(mailboxes, staticSessions{user: user}, session.CookieConfig{Secure: true})
}

const imapBody = `{
	"email": "me@custom.example",
	"password": "hunter2-app-password",
	"imap": {"host": "imap.custom.example", "port": 993, "security": "tls"},
	"smtp": {"host": "smtp.custom.example", "port": 587, "security": "starttls"}
}`

func TestAddIMAPMailboxNeverReturnsSecrets(t *testing.T) {
	user := newUser()
	store := &mailboxStore{}
	api := newAPI(t, user, newMailboxHandler(store, user))

	rec := api.Post("/api/mailboxes/imap", strings.NewReader(imapBody))
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, body %s", rec.Code, rec.Body.String())
	}

	if *store.rows[0].PasswordCiphertext != "sealed:HUNTER2-APP-PASSWORD" {
		t.Fatalf("stored %q, want the sealed password", *store.rows[0].PasswordCiphertext)
	}

	list := api.Get("/api/mailboxes")

	for _, body := range []string{rec.Body.String(), list.Body.String()} {
		lower := strings.ToLower(body)

		for _, leak := range []string{"hunter2", "sealed:", "ciphertext", "password", "refresh"} {
			if strings.Contains(lower, leak) {
				t.Fatalf("response contains %q: %s", leak, body)
			}
		}
	}

	got := decode[handler.MailboxList](t, list)
	if got.Limit != domain.MailboxLimit || len(got.Items) != 1 || got.Items[0].IMAP.Host != "imap.custom.example" {
		t.Fatalf("list = %+v", got)
	}
}

func TestAddIMAPMailboxRefusesPlainText(t *testing.T) {
	user := newUser()
	api := newAPI(t, user, newMailboxHandler(&mailboxStore{}, user))

	body := strings.Replace(imapBody, `"security": "tls"`, `"security": "none"`, 1)

	if rec := api.Post("/api/mailboxes/imap", strings.NewReader(body)); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want 422", rec.Code)
	}
}

func TestMailboxTenancy(t *testing.T) {
	owner := newUser()
	other := newUser()
	id := uuid.New()
	store := &mailboxStore{rows: []domain.Mailbox{{ID: id, UserID: owner.ID, Kind: domain.MailboxKindIMAP, Email: "me@custom.example"}}}
	api := newAPI(t, other, newMailboxHandler(store, other))

	for name, rec := range map[string]*httptest.ResponseRecorder{
		"patch":    api.Patch("/api/mailboxes/"+id.String(), strings.NewReader(`{"displayName":"Mine"}`)),
		"password": api.Put("/api/mailboxes/"+id.String()+"/password", strings.NewReader(`{"password":"x"}`)),
		"delete":   api.Delete("/api/mailboxes/" + id.String()),
	} {
		if rec.Code != http.StatusNotFound {
			t.Fatalf("%s: status = %d, want 404", name, rec.Code)
		}
	}

	if len(store.rows) != 1 {
		t.Fatal("another user removed the mailbox")
	}

	if list := decode[handler.MailboxList](t, api.Get("/api/mailboxes")); len(list.Items) != 0 {
		t.Fatalf("another user listed %v", list.Items)
	}
}

func TestGoogleCallbackNeedsNoSession(t *testing.T) {
	h := newMailboxHandler(&mailboxStore{}, newUser())
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet,
		"/mailboxes/google/callback?state=s%22%3E&code=4%2Fabc&scope=gmail&authuser=1&extra=%3Cscript%3E", http.NoBody)

	rec := httptest.NewRecorder()
	h.GoogleCallback(rec, req)

	if rec.Code != http.StatusOK || rec.Header().Get("Location") != "" {
		t.Fatalf("callback = %d Location %q, want 200 with no redirect", rec.Code, rec.Header().Get("Location"))
	}

	if cookies := rec.Result().Cookies(); len(cookies) != 0 {
		t.Fatalf("callback set cookies %v; the pending cookie belongs to the finish step", cookies)
	}

	if rec.Header().Get("Referrer-Policy") != "no-referrer" || rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("headers = %v, want no-referrer and no-store", rec.Header())
	}

	body := rec.Body.String()
	want := `content="0;url=/mailboxes/google/finish?code=4%2Fabc&amp;state=s%22%3E"`

	if !strings.Contains(body, want) {
		t.Fatalf("body %q does not navigate to %s", body, want)
	}

	if strings.Contains(body, "script") || strings.Contains(body, "authuser") {
		t.Fatalf("body %q forwards query values it should drop", body)
	}
}

func TestGoogleStartPendingCookieReachesFinish(t *testing.T) {
	user := newUser()
	user.TermsAcceptedAt = new(domain.TermsUpdatedAt)

	h := newMailboxHandler(&mailboxStore{}, user)
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/mailboxes/google/start?email=z@workspace.example", http.NoBody)
	req.AddCookie(&http.Cookie{Name: session.CookieName(domain.App), Value: sessionToken, HttpOnly: true, Secure: true, SameSite: http.SameSiteStrictMode})

	rec := httptest.NewRecorder()
	h.GoogleStart(rec, req)

	cookies := rec.Result().Cookies()
	if rec.Code != http.StatusFound || len(cookies) != 1 {
		t.Fatalf("start = %d cookies %v, want a redirect to Google with the pending cookie", rec.Code, cookies)
	}

	for _, path := range []string{"/mailboxes/google/callback", "/mailboxes/google/finish"} {
		if !strings.HasPrefix(path, cookies[0].Path) {
			t.Errorf("pending cookie path %q does not cover %s", cookies[0].Path, path)
		}
	}

	if cookies[0].SameSite != http.SameSiteLaxMode {
		t.Errorf("pending cookie SameSite = %v, want Lax", cookies[0].SameSite)
	}
}

func TestGoogleFinishRedirects(t *testing.T) {
	user := newUser()
	user.TermsAcceptedAt = new(domain.TermsUpdatedAt)

	tests := []struct {
		name   string
		query  string
		cookie bool
		want   string
	}{
		{name: "signed out", query: "code=x", want: "/login"},
		{name: "user cancelled", query: "error=access_denied", cookie: true, want: "/settings/mailboxes/new?error=denied"},
		{name: "workspace admin blocks eml", query: "error=admin_policy_enforced", cookie: true, want: "/settings/mailboxes/new?error=admin_policy"},
		{name: "state without a pending cookie", query: "code=x&state=y", cookie: true, want: "/settings/mailboxes/new?error=failed"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			h := newMailboxHandler(&mailboxStore{}, user)
			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/mailboxes/google/finish?"+test.query, http.NoBody)

			if test.cookie {
				req.AddCookie(&http.Cookie{Name: session.CookieName(domain.App), Value: sessionToken, HttpOnly: true, Secure: true, SameSite: http.SameSiteStrictMode})
			}

			rec := httptest.NewRecorder()
			h.GoogleFinish(rec, req)

			location, _ := url.QueryUnescape(rec.Header().Get("Location"))
			if rec.Code != http.StatusSeeOther || location != test.want {
				t.Fatalf("redirect = %d %q, want %q", rec.Code, location, test.want)
			}
		})
	}
}

func TestReorderMailboxes(t *testing.T) {
	user := newUser()
	other := newUser()
	first, second, third := uuid.New(), uuid.New(), uuid.New()
	foreign := uuid.New()
	store := &mailboxStore{rows: []domain.Mailbox{
		{ID: first, UserID: user.ID, Kind: domain.MailboxKindIMAP, Email: "a@custom.example", Position: 0},
		{ID: second, UserID: user.ID, Kind: domain.MailboxKindIMAP, Email: "b@custom.example", Position: 1},
		{ID: third, UserID: user.ID, Kind: domain.MailboxKindIMAP, Email: "c@custom.example", Position: 2},
		{ID: foreign, UserID: other.ID, Kind: domain.MailboxKindIMAP, Email: "other@custom.example", Position: 0},
	}}
	api := newAPI(t, user, newMailboxHandler(store, user))

	body := `{"mailboxIds":["` + third.String() + `","` + first.String() + `","` + second.String() + `"]}`

	rec := api.Put("/api/mailboxes/order", strings.NewReader(body))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body %s", rec.Code, rec.Body.String())
	}

	got := decode[handler.MailboxList](t, rec)
	if len(got.Items) != 3 || got.Items[0].ID != third || got.Items[1].ID != first || got.Items[2].ID != second {
		t.Fatalf("items = %+v", got.Items)
	}

	listed := decode[handler.MailboxList](t, api.Get("/api/mailboxes"))
	if len(listed.Items) != 3 || listed.Items[0].ID != third || listed.Items[0].Position != 0 || listed.Items[2].Position != 2 {
		t.Fatalf("listed = %+v", listed.Items)
	}

	for name, invalidBody := range map[string]string{
		"empty":     `{"mailboxIds":[]}`,
		"duplicate": `{"mailboxIds":["` + first.String() + `","` + first.String() + `","` + second.String() + `"]}`,
		"missing":   `{"mailboxIds":["` + first.String() + `","` + second.String() + `"]}`,
		"foreign":   `{"mailboxIds":["` + first.String() + `","` + second.String() + `","` + foreign.String() + `"]}`,
	} {
		invalid := api.Put("/api/mailboxes/order", strings.NewReader(invalidBody))
		if invalid.Code != http.StatusUnprocessableEntity {
			t.Fatalf("%s: status = %d, want 422, body %s", name, invalid.Code, invalid.Body.String())
		}
	}
}
