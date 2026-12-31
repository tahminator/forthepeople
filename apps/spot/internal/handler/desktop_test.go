package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/danielgtaylor/huma/v2/humatest"
	"golang.org/x/oauth2"

	"github.com/tahminator/forthepeople/apps/spot/internal/domain"
	"github.com/tahminator/forthepeople/apps/spot/internal/metrics"
	"github.com/tahminator/forthepeople/apps/spot/internal/service"
	"github.com/tahminator/forthepeople/internal/encryption"
	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/identity"
	"github.com/tahminator/forthepeople/internal/session"
	"github.com/tahminator/forthepeople/internal/users"
)

const desktopPort = "51234"

type allowedUsers struct {
	users.Store

	allowed *users.User
}

func (a *allowedUsers) FindByEmail(ctx context.Context, _ string) (users.User, error) {
	return a.FindByID(ctx, uuid.UUID{})
}

func (a *allowedUsers) FindByID(context.Context, uuid.UUID) (users.User, error) {
	if a.allowed == nil {
		return users.User{}, errs.ErrNotFound
	}

	return *a.allowed, nil
}

func (*allowedUsers) SetGoogleSub(context.Context, uuid.UUID, string, *string) error {
	return nil
}

type memorySessions struct {
	session.Store

	rows map[string]session.Session
}

func (m *memorySessions) Create(_ context.Context, userID uuid.UUID, hash []byte, expiresAt time.Time) error {
	m.rows[string(hash)] = session.Session{UserID: userID, ExpiresAt: expiresAt}

	return nil
}

func (m *memorySessions) FindValidByTokenHash(_ context.Context, hash []byte) (session.Session, error) {
	row, ok := m.rows[string(hash)]
	if !ok {
		return session.Session{}, errs.ErrNotFound
	}

	return row, nil
}

func (*memorySessions) DeleteExpired(context.Context) error {
	return nil
}

type googleAccount struct {
	identity.IdentityProvider
}

func (googleAccount) AuthCodeURL(state, _, _ string) string {
	return "https://accounts.example.com/auth?state=" + state
}

func (googleAccount) Exchange(context.Context, string, string, string) (identity.Claims, error) {
	return identity.Claims{Subject: "sub", Email: "ada@example.com", EmailVerified: true}, nil
}

type desktopFixture struct {
	handler  *DesktopHandler
	api      humatest.TestAPI
	auth     *session.AuthService
	users    *allowedUsers
	sessions *memorySessions
	now      time.Time
	verifier string
	state    string
}

func newDesktopFixture(t *testing.T) *desktopFixture {
	t.Helper()

	sealer, err := encryption.New([]byte(strings.Repeat("k", 32)))
	if err != nil {
		t.Fatal(err)
	}

	f := &desktopFixture{
		users:    &allowedUsers{allowed: &users.User{ID: uuid.New(), Email: "ada@example.com"}},
		sessions: &memorySessions{rows: map[string]session.Session{}},
		now:      time.Now(),
		verifier: oauth2.GenerateVerifier(),
		state:    oauth2.GenerateVerifier(),
	}
	f.auth = session.NewAuthService(f.users, f.sessions, googleAccount{}, metrics.Noop{}, time.Hour)
	cookies := session.CookieConfig{App: domain.App, Secure: true}
	desktop := service.NewDesktopService(f.auth, f.sessions, f.users, sealer, func() time.Time { return f.now })
	f.handler = NewDesktopHandler(desktop, session.NewAuthHandler(f.auth, cookies), cookies)

	_, f.api = humatest.New(t)
	f.handler.RegisterPublic(f.api)

	return f
}

func (f *desktopFixture) loginQuery() url.Values {
	return url.Values{
		"desktop_port":      {desktopPort},
		"desktop_challenge": {oauth2.S256ChallengeFromVerifier(f.verifier)},
		"desktop_state":     {f.state},
	}
}

func (f *desktopFixture) signIn(t *testing.T) (*url.URL, []*http.Cookie) {
	t.Helper()

	login := visit(t, f.handler.Login, "/auth/google/login?"+f.loginQuery().Encode())

	google, err := url.Parse(login.Header().Get("Location"))
	if err != nil || google.Host != "accounts.example.com" {
		t.Fatalf("location = %v, %v, want Google", google, err)
	}

	callback := visit(t, f.handler.Callback, "/auth/google/callback?code=c&state="+google.Query().Get("state"), login.Result().Cookies()...)

	app, err := url.Parse(callback.Header().Get("Location"))
	if err != nil || app.Host != "127.0.0.1:"+desktopPort || app.Path != "/callback" || app.Query().Get("state") != f.state {
		t.Fatalf("location = %v, %v, want the desktop app", app, err)
	}

	return app, callback.Result().Cookies()
}

