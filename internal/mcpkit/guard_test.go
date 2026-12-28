package mcpkit

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/tahminator/forthepeople/internal/oauth"
)

type fakeVerifier struct {
	err error
}

func (f fakeVerifier) VerifyAccessToken(context.Context, string) (oauth.AccessGrant, error) {
	return oauth.AccessGrant{}, f.err
}

func TestGuardRefusals(t *testing.T) {
	tests := []struct {
		name      string
		err       error
		status    int
		challenge bool
		body      string
	}{
		{name: "an invalid or expired token asks for a new one", err: oauth.ErrInvalidAccessToken, status: http.StatusUnauthorized, challenge: true},
		{name: "a person with no account here is told to sign in once", err: oauth.ErrNoAccount, status: http.StatusForbidden, body: "accept the terms"},
		{name: "an unreachable sign-in service is a server error", err: errors.New("dial tcp: refused"), status: http.StatusInternalServerError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := NewHandler(Guard{
				Verifier:            fakeVerifier{err: tt.err},
				ResourceMetadataURL: "https://app.example.com" + MCPResourceMetadataPath,
				TermsMessage:        "Sign in to the app and accept the terms",
			}, func(oauth.AccessGrant, *mcp.SchemaCache) *mcp.Server { return nil })

			req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/mcp", strings.NewReader(`{}`))
			req.Header.Set("Authorization", "Bearer token")

			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)

			if rec.Code != tt.status {
				t.Fatalf("status = %d, want %d; body %s", rec.Code, tt.status, rec.Body.String())
			}

			if got := strings.Contains(rec.Header().Get("WWW-Authenticate"), `resource_metadata="https://app.example.com/.well-known/oauth-protected-resource/mcp"`); got != tt.challenge {
				t.Errorf("challenge = %q, want one %t", rec.Header().Get("WWW-Authenticate"), tt.challenge)
			}

			if !strings.Contains(rec.Body.String(), tt.body) {
				t.Errorf("body = %q, want it to contain %q", rec.Body.String(), tt.body)
			}
		})
	}
}

func TestResourceMetadataNamesTheAuthorizationServer(t *testing.T) {
	mux := http.NewServeMux()
	RegisterResources(mux, MCPResource("https://app.example.com", "https://auth.example.com", "app", []oauth.Scope{"app:read"}))

	for _, path := range []string{MCPResourceMetadataPath, ResourceMetadataPrefix} {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil))

		var metadata resourceMetadata
		if err := json.Unmarshal(rec.Body.Bytes(), &metadata); err != nil {
			t.Fatalf("%s: decode: %v", path, err)
		}

		if metadata.Resource != "https://app.example.com/mcp" || !slices.Equal(metadata.AuthorizationServers, []string{"https://auth.example.com"}) || !slices.Equal(metadata.ScopesSupported, []string{"app:read"}) {
			t.Errorf("%s: metadata = %+v", path, metadata)
		}
	}
}
