package signin

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"golang.org/x/oauth2"

	"github.com/tahminator/forthepeople/apps/spot/cmd/desktop/internal/settings"
	"github.com/tahminator/forthepeople/internal/oauth"
	"github.com/tahminator/forthepeople/internal/secret"
)

const testClientID = "0123456789abcdef0123456789abcdef"

type accounts struct {
	*httptest.Server

	challenge string
	refreshes int
	revoked   bool
	expiresIn string
}

type memorySettings struct {
	saved settings.Settings
}

func (m *memorySettings) Load() (settings.Settings, error) {
	return m.saved, nil
}

func (m *memorySettings) Save(saved settings.Settings) error {
	m.saved = saved

	return nil
}

type memoryTokens struct {
	refresh secret.String
}

func (m *memoryTokens) Load() (secret.String, error) {
	return m.refresh, nil
}

func (m *memoryTokens) Save(refresh secret.String) error {
	m.refresh = refresh

	return nil
}

func (m *memoryTokens) Delete() error {
	m.refresh = secret.String{}

	return nil
}

type hostedClient struct {
	id       string
	err      error
	reported chan secret.String
}

func (h hostedClient) ClientID(context.Context) (string, error) {
	return h.id, h.err
}

func (h hostedClient) ReportSignIn(_ context.Context, access secret.String) error {
	h.reported <- access

	return nil
}

type stores struct {
	hosted   hostedClient
	settings memorySettings
	tokens   memoryTokens
}

func newAccounts(t *testing.T) *accounts {
	t.Helper()

	fake := &accounts{expiresIn: "3600"}
	fake.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		if r.URL.Path == "/me" {
			_, _ = io.WriteString(w, `{"id":"ada","display_name":"Ada"}`)

			return
		}

		if r.FormValue("client_id") != testClientID {
			http.Error(w, `{"error":"invalid_client"}`, http.StatusBadRequest)

			return
		}

		if r.FormValue("grant_type") == "refresh_token" {
			fake.refreshes++

			if fake.revoked {
				w.WriteHeader(http.StatusBadRequest)
				_, _ = io.WriteString(w, `{"error":"invalid_grant"}`)

				return
			}

			_, _ = io.WriteString(w, `{"access_token":"refreshed","refresh_token":"rotated","token_type":"Bearer","expires_in":3600}`)

			return
		}

		if r.FormValue("code") != "good" || !oauth.VerifyS256(r.FormValue("code_verifier"), fake.challenge) {
			http.Error(w, `{"error":"invalid_grant"}`, http.StatusBadRequest)

			return
		}

		_, _ = io.WriteString(w, `{"access_token":"first","token_type":"Bearer","refresh_token":"r","expires_in":`+fake.expiresIn+`}`)
	}))
	t.Cleanup(fake.Close)

	return fake
}

func newAuth(t *testing.T, fake *accounts, saved *stores, openURL func(string) error) *Auth {
	t.Helper()

	auth, err := New(t.Context(), Options{
		Endpoint: oauth2.Endpoint{
			AuthURL:   fake.URL + "/authorize",
			TokenURL:  fake.URL + "/token",
			AuthStyle: oauth2.AuthStyleInParams,
		},
		APIURL:   fake.URL,
		OpenURL:  openURL,
		Hosted:   saved.hosted,
		Settings: &saved.settings,
		Tokens:   &saved.tokens,
	})
	if err != nil {
		t.Fatal(err)
	}

	return auth
}

func signIn(t *testing.T, fake *accounts, saved *stores) (*Auth, url.Values) {
	t.Helper()

	var opened url.Values

	auth := newAuth(t, fake, saved, func(target string) error {
		parsed, err := url.Parse(target)
		if err != nil {
			return err
		}

		opened = parsed.Query()

		return nil
	})
	t.Cleanup(func() { _ = auth.SignOut() })

	if err := auth.SignIn(testClientID); err != nil {
		t.Fatal(err)
	}

	if status := auth.Session().Status; status != StatusWaiting {
		t.Fatalf("status = %q, want %q", status, StatusWaiting)
	}

	fake.challenge = opened.Get("code_challenge")

	return auth, opened
}

