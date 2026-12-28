package identity

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/tahminator/forthepeople/internal/accesstoken"
	"github.com/tahminator/forthepeople/internal/errs"
)

type roundTripper func(*http.Request) (*http.Response, error)

func (f roundTripper) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func respond(status int, body string) *http.Response {
	return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body)), Header: http.Header{}}
}

func newTestSSO(handle func(r *http.Request) *http.Response) *SSO {
	client := &http.Client{Transport: roundTripper(func(r *http.Request) (*http.Response, error) {
		return handle(r), nil
	})}

	return NewSSO(client, SSOConfig{
		URL:         "https://auth.example.com",
		InternalURL: "http://auth.internal:8081",
		ClientID:    "cal",
		RedirectURL: "https://cal.example.com/auth/google/callback",
		DevIdentity: true,
	})
}

func TestSSOAuthCodeURL(t *testing.T) {
	verifier := "verifier-verifier-verifier-verifier-verifier-1"
	sum := sha256.Sum256([]byte(verifier))

	parsed, err := url.Parse(newTestSSO(nil).AuthCodeURL("state-1", "nonce-1", verifier))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	want := url.Values{
		"client_id":             {"cal"},
		"redirect_uri":          {"https://cal.example.com/auth/google/callback"},
		"state":                 {"state-1"},
		"nonce":                 {"nonce-1"},
		"code_challenge":        {base64.RawURLEncoding.EncodeToString(sum[:])},
		"code_challenge_method": {"S256"},
	}

	if parsed.Host != "auth.example.com" || parsed.Path != "/sso/authorize" || parsed.Query().Encode() != want.Encode() {
		t.Errorf("AuthCodeURL = %s, want /sso/authorize with %v", parsed, want)
	}
}

func TestSSOExchange(t *testing.T) {
	sessionID := uuid.New()
	claims := `{"sub":"x","google_sub":"g-1","email":"ada@example.com","email_verified":true,"name":"Ada","is_admin":true,"sid":"` + sessionID.String() + `","nonce":"nonce-1"}`

	tests := []struct {
		name    string
		status  int
		body    string
		wantErr bool
	}{
		{name: "claims", status: http.StatusOK, body: claims},
		{name: "another nonce", status: http.StatusOK, body: strings.Replace(claims, "nonce-1", "nonce-2", 1), wantErr: true},
		{name: "no session", status: http.StatusOK, body: strings.Replace(claims, sessionID.String(), "", 1), wantErr: true},
		{name: "refused", status: http.StatusBadRequest, body: `{"error":"invalid_grant"}`, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got *http.Request

			sso := newTestSSO(func(r *http.Request) *http.Response {
				got = r
				_ = r.ParseForm()

				return respond(tt.status, tt.body)
			})

			claims, err := sso.Exchange(t.Context(), "code-1", "verifier-1", "nonce-1", "proof-1")
			if (err != nil) != tt.wantErr {
				t.Fatalf("Exchange error = %v, want error %t", err, tt.wantErr)
			}

			form := got.PostForm
			if _, _, basic := got.BasicAuth(); basic || form.Has("client_secret") {
				t.Error("the exchange sent a client secret; apps are public clients")
			}

			if form.Get("client_id") != "cal" || form.Get("code") != "code-1" || form.Get("code_verifier") != "verifier-1" || form.Get("session_proof") != "proof-1" {
				t.Errorf("form = %v", form)
			}

			if tt.wantErr {
				if tt.status != http.StatusOK && !errors.Is(err, ErrSSORejected) {
					t.Errorf("error = %v, want %v", err, ErrSSORejected)
				}

				return
			}

			if claims.Subject != "g-1" || !claims.Access.IsAdmin || *claims.SessionID != sessionID {
				t.Errorf("claims = %+v", claims)
			}
		})
	}
}

func TestSSOBackChannelSendsOnlyTheProof(t *testing.T) {
	var forms []url.Values
	var paths []string

	sso := newTestSSO(func(r *http.Request) *http.Response {
		_ = r.ParseForm()
		paths = append(paths, r.URL.Path)
		forms = append(forms, r.PostForm)

		return respond(http.StatusNoContent, "")
	})

	if err := sso.EndSession(t.Context(), "proof-1"); err != nil {
		t.Fatalf("EndSession: %v", err)
	}

	if err := sso.Leave(t.Context(), "proof-2"); err != nil {
		t.Fatalf("Leave: %v", err)
	}

	if len(paths) != 2 || paths[0] != "/sso/logout" || paths[1] != "/sso/leave" {
		t.Fatalf("paths = %v", paths)
	}

	if forms[0].Encode() != "client_id=cal&session_proof=proof-1" || forms[1].Encode() != "client_id=cal&session_proof=proof-2" {
		t.Errorf("forms = %v, want only the client ID and the session proof", forms)
	}
}

