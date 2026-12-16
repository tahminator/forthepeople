package google

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"testing"
	"time"

	calendarapi "google.golang.org/api/calendar/v3"

	"github.com/tahminator/forthepeople/apps/cal/internal/calendar"
	"github.com/tahminator/forthepeople/apps/cal/internal/domain"
)

func externalIDs(events []domain.EventData) []string {
	ids := make([]string, 0, len(events))

	for _, event := range events {
		ids = append(ids, event.ExternalID)
	}

	return ids
}

func timedEvent(id string) *calendarapi.Event {
	return &calendarapi.Event{
		Id:     id,
		Status: "confirmed",
		Start:  &calendarapi.EventDateTime{DateTime: "2026-12-18T10:00:00Z"},
		End:    &calendarapi.EventDateTime{DateTime: "2026-12-18T11:00:00Z"},
	}
}

func instance(id, master string) *calendarapi.Event {
	event := timedEvent(id)
	event.RecurringEventId = master

	return event
}

func TestSyncEventsFullWindow(t *testing.T) {
	fake := newFakeGoogle()

	fake.handle("GET /calendars/cal1/events", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, calendarapi.Events{
			TimeZone:      "America/New_York",
			NextSyncToken: "sync-2",
			Items: []*calendarapi.Event{
				instance("series_1", "series"),
				timedEvent("single"),
				instance("series_2", "series"),
			},
		})
	})
	fake.handle("GET /calendars/cal1/events/series", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, calendarapi.Event{
			Id:         "series",
			Recurrence: []string{"RRULE:FREQ=WEEKLY;BYDAY=FR", "EXDATE:20261225T100000Z"},
		})
	})

	request := calendar.SyncRequest{
		WindowStart: time.Date(2026, 9, 16, 0, 0, 0, 0, time.UTC),
		WindowEnd:   time.Date(2027, 12, 15, 0, 0, 0, 0, time.UTC),
	}

	page, err := fake.provider(t).SyncEvents(context.Background(), calendar.Credentials{}, "cal1", request)
	if err != nil {
		t.Fatalf("SyncEvents: %v", err)
	}

	if got := externalIDs(page.Events); !slices.Equal(got, []string{"series_1", "single", "series_2"}) {
		t.Fatalf("events = %v", got)
	}

	rule := "RRULE:FREQ=WEEKLY;BYDAY=FR\nEXDATE:20261225T100000Z"

	if page.Events[0].RecurrenceRule != rule || page.Events[2].RecurrenceRule != rule || page.Events[1].RecurrenceRule != "" {
		t.Fatalf("recurrence rules = %q, %q, %q", page.Events[0].RecurrenceRule, page.Events[1].RecurrenceRule, page.Events[2].RecurrenceRule)
	}

	if page.Events[1].TimeZone != "America/New_York" {
		t.Fatalf("time zone = %q, want the calendar zone", page.Events[1].TimeZone)
	}

	if page.NextSyncToken != "sync-2" || page.NextPageToken != "" || len(page.Removed) != 0 {
		t.Fatalf("page = %+v", page)
	}

	if masters := fake.find(http.MethodGet, "/calendars/cal1/events/series"); len(masters) != 1 {
		t.Fatalf("master fetched %d times, want once", len(masters))
	}

	lists := fake.find(http.MethodGet, "/calendars/cal1/events")
	if len(lists) != 1 {
		t.Fatalf("list calls = %d", len(lists))
	}

	list := lists[0]

	wants := map[string]string{
		"singleEvents": "true",
		"maxResults":   "2500",
		"timeMin":      "2026-09-16T00:00:00Z",
		"timeMax":      "2027-12-15T00:00:00Z",
		"showDeleted":  "false",
	}

	for name, want := range wants {
		if got := list.param(name); got != want {
			t.Errorf("%s = %q, want %q", name, got, want)
		}
	}

	for _, name := range []string{"syncToken", "pageToken"} {
		if list.has(name) {
			t.Errorf("full sync sent %s", name)
		}
	}
}

