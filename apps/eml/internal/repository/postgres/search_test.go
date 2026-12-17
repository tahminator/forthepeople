package postgres

import (
	"reflect"
	"testing"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
)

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
		{name: "dash alone", phrases: []string{"-"}, none: true},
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

func TestSearchTextQuery(t *testing.T) {
	tests := []struct {
		name    string
		include []string
		exclude []string
		want    string
		none    bool
	}{
		{name: "empty", none: true},
		{name: "include and exclude word", include: []string{"invoice"}, exclude: []string{"spam"}, want: "('invoice':*) & !('spam':*)"},
		{name: "exclude only word", exclude: []string{"promo"}, want: "!('promo':*)"},
		{name: "exclude phrase", include: []string{"report"}, exclude: []string{"net 30"}, want: "('report':*) & !('net' <-> '30':*)"},
		{name: "punctuation only exclude ignored", include: []string{"invoice"}, exclude: []string{"---"}, want: "('invoice':*)"},
		{name: "only punctuation everywhere", include: []string{"-"}, exclude: []string{"..."}, none: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := SearchTextQuery(tt.include, tt.exclude)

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

func TestLikePatternsAndAttachmentKinds(t *testing.T) {
	if got := likePatterns(nil); got == nil || len(got) != 0 {
		t.Fatalf("likePatterns(nil) = %#v, want empty non-nil slice", got)
	}

	if got := likePatterns([]string{"100%", "a_b"}); !reflect.DeepEqual(got, []string{`%100\%%`, `%a\_b%`}) {
		t.Fatalf("likePatterns = %v", got)
	}

	if got := attachmentKinds(nil); got == nil || len(got) != 0 {
		t.Fatalf("attachmentKinds(nil) = %#v, want empty non-nil slice", got)
	}

	if got := attachmentKinds([]domain.AttachmentKind{domain.AttachmentKindImage, domain.AttachmentKindPDF}); !reflect.DeepEqual(got, []string{"image", "pdf"}) {
		t.Fatalf("attachmentKinds = %v", got)
	}
}
