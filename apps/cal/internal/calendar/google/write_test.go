package google

import (
	"context"
	"errors"
	"net/http"
	"reflect"
	"testing"
	"time"

	calendarapi "google.golang.org/api/calendar/v3"

	"github.com/tahminator/forthepeople/apps/cal/internal/calendar"
	"github.com/tahminator/forthepeople/apps/cal/internal/domain"
)

func echoEvent(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, calendarapi.Event{
		Id:     "created",
		Status: "confirmed",
		Start:  &calendarapi.EventDateTime{DateTime: "2026-12-18T10:00:00Z", TimeZone: "UTC"},
		End:    &calendarapi.EventDateTime{DateTime: "2026-12-18T11:00:00Z", TimeZone: "UTC"},
	})
}

func TestCreateEventBody(t *testing.T) {
	tests := []struct {
		name      string
		write     calendar.EventWrite
		wantBody  map[string]any
		wantQuery map[string]string
		noQuery   []string
	}{
		{
			name: "all day with hidden optional guests and meet",
			write: calendar.EventWrite{
				Fields: domain.EventFields{
					Summary:        "Offsite",
					Start:          time.Date(2026, 12, 21, 0, 0, 0, 0, time.UTC),
					End:            time.Date(2026, 12, 23, 0, 0, 0, 0, time.UTC),
					AllDay:         true,
					TimeZone:       "America/New_York",
					RecurrenceRule: "RRULE:FREQ=YEARLY\n",
					Guests: []domain.Guest{
						{Name: "Ann", Email: "ann@example.com"},
						{Email: "bob@example.com", Optional: true},
					},
					GuestsCanSeeOtherGuests: false,
					AddConference:           true,
				},
				SendUpdates: false,
			},
			wantBody: map[string]any{
				"summary":                 "Offsite",
				"description":             "",
				"location":                "",
				"start":                   map[string]any{"date": "2026-12-21", "dateTime": nil},
				"end":                     map[string]any{"date": "2026-12-23", "dateTime": nil},
				"guestsCanSeeOtherGuests": false,
				"recurrence":              []any{"RRULE:FREQ=YEARLY"},
				"attendees": []any{
					map[string]any{"email": "ann@example.com", "displayName": "Ann"},
					map[string]any{"email": "bob@example.com", "optional": true},
				},
				"conferenceData": map[string]any{
					"createRequest": map[string]any{
						"requestId":             "request-1",
						"conferenceSolutionKey": map[string]any{"type": "hangoutsMeet"},
					},
				},
			},
			wantQuery: map[string]string{"sendUpdates": "none", "conferenceDataVersion": "1"},
		},
		{
			name: "timed without guests",
			write: calendar.EventWrite{
				Fields: domain.EventFields{
					Summary:                 "Focus",
					Description:             "Deep work",
					Location:                "Desk",
					Start:                   time.Date(2026, 12, 18, 15, 0, 0, 0, time.UTC),
					End:                     time.Date(2026, 12, 18, 16, 30, 0, 0, time.UTC),
					TimeZone:                "America/New_York",
					GuestsCanSeeOtherGuests: true,
				},
				SendUpdates: true,
			},
			wantBody: map[string]any{
				"summary":                 "Focus",
				"description":             "Deep work",
				"location":                "Desk",
				"start":                   map[string]any{"date": nil, "dateTime": "2026-12-18T15:00:00Z", "timeZone": "America/New_York"},
				"end":                     map[string]any{"date": nil, "dateTime": "2026-12-18T16:30:00Z", "timeZone": "America/New_York"},
				"guestsCanSeeOtherGuests": true,
				"attendees":               []any{},
			},
			wantQuery: map[string]string{"sendUpdates": "all"},
			noQuery:   []string{"conferenceDataVersion"},
		},
		{
			name: "all day out of office drops guests and meet",
			write: calendar.EventWrite{
				Fields: domain.EventFields{
					Summary:       "Out of office",
					Location:      "Beach",
					Start:         time.Date(2026, 12, 24, 0, 0, 0, 0, time.UTC),
					End:           time.Date(2026, 12, 27, 0, 0, 0, 0, time.UTC),
					AllDay:        true,
					TimeZone:      "America/New_York",
					Guests:        []domain.Guest{{Email: "ann@example.com"}},
					AddConference: true,
					EventType:     domain.EventTypeOutOfOffice,
					OutOfOffice: domain.OutOfOffice{
						DeclineMode:    domain.DeclineModeNew,
						DeclineMessage: "  Back on the 27th  ",
					},
				},
				SendUpdates: true,
			},
			wantBody: map[string]any{
				"summary":      "Out of office",
				"description":  "",
				"eventType":    "outOfOffice",
				"transparency": "opaque",
				"start":        map[string]any{"date": nil, "dateTime": "2026-12-24T05:00:00Z", "timeZone": "America/New_York"},
				"end":          map[string]any{"date": nil, "dateTime": "2026-12-27T05:00:00Z", "timeZone": "America/New_York"},
				"outOfOfficeProperties": map[string]any{
					"autoDeclineMode": "declineOnlyNewConflictingInvitations",
					"declineMessage":  "Back on the 27th",
				},
			},
			wantQuery: map[string]string{"sendUpdates": "all"},
			noQuery:   []string{"conferenceDataVersion"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := newFakeGoogle()
			fake.handle("POST /calendars/cal1/events", echoEvent)

			event, err := fake.provider(t).CreateEvent(context.Background(), calendar.Credentials{}, "cal1", tt.write)
			if err != nil {
				t.Fatalf("CreateEvent: %v", err)
			}

			if event.ExternalID != "created" {
				t.Fatalf("event = %+v", event)
			}

			inserts := fake.find(http.MethodPost, "/calendars/cal1/events")
			if len(inserts) != 1 {
				t.Fatalf("insert calls = %d", len(inserts))
			}

			if body := inserts[0].json(t); !reflect.DeepEqual(body, tt.wantBody) {
				t.Fatalf("body =\n%v\nwant\n%v", body, tt.wantBody)
			}

			for name, want := range tt.wantQuery {
				if got := inserts[0].param(name); got != want {
					t.Errorf("%s = %q, want %q", name, got, want)
				}
			}

			for _, name := range tt.noQuery {
				if inserts[0].has(name) {
					t.Errorf("unexpected %s", name)
				}
			}
		})
	}
}

