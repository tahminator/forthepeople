package google

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	calendarapi "google.golang.org/api/calendar/v3"

	"github.com/tahminator/forthepeople/apps/cal/internal/domain"
)

const (
	dateLayout          = "2006-01-02"
	statusCancelled     = "cancelled"
	defaultTransparency = "opaque"
	defaultEventType    = "default"
	googleNeedsAction   = "needsAction"
)

var errMissingTime = errors.New("event has no date or dateTime")

type eventMapper struct {
	service    *calendarapi.Service
	calendarID string
	zone       string
	zoneLoaded bool
	strict     bool
	rules      map[string]string
}

func newEventMapper(service *calendarapi.Service, calendarID, zone string, strict bool) *eventMapper {
	return &eventMapper{
		service:    service,
		calendarID: calendarID,
		zone:       zone,
		strict:     strict,
		rules:      map[string]string{},
	}
}

func (m *eventMapper) page(ctx context.Context, items []*calendarapi.Event) ([]domain.EventData, []string, error) {
	events := make([]domain.EventData, 0, len(items))

	var removed []string

	for _, item := range items {
		if item == nil {
			continue
		}

		if item.Status == statusCancelled {
			removed = append(removed, item.Id)

			continue
		}

		event, err := m.event(ctx, item)
		if err != nil {
			return nil, nil, err
		}

		events = append(events, event)
	}

	return events, removed, nil
}

func (m *eventMapper) event(ctx context.Context, item *calendarapi.Event) (domain.EventData, error) {
	rule, err := m.recurrenceRule(ctx, item)
	if err != nil {
		return domain.EventData{}, err
	}

	zone := ""

	if item.Start == nil || item.Start.TimeZone == "" {
		zone, err = m.calendarZone(ctx)
		if err != nil {
			return domain.EventData{}, err
		}
	}

	return eventData(item, zone, rule)
}

func (m *eventMapper) recurrenceRule(ctx context.Context, item *calendarapi.Event) (string, error) {
	if len(item.Recurrence) > 0 {
		return strings.Join(item.Recurrence, "\n"), nil
	}

	if item.RecurringEventId == "" {
		return "", nil
	}

	if rule, ok := m.rules[item.RecurringEventId]; ok {
		return rule, nil
	}

	master, err := retry(ctx, func() (*calendarapi.Event, error) {
		return m.service.Events.Get(m.calendarID, item.RecurringEventId).Context(ctx).Do()
	})
	if err != nil && m.strict && !isMissing(err) {
		return "", classify(err)
	}

	rule := ""
	if err == nil {
		rule = strings.Join(master.Recurrence, "\n")
	}

	m.rules[item.RecurringEventId] = rule

	return rule, nil
}

func (m *eventMapper) calendarZone(ctx context.Context) (string, error) {
	if m.zone != "" || m.zoneLoaded {
		return m.zone, nil
	}

	m.zoneLoaded = true

	entry, err := retry(ctx, func() (*calendarapi.CalendarListEntry, error) {
		return m.service.CalendarList.Get(m.calendarID).Context(ctx).Do()
	})
	if err != nil {
		if m.strict && !isMissing(err) {
			return "", classify(err)
		}

		return "", nil
	}

	m.zone = entry.TimeZone

	return m.zone, nil
}

func eventData(item *calendarapi.Event, calendarZone, rule string) (domain.EventData, error) {
	start, allDay, err := eventTime(item.Start)
	if err != nil {
		return domain.EventData{}, fmt.Errorf("parse event %s start: %w", item.Id, err)
	}

	end, err := eventEnd(item.End, start, allDay)
	if err != nil {
		return domain.EventData{}, fmt.Errorf("parse event %s end: %w", item.Id, err)
	}

	zone := calendarZone
	if item.Start.TimeZone != "" {
		zone = item.Start.TimeZone
	}

	if item.EventType == domain.EventTypeOutOfOffice && !allDay {
		start, end, allDay = wholeDays(start, end, zone)
	}

	attendees, selfStatus := eventAttendees(item.Attendees)

	data := domain.EventData{
		ExternalID:              item.Id,
		ICalUID:                 item.ICalUID,
		Status:                  eventStatus(item.Status),
		Summary:                 item.Summary,
		Description:             item.Description,
		Location:                item.Location,
		Start:                   start,
		End:                     end,
		AllDay:                  allDay,
		TimeZone:                zone,
		RecurrenceRule:          rule,
		HTMLLink:                item.HtmlLink,
		ConferenceURL:           conferenceURL(item),
		Organizer:               organizer(item.Organizer),
		Attendees:               attendees,
		SelfStatus:              selfStatus,
		GuestsCanSeeOtherGuests: item.GuestsCanSeeOtherGuests == nil || *item.GuestsCanSeeOtherGuests,
		GuestsCanModify:         item.GuestsCanModify,
		Transparency:            withDefault(item.Transparency, defaultTransparency),
		EventType:               withDefault(item.EventType, defaultEventType),
		OutOfOffice:             outOfOffice(item.OutOfOfficeProperties),
		ETag:                    item.Etag,
	}

	if item.RecurringEventId != "" {
		data.RecurringEventID = new(item.RecurringEventId)
	}

	if updated, err := time.Parse(time.RFC3339, item.Updated); err == nil {
		data.RemoteUpdatedAt = new(updated.UTC())
	}

	return data, nil
}

