package gmail

import (
	"context"
	"errors"
	"net/http"
	"reflect"
	"slices"
	"strconv"
	"testing"
	"time"

	gmailapi "google.golang.org/api/gmail/v1"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/apps/eml/internal/mail"
)

func init() {
	fetchInterval = 0
	retryBaseWait = 0
}

var testLabels = []*gmailapi.Label{
	{Id: "INBOX", Name: "INBOX", Type: "system"},
	{Id: "SENT", Name: "SENT", Type: "system"},
	{Id: "DRAFT", Name: "DRAFT", Type: "system"},
	{Id: "TRASH", Name: "TRASH", Type: "system"},
	{Id: "SPAM", Name: "SPAM", Type: "system"},
	{Id: "STARRED", Name: "STARRED", Type: "system"},
	{Id: "UNREAD", Name: "UNREAD", Type: "system"},
	{Id: "CATEGORY_PERSONAL", Name: "CATEGORY_PERSONAL", Type: "system"},
	{Id: "Label_1", Name: "Receipts", Type: "user"},
}

func folderIDs(memberships []mail.FolderMembership) []string {
	ids := make([]string, 0, len(memberships))

	for _, membership := range memberships {
		ids = append(ids, membership.FolderExternalID)
	}

	return ids
}

func TestRemoteFolders(t *testing.T) {
	got := map[string]domain.FolderRole{}

	for _, folder := range remoteFolders(testLabels) {
		got[folder.ExternalID] = folder.Role
	}

	want := map[string]domain.FolderRole{
		archiveFolderID: domain.FolderRoleArchive,
		"INBOX":         domain.FolderRoleInbox,
		"SENT":          domain.FolderRoleSent,
		"DRAFT":         domain.FolderRoleDrafts,
		"TRASH":         domain.FolderRoleTrash,
		"SPAM":          domain.FolderRoleSpam,
		"STARRED":       domain.FolderRoleStarred,
		"Label_1":       domain.FolderRoleOther,
	}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("folders = %v, want %v", got, want)
	}
}

func TestMemberships(t *testing.T) {
	folders := newFolderSet(remoteFolders(testLabels))

	tests := []struct {
		name   string
		labels []string
		want   []string
	}{
		{name: "inbox", labels: []string{"INBOX", "UNREAD", "CATEGORY_PERSONAL"}, want: []string{"INBOX"}},
		{name: "archived", labels: []string{"UNREAD"}, want: []string{archiveFolderID}},
		{name: "archived with user label", labels: []string{"Label_1", "STARRED"}, want: []string{"Label_1", "STARRED", archiveFolderID}},
		{name: "sent only", labels: []string{"SENT"}, want: []string{"SENT", archiveFolderID}},
		{name: "trash hides inbox", labels: []string{"INBOX", "TRASH"}, want: []string{"TRASH"}},
		{name: "spam", labels: []string{"SPAM"}, want: []string{"SPAM"}},
		{name: "draft", labels: []string{"DRAFT"}, want: []string{"DRAFT"}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := folderIDs(folders.memberships(test.labels))

			if !slices.Equal(got, test.want) {
				t.Fatalf("memberships = %v, want %v", got, test.want)
			}
		})
	}
}

func metadataMessage(id string, labels ...string) *gmailapi.Message {
	return &gmailapi.Message{
		Id:           id,
		ThreadId:     "thread-" + id,
		LabelIds:     labels,
		Snippet:      "it&#39;s here",
		InternalDate: 1_700_000_000_000,
		SizeEstimate: 1234,
		Payload: &gmailapi.MessagePart{
			MimeType: "multipart/mixed",
			Headers: []*gmailapi.MessagePartHeader{
				{Name: "From", Value: "Ada Lovelace <ada@example.com>"},
				{Name: "To", Value: "bob@example.com, Carol <carol@example.com>"},
				{Name: "Subject", Value: "=?UTF-8?Q?Caf=C3=A9?="},
				{Name: "Date", Value: "Tue, 14 Nov 2023 22:13:20 +0000"},
				{Name: "Message-ID", Value: "<m-" + id + "@example.com>"},
				{Name: "References", Value: "<a@example.com> <b@example.com>"},
			},
			Parts: []*gmailapi.MessagePart{
				{PartId: "0", MimeType: "text/plain"},
				{PartId: "1", MimeType: "application/pdf", Filename: "report.pdf", Body: &gmailapi.MessagePartBody{AttachmentId: "att", Size: 42}},
			},
		},
	}
}

