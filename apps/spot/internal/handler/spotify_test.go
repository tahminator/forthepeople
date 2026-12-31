package handler

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/humatest"
	"golang.org/x/oauth2"

	"github.com/tahminator/forthepeople/apps/spot/internal/domain"
	"github.com/tahminator/forthepeople/apps/spot/internal/service"
	"github.com/tahminator/forthepeople/apps/spot/internal/spotify"
	"github.com/tahminator/forthepeople/internal/encryption"
	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/secret"
	"github.com/tahminator/forthepeople/internal/session"
	"github.com/tahminator/forthepeople/internal/users"
)

type oneConnection struct {
	saved *domain.Connection
}

func (o *oneConnection) Find(context.Context, uuid.UUID) (domain.Connection, error) {
	if o.saved == nil {
		return domain.Connection{}, errs.ErrNotFound
	}

	return *o.saved, nil
}

func (o *oneConnection) Upsert(_ context.Context, connection domain.Connection) (domain.Connection, error) {
	o.saved = &connection

	return connection, nil
}

func (o *oneConnection) ReplaceRefreshToken(context.Context, uuid.UUID, string, string) error {
	return nil
}

func (o *oneConnection) Delete(context.Context, uuid.UUID) error {
	o.saved = nil

	return nil
}

func (o *oneConnection) DeleteRefreshToken(context.Context, uuid.UUID, string) error {
	o.saved = nil

	return nil
}

type fakeResolver struct {
	user users.User
}

func (f fakeResolver) ResolveSession(_ context.Context, token string) (users.User, error) {
	if token != "session" {
		return users.User{}, session.ErrUnauthenticated
	}

	return f.user, nil
}

type nobody struct{}

func (nobody) SignedInOnWeb(context.Context, uuid.UUID, spotify.Profile) error {
	return nil
}

type fixture struct {
	handler     *SpotifyHandler
	api         humatest.TestAPI
	connections *oneConnection
	profile     int
	onDesktop   int
}

func (f *fixture) SeenOnDesktop(context.Context, uuid.UUID) error {
	f.onDesktop++

	return nil
}

func newFixture(t *testing.T) *fixture {
	t.Helper()

	f := &fixture{connections: &oneConnection{}, profile: http.StatusOK}

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		if r.URL.Path == "/me" {
			w.WriteHeader(f.profile)
			_, _ = io.WriteString(w, `{"id":"ada","display_name":"Ada"}`)

			return
		}

		_, _ = io.WriteString(w, `{"access_token":"access","token_type":"Bearer","refresh_token":"refresh","expires_in":3600}`)
	}))
	t.Cleanup(upstream.Close)

	sealer, err := encryption.New([]byte(strings.Repeat("k", 32)))
	if err != nil {
		t.Fatal(err)
	}

	endpoint := oauth2.Endpoint{AuthURL: "https://accounts.example.com/authorize", TokenURL: upstream.URL + "/token", AuthStyle: oauth2.AuthStyleInHeader}
	accepted := domain.TermsUpdatedAt.Add(time.Hour)
	user := users.User{ID: uuid.New(), TermsAcceptedAt: &accepted}

	f.handler = NewSpotifyHandler(
		service.NewSpotifyService(
			f.connections,
			sealer,
			spotify.NewOAuth(upstream.Client(), endpoint, "id", secret.New("secret"), "https://spot.example.com/spotify/callback"),
			spotify.NewAPI(upstream.URL, upstream.Client()),
			nobody{},
			time.Now,
		),
		fakeResolver{user: user},
		session.CookieConfig{App: domain.App, Secure: true},
		f,
	)

	_, f.api = humatest.New(t)
	group := huma.NewGroup(f.api, "/api")
	group.UseMiddleware(func(ctx huma.Context, next func(huma.Context)) {
		next(users.WithCurrent(ctx, user))
	})
	f.handler.Register(group)

	return f
}

func visit(t *testing.T, handle http.HandlerFunc, target string, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	t.Helper()

	request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, target, http.NoBody)

	for _, cookie := range cookies {
		request.AddCookie(cookie)
	}

	recorder := httptest.NewRecorder()
	handle(recorder, request)

	return recorder
}

