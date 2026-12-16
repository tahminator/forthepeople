package service

import (
	"reflect"
	"testing"
	"time"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
)

func boolPtr(value bool) *bool {
	return &value
}

func int64Ptr(value int64) *int64 {
	return &value
}

func rolePtr(role domain.FolderRole) *domain.FolderRole {
	return &role
}

func datePtr(month time.Month, day int) *time.Time {
	date := time.Date(2026, month, day, 0, 0, 0, 0, time.UTC)

	return &date
}

func timePtr(value time.Time) *time.Time {
	utc := value.UTC()

	return &utc
}

func TestParseSearch(t *testing.T) {
	fixedNow := time.Date(2026, time.June, 15, 12, 30, 0, 0, time.UTC)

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
		{name: "cc", query: `cc:carol CC:"Carol White"`, want: domain.Search{Cc: []string{"carol", "Carol White"}}},
		{name: "repeated operators", query: "from:a from:b", want: domain.Search{From: []string{"a", "b"}}},
		{name: "is unread", query: "is:unread", want: domain.Search{Unread: boolPtr(true)}},
		{name: "is read", query: "is:read", want: domain.Search{Unread: boolPtr(false)}},
		{name: "is starred", query: "is:starred", want: domain.Search{Starred: boolPtr(true)}},
		{name: "is important", query: "is:important", want: domain.Search{Important: boolPtr(true)}},
		{name: "has attachment", query: "has:attachment", want: domain.Search{HasAttachment: boolPtr(true)}},
		{name: "has attachments", query: "has:attachments", want: domain.Search{HasAttachment: boolPtr(true)}},
		{
			name:  "has attachment kinds",
			query: "has:image has:images has:pdf has:video has:audio has:document has:doc",
			want: domain.Search{
				AttachmentKinds: []domain.AttachmentKind{
					domain.AttachmentKindImage,
					domain.AttachmentKindImage,
					domain.AttachmentKindPDF,
					domain.AttachmentKindVideo,
					domain.AttachmentKindAudio,
					domain.AttachmentKindDocument,
					domain.AttachmentKindDocument,
				},
			},
		},
		{
			name:  "contains attachment kinds and text",
			query: `contains:image contains:images contains:pdf contains:video contains:audio contains:document contains:doc contains:attachments contains:"net 30" contains:Invoice`,
			want: domain.Search{
				AttachmentKinds: []domain.AttachmentKind{
					domain.AttachmentKindImage,
					domain.AttachmentKindImage,
					domain.AttachmentKindPDF,
					domain.AttachmentKindVideo,
					domain.AttachmentKindAudio,
					domain.AttachmentKindDocument,
					domain.AttachmentKindDocument,
				},
				HasAttachment: boolPtr(true),
				ContainsText:  []string{"net 30", "Invoice"},
			},
		},
		{
			name:  "filename aliases",
			query: `filename:report.pdf file:"tax return.pdf" attachment:notes.txt`,
			want:  domain.Search{Filename: []string{"report.pdf", "tax return.pdf", "notes.txt"}},
		},
		{name: "in role", query: "in:trash", want: domain.Search{Role: rolePtr(domain.FolderRoleTrash)}},
		{name: "in role case", query: "In:SENT", want: domain.Search{Role: rolePtr(domain.FolderRoleSent)}},
		{name: "before", query: "before:2026-03-14", want: domain.Search{Before: datePtr(time.March, 14)}},
		{name: "after", query: "after:2026-01-02", want: domain.Search{After: datePtr(time.January, 2)}},
		{
			name:  "newer than",
			query: "newer_than:7d",
			want:  domain.Search{After: timePtr(fixedNow.AddDate(0, 0, -7))},
		},
		{
			name:  "newer than weeks months years hours",
			query: "newer_than:2w older_than:3m",
			want: domain.Search{
				After:  timePtr(fixedNow.AddDate(0, 0, -14)),
				Before: timePtr(fixedNow.AddDate(0, -3, 0)),
			},
		},
		{
			name:  "older than year and hours",
			query: "newer_than:12h older_than:1y",
			want: domain.Search{
				After:  timePtr(fixedNow.Add(-12 * time.Hour)),
				Before: timePtr(fixedNow.AddDate(-1, 0, 0)),
			},
		},
		{
			name:  "larger and smaller sizes",
			query: "larger:500 smaller:10k",
			want: domain.Search{
				MinSizeBytes: int64Ptr(500),
				MaxSizeBytes: int64Ptr(10 * 1024),
			},
		},
		{
			name:  "size units and tightening",
			query: "larger:10kb larger:5mb smaller:1g smaller:2m",
			want: domain.Search{
				MinSizeBytes: int64Ptr(5 * 1024 * 1024),
				MaxSizeBytes: int64Ptr(2 * 1024 * 1024),
			},
		},
		{
			name:  "negated text and phrases",
			query: `-spamword -"spam phrase" -"from:ada" -"" keep`,
			want: domain.Search{
				Text:        []string{"keep"},
				ExcludeText: []string{"spamword", "spam phrase", "from:ada"},
			},
		},
		{
			name:  "negated operators",
			query: `-from:alice -from:"Ada Lovelace" -to:bob -cc:sales -subject:promo -is:read -is:starred -is:important -has:attachment -contains:image -contains:promo -filename:zip`,
			want: domain.Search{
				ExcludeFrom:            []string{"alice", "Ada Lovelace"},
				ExcludeTo:              []string{"bob"},
				ExcludeCc:              []string{"sales"},
				ExcludeSubject:         []string{"promo"},
				ExcludeFilename:        []string{"zip"},
				ExcludeContainsText:    []string{"promo"},
				ExcludeAttachmentKinds: []domain.AttachmentKind{domain.AttachmentKindImage},
				Unread:                 boolPtr(true),
				Starred:                boolPtr(false),
				Important:              boolPtr(false),
				HasAttachment:          boolPtr(false),
			},
		},
		{
			name:  "negated is unread and has pdf",
			query: "-is:unread -has:pdf -file:exe -attachment:dmg",
			want: domain.Search{
				Unread:                 boolPtr(false),
				ExcludeAttachmentKinds: []domain.AttachmentKind{domain.AttachmentKindPDF},
				ExcludeFilename:        []string{"exe", "dmg"},
			},
		},
		{name: "from value starting with dash", query: `from:"-alice"`, want: domain.Search{From: []string{"-alice"}}},
		{name: "unknown operator is text", query: "color:red", want: domain.Search{Text: []string{"color:red"}}},
		{name: "unknown is value is text", query: "is:archived", want: domain.Search{Text: []string{"is:archived"}}},
		{name: "unknown has value is text", query: "has:drive", want: domain.Search{Text: []string{"has:drive"}}},
		{name: "unknown in value is text", query: "in:other in:nowhere", want: domain.Search{Text: []string{"in:other", "in:nowhere"}}},
		{name: "invalid date is text", query: "before:yesterday after:2026-13-01", want: domain.Search{Text: []string{"before:yesterday", "after:2026-13-01"}}},
		{name: "invalid relative date is text", query: "newer_than:0d older_than:7x newer_than:-3d older_than:d", want: domain.Search{Text: []string{"newer_than:0d", "older_than:7x", "newer_than:-3d", "older_than:d"}}},
		{name: "invalid size is text", query: "larger:abc smaller:1.5m larger:-5m smaller:kb", want: domain.Search{Text: []string{"larger:abc", "smaller:1.5m", "larger:-5m", "smaller:kb"}}},
		{name: "dash edge cases stay text", query: "- -- --foo -unknown:red -is:archived -in:trash -before:2026-01-01 -larger:5m -from: -10:30", want: domain.Search{Text: []string{"-", "--", "--foo", "-unknown:red", "-is:archived", "-in:trash", "-before:2026-01-01", "-larger:5m", "-from:", "-10:30"}}},
		{name: "empty operator value is text", query: "from: contains: report", want: domain.Search{Text: []string{"from:", "contains:", "report"}}},
		{name: "colon alone is text", query: ": x", want: domain.Search{Text: []string{":", "x"}}},
		{name: "time is text", query: "meet at 10:30", want: domain.Search{Text: []string{"meet", "at", "10:30"}}},
		{
			name:  "mixed",
			query: `invoice from:billing@acme.com cc:finance is:unread is:important has:attachment contains:pdf larger:10k newer_than:2w in:archive "net 30" -draft`,
			want: domain.Search{
				Text:            []string{"invoice", "net 30"},
				ExcludeText:     []string{"draft"},
				From:            []string{"billing@acme.com"},
				Cc:              []string{"finance"},
				AttachmentKinds: []domain.AttachmentKind{domain.AttachmentKindPDF},
				Unread:          boolPtr(true),
				Important:       boolPtr(true),
				HasAttachment:   boolPtr(true),
				MinSizeBytes:    int64Ptr(10 * 1024),
				Role:            rolePtr(domain.FolderRoleArchive),
				After:           timePtr(fixedNow.AddDate(0, 0, -14)),
			},
		},
		{name: "tsquery syntax stays text", query: "a&b | !c (d) :*", want: domain.Search{Text: []string{"a&b", "|", "!c", "(d)", ":*"}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ParseSearchAt(tt.query, fixedNow); !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestParseSearchSmoke(t *testing.T) {
	got := ParseSearch("is:important cc:team@example.com")

	if got.Important == nil || !*got.Important || len(got.Cc) != 1 || got.Cc[0] != "team@example.com" {
		t.Fatalf("got %+v", got)
	}
}

func TestSearchEmpty(t *testing.T) {
	if !(domain.Search{}).Empty() {
		t.Fatal("zero Search must be empty")
	}

	nonEmpty := []struct {
		name   string
		search domain.Search
	}{
		{name: "text", search: domain.Search{Text: []string{"a"}}},
		{name: "exclude text", search: domain.Search{ExcludeText: []string{"a"}}},
		{name: "cc", search: domain.Search{Cc: []string{"a"}}},
		{name: "exclude cc", search: domain.Search{ExcludeCc: []string{"a"}}},
		{name: "filename", search: domain.Search{Filename: []string{"a"}}},
		{name: "exclude filename", search: domain.Search{ExcludeFilename: []string{"a"}}},
		{name: "contains text", search: domain.Search{ContainsText: []string{"a"}}},
		{name: "exclude contains text", search: domain.Search{ExcludeContainsText: []string{"a"}}},
		{name: "attachment kinds", search: domain.Search{AttachmentKinds: []domain.AttachmentKind{domain.AttachmentKindImage}}},
		{name: "exclude attachment kinds", search: domain.Search{ExcludeAttachmentKinds: []domain.AttachmentKind{domain.AttachmentKindImage}}},
		{name: "important", search: domain.Search{Important: boolPtr(true)}},
		{name: "min size", search: domain.Search{MinSizeBytes: int64Ptr(10)}},
		{name: "max size", search: domain.Search{MaxSizeBytes: int64Ptr(10)}},
	}

	for _, tt := range nonEmpty {
		t.Run(tt.name, func(t *testing.T) {
			if tt.search.Empty() {
				t.Fatalf("%s search must not be empty", tt.name)
			}
		})
	}
}