func serveLabels(fake *fakeGmail) {
	fake.handle("GET /gmail/v1/users/me/labels", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, gmailapi.ListLabelsResponse{Labels: testLabels})
	})
}

func serveMessages(fake *fakeGmail, messages map[string]*gmailapi.Message) {
	fake.handle("GET /gmail/v1/users/me/messages/{id}", func(w http.ResponseWriter, r *http.Request) {
		message, ok := messages[r.PathValue("id")]
		if !ok {
			writeStatus(http.StatusNotFound)(w, r)

			return
		}

		writeJSON(w, message)
	})
}

func TestFullSync(t *testing.T) {
	fake := newFakeGmail()
	serveLabels(fake)

	fake.handle("GET /gmail/v1/users/me/profile", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, gmailapi.Profile{EmailAddress: "me@example.com", HistoryId: 500})
	})

	fake.handle("GET /gmail/v1/users/me/messages", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("pageToken") == "" {
			writeJSON(w, gmailapi.ListMessagesResponse{
				Messages:      []*gmailapi.Message{{Id: "m1"}, {Id: "m2"}},
				NextPageToken: "page-2",
			})

			return
		}

		writeJSON(w, gmailapi.ListMessagesResponse{Messages: []*gmailapi.Message{{Id: "gone"}, {Id: "m3"}, {Id: "m4"}}})
	})

	serveMessages(fake, map[string]*gmailapi.Message{
		"m1": metadataMessage("m1", "INBOX", "UNREAD"),
		"m2": metadataMessage("m2", "STARRED"),
		"m3": metadataMessage("m3", "INBOX"),
		"m4": metadataMessage("m4", "INBOX"),
	})

	sink := &fakeSink{}
	since := time.Unix(1_690_000_000, 0)

	cursor, err := fake.provider(t).Sync(context.Background(), mail.Account{}, mail.SyncRequest{Since: since, Max: 4}, sink)
	if err != nil {
		t.Fatalf("Sync: %v", err)
	}

	if cursor.HistoryID == nil || *cursor.HistoryID != "500" {
		t.Fatalf("cursor = %v, want 500", cursor.HistoryID)
	}

	paths := fake.paths()
	profileAt := slices.Index(paths, "GET /gmail/v1/users/me/profile")
	listAt := slices.Index(paths, "GET /gmail/v1/users/me/messages")

	if profileAt < 0 || listAt < profileAt {
		t.Fatalf("profile must be read before listing, got %v", paths)
	}

	lists := fake.find(http.MethodGet, "/gmail/v1/users/me/messages")
	if len(lists) != 2 {
		t.Fatalf("list calls = %d, want 2", len(lists))
	}

	if q := lists[0].query["q"]; !slices.Equal(q, []string{"after:1690000000"}) {
		t.Fatalf("q = %v", q)
	}

	if size := lists[1].query["maxResults"]; !slices.Equal(size, []string{"2"}) {
		t.Fatalf("second page maxResults = %v, want 2", size)
	}

	var ids []string

	for _, message := range sink.messages {
		ids = append(ids, message.ExternalID)
	}

	if !slices.Equal(ids, []string{"m1", "m2", "m3"}) {
		t.Fatalf("messages = %v", ids)
	}

	if len(sink.folders) == 0 {
		t.Fatal("folders were not sent to the sink")
	}

	first := sink.messages[0]

	if first.IsRead || first.IsStarred || !sink.messages[1].IsStarred || !sink.messages[1].IsRead {
		t.Fatalf("flags wrong: %+v %+v", first, sink.messages[1])
	}

	if got := folderIDs(sink.messages[1].Folders); !slices.Equal(got, []string{"STARRED", archiveFolderID}) {
		t.Fatalf("m2 folders = %v", got)
	}

	if *first.ThreadKey != "thread-m1" || first.Subject != "Café" || first.Snippet != "it's here" {
		t.Fatalf("message fields wrong: %+v", first)
	}

	if first.From != (domain.Address{Name: "Ada Lovelace", Email: "ada@example.com"}) || len(first.To) != 2 || first.To[1].Name != "Carol" {
		t.Fatalf("addresses wrong: %+v %+v", first.From, first.To)
	}

	if !first.ReceivedAt.Equal(time.UnixMilli(1_700_000_000_000)) || first.SentAt == nil || !first.SentAt.Equal(time.Unix(1_700_000_000, 0)) {
		t.Fatalf("times wrong: %v %v", first.ReceivedAt, first.SentAt)
	}

	if *first.MessageIDHeader != "<m-m1@example.com>" || len(first.References) != 2 {
		t.Fatalf("threading headers wrong: %+v", first)
	}

	if len(first.Attachments) != 1 || first.Attachments[0].ExternalID != "1" || first.Attachments[0].Filename != "report.pdf" {
		t.Fatalf("attachments = %+v", first.Attachments)
	}
}

