package mcpserver

import (
	"context"

	"github.com/tahminator/forthepeople/apps/spot/internal/domain"
)

type EmptyInput struct{}

type SongOutput struct {
	Name       string   `json:"name"`
	Artists    []string `json:"artists"`
	Album      string   `json:"album"`
	URI        string   `json:"uri" jsonschema:"Spotify URI, for play and add_to_queue"`
	URL        string   `json:"url" jsonschema:"Link to the song on Spotify"`
	DurationMs int64    `json:"durationMs"`
}

type NowPlayingOutput struct {
	NothingPlaying bool        `json:"nothingPlaying" jsonschema:"True when no device has a song"`
	Playing        bool        `json:"playing" jsonschema:"False when the song is paused"`
	ProgressMs     int64       `json:"progressMs"`
	Device         string      `json:"device" jsonschema:"Name of the device it plays on"`
	VolumePercent  *int        `json:"volumePercent,omitempty" jsonschema:"0 to 100; missing when the device does not report it"`
	Shuffle        bool        `json:"shuffle"`
	Repeat         string      `json:"repeat" jsonschema:"off, context (repeats the album or playlist) or track"`
	Song           *SongOutput `json:"song,omitempty"`
}

func (t *toolset) getNowPlaying(ctx context.Context, _ EmptyInput) (NowPlayingOutput, error) {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	playback, err := t.deps.Playback.Playback(ctx, t.grant.User.ID)
	if err != nil {
		return NowPlayingOutput{}, err
	}

	if playback == nil {
		return NowPlayingOutput{NothingPlaying: true, Repeat: string(domain.RepeatOff)}, nil
	}

	return NowPlayingOutput{
		Playing:       playback.Playing,
		ProgressMs:    playback.Progress.Milliseconds(),
		Device:        playback.Device,
		VolumePercent: playback.VolumePercent,
		Shuffle:       playback.Shuffle,
		Repeat:        string(playback.Repeat),
		Song: &SongOutput{
			Name:       playback.Track,
			Artists:    playback.Artists,
			Album:      playback.Album,
			URI:        playback.URI,
			URL:        playback.URL,
			DurationMs: playback.Duration.Milliseconds(),
		},
	}, nil
}
