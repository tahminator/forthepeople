package domain

import "uuid"

type EventDraftUpdate struct {
	CalendarID  *uuid.UUID
	Scope       EditScope
	Fields      EventFields
	SendUpdates bool
}
