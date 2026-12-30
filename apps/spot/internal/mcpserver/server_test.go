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

	"github.com/tahminator/forthepeople/apps/spot/internal/domain"
	"github.com/tahminator/forthepeople/apps/spot/internal/metrics"
	"github.com/tahminator/forthepeople/internal/oauth"
	"github.com/tahminator/forthepeople/internal/telemetry"
	"github.com/tahminator/forthepeople/internal/users"
)

type stubPlayback struct {
	playback *domain.Playback
	err      error
	userID   uuid.UUID
}

func (s *stubPlayback) Playback(_ context.Context, userID uuid.UUID) (*domain.Playback, error) {
	s.userID = userID

	return s.playback, s.err
}

type outcomeRecorder struct {
	metrics.Noop
	outcomes []telemetry.ToolOutcome
}

func (r *outcomeRecorder) MCPToolCalled(_ metrics.MCPTool, outcome telemetry.ToolOutcome, _ time.Duration) {
	r.outcomes = append(r.outcomes, outcome)
}

func connect(t *testing.T, playback PlaybackReader, recorder metrics.Recorder, user users.User) *mcp.ClientSession {
	t.Helper()

	server := newServer(Deps{Playback: playback, Recorder: recorder, Now: time.Now}, oauth.AccessGrant{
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

func TestGetNowPlaying(t *testing.T) {
	song := &domain.Playback{
		Playing:  true,
		Track:    "Song",
		Artists:  []string{"One", "Two"},
		Album:    "Album",
		URL:      "https://open.spotify.com/track/1",
		Progress: 1500 * time.Millisecond,
		Duration: 3 * time.Second,
		Device:   "Kitchen",
	}

	tests := []struct {
		name     string
		playback *domain.Playback
		want     string
	}{
		{
			name:     "a song",
			playback: song,
			want:     `{"device":"Kitchen","nothingPlaying":false,"playing":true,"progressMs":1500,"song":{"album":"Album","artists":["One","Two"],"durationMs":3000,"name":"Song","url":"https://open.spotify.com/track/1"}}`,
		},
		{name: "nothing", want: `{"device":"","nothingPlaying":true,"playing":false,"progressMs":0}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			user := users.User{ID: uuid.New()}
			playback := &stubPlayback{playback: tt.playback}
			recorder := &outcomeRecorder{}

			result, err := connect(t, playback, recorder, user).CallTool(t.Context(), &mcp.CallToolParams{Name: "get_now_playing"})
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

			if string(encoded) != tt.want {
				t.Errorf("structured content = %s, want %s", encoded, tt.want)
			}

			if playback.userID != user.ID {
				t.Errorf("read the player of %s, want the grant's user %s", playback.userID, user.ID)
			}

			if len(recorder.outcomes) != 1 || recorder.outcomes[0] != telemetry.ToolOutcomeSuccess {
				t.Errorf("recorded outcomes = %v, want one success", recorder.outcomes)
			}
		})
	}
}

func TestGetNowPlayingErrors(t *testing.T) {
	tests := []struct {
		name    string
		err     error
		message string
	}{
		{name: "not connected", err: domain.ErrNotConnected, message: notConnectedMessage},
		{name: "internal failure stays private", err: errors.New("open refresh token: cipher: message authentication failed"), message: "internal error"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			session := connect(t, &stubPlayback{err: tt.err}, metrics.Noop{}, users.User{ID: uuid.New()})

			result, err := session.CallTool(t.Context(), &mcp.CallToolParams{Name: "get_now_playing"})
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
	session := connect(t, &stubPlayback{}, metrics.Noop{}, users.User{ID: uuid.New()})

	tools, err := session.ListTools(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}

	if len(tools.Tools) != 1 || tools.Tools[0].Name != "get_now_playing" {
		t.Fatalf("tools = %+v, want only get_now_playing", tools.Tools)
	}

	if annotations := tools.Tools[0].Annotations; !annotations.ReadOnlyHint || *annotations.DestructiveHint {
		t.Errorf("annotations = %+v, want read-only and not destructive", annotations)
	}

	if Definitions()[metrics.ToolGetNowPlaying].Scope != domain.ScopeRead {
		t.Errorf("scope = %s, want %s", Definitions()[metrics.ToolGetNowPlaying].Scope, domain.ScopeRead)
	}
}

func TestRequireBearerAdvertisesTheReadScope(t *testing.T) {
	handler := NewHandler(Deps{
		Config: Config{ResourceMetadataURL: "https://spot.example.test/.well-known/oauth-protected-resource/mcp"},
	})

	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/mcp", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}

	if header := rec.Header().Get("WWW-Authenticate"); !strings.Contains(header, `scope="spot:read"`) {
		t.Fatalf("WWW-Authenticate = %q, want the spot:read scope", header)
	}
}