func TestIncrementalSync(t *testing.T) {
	fake := newFakeGmail()
	serveLabels(fake)

	fake.handle("GET /gmail/v1/users/me/history", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("pageToken") == "" {
			writeJSON(w, gmailapi.ListHistoryResponse{
				History: []*gmailapi.History{
					{MessagesAdded: []*gmailapi.HistoryMessageAdded{{Message: &gmailapi.Message{Id: "new"}}}},
					{LabelsAdded: []*gmailapi.HistoryLabelAdded{{Message: &gmailapi.Message{Id: "flagged"}, LabelIds: []string{"STARRED"}}}},
					{MessagesAdded: []*gmailapi.HistoryMessageAdded{{Message: &gmailapi.Message{Id: "brief"}}}},
				},
				HistoryId:     800,
				NextPageToken: "next",
			})

			return
		}

		writeJSON(w, gmailapi.ListHistoryResponse{
			History: []*gmailapi.History{
				{MessagesDeleted: []*gmailapi.HistoryMessageDeleted{{Message: &gmailapi.Message{Id: "brief"}}}},
				{MessagesDeleted: []*gmailapi.HistoryMessageDeleted{{Message: &gmailapi.Message{Id: "old"}}}},
				{LabelsRemoved: []*gmailapi.HistoryLabelRemoved{{Message: &gmailapi.Message{Id: "vanished"}, LabelIds: []string{"INBOX"}}}},
			},
			HistoryId: 900,
		})
	})

	serveMessages(fake, map[string]*gmailapi.Message{
		"new":     metadataMessage("new", "INBOX", "UNREAD"),
		"flagged": {Id: "flagged", LabelIds: []string{"INBOX", "STARRED"}},
	})

	sink := &fakeSink{}
	historyID := "700"

	cursor, err := fake.provider(t).Sync(context.Background(), mail.Account{}, mail.SyncRequest{Cursor: mail.SyncCursor{HistoryID: &historyID}}, sink)
	if err != nil {
		t.Fatalf("Sync: %v", err)
	}

	if *cursor.HistoryID != "900" {
		t.Fatalf("cursor = %s, want 900", *cursor.HistoryID)
	}

	for _, request := range fake.find(http.MethodGet, "/gmail/v1/users/me/history") {
		if !slices.Equal(request.query["startHistoryId"], []string{"700"}) {
			t.Fatalf("startHistoryId = %v", request.query["startHistoryId"])
		}
	}

	if len(sink.messages) != 1 || sink.messages[0].ExternalID != "new" {
		t.Fatalf("messages = %+v", sink.messages)
	}

	if len(sink.flags) != 1 || sink.flags[0].ExternalID != "flagged" || !*sink.flags[0].IsStarred || !*sink.flags[0].IsRead {
		t.Fatalf("flags = %+v", sink.flags)
	}

	if got := folderIDs(sink.flags[0].Folders); !slices.Equal(got, []string{"INBOX", "STARRED"}) {
		t.Fatalf("flag folders = %v", got)
	}

	if !slices.Equal(sink.deleted, []string{"brief", "old", "vanished"}) {
		t.Fatalf("deleted = %v", sink.deleted)
	}
}

func TestSyncErrors(t *testing.T) {
	historyID := "700"

	tests := []struct {
		name    string
		labels  int
		history int
		want    error
	}{
		{name: "history expired", labels: http.StatusOK, history: http.StatusNotFound, want: mail.ErrHistoryExpired},
		{name: "unauthorized", labels: http.StatusUnauthorized, history: http.StatusOK, want: mail.ErrReauthRequired},
		{name: "server error", labels: http.StatusOK, history: http.StatusInternalServerError, want: mail.ErrUnavailable},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			fake := newFakeGmail()

			fake.handle("GET /gmail/v1/users/me/labels", func(w http.ResponseWriter, r *http.Request) {
				if test.labels != http.StatusOK {
					writeStatus(test.labels)(w, r)

					return
				}

				writeJSON(w, gmailapi.ListLabelsResponse{Labels: testLabels})
			})

			fake.handle("GET /gmail/v1/users/me/history", writeStatus(test.history))

			_, err := fake.provider(t).Sync(context.Background(), mail.Account{}, mail.SyncRequest{Cursor: mail.SyncCursor{HistoryID: &historyID}}, &fakeSink{})
			if !errors.Is(err, test.want) {
				t.Fatalf("err = %v, want %v", err, test.want)
			}
		})
	}
}

