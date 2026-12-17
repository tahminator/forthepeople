package metrics

type MCPTool int

const (
	ToolListAccounts MCPTool = iota
	ToolListCalendars
	ToolListEvents
	ToolSearchEvents
	ToolGetEvent
	ToolCreateEventDraft
	ToolUpdateEventDraft
	ToolCreateEvent
	ToolUpdateEvent
	ToolRespondToEvent
)

func (t MCPTool) String() string {
	switch t {
	case ToolListAccounts:
		return "list_accounts"
	case ToolListCalendars:
		return "list_calendars"
	case ToolListEvents:
		return "list_events"
	case ToolSearchEvents:
		return "search_events"
	case ToolGetEvent:
		return "get_event"
	case ToolCreateEventDraft:
		return "create_event_draft"
	case ToolUpdateEventDraft:
		return "update_event_draft"
	case ToolCreateEvent:
		return "create_event"
	case ToolUpdateEvent:
		return "update_event"
	case ToolRespondToEvent:
		return "respond_to_event"
	}

	return "unknown"
}

func AllMCPTools() []MCPTool {
	return []MCPTool{
		ToolListAccounts,
		ToolListCalendars,
		ToolListEvents,
		ToolSearchEvents,
		ToolGetEvent,
		ToolCreateEventDraft,
		ToolUpdateEventDraft,
		ToolCreateEvent,
		ToolUpdateEvent,
		ToolRespondToEvent,
	}
}
