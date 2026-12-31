package signin

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/tahminator/forthepeople/internal/oauth"
	"github.com/tahminator/forthepeople/internal/secret"
)

type memorySessions struct {
	saved secret.String
}

func (m *memorySessions) Load() (secret.String, error) {
	return m.saved, nil
}

func (m *memorySessions) Save(session secret.String) error {
	m.saved = session

	return nil
}

func (m *memorySessions) Delete() error {
	m.saved = secret.String{}

	return nil
}

type fixture struct {
	auth     *Auth
	sessions *memorySessions
	opened   url.Values
}

func newFixture(t *testing.T) *fixture {
	t.Helper()

	f := &fixture{sessions: &memorySessions{}}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body exchangeRequest

		_ = json.NewDecoder(r.Body).Decode(&body)

		if r.URL.Path != sessionPath || body.Code != "good" || !oauth.VerifyS256(body.Verifier, f.opened.Get("desktop_challenge")) {
			w.WriteHeader(http.StatusUnprocessableEntity)

			return
		}

		_ = json.NewEncoder(w).Encode(exchangeResponse{Session: "session"})
	}))
	t.Cleanup(server.Close)

	f.auth = New(t.Context(), Options{
		ServerURL: server.URL,
		Sessions:  f.sessions,
		OpenURL: func(target string) error {
			parsed, err := url.Parse(target)
			if err != nil {
				return err
			}

			f.opened = parsed.Query()

			return nil
		},
	})
	t.Cleanup(f.auth.Cancel)

	return f
}

func (f *fixture) start(t *testing.T) {
	t.Helper()

	if err := f.auth.SignIn(); err != nil {
		t.Fatal(err)
	}

	if state := f.auth.State(); state.Status != StatusWaiting {
		t.Fatalf("state = %+v, want waiting", state)
	}
}

func (f *fixture) reply(t *testing.T, query url.Values) (int, error) {
	t.Helper()

	target := "http://127.0.0.1:" + f.opened.Get("desktop_port") + "/callback?" + query.Encode()

	request, err := http.NewRequestWithContext(context.Background(), http.MethodGet, target, http.NoBody)
	if err != nil {
		t.Fatal(err)
	}

	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return 0, err
	}
	defer func() { _ = response.Body.Close() }()

	return response.StatusCode, nil
}

func TestSignInSurvivesARestart(t *testing.T) {
	f := newFixture(t)
	f.start(t)

	if status, err := f.reply(t, url.Values{"code": {"good"}, "state": {f.opened.Get("desktop_state")}}); err != nil || status != http.StatusOK {
		t.Fatalf("answered %d, %v", status, err)
	}

	if state := f.auth.State(); state.Status != StatusSignedIn || f.auth.Session() != secret.New("session") {
		t.Fatalf("state = %+v, want signed in", state)
	}

	restarted := New(t.Context(), f.auth.Options)
	if restarted.Session() != secret.New("session") {
		t.Fatal("the session was not saved")
	}

	restarted.Forget(secret.New("an older session"))

	if restarted.State().Status != StatusSignedIn {
		t.Fatal("an older session signed out the new one")
	}

	restarted.Forget(restarted.Session())

	if restarted.State().Status != StatusSignedOut || !f.sessions.saved.IsEmpty() {
		t.Fatal("the session was not removed")
	}
}

func TestSignInFailures(t *testing.T) {
	tests := map[string]struct {
		query url.Values
		want  Error
	}{
		"not on the allow-list": {query: url.Values{"error": {"not_allowed"}}, want: ErrorNotAllowed},
		"Google failed":         {query: url.Values{"error": {"failed"}}, want: ErrorFailed},
		"code refused":          {query: url.Values{"code": {"bad"}}, want: ErrorFailed},
		"no code":               {query: url.Values{}, want: ErrorFailed},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			f := newFixture(t)
			f.start(t)
			test.query.Set("state", f.opened.Get("desktop_state"))

			if status, err := f.reply(t, test.query); err != nil || status != http.StatusForbidden {
				t.Fatalf("answered %d, %v", status, err)
			}

			if state := f.auth.State(); state != (State{Status: StatusSignedOut, Error: test.want}) {
				t.Fatalf("state = %+v, want %q", state, test.want)
			}
		})
	}
}

func TestForgedReplyIsIgnored(t *testing.T) {
	f := newFixture(t)
	f.start(t)

	if status, err := f.reply(t, url.Values{"code": {"good"}, "state": {"forged"}}); err != nil || status != http.StatusBadRequest {
		t.Fatalf("answered %d, %v", status, err)
	}

	if state := f.auth.State(); state.Status != StatusWaiting {
		t.Fatalf("state = %+v, want still waiting", state)
	}
}

func TestCancel(t *testing.T) {
	f := newFixture(t)
	f.start(t)
	f.auth.Cancel()

	if state := f.auth.State(); state != (State{Status: StatusSignedOut}) {
		t.Fatalf("state = %+v, want signed out", state)
	}

	_, _ = f.reply(t, url.Values{"code": {"good"}, "state": {f.opened.Get("desktop_state")}})

	if !f.auth.Session().IsEmpty() {
		t.Fatal("a cancelled sign-in still signed in")
	}
}

func TestBrowserDoesNotOpen(t *testing.T) {
	f := newFixture(t)
	f.auth.OpenURL = func(string) error { return errors.New("no browser") }

	if err := f.auth.SignIn(); err == nil {
		t.Fatal("SignIn() = nil, want an error")
	}

	if state := f.auth.State(); state.Status != StatusSignedOut {
		t.Fatalf("state = %+v, want signed out", state)
	}
}
