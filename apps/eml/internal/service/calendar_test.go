package service

import (
	"testing"
	"time"
)

func TestParseCalendarEventGoogleInvite(t *testing.T) {
	ics := "BEGIN:VCALENDAR\r\n" +
		"PRODID:-//Google Inc//Google Calendar 70.9054//EN\r\n" +
		"VERSION:2.0\r\n" +
		"METHOD:REQUEST\r\n" +
		"BEGIN:VTIMEZONE\r\n" +
		"TZID:America/New_York\r\n" +
		"END:VTIMEZONE\r\n" +
		"BEGIN:VEVENT\r\n" +
		"DTSTART;TZID=America/New_York:20261218T140000\r\n" +
		"DTEND;TZID=America/New_York:20261218T150000\r\n" +
		"RRULE:FREQ=WEEKLY;BYDAY=MO,FR\r\n" +
		"UID:abc123@google.com\r\n" +
		"SUMMARY:Q4 Architecture\\, Sync & Review\r\n" +
		"DESCRIPTION:Agenda:\\n1. Review docs\\; 2. Decide\\nNotes\\\\details\r\n" +
		"LOCATION:https://meet.google.com/abc-defg-hij\r\n" +
		"X-GOOGLE-CONFERENCE:https://meet.google.com/abc-defg-hij\r\n" +
		"STATUS:CONFIRMED\r\n" +
		"ORGANIZER;CN=\"Alice, Smith\":mailto:alice@example.com\r\n" +
		"ATTENDEE;CUTYPE=INDIVIDUAL;ROLE=REQ-PARTICIPANT;PARTSTAT=ACCEPTED;CN=Alice \r\n" +
		" Smith:mailto:alice@example.com\r\n" +
		"ATTENDEE;ROLE=REQ-PARTICIPANT;PARTSTAT=TENTATIVE;CN=Bob:mailto:bob@example.com\r\n" +
		"ATTENDEE;ROLE=OPT-PARTICIPANT;PARTSTAT=DECLINED;CN=Carol:mailto:carol@example.com\r\n" +
		"ATTENDEE;ROLE=REQ-PARTICIPANT;PARTSTAT=NEEDS-ACTION:mailto:dave@example.com\r\n" +
		"BEGIN:VALARM\r\n" +
		"ACTION:DISPLAY\r\n" +
		"DESCRIPTION:This alarm description must not overwrite event description\r\n" +
		"SUMMARY:Alarm summary\r\n" +
		"END:VALARM\r\n" +
		"END:VEVENT\r\n" +
		"END:VCALENDAR\r\n"

	event := ParseCalendarEvent(ics)
	if event == nil {
		t.Fatal("expected parsed event, got nil")
	}

	if event.Method != "REQUEST" || event.Status != "CONFIRMED" || event.UID != "abc123@google.com" {
		t.Fatalf("metadata = %+v", event)
	}

	if event.Summary != "Q4 Architecture, Sync & Review" {
		t.Fatalf("summary = %q", event.Summary)
	}

	wantDesc := "Agenda:\n1. Review docs; 2. Decide\nNotes\\details"
	if event.Description != wantDesc {
		t.Fatalf("description = %q, want %q", event.Description, wantDesc)
	}

	if event.ConferenceURL != "https://meet.google.com/abc-defg-hij" {
		t.Fatalf("conferenceUrl = %q", event.ConferenceURL)
	}

	if event.AllDay || event.Timezone != "America/New_York" {
		t.Fatalf("allDay=%v timezone=%q", event.AllDay, event.Timezone)
	}

	ny, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}

	wantStart := time.Date(2026, 12, 18, 14, 0, 0, 0, ny)
	wantEnd := time.Date(2026, 12, 18, 15, 0, 0, 0, ny)

	if !event.Start.Equal(wantStart) || !event.End.Equal(wantEnd) {
		t.Fatalf("start=%v end=%v, want %v - %v", event.Start, event.End, wantStart, wantEnd)
	}

	if !event.IsRecurring || event.Recurrence != "Repeats weekly on Mon, Fri" {
		t.Fatalf("recurrence: %v %q", event.IsRecurring, event.Recurrence)
	}

	if event.Organizer == nil || event.Organizer.Name != "Alice, Smith" || event.Organizer.Email != "alice@example.com" {
		t.Fatalf("organizer = %+v", event.Organizer)
	}

	if len(event.Attendees) != 4 {
		t.Fatalf("attendees len = %d, want 4", len(event.Attendees))
	}

	if event.Attendees[0].Name != "Alice Smith" || event.Attendees[0].Status != "accepted" || event.Attendees[0].Optional {
		t.Fatalf("attendee[0] = %+v", event.Attendees[0])
	}

	if event.Attendees[1].Status != "tentative" {
		t.Fatalf("attendee[1] = %+v", event.Attendees[1])
	}

	if event.Attendees[2].Status != "declined" || !event.Attendees[2].Optional {
		t.Fatalf("attendee[2] = %+v", event.Attendees[2])
	}

	if event.Attendees[3].Status != "needs-action" || event.Attendees[3].Email != "dave@example.com" {
		t.Fatalf("attendee[3] = %+v", event.Attendees[3])
	}
}