func TestClassifyForbiddenReasons(t *testing.T) {
	tests := []struct {
		name   string
		code   int
		reason string
		want   error
	}{
		{name: "rate limit", code: http.StatusForbidden, reason: "userRateLimitExceeded", want: mail.ErrUnavailable},
		{name: "quota", code: http.StatusForbidden, reason: "dailyLimitExceeded", want: mail.ErrUnavailable},
		{name: "domain policy", code: http.StatusForbidden, reason: "domainPolicy", want: mail.ErrAdminPolicy},
		{name: "insufficient permissions", code: http.StatusForbidden, reason: "insufficientPermissions", want: mail.ErrReauthRequired},
		{name: "too many requests", code: http.StatusTooManyRequests, reason: "rateLimitExceeded", want: mail.ErrUnavailable},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			fake := newFakeGmail()

			fake.handle("GET /gmail/v1/users/me/profile", func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(test.code)
				_, _ = w.Write([]byte(`{"error":{"code":` + strconv.Itoa(test.code) + `,"message":"detail message","errors":[{"reason":"` + test.reason + `"}]}}`))
			})

			_, err := fake.provider(t).Verify(context.Background(), mail.Account{})
			if !errors.Is(err, test.want) {
				t.Fatalf("err = %v, want %v", err, test.want)
			}
		})
	}
}

func TestSyncRetriesTransientRateLimit(t *testing.T) {
	fake := newFakeGmail()
	serveLabels(fake)

	fake.handle("GET /gmail/v1/users/me/profile", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, gmailapi.Profile{EmailAddress: "me@example.com", HistoryId: 500})
	})

	fake.handle("GET /gmail/v1/users/me/messages", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, gmailapi.ListMessagesResponse{Messages: []*gmailapi.Message{{Id: "m1"}}})
	})

	attempts := 0

	fake.handle("GET /gmail/v1/users/me/messages/{id}", func(w http.ResponseWriter, _ *http.Request) {
		attempts++

		if attempts == 1 {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`{"error":{"code":403,"message":"Rate Limit Exceeded","errors":[{"reason":"userRateLimitExceeded"}]}}`))

			return
		}

		writeJSON(w, metadataMessage("m1", "INBOX"))
	})

	sink := &fakeSink{}

	if _, err := fake.provider(t).Sync(context.Background(), mail.Account{}, mail.SyncRequest{Full: true}, sink); err != nil {
		t.Fatalf("Sync: %v", err)
	}

	if attempts != 2 || len(sink.messages) != 1 {
		t.Fatalf("attempts=%d messages=%d", attempts, len(sink.messages))
	}
}

func TestFullSyncSkipsKnownExternalIDs(t *testing.T) {
	fake := newFakeGmail()
	serveLabels(fake)

	fake.handle("GET /gmail/v1/users/me/profile", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, gmailapi.Profile{EmailAddress: "me@example.com", HistoryId: 500})
	})

	fake.handle("GET /gmail/v1/users/me/messages", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, gmailapi.ListMessagesResponse{
			Messages: []*gmailapi.Message{{Id: "m1"}, {Id: "m2"}},
		})
	})

	var fetched []string

	fake.handle("GET /gmail/v1/users/me/messages/{id}", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		fetched = append(fetched, id)
		writeJSON(w, metadataMessage(id, "INBOX"))
	})

	sink := &fakeSink{}

	request := mail.SyncRequest{
		Full:             true,
		KnownExternalIDs: map[string]struct{}{"m1": {}},
	}

	if _, err := fake.provider(t).Sync(context.Background(), mail.Account{}, request, sink); err != nil {
		t.Fatalf("Sync: %v", err)
	}

	if !slices.Equal(fetched, []string{"m2"}) {
		t.Fatalf("fetched = %v, want [m2]", fetched)
	}

	if len(sink.messages) != 1 || sink.messages[0].ExternalID != "m2" {
		t.Fatalf("messages = %+v", sink.messages)
	}
}
