package mcpserver

import (
	"context"
	"time"

	"github.com/tahminator/forthepeople/apps/cal/internal/domain"
	"github.com/tahminator/forthepeople/internal/mcpkit"
)

type EmptyInput struct{}

type AccountOutput struct {
	ID          string  `json:"id"`
	Email       string  `json:"email"`
	DisplayName *string `json:"display_name,omitempty"`
	Color       string  `json:"color"`
	Status      string  `json:"status"`
	IsDefault   bool    `json:"is_default"`
}

type ListAccountsOutput struct {
	Accounts []AccountOutput `json:"accounts"`
}

type CalendarOutput struct {
	ID         string `json:"id"`
	AccountID  string `json:"account_id"`
	Name       string `json:"name"`
	TimeZone   string `json:"time_zone"`
	Color      string `json:"color"`
	AccessRole string `json:"access_role"`
	IsPrimary  bool   `json:"is_primary"`
	Visible    bool   `json:"visible"`
	Writable   bool   `json:"writable"`
}

type ListCalendarsOutput struct {
	Calendars []CalendarOutput `json:"calendars"`
}

type ListEventsInput struct {
	From       string `json:"from" jsonschema:"Start instant (RFC3339 or YYYY-MM-DD)"`
	To         string `json:"to" jsonschema:"Exclusive end instant (RFC3339 or YYYY-MM-DD), at most 92 days after from"`
	AccountID  string `json:"account_id,omitempty" jsonschema:"Optional account UUID"`
	CalendarID string `json:"calendar_id,omitempty" jsonschema:"Optional calendar UUID"`
}

type SearchEventsInput struct {
	Query     string `json:"query" jsonschema:"Search query using words and operators (with:, calendar:, is:invite, has:meet, after:, before:)"`
	AccountID string `json:"account_id,omitempty" jsonschema:"Optional account UUID"`
	Past      bool   `json:"past,omitempty" jsonschema:"Include past events when true"`
	Cursor    string `json:"cursor,omitempty" jsonschema:"Opaque cursor returned by a previous search_events call"`
}

type GetEventInput struct {
	EventID string `json:"event_id" jsonschema:"Event UUID"`
}

type EventAttendeeOutput struct {
	Name      string `json:"name,omitempty"`
	Email     string `json:"email"`
	Status    string `json:"status"`
	Optional  bool   `json:"optional,omitempty"`
	Organizer bool   `json:"organizer,omitempty"`
	Self      bool   `json:"self,omitempty"`
}

type EventOutput struct {
	ID             string                `json:"id,omitempty"`
	AccountID      string                `json:"account_id"`
	CalendarID     string                `json:"calendar_id"`
	Status         string                `json:"status"`
	Summary        string                `json:"summary"`
	Description    string                `json:"description,omitempty"`
	Location       string                `json:"location,omitempty"`
	Start          time.Time             `json:"start"`
	End            time.Time             `json:"end"`
	AllDay         bool                  `json:"all_day"`
	TimeZone       string                `json:"time_zone"`
	RecurrenceRule string                `json:"recurrence_rule,omitempty"`
	ConferenceURL  string                `json:"conference_url,omitempty"`
	SelfStatus     *string               `json:"self_status,omitempty"`
	Attendees      []EventAttendeeOutput `json:"attendees"`
}

type ListEventsOutput struct {
	Notice string        `json:"notice"`
	Events []EventOutput `json:"events"`
}

type SearchEventsOutput struct {
	Notice     string        `json:"notice"`
	Events     []EventOutput `json:"events"`
	NextCursor *string       `json:"next_cursor,omitempty"`
}

type GetEventOutput struct {
	Notice string      `json:"notice"`
	Event  EventOutput `json:"event"`
}

func (t *toolset) listAccounts(ctx context.Context, _ EmptyInput) (ListAccountsOutput, error) {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	accounts, err := t.deps.Accounts.List(ctx, t.user())
	if err != nil {
		return ListAccountsOutput{}, err
	}

	out := make([]AccountOutput, 0, len(accounts))
	for _, account := range accounts {
		out = append(out, AccountOutput{
			ID:          account.ID.String(),
			Email:       account.Email,
			DisplayName: account.DisplayName,
			Color:       string(account.Color),
			Status:      string(account.Status),
			IsDefault:   account.IsDefault,
		})
	}

	return ListAccountsOutput{Accounts: out}, nil
}