func TestUpdateEventPreservesResponses(t *testing.T) {
	tests := []struct {
		name           string
		current        calendarapi.Event
		wantRecurrence bool
		wantConference bool
	}{
		{
			name: "series master gets recurrence and meet",
			current: calendarapi.Event{
				Id:         "ev1",
				Recurrence: []string{"RRULE:FREQ=DAILY"},
			},
			wantRecurrence: true,
			wantConference: true,
		},
		{
			name: "instance with existing conference",
			current: calendarapi.Event{
				Id:               "ev1",
				RecurringEventId: "series",
				HangoutLink:      "https://meet.google.com/abc-defg-hij",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			current := tt.current
			current.Status = "confirmed"
			current.Start = &calendarapi.EventDateTime{DateTime: "2026-12-18T10:00:00Z"}
			current.End = &calendarapi.EventDateTime{DateTime: "2026-12-18T11:00:00Z"}
			current.Attendees = []*calendarapi.EventAttendee{
				{Email: "me@example.com", ResponseStatus: "accepted", Self: true, Organizer: true},
				{Email: "Ann@Example.com", DisplayName: "Ann", ResponseStatus: "declined"},
				{Email: "removed@example.com", ResponseStatus: "accepted"},
			}

			fake := newFakeGoogle()
			fake.handle("GET /calendars/cal1/events/ev1", func(w http.ResponseWriter, _ *http.Request) {
				writeJSON(w, current)
			})
			fake.handle("GET /calendars/cal1/events/series", func(w http.ResponseWriter, _ *http.Request) {
				writeJSON(w, calendarapi.Event{Id: "series", Recurrence: []string{"RRULE:FREQ=WEEKLY"}})
			})
			fake.handle("GET /users/me/calendarList/cal1", writeStatus(http.StatusNotFound))
			fake.handle("PATCH /calendars/cal1/events/ev1", func(w http.ResponseWriter, _ *http.Request) {
				writeJSON(w, current)
			})

			write := calendar.EventWrite{
				Fields: domain.EventFields{
					Start:          time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC),
					End:            time.Date(2026, 12, 18, 11, 0, 0, 0, time.UTC),
					RecurrenceRule: "RRULE:FREQ=WEEKLY;BYDAY=MO",
					Guests: []domain.Guest{
						{Email: "me@example.com"},
						{Email: "ann@example.com", Optional: true},
						{Name: "New", Email: "new@example.com"},
					},
					AddConference: true,
				},
				SendUpdates: true,
			}

			if _, err := fake.provider(t).UpdateEvent(context.Background(), calendar.Credentials{}, "cal1", "ev1", write); err != nil {
				t.Fatalf("UpdateEvent: %v", err)
			}

			patches := fake.find(http.MethodPatch, "/calendars/cal1/events/ev1")
			if len(patches) != 1 {
				t.Fatalf("patch calls = %d", len(patches))
			}

			body := patches[0].json(t)

			wantAttendees := []any{
				map[string]any{"email": "me@example.com", "responseStatus": "accepted", "self": true, "organizer": true},
				map[string]any{"email": "Ann@Example.com", "displayName": "Ann", "responseStatus": "declined", "optional": true},
				map[string]any{"email": "new@example.com", "displayName": "New"},
			}

			if !reflect.DeepEqual(body["attendees"], wantAttendees) {
				t.Fatalf("attendees =\n%v\nwant\n%v", body["attendees"], wantAttendees)
			}

			for _, field := range []string{"summary", "description", "location"} {
				if value, ok := body[field]; !ok || value != "" {
					t.Errorf("%s = %v, %v; want a cleared value sent", field, value, ok)
				}
			}

			if _, ok := body["recurrence"]; ok != tt.wantRecurrence {
				t.Errorf("recurrence sent = %v, want %v", ok, tt.wantRecurrence)
			}

			if _, ok := body["conferenceData"]; ok != tt.wantConference {
				t.Errorf("conferenceData sent = %v, want %v", ok, tt.wantConference)
			}

			if patches[0].has("conferenceDataVersion") != tt.wantConference || patches[0].param("sendUpdates") != "all" {
				t.Errorf("query = %v", patches[0].query)
			}
		})
	}
}