func wholeDays(start, end time.Time, zone string) (time.Time, time.Time, bool) {
	location, err := time.LoadLocation(zone)
	if err != nil || zone == "" || !end.After(start) {
		return start, end, false
	}

	localStart := start.In(location)
	localEnd := end.In(location)

	if !isMidnight(localStart) || !isMidnight(localEnd) {
		return start, end, false
	}

	return dateOnly(localStart), dateOnly(localEnd), true
}

func isMidnight(value time.Time) bool {
	return value.Hour() == 0 && value.Minute() == 0 && value.Second() == 0
}

func dateOnly(value time.Time) time.Time {
	return time.Date(value.Year(), value.Month(), value.Day(), 0, 0, 0, 0, time.UTC)
}

func outOfOffice(value *calendarapi.EventOutOfOfficeProperties) domain.OutOfOffice {
	if value == nil {
		return domain.OutOfOffice{}
	}

	mode := domain.DeclineMode(value.AutoDeclineMode)
	if !mode.Valid() {
		mode = domain.DeclineModeNone
	}

	return domain.OutOfOffice{DeclineMode: mode, DeclineMessage: value.DeclineMessage}
}

func eventTime(value *calendarapi.EventDateTime) (time.Time, bool, error) {
	if value == nil {
		return time.Time{}, false, errMissingTime
	}

	if value.Date != "" {
		parsed, err := time.Parse(dateLayout, value.Date)
		if err != nil {
			return time.Time{}, false, err
		}

		return parsed, true, nil
	}

	if value.DateTime != "" {
		parsed, err := time.Parse(time.RFC3339, value.DateTime)
		if err != nil {
			return time.Time{}, false, err
		}

		return parsed.UTC(), false, nil
	}

	return time.Time{}, false, errMissingTime
}

func eventEnd(value *calendarapi.EventDateTime, start time.Time, allDay bool) (time.Time, error) {
	end, _, err := eventTime(value)

	switch {
	case errors.Is(err, errMissingTime) && allDay:
		return start.AddDate(0, 0, 1), nil
	case errors.Is(err, errMissingTime):
		return start, nil
	case err != nil:
		return time.Time{}, err
	}

	return end, nil
}

func eventStatus(raw string) domain.EventStatus {
	status := domain.EventStatus(strings.ToLower(raw))
	if !status.Valid() {
		return domain.EventStatusConfirmed
	}

	return status
}

func organizer(value *calendarapi.EventOrganizer) *domain.Address {
	if value == nil || (value.Email == "" && value.DisplayName == "") {
		return nil
	}

	return &domain.Address{Name: value.DisplayName, Email: value.Email}
}

func eventAttendees(items []*calendarapi.EventAttendee) ([]domain.Attendee, *domain.AttendeeStatus) {
	attendees := make([]domain.Attendee, 0, len(items))

	var selfStatus *domain.AttendeeStatus

	for _, item := range items {
		if item == nil {
			continue
		}

		attendee := domain.Attendee{
			Name:      item.DisplayName,
			Email:     item.Email,
			Status:    attendeeStatus(item.ResponseStatus),
			Optional:  item.Optional,
			Organizer: item.Organizer,
			Self:      item.Self,
			Comment:   item.Comment,
		}

		if attendee.Self && selfStatus == nil {
			selfStatus = new(attendee.Status)
		}

		attendees = append(attendees, attendee)
	}

	return attendees, selfStatus
}

func attendeeStatus(raw string) domain.AttendeeStatus {
	switch raw {
	case string(domain.AttendeeStatusAccepted):
		return domain.AttendeeStatusAccepted
	case string(domain.AttendeeStatusDeclined):
		return domain.AttendeeStatusDeclined
	case string(domain.AttendeeStatusTentative):
		return domain.AttendeeStatusTentative
	}

	return domain.AttendeeStatusNeedsAction
}

func googleResponseStatus(status domain.AttendeeStatus) string {
	switch status {
	case domain.AttendeeStatusAccepted, domain.AttendeeStatusDeclined, domain.AttendeeStatusTentative:
		return string(status)
	case domain.AttendeeStatusNeedsAction:
		return googleNeedsAction
	}

	return googleNeedsAction
}

func withDefault(value, fallback string) string {
	if value == "" {
		return fallback
	}

	return value
}
