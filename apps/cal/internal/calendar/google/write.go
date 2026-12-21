package google

import (
	"context"
	"fmt"
	"strings"
	"time"

	calendarapi "google.golang.org/api/calendar/v3"

	"github.com/tahminator/forthepeople/apps/cal/internal/calendar"
	"github.com/tahminator/forthepeople/apps/cal/internal/domain"
)

const (
	sendUpdatesAll        = "all"
	sendUpdatesNone       = "none"
	hangoutsMeet          = "hangoutsMeet"
	conferenceDataVersion = 1
)

func (p *Provider) CreateEvent(ctx context.Context, credentials calendar.Credentials, calendarID string, write calendar.EventWrite) (domain.EventData, error) {
	service, err := p.service(ctx, credentials)
	if err != nil {
		return domain.EventData{}, err
	}

	body := eventBody(write.Fields)
	body.Recurrence = recurrenceLines(write.Fields.RecurrenceRule)

	if write.Fields.IsOutOfOffice() {
		body.EventType = domain.EventTypeOutOfOffice
	} else {
		body.Attendees = guestAttendees(write.Fields.Guests, nil)
	}

	call := service.Events.Insert(calendarID, body).SendUpdates(sendUpdates(write.SendUpdates)).Context(ctx)

	if write.Fields.AddConference && !write.Fields.IsOutOfOffice() {
		body.ConferenceData = p.conferenceRequest()
		call.ConferenceDataVersion(conferenceDataVersion)
	}

	created, err := call.Do()
	if err != nil {
		return domain.EventData{}, classifyWrite(err)
	}

	return newEventMapper(service, calendarID, "", false).event(ctx, created)
}

func (p *Provider) UpdateEvent(ctx context.Context, credentials calendar.Credentials, calendarID, eventID string, write calendar.EventWrite) (domain.EventData, error) {
	service, err := p.service(ctx, credentials)
	if err != nil {
		return domain.EventData{}, err
	}

	current, err := getEvent(ctx, service, calendarID, eventID)
	if err != nil {
		return domain.EventData{}, classify(err)
	}

	body := eventBody(write.Fields)

	if current.EventType != domain.EventTypeOutOfOffice {
		body.Attendees = guestAttendees(write.Fields.Guests, current.Attendees)
	}

	if current.RecurringEventId == "" {
		body.Recurrence = recurrenceLines(write.Fields.RecurrenceRule)
	}

	call := service.Events.Patch(calendarID, eventID, body).SendUpdates(sendUpdates(write.SendUpdates)).Context(ctx)

	if write.Fields.AddConference && !write.Fields.IsOutOfOffice() && current.ConferenceData == nil && current.HangoutLink == "" {
		body.ConferenceData = p.conferenceRequest()
		call.ConferenceDataVersion(conferenceDataVersion)
	}

	updated, err := retry(ctx, func() (*calendarapi.Event, error) {
		return call.Do()
	})
	if err != nil {
		return domain.EventData{}, classifyWrite(err)
	}

	return newEventMapper(service, calendarID, "", false).event(ctx, updated)
}

func (p *Provider) DeleteEvent(ctx context.Context, credentials calendar.Credentials, calendarID, eventID string, notify bool) error {
	service, err := p.service(ctx, credentials)
	if err != nil {
		return err
	}

	call := service.Events.Delete(calendarID, eventID).SendUpdates(sendUpdates(notify)).Context(ctx)

	_, err = retry(ctx, func() (struct{}, error) {
		return struct{}{}, call.Do()
	})
	if err != nil && !isMissing(err) {
		return classifyWrite(err)
	}

	return nil
}

func (p *Provider) Respond(ctx context.Context, credentials calendar.Credentials, calendarID, eventID string, status domain.AttendeeStatus, comment string) (domain.EventData, error) {
	service, err := p.service(ctx, credentials)
	if err != nil {
		return domain.EventData{}, err
	}

	current, err := getEvent(ctx, service, calendarID, eventID)
	if err != nil {
		return domain.EventData{}, classify(err)
	}

	self := selfAttendee(current.Attendees)
	if self == nil {
		return domain.EventData{}, fmt.Errorf("%w: not a guest of this event", calendar.ErrForbidden)
	}

	self.ResponseStatus = googleResponseStatus(status)
	self.Comment = strings.TrimSpace(comment)

	call := service.Events.Patch(calendarID, eventID, &calendarapi.Event{Attendees: current.Attendees}).SendUpdates(sendUpdatesAll).Context(ctx)

	updated, err := retry(ctx, func() (*calendarapi.Event, error) {
		return call.Do()
	})
	if err != nil {
		return domain.EventData{}, classifyWrite(err)
	}

	return newEventMapper(service, calendarID, "", false).event(ctx, updated)
}

