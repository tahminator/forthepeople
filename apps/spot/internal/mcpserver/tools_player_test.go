package mcpserver

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/tahminator/forthepeople/apps/spot/internal/domain"
	"github.com/tahminator/forthepeople/apps/spot/internal/metrics"
	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/oauth"
	"github.com/tahminator/forthepeople/internal/users"
)

type stubPlayer struct {
	err      error
	kinds    []domain.MusicKind
	commands []domain.PlayerCommand
}

func (s *stubPlayer) Search(_ context.Context, _ uuid.UUID, _ string, kinds []domain.MusicKind) ([]domain.MusicItem, error) {
	s.kinds = kinds

	return []domain.MusicItem{{Kind: domain.MusicArtist, Name: "One", By: []string{}, URI: "spotify:artist:1"}}, s.err
}

func (s *stubPlayer) Devices(context.Context, uuid.UUID) ([]domain.Device, error) {
	volume := 40

	return []domain.Device{
		{ID: "d1", Name: "Kitchen", Type: "Speaker", Active: true, SupportsVolume: true, VolumePercent: &volume},
		{Name: "TV", Type: "TV", Restricted: true, SupportsVolume: true},
	}, s.err
}

func (s *stubPlayer) Control(_ context.Context, _ uuid.UUID, command domain.PlayerCommand) error {
	s.commands = append(s.commands, command)

	return s.err
}

func callPlayer(t *testing.T, player *stubPlayer, tool, arguments string) (string, bool) {
	t.Helper()

	session := connectWith(t, Deps{Player: player, Recorder: metrics.Noop{}, Now: time.Now}, oauth.AccessGrant{User: users.User{ID: uuid.New()}, Scopes: domain.MCPScopes()})

	result, err := session.CallTool(t.Context(), &mcp.CallToolParams{Name: tool, Arguments: json.RawMessage(arguments)})
	if err != nil {
		t.Fatal(err)
	}

	text, ok := result.Content[0].(*mcp.TextContent)
	if !ok {
		t.Fatalf("content = %+v, want text", result.Content)
	}

	return text.Text, result.IsError
}

func TestPlayerCommands(t *testing.T) {
	tests := []struct {
		tool      string
		arguments string
		want      domain.PlayerCommand
	}{
		{tool: "play", arguments: `{}`, want: domain.PlayerCommand{Action: domain.ActionPlay}},
		{tool: "play", arguments: `{"uris":["spotify:track:a1","https://open.spotify.com/intl-de/track/b2?si=x"],"deviceId":"d"}`, want: domain.PlayerCommand{Action: domain.ActionPlay, DeviceID: "d", TrackURIs: []string{"spotify:track:a1", "spotify:track:b2"}}},
		{tool: "play", arguments: `{"uris":["https://open.spotify.com/album/c3"]}`, want: domain.PlayerCommand{Action: domain.ActionPlay, ContextURI: "spotify:album:c3"}},
		{tool: "pause", arguments: `{}`, want: domain.PlayerCommand{Action: domain.ActionPause}},
		{tool: "skip", arguments: `{"direction":"next"}`, want: domain.PlayerCommand{Action: domain.ActionNext}},
		{tool: "skip", arguments: `{"direction":"previous"}`, want: domain.PlayerCommand{Action: domain.ActionPrevious}},
		{tool: "seek", arguments: `{"positionMs":1500}`, want: domain.PlayerCommand{Action: domain.ActionSeek, Position: 1500 * time.Millisecond}},
		{tool: "set_volume", arguments: `{"volumePercent":0,"deviceId":"d"}`, want: domain.PlayerCommand{Action: domain.ActionVolume, DeviceID: "d"}},
		{tool: "set_shuffle", arguments: `{"enabled":true}`, want: domain.PlayerCommand{Action: domain.ActionShuffle, Shuffle: true}},
		{tool: "set_repeat", arguments: `{"mode":"track"}`, want: domain.PlayerCommand{Action: domain.ActionRepeat, Repeat: domain.RepeatTrack}},
		{tool: "add_to_queue", arguments: `{"uri":"spotify:track:a1"}`, want: domain.PlayerCommand{Action: domain.ActionQueue, TrackURIs: []string{"spotify:track:a1"}}},
		{tool: "transfer_playback", arguments: `{"deviceId":"d"}`, want: domain.PlayerCommand{Action: domain.ActionTransfer, DeviceID: "d"}},
	}

	for _, tt := range tests {
		t.Run(tt.tool+tt.arguments, func(t *testing.T) {
			player := &stubPlayer{}

			text, failed := callPlayer(t, player, tt.tool, tt.arguments)
			if failed || text != `{"accepted":true}` {
				t.Fatalf("result = %s, want accepted", text)
			}

			if !reflect.DeepEqual(player.commands, []domain.PlayerCommand{tt.want}) {
				t.Fatalf("commands = %+v, want %+v", player.commands, tt.want)
			}
		})
	}
}