func TestSSOBackChannelErrors(t *testing.T) {
	tests := []struct {
		name             string
		status           int
		body             string
		wantInvalidGrant bool
		wantUnavailable  bool
	}{
		{name: "an unknown session", status: http.StatusBadRequest, body: `{"error":"invalid_grant"}`, wantInvalidGrant: true},
		{name: "an unknown session as 401", status: http.StatusUnauthorized, body: `{"error":"invalid_grant"}`, wantInvalidGrant: true},
		{name: "a malformed request", status: http.StatusBadRequest, body: `{"error":"invalid_request"}`},
		{name: "throttled", status: http.StatusTooManyRequests, body: `{"error":"slow_down"}`, wantUnavailable: true},
		{name: "auth failing", status: http.StatusInternalServerError, body: `{"error":"invalid_grant"}`, wantUnavailable: true},
		{name: "auth unavailable", status: http.StatusServiceUnavailable, body: "", wantUnavailable: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sso := newTestSSO(func(*http.Request) *http.Response {
				return respond(tt.status, tt.body)
			})

			err := sso.Leave(t.Context(), "proof-1")
			if err == nil {
				t.Fatal("Leave succeeded")
			}

			if got := errors.Is(err, ErrSSOInvalidGrant); got != tt.wantInvalidGrant {
				t.Errorf("invalid grant = %t, want %t (%v)", got, tt.wantInvalidGrant, err)
			}

			if got := errors.Is(err, errs.ErrUnavailable); got != tt.wantUnavailable {
				t.Errorf("unavailable = %t, want %t (%v)", got, tt.wantUnavailable, err)
			}

			if got := errors.Is(err, ErrSSORejected); got == tt.wantUnavailable {
				t.Errorf("rejected = %t, want %t (%v)", got, !tt.wantUnavailable, err)
			}
		})
	}
}

type signer struct {
	key ed25519.PrivateKey
	kid string
}

func newSigner(t *testing.T) signer {
	t.Helper()

	_, key, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatalf("key: %v", err)
	}

	return signer{key: key, kid: "kid-1"}
}

func (s signer) jwks() string {
	public, _ := s.key.Public().(ed25519.PublicKey)

	return `{"keys":[{"kty":"OKP","crv":"Ed25519","kid":"` + s.kid + `","x":"` + base64.RawURLEncoding.EncodeToString(public) + `"}]}`
}

func (s signer) sign(body []byte) string {
	return base64.RawURLEncoding.EncodeToString(ed25519.Sign(s.key, body))
}

func eventBody(t *testing.T, issuedAt time.Time) []byte {
	t.Helper()

	return eventBodyFor(t, "cal", "https://auth.example.com", issuedAt)
}

func eventBodyFor(t *testing.T, app, issuer string, issuedAt time.Time) []byte {
	t.Helper()

	body, err := json.Marshal(map[string]any{"id": uuid.New(), "iss": issuer, "app": app, "kind": "logout", "sessionId": uuid.New(), "issuedAt": issuedAt.Unix()})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	return body
}

func TestOpenEvent(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	good := newSigner(t)
	other := newSigner(t)
	fresh := eventBody(t, now)

	tests := []struct {
		name      string
		keyID     string
		body      []byte
		signature string
		wantErr   bool
	}{
		{name: "signed by auth", keyID: good.kid, body: fresh, signature: good.sign(fresh)},
		{name: "signed by another key", keyID: good.kid, body: fresh, signature: other.sign(fresh), wantErr: true},
		{name: "changed after signing", keyID: good.kid, body: []byte(strings.Replace(string(fresh), "logout", "access_removed", 1)), signature: good.sign(fresh), wantErr: true},
		{name: "not signed", keyID: good.kid, body: fresh, wantErr: true},
		{name: "an unknown key", keyID: "kid-2", body: fresh, signature: good.sign(fresh), wantErr: true},
		{name: "expired", keyID: good.kid, body: eventBody(t, now.Add(-6*time.Minute)), wantErr: true},
		{name: "from the future", keyID: good.kid, body: eventBody(t, now.Add(6*time.Minute)), wantErr: true},
		{name: "signed for fin, replayed to cal", keyID: good.kid, body: eventBodyFor(t, "fin", "https://auth.example.com", now), wantErr: true},
		{name: "for no app", keyID: good.kid, body: eventBodyFor(t, "", "https://auth.example.com", now), wantErr: true},
		{name: "from another issuer", keyID: good.kid, body: eventBodyFor(t, "cal", "https://auth.other.example.com", now), wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sso := newTestSSO(func(r *http.Request) *http.Response {
				if r.URL.Path != JWKSPath {
					t.Errorf("fetched %s", r.URL.Path)
				}

				return respond(http.StatusOK, good.jwks())
			})
			sso.now = func() time.Time { return now }

			signature := tt.signature
			if signature == "" && tt.name != "not signed" {
				signature = good.sign(tt.body)
			}

			event, err := sso.OpenEvent(t.Context(), tt.keyID, signature, tt.body)
			if (err != nil) != tt.wantErr {
				t.Fatalf("OpenEvent error = %v, want error %t", err, tt.wantErr)
			}

			if tt.wantErr {
				if !errors.Is(err, ErrBadEvent) {
					t.Errorf("error = %v, want %v", err, ErrBadEvent)
				}

				return
			}

			if event.Kind != "logout" || event.SessionID == nil {
				t.Errorf("event = %+v", event)
			}
		})
	}
}