func start(t *testing.T, f *fixture) (string, []*http.Cookie) {
	t.Helper()

	response := visit(t, f.handler.ConnectStart, "/spotify/start", &http.Cookie{Name: "spot_session", Value: "session", HttpOnly: true, Secure: true, SameSite: http.SameSiteStrictMode})

	location, err := url.Parse(response.Header().Get("Location"))
	if err != nil || location.Host != "accounts.example.com" {
		t.Fatalf("location = %v, %v, want Spotify", location, err)
	}

	var cookies []*http.Cookie

	for _, line := range response.Header().Values("Set-Cookie") {
		cookie, err := http.ParseSetCookie(line)
		if err != nil {
			t.Fatal(err)
		}

		if !cookie.HttpOnly || !cookie.Secure || cookie.SameSite != http.SameSiteLaxMode {
			t.Fatalf("cookie %s is not protected: %s", cookie.Name, line)
		}

		cookies = append(cookies, cookie)
	}

	return location.Query().Get("state"), cookies
}

func TestConnectWithoutTheStrictCookie(t *testing.T) {
	f := newFixture(t)
	state, cookies := start(t, f)

	response := visit(t, f.handler.ConnectFinish, "/spotify/finish?code=c&state="+state, cookies...)

	if location := response.Header().Get("Location"); location != "/" {
		t.Fatalf("location = %q, want /", location)
	}

	if body := f.api.Get("/api/spotify").Body.String(); !strings.Contains(body, `"displayName":"Ada"`) || strings.Contains(body, "refresh") {
		t.Fatalf("status = %s, want Ada and no token", body)
	}

	token := f.api.Post("/api/spotify/token")
	if !strings.Contains(token.Body.String(), `"accessToken":"access"`) || token.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("token = %s", token.Body)
	}

	if code := f.api.Delete("/api/spotify").Code; code != http.StatusNoContent {
		t.Fatalf("disconnect answered %d", code)
	}

	if code := f.api.Post("/api/spotify/token").Code; code != http.StatusNotFound {
		t.Fatalf("token after disconnecting answered %d, want 404", code)
	}
}

func TestConnectFailures(t *testing.T) {
	tests := []struct {
		name    string
		query   func(state string) string
		profile int
		cookies bool
		want    string
	}{
		{name: "refused", query: func(string) string { return "error=access_denied" }, cookies: true, want: "/connect?error=denied"},
		{name: "forged state", query: func(string) string { return "code=c&state=forged" }, cookies: true, want: "/connect?error=failed"},
		{name: "not on the user list", query: func(state string) string { return "code=c&state=" + state }, profile: http.StatusForbidden, cookies: true, want: "/connect?error=not_allowed"},
		{name: "Spotify is down", query: func(state string) string { return "code=c&state=" + state }, profile: http.StatusBadGateway, cookies: true, want: "/connect?error=unavailable"},
		{name: "signed out", query: func(state string) string { return "code=c&state=" + state }, want: "/login"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFixture(t)
			state, cookies := start(t, f)

			if tt.profile != 0 {
				f.profile = tt.profile
			}

			if !tt.cookies {
				cookies = nil
			}

			response := visit(t, f.handler.ConnectFinish, "/spotify/finish?"+tt.query(state), cookies...)

			if location := response.Header().Get("Location"); location != tt.want {
				t.Fatalf("location = %q, want %q", location, tt.want)
			}

			if f.connections.saved != nil {
				t.Fatal("a failed sign-in was saved")
			}
		})
	}
}

func TestConnectCallbackStaysOnTheSite(t *testing.T) {
	f := newFixture(t)
	query := url.Values{"code": {`"</script>`}, "state": {"s"}, "next": {"https://evil.example"}}

	response := visit(t, f.handler.ConnectCallback, "/spotify/callback?"+query.Encode())

	if page := response.Body.String(); !strings.Contains(page, `location.replace("/spotify/finish?`) || strings.Contains(page, `"</script>"`) || strings.Contains(page, "evil") {
		t.Fatalf("page = %s", page)
	}
}

func TestOnlyTheDesktopAppCountsAsDesktop(t *testing.T) {
	f := newFixture(t)
	state, cookies := start(t, f)
	visit(t, f.handler.ConnectFinish, "/spotify/finish?code=c&state="+state, cookies...)

	if f.api.Post("/api/spotify/token"); f.onDesktop != 0 {
		t.Fatal("the web app was counted as the desktop app")
	}

	if f.api.Post("/api/spotify/token", "X-Spot-App: desktop"); f.onDesktop != 1 {
		t.Fatalf("counted the desktop app %d times, want 1", f.onDesktop)
	}
}
