package notify

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/tahminator/forthepeople/apps/auth/internal/domain"
)

type roundTripper func(*http.Request) (*http.Response, error)

func (f roundTripper) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestNotifyPostsASignedEvent(t *testing.T) {
	key, err := SigningKey([]byte("0123456789abcdef0123456789abcdef"))
	if err != nil {
		t.Fatalf("SigningKey: %v", err)
	}

	public, _ := key.Public().(ed25519.PublicKey)
	sessionID := uuid.New()
	event := domain.LogoutEvent("cal", sessionID)
	event.ID = uuid.New()
	client := domain.Client{ID: "cal", URL: "https://cal.example.com"}

	tests := []struct {
		name    string
		status  int
		wantErr bool
	}{
		{name: "accepted", status: http.StatusNoContent},
		{name: "refused", status: http.StatusUnauthorized, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got *http.Request
			var raw []byte

			notifier := New(&http.Client{Transport: roundTripper(func(r *http.Request) (*http.Response, error) {
				got = r
				raw, _ = io.ReadAll(r.Body)

				return &http.Response{StatusCode: tt.status, Body: io.NopCloser(strings.NewReader(""))}, nil
			})}, key, "https://auth.example.com")
			notifier.now = func() time.Time { return time.Unix(1_800_000_000, 0) }

			err := notifier.Notify(t.Context(), client, event)
			if (err != nil) != tt.wantErr {
				t.Fatalf("Notify error = %v, want error %t", err, tt.wantErr)
			}

			if got.URL.String() != "https://cal.example.com/auth/events" || got.Header.Get("Authorization") != "" {
				t.Errorf("request = %s, Authorization %q; want the events URL and no shared secret", got.URL, got.Header.Get("Authorization"))
			}

			signature, err := base64.RawURLEncoding.DecodeString(got.Header.Get(SignatureHeader))
			if err != nil || !ed25519.Verify(public, raw, signature) {
				t.Fatal("the body does not verify with the published key")
			}

			if got.Header.Get(KeyIDHeader) != domain.SigningKeyID(public) {
				t.Errorf("key id = %q, want %q", got.Header.Get(KeyIDHeader), domain.SigningKeyID(public))
			}

			var body map[string]any
			if err := json.Unmarshal(raw, &body); err != nil {
				t.Fatalf("decode: %v", err)
			}

			if body["id"] != event.ID.String() || body["kind"] != "logout" || body["sessionId"] != sessionID.String() || body["issuedAt"] != float64(1_800_000_000) ||
				body["app"] != "cal" || body["iss"] != "https://auth.example.com" {
				t.Errorf("body = %v", body)
			}
		})
	}
}

func TestSigningKeyIsStablePerSecretKey(t *testing.T) {
	a, _ := SigningKey([]byte("0123456789abcdef0123456789abcdef"))
	b, _ := SigningKey([]byte("0123456789abcdef0123456789abcdef"))
	c, _ := SigningKey([]byte("ffffffffffffffffffffffffffffffff"))

	if !a.Equal(b) || a.Equal(c) {
		t.Error("the signing key must depend only on SECRET_KEY")
	}
}
