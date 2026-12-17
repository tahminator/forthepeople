package domain

import (
	"time"
	"uuid"
)

type EventSearch struct {
	Text            []string
	ExcludeText     []string
	With            []string
	ExcludeWith     []string
	Title           []string
	ExcludeTitle    []string
	Where           []string
	ExcludeWhere    []string
	Calendar        []string
	ExcludeCalendar []string
	Status          []AttendeeStatus
	ExcludeStatus   []AttendeeStatus
	Recurring       *bool
	AllDay          *bool
	HasConference   *bool
	After           *time.Time
	Before          *time.Time
}

func (s EventSearch) Dated() bool {
	return s.After != nil || s.Before != nil
}

type ICalEvent struct {
	Event        Event
	AccountEmail string
}

type EventSearchQuery struct {
	Search    EventSearch
	AccountID *uuid.UUID
	Past      bool
	Now       time.Time
	Cursor    *EventCursor
	Limit     int
}
