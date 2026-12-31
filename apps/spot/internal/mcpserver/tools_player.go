package mcpserver

import (
	"context"
	"strings"
	"time"

	"github.com/tahminator/forthepeople/apps/spot/internal/domain"
	"github.com/tahminator/forthepeople/internal/mcpkit"
)

const maxSearchLength = 200

type SkipDirection string

const (
	SkipNext     SkipDirection = "next"
	SkipPrevious SkipDirection = "previous"
)

func skipDirections() []SkipDirection {
	return []SkipDirection{SkipNext, SkipPrevious}
}

type ControlOutput struct {
	Accepted bool `json:"accepted" jsonschema:"True when Spotify accepted the command"`
}

type SearchMusicInput struct {
	Query string   `json:"query" jsonschema:"What to look for, such as a song and its artist"`
	Kinds []string `json:"kinds,omitempty" jsonschema:"What to return; only songs (track) when left out"`
}

type MusicOutput struct {
	Kind       string   `json:"kind"`
	Name       string   `json:"name"`
	By         []string `json:"by" jsonschema:"The artists, or the owner of a playlist"`
	Album      string   `json:"album,omitempty"`
	URI        string   `json:"uri" jsonschema:"Spotify URI, for play and add_to_queue"`
	URL        string   `json:"url"`
	DurationMs int64    `json:"durationMs,omitempty"`
}

type SearchMusicOutput struct {
	Results []MusicOutput `json:"results"`
}

type DeviceOutput struct {
	ID            string `json:"id" jsonschema:"Pass it as deviceId; empty when the device can't be controlled"`
	Name          string `json:"name"`
	Type          string `json:"type"`
	Active        bool   `json:"active"`
	CanControl    bool   `json:"canControl"`
	CanSetVolume  bool   `json:"canSetVolume"`
	VolumePercent *int   `json:"volumePercent,omitempty"`
}

type ListDevicesOutput struct {
	Devices []DeviceOutput `json:"devices"`
}

type DeviceInput struct {
	DeviceID string `json:"deviceId,omitempty" jsonschema:"From list_devices; the active device when left out"`
}

type PlayInput struct {
	DeviceInput

	URIs []string `json:"uris,omitempty" jsonschema:"Spotify URIs or links: up to 100 songs in order, or one album, artist or playlist. Leave out to resume"`
}

type SkipInput struct {
	DeviceInput

	Direction string `json:"direction"`
}

type SeekInput struct {
	DeviceInput

	PositionMs int64 `json:"positionMs" jsonschema:"Milliseconds from the start of the song"`
}

type SetVolumeInput struct {
	DeviceInput

	VolumePercent int `json:"volumePercent" jsonschema:"0 to 100"`
}

type SetShuffleInput struct {
	DeviceInput

	Enabled bool `json:"enabled"`
}

type SetRepeatInput struct {
	DeviceInput

	Mode string `json:"mode"`
}

type AddToQueueInput struct {
	DeviceInput

	URI string `json:"uri" jsonschema:"Spotify URI or link of a song"`
}

type TransferPlaybackInput struct {
	DeviceID string `json:"deviceId" jsonschema:"From list_devices"`
}

func (t *toolset) searchMusic(ctx context.Context, input SearchMusicInput) (SearchMusicOutput, error) {
	query := strings.TrimSpace(input.Query)
	if query == "" || len(query) > maxSearchLength {
		return SearchMusicOutput{}, mcpkit.InvalidParams("query must have 1 to %d characters", maxSearchLength)
	}

	kinds := []domain.MusicKind{domain.MusicTrack}

	if len(input.Kinds) > 0 {
		kinds = make([]domain.MusicKind, 0, len(input.Kinds))
		for _, kind := range input.Kinds {
			kinds = append(kinds, domain.MusicKind(kind))
		}
	}

	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	items, err := t.deps.Player.Search(ctx, t.grant.User.ID, query, kinds)
	if err != nil {
		return SearchMusicOutput{}, err
	}

	results := make([]MusicOutput, 0, len(items))
	for _, item := range items {
		results = append(results, MusicOutput{
			Kind:       string(item.Kind),
			Name:       item.Name,
			By:         item.By,
			Album:      item.Album,
			URI:        item.URI,
			URL:        item.URL,
			DurationMs: item.Duration.Milliseconds(),
		})
	}

	return SearchMusicOutput{Results: results}, nil
}

