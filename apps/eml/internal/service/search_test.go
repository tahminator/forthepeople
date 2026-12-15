package service

import (
	"reflect"
	"testing"
	"time"

	"github.com/tahminator/eml/internal/domain"
)

func boolPtr(value bool) *bool {
	return &value
}

func rolePtr(role domain.FolderRole) *domain.FolderRole {
	return &role
}

func datePtr(month time.Month, day int) *time.Time {
	date := time.Date(2026, month, day, 0, 0, 0, 0, time.UTC)

	return &date
}

func TestParseSearch(t *testing.T) {
	tests := []struct {
		name  string
		query string
		want  domain.Search
	}{
		{name: "empty", query: "", want: domain.Search{}},
		{name: "blank", query: "   \t ", want: domain.Search{}},
		{name: "words", query: "quarterly  report", want: domain.Search{Text: []string{"quarterly", "report"}}},
		{name: "quoted phrase", query: `"project plan" budget`, want: domain.Search{Text: []string{"project plan", "budget"}}},
		{name: "unterminated quote", query: `"project plan`, want: domain.Search{Text: []string{"project plan"}}},
		{name: "empty quotes", query: `"" x`, want: domain.Search{Text: []string{"x"}}},
		{name: "quoted operator is text", query: `"from:ada"`, want: domain.Search{Text: []string{"from:ada"}}},
		{name: "from", query: "from:ada@example.com", want: domain.Search{From: []string{"ada@example.com"}}},
		{name: "operator is case insensitive", query: "FROM:Ada Subject:Hi", want: domain.Search{From: []string{"Ada"}, Subject: []string{"Hi"}}},
		{name: "quoted operator value", query: `from:"Ada Lovelace" report`, want: domain.Search{From: []string{"Ada Lovelace"}, Text: []string{"report"}}},
		{name: "to and subject", query: `to:bob subject:"q3 numbers"`, want: domain.Search{To: []string{"bob"}, Subject: []string{"q3 numbers"}}},
		{name: "repeated operators", query: "from:a from:b", want: domain.Search{From: []string{"a", "b"}}},
		{name: "is unread", query: "is:unread", want: domain.Search{Unread: boolPtr(true)}},
		{name: "is read", query: "is:read", want: domain.Search{Unread: boolPtr(false)}},
		{name: "is starred", query: "is:starred", want: domain.Search{Starred: boolPtr(true)}},
		{name: "has attachment", query: "has:attachment", want: domain.Search{HasAttachment: boolPtr(true)}},
		{name: "has attachments", query: "has:attachments", want: domain.Search{HasAttachment: boolPtr(true)}},
		{name: "in role", query: "in:trash", want: domain.Search{Role: rolePtr(domain.FolderRoleTrash)}},
		{name: "in role case", query: "In:SENT", want: domain.Search{Role: rolePtr(domain.FolderRoleSent)}},
		{name: "before", query: "before:2026-03-14", want: domain.Search{Before: datePtr(time.March, 14)}},
		{name: "after", query: "after:2026-01-02", want: domain.Search{After: datePtr(time.January, 2)}},
		{name: "unknown operator is text", query: "color:red", want: domain.Search{Text: []string{"color:red"}}},
		{name: "unknown is value is text", query: "is:archived", want: domain.Search{Text: []string{"is:archived"}}},
		{name: "unknown has value is text", query: "has:drive", want: domain.Search{Text: []string{"has:drive"}}},
		{name: "unknown in value is text", query: "in:other in:nowhere", want: domain.Search{Text: []string{"in:other", "in:nowhere"}}},
		{name: "invalid date is text", query: "before:yesterday after:2026-13-01", want: domain.Search{Text: []string{"before:yesterday", "after:2026-13-01"}}},
		{name: "empty operator value is text", query: "from: report", want: domain.Search{Text: []string{"from:", "report"}}},
		{name: "colon alone is text", query: ": x", want: domain.Search{Text: []string{":", "x"}}},
		{name: "time is text", query: "meet at 10:30", want: domain.Search{Text: []string{"meet", "at", "10:30"}}},
		{
			name:  "mixed",
			query: `invoice from:billing@acme.com is:unread has:attachment after:2026-01-01 before:2026-02-01 in:archive "net 30"`,
			want: domain.Search{
				Text:          []string{"invoice", "net 30"},
				From:          []string{"billing@acme.com"},
				Unread:        boolPtr(true),
				HasAttachment: boolPtr(true),
				Role:          rolePtr(domain.FolderRoleArchive),
				After:         datePtr(time.January, 1),
				Before:        datePtr(time.February, 1),
			},
		},
		{name: "tsquery syntax stays text", query: "a&b | !c (d) :*", want: domain.Search{Text: []string{"a&b", "|", "!c", "(d)", ":*"}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ParseSearch(tt.query); !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}
