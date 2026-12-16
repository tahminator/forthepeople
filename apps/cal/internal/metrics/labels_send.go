package metrics

type EventWriteOperation int

const (
	EventWriteCreate EventWriteOperation = iota
	EventWriteUpdate
	EventWriteDelete
	EventWriteRespond
)

func (o EventWriteOperation) String() string {
	switch o {
	case EventWriteCreate:
		return "create"
	case EventWriteUpdate:
		return "update"
	case EventWriteDelete:
		return "delete"
	case EventWriteRespond:
		return "respond"
	}

	return "unknown"
}

func allEventWriteOperations() []EventWriteOperation {
	return []EventWriteOperation{EventWriteCreate, EventWriteUpdate, EventWriteDelete, EventWriteRespond}
}

type EventWriteOutcome int

const (
	EventWriteOutcomeSuccess EventWriteOutcome = iota
	EventWriteOutcomeError
)

func (o EventWriteOutcome) String() string {
	switch o {
	case EventWriteOutcomeSuccess:
		return "success"
	case EventWriteOutcomeError:
		return "error"
	}

	return "unknown"
}

func allEventWriteOutcomes() []EventWriteOutcome {
	return []EventWriteOutcome{EventWriteOutcomeSuccess, EventWriteOutcomeError}
}
