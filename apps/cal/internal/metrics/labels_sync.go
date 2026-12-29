package metrics

type SyncTrigger int

const (
	SyncTriggerManual SyncTrigger = iota
	SyncTriggerScheduled
)

func (t SyncTrigger) String() string {
	switch t {
	case SyncTriggerManual:
		return "manual"
	case SyncTriggerScheduled:
		return "scheduled"
	}

	return "unknown"
}

func allSyncTriggers() []SyncTrigger {
	return []SyncTrigger{SyncTriggerManual, SyncTriggerScheduled}
}

type SyncOutcome int

const (
	SyncSuccess SyncOutcome = iota
	SyncNeedsReauth
	SyncError
	SyncThrottled
	SyncSkipped
)

func (o SyncOutcome) String() string {
	switch o {
	case SyncSuccess:
		return "success"
	case SyncNeedsReauth:
		return "needs_reauth"
	case SyncError:
		return "error"
	case SyncThrottled:
		return "throttled"
	case SyncSkipped:
		return "skipped"
	}

	return "unknown"
}

func allSyncOutcomes() []SyncOutcome {
	return []SyncOutcome{SyncSuccess, SyncNeedsReauth, SyncError, SyncThrottled, SyncSkipped}
}

type ProviderOperation int

const (
	ProviderOperationCalendars ProviderOperation = iota
	ProviderOperationSync
	ProviderOperationEvents
	ProviderOperationEvent
	ProviderOperationCreate
	ProviderOperationUpdate
	ProviderOperationDelete
	ProviderOperationRespond
	ProviderOperationFind
	ProviderOperationTasks
	ProviderOperationTaskWrite
)

func (o ProviderOperation) String() string {
	switch o {
	case ProviderOperationCalendars:
		return "calendars"
	case ProviderOperationSync:
		return "sync"
	case ProviderOperationEvents:
		return "events"
	case ProviderOperationEvent:
		return "event"
	case ProviderOperationCreate:
		return "create"
	case ProviderOperationUpdate:
		return "update"
	case ProviderOperationDelete:
		return "delete"
	case ProviderOperationRespond:
		return "respond"
	case ProviderOperationFind:
		return "find"
	case ProviderOperationTasks:
		return "tasks"
	case ProviderOperationTaskWrite:
		return "task_write"
	}

	return "unknown"
}

func allProviderOperations() []ProviderOperation {
	return []ProviderOperation{
		ProviderOperationCalendars,
		ProviderOperationSync,
		ProviderOperationEvents,
		ProviderOperationEvent,
		ProviderOperationCreate,
		ProviderOperationUpdate,
		ProviderOperationDelete,
		ProviderOperationRespond,
		ProviderOperationFind,
		ProviderOperationTasks,
		ProviderOperationTaskWrite,
	}
}
