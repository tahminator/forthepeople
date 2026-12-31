package mcpserver

import (
	"sync"

	"github.com/tahminator/forthepeople/apps/spot/internal/domain"
	"github.com/tahminator/forthepeople/apps/spot/internal/metrics"
	"github.com/tahminator/forthepeople/internal/mcpkit"
)

func defineLookup[In, Out any](name metrics.MCPTool, title, description string, enums map[string][]any) mcpkit.ToolDefinition {
	return mcpkit.Define[In, Out](name, title, description, domain.ScopeControl, true, enums)
}

func defineControl[In any](name metrics.MCPTool, title, description string, idempotent bool, enums map[string][]any) mcpkit.ToolDefinition {
	definition := mcpkit.Define[In, ControlOutput](name, title, description, domain.ScopeControl, false, enums)
	definition.Tool.Annotations.IdempotentHint = idempotent

	return definition
}

func enumOf[T ~string](values []T) []any {
	names := make([]any, 0, len(values))
	for _, value := range values {
		names = append(names, string(value))
	}

	return names
}

var Definitions = sync.OnceValue(func() map[metrics.MCPTool]mcpkit.ToolDefinition {
	return map[metrics.MCPTool]mcpkit.ToolDefinition{
		metrics.ToolGetNowPlaying: mcpkit.Define[EmptyInput, NowPlayingOutput](
			metrics.ToolGetNowPlaying,
			"Get what is playing",
			"Returns the song on the person's Spotify player, with its artists, album, link, position, volume, shuffle, repeat and the device it plays on, and whether it is playing or paused. nothingPlaying is true when no device has a song.",
			domain.ScopeRead,
			true,
			nil,
		),
		metrics.ToolSearchMusic: defineLookup[SearchMusicInput, SearchMusicOutput](
			metrics.ToolSearchMusic,
			"Search Spotify",
			"Searches Spotify's catalog and returns up to 10 matches of each kind, best first, with the uri that play and add_to_queue take. It doesn't search the person's own library.",
			map[string][]any{"kinds": enumOf(domain.MusicKinds())},
		),
		metrics.ToolListDevices: defineLookup[EmptyInput, ListDevicesOutput](
			metrics.ToolListDevices,
			"List devices",
			"Lists the devices the person's Spotify account can play on now, with their volume and which one is active. A device that isn't listed needs Spotify or spot open on it first.",
			nil,
		),
		metrics.ToolPlay: defineControl[PlayInput](
			metrics.ToolPlay,
			"Play music",
			"Plays songs, or one album, artist or playlist, in place of what is playing now. Without uris it resumes the paused song.",
			false,
			nil,
		),
		metrics.ToolPause: defineControl[DeviceInput](
			metrics.ToolPause,
			"Pause",
			"Pauses the music. Call play without uris to resume it.",
			true,
			nil,
		),
		metrics.ToolSkip: defineControl[SkipInput](
			metrics.ToolSkip,
			"Skip",
			"Skips to the next or previous song.",
			false,
			map[string][]any{"direction": enumOf(skipDirections())},
		),
		metrics.ToolSeek: defineControl[SeekInput](
			metrics.ToolSeek,
			"Seek",
			"Moves to a position in the current song. A position past its end starts the next song.",
			true,
			nil,
		),
		metrics.ToolSetVolume: defineControl[SetVolumeInput](
			metrics.ToolSetVolume,
			"Set the volume",
			"Sets the volume of a device, from 0 to 100. To turn it up or down by some amount, read volumePercent from get_now_playing first. Some devices, such as phones, don't allow it; list_devices says which do.",
			true,
			nil,
		),
		metrics.ToolSetShuffle: defineControl[SetShuffleInput](
			metrics.ToolSetShuffle,
			"Set shuffle",
			"Turns shuffle on or off.",
			true,
			nil,
		),
		metrics.ToolSetRepeat: defineControl[SetRepeatInput](
			metrics.ToolSetRepeat,
			"Set repeat",
			"Sets repeat to off, context (the album, artist or playlist) or track (the current song).",
			true,
			map[string][]any{"mode": enumOf(domain.RepeatModes())},
		),
		metrics.ToolAddToQueue: defineControl[AddToQueueInput](
			metrics.ToolAddToQueue,
			"Add to the queue",
			"Adds one song to the end of the queue without interrupting what is playing. Songs can't be removed from the queue.",
			false,
			nil,
		),
		metrics.ToolTransferPlayback: defineControl[TransferPlaybackInput](
			metrics.ToolTransferPlayback,
			"Move to another device",
			"Moves the music to another device and keeps it playing or paused as it was.",
			true,
			nil,
		),
	}
})
