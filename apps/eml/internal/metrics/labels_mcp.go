package metrics

type MCPTool int

const (
	ToolListMailboxes MCPTool = iota
	ToolSearchMessages
	ToolGetThread
	ToolUnreadCounts
	ToolCreateDraft
	ToolUpdateDraft
	ToolSendEmail
	ToolSendDraft
	ToolUnsubscribe
)

func (t MCPTool) String() string {
	switch t {
	case ToolListMailboxes:
		return "list_mailboxes"
	case ToolSearchMessages:
		return "search_messages"
	case ToolGetThread:
		return "get_thread"
	case ToolUnreadCounts:
		return "unread_counts"
	case ToolCreateDraft:
		return "create_draft"
	case ToolUpdateDraft:
		return "update_draft"
	case ToolSendEmail:
		return "send_email"
	case ToolSendDraft:
		return "send_draft"
	case ToolUnsubscribe:
		return "unsubscribe"
	}

	return "unknown"
}

func AllMCPTools() []MCPTool {
	return []MCPTool{
		ToolListMailboxes,
		ToolSearchMessages,
		ToolGetThread,
		ToolUnreadCounts,
		ToolCreateDraft,
		ToolUpdateDraft,
		ToolSendEmail,
		ToolSendDraft,
		ToolUnsubscribe,
	}
}