func (f *desktopFixture) exchange(code, verifier string) (int, string) {
	response := f.api.Post("/api/auth/desktop-session", map[string]string{"code": code, "verifier": verifier})

	var body struct {
		Session string `json:"session"`
	}

	_ = json.Unmarshal(response.Body.Bytes(), &body)

	return response.Code, body.Session
}

func TestDesktopSignIn(t *testing.T) {
	f := newDesktopFixture(t)
	app, cookies := f.signIn(t)

	var browser string

	for _, cookie := range cookies {
		if cookie.Name == session.CookieName(domain.App) {
			browser = cookie.Value
		}
	}

	status, desktop := f.exchange(app.Query().Get("code"), f.verifier)
	if status != http.StatusOK || desktop == "" || desktop == browser {
		t.Fatalf("answered %d, want a session of its own", status)
	}

	for name, raw := range map[string]string{"browser": browser, "desktop": desktop} {
		if user, err := f.auth.ResolveSession(t.Context(), raw); err != nil || user.ID != f.users.allowed.ID {
			t.Fatalf("%s session = %v, %v, want Ada", name, user.ID, err)
		}
	}
}

func TestDesktopSignInIsOnlyForAllowedPeople(t *testing.T) {
	f := newDesktopFixture(t)
	f.users.allowed = nil

	app, _ := f.signIn(t)

	if query := app.Query(); query.Get("error") != "not_allowed" || query.Has("code") || len(f.sessions.rows) != 0 {
		t.Fatalf("sent %v with %d sessions, want refused", query, len(f.sessions.rows))
	}
}

func TestDesktopCodeIsRefused(t *testing.T) {
	tests := map[string]func(f *desktopFixture, code string) (string, string){
		"another app's verifier": func(_ *desktopFixture, code string) (string, string) {
			return code, oauth2.GenerateVerifier()
		},
		"made up code": func(f *desktopFixture, _ string) (string, string) {
			return "forged", f.verifier
		},
		"late": func(f *desktopFixture, code string) (string, string) {
			f.now = f.now.Add(3 * time.Minute)

			return code, f.verifier
		},
		"removed meanwhile": func(f *desktopFixture, code string) (string, string) {
			f.users.allowed = nil

			return code, f.verifier
		},
	}

	for name, change := range tests {
		t.Run(name, func(t *testing.T) {
			f := newDesktopFixture(t)
			app, _ := f.signIn(t)
			code, verifier := change(f, app.Query().Get("code"))

			if status, created := f.exchange(code, verifier); status != http.StatusUnprocessableEntity || created != "" {
				t.Fatalf("answered %d, want refused", status)
			}
		})
	}
}

func TestDesktopLoginChecksTheLink(t *testing.T) {
	for key, value := range map[string]string{
		"desktop_port":      "80",
		"desktop_challenge": "short",
		"desktop_state":     "a;b",
	} {
		t.Run(key, func(t *testing.T) {
			f := newDesktopFixture(t)
			query := f.loginQuery()
			query.Set(key, value)

			if response := visit(t, f.handler.Login, "/auth/google/login?"+query.Encode()); response.Code != http.StatusBadRequest {
				t.Fatalf("answered %d, want refused", response.Code)
			}
		})
	}
}

func TestWebLoginIgnoresAnOldDesktopLogin(t *testing.T) {
	f := newDesktopFixture(t)
	cookies := visit(t, f.handler.Login, "/auth/google/login?"+f.loginQuery().Encode()).Result().Cookies()
	login := visit(t, f.handler.Login, "/auth/google/login")

	google, err := url.Parse(login.Header().Get("Location"))
	if err != nil {
		t.Fatal(err)
	}

	cookies = append(cookies, login.Result().Cookies()...)
	callback := visit(t, f.handler.Callback, "/auth/google/callback?code=c&state="+google.Query().Get("state"), cookies...)

	if location := callback.Header().Get("Location"); strings.Contains(location, "127.0.0.1") {
		t.Fatalf("location = %q, want the web app", location)
	}
}
