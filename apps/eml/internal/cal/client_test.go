package cal_test

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"golang.org/x/oauth2"

	"github.com/tahminator/forthepeople/apps/eml/internal/cal"
	"github.com/tahminator/forthepeople/apps/eml/internal/secret"
)

type recorded struct {
	path string
	auth string
	form url.Values
	body map[string]any
}

func newServer(t *testing.T, status int, answer string) (*cal.Client, *[]recorded) {
	t.Helper()

	var (
		requests []recorded
		server   *httptest.Server
	)

	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		request := recorded{path: r.URL.Path, auth: r.Header.Get("Authorization")}

		if strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
			_ = json.Unmarshal(raw, &request.body)
		} else {
			request.form, _ = url.ParseQuery(string(raw))
		}

		requests = append(requests, request)

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(strings.ReplaceAll(answer, "{base}", server.URL)))
	}))
	t.Cleanup(server.Close)

	return cal.NewClient(server.URL+"/", server.Client()), &requests
}

func TestRegister(t *testing.T) {
	client, requests := newServer(t, http.StatusCreated, `{"client_id":"c-1","client_name":"eml"}`)

	clientID, err := client.Register(t.Context(), "https://eml.example.com/cal/connect/callback")
	if err != nil || clientID != "c-1" {
		t.Fatalf("register = %q, %v", clientID, err)
	}

	request := (*requests)[0]
	uris, _ := request.body["redirect_uris"].([]any)

	if request.path != "/oauth/register" || request.body["token_endpoint_auth_method"] != "none" || request.body["client_name"] != "eml" ||
		len(uris) != 1 || uris[0] != "https://eml.example.com/cal/connect/callback" {
		t.Fatalf("registration = %+v", request)
	}
}

func TestAuthorizeURL(t *testing.T) {
	client := cal.NewClient("https://cal.example.com/", http.DefaultClient)
	verifier := oauth2.GenerateVerifier()

	raw := client.AuthorizeURL("c-1", "https://eml.example.com/cal/connect/callback", "s-1", verifier)

	parsed, err := url.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}

	query := parsed.Query()
	want := map[string]string{
		"response_type":         "code",
		"client_id":             "c-1",
		"redirect_uri":          "https://eml.example.com/cal/connect/callback",
		"scope":                 "cal:embed",
		"state":                 "s-1",
		"code_challenge":        oauth2.S256ChallengeFromVerifier(verifier),
		"code_challenge_method": "S256",
		"resource":              "https://cal.example.com/api/embeds",
	}

	if parsed.Scheme+"://"+parsed.Host+parsed.Path != "https://cal.example.com/oauth/authorize" {
		t.Fatalf("authorize URL %s", raw)
	}

	for key, value := range want {
		if query.Get(key) != value {
			t.Errorf("%s = %q, want %q", key, query.Get(key), value)
		}
	}

	if query.Has("code_verifier") {
		t.Error("authorize URL leaks the verifier")
	}
}