func (t *toolset) listCalendars(ctx context.Context, _ EmptyInput) (ListCalendarsOutput, error) {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	calendars, err := t.deps.Calendars.List(ctx, t.user())
	if err != nil {
		return ListCalendarsOutput{}, err
	}

	out := make([]CalendarOutput, 0, len(calendars))
	for _, cal := range calendars {
		out = append(out, CalendarOutput{
			ID:         cal.ID.String(),
			AccountID:  cal.AccountID.String(),
			Name:       cal.Name,
			TimeZone:   cal.TimeZone,
			Color:      cal.Color,
			AccessRole: string(cal.AccessRole),
			IsPrimary:  cal.IsPrimary,
			Visible:    cal.Visible,
			Writable:   cal.AccessRole.Writable(),
		})
	}

	return ListCalendarsOutput{Calendars: out}, nil
}

func (t *toolset) listEvents(ctx context.Context, input ListEventsInput) (ListEventsOutput, error) {
	from, err := parseInstant("from", input.From, false)
	if err != nil {
		return ListEventsOutput{}, err
	}

	to, err := parseInstant("to", input.To, true)
	if err != nil {
		return ListEventsOutput{}, err
	}

	if !to.After(from) {
		return ListEventsOutput{}, mcpkit.InvalidParams("to must be after from")
	}

	if to.Sub(from) > maxRangeDays*24*time.Hour {
		return ListEventsOutput{}, mcpkit.InvalidParams("range must be at most %d days", maxRangeDays)
	}

	accountID, err := parseOptionalID("account_id", input.AccountID)
	if err != nil {
		return ListEventsOutput{}, err
	}

	calendarID, err := parseOptionalID("calendar_id", input.CalendarID)
	if err != nil {
		return ListEventsOutput{}, err
	}

	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	events, err := t.deps.Events.Range(ctx, t.user(), from, to, accountID, calendarID)
	if err != nil {
		return ListEventsOutput{}, err
	}

	return ListEventsOutput{Notice: untrustedNotice, Events: toEventOutputs(events)}, nil
}

func (t *toolset) searchEvents(ctx context.Context, input SearchEventsInput) (SearchEventsOutput, error) {
	query, err := validateSearchQuery(input.Query)
	if err != nil {
		return SearchEventsOutput{}, err
	}

	accountID, err := parseOptionalID("account_id", input.AccountID)
	if err != nil {
		return SearchEventsOutput{}, err
	}

	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	page, err := t.deps.Events.Search(ctx, t.user(), SearchRequest{
		AccountID: accountID,
		Query:     query,
		Past:      input.Past,
		Cursor:    input.Cursor,
	})
	if err != nil {
		return SearchEventsOutput{}, err
	}

	return SearchEventsOutput{
		Notice:     untrustedNotice,
		Events:     toEventOutputs(page.Items),
		NextCursor: page.NextCursor,
	}, nil
}

func (t *toolset) getEvent(ctx context.Context, input GetEventInput) (GetEventOutput, error) {
	eventID, err := parseID("event_id", input.EventID)
	if err != nil {
		return GetEventOutput{}, err
	}

	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	event, err := t.deps.Events.Find(ctx, t.user(), eventID)
	if err != nil {
		return GetEventOutput{}, err
	}

	return GetEventOutput{Notice: untrustedNotice, Event: toEventOutput(event)}, nil
}

func toEventOutputs(events []domain.Event) []EventOutput {
	out := make([]EventOutput, 0, len(events))
	for _, ev := range events {
		out = append(out, toEventOutput(ev))
	}

	return out
}

func toEventOutput(event domain.Event) EventOutput {
	id := ""
	if event.ID != uuidZero {
		id = event.ID.String()
	}

	attendees := make([]EventAttendeeOutput, 0, len(event.Attendees))
	for _, attendee := range event.Attendees {
		attendees = append(attendees, EventAttendeeOutput{
			Name:      attendee.Name,
			Email:     attendee.Email,
			Status:    string(attendee.Status),
			Optional:  attendee.Optional,
			Organizer: attendee.Organizer,
			Self:      attendee.Self,
		})
	}

	var selfStatus *string
	if event.SelfStatus != nil {
		value := string(*event.SelfStatus)
		selfStatus = &value
	}

	return EventOutput{
		ID:             id,
		AccountID:      event.AccountID.String(),
		CalendarID:     event.CalendarID.String(),
		Status:         string(event.Status),
		Summary:        event.Summary,
		Description:    event.Description,
		Location:       event.Location,
		Start:          event.Start.UTC(),
		End:            event.End.UTC(),
		AllDay:         event.AllDay,
		TimeZone:       event.TimeZone,
		RecurrenceRule: event.RecurrenceRule,
		ConferenceURL:  event.ConferenceURL,
		SelfStatus:     selfStatus,
		Attendees:      attendees,
	}
}
