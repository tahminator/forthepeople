package mcpserver

import (
	"sync"

	"github.com/tahminator/forthepeople/apps/spot/internal/domain"
	"github.com/tahminator/forthepeople/apps/spot/internal/metrics"
	"github.com/tahminator/forthepeople/internal/mcpkit"
)

var Definitions = sync.OnceValue(func() map[metrics.MCPTool]mcpkit.ToolDefinition {
	return map[metrics.MCPTool]mcpkit.ToolDefinition{
		metrics.ToolGetNowPlaying: mcpkit.Define[EmptyInput, NowPlayingOutput](
			metrics.ToolGetNowPlaying,
			"Get what is playing",
			"Returns the song on the person's Spotify player, with its artists, album, link, position and the device it plays on, and whether it is playing or paused. nothingPlaying is true when no device has a song.",
			domain.ScopeRead,
			true,
			nil,
		),
	}
})