func TestExchangeAndRefresh(t *testing.T) {
	answer := `{"access_token":"a-2","refresh_token":"r-2","token_type":"Bearer","expires_in":3600,"scope":"cal:embed"}`

	t.Run("exchange", func(t *testing.T) {
		client, requests := newServer(t, http.StatusOK, answer)

		tokens, err := client.Exchange(t.Context(), "c-1", "https://eml.example.com/cal/connect/callback", "code-1", "verifier-1")
		if err != nil {
			t.Fatal(err)
		}

		if tokens.AccessToken.Reveal() != "a-2" || tokens.RefreshToken.Reveal() != "r-2" || tokens.ExpiresIn != time.Hour || tokens.Scope != "cal:embed" {
			t.Fatalf("tokens = %+v", tokens)
		}

		form := (*requests)[0].form
		if (*requests)[0].path != "/oauth/token" || form.Get("grant_type") != "authorization_code" || form.Get("code") != "code-1" ||
			form.Get("code_verifier") != "verifier-1" || form.Get("client_id") != "c-1" || !strings.HasSuffix(form.Get("resource"), "/api/embeds") {
			t.Fatalf("exchange form = %v", form)
		}
	})

	t.Run("refresh", func(t *testing.T) {
		client, requests := newServer(t, http.StatusOK, answer)

		tokens, err := client.Refresh(t.Context(), "c-1", secret.New("r-1"))
		if err != nil || tokens.RefreshToken.Reveal() != "r-2" {
			t.Fatalf("refresh = %+v, %v", tokens, err)
		}

		form := (*requests)[0].form
		if form.Get("grant_type") != "refresh_token" || form.Get("refresh_token") != "r-1" || form.Get("client_id") != "c-1" {
			t.Fatalf("refresh form = %v", form)
		}
	})

	errorsByAnswer := []struct {
		name   string
		status int
		answer string
		want   error
	}{
		{name: "rejected refresh token", status: http.StatusBadRequest, answer: `{"error":"invalid_grant"}`, want: cal.ErrInvalidGrant},
		{name: "forgotten client", status: http.StatusUnauthorized, answer: `{"error":"invalid_client"}`, want: cal.ErrInvalidGrant},
		{name: "other oauth error", status: http.StatusBadRequest, answer: `{"error":"invalid_target"}`, want: cal.ErrRejected},
		{name: "server error", status: http.StatusBadGateway, answer: `oops`, want: cal.ErrUnavailable},
	}

	for _, test := range errorsByAnswer {
		t.Run(test.name, func(t *testing.T) {
			client, _ := newServer(t, test.status, test.answer)

			if _, err := client.Refresh(t.Context(), "c-1", secret.New("r-1")); !errors.Is(err, test.want) {
				t.Fatalf("refresh = %v, want %v", err, test.want)
			}
		})
	}
}

func TestRevoke(t *testing.T) {
	client, requests := newServer(t, http.StatusOK, ``)

	if err := client.Revoke(t.Context(), "c-1", secret.New("r-1")); err != nil {
		t.Fatal(err)
	}

	form := (*requests)[0].form
	if (*requests)[0].path != "/oauth/revoke" || form.Get("token") != "r-1" || form.Get("client_id") != "c-1" {
		t.Fatalf("revoke = %+v", (*requests)[0])
	}
}

func TestMint(t *testing.T) {
	start := time.Date(2026, time.December, 16, 15, 0, 0, 0, time.UTC)

	tests := []struct {
		name   string
		status int
		answer string
		want   error
	}{
		{name: "created", status: http.StatusCreated, answer: `{"url":"{base}/embed/event#token=v1.p.m","expiresAt":"2026-12-15T13:00:00Z"}`},
		{name: "not found", status: http.StatusNotFound, answer: `{"status":404}`, want: cal.ErrNotFound},
		{name: "access token rejected", status: http.StatusUnauthorized, answer: `{"status":401}`, want: cal.ErrUnauthorized},
		{name: "origin not allowed", status: http.StatusUnprocessableEntity, answer: `{"status":422}`, want: cal.ErrRejected},
		{name: "url outside cal", status: http.StatusCreated, answer: `{"url":"https://evil.example/embed","expiresAt":"2026-12-15T13:00:00Z"}`, want: cal.ErrRejected},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			client, requests := newServer(t, test.status, test.answer)

			embed, err := client.Mint(t.Context(), secret.New("a-1"), cal.EmbedRequest{
				ICalUID:      "uid@google.com",
				AccountEmail: "ada@example.com",
				Start:        start,
				Origin:       "https://eml.example.com",
			})

			if test.want != nil {
				if !errors.Is(err, test.want) {
					t.Fatalf("mint = %+v, %v; want %v", embed, err, test.want)
				}

				return
			}

			if err != nil || !strings.HasSuffix(embed.URL, "/embed/event#token=v1.p.m") || !embed.ExpiresAt.Equal(time.Date(2026, time.December, 15, 13, 0, 0, 0, time.UTC)) {
				t.Fatalf("mint = %+v, %v", embed, err)
			}

			request := (*requests)[0]
			if request.path != "/api/embeds" || request.auth != "Bearer a-1" || request.body["icalUid"] != "uid@google.com" ||
				request.body["accountEmail"] != "ada@example.com" || request.body["origin"] != "https://eml.example.com" ||
				request.body["start"] != "2026-12-16T15:00:00Z" {
				t.Fatalf("mint request = %+v", request)
			}
		})
	}
}