func TestOpenEventFetchesKeysOncePerMinute(t *testing.T) {
	good := newSigner(t)
	now := time.Unix(1_800_000_000, 0)
	fetches := 0

	sso := newTestSSO(func(*http.Request) *http.Response {
		fetches++

		return respond(http.StatusOK, good.jwks())
	})
	sso.now = func() time.Time { return now }

	body := eventBody(t, now)
	for range 3 {
		if _, err := sso.OpenEvent(t.Context(), good.kid, good.sign(body), body); err != nil {
			t.Fatalf("OpenEvent: %v", err)
		}

		_, _ = sso.OpenEvent(t.Context(), "unknown", good.sign(body), body)
	}

	if fetches != 1 {
		t.Errorf("fetched the keys %d times, want once", fetches)
	}
}

func TestOpenEventRetriesSoonAfterAFailedKeyFetch(t *testing.T) {
	good := newSigner(t)
	now := time.Unix(1_800_000_000, 0)
	fetches := 0
	down := true

	sso := newTestSSO(func(*http.Request) *http.Response {
		fetches++
		if down {
			return respond(http.StatusServiceUnavailable, "")
		}

		return respond(http.StatusOK, good.jwks())
	})
	sso.now = func() time.Time { return now }
	body := eventBody(t, now)

	for range 2 {
		if _, err := sso.OpenEvent(t.Context(), good.kid, good.sign(body), body); err == nil || errors.Is(err, ErrBadEvent) {
			t.Fatalf("OpenEvent while auth is down = %v, want an error that asks auth to retry", err)
		}
	}

	if fetches != 1 {
		t.Errorf("fetched %d times right after a failure, want once", fetches)
	}

	down = false
	now = now.Add(keysRetryAfter)
	body = eventBody(t, now)

	if _, err := sso.OpenEvent(t.Context(), good.kid, good.sign(body), body); err != nil {
		t.Fatalf("OpenEvent %s after a failed fetch: %v; a failure must not hold off the next fetch for a minute", keysRetryAfter, err)
	}

	if fetches != 2 {
		t.Errorf("fetches = %d, want 2", fetches)
	}
}

func TestWaitForAppConfigBacksOffUpTo30Seconds(t *testing.T) {
	attempts := 0

	sso := newTestSSO(func(*http.Request) *http.Response {
		attempts++
		if attempts <= 7 {
			return respond(http.StatusServiceUnavailable, "")
		}

		return respond(http.StatusOK, `{"app":"cal","secretKey":"`+strings.Repeat("k", 32)+`"}`)
	})

	var waits []time.Duration
	sso.sleep = func(_ context.Context, d time.Duration) error {
		waits = append(waits, d)

		return nil
	}

	if _, err := sso.WaitForAppConfig(t.Context(), slog.New(slog.DiscardHandler)); err != nil {
		t.Fatalf("WaitForAppConfig: %v", err)
	}

	want := []time.Duration{time.Second, 2 * time.Second, 4 * time.Second, 8 * time.Second, 16 * time.Second, 30 * time.Second, 30 * time.Second}
	if !slices.Equal(waits, want) {
		t.Errorf("waits = %v, want %v", waits, want)
	}
}

func TestWaitForAppConfigStopsWhenCanceled(t *testing.T) {
	sso := newTestSSO(func(*http.Request) *http.Response {
		return respond(http.StatusServiceUnavailable, "")
	})

	ctx, cancel := context.WithCancel(t.Context())
	sso.sleep = func(ctx context.Context, _ time.Duration) error {
		cancel()

		return ctx.Err()
	}

	if _, err := sso.WaitForAppConfig(ctx, slog.New(slog.DiscardHandler)); !errors.Is(err, context.Canceled) {
		t.Errorf("WaitForAppConfig error = %v, want %v", err, context.Canceled)
	}
}

