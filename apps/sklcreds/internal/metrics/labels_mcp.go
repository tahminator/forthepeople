package metrics

type MCPTool int

const (
	ToolGetCredentials MCPTool = iota
)

func (t MCPTool) String() string {
	if t == ToolGetCredentials {
		return "get_credentials"
	}

	return "unknown"
}

func AllMCPTools() []MCPTool {
	return []MCPTool{ToolGetCredentials}
}
