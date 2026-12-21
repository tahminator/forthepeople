package google

import (
	"reflect"
	"testing"
	"time"

	calendarapi "google.golang.org/api/calendar/v3"

	"github.com/tahminator/forthepeople/apps/cal/internal/domain"
)

func TestEventData(t *testing.T) {
	updated := time.Date(2026, 12, 1, 9, 30, 0, 500000000, time.UTC)

	tests := []struct {
		name string
		item *calendarapi.Event
		zone string
		rule string
		want domain.EventData
	}{
		{
			name: "all day",
			item: &calendarapi.Event{
				Id:      "allday",
				ICalUID: "allday@google.com",
				Status:  "confirmed",
				Summary: "Holiday",
				Start:   &calendarapi.EventDateTime{Date: "2026-12-24"},
				End:     &calendarapi.EventDateTime{Date: "2026-12-26"},
			},
			zone: "America/New_York",
			want: domain.EventData{
				ExternalID:              "allday",
				ICalUID:                 "allday@google.com",
				Status:                  domain.EventStatusConfirmed,
				Summary:                 "Holiday",
				Start:                   time.Date(2026, 12, 24, 0, 0, 0, 0, time.UTC),
				End:                     time.Date(2026, 12, 26, 0, 0, 0, 0, time.UTC),
				AllDay:                  true,
				TimeZone:                "America/New_York",
				Attendees:               []domain.Attendee{},
				GuestsCanSeeOtherGuests: true,
				Transparency:            "opaque",
				EventType:               "default",
			},
		},
		{
			name: "date time with time zone and guests",
			item: &calendarapi.Event{
				Id:               "instance_20261218T150000Z",
				ICalUID:          "series@google.com",
				RecurringEventId: "series",
				Status:           "TENTATIVE",
				Summary:          "Planning",
				Description:      "Agenda",
				Location:         "Room 1",
				Start:            &calendarapi.EventDateTime{DateTime: "2026-12-18T10:00:00-05:00", TimeZone: "America/New_York"},
				End:              &calendarapi.EventDateTime{DateTime: "2026-12-18T11:00:00-05:00", TimeZone: "America/New_York"},
				HtmlLink:         "https://www.google.com/calendar/event?eid=abc",
				HangoutLink:      "https://meet.google.com/abc-defg-hij",
				Organizer:        &calendarapi.EventOrganizer{DisplayName: "Olivia", Email: "olivia@example.com"},
				Attendees: []*calendarapi.EventAttendee{
					{DisplayName: "Olivia", Email: "olivia@example.com", ResponseStatus: "accepted", Organizer: true},
					{Email: "me@example.com", ResponseStatus: "needsAction", Self: true},
					{DisplayName: "Opt", Email: "opt@example.com", ResponseStatus: "declined", Optional: true},
					{Email: "maybe@example.com", ResponseStatus: "tentative"},
				},
				GuestsCanSeeOtherGuests: new(false),
				GuestsCanModify:         true,
				Transparency:            "transparent",
				EventType:               "focusTime",
				Etag:                    `"3141"`,
				Updated:                 "2026-12-01T09:30:00.500Z",
			},
			zone: "Europe/Berlin",
			rule: "RRULE:FREQ=WEEKLY;BYDAY=FR",
			want: domain.EventData{
				ExternalID:       "instance_20261218T150000Z",
				ICalUID:          "series@google.com",
				RecurringEventID: new("series"),
				Status:           domain.EventStatusTentative,
				Summary:          "Planning",
				Description:      "Agenda",
				Location:         "Room 1",
				Start:            time.Date(2026, 12, 18, 15, 0, 0, 0, time.UTC),
				End:              time.Date(2026, 12, 18, 16, 0, 0, 0, time.UTC),
				TimeZone:         "America/New_York",
				RecurrenceRule:   "RRULE:FREQ=WEEKLY;BYDAY=FR",
				HTMLLink:         "https://www.google.com/calendar/event?eid=abc",
				ConferenceURL:    "https://meet.google.com/abc-defg-hij",
				Organizer:        &domain.Address{Name: "Olivia", Email: "olivia@example.com"},
				Attendees: []domain.Attendee{
					{Name: "Olivia", Email: "olivia@example.com", Status: domain.AttendeeStatusAccepted, Organizer: true},
					{Email: "me@example.com", Status: domain.AttendeeStatusNeedsAction, Self: true},
					{Name: "Opt", Email: "opt@example.com", Status: domain.AttendeeStatusDeclined, Optional: true},
					{Email: "maybe@example.com", Status: domain.AttendeeStatusTentative},
				},
				SelfStatus:              new(domain.AttendeeStatusNeedsAction),
				GuestsCanSeeOtherGuests: false,
				GuestsCanModify:         true,
				Transparency:            "transparent",
				EventType:               "focusTime",
				ETag:                    `"3141"`,
				RemoteUpdatedAt:         &updated,
			},
		},
		{
			name: "date time without time zone uses calendar zone",
			item: &calendarapi.Event{
				Id:     "utc",
				Status: "confirmed",
				Start:  &calendarapi.EventDateTime{DateTime: "2026-12-18T10:00:00Z"},
			},
			zone: "Europe/Berlin",
			want: domain.EventData{
				ExternalID:              "utc",
				Status:                  domain.EventStatusConfirmed,
				Start:                   time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC),
				End:                     time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC),
				TimeZone:                "Europe/Berlin",
				Attendees:               []domain.Attendee{},
				GuestsCanSeeOtherGuests: true,
				Transparency:            "opaque",
				EventType:               "default",
			},
		},
		{
			name: "organizer only event has no self status",
			item: &calendarapi.Event{
				Id:        "solo",
				Status:    "confirmed",
				Start:     &calendarapi.EventDateTime{Date: "2026-12-18"},
				Organizer: &calendarapi.EventOrganizer{Email: "me@example.com", Self: true},
			},
			want: domain.EventData{
				ExternalID:              "solo",
				Status:                  domain.EventStatusConfirmed,
				Start:                   time.Date(2026, 12, 18, 0, 0, 0, 0, time.UTC),
				End:                     time.Date(2026, 12, 19, 0, 0, 0, 0, time.UTC),
				AllDay:                  true,
				Organizer:               &domain.Address{Email: "me@example.com"},
				Attendees:               []domain.Attendee{},
				GuestsCanSeeOtherGuests: true,
				Transparency:            "opaque",
				EventType:               "default",
			},
		},
		{
			name: "out of office on whole local days becomes all day",
			item: &calendarapi.Event{
				Id:        "ooo",
				Status:    "confirmed",
				Summary:   "Out of office",
				Start:     &calendarapi.EventDateTime{DateTime: "2026-12-24T00:00:00-05:00", TimeZone: "America/New_York"},
				End:       &calendarapi.EventDateTime{DateTime: "2026-12-27T00:00:00-05:00", TimeZone: "America/New_York"},
				EventType: "outOfOffice",
				OutOfOfficeProperties: &calendarapi.EventOutOfOfficeProperties{
					AutoDeclineMode: "declineAllConflictingInvitations",
					DeclineMessage:  "Away",
				},
			},
			want: domain.EventData{
				ExternalID:              "ooo",
				Status:                  domain.EventStatusConfirmed,
				Summary:                 "Out of office",
				Start:                   time.Date(2026, 12, 24, 0, 0, 0, 0, time.UTC),
				End:                     time.Date(2026, 12, 27, 0, 0, 0, 0, time.UTC),
				AllDay:                  true,
				TimeZone:                "America/New_York",
				Attendees:               []domain.Attendee{},
				GuestsCanSeeOtherGuests: true,
				Transparency:            "opaque",
				EventType:               "outOfOffice",
				OutOfOffice:             domain.OutOfOffice{DeclineMode: domain.DeclineModeAll, DeclineMessage: "Away"},
			},
		},
		{
			name: "out of office within a day stays timed",
			item: &calendarapi.Event{
				Id:                    "ooo-afternoon",
				Status:                "confirmed",
				Start:                 &calendarapi.EventDateTime{DateTime: "2026-12-24T13:00:00-05:00", TimeZone: "America/New_York"},
				End:                   &calendarapi.EventDateTime{DateTime: "2026-12-24T17:00:00-05:00", TimeZone: "America/New_York"},
				EventType:             "outOfOffice",
				OutOfOfficeProperties: &calendarapi.EventOutOfOfficeProperties{AutoDeclineMode: "bogus"},
			},
			want: domain.EventData{
				ExternalID:              "ooo-afternoon",
				Status:                  domain.EventStatusConfirmed,
				Start:                   time.Date(2026, 12, 24, 18, 0, 0, 0, time.UTC),
				End:                     time.Date(2026, 12, 24, 22, 0, 0, 0, time.UTC),
				TimeZone:                "America/New_York",
				Attendees:               []domain.Attendee{},
				GuestsCanSeeOtherGuests: true,
				Transparency:            "opaque",
				EventType:               "outOfOffice",
				OutOfOffice:             domain.OutOfOffice{DeclineMode: domain.DeclineModeNone},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := eventData(tt.item, tt.zone, tt.rule)
			if err != nil {
				t.Fatalf("eventData: %v", err)
			}

			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("eventData =\n%+v\nwant\n%+v", got, tt.want)
			}
		})
	}
}

