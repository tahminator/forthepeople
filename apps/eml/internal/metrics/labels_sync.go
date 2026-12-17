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

type ProviderKind int

const (
	ProviderKindGoogle ProviderKind = iota
	ProviderKindIMAP
)

func (k ProviderKind) String() string {
	switch k {
	case ProviderKindGoogle:
		return "google"
	case ProviderKindIMAP:
		return "imap"
	}

	return "unknown"
}

func allProviderKinds() []ProviderKind {
	return []ProviderKind{ProviderKindGoogle, ProviderKindIMAP}
}

type ProviderOperation int

const (
	ProviderOperationSync ProviderOperation = iota
	ProviderOperationBody
	ProviderOperationAttachment
	ProviderOperationModify
	ProviderOperationDelete
)

func (o ProviderOperation) String() string {
	switch o {
	case ProviderOperationSync:
		return "sync"
	case ProviderOperationBody:
		return "body"
	case ProviderOperationAttachment:
		return "attachment"
	case ProviderOperationModify:
		return "modify"
	case ProviderOperationDelete:
		return "delete"
	}

	return "unknown"
}

func allProviderOperations() []ProviderOperation {
	return []ProviderOperation{ProviderOperationSync, ProviderOperationBody, ProviderOperationAttachment, ProviderOperationModify, ProviderOperationDelete}
}
