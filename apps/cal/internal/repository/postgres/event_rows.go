package postgres

import (
	"time"
	"uuid"

	"github.com/tahminator/forthepeople/apps/cal/internal/domain"
)

type organizerJSON struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

func newOrganizer(address *domain.Address) *organizerJSON {
	if address == nil {
		return nil
	}

	return &organizerJSON{Name: address.Name, Email: address.Email}
}

func (o *organizerJSON) domain() *domain.Address {
	if o == nil {
		return nil
	}

	return &domain.Address{Name: o.Name, Email: o.Email}
}

type attendeeJSON struct {
	Name      string `json:"name"`
	Email     string `json:"email"`
	Status    string `json:"status"`
	Optional  bool   `json:"optional"`
	Organizer bool   `json:"organizer"`
	Self      bool   `json:"self"`
	Comment   string `json:"comment,omitempty"`
}

type attendeeList []attendeeJSON

func newAttendeeList(attendees []domain.Attendee) attendeeList {
	list := make(attendeeList, 0, len(attendees))

	for _, attendee := range attendees {
		list = append(list, attendeeJSON{
			Name:      attendee.Name,
			Email:     attendee.Email,
			Status:    string(attendee.Status),
			Optional:  attendee.Optional,
			Organizer: attendee.Organizer,
			Self:      attendee.Self,
			Comment:   attendee.Comment,
		})
	}

	return list
}

func (l attendeeList) domain() []domain.Attendee {
	attendees := make([]domain.Attendee, 0, len(l))

	for _, attendee := range l {
		attendees = append(attendees, domain.Attendee{
			Name:      attendee.Name,
			Email:     attendee.Email,
			Status:    domain.AttendeeStatus(attendee.Status),
			Optional:  attendee.Optional,
			Organizer: attendee.Organizer,
			Self:      attendee.Self,
			Comment:   attendee.Comment,
		})
	}

	return attendees
}

type guestJSON struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Optional bool   `json:"optional"`
}

type guestList []guestJSON

func newGuestList(guests []domain.Guest) guestList {
	list := make(guestList, 0, len(guests))

	for _, guest := range guests {
		list = append(list, guestJSON{Name: guest.Name, Email: guest.Email, Optional: guest.Optional})
	}

	return list
}

func (l guestList) domain() []domain.Guest {
	guests := make([]domain.Guest, 0, len(l))

	for _, guest := range l {
		guests = append(guests, domain.Guest{Name: guest.Name, Email: guest.Email, Optional: guest.Optional})
	}

	return guests
}

const eventColumns = `
    e.id,
    e.user_id,
    e.account_id,
    e.calendar_id,
    e.external_id,
    e.ical_uid,
    e.recurring_event_id,
    e.status,
    e.summary,
    e.description,
    e.location,
    e.start_at,
    e.end_at,
    e.all_day,
    e.time_zone,
    e.recurrence_rule,
    e.html_link,
    e.conference_url,
    e.organizer,
    e.attendees,
    e.self_status,
    e.guests_can_see_other_guests,
    e.guests_can_modify,
    e.transparency,
    e.event_type,
    e.out_of_office_decline_mode,
    e.out_of_office_decline_message,
    e.etag,
    e.remote_updated_at,
    e.reminded_at,
    e.created_at,
    e.updated_at`

type eventRow struct {
	ID                      uuid.UUID              `db:"id"`
	UserID                  uuid.UUID              `db:"user_id"`
	AccountID               uuid.UUID              `db:"account_id"`
	CalendarID              uuid.UUID              `db:"calendar_id"`
	ExternalID              string                 `db:"external_id"`
	ICalUID                 string                 `db:"ical_uid"`
	RecurringEventID        *string                `db:"recurring_event_id"`
	Status                  domain.EventStatus     `db:"status"`
	Summary                 string                 `db:"summary"`
	Description             string                 `db:"description"`
	Location                string                 `db:"location"`
	StartAt                 time.Time              `db:"start_at"`
	EndAt                   time.Time              `db:"end_at"`
	AllDay                  bool                   `db:"all_day"`
	TimeZone                string                 `db:"time_zone"`
	RecurrenceRule          string                 `db:"recurrence_rule"`
	HTMLLink                string                 `db:"html_link"`
	ConferenceURL           string                 `db:"conference_url"`
	Organizer               *organizerJSON         `db:"organizer"`
	Attendees               attendeeList           `db:"attendees"`
	SelfStatus              *domain.AttendeeStatus `db:"self_status"`
	GuestsCanSeeOtherGuests bool                   `db:"guests_can_see_other_guests"`
	GuestsCanModify         bool                   `db:"guests_can_modify"`
	Transparency            string                 `db:"transparency"`
	EventType               string                 `db:"event_type"`
	DeclineMode             domain.DeclineMode     `db:"out_of_office_decline_mode"`
	DeclineMessage          string                 `db:"out_of_office_decline_message"`
	ETag                    string                 `db:"etag"`
	RemoteUpdatedAt         *time.Time             `db:"remote_updated_at"`
	RemindedAt              *time.Time             `db:"reminded_at"`
	CreatedAt               time.Time              `db:"created_at"`
	UpdatedAt               time.Time              `db:"updated_at"`
}

func (r eventRow) domain() domain.Event {
	return domain.Event{
		ID:         r.ID,
		UserID:     r.UserID,
		AccountID:  r.AccountID,
		CalendarID: r.CalendarID,
		EventData: domain.EventData{
			ExternalID:              r.ExternalID,
			ICalUID:                 r.ICalUID,
			RecurringEventID:        r.RecurringEventID,
			Status:                  r.Status,
			Summary:                 r.Summary,
			Description:             r.Description,
			Location:                r.Location,
			Start:                   r.StartAt,
			End:                     r.EndAt,
			AllDay:                  r.AllDay,
			TimeZone:                r.TimeZone,
			RecurrenceRule:          r.RecurrenceRule,
			HTMLLink:                r.HTMLLink,
			ConferenceURL:           r.ConferenceURL,
			Organizer:               r.Organizer.domain(),
			Attendees:               r.Attendees.domain(),
			SelfStatus:              r.SelfStatus,
			GuestsCanSeeOtherGuests: r.GuestsCanSeeOtherGuests,
			GuestsCanModify:         r.GuestsCanModify,
			Transparency:            r.Transparency,
			EventType:               r.EventType,
			OutOfOffice:             domain.OutOfOffice{DeclineMode: r.DeclineMode, DeclineMessage: r.DeclineMessage},
			ETag:                    r.ETag,
			RemoteUpdatedAt:         r.RemoteUpdatedAt,
		},
		RemindedAt: r.RemindedAt,
		CreatedAt:  r.CreatedAt,
		UpdatedAt:  r.UpdatedAt,
	}
}

func eventsFromRows(rows []eventRow) []domain.Event {
	events := make([]domain.Event, 0, len(rows))

	for _, row := range rows {
		events = append(events, row.domain())
	}

	return events
}
