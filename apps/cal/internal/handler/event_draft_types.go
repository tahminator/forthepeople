package handler

import (
	"time"
	"uuid"

	"github.com/tahminator/forthepeople/apps/cal/internal/domain"
)

type Guest struct {
	Name     string `json:"name"`
	Email    string `json:"email" minLength:"3" maxLength:"320"`
	Optional bool   `json:"optional"`
}

type EventDraft struct {
	ID                      uuid.UUID  `json:"id"`
	Mode                    string     `json:"mode" enum:"new,edit"`
	Scope                   string     `json:"scope" enum:"instance,series"`
	EventID                 *uuid.UUID `json:"eventId,omitempty"`
	CalendarID              *uuid.UUID `json:"calendarId,omitempty"`
	Summary                 string     `json:"summary"`
	Description             string     `json:"description"`
	Location                string     `json:"location"`
	Start                   time.Time  `json:"start"`
	End                     time.Time  `json:"end"`
	AllDay                  bool       `json:"allDay"`
	TimeZone                string     `json:"timeZone"`
	RecurrenceRule          string     `json:"recurrenceRule"`
	Guests                  []Guest    `json:"guests" nullable:"false"`
	GuestsCanSeeOtherGuests bool       `json:"guestsCanSeeOtherGuests"`
	AddConference           bool       `json:"addConference"`
	SendUpdates             bool       `json:"sendUpdates"`
	EventType               string     `json:"eventType" enum:"default,outOfOffice"`
	DeclineMode             string     `json:"declineMode" enum:",declineNone,declineAllConflictingInvitations,declineOnlyNewConflictingInvitations"`
	DeclineMessage          string     `json:"declineMessage"`
	Version                 int        `json:"version"`
	UpdatedAt               time.Time  `json:"updatedAt"`
}

func newEventDraft(draft domain.EventDraft) EventDraft {
	guests := make([]Guest, 0, len(draft.Fields.Guests))
	for _, guest := range draft.Fields.Guests {
		guests = append(guests, Guest{
			Name:     guest.Name,
			Email:    guest.Email,
			Optional: guest.Optional,
		})
	}

	return EventDraft{
		ID:                      draft.ID,
		Mode:                    string(draft.Mode),
		Scope:                   string(draft.Scope),
		EventID:                 draft.EventID,
		CalendarID:              draft.CalendarID,
		Summary:                 draft.Fields.Summary,
		Description:             draft.Fields.Description,
		Location:                draft.Fields.Location,
		Start:                   draft.Fields.Start.UTC(),
		End:                     draft.Fields.End.UTC(),
		AllDay:                  draft.Fields.AllDay,
		TimeZone:                draft.Fields.TimeZone,
		RecurrenceRule:          draft.Fields.RecurrenceRule,
		Guests:                  guests,
		GuestsCanSeeOtherGuests: draft.Fields.GuestsCanSeeOtherGuests,
		AddConference:           draft.Fields.AddConference,
		SendUpdates:             draft.SendUpdates,
		EventType:               draftEventType(draft.Fields.EventType),
		DeclineMode:             string(draft.Fields.OutOfOffice.DeclineMode),
		DeclineMessage:          draft.Fields.OutOfOffice.DeclineMessage,
		Version:                 draft.Version,
		UpdatedAt:               draft.UpdatedAt,
	}
}

func draftEventType(eventType string) string {
	if eventType == domain.EventTypeOutOfOffice {
		return domain.EventTypeOutOfOffice
	}

	return domain.EventTypeDefault
}

type EventDraftPage struct {
	Items      []EventDraft `json:"items" nullable:"false"`
	NextCursor *string      `json:"nextCursor,omitempty"`
}

type EventDraftPageOutput struct {
	Body EventDraftPage
}

type EventDraftOutput struct {
	Body EventDraft
}

type ListDraftsInput struct {
	Cursor string `query:"cursor"`
}

type DraftPathInput struct {
	DraftID string `path:"draftId" format:"uuid"`
}

type CreateDraftBody struct {
	Mode       string     `json:"mode,omitempty" enum:"new,edit" required:"false"`
	CalendarID *uuid.UUID `json:"calendarId,omitempty" required:"false"`
	EventID    *uuid.UUID `json:"eventId,omitempty" required:"false"`
	Scope      string     `json:"scope,omitempty" enum:"instance,series" required:"false"`
	Start      *time.Time `json:"start,omitempty" required:"false"`
	End        *time.Time `json:"end,omitempty" required:"false"`
	AllDay     bool       `json:"allDay,omitempty" required:"false"`
	TimeZone   string     `json:"timeZone,omitempty" maxLength:"100" required:"false"`
	EventType  string     `json:"eventType,omitempty" enum:"default,outOfOffice" required:"false"`
}

type CreateDraftInput struct {
	Body CreateDraftBody
}

type UpdateDraftBody struct {
	CalendarID              *uuid.UUID `json:"calendarId,omitempty" required:"false"`
	Scope                   string     `json:"scope" enum:"instance,series"`
	Summary                 string     `json:"summary" maxLength:"1000"`
	Description             string     `json:"description" maxLength:"8192"`
	Location                string     `json:"location" maxLength:"1000"`
	Start                   time.Time  `json:"start"`
	End                     time.Time  `json:"end"`
	AllDay                  bool       `json:"allDay"`
	TimeZone                string     `json:"timeZone" minLength:"1" maxLength:"100"`
	RecurrenceRule          string     `json:"recurrenceRule" maxLength:"500"`
	Guests                  []Guest    `json:"guests" nullable:"false" maxItems:"100"`
	GuestsCanSeeOtherGuests bool       `json:"guestsCanSeeOtherGuests"`
	AddConference           bool       `json:"addConference"`
	SendUpdates             bool       `json:"sendUpdates"`
	DeclineMode             string     `json:"declineMode,omitempty" enum:"declineNone,declineAllConflictingInvitations,declineOnlyNewConflictingInvitations" required:"false"`
	DeclineMessage          string     `json:"declineMessage,omitempty" maxLength:"1000" required:"false"`
	Version                 int        `json:"version" minimum:"1"`
}

type UpdateDraftInput struct {
	DraftPathInput
	Body UpdateDraftBody
}