func reply(t *testing.T, opened, query url.Values) int {
	t.Helper()

	request, err := http.NewRequestWithContext(
		context.Background(), http.MethodGet, opened.Get("redirect_uri")+"?"+query.Encode(), http.NoBody,
	)
	if err != nil {
		t.Fatal(err)
	}

	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = response.Body.Close() }()

	return response.StatusCode
}

func wantToken(t *testing.T, auth *Auth, want string) {
	t.Helper()

	tokens, err := auth.AccessToken(t.Context())
	if err != nil || tokens.Access != secret.New(want) {
		t.Fatalf("AccessToken() = %v, want %q", err, want)
	}
}

func TestSignIn(t *testing.T) {
	fake := newAccounts(t)
	saved := &stores{}
	auth, opened := signIn(t, fake, saved)

	if !strings.Contains(opened.Get("scope"), "streaming") {
		t.Fatalf("scope = %q, want streaming in it", opened.Get("scope"))
	}

	if status := reply(t, opened, url.Values{"code": {"good"}, "state": {"forged"}}); status != http.StatusBadRequest {
		t.Fatalf("forged state answered %d", status)
	}

	if status := auth.Session().Status; status != StatusWaiting {
		t.Fatalf("status after a forged reply = %q, want %q", status, StatusWaiting)
	}

	if status := reply(t, opened, url.Values{"code": {"good"}, "state": {opened.Get("state")}}); status != http.StatusOK {
		t.Fatalf("callback answered %d", status)
	}

	session := auth.Session()
	if session.Status != StatusSignedIn || session.Err != nil || session.Account.DisplayName != "Ada" {
		t.Fatalf("session = %+v, want signed in as Ada", session)
	}

	wantToken(t, auth, "first")

	if err := auth.SignOut(); err != nil {
		t.Fatal(err)
	}

	if _, err := auth.AccessToken(t.Context()); !errors.Is(err, ErrSignedOut) {
		t.Fatalf("AccessToken() after signing out = %v, want ErrSignedOut", err)
	}

	if !saved.tokens.refresh.IsEmpty() || saved.settings.saved.Account != nil {
		t.Fatal("signing out left the saved sign-in behind")
	}

	if saved.settings.saved.ClientID != testClientID {
		t.Fatal("signing out forgot the Client ID")
	}
}

func TestSignInSurvivesRestart(t *testing.T) {
	fake := newAccounts(t)
	saved := &stores{}
	_, opened := signIn(t, fake, saved)

	reply(t, opened, url.Values{"code": {"good"}, "state": {opened.Get("state")}})

	restarted := newAuth(t, fake, saved, nil)

	if session := restarted.Session(); session.Status != StatusSignedIn || session.Account.ID != "ada" {
		t.Fatalf("session after a restart = %+v, want signed in as ada", session)
	}

	wantToken(t, restarted, "refreshed")

	if saved.tokens.refresh != secret.New("rotated") {
		t.Fatal("the rotated refresh token was not saved")
	}
}

func TestAccessTokenRefreshesOnce(t *testing.T) {
	fake := newAccounts(t)
	fake.expiresIn = "1"
	auth, opened := signIn(t, fake, &stores{})

	reply(t, opened, url.Values{"code": {"good"}, "state": {opened.Get("state")}})

	for range 2 {
		wantToken(t, auth, "refreshed")
	}

	if fake.refreshes != 1 {
		t.Fatalf("refreshed %d times, want 1", fake.refreshes)
	}
}

