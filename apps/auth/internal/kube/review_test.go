package kube

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type roundTripper func(*http.Request) (*http.Response, error)

func (f roundTripper) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func newReviewer(t *testing.T, status int, body string, seen *map[string]any) *TokenReviewer {
	t.Helper()

	tokenFile := filepath.Join(t.TempDir(), "token")
	if err := os.WriteFile(tokenFile, []byte("auth-own-token\n"), 0o600); err != nil {
		t.Fatalf("write token: %v", err)
	}

	return NewTokenReviewer("https://kubernetes.example", tokenFile, &http.Client{Transport: roundTripper(func(r *http.Request) (*http.Response, error) {
		if r.URL.Path != reviewPath || r.Header.Get("Authorization") != "Bearer auth-own-token" {
			t.Errorf("request = %s with %q", r.URL.Path, r.Header.Get("Authorization"))
		}

		_ = json.NewDecoder(r.Body).Decode(seen)

		return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body))}, nil
	})})
}

func TestTokenReview(t *testing.T) {
	tests := []struct {
		name    string
		status  int
		body    string
		want    string
		wantErr bool
	}{
		{name: "accepted", status: http.StatusCreated, body: `{"status":{"authenticated":true,"audiences":["auth"],"user":{"username":"system:serviceaccount:production:cal"}}}`, want: "system:serviceaccount:production:cal"},
		{name: "not authenticated", status: http.StatusCreated, body: `{"status":{"authenticated":false,"error":"token expired"}}`, wantErr: true},
		{name: "another audience", status: http.StatusCreated, body: `{"status":{"authenticated":true,"audiences":["kubernetes"],"user":{"username":"system:serviceaccount:production:cal"}}}`, wantErr: true},
		{name: "forbidden", status: http.StatusForbidden, body: `{}`, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var seen map[string]any

			got, err := newReviewer(t, tt.status, tt.body, &seen).Review(t.Context(), "app-token")
			if (err != nil) != tt.wantErr || got != tt.want {
				t.Fatalf("Review = %q, %v; want %q, error %t", got, err, tt.want, tt.wantErr)
			}

			spec, _ := seen["spec"].(map[string]any)
			if spec["token"] != "app-token" || len(spec["audiences"].([]any)) != 1 {
				t.Errorf("spec = %v, want the app's token for audience auth", spec)
			}
		})
	}
}

func TestReviewerDevIdentities(t *testing.T) {
	if got, err := NewReviewer(nil, "production", true).Review(t.Context(), "dev:cal"); err != nil || got != "system:serviceaccount:production:cal" {
		t.Errorf("dev Review = %q, %v", got, err)
	}

	if _, err := NewReviewer(nil, "production", false).Review(t.Context(), "dev:cal"); err == nil {
		t.Error("dev identity accepted with SSO_DEV_IDENTITIES off")
	}

	if _, err := NewReviewer(nil, "production", false).Review(t.Context(), "app-token"); err == nil {
		t.Error("a token was accepted outside Kubernetes")
	}
}