func TestEventDataRejectsMissingStart(t *testing.T) {
	if _, err := eventData(&calendarapi.Event{Id: "broken"}, "", ""); err == nil {
		t.Fatal("expected an error for an event without a start")
	}
}

func TestConferenceURL(t *testing.T) {
	tests := []struct {
		name string
		item *calendarapi.Event
		want string
	}{
		{
			name: "hangout link first",
			item: &calendarapi.Event{
				HangoutLink: "https://meet.google.com/abc-defg-hij",
				Location:    "https://zoom.us/j/123",
			},
			want: "https://meet.google.com/abc-defg-hij",
		},
		{
			name: "video entry point after a phone entry",
			item: &calendarapi.Event{
				ConferenceData: &calendarapi.ConferenceData{
					EntryPoints: []*calendarapi.EntryPoint{
						{EntryPointType: "phone", Uri: "tel:+1-555-0100"},
						{EntryPointType: "video", Uri: "https://us02web.zoom.us/j/987"},
					},
				},
				Description: "https://teams.microsoft.com/l/meetup-join/abc",
			},
			want: "https://us02web.zoom.us/j/987",
		},
		{
			name: "rejects javascript hangout link and entry point",
			item: &calendarapi.Event{
				HangoutLink: "javascript:alert(1)",
				ConferenceData: &calendarapi.ConferenceData{
					EntryPoints: []*calendarapi.EntryPoint{{EntryPointType: "video", Uri: "javascript:alert(2)"}},
				},
				Location: "https://us02web.zoom.us/j/123456789?pwd=xyz",
			},
			want: "https://us02web.zoom.us/j/123456789?pwd=xyz",
		},
		{
			name: "teams in description",
			item: &calendarapi.Event{Description: "Join at https://teams.microsoft.com/l/meetup-join/abc123."},
			want: "https://teams.microsoft.com/l/meetup-join/abc123",
		},
		{
			name: "meet link in description html",
			item: &calendarapi.Event{Description: `<a href="https://meet.google.com/xyz-abcd-efg">Join</a>`},
			want: "https://meet.google.com/xyz-abcd-efg",
		},
		{
			name: "nothing safe",
			item: &calendarapi.Event{HangoutLink: "javascript:alert(1)", Location: "Room 4", Description: "http://example.com/meeting"},
			want: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := conferenceURL(tt.item); got != tt.want {
				t.Fatalf("conferenceURL = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestGoogleResponseStatus(t *testing.T) {
	tests := []struct {
		status domain.AttendeeStatus
		want   string
	}{
		{status: domain.AttendeeStatusAccepted, want: "accepted"},
		{status: domain.AttendeeStatusDeclined, want: "declined"},
		{status: domain.AttendeeStatusTentative, want: "tentative"},
		{status: domain.AttendeeStatusNeedsAction, want: "needsAction"},
	}

	for _, tt := range tests {
		t.Run(string(tt.status), func(t *testing.T) {
			if got := googleResponseStatus(tt.status); got != tt.want {
				t.Fatalf("googleResponseStatus = %q, want %q", got, tt.want)
			}
		})
	}
}