func TestRevokedSignInIsForgotten(t *testing.T) {
	fake := newAccounts(t)
	fake.revoked = true
	saved := &stores{
		settings: memorySettings{saved: settings.Settings{ClientID: testClientID, Account: &settings.Account{ID: "ada"}}},
		tokens:   memoryTokens{refresh: secret.New("old")},
	}
	auth := newAuth(t, fake, saved, nil)

	if _, err := auth.AccessToken(t.Context()); !errors.Is(err, ErrSignedOut) {
		t.Fatalf("AccessToken() = %v, want ErrSignedOut", err)
	}

	if auth.Session().Status != StatusSignedOut || !saved.tokens.refresh.IsEmpty() {
		t.Fatal("the revoked sign-in was kept")
	}
}

func TestSignInRefused(t *testing.T) {
	tests := map[string]url.Values{
		"denied":   {"error": {"access_denied"}},
		"bad code": {"code": {"bad"}},
	}

	for name, query := range tests {
		t.Run(name, func(t *testing.T) {
			fake := newAccounts(t)
			auth, opened := signIn(t, fake, &stores{})

			query.Set("state", opened.Get("state"))

			if status := reply(t, opened, query); status != http.StatusBadGateway {
				t.Fatalf("callback answered %d", status)
			}

			if session := auth.Session(); session.Status != StatusSignedOut || session.Err == nil {
				t.Fatalf("session = %+v, want signed out with an error", session)
			}
		})
	}
}

func TestSignInRejectsClientID(t *testing.T) {
	auth := newAuth(t, newAccounts(t), &stores{}, func(string) error {
		t.Fatal("opened the browser")

		return nil
	})

	if err := auth.SignIn("my client"); !errors.Is(err, ErrInvalidClientID) {
		t.Fatalf("SignIn() = %v, want ErrInvalidClientID", err)
	}
}

func TestSignInChoosesClientID(t *testing.T) {
	const (
		hostedID = "11111111111111111111111111111111"
		savedID  = "22222222222222222222222222222222"
	)

	tests := map[string]struct {
		own     string
		hosted  hostedClient
		saved   string
		want    string
		wantErr error
	}{
		"own ID wins":              {own: testClientID, hosted: hostedClient{id: hostedID}, saved: savedID, want: testClientID},
		"server over the last one": {hosted: hostedClient{id: hostedID}, saved: savedID, want: hostedID},
		"server down":              {hosted: hostedClient{err: http.ErrServerClosed}, saved: savedID, want: savedID},
		"server answers nonsense":  {hosted: hostedClient{id: "changeme"}, saved: savedID, want: savedID},
		"nothing to use":           {hosted: hostedClient{err: http.ErrServerClosed}, wantErr: ErrNoClientID},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			opened := ""
			saved := &stores{hosted: test.hosted, settings: memorySettings{saved: settings.Settings{ClientID: test.saved}}}
			auth := newAuth(t, newAccounts(t), saved, func(target string) error {
				parsed, err := url.Parse(target)
				opened = parsed.Query().Get("client_id")

				return err
			})
			t.Cleanup(func() { _ = auth.SignOut() })

			if err := auth.SignIn(test.own); !errors.Is(err, test.wantErr) {
				t.Fatalf("SignIn() = %v, want %v", err, test.wantErr)
			}

			if opened != test.want {
				t.Fatalf("signed in with %q, want %q", opened, test.want)
			}
		})
	}
}

func TestReportOnlyCountsTheHostedClientID(t *testing.T) {
	tests := map[string]struct {
		hosted hostedClient
		want   int
	}{
		"hosted ID":   {hosted: hostedClient{id: testClientID}, want: 1},
		"own ID":      {hosted: hostedClient{id: "11111111111111111111111111111111"}},
		"server down": {hosted: hostedClient{err: http.ErrServerClosed}},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			test.hosted.reported = make(chan secret.String, 1)
			saved := &stores{
				hosted:   test.hosted,
				settings: memorySettings{saved: settings.Settings{ClientID: testClientID, Account: &settings.Account{ID: "ada"}}},
				tokens:   memoryTokens{refresh: secret.New("saved")},
			}

			newAuth(t, newAccounts(t), saved, nil).Report()

			if got := len(test.hosted.reported); got != test.want {
				t.Fatalf("reported %d times, want %d", got, test.want)
			}
		})
	}
}
