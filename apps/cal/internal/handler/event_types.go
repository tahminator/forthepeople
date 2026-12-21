package handler

import (
	"time"
	"uuid"

	"github.com/tahminator/forthepeople/apps/cal/internal/domain"
	"github.com/tahminator/forthepeople/apps/cal/internal/service"
)

type Address struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

type Attendee struct {
	Name      string `json:"name"`
	Email     string `json:"email"`
	Status    string `json:"status" enum:"accepted,declined,tentative,needs-action"`
	Optional  bool   `json:"optional"`
	Organizer bool   `json:"organizer"`
	Self      bool   `json:"self"`
	Comment   string `json:"comment,omitempty"`
}

type Event struct {
	ID                      string       `json:"id" doc:"UUID, or empty for a live-only event outside the stored window"`
	AccountID               uuid.UUID    `json:"accountId"`
	CalendarID              uuid.UUID    `json:"calendarId"`
	ExternalID              string       `json:"externalId"`
	ICalUID                 string       `json:"icalUid"`
	Status                  string       `json:"status" enum:"confirmed,tentative,cancelled"`
	Summary                 string       `json:"summary"`
	Description             string       `json:"description"`
	Location                string       `json:"location"`
	Start                   time.Time    `json:"start"`
	End                     time.Time    `json:"end"`
	AllDay                  bool         `json:"allDay"`
	TimeZone                string       `json:"timezone"`
	IsRecurring             bool         `json:"isRecurring"`
	Recurrence              string       `json:"recurrence"`
	RecurrenceRule          string       `json:"recurrenceRule"`
	HTMLLink                string       `json:"htmlLink"`
	ConferenceURL           string       `json:"conferenceUrl"`
	Organizer               *Address     `json:"organizer,omitempty" required:"false"`
	Attendees               []Attendee   `json:"attendees" nullable:"false"`
	SelfStatus              *string      `json:"selfStatus,omitempty" enum:"accepted,declined,tentative,needs-action" required:"false"`
	GuestsCanSeeOtherGuests bool         `json:"guestsCanSeeOtherGuests"`
	Transparency            string       `json:"transparency" enum:"opaque,transparent"`
	EventType               string       `json:"eventType" enum:"default,outOfOffice,focusTime,workingLocation,birthday,fromGmail"`
	OutOfOffice             *OutOfOffice `json:"outOfOffice,omitempty" required:"false"`
}

type OutOfOffice struct {
	DeclineMode    string `json:"declineMode" enum:"declineNone,declineAllConflictingInvitations,declineOnlyNewConflictingInvitations"`
	DeclineMessage string `json:"declineMessage"`
}

func newOutOfOffice(event domain.Event) *OutOfOffice {
	if !event.IsOutOfOffice() {
		return nil
	}

	mode := event.OutOfOffice.DeclineMode
	if !mode.Valid() {
		mode = domain.DeclineModeNone
	}

	return &OutOfOffice{DeclineMode: string(mode), DeclineMessage: event.OutOfOffice.DeclineMessage}
}

func newEvent(event domain.Event) Event {
	id := ""
	if event.ID != (uuid.UUID{}) {
		id = event.ID.String()
	}

	var organizer *Address
	if event.Organizer != nil {
		organizer = &Address{Name: event.Organizer.Name, Email: event.Organizer.Email}
	}

	attendees := make([]Attendee, 0, len(event.Attendees))
	for _, attendee := range event.Attendees {
		attendees = append(attendees, Attendee{
			Name:      attendee.Name,
			Email:     attendee.Email,
			Status:    string(attendee.Status),
			Optional:  attendee.Optional,
			Organizer: attendee.Organizer,
			Self:      attendee.Self,
			Comment:   attendee.Comment,
		})
	}

	var selfStatus *string
	if event.SelfStatus != nil {
		selfStatus = new(string(*event.SelfStatus))
	}

	return Event{
		ID:                      id,
		AccountID:               event.AccountID,
		CalendarID:              event.CalendarID,
		ExternalID:              event.ExternalID,
		ICalUID:                 event.ICalUID,
		Status:                  string(event.Status),
		Summary:                 event.Summary,
		Description:             event.Description,
		Location:                event.Location,
		Start:                   event.Start.UTC(),
		End:                     event.End.UTC(),
		AllDay:                  event.AllDay,
		TimeZone:                event.TimeZone,
		IsRecurring:             event.Recurring(),
		Recurrence:              service.RecurrenceText(event.RecurrenceRule),
		RecurrenceRule:          event.RecurrenceRule,
		HTMLLink:                event.HTMLLink,
		ConferenceURL:           event.ConferenceURL,
		Organizer:               organizer,
		Attendees:               attendees,
		SelfStatus:              selfStatus,
		GuestsCanSeeOtherGuests: event.GuestsCanSeeOtherGuests,
		Transparency:            event.Transparency,
		EventType:               event.EventType,
		OutOfOffice:             newOutOfOffice(event),
	}
}

type EventList struct {
	Items []Event   `json:"items" nullable:"false"`
	From  time.Time `json:"from"`
	To    time.Time `json:"to"`
}

type EventListOutput struct {
	Body EventList
}

type EventSearchPage struct {
	Items      []Event `json:"items" nullable:"false"`
	NextCursor *string `json:"nextCursor,omitempty"`
}

type EventSearchOutput struct {
	Body EventSearchPage
}

type EventOutput struct {
	Body Event
}

type ListEventsInput struct {
	From     string `query:"from" required:"true" format:"date-time"`
	To       string `query:"to" required:"true" format:"date-time"`
	Account  string `query:"account" doc:"Account UUID or all"`
	Calendar string `query:"calendar" doc:"Calendar UUID"`
}

type SearchEventsInput struct {
	Q       string `query:"q" maxLength:"500"`
	Account string `query:"account" doc:"Account UUID or all"`
	Past    bool   `query:"past"`
	TZ      string `query:"tz" doc:"IANA time zone for before: and after: filters"`
	Cursor  string `query:"cursor"`
}

type EventPathInput struct {
	EventID string `path:"eventId" format:"uuid"`
}

type OpenEventBody struct {
	CalendarID uuid.UUID `json:"calendarId"`
	ExternalID string    `json:"externalId" minLength:"1"`
}

type OpenEventInput struct {
	Body OpenEventBody
}

type DeleteEventInput struct {
	EventPathInput
	Scope  string `query:"scope" enum:"instance,series" required:"false"`
	Notify bool   `query:"notify" default:"true"`
}

type RespondEventBody struct {
	Status  string `json:"status" enum:"accepted,tentative,declined"`
	Comment string `json:"comment,omitempty" maxLength:"1000" doc:"Optional note sent to the organizer with the response"`
}

type RespondEventInput struct {
	EventPathInput
	Body RespondEventBody
}
