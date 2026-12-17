package postgres

import (
	"reflect"
	"testing"

	"github.com/tahminator/forthepeople/apps/cal/internal/domain"
)

func TestEventTextQuery(t *testing.T) {
	tests := []struct {
		name    string
		include []string
		exclude []string
		want    string
		none    bool
	}{
		{name: "empty", none: true},
		{name: "single word", include: []string{"standup"}, want: "('standup':*)"},
		{name: "words joined", include: []string{"team", "sync"}, want: "('team':*) & ('sync':*)"},
		{name: "phrase", include: []string{"design review"}, want: "('design' <-> 'review':*)"},
		{name: "email kept", include: []string{"ada@example.com"}, want: "('ada@example.com':*)"},
		{name: "tsquery syntax stripped", include: []string{"foo&bar|baz!(qux):*<->'x\\"}, want: "('foobarbazqux-x':*)"},
		{name: "unicode", include: []string{"café"}, want: "('café':*)"},
		{name: "negated word", include: []string{"lunch"}, exclude: []string{"friday"}, want: "('lunch':*) & !('friday':*)"},
		{name: "negated phrase only", exclude: []string{"all hands"}, want: "!('all' <-> 'hands':*)"},
		{name: "punctuation ignored", include: []string{"standup"}, exclude: []string{"---"}, want: "('standup':*)"},
		{name: "only punctuation", include: []string{"&&& ' ()", "-"}, exclude: []string{"..."}, none: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := eventTextQuery(tt.include, tt.exclude)

			if tt.none {
				if got != nil {
					t.Fatalf("got %q, want nil", *got)
				}

				return
			}

			if got == nil || *got != tt.want {
				t.Fatalf("got %v, want %q", got, tt.want)
			}
		})
	}
}

func TestLikeEscape(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{in: "plain", want: "plain"},
		{in: "100%", want: `100\%`},
		{in: "a_b", want: `a\_b`},
		{in: `back\slash`, want: `back\\slash`},
		{in: `%_\`, want: `\%\_\\`},
	}

	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			if got := likeEscape(tt.in); got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestContainsPatternsAndStatuses(t *testing.T) {
	if got := containsPatterns(nil); got == nil || len(got) != 0 {
		t.Fatalf("containsPatterns(nil) = %#v, want empty non-nil slice", got)
	}

	if got := containsPatterns([]string{"100%", "a_b"}); !reflect.DeepEqual(got, []string{`%100\%%`, `%a\_b%`}) {
		t.Fatalf("containsPatterns = %v", got)
	}

	if got := attendeeStatuses(nil); got == nil || len(got) != 0 {
		t.Fatalf("attendeeStatuses(nil) = %#v, want empty non-nil slice", got)
	}

	statuses := []domain.AttendeeStatus{domain.AttendeeStatusNeedsAction, domain.AttendeeStatusDeclined}

	if got := attendeeStatuses(statuses); !reflect.DeepEqual(got, []string{"needs-action", "declined"}) {
		t.Fatalf("attendeeStatuses = %v", got)
	}
}
