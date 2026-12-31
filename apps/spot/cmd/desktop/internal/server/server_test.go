package server

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/tahminator/forthepeople/apps/spot/cmd/desktop/internal/signin"
	"github.com/tahminator/forthepeople/apps/spot/cmd/desktop/internal/taskbar"
	"github.com/tahminator/forthepeople/apps/spot/cmd/desktop/internal/update"
	"github.com/tahminator/forthepeople/internal/secret"
)

type fakeAuth struct {
	session secret.String
	err     error
}

func (f *fakeAuth) State() signin.State {
	return signin.State{Status: signin.StatusSignedOut, Error: signin.ErrorNotAllowed}
}

func (f *fakeAuth) Session() secret.String {
	return f.session
}

func (f *fakeAuth) SignIn() error {
	return f.err
}

func (*fakeAuth) Cancel() {}

func (f *fakeAuth) Forget(used secret.String) {
	if f.session == used {
		f.session = secret.String{}
	}
}

type fakeUpdates struct {
	state update.State
	err   error
}

func (f *fakeUpdates) State() update.State {
	return f.state
}

func (f *fakeUpdates) Check() (update.State, error) {
	f.state = update.State{Status: update.StatusAvailable, Version: "2.0.0"}

	return f.state, f.err
}

func (f *fakeUpdates) Install() {
	f.state.Status = update.StatusInstalling
}

type fakePlayer struct {
	playback taskbar.Playback
}

func (f *fakePlayer) ShowPlayback(playback taskbar.Playback) {
	f.playback = playback
}

type fakeStartup struct {
	enabled bool
	err     error
}

func (f *fakeStartup) LaunchesAtStartup() (bool, error) {
	return f.enabled, f.err
}

func (f *fakeStartup) SetLaunchAtStartup(enabled bool) error {
	if f.err == nil {
		f.enabled = enabled
	}

	return f.err
}

type fixture struct {
	startup  *fakeStartup
	player   *fakePlayer
	auth     *fakeAuth
	updates  *fakeUpdates
	handler  http.Handler
	upstream *httptest.Server
	received *http.Request
	status   int
	opened   string
}

func newFixture(t *testing.T) *fixture {
	t.Helper()

	f := &fixture{startup: &fakeStartup{}, player: &fakePlayer{}, auth: &fakeAuth{session: secret.New("session")}, updates: &fakeUpdates{state: update.State{Status: update.StatusIdle}}, status: http.StatusOK}
	f.upstream = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		f.received = r

		http.SetCookie(w, &http.Cookie{Name: "spot_session", Value: "other", Secure: true, HttpOnly: true, SameSite: http.SameSiteStrictMode})
		w.WriteHeader(f.status)
		_, _ = w.Write(append([]byte("upstream "), body...))
	}))
	t.Cleanup(f.upstream.Close)

	target, err := url.Parse(f.upstream.URL)
	if err != nil {
		t.Fatal(err)
	}

	f.handler = New(Options{
		Auth:      f.auth,
		Player:    f.player,
		Startup:   f.startup,
		ServerURL: target,
		Updates:   f.updates,
		Web:       fstest.MapFS{},
		Hostname:  "Studio-Mac.local",
		Version:   "1.2.3",
		OpenURL: func(target string) error {
			f.opened = target

			return nil
		},
	})

	return f
}

func (f *fixture) send(t *testing.T, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()

	request := httptest.NewRequestWithContext(t.Context(), method, path, strings.NewReader(body))
	request.Header.Set("Origin", "wails://wails")
	request.Header.Set("Sec-Fetch-Site", "cross-site")
	request.Header.Set("Cookie", "spot_session=forged")

	response := httptest.NewRecorder()
	f.handler.ServeHTTP(response, request)

	return response
}

