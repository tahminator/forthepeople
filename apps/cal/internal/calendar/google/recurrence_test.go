package google

import "testing"

func TestRecurrenceText(t *testing.T) {
	tests := []struct {
		name string
		rule string
		want string
	}{
		{name: "empty", rule: "", want: ""},
		{name: "weekly on days", rule: "RRULE:FREQ=WEEKLY;BYDAY=MO,FR", want: "Repeats weekly on Mon, Fri"},
		{name: "daily", rule: "RRULE:FREQ=DAILY", want: "Repeats daily"},
		{name: "every two weeks", rule: "RRULE:FREQ=WEEKLY;INTERVAL=2;BYDAY=TU", want: "Every 2 weeks on Tue"},
		{name: "every three months", rule: "RRULE:FREQ=MONTHLY;INTERVAL=3", want: "Every 3 months"},
		{name: "yearly", rule: "RRULE:FREQ=YEARLY", want: "Repeats yearly"},
		{name: "unknown frequency", rule: "RRULE:FREQ=SECONDLY", want: "Repeats"},
		{name: "unknown day tokens skipped", rule: "RRULE:FREQ=WEEKLY;BYDAY=XX", want: "Repeats weekly"},
		{name: "lowercase without prefix", rule: "freq=daily;interval=1", want: "Repeats daily"},
		{name: "count", rule: "RRULE:FREQ=DAILY;COUNT=5", want: "Repeats daily, 5 times"},
		{name: "count once", rule: "RRULE:FREQ=DAILY;COUNT=1", want: "Repeats daily, once"},
		{name: "until timestamp", rule: "RRULE:FREQ=WEEKLY;BYDAY=WE;UNTIL=20261231T235959Z", want: "Repeats weekly on Wed, until Dec 31, 2026"},
		{name: "until date", rule: "RRULE:FREQ=MONTHLY;UNTIL=20270115", want: "Repeats monthly, until Jan 15, 2027"},
		{name: "rule after exdate", rule: "EXDATE;TZID=America/New_York:20261222T100000\nRRULE:FREQ=WEEKLY;BYDAY=TU", want: "Repeats weekly on Tue"},
		{name: "no rrule line", rule: "RDATE:20261222", want: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := RecurrenceText(tt.rule); got != tt.want {
				t.Fatalf("RecurrenceText(%q) = %q, want %q", tt.rule, got, tt.want)
			}
		})
	}
}
