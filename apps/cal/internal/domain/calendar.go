package domain

import (
	"time"
	"uuid"
)

type CalendarAccessRole string

const (
	CalendarAccessOwner          CalendarAccessRole = "owner"
	CalendarAccessWriter         CalendarAccessRole = "writer"
	CalendarAccessReader         CalendarAccessRole = "reader"
	CalendarAccessFreeBusyReader CalendarAccessRole = "freeBusyReader"
)

func (r CalendarAccessRole) Valid() bool {
	switch r {
	case CalendarAccessOwner, CalendarAccessWriter, CalendarAccessReader, CalendarAccessFreeBusyReader:
		return true
	}

	return false
}

func (r CalendarAccessRole) Writable() bool {
	return r == CalendarAccessOwner || r == CalendarAccessWriter
}

type Calendar struct {
	ID          uuid.UUID          `db:"id"`
	UserID      uuid.UUID          `db:"user_id"`
	AccountID   uuid.UUID          `db:"account_id"`
	ExternalID  string             `db:"external_id"`
	Name        string             `db:"name"`
	Description *string            `db:"description"`
	TimeZone    string             `db:"time_zone"`
	Color       string             `db:"color"`
	AccessRole  CalendarAccessRole `db:"access_role"`
	IsPrimary   bool               `db:"is_primary"`
	Visible     bool               `db:"visible"`
	Position    int                `db:"position"`
	SyncToken   *string            `db:"sync_token"`
	WindowStart *time.Time         `db:"window_start"`
	WindowEnd   *time.Time         `db:"window_end"`
	SyncedAt    *time.Time         `db:"synced_at"`
	CreatedAt   time.Time          `db:"created_at"`
}

type CalendarUpsert struct {
	ExternalID  string
	Name        string
	Description *string
	TimeZone    string
	Color       string
	AccessRole  CalendarAccessRole
	IsPrimary   bool
	Selected    bool
	Position    int
}

type CalendarUpdate struct {
	Visible *bool
}

type CalendarSyncState struct {
	SyncToken   *string
	WindowStart time.Time
	WindowEnd   time.Time
	SyncedAt    time.Time
}
