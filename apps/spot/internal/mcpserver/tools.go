package mcpserver

import "context"

type EmptyInput struct{}

type SongOutput struct {
	Name       string   `json:"name"`
	Artists    []string `json:"artists"`
	Album      string   `json:"album"`
	URL        string   `json:"url" jsonschema:"Link to the song on Spotify"`
	DurationMs int64    `json:"durationMs"`
}

type NowPlayingOutput struct {
	NothingPlaying bool        `json:"nothingPlaying" jsonschema:"True when no device has a song"`
	Playing        bool        `json:"playing" jsonschema:"False when the song is paused"`
	ProgressMs     int64       `json:"progressMs"`
	Device         string      `json:"device" jsonschema:"Name of the device it plays on"`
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
		return NowPlayingOutput{NothingPlaying: true}, nil
	}

	return NowPlayingOutput{
		Playing:    playback.Playing,
		ProgressMs: playback.Progress.Milliseconds(),
		Device:     playback.Device,
		Song: &SongOutput{
			Name:       playback.Track,
			Artists:    playback.Artists,
			Album:      playback.Album,
			URL:        playback.URL,
			DurationMs: playback.Duration.Milliseconds(),
		},
	}, nil
}