func (t *toolset) listDevices(ctx context.Context, _ EmptyInput) (ListDevicesOutput, error) {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	found, err := t.deps.Player.Devices(ctx, t.grant.User.ID)
	if err != nil {
		return ListDevicesOutput{}, err
	}

	devices := make([]DeviceOutput, 0, len(found))
	for _, device := range found {
		devices = append(devices, DeviceOutput{
			ID:            device.ID,
			Name:          device.Name,
			Type:          device.Type,
			Active:        device.Active,
			CanControl:    device.ID != "" && !device.Restricted,
			CanSetVolume:  device.SupportsVolume && !device.Restricted,
			VolumePercent: device.VolumePercent,
		})
	}

	return ListDevicesOutput{Devices: devices}, nil
}

func (t *toolset) play(ctx context.Context, input PlayInput) (ControlOutput, error) {
	command := domain.PlayerCommand{Action: domain.ActionPlay, DeviceID: input.DeviceID}

	if err := setMusic(&command, input.URIs); err != nil {
		return ControlOutput{}, err
	}

	return t.control(ctx, command)
}

func (t *toolset) pause(ctx context.Context, input DeviceInput) (ControlOutput, error) {
	return t.control(ctx, domain.PlayerCommand{Action: domain.ActionPause, DeviceID: input.DeviceID})
}

func (t *toolset) skip(ctx context.Context, input SkipInput) (ControlOutput, error) {
	action := domain.ActionNext
	if SkipDirection(input.Direction) == SkipPrevious {
		action = domain.ActionPrevious
	}

	return t.control(ctx, domain.PlayerCommand{Action: action, DeviceID: input.DeviceID})
}

func (t *toolset) seek(ctx context.Context, input SeekInput) (ControlOutput, error) {
	if input.PositionMs < 0 {
		return ControlOutput{}, mcpkit.InvalidParams("positionMs can't be negative")
	}

	return t.control(ctx, domain.PlayerCommand{
		Action:   domain.ActionSeek,
		DeviceID: input.DeviceID,
		Position: time.Duration(input.PositionMs) * time.Millisecond,
	})
}

func (t *toolset) setVolume(ctx context.Context, input SetVolumeInput) (ControlOutput, error) {
	if input.VolumePercent < 0 || input.VolumePercent > 100 {
		return ControlOutput{}, mcpkit.InvalidParams("volumePercent must be from 0 to 100")
	}

	return t.control(ctx, domain.PlayerCommand{Action: domain.ActionVolume, DeviceID: input.DeviceID, VolumePercent: input.VolumePercent})
}

func (t *toolset) setShuffle(ctx context.Context, input SetShuffleInput) (ControlOutput, error) {
	return t.control(ctx, domain.PlayerCommand{Action: domain.ActionShuffle, DeviceID: input.DeviceID, Shuffle: input.Enabled})
}

func (t *toolset) setRepeat(ctx context.Context, input SetRepeatInput) (ControlOutput, error) {
	return t.control(ctx, domain.PlayerCommand{Action: domain.ActionRepeat, DeviceID: input.DeviceID, Repeat: domain.RepeatMode(input.Mode)})
}

func (t *toolset) addToQueue(ctx context.Context, input AddToQueueInput) (ControlOutput, error) {
	kind, uri, err := parseMusic(input.URI)
	if err != nil {
		return ControlOutput{}, err
	}

	if kind != domain.MusicTrack {
		return ControlOutput{}, mcpkit.InvalidParams("only songs can be added to the queue")
	}

	return t.control(ctx, domain.PlayerCommand{Action: domain.ActionQueue, DeviceID: input.DeviceID, TrackURIs: []string{uri}})
}

func (t *toolset) transferPlayback(ctx context.Context, input TransferPlaybackInput) (ControlOutput, error) {
	if input.DeviceID == "" {
		return ControlOutput{}, mcpkit.InvalidParams("deviceId can't be empty")
	}

	return t.control(ctx, domain.PlayerCommand{Action: domain.ActionTransfer, DeviceID: input.DeviceID})
}

func (t *toolset) control(ctx context.Context, command domain.PlayerCommand) (ControlOutput, error) {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	if err := t.deps.Player.Control(ctx, t.grant.User.ID, command); err != nil {
		return ControlOutput{}, err
	}

	return ControlOutput{Accepted: true}, nil
}