func TestSyncEventsIncremental(t *testing.T) {
	fake := newFakeGoogle()

	fake.handle("GET /calendars/cal1/events", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, calendarapi.Events{
			NextPageToken: "page-3",
			Items: []*calendarapi.Event{
				{Id: "gone", Status: "cancelled"},
				timedEvent("changed"),
			},
		})
	})

	request := calendar.SyncRequest{
		SyncToken:   "sync-1",
		PageToken:   "page-2",
		WindowStart: time.Date(2026, 9, 16, 0, 0, 0, 0, time.UTC),
		WindowEnd:   time.Date(2027, 12, 15, 0, 0, 0, 0, time.UTC),
	}

	page, err := fake.provider(t).SyncEvents(context.Background(), calendar.Credentials{}, "cal1", request)
	if err != nil {
		t.Fatalf("SyncEvents: %v", err)
	}

	if !slices.Equal(page.Removed, []string{"gone"}) || !slices.Equal(externalIDs(page.Events), []string{"changed"}) {
		t.Fatalf("page = %+v", page)
	}

	if page.NextPageToken != "page-3" {
		t.Fatalf("next page token = %q", page.NextPageToken)
	}

	list := fake.find(http.MethodGet, "/calendars/cal1/events")[0]

	if list.param("syncToken") != "sync-1" || list.param("pageToken") != "page-2" || list.param("singleEvents") != "true" {
		t.Fatalf("query = %v", list.query)
	}

	for _, name := range []string{"timeMin", "timeMax", "showDeleted"} {
		if list.has(name) {
			t.Errorf("incremental sync sent %s", name)
		}
	}
}

func TestSyncEventsErrors(t *testing.T) {
	tests := []struct {
		name    string
		handler http.HandlerFunc
		want    error
	}{
		{name: "gone", handler: writeStatus(http.StatusGone), want: calendar.ErrSyncExpired},
		{name: "not found", handler: writeStatus(http.StatusNotFound), want: calendar.ErrNotFound},
		{name: "unauthorized", handler: writeStatus(http.StatusUnauthorized), want: calendar.ErrReauthRequired},
		{name: "server error", handler: writeStatus(http.StatusServiceUnavailable), want: calendar.ErrUnavailable},
		{name: "admin policy", handler: writeReason(http.StatusForbidden, "domainPolicy"), want: calendar.ErrAdminPolicy},
		{name: "rate limited after retries", handler: writeReason(http.StatusForbidden, "rateLimitExceeded"), want: calendar.ErrUnavailable},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := newFakeGoogle()
			fake.handle("GET /calendars/cal1/events", tt.handler)

			_, err := fake.provider(t).SyncEvents(context.Background(), calendar.Credentials{}, "cal1", calendar.SyncRequest{SyncToken: "sync-1"})
			if !errors.Is(err, tt.want) {
				t.Fatalf("err = %v, want %v", err, tt.want)
			}
		})
	}
}

func TestSyncEventsMissingMasterKeepsInstance(t *testing.T) {
	fake := newFakeGoogle()

	fake.handle("GET /calendars/cal1/events", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, calendarapi.Events{TimeZone: "UTC", Items: []*calendarapi.Event{instance("orphan_1", "orphan")}})
	})
	fake.handle("GET /calendars/cal1/events/orphan", writeStatus(http.StatusNotFound))

	page, err := fake.provider(t).SyncEvents(context.Background(), calendar.Credentials{}, "cal1", calendar.SyncRequest{SyncToken: "sync-1"})
	if err != nil {
		t.Fatalf("SyncEvents: %v", err)
	}

	if len(page.Events) != 1 || page.Events[0].RecurrenceRule != "" || page.Events[0].RecurringEventID == nil {
		t.Fatalf("events = %+v", page.Events)
	}
}

func TestEventsPagesLiveRange(t *testing.T) {
	fake := newFakeGoogle()

	fake.handle("GET /calendars/cal1/events", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("pageToken") == "" {
			writeJSON(w, calendarapi.Events{TimeZone: "UTC", NextPageToken: "next", Items: []*calendarapi.Event{timedEvent("first")}})

			return
		}

		writeJSON(w, calendarapi.Events{TimeZone: "UTC", Items: []*calendarapi.Event{timedEvent("second")}})
	})

	from := time.Date(2028, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2028, 2, 1, 0, 0, 0, 0, time.UTC)

	events, err := fake.provider(t).Events(context.Background(), calendar.Credentials{}, "cal1", from, to)
	if err != nil {
		t.Fatalf("Events: %v", err)
	}

	if got := externalIDs(events); !slices.Equal(got, []string{"first", "second"}) {
		t.Fatalf("events = %v", got)
	}

	lists := fake.find(http.MethodGet, "/calendars/cal1/events")
	if len(lists) != 2 || lists[1].param("pageToken") != "next" {
		t.Fatalf("list calls = %+v", lists)
	}

	first := lists[0]
	if first.param("orderBy") != "startTime" || first.param("singleEvents") != "true" || first.param("timeMin") != "2028-01-01T00:00:00Z" || first.param("timeMax") != "2028-02-01T00:00:00Z" {
		t.Fatalf("query = %v", first.query)
	}
}