func TestLocalRoutes(t *testing.T) {
	tests := map[string]struct {
		method     string
		path       string
		err        error
		wantStatus int
		wantBody   string
	}{
		"version":            {method: "GET", path: "/version", wantStatus: 200, wantBody: "1.2.3"},
		"device":             {method: "GET", path: "/api/desktop/device", wantStatus: 200, wantBody: `{"hostname":"Studio-Mac"}`},
		"sign-in status":     {method: "GET", path: "/api/desktop/sign-in", wantStatus: 200, wantBody: `"error":"not_allowed"`},
		"sign in":            {method: "POST", path: "/api/desktop/sign-in", wantStatus: 204},
		"browser won't open": {method: "POST", path: "/api/desktop/sign-in", err: errors.New("no browser"), wantStatus: 502, wantBody: "browser"},
		"cancel":             {method: "DELETE", path: "/api/desktop/sign-in", wantStatus: 204},
		"update status":      {method: "GET", path: "/api/desktop/update", wantStatus: 200, wantBody: `{"status":"idle"}`},
		"update found":       {method: "POST", path: "/api/desktop/update/check", wantStatus: 200, wantBody: `{"status":"available","version":"2.0.0"}`},
		"GitHub unreachable": {method: "POST", path: "/api/desktop/update/check", err: errors.New("offline"), wantStatus: 502, wantBody: "GitHub"},
		"install":            {method: "POST", path: "/api/desktop/update/install", wantStatus: 200, wantBody: `"status":"installing"`},
		"startup status":     {method: "GET", path: "/api/desktop/startup", wantStatus: 200, wantBody: `{"enabled":false}`},
		"startup on":         {method: "POST", path: "/api/desktop/startup", wantStatus: 200, wantBody: `{"enabled":true}`},
		"startup off":        {method: "DELETE", path: "/api/desktop/startup", wantStatus: 200, wantBody: `{"enabled":false}`},
		"startup refused":    {method: "POST", path: "/api/desktop/startup", err: errors.New("denied"), wantStatus: 409, wantBody: "Login Items"},
		"unknown":            {method: "GET", path: "/api/desktop/nothing", wantStatus: 404},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			f := newFixture(t)
			f.auth.err = test.err
			f.updates.err = test.err
			f.startup.err = test.err

			response := f.send(t, test.method, test.path, "")

			if response.Code != test.wantStatus || !strings.Contains(response.Body.String(), test.wantBody) || f.received != nil {
				t.Fatalf("answered %d %s, want %d with %q from the app itself", response.Code, response.Body, test.wantStatus, test.wantBody)
			}
		})
	}
}

func TestForwardUsesOnlyTheSavedSession(t *testing.T) {
	f := newFixture(t)

	response := f.send(t, http.MethodPost, "/api/spotify/token?a=b", "body")

	if response.Code != http.StatusOK || response.Body.String() != "upstream body" || response.Header().Get("Set-Cookie") != "" {
		t.Fatalf("answered %d %s %v", response.Code, response.Body, response.Header())
	}

	header := f.received.Header
	if f.received.URL.String() != "/api/spotify/token?a=b" || header.Get("Cookie") != "spot_session=session" || header.Get(appHeader) != appName {
		t.Fatalf("server got %s %v", f.received.URL, header)
	}

	if header.Get("Origin") != "" || header.Get("Sec-Fetch-Site") != "" {
		t.Fatalf("server got the page's headers: %v", header)
	}
}

func TestSignedOut(t *testing.T) {
	f := newFixture(t)
	f.auth.session = secret.String{}

	if response := f.send(t, http.MethodGet, "/api/me", ""); response.Code != http.StatusUnauthorized || f.received != nil {
		t.Fatalf("answered %d, want 401 without asking the server", response.Code)
	}
}

func TestRemovedPersonIsSignedOut(t *testing.T) {
	f := newFixture(t)
	f.status = http.StatusUnauthorized

	if response := f.send(t, http.MethodGet, "/api/me", ""); response.Code != http.StatusUnauthorized || !f.auth.session.IsEmpty() {
		t.Fatalf("answered %d and kept the session", response.Code)
	}
}

func TestLogoutWorksWithoutTheServer(t *testing.T) {
	f := newFixture(t)
	f.upstream.Close()

	if response := f.send(t, http.MethodGet, "/api/me", ""); response.Code != http.StatusBadGateway || f.auth.session.IsEmpty() {
		t.Fatalf("answered %d, want 502 and still signed in", response.Code)
	}

	f.send(t, http.MethodPost, "/api/auth/logout", "")

	if !f.auth.session.IsEmpty() {
		t.Fatal("still signed in after signing out")
	}
}

func TestConnectSpotifyOpensTheServer(t *testing.T) {
	f := newFixture(t)

	if response := f.send(t, http.MethodPost, "/api/desktop/connect-spotify", ""); response.Code != http.StatusNoContent || f.opened != f.upstream.URL+"/spotify/start" {
		t.Fatalf("answered %d and opened %q", response.Code, f.opened)
	}
}

func TestShowPlayback(t *testing.T) {
	f := newFixture(t)

	response := f.send(t, http.MethodPut, "/api/desktop/playback", `{"playing":true,"canToggle":true,"canSkip":true}`)
	if response.Code != http.StatusNoContent {
		t.Fatalf("status = %d", response.Code)
	}

	if want := (taskbar.Playback{Playing: true, CanToggle: true, CanSkip: true}); f.player.playback != want {
		t.Errorf("playback = %+v, want %+v", f.player.playback, want)
	}

	if response := f.send(t, http.MethodPut, "/api/desktop/playback", "nope"); response.Code != http.StatusBadRequest {
		t.Errorf("status for a broken body = %d", response.Code)
	}
}
