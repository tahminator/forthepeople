package mcpserver

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/tahminator/forthepeople/apps/sklcreds/internal/domain"
	"github.com/tahminator/forthepeople/apps/sklcreds/internal/metrics"
	"github.com/tahminator/forthepeople/internal/oauth"
	"github.com/tahminator/forthepeople/internal/secret"
	"github.com/tahminator/forthepeople/internal/telemetry"
	"github.com/tahminator/forthepeople/internal/users"
)

type stubCredentials struct {
	login  domain.Login
	err    error
	userID uuid.UUID
}

func (s *stubCredentials) Login(_ context.Context, userID uuid.UUID) (domain.Login, error) {
	s.userID = userID

	return s.login, s.err
}

type outcomeRecorder struct {
	metrics.Noop
	outcomes []telemetry.ToolOutcome
}

func (r *outcomeRecorder) MCPToolCalled(_ metrics.MCPTool, outcome telemetry.ToolOutcome, _ time.Duration) {
	r.outcomes = append(r.outcomes, outcome)
}

func connect(t *testing.T, credentials CredentialReader, recorder metrics.Recorder, user users.User) *mcp.ClientSession {
	t.Helper()

	server := newServer(Deps{Credentials: credentials, Recorder: recorder, Now: time.Now}, oauth.AccessGrant{
		User:   user,
		Scopes: domain.MCPScopes(),
	}, nil)

	serverTransport, clientTransport := mcp.NewInMemoryTransports()

	serverSession, err := server.Connect(t.Context(), serverTransport, nil)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = serverSession.Close() })

	client := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "1"}, nil)

	session, err := client.Connect(t.Context(), clientTransport, nil)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = session.Close() })

	return session
}

func TestGetCredentialsReturnsExactlyTheContract(t *testing.T) {
	user := users.User{ID: uuid.New()}
	credentials := &stubCredentials{login: domain.Login{
		Email:    "ada@school.edu",
		Password: secret.New("hunter2"),
		TOTP:     domain.TOTPCode{Code: "287082", Remaining: 21_500 * time.Millisecond},
	}}
	recorder := &outcomeRecorder{}

	session := connect(t, credentials, recorder, user)

	result, err := session.CallTool(t.Context(), &mcp.CallToolParams{Name: "get_credentials"})
	if err != nil {
		t.Fatal(err)
	}

	if result.IsError {
		t.Fatalf("result is an error: %+v", result.Content)
	}

	encoded, err := json.Marshal(result.StructuredContent)
	if err != nil {
		t.Fatal(err)
	}

	want := `{"email":"ada@school.edu","password":"hunter2","totp":{"code":"287082","remainingMs":21500}}`
	if string(encoded) != want {
		t.Errorf("structured content = %s, want %s", encoded, want)
	}

	if credentials.userID != user.ID {
		t.Errorf("read the login of %s, want the grant's user %s", credentials.userID, user.ID)
	}

	if len(recorder.outcomes) != 1 || recorder.outcomes[0] != telemetry.ToolOutcomeSuccess {
		t.Errorf("recorded outcomes = %v, want one success", recorder.outcomes)
	}
}

func TestGetCredentialsErrors(t *testing.T) {
	tests := []struct {
		name    string
		err     error
		message string
	}{
		{name: "nothing saved", err: domain.ErrNoCredentials, message: noCredentialsMessage},
		{name: "internal failure stays private", err: errors.New("open password: cipher: message authentication failed"), message: "internal error"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			session := connect(t, &stubCredentials{err: tt.err}, metrics.Noop{}, users.User{ID: uuid.New()})

			result, err := session.CallTool(t.Context(), &mcp.CallToolParams{Name: "get_credentials"})
			if err != nil {
				t.Fatal(err)
			}

			text, ok := result.Content[0].(*mcp.TextContent)
			if !result.IsError || !ok || text.Text != tt.message {
				t.Fatalf("result = %+v, want an error saying %q", result.Content, tt.message)
			}
		})
	}
}

func TestToolsListHasOnlyTheReadOnlyTool(t *testing.T) {
	session := connect(t, &stubCredentials{}, metrics.Noop{}, users.User{ID: uuid.New()})

	tools, err := session.ListTools(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}

	if len(tools.Tools) != 1 || tools.Tools[0].Name != "get_credentials" {
		t.Fatalf("tools = %+v, want only get_credentials", tools.Tools)
	}

	if annotations := tools.Tools[0].Annotations; !annotations.ReadOnlyHint || *annotations.DestructiveHint {
		t.Errorf("annotations = %+v, want read-only and not destructive", annotations)
	}

	if Definitions()[metrics.ToolGetCredentials].Scope != domain.ScopeRead {
		t.Errorf("scope = %s, want %s", Definitions()[metrics.ToolGetCredentials].Scope, domain.ScopeRead)
	}
}

func TestRequireBearerAdvertisesTheReadScope(t *testing.T) {
	handler := NewHandler(Deps{
		Config: Config{ResourceMetadataURL: "https://sklcreds.example.test/.well-known/oauth-protected-resource/mcp"},
	})

	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/mcp", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}

	if header := rec.Header().Get("WWW-Authenticate"); !strings.Contains(header, `scope="sklcreds:read"`) {
		t.Fatalf("WWW-Authenticate = %q, want the sklcreds:read scope", header)
	}
}