func TestAppConfig(t *testing.T) {
	key := strings.Repeat("k", 32)

	tests := []struct {
		name    string
		status  int
		body    string
		wantErr bool
	}{
		{name: "this app's key", status: http.StatusOK, body: `{"app":"cal","secretKey":"` + key + `","google":{"clientId":"id","clientSecret":"s"}}`},
		{name: "another app's answer", status: http.StatusOK, body: `{"app":"fin","secretKey":"` + key + `"}`, wantErr: true},
		{name: "a short key", status: http.StatusOK, body: `{"app":"cal","secretKey":"short"}`, wantErr: true},
		{name: "refused", status: http.StatusForbidden, body: "", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got *http.Request

			sso := newTestSSO(func(r *http.Request) *http.Response {
				got = r

				return respond(tt.status, tt.body)
			})

			cfg, err := sso.AppConfig(t.Context())
			if (err != nil) != tt.wantErr {
				t.Fatalf("AppConfig error = %v, want error %t", err, tt.wantErr)
			}

			if got.URL.String() != "http://auth.internal:8081/internal/app-config" || got.Header.Get("Authorization") != "Bearer dev:cal" {
				t.Errorf("request = %s with %q", got.URL, got.Header.Get("Authorization"))
			}

			if !tt.wantErr {
				if google, err := cfg.RequireGoogle(); err != nil || google.ClientID != "id" {
					t.Errorf("google = %+v, %v", google, err)
				}
			}
		})
	}
}

func TestAppConfigReadsTheProjectedToken(t *testing.T) {
	tokenFile := filepath.Join(t.TempDir(), "auth")
	if err := os.WriteFile(tokenFile, []byte("projected-token\n"), 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}

	var auth string

	client := &http.Client{Transport: roundTripper(func(r *http.Request) (*http.Response, error) {
		auth = r.Header.Get("Authorization")

		return respond(http.StatusOK, `{"app":"fin","secretKey":"0123456789abcdef0123456789abcdef"}`), nil
	})}
	sso := NewSSO(client, SSOConfig{InternalURL: "http://auth.internal:8081", ClientID: "fin", IdentityTokenFile: tokenFile})

	cfg, err := sso.WaitForAppConfig(t.Context(), slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatalf("WaitForAppConfig: %v", err)
	}

	if auth != "Bearer projected-token" || string(cfg.Key()) != "0123456789abcdef0123456789abcdef" {
		t.Errorf("sent %q, got key %q", auth, cfg.Key())
	}

	if _, err := cfg.RequireGoogle(); err == nil {
		t.Error("RequireGoogle succeeded for an app without a Google client")
	}
}

func TestVerifyAccessTokenUsesThePublishedKeys(t *testing.T) {
	good := newSigner(t)
	now := time.Unix(1_800_000_000, 0)

	sso := newTestSSO(func(*http.Request) *http.Response {
		return respond(http.StatusOK, good.jwks())
	})
	sso.now = func() time.Time { return now }

	claims := accesstoken.Claims{
		Issuer:    "https://auth.example.com",
		Subject:   uuid.New(),
		Audience:  "https://cal.example.com/mcp",
		Email:     "ada@example.com",
		GrantID:   uuid.New(),
		IssuedAt:  now.Unix(),
		ExpiresAt: now.Add(10 * time.Minute).Unix(),
	}

	tests := []struct {
		name     string
		keyID    string
		audience string
		wantErr  bool
	}{
		{name: "signed by auth for this app", keyID: good.kid, audience: "https://cal.example.com/mcp"},
		{name: "for another app", keyID: good.kid, audience: "https://fin.example.com/mcp", wantErr: true},
		{name: "an unpublished key", keyID: "kid-2", audience: "https://cal.example.com/mcp", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			raw, err := accesstoken.Sign(good.key, tt.keyID, claims)
			if err != nil {
				t.Fatalf("Sign: %v", err)
			}

			got, err := sso.VerifyAccessToken(t.Context(), raw, tt.audience)
			if (err != nil) != tt.wantErr {
				t.Fatalf("VerifyAccessToken error = %v, want error %t", err, tt.wantErr)
			}

			if tt.wantErr && !errors.Is(err, accesstoken.ErrInvalid) {
				t.Errorf("error = %v, want %v", err, accesstoken.ErrInvalid)
			}

			if !tt.wantErr && got.Email != claims.Email {
				t.Errorf("claims = %+v", got)
			}
		})
	}
}