func TestPlayerRejectsBadInput(t *testing.T) {
	tests := []struct {
		tool      string
		arguments string
	}{
		{tool: "play", arguments: `{"uris":["spotify:track:a1","spotify:album:c3"]}`},
		{tool: "play", arguments: `{"uris":["https://example.com/track/a1"]}`},
		{tool: "play", arguments: `{"uris":["spotify:user:ada"]}`},
		{tool: "play", arguments: `{"uris":[` + strings.Repeat(`"spotify:track:a1",`, maxSongs) + `"spotify:track:a1"]}`},
		{tool: "skip", arguments: `{"direction":"sideways"}`},
		{tool: "seek", arguments: `{"positionMs":-1}`},
		{tool: "set_volume", arguments: `{"volumePercent":101}`},
		{tool: "set_repeat", arguments: `{"mode":"all"}`},
		{tool: "add_to_queue", arguments: `{"uri":"spotify:album:c3"}`},
		{tool: "transfer_playback", arguments: `{"deviceId":""}`},
		{tool: "search_music", arguments: `{"query":" "}`},
		{tool: "search_music", arguments: `{"query":"song","kinds":["show"]}`},
	}

	for _, tt := range tests {
		t.Run(tt.tool+tt.arguments[:min(len(tt.arguments), 60)], func(t *testing.T) {
			player := &stubPlayer{}

			if text, failed := callPlayer(t, player, tt.tool, tt.arguments); !failed {
				t.Fatalf("result = %s, want an error", text)
			}

			if len(player.commands) != 0 || player.kinds != nil {
				t.Fatal("a bad call reached Spotify")
			}
		})
	}
}

func TestPlayerErrors(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want string
	}{
		{name: "no device", err: domain.ErrNoActiveDevice, want: "no device is active"},
		{name: "refused", err: domain.ErrPlayerRefused, want: "Spotify refused this"},
		{name: "no Premium", err: domain.ErrPremiumRequired, want: "controlling playback needs Spotify Premium"},
		{name: "unknown", err: domain.ErrUnknownTarget, want: "Spotify doesn't know this"},
		{name: "revoked", err: errs.ErrReauthRequired, want: "Spotify no longer accepts this connection"},
		{name: "slow", err: fmt.Errorf("%w: %w", errs.ErrUnavailable, context.DeadlineExceeded), want: "Spotify took too long"},
		{name: "down", err: errs.ErrUnavailable, want: "Spotify is temporarily unavailable"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			text, failed := callPlayer(t, &stubPlayer{err: tt.err}, "pause", `{}`)
			if !failed || !strings.HasPrefix(text, tt.want) {
				t.Fatalf("result = %q, want an error starting with %q", text, tt.want)
			}
		})
	}
}

func TestSearchMusicAndListDevices(t *testing.T) {
	tests := []struct {
		tool      string
		arguments string
		kinds     []domain.MusicKind
		want      string
	}{
		{tool: "search_music", arguments: `{"query":"song"}`, kinds: []domain.MusicKind{domain.MusicTrack}, want: `{"results":[{"by":[],"kind":"artist","name":"One","uri":"spotify:artist:1","url":""}]}`},
		{tool: "search_music", arguments: `{"query":"one","kinds":["artist","playlist"]}`, kinds: []domain.MusicKind{domain.MusicArtist, domain.MusicPlaylist}, want: `{"results":[{"by":[],"kind":"artist","name":"One","uri":"spotify:artist:1","url":""}]}`},
		{tool: "list_devices", arguments: `{}`, want: `{"devices":[{"active":true,"canControl":true,"canSetVolume":true,"id":"d1","name":"Kitchen","type":"Speaker","volumePercent":40},{"active":false,"canControl":false,"canSetVolume":false,"id":"","name":"TV","type":"TV"}]}`},
	}

	for _, tt := range tests {
		t.Run(tt.tool+tt.arguments, func(t *testing.T) {
			player := &stubPlayer{}

			text, failed := callPlayer(t, player, tt.tool, tt.arguments)
			if failed || text != tt.want {
				t.Fatalf("result = %s, want %s", text, tt.want)
			}

			if !reflect.DeepEqual(player.kinds, tt.kinds) {
				t.Fatalf("kinds = %v, want %v", player.kinds, tt.kinds)
			}
		})
	}
}