func TestParseCalendarEventAllDayAndCancelled(t *testing.T) {
	tests := []struct {
		name       string
		ics        string
		wantAllDay bool
		wantStart  time.Time
		wantEnd    time.Time
		wantStatus string
		wantMethod string
	}{
		{
			name: "all day single day without dtend",
			ics: "BEGIN:VCALENDAR\n" +
				"METHOD:PUBLISH\n" +
				"BEGIN:VEVENT\n" +
				"UID:allday-1\n" +
				"SUMMARY:Company Holiday\n" +
				"DTSTART;VALUE=DATE:20261225\n" +
				"END:VEVENT\n" +
				"END:VCALENDAR\n",
			wantAllDay: true,
			wantStart:  time.Date(2026, 12, 25, 0, 0, 0, 0, time.UTC),
			wantEnd:    time.Date(2026, 12, 26, 0, 0, 0, 0, time.UTC),
			wantMethod: "PUBLISH",
		},
		{
			name: "cancelled utc event",
			ics: "BEGIN:VCALENDAR\r\n" +
				"METHOD:CANCEL\r\n" +
				"BEGIN:VEVENT\r\n" +
				"UID:cancel-1\r\n" +
				"SUMMARY:Cancelled: Lunch\r\n" +
				"DTSTART:20261220T170000Z\r\n" +
				"DURATION:PT45M\r\n" +
				"STATUS:CANCELLED\r\n" +
				"END:VEVENT\r\n" +
				"END:VCALENDAR\r\n",
			wantAllDay: false,
			wantStart:  time.Date(2026, 12, 20, 17, 0, 0, 0, time.UTC),
			wantEnd:    time.Date(2026, 12, 20, 17, 45, 0, 0, time.UTC),
			wantStatus: "CANCELLED",
			wantMethod: "CANCEL",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			event := ParseCalendarEvent(tt.ics)
			if event == nil {
				t.Fatal("expected event, got nil")
			}

			if event.AllDay != tt.wantAllDay {
				t.Fatalf("allDay = %v, want %v", event.AllDay, tt.wantAllDay)
			}

			if !event.Start.Equal(tt.wantStart) || !event.End.Equal(tt.wantEnd) {
				t.Fatalf("range = %v..%v, want %v..%v", event.Start, event.End, tt.wantStart, tt.wantEnd)
			}

			if event.Status != tt.wantStatus || event.Method != tt.wantMethod {
				t.Fatalf("status=%q method=%q", event.Status, event.Method)
			}
		})
	}
}

func TestParseCalendarEventConferenceFallbackAndSafety(t *testing.T) {
	tests := []struct {
		name string
		ics  string
		want string
	}{
		{
			name: "zoom in location",
			ics:  "BEGIN:VCALENDAR\nBEGIN:VEVENT\nSUMMARY:Call\nDTSTART:20261218T100000Z\nLOCATION:https://us02web.zoom.us/j/123456789?pwd=xyz\nEND:VEVENT\nEND:VCALENDAR",
			want: "https://us02web.zoom.us/j/123456789?pwd=xyz",
		},
		{
			name: "teams in description",
			ics:  "BEGIN:VCALENDAR\nBEGIN:VEVENT\nSUMMARY:Call\nDTSTART:20261218T100000Z\nDESCRIPTION:Join at https://teams.microsoft.com/l/meetup-join/abc123.\nEND:VEVENT\nEND:VCALENDAR",
			want: "https://teams.microsoft.com/l/meetup-join/abc123",
		},
		{
			name: "rejects javascript conference",
			ics:  "BEGIN:VCALENDAR\nBEGIN:VEVENT\nSUMMARY:Call\nDTSTART:20261218T100000Z\nX-GOOGLE-CONFERENCE:javascript:alert(1)\nEND:VEVENT\nEND:VCALENDAR",
			want: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			event := ParseCalendarEvent(tt.ics)
			if event == nil {
				t.Fatal("expected event")
			}

			if event.ConferenceURL != tt.want {
				t.Fatalf("conferenceUrl = %q, want %q", event.ConferenceURL, tt.want)
			}
		})
	}
}

func TestParseCalendarEventWindowsTimezone(t *testing.T) {
	ics := "BEGIN:VCALENDAR\nMETHOD:REQUEST\nBEGIN:VEVENT\nSUMMARY:Standup\n" +
		"DTSTART;TZID=Pacific Standard Time:20261218T090000\n" +
		"DTEND;TZID=Pacific Standard Time:20261218T093000\n" +
		"END:VEVENT\nEND:VCALENDAR"

	event := ParseCalendarEvent(ics)
	if event == nil {
		t.Fatal("expected event")
	}

	if event.Timezone != "America/Los_Angeles" {
		t.Fatalf("timezone = %q, want America/Los_Angeles", event.Timezone)
	}

	want := time.Date(2026, 12, 18, 17, 0, 0, 0, time.UTC)
	if !event.Start.Equal(want) || !event.End.Equal(want.Add(30*time.Minute)) {
		t.Fatalf("range = %v..%v", event.Start, event.End)
	}
}

func TestParseCalendarEventInvalid(t *testing.T) {
	for _, input := range []string{"", "   ", "BEGIN:VCALENDAR\nEND:VCALENDAR"} {
		if got := ParseCalendarEvent(input); got != nil {
			t.Fatalf("expected nil for %q, got %+v", input, got)
		}
	}
}
