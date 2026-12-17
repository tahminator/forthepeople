package domain

import (
	"encoding/base64"
	"errors"
	"testing"
	"time"
	"uuid"

	"github.com/tahminator/forthepeople/internal/errs"
)

func TestEventCursorRoundTrip(t *testing.T) {
	id := uuid.MustParse("01938a3c-7b4e-7c3a-9f00-0123456789ab")
	start := time.Date(2026, 12, 18, 10, 30, 0, 123456000, time.FixedZone("EST", -5*60*60))

	parsed, err := ParseEventCursor(EventCursor{Start: start, ID: id}.Encode())
	if err != nil {
		t.Fatalf("ParseEventCursor: %v", err)
	}

	if !parsed.Start.Equal(start) || parsed.Start.Location() != time.UTC || parsed.ID != id {
		t.Fatalf("got %+v, want %v %v in UTC", parsed, start, id)
	}

	draft, err := ParseEventDraftCursor(EventDraftCursor{UpdatedAt: start, ID: id}.Encode())
	if err != nil {
		t.Fatalf("ParseEventDraftCursor: %v", err)
	}

	if !draft.UpdatedAt.Equal(start) || draft.ID != id {
		t.Fatalf("got %+v, want %v %v", draft, start, id)
	}
}

func TestParseEventCursor(t *testing.T) {
	encode := func(raw string) string {
		return base64.RawURLEncoding.EncodeToString([]byte(raw))
	}

	tests := []struct {
		name  string
		value string
		empty bool
	}{
		{name: "empty means first page", value: "", empty: true},
		{name: "not base64", value: "***"},
		{name: "padded base64", value: base64.URLEncoding.EncodeToString([]byte("1|xy"))},
		{name: "no separator", value: encode("1700000000000000")},
		{name: "bad time", value: encode("soon|01938a3c-7b4e-7c3a-9f00-0123456789ab")},
		{name: "bad id", value: encode("1700000000000000|nope")},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cursor, err := ParseEventCursor(tt.value)

			if tt.empty {
				if cursor != nil || err != nil {
					t.Fatalf("got %+v, %v; want nil, nil", cursor, err)
				}

				return
			}

			if cursor != nil || !errors.Is(err, errs.ErrInvalid) {
				t.Fatalf("got %+v, %v; want ErrInvalid", cursor, err)
			}

			draft, err := ParseEventDraftCursor(tt.value)
			if draft != nil || !errors.Is(err, errs.ErrInvalid) {
				t.Fatalf("draft cursor got %+v, %v; want ErrInvalid", draft, err)
			}
		})
	}
}
