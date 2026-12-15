package postgres

import "testing"

func TestTextSearchQuery(t *testing.T) {
	tests := []struct {
		name    string
		phrases []string
		want    string
		none    bool
	}{
		{name: "none", none: true},
		{name: "single word", phrases: []string{"invoice"}, want: "('invoice':*)"},
		{name: "two phrases", phrases: []string{"invoice", "march"}, want: "('invoice':*) & ('march':*)"},
		{name: "quoted phrase", phrases: []string{"project plan"}, want: "('project' <-> 'plan':*)"},
		{name: "email kept", phrases: []string{"ada@example.com"}, want: "('ada@example.com':*)"},
		{name: "tsquery syntax stripped", phrases: []string{"foo&bar|baz!(qux):*<->'x\\"}, want: "('foobarbazqux-x':*)"},
		{name: "only punctuation", phrases: []string{"&&& ' ()", "..."}, none: true},
		{name: "unicode", phrases: []string{"café"}, want: "('café':*)"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := TextSearchQuery(tt.phrases)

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

func TestEscapeLike(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{in: "plain", want: "plain"},
		{in: "100%", want: `100\%`},
		{in: "a_b", want: `a\_b`},
		{in: `back\slash`, want: `back\\slash`},
	}

	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			if got := EscapeLike(tt.in); got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}