func TestDeleteEvent(t *testing.T) {
	tests := []struct {
		name   string
		status int
		notify bool
		want   error
	}{
		{name: "deleted", status: http.StatusNoContent, notify: true},
		{name: "already gone", status: http.StatusGone},
		{name: "not found", status: http.StatusNotFound},
		{name: "forbidden", status: http.StatusForbidden, want: calendar.ErrForbidden},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := newFakeGoogle()
			fake.handle("DELETE /calendars/cal1/events/ev1", func(w http.ResponseWriter, r *http.Request) {
				if tt.status == http.StatusNoContent {
					w.WriteHeader(http.StatusNoContent)

					return
				}

				writeStatus(tt.status)(w, r)
			})

			err := fake.provider(t).DeleteEvent(context.Background(), calendar.Credentials{}, "cal1", "ev1", tt.notify)
			if !errors.Is(err, tt.want) || (tt.want == nil && err != nil) {
				t.Fatalf("err = %v, want %v", err, tt.want)
			}

			wantUpdates := "none"
			if tt.notify {
				wantUpdates = "all"
			}

			if got := fake.find(http.MethodDelete, "/calendars/cal1/events/ev1")[0].param("sendUpdates"); got != wantUpdates {
				t.Fatalf("sendUpdates = %q, want %q", got, wantUpdates)
			}
		})
	}
}

func TestRespond(t *testing.T) {
	tests := []struct {
		name      string
		attendees []*calendarapi.EventAttendee
		status    domain.AttendeeStatus
		comment   string
		want      []any
		wantErr   error
	}{
		{
			name: "updates only the self attendee",
			attendees: []*calendarapi.EventAttendee{
				{Email: "olivia@example.com", ResponseStatus: "accepted", Organizer: true},
				{Email: "me@example.com", ResponseStatus: "accepted", Self: true},
			},
			status: domain.AttendeeStatusNeedsAction,
			want: []any{
				map[string]any{"email": "olivia@example.com", "responseStatus": "accepted", "organizer": true},
				map[string]any{"email": "me@example.com", "responseStatus": "needsAction", "self": true},
			},
		},
		{
			name: "sends a trimmed note and clears an old one",
			attendees: []*calendarapi.EventAttendee{
				{Email: "olivia@example.com", ResponseStatus: "accepted", Organizer: true, Comment: "see you"},
				{Email: "me@example.com", ResponseStatus: "accepted", Self: true, Comment: "old note"},
			},
			status:  domain.AttendeeStatusDeclined,
			comment: "  out sick  ",
			want: []any{
				map[string]any{"email": "olivia@example.com", "responseStatus": "accepted", "organizer": true, "comment": "see you"},
				map[string]any{"email": "me@example.com", "responseStatus": "declined", "self": true, "comment": "out sick"},
			},
		},
		{
			name: "an empty note clears the old one",
			attendees: []*calendarapi.EventAttendee{
				{Email: "me@example.com", ResponseStatus: "declined", Self: true, Comment: "old note"},
			},
			status: domain.AttendeeStatusAccepted,
			want: []any{
				map[string]any{"email": "me@example.com", "responseStatus": "accepted", "self": true},
			},
		},
		{
			name:      "not a guest",
			attendees: []*calendarapi.EventAttendee{{Email: "olivia@example.com", ResponseStatus: "accepted", Organizer: true}},
			status:    domain.AttendeeStatusDeclined,
			wantErr:   calendar.ErrForbidden,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			current := timedEvent("ev1")
			current.Start.TimeZone = "UTC"
			current.Attendees = tt.attendees

			fake := newFakeGoogle()
			fake.handle("GET /calendars/cal1/events/ev1", func(w http.ResponseWriter, _ *http.Request) {
				writeJSON(w, current)
			})
			fake.handle("PATCH /calendars/cal1/events/ev1", func(w http.ResponseWriter, _ *http.Request) {
				writeJSON(w, current)
			})

			_, err := fake.provider(t).Respond(context.Background(), calendar.Credentials{}, "cal1", "ev1", tt.status, tt.comment)
			if !errors.Is(err, tt.wantErr) || (tt.wantErr == nil && err != nil) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}

			patches := fake.find(http.MethodPatch, "/calendars/cal1/events/ev1")

			if tt.wantErr != nil {
				if len(patches) != 0 {
					t.Fatalf("patched %d times, want none", len(patches))
				}

				return
			}

			if len(patches) != 1 || patches[0].param("sendUpdates") != "all" {
				t.Fatalf("patch calls = %+v", patches)
			}

			body := patches[0].json(t)
			if len(body) != 1 || !reflect.DeepEqual(body["attendees"], tt.want) {
				t.Fatalf("body = %v, want attendees %v", body, tt.want)
			}
		})
	}
}
