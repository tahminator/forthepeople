package spotify

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/tahminator/forthepeople/apps/spot/internal/domain"
	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/secret"
)

func TestControlRequests(t *testing.T) {
	tests := []struct {
		name    string
		command domain.PlayerCommand
		want    string
		body    string
	}{
		{name: "resume", command: domain.PlayerCommand{Action: domain.ActionPlay}, want: "PUT /me/player/play?"},
		{name: "songs", command: domain.PlayerCommand{Action: domain.ActionPlay, DeviceID: "d", TrackURIs: []string{"spotify:track:1", "spotify:track:2"}}, want: "PUT /me/player/play?device_id=d", body: `{"uris":["spotify:track:1","spotify:track:2"]}`},
		{name: "an album", command: domain.PlayerCommand{Action: domain.ActionPlay, ContextURI: "spotify:album:1"}, want: "PUT /me/player/play?", body: `{"context_uri":"spotify:album:1"}`},
		{name: "pause", command: domain.PlayerCommand{Action: domain.ActionPause}, want: "PUT /me/player/pause?"},
		{name: "next", command: domain.PlayerCommand{Action: domain.ActionNext}, want: "POST /me/player/next?"},
		{name: "previous", command: domain.PlayerCommand{Action: domain.ActionPrevious}, want: "POST /me/player/previous?"},
		{name: "seek", command: domain.PlayerCommand{Action: domain.ActionSeek, Position: 90 * time.Second}, want: "PUT /me/player/seek?position_ms=90000"},
		{name: "mute", command: domain.PlayerCommand{Action: domain.ActionVolume}, want: "PUT /me/player/volume?volume_percent=0"},
		{name: "shuffle", command: domain.PlayerCommand{Action: domain.ActionShuffle, Shuffle: true}, want: "PUT /me/player/shuffle?state=true"},
		{name: "repeat", command: domain.PlayerCommand{Action: domain.ActionRepeat, Repeat: domain.RepeatContext}, want: "PUT /me/player/repeat?state=context"},
		{name: "queue", command: domain.PlayerCommand{Action: domain.ActionQueue, DeviceID: "d", TrackURIs: []string{"spotify:track:1"}}, want: "POST /me/player/queue?device_id=d&uri=spotify%3Atrack%3A1"},
		{name: "transfer", command: domain.PlayerCommand{Action: domain.ActionTransfer, DeviceID: "d"}, want: "PUT /me/player?", body: `{"device_ids":["d"]}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got, body string

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				sent, _ := io.ReadAll(r.Body)
				got, body = r.Method+" "+r.URL.Path+"?"+r.URL.RawQuery, string(sent)

				_, _ = io.WriteString(w, "not json")
			}))
			t.Cleanup(server.Close)

			if err := NewAPI(server.URL, server.Client()).Control(t.Context(), secret.New("a"), tt.command); err != nil {
				t.Fatal(err)
			}

			if got != tt.want || body != tt.body {
				t.Fatalf("sent %q with %q, want %q with %q", got, body, tt.want, tt.body)
			}
		})
	}
}

func TestControlErrors(t *testing.T) {
	tests := []struct {
		name   string
		status int
		body   string
		want   error
	}{
		{name: "no active device", status: http.StatusNotFound, body: `{"error":{"reason":"NO_ACTIVE_DEVICE"}}`, want: domain.ErrNoActiveDevice},
		{name: "unknown device", status: http.StatusNotFound, body: `{"error":{"message":"Device not found"}}`, want: domain.ErrUnknownTarget},
		{name: "bad song", status: http.StatusBadRequest, body: `{"error":{"message":"Invalid track uri"}}`, want: domain.ErrUnknownTarget},
		{name: "no Premium", status: http.StatusForbidden, body: `{"error":{"reason":"PREMIUM_REQUIRED"}}`, want: domain.ErrPremiumRequired},
		{name: "already paused", status: http.StatusForbidden, body: `{"error":{"message":"Restriction violated","reason":"UNKNOWN"}}`, want: domain.ErrPlayerRefused},
		{name: "not on the app's user list", status: http.StatusForbidden, body: `User not registered`, want: ErrAccountNotAllowed},
		{name: "expired", status: http.StatusUnauthorized, want: ErrRevoked},
		{name: "busy", status: http.StatusTooManyRequests, want: errs.ErrThrottled},
		{name: "down", status: http.StatusBadGateway, want: errs.ErrUnavailable},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := answer(t, tt.status, tt.body, nil)

			err := NewAPI(server.URL, server.Client()).Control(t.Context(), secret.New("a"), domain.PlayerCommand{Action: domain.ActionPause})
			if !errors.Is(err, tt.want) {
				t.Fatalf("Control() = %v, want %v", err, tt.want)
			}
		})
	}
}