func (p *Provider) conferenceRequest() *calendarapi.ConferenceData {
	return &calendarapi.ConferenceData{
		CreateRequest: &calendarapi.CreateConferenceRequest{
			RequestId:             p.requestID(),
			ConferenceSolutionKey: &calendarapi.ConferenceSolutionKey{Type: hangoutsMeet},
		},
	}
}

func eventBody(fields domain.EventFields) *calendarapi.Event {
	if fields.IsOutOfOffice() {
		return outOfOfficeBody(fields)
	}

	return &calendarapi.Event{
		Summary:                 fields.Summary,
		Description:             fields.Description,
		Location:                fields.Location,
		Start:                   eventDateTime(fields.Start, fields.AllDay, fields.TimeZone),
		End:                     eventDateTime(fields.End, fields.AllDay, fields.TimeZone),
		GuestsCanSeeOtherGuests: new(fields.GuestsCanSeeOtherGuests),
		ForceSendFields:         []string{"Summary", "Description", "Location", "GuestsCanSeeOtherGuests", "Attendees"},
	}
}

func outOfOfficeBody(fields domain.EventFields) *calendarapi.Event {
	start, end := fields.Start, fields.End

	if fields.AllDay {
		start, end = zonedMidnight(start, fields.TimeZone), zonedMidnight(end, fields.TimeZone)
	}

	mode := fields.OutOfOffice.DeclineMode
	if !mode.Valid() {
		mode = domain.DeclineModeNone
	}

	return &calendarapi.Event{
		Summary:      fields.Summary,
		Description:  fields.Description,
		Start:        eventDateTime(start, false, fields.TimeZone),
		End:          eventDateTime(end, false, fields.TimeZone),
		Transparency: defaultTransparency,
		OutOfOfficeProperties: &calendarapi.EventOutOfOfficeProperties{
			AutoDeclineMode: string(mode),
			DeclineMessage:  strings.TrimSpace(fields.OutOfOffice.DeclineMessage),
			ForceSendFields: []string{"DeclineMessage"},
		},
		ForceSendFields: []string{"Summary", "Description"},
	}
}

func zonedMidnight(date time.Time, zone string) time.Time {
	location, err := time.LoadLocation(zone)
	if err != nil {
		location = time.UTC
	}

	day := date.UTC()

	return time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, location)
}

func eventDateTime(value time.Time, allDay bool, zone string) *calendarapi.EventDateTime {
	if allDay {
		return &calendarapi.EventDateTime{
			Date:       value.UTC().Format(dateLayout),
			NullFields: []string{"DateTime"},
		}
	}

	return &calendarapi.EventDateTime{
		DateTime:   formatInstant(value),
		TimeZone:   zone,
		NullFields: []string{"Date"},
	}
}

func recurrenceLines(rule string) []string {
	var lines []string

	for line := range strings.SplitSeq(rule, "\n") {
		if trimmed := strings.TrimSpace(line); trimmed != "" {
			lines = append(lines, trimmed)
		}
	}

	return lines
}

func guestAttendees(guests []domain.Guest, current []*calendarapi.EventAttendee) []*calendarapi.EventAttendee {
	existing := make(map[string]*calendarapi.EventAttendee, len(current))

	for _, attendee := range current {
		if attendee != nil && attendee.Email != "" {
			existing[strings.ToLower(attendee.Email)] = attendee
		}
	}

	attendees := make([]*calendarapi.EventAttendee, 0, len(guests))

	for _, guest := range guests {
		attendee := &calendarapi.EventAttendee{Email: guest.Email, DisplayName: guest.Name}

		if found, ok := existing[strings.ToLower(guest.Email)]; ok {
			copied := *found
			attendee = &copied

			if guest.Name != "" {
				attendee.DisplayName = guest.Name
			}
		}

		attendee.Optional = guest.Optional
		attendees = append(attendees, attendee)
	}

	return attendees
}

func selfAttendee(attendees []*calendarapi.EventAttendee) *calendarapi.EventAttendee {
	for _, attendee := range attendees {
		if attendee != nil && attendee.Self {
			return attendee
		}
	}

	return nil
}

func sendUpdates(notify bool) string {
	if notify {
		return sendUpdatesAll
	}

	return sendUpdatesNone
}
