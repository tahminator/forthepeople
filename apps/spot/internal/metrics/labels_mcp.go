package metrics

type MCPTool int

const (
	ToolGetNowPlaying MCPTool = iota
)

func (t MCPTool) String() string {
	if t == ToolGetNowPlaying {
		return "get_now_playing"
	}

	return "unknown"
}

func AllMCPTools() []MCPTool {
	return []MCPTool{ToolGetNowPlaying}
}
