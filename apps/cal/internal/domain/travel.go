package domain

import (
	"time"
	"uuid"
)

type TravelMode string

const (
	TravelModeSubway  TravelMode = "subway"
	TravelModeTransit TravelMode = "transit"
	TravelModeDrive   TravelMode = "drive"
	TravelModeWalk    TravelMode = "walk"
	TravelModeBike    TravelMode = "bike"
	TravelModeOff     TravelMode = "off"
)

func (m TravelMode) Valid() bool {
	switch m {
	case TravelModeSubway, TravelModeTransit, TravelModeDrive, TravelModeWalk, TravelModeBike, TravelModeOff:
		return true
	}

	return false
}

type TripStatus string

const (
	TripStatusReady       TripStatus = "ready"
	TripStatusNoRoute     TripStatus = "no-route"
	TripStatusNeedsHome   TripStatus = "needs-home"
	TripStatusNotRoutable TripStatus = "not-routable"
	TripStatusOff         TripStatus = "off"
	TripStatusOnline      TripStatus = "online"
	TripStatusPending     TripStatus = "pending"
	TripStatusUnavailable TripStatus = "unavailable"
)

type TravelSettings struct {
	LeaveMinutes *int
	Mode         TravelMode
	HomeAddress  string
}

type TripSource struct {
	Event    Event
	Override *TravelMode
	Settings TravelSettings
	Route    *TripRoute
}

type TripRoute struct {
	Seconds  *int
	Origin   string
	Location string
	Start    time.Time
	Mode     TravelMode
	At       time.Time
}

type Trip struct {
	EventID  uuid.UUID
	Override *TravelMode
	Mode     TravelMode
	Status   TripStatus
	Route    *TripRoute
}

func (t Trip) LeaveAt() *time.Time {
	if t.Route == nil || t.Route.Seconds == nil {
		return nil
	}

	leave := t.Route.Start.Add(-time.Duration(*t.Route.Seconds) * time.Second)

	return &leave
}

type LeaveClaim struct {
	Event        Event
	Route        TripRoute
	Send         bool
	AccountEmail string
	ShowPreviews bool
	LeaveMinutes int
}

type PlaceSuggestion struct {
	Text          string
	MainText      string
	SecondaryText string
}
