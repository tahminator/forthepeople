package metrics

type MCPTool int

const (
	ToolGetNowPlaying MCPTool = iota
	ToolSearchMusic
	ToolListDevices
	ToolPlay
	ToolPause
	ToolSkip
	ToolSeek
	ToolSetVolume
	ToolSetShuffle
	ToolSetRepeat
	ToolAddToQueue
	ToolTransferPlayback
)

func (t MCPTool) String() string {
	switch t {
	case ToolGetNowPlaying:
		return "get_now_playing"
	case ToolSearchMusic:
		return "search_music"
	case ToolListDevices:
		return "list_devices"
	case ToolPlay:
		return "play"
	case ToolPause:
		return "pause"
	case ToolSkip:
		return "skip"
	case ToolSeek:
		return "seek"
	case ToolSetVolume:
		return "set_volume"
	case ToolSetShuffle:
		return "set_shuffle"
	case ToolSetRepeat:
		return "set_repeat"
	case ToolAddToQueue:
		return "add_to_queue"
	case ToolTransferPlayback:
		return "transfer_playback"
	}

	return "unknown"
}

func AllMCPTools() []MCPTool {
	return []MCPTool{
		ToolGetNowPlaying,
		ToolSearchMusic,
		ToolListDevices,
		ToolPlay,
		ToolPause,
		ToolSkip,
		ToolSeek,
		ToolSetVolume,
		ToolSetShuffle,
		ToolSetRepeat,
		ToolAddToQueue,
		ToolTransferPlayback,
	}
}
