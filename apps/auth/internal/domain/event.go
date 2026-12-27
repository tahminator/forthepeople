package domain

import (
	"time"
	"uuid"
)

type EventKind string

const (
	EventLogout        EventKind = "logout"
	EventAccessUpdated EventKind = "access_updated"
	EventAccessRemoved EventKind = "access_removed"
)

func (k EventKind) Valid() bool {
	switch k {
	case EventLogout, EventAccessUpdated, EventAccessRemoved:
		return true
	}

	return false
}

type Event struct {
	ID            uuid.UUID  `db:"id"`
	App           string     `db:"app"`
	Kind          EventKind  `db:"kind"`
	SessionID     *uuid.UUID `db:"session_id"`
	Email         *string    `db:"email"`
	IsAdmin       *bool      `db:"is_admin"`
	Attempts      int        `db:"attempts"`
	NextAttemptAt time.Time  `db:"next_attempt_at"`
}

func LogoutEvent(app string, sessionID uuid.UUID) Event {
	return Event{App: app, Kind: EventLogout, SessionID: &sessionID}
}

func AccessUpdatedEvent(app, email string, isAdmin bool) Event {
	return Event{App: app, Kind: EventAccessUpdated, Email: &email, IsAdmin: &isAdmin}
}

func AccessRemovedEvent(app, email string) Event {
	return Event{App: app, Kind: EventAccessRemoved, Email: &email}
}
