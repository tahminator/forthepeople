package domain

import (
	"time"
	"uuid"
)

type AttendeeStatus string

const (
	AttendeeStatusAccepted    AttendeeStatus = "accepted"
	AttendeeStatusDeclined    AttendeeStatus = "declined"
	AttendeeStatusTentative   AttendeeStatus = "tentative"
	AttendeeStatusNeedsAction AttendeeStatus = "needs-action"
)

func (s AttendeeStatus) Valid() bool {
	switch s {
	case AttendeeStatusAccepted, AttendeeStatusDeclined, AttendeeStatusTentative, AttendeeStatusNeedsAction:
		return true
	}

	return false
}

type EventStatus string

const (
	EventStatusConfirmed EventStatus = "confirmed"
	EventStatusTentative EventStatus = "tentative"
	EventStatusCancelled EventStatus = "cancelled"
)

func (s EventStatus) Valid() bool {
	switch s {
	case EventStatusConfirmed, EventStatusTentative, EventStatusCancelled:
		return true
	}

	return false
}

const (
	EventTypeDefault     = "default"
	EventTypeOutOfOffice = "outOfOffice"
)

type DeclineMode string

const (
	DeclineModeNone DeclineMode = "declineNone"
	DeclineModeAll  DeclineMode = "declineAllConflictingInvitations"
	DeclineModeNew  DeclineMode = "declineOnlyNewConflictingInvitations"
)

func (m DeclineMode) Valid() bool {
	switch m {
	case DeclineModeNone, DeclineModeAll, DeclineModeNew:
		return true
	}

	return false
}

type OutOfOffice struct {
	DeclineMode    DeclineMode
	DeclineMessage string
}

type Address struct {
	Name  string
	Email string
}

type Contact struct {
	Name  string `db:"name"`
	Email string `db:"email"`
}

type Attendee struct {
	Name      string
	Email     string
	Status    AttendeeStatus
	Optional  bool
	Organizer bool
	Self      bool
	Comment   string
}

type EventData struct {
	ExternalID              string          `db:"external_id"`
	ICalUID                 string          `db:"ical_uid"`
	RecurringEventID        *string         `db:"recurring_event_id"`
	Status                  EventStatus     `db:"status"`
	Summary                 string          `db:"summary"`
	Description             string          `db:"description"`
	Location                string          `db:"location"`
	Start                   time.Time       `db:"start_at"`
	End                     time.Time       `db:"end_at"`
	AllDay                  bool            `db:"all_day"`
	TimeZone                string          `db:"time_zone"`
	RecurrenceRule          string          `db:"recurrence_rule"`
	HTMLLink                string          `db:"html_link"`
	ConferenceURL           string          `db:"conference_url"`
	Organizer               *Address        `db:"organizer"`
	Attendees               []Attendee      `db:"attendees"`
	SelfStatus              *AttendeeStatus `db:"self_status"`
	GuestsCanSeeOtherGuests bool            `db:"guests_can_see_other_guests"`
	GuestsCanModify         bool            `db:"guests_can_modify"`
	Transparency            string          `db:"transparency"`
	EventType               string          `db:"event_type"`
	OutOfOffice             OutOfOffice
	ETag                    string     `db:"etag"`
	RemoteUpdatedAt         *time.Time `db:"remote_updated_at"`
}

func (e EventData) IsOutOfOffice() bool {
	return e.EventType == EventTypeOutOfOffice
}

func (e EventData) Recurring() bool {
	return e.RecurringEventID != nil || e.RecurrenceRule != ""
}

type Event struct {
	ID         uuid.UUID `db:"id"`
	UserID     uuid.UUID `db:"user_id"`
	AccountID  uuid.UUID `db:"account_id"`
	CalendarID uuid.UUID `db:"calendar_id"`
	EventData
	RemindedAt *time.Time `db:"reminded_at"`
	CreatedAt  time.Time  `db:"created_at"`
	UpdatedAt  time.Time  `db:"updated_at"`
}

type EventQuery struct {
	From          time.Time
	To            time.Time
	AccountID     *uuid.UUID
	CalendarID    *uuid.UUID
	IncludeHidden bool
}

type Guest struct {
	Name     string
	Email    string
	Optional bool
}

type EventFields struct {
	Summary                 string
	Description             string
	Location                string
	Start                   time.Time
	End                     time.Time
	AllDay                  bool
	TimeZone                string
	RecurrenceRule          string
	Guests                  []Guest
	GuestsCanSeeOtherGuests bool
	AddConference           bool
	EventType               string
	OutOfOffice             OutOfOffice
}

func (f EventFields) IsOutOfOffice() bool {
	return f.EventType == EventTypeOutOfOffice
}

type EventDraftMode string

const (
	EventDraftModeNew  EventDraftMode = "new"
	EventDraftModeEdit EventDraftMode = "edit"
)

func (m EventDraftMode) Valid() bool {
	return m == EventDraftModeNew || m == EventDraftModeEdit
}

type EditScope string

const (
	EditScopeInstance EditScope = "instance"
	EditScopeSeries   EditScope = "series"
)

func (s EditScope) Valid() bool {
	return s == EditScopeInstance || s == EditScopeSeries
}

type EventDraft struct {
	ID          uuid.UUID
	UserID      uuid.UUID
	CalendarID  *uuid.UUID
	EventID     *uuid.UUID
	Mode        EventDraftMode
	Scope       EditScope
	Fields      EventFields
	SendUpdates bool
	Version     int
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