func TestFindByICalUID(t *testing.T) {
	fake := newFakeGoogle()

	fake.handle("GET /calendars/cal1/events", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, calendarapi.Events{TimeZone: "UTC", Items: []*calendarapi.Event{timedEvent("invite")}})
	})

	events, err := fake.provider(t).FindByICalUID(context.Background(), calendar.Credentials{}, "cal1", "uid@example.com")
	if err != nil {
		t.Fatalf("FindByICalUID: %v", err)
	}

	if got := externalIDs(events); !slices.Equal(got, []string{"invite"}) {
		t.Fatalf("events = %v", got)
	}

	list := fake.find(http.MethodGet, "/calendars/cal1/events")[0]
	if list.param("iCalUID") != "uid@example.com" || list.param("singleEvents") != "true" {
		t.Fatalf("query = %v", list.query)
	}
}

func TestEventUsesCalendarZoneWhenMissing(t *testing.T) {
	fake := newFakeGoogle()

	fake.handle("GET /calendars/cal1/events/ev1", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, timedEvent("ev1"))
	})
	fake.handle("GET /users/me/calendarList/cal1", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, calendarapi.CalendarListEntry{Id: "cal1", TimeZone: "Asia/Tokyo"})
	})

	event, err := fake.provider(t).Event(context.Background(), calendar.Credentials{}, "cal1", "ev1")
	if err != nil {
		t.Fatalf("Event: %v", err)
	}

	if event.ExternalID != "ev1" || event.TimeZone != "Asia/Tokyo" {
		t.Fatalf("event = %+v", event)
	}
}

func TestVerifyAndCalendars(t *testing.T) {
	fake := newFakeGoogle()

	fake.handle("GET /users/me/calendarList/primary", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, calendarapi.CalendarListEntry{Id: "me@example.com", Primary: true})
	})
	fake.handle("GET /users/me/calendarList", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("pageToken") == "" {
			writeJSON(w, calendarapi.CalendarList{
				NextPageToken: "next",
				Items: []*calendarapi.CalendarListEntry{
					{
						Id:              "me@example.com",
						Summary:         "me@example.com",
						Description:     "Mine",
						TimeZone:        "America/New_York",
						BackgroundColor: "#9fe1e7",
						AccessRole:      "owner",
						Primary:         true,
						Selected:        true,
					},
				},
			})

			return
		}

		writeJSON(w, calendarapi.CalendarList{
			Items: []*calendarapi.CalendarListEntry{
				{
					Id:              "holidays",
					Summary:         "Holidays in United States",
					SummaryOverride: "Holidays",
					TimeZone:        "America/New_York",
					BackgroundColor: "#16a765",
					AccessRole:      "reader",
				},
			},
		})
	})

	provider := fake.provider(t)

	identity, err := provider.Verify(context.Background(), calendar.Credentials{})
	if err != nil || identity.Email != "me@example.com" {
		t.Fatalf("Verify = %+v, %v", identity, err)
	}

	calendars, err := provider.Calendars(context.Background(), calendar.Credentials{})
	if err != nil {
		t.Fatalf("Calendars: %v", err)
	}

	want := []domain.CalendarUpsert{
		{
			ExternalID:  "me@example.com",
			Name:        "me@example.com",
			Description: new("Mine"),
			TimeZone:    "America/New_York",
			Color:       "#9fe1e7",
			AccessRole:  domain.CalendarAccessOwner,
			IsPrimary:   true,
			Selected:    true,
			Position:    0,
		},
		{
			ExternalID: "holidays",
			Name:       "Holidays",
			TimeZone:   "America/New_York",
			Color:      "#16a765",
			AccessRole: domain.CalendarAccessReader,
			Position:   1,
		},
	}

	if len(calendars) != len(want) {
		t.Fatalf("calendars = %+v", calendars)
	}

	for i := range want {
		got, expected := calendars[i], want[i]

		if (got.Description == nil) != (expected.Description == nil) || (got.Description != nil && *got.Description != *expected.Description) {
			t.Fatalf("calendar %d description = %v, want %v", i, got.Description, expected.Description)
		}

		got.Description, expected.Description = nil, nil

		if got != expected {
			t.Fatalf("calendar %d = %+v, want %+v", i, got, expected)
		}
	}
}
