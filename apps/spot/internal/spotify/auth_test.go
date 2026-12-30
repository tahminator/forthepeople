package spotify

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"golang.org/x/oauth2"

	"github.com/tahminator/forthepeople/internal/oauth"
)

const testClientID = "0123456789abcdef0123456789abcdef"

type accounts struct {
	*httptest.Server

	challenge string
	refreshes int
	expiresIn string
}

func newAccounts(t *testing.T) *accounts {
	t.Helper()

	fake := &accounts{expiresIn: "3600"}
	fake.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		if r.FormValue("client_id") != testClientID {
			http.Error(w, `{"error":"invalid_client"}`, http.StatusBadRequest)

			return
		}

		if r.FormValue("grant_type") == "refresh_token" {
			fake.refreshes++
			_, _ = io.WriteString(w, `{"access_token":"refreshed","token_type":"Bearer","expires_in":3600}`)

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

func signIn(t *testing.T, fake *accounts) (*Auth, url.Values) {
	t.Helper()

	var opened url.Values

	auth := NewAuth(t.Context(), oauth2.Endpoint{
		AuthURL:   fake.URL + "/authorize",
		TokenURL:  fake.URL + "/token",
		AuthStyle: oauth2.AuthStyleInParams,
	}, func(target string) error {
		parsed, err := url.Parse(target)
		if err != nil {
			return err
		}

		opened = parsed.Query()

		return nil
	})
	t.Cleanup(auth.SignOut)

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

func TestSignIn(t *testing.T) {
	fake := newAccounts(t)
	auth, opened := signIn(t, fake)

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

	if session := auth.Session(); session.Status != StatusSignedIn || session.Err != nil {
		t.Fatalf("session = %+v, want signed in", session)
	}

	token, err := auth.AccessToken()
	if err != nil || token != "first" {
		t.Fatalf("AccessToken() = %q, %v", token, err)
	}

	auth.SignOut()

	if _, err := auth.AccessToken(); err == nil {
		t.Fatal("AccessToken() after signing out succeeded")
	}
}

func TestAccessTokenRefreshes(t *testing.T) {
	fake := newAccounts(t)
	fake.expiresIn = "1"
	auth, opened := signIn(t, fake)

	reply(t, opened, url.Values{"code": {"good"}, "state": {opened.Get("state")}})

	for range 2 {
		token, err := auth.AccessToken()
		if err != nil || token != "refreshed" {
			t.Fatalf("AccessToken() = %q, %v", token, err)
		}
	}

	if fake.refreshes != 1 {
		t.Fatalf("refreshed %d times, want 1", fake.refreshes)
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
			auth, opened := signIn(t, fake)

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
	auth := NewAuth(t.Context(), DefaultEndpoint(), func(string) error {
		t.Fatal("opened the browser")

		return nil
	})

	if err := auth.SignIn("my client"); err == nil {
		t.Fatal("SignIn() accepted a bad Client ID")
	}
}
