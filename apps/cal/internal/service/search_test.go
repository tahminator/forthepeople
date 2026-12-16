package service

import (
	"slices"
	"testing"
	"time"

	"github.com/tahminator/forthepeople/apps/cal/internal/domain"
)

func TestParseEventSearch(t *testing.T) {
	loc := time.FixedZone("EST", -5*3600)
	search := ParseEventSearchAt(`"team sync" -cancelled calendar:Work -calendar:Personal with:alice@example.com is:invite has:meet is:allday is:recurring after:2026-03-01 before:2026-03-10 unknown:foo`, loc)

	if !slices.Equal(search.Text, []string{"team sync", "unknown:foo"}) {
		t.Errorf("Text = %v", search.Text)
	}

	if !slices.Equal(search.ExcludeText, []string{"cancelled"}) {
		t.Errorf("ExcludeText = %v", search.ExcludeText)
	}

	if !slices.Equal(search.Calendar, []string{"Work"}) || !slices.Equal(search.ExcludeCalendar, []string{"Personal"}) {
		t.Errorf("Calendar = %v, ExcludeCalendar = %v", search.Calendar, search.ExcludeCalendar)
	}

	if !slices.Equal(search.With, []string{"alice@example.com"}) {
		t.Errorf("With = %v", search.With)
	}

	if len(search.Status) != 1 || search.Status[0] != domain.AttendeeStatusNeedsAction {
		t.Errorf("Status = %v", search.Status)
	}

	if search.HasConference == nil || !*search.HasConference {
		t.Errorf("HasConference = %v", search.HasConference)
	}

	if search.AllDay == nil || !*search.AllDay {
		t.Errorf("AllDay = %v", search.AllDay)
	}

	if search.Recurring == nil || !*search.Recurring {
		t.Errorf("Recurring = %v", search.Recurring)
	}

	wantAfter := time.Date(2026, time.March, 1, 0, 0, 0, 0, loc).UTC()
	wantBefore := time.Date(2026, time.March, 10, 0, 0, 0, 0, loc).UTC()

	if search.After == nil || !search.After.Equal(wantAfter) {
		t.Errorf("After = %v, want %v", search.After, wantAfter)
	}

	if search.Before == nil || !search.Before.Equal(wantBefore) {
		t.Errorf("Before = %v, want %v", search.Before, wantBefore)
	}
}
