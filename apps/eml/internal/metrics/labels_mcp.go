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
	ToolGetAttachment
	ToolListDrafts
	ToolGetDraft
	ToolDeleteDraft
	ToolUpdateThreads
	ToolCreateAttachmentUpload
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
	case ToolGetAttachment:
		return "get_attachment"
	case ToolListDrafts:
		return "list_drafts"
	case ToolGetDraft:
		return "get_draft"
	case ToolDeleteDraft:
		return "delete_draft"
	case ToolUpdateThreads:
		return "update_threads"
	case ToolCreateAttachmentUpload:
		return "create_attachment_upload"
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
		ToolGetAttachment,
		ToolListDrafts,
		ToolGetDraft,
		ToolDeleteDraft,
		ToolUpdateThreads,
		ToolCreateAttachmentUpload,
	}
}
