package service

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/apps/eml/internal/mail"
	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/users"
)

type messageFixture struct {
	store     *memStore
	mailboxes *memMailboxes
	threads   *memThreads
	messages  *memMessages
	folders   *memFolders
	provider  *mailFake
	recorder  *syncRecorder
	senders   *memSenders
	service   *MessageService
	user      users.User
	mailbox   domain.Mailbox
}

type memSenders struct {
	allowed map[string]bool
}

func (m *memSenders) Allowed(_ context.Context, _ uuid.UUID, email string) (bool, error) {
	return m.allowed[strings.ToLower(email)], nil
}

func (m *memSenders) Allow(_ context.Context, _ uuid.UUID, email string) error {
	m.allowed[email] = true

	return nil
}

func newMessageFixture(t *testing.T) *messageFixture {
	t.Helper()

	store := newMemStore()
	user := newTestUser()
	mailbox := newTestMailbox(user.ID)

	f := &messageFixture{
		store:     store,
		mailboxes: &memMailboxes{log: store.log, mailbox: []domain.Mailbox{mailbox}},
		threads:   &memThreads{store: store},
		messages:  &memMessages{store: store},
		folders:   &memFolders{store: store},
		provider:  &mailFake{},
		recorder:  &syncRecorder{},
		senders:   &memSenders{allowed: map[string]bool{}},
		user:      user,
		mailbox:   mailbox,
	}

	f.service = NewMessageService(
		f.mailboxes,
		f.folders,
		f.threads,
		f.messages,
		f.senders,
		&mailOpenerFake{provider: f.provider},
		NewImageProxy(mail.PublicAddressesOnly, time.Second),
		f.recorder,
	)

	return f
}

func summaries(count int, newest time.Time) []domain.ThreadSummary {
	items := make([]domain.ThreadSummary, 0, count)

	for i := range count {
		items = append(items, domain.ThreadSummary{
			ThreadID: uuid.New(),
			Latest:   domain.Message{ID: uuid.New(), ReceivedAt: newest.Add(-time.Duration(i) * time.Minute)},
		})
	}

	return items
}

func TestCursorRoundTrip(t *testing.T) {
	cursor := domain.MessageCursor{ReceivedAt: time.Date(2026, 3, 14, 9, 30, 15, 123456000, time.UTC), ID: uuid.New()}

	got, err := decodeCursor(encodeCursor(cursor))
	requireNoError(t, err)

	if got == nil || !got.ReceivedAt.Equal(cursor.ReceivedAt) || got.ID != cursor.ID {
		t.Fatalf("got %+v, want %+v", got, cursor)
	}

	if empty, err := decodeCursor(""); err != nil || empty != nil {
		t.Fatalf("empty cursor: %v %v", empty, err)
	}
}

func TestDecodeCursorRejectsGarbage(t *testing.T) {
	tests := []string{
		"!!!",
		"bm90IGEgY3Vyc29y",
		"MTIzOm5vdC1hLXV1aWQ",
		"YWJjOjAwMDAwMDAwLTAwMDAtMDAwMC0wMDAwLTAwMDAwMDAwMDAwMA",
		"====",
	}

	for _, encoded := range tests {
		t.Run(encoded, func(t *testing.T) {
			if _, err := decodeCursor(encoded); !errors.Is(err, errs.ErrInvalid) {
				t.Fatalf("got %v, want invalid", err)
			}
		})
	}
}

func TestListThreadsPaginatesWithAnOpaqueCursor(t *testing.T) {
	f := newMessageFixture(t)
	f.threads.listResult = summaries(threadPageSize+1, fixedNow)

	page, err := f.service.ListThreads(context.Background(), f.user, ThreadListRequest{})
	requireNoError(t, err)

	if len(page.Items) != threadPageSize || page.NextCursor == nil {
		t.Fatalf("got %d items, cursor %v", len(page.Items), page.NextCursor)
	}

	if f.threads.listQuery.Limit != threadPageSize || f.threads.listQuery.Role != domain.FolderRoleInbox || f.threads.listQuery.UserID != f.user.ID {
		t.Errorf("query: %+v", f.threads.listQuery)
	}

	last := page.Items[threadPageSize-1].Latest
	decoded, err := decodeCursor(*page.NextCursor)
	requireNoError(t, err)

	if decoded.ID != last.ID || !decoded.ReceivedAt.Equal(last.ReceivedAt) {
		t.Errorf("cursor points at %+v, want the last returned message %+v", decoded, last)
	}

	f.threads.listResult = summaries(3, fixedNow)

	next, err := f.service.ListThreads(context.Background(), f.user, ThreadListRequest{Cursor: *page.NextCursor})
	requireNoError(t, err)

	if next.NextCursor != nil || len(next.Items) != 3 {
		t.Errorf("last page: %+v", next)
	}

	if got := f.threads.listQuery.Cursor; got == nil || got.ID != last.ID {
		t.Errorf("the repository must receive the decoded cursor: %+v", got)
	}
}

func TestListThreadsEmptyPageIsNotNil(t *testing.T) {
	f := newMessageFixture(t)

	page, err := f.service.ListThreads(context.Background(), f.user, ThreadListRequest{})
	requireNoError(t, err)

	if page.Items == nil || page.NextCursor != nil {
		t.Fatalf("got %+v", page)
	}
}

func TestListThreadsMergesQueryAndFilters(t *testing.T) {
	f := newMessageFixture(t)

	_, err := f.service.ListThreads(context.Background(), f.user, ThreadListRequest{
		MailboxID:   &f.mailbox.ID,
		Role:        domain.FolderRoleSent,
		Query:       `invoice from:ada in:trash`,
		Unread:      true,
		Starred:     true,
		Attachments: true,
	})
	requireNoError(t, err)

	query := f.threads.listQuery

	if query.Role != domain.FolderRoleTrash {
		t.Errorf("in: must override the folder: got %q", query.Role)
	}

	search := query.Search

	if len(search.Text) != 1 || len(search.From) != 1 {
		t.Errorf("search: %+v", search)
	}

	if search.Unread == nil || !*search.Unread || search.Starred == nil || !*search.Starred || search.HasAttachment == nil || !*search.HasAttachment {
		t.Errorf("booleans not merged: %+v", search)
	}

	if query.MailboxID == nil || *query.MailboxID != f.mailbox.ID {
		t.Errorf("mailbox: %v", query.MailboxID)
	}
}

func TestListThreadsRejectsBadInput(t *testing.T) {
	f := newMessageFixture(t)
	other := uuid.New()

	tests := []struct {
		name    string
		request ThreadListRequest
		want    error
	}{
		{name: "cursor", request: ThreadListRequest{Cursor: "garbage!"}, want: errs.ErrInvalid},
		{name: "folder", request: ThreadListRequest{Role: "outbox"}, want: errs.ErrInvalid},
		{name: "foreign mailbox", request: ThreadListRequest{MailboxID: &other}, want: errs.ErrNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := f.service.ListThreads(context.Background(), f.user, tt.request); !errors.Is(err, tt.want) {
				t.Fatalf("got %v, want %v", err, tt.want)
			}
		})
	}
}

type threadFixture struct {
	*messageFixture
	threadID uuid.UUID
	inbox    domain.Folder
	archive  domain.Folder
	trash    domain.Folder
}

func newThreadFixture(t *testing.T) *threadFixture {
	t.Helper()

	f := &threadFixture{messageFixture: newMessageFixture(t), threadID: uuid.New()}

	folders, err := f.folders.Upsert(context.Background(), f.user.ID, f.mailbox.ID, []domain.Folder{
		{ExternalID: "INBOX", Name: "Inbox", Role: domain.FolderRoleInbox},
		{ExternalID: "Archive", Name: "Archive", Role: domain.FolderRoleArchive},
		{ExternalID: "Trash", Name: "Trash", Role: domain.FolderRoleTrash},
		{ExternalID: "Sent", Name: "Sent", Role: domain.FolderRoleSent},
	})
	requireNoError(t, err)

	f.inbox, f.archive, f.trash = folders[0], folders[1], folders[2]

	first := domain.Message{ID: uuid.New(), MailboxID: f.mailbox.ID, ExternalID: "m1", IsRead: false, IsStarred: false}
	second := domain.Message{ID: uuid.New(), MailboxID: f.mailbox.ID, ExternalID: "m2", IsRead: true, IsStarred: true}

	f.store.messages["m1"] = first
	f.store.messages["m2"] = second

	f.threads.threadMsgs = []domain.MessageWithLocations{
		{Message: first, ThreadKey: "t", Locations: []domain.MessageLocation{{FolderExternalID: "INBOX", Role: domain.FolderRoleInbox}}},
		{Message: second, ThreadKey: "t", Locations: []domain.MessageLocation{{FolderExternalID: "INBOX", Role: domain.FolderRoleInbox}, {FolderExternalID: "Sent", Role: domain.FolderRoleSent}}},
	}

	f.provider.modify = func(context.Context, mail.ModifyRequest) error { return nil }

	return f
}

func TestUpdateThreadAppliesRowsThenProvider(t *testing.T) {
	f := newThreadFixture(t)

	var rowsAtProviderCall int

	f.provider.modify = func(context.Context, mail.ModifyRequest) error {
		rowsAtProviderCall = len(f.store.threadSets)

		return nil
	}

	read, starred := true, true

	requireNoError(t, f.service.UpdateThread(context.Background(), f.user, f.threadID, domain.ThreadChange{Read: &read, Starred: &starred}))

	if rowsAtProviderCall != 1 {
		t.Error("rows must be updated before the provider is called")
	}

	if len(f.provider.modified) != 1 {
		t.Fatalf("provider calls: %d", len(f.provider.modified))
	}

	request := f.provider.modified[0]

	if len(request.Messages) != 2 || request.Read == nil || !*request.Read || request.Starred == nil || len(request.Folders) != 4 || request.MoveTo != nil {
		t.Errorf("request: %+v", request)
	}

	if len(f.store.moves) != 0 {
		t.Error("a flag change must not move the thread")
	}

	if got := f.recorder.provider; len(got) != 1 || got[0].operation != 3 {
		t.Errorf("provider metrics: %+v", got)
	}
}

func TestUpdateThreadRestoresRowsWhenTheProviderFails(t *testing.T) {
	f := newThreadFixture(t)

	f.provider.modify = func(context.Context, mail.ModifyRequest) error {
		return errors.New("imap: connection lost")
	}

	read, starred := true, false

	err := f.service.UpdateThread(context.Background(), f.user, f.threadID, domain.ThreadChange{Read: &read, Starred: &starred})
	if err == nil {
		t.Fatal("expected the provider error")
	}

	if len(f.store.flagCalls) != 1 {
		t.Fatalf("restore calls: %d", len(f.store.flagCalls))
	}

	restored := map[string]domain.FlagUpdate{}

	for _, update := range f.store.flagCalls[0] {
		restored[update.ExternalID] = update
	}

	if update := restored["m1"]; update.IsRead == nil || *update.IsRead || update.IsStarred == nil || *update.IsStarred {
		t.Errorf("m1 must go back to unread and unstarred: %+v", update)
	}

	if update := restored["m2"]; update.IsRead == nil || !*update.IsRead || update.IsStarred == nil || !*update.IsStarred {
		t.Errorf("m2 must go back to read and starred: %+v", update)
	}

	if len(f.store.moves) != 0 {
		t.Error("nothing may move after a failure")
	}
}

func TestUpdateThreadOnlyRestoresTheFlagsItChanged(t *testing.T) {
	f := newThreadFixture(t)

	f.provider.modify = func(context.Context, mail.ModifyRequest) error {
		return errors.New("boom")
	}

	read := true

	_ = f.service.UpdateThread(context.Background(), f.user, f.threadID, domain.ThreadChange{Read: &read})

	for _, update := range f.store.flagCalls[0] {
		if update.IsStarred != nil {
			t.Errorf("starred was not changed and must not be restored: %+v", update)
		}
	}
}

func TestUpdateThreadMovesAfterTheProviderSucceeds(t *testing.T) {
	f := newThreadFixture(t)

	target := domain.FolderRoleArchive

	requireNoError(t, f.service.UpdateThread(context.Background(), f.user, f.threadID, domain.ThreadChange{MoveTo: &target}))

	if len(f.store.moves) != 1 {
		t.Fatalf("moves: %+v", f.store.moves)
	}

	move := f.store.moves[0]

	if move.to == nil || *move.to != f.archive.ID {
		t.Errorf("destination: %v", move.to)
	}

	if len(move.from) != 1 || move.from[0] != f.inbox.ID {
		t.Errorf("only the inbox membership leaves; sent stays: %v", move.from)
	}

	if len(f.store.threadSets) != 0 {
		t.Error("a pure move must not touch flags")
	}

	if f.provider.modified[0].MoveTo == nil || *f.provider.modified[0].MoveTo != domain.FolderRoleArchive {
		t.Errorf("provider request: %+v", f.provider.modified[0])
	}
}

func TestUpdateThreadDoesNotMoveWhenTheProviderFails(t *testing.T) {
	f := newThreadFixture(t)

	f.provider.modify = func(context.Context, mail.ModifyRequest) error {
		return mail.ErrUnavailable
	}

	target := domain.FolderRoleTrash

	err := f.service.UpdateThread(context.Background(), f.user, f.threadID, domain.ThreadChange{MoveTo: &target})
	if !errors.Is(err, errs.ErrUnavailable) {
		t.Fatalf("got %v, want unavailable", err)
	}

	if len(f.store.moves) != 0 {
		t.Error("memberships must not change after a failure")
	}
}

func TestUpdateThreadReauthMarksTheMailbox(t *testing.T) {
	f := newThreadFixture(t)

	f.provider.modify = func(context.Context, mail.ModifyRequest) error {
		return mail.ErrReauthRequired
	}

	read := true

	err := f.service.UpdateThread(context.Background(), f.user, f.threadID, domain.ThreadChange{Read: &read})
	if !errors.Is(err, errs.ErrReauthRequired) {
		t.Fatalf("got %v, want reauth required", err)
	}

	if len(f.mailboxes.results) != 1 || f.mailboxes.results[0].Status != domain.MailboxStatusNeedsReauth {
		t.Errorf("mailbox status: %+v", f.mailboxes.results)
	}
}

func TestUpdateThreadValidation(t *testing.T) {
	f := newThreadFixture(t)

	starred, sent := true, domain.FolderRoleSent
	missing := domain.FolderRoleSpam

	tests := []struct {
		name   string
		change domain.ThreadChange
		want   error
	}{
		{name: "empty", change: domain.ThreadChange{}, want: errs.ErrInvalid},
		{name: "sent is not a destination", change: domain.ThreadChange{MoveTo: &sent}, want: errs.ErrInvalid},
		{name: "mailbox without the folder", change: domain.ThreadChange{MoveTo: &missing}, want: errs.ErrUnsupported},
		{name: "flag only is fine", change: domain.ThreadChange{Starred: &starred}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := f.service.UpdateThread(context.Background(), f.user, f.threadID, tt.change)

			if tt.want == nil && err != nil || tt.want != nil && !errors.Is(err, tt.want) {
				t.Fatalf("got %v, want %v", err, tt.want)
			}
		})
	}
}

func TestUpdateThreadUnknownThread(t *testing.T) {
	f := newThreadFixture(t)
	f.threads.threadMsgs = nil

	read := true

	if err := f.service.UpdateThread(context.Background(), f.user, f.threadID, domain.ThreadChange{Read: &read}); !errors.Is(err, errs.ErrNotFound) {
		t.Fatalf("got %v, want not found", err)
	}
}

type bodyFixture struct {
	*messageFixture
	messageID  uuid.UUID
	attachment domain.Attachment
}

func newBodyFixture(t *testing.T, html string) *bodyFixture {
	t.Helper()

	f := &bodyFixture{messageFixture: newMessageFixture(t), messageID: uuid.New()}
	f.attachment = domain.Attachment{ID: uuid.New(), MessageID: f.messageID, ExternalID: "att-1", Filename: "logo.png", ContentID: ptrTo("<Logo@Example>"), IsInline: true}

	f.messages.found = domain.MessageWithLocations{Message: domain.Message{ID: f.messageID, MailboxID: f.mailbox.ID, FromEmail: "News@Example.com"}}
	f.messages.attachments = []domain.Attachment{f.attachment}

	f.provider.body = func(context.Context) (mail.RemoteBody, error) {
		return mail.RemoteBody{HTML: &html, Text: ptrTo("plain")}, nil
	}

	return f
}

const bodyHTML = `<p onclick="x()">Hi</p><script>alert(1)</script><img src="cid:logo@example"><img src="https://cdn.example/a.png">`

func TestBodySanitizesAndBlocksRemoteImages(t *testing.T) {
	f := newBodyFixture(t, bodyHTML)

	body, err := f.service.Body(context.Background(), f.user, f.messageID, false)
	requireNoError(t, err)

	if body.HTML == nil {
		t.Fatal("no html")
	}

	html := *body.HTML

	for _, bad := range []string{"script", "onclick", "cdn.example", "image-proxy"} {
		if strings.Contains(html, bad) {
			t.Errorf("html contains %q: %s", bad, html)
		}
	}

	if want := "/api/messages/" + f.messageID.String() + "/attachments/" + f.attachment.ID.String(); !strings.Contains(html, want) {
		t.Errorf("cid not rewritten to %s: %s", want, html)
	}

	if !body.HasRemoteImages || body.ImagesAllowed {
		t.Errorf("flags: %+v", body)
	}

	if body.Text == nil || *body.Text != "plain" || len(body.Attachments) != 1 {
		t.Errorf("body: %+v", body)
	}

	if got := f.recorder.provider; len(got) != 1 || got[0].operation != 1 {
		t.Errorf("provider metrics: %+v", got)
	}
}

func TestBodyProxiesImagesWhenRequestedOrTheSenderIsTrusted(t *testing.T) {
	tests := []struct {
		name    string
		images  bool
		trusted bool
		want    bool
	}{
		{name: "blocked", want: false},
		{name: "requested", images: true, want: true},
		{name: "trusted sender", trusted: true, want: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newBodyFixture(t, bodyHTML)

			if tt.trusted {
				f.senders.allowed["news@example.com"] = true
			}

			body, err := f.service.Body(context.Background(), f.user, f.messageID, tt.images)
			requireNoError(t, err)

			proxied := strings.Contains(*body.HTML, "/api/image-proxy?url=https%3A%2F%2Fcdn.example%2Fa.png&amp;message="+f.messageID.String())

			if proxied != tt.want || body.ImagesAllowed != tt.want {
				t.Errorf("proxied=%v allowed=%v, want %v: %s", proxied, body.ImagesAllowed, tt.want, *body.HTML)
			}

			if !body.HasRemoteImages {
				t.Error("the page still has remote images")
			}
		})
	}
}

func TestBodyPlainTextOnly(t *testing.T) {
	f := newBodyFixture(t, "")

	f.provider.body = func(context.Context) (mail.RemoteBody, error) {
		return mail.RemoteBody{Text: ptrTo("just text")}, nil
	}

	body, err := f.service.Body(context.Background(), f.user, f.messageID, false)
	requireNoError(t, err)

	if body.HTML != nil || body.Text == nil || *body.Text != "just text" || body.HasRemoteImages {
		t.Errorf("body: %+v", body)
	}
}

func TestBodySavesAttachmentsOnlyTheProviderKnows(t *testing.T) {
	f := newBodyFixture(t, bodyHTML)

	f.provider.body = func(context.Context) (mail.RemoteBody, error) {
		return mail.RemoteBody{
			HTML: ptrTo("<img src=\"cid:new@x\">"),
			Attachments: []mail.RemoteAttachment{
				{ExternalID: "att-1"},
				{ExternalID: "att-2", Filename: "n.png", MIMEType: "image/png", ContentID: ptrTo("new@x"), IsInline: true},
			},
		}, nil
	}

	body, err := f.service.Body(context.Background(), f.user, f.messageID, false)
	requireNoError(t, err)

	if len(f.messages.saved) != 1 || f.messages.saved[0].ExternalID != "att-2" {
		t.Fatalf("saved: %+v", f.messages.saved)
	}

	if len(body.Attachments) != 2 || !strings.Contains(*body.HTML, f.messages.saved[0].ID.String()) {
		t.Errorf("body: %+v", body)
	}
}

func TestBodyProviderErrors(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want error
	}{
		{name: "gone", err: mail.ErrNotFound, want: errs.ErrNotFound},
		{name: "reauth", err: mail.ErrReauthRequired, want: errs.ErrReauthRequired},
		{name: "unavailable", err: mail.ErrUnavailable, want: errs.ErrUnavailable},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newBodyFixture(t, "")

			f.provider.body = func(context.Context) (mail.RemoteBody, error) {
				return mail.RemoteBody{}, tt.err
			}

			if _, err := f.service.Body(context.Background(), f.user, f.messageID, false); !errors.Is(err, tt.want) {
				t.Fatalf("got %v, want %v", err, tt.want)
			}
		})
	}
}

func TestAllowImages(t *testing.T) {
	f := newMessageFixture(t)

	requireNoError(t, f.service.AllowImages(context.Background(), f.user, "  News@Example.COM "))

	if !f.senders.allowed["news@example.com"] {
		t.Errorf("allowed: %v", f.senders.allowed)
	}

	for _, bad := range []string{"", "not an email", "a@"} {
		if err := f.service.AllowImages(context.Background(), f.user, bad); !errors.Is(err, errs.ErrInvalid) {
			t.Errorf("%q: got %v, want invalid", bad, err)
		}
	}
}

func TestAttachmentDownloadsFromTheProvider(t *testing.T) {
	f := newBodyFixture(t, "")

	f.provider.download = func(_ context.Context, externalID string) ([]byte, error) {
		if externalID != "att-1" {
			t.Errorf("external id %q", externalID)
		}

		return []byte("bytes"), nil
	}

	content, err := f.service.Attachment(context.Background(), f.user, f.messageID, f.attachment.ID)
	requireNoError(t, err)

	if string(content.Data) != "bytes" || content.Attachment.Filename != "logo.png" {
		t.Errorf("content: %+v", content)
	}

	if _, err := f.service.Attachment(context.Background(), f.user, f.messageID, uuid.New()); !errors.Is(err, errs.ErrNotFound) {
		t.Errorf("unknown attachment: %v", err)
	}
}

func TestImageProxyRefusesNonPublicAddresses(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("\x89PNG\r\n\x1a\n"))
	}))
	defer server.Close()

	f := newBodyFixture(t, "")

	_, err := f.service.ProxyImage(context.Background(), f.user, f.messageID, server.URL+"/a.png")
	if !errors.Is(err, errs.ErrUnavailable) {
		t.Fatalf("got %v, want unavailable for a loopback address", err)
	}
}

func TestImageProxyURLValidation(t *testing.T) {
	f := newBodyFixture(t, "")

	for _, raw := range []string{"", "ftp://example.com/a.png", "file:///etc/passwd", "javascript:alert(1)", "http://user:pass@example.com/a.png", "//example.com/a.png", "http://", "%zz"} {
		t.Run(raw, func(t *testing.T) {
			if _, err := f.service.ProxyImage(context.Background(), f.user, f.messageID, raw); !errors.Is(err, errs.ErrInvalid) {
				t.Fatalf("got %v, want invalid", err)
			}
		})
	}
}

func TestImageProxyFetch(t *testing.T) {
	png := append([]byte("\x89PNG\r\n\x1a\n"), make([]byte, 64)...)

	tests := []struct {
		name        string
		handler     http.HandlerFunc
		wantType    string
		wantErr     error
		wantReferer string
	}{
		{
			name: "png",
			handler: func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "text/html")
				_, _ = w.Write(png)
			},
			wantType: "image/png",
		},
		{
			name: "html pretending to be an image",
			handler: func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "image/png")
				_, _ = w.Write([]byte("<html><script>alert(1)</script></html>"))
			},
			wantErr: errs.ErrInvalid,
		},
		{
			name: "svg is not proxied",
			handler: func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "image/svg+xml")
				_, _ = w.Write([]byte(`<svg xmlns="http://www.w3.org/2000/svg" onload="alert(1)"></svg>`))
			},
			wantErr: errs.ErrInvalid,
		},
		{
			name: "too large",
			handler: func(w http.ResponseWriter, _ *http.Request) {
				_, _ = w.Write(png)
				_, _ = w.Write(make([]byte, imageProxyMaxBytes))
			},
			wantErr: errs.ErrInvalid,
		},
		{
			name: "not found",
			handler: func(w http.ResponseWriter, _ *http.Request) {
				http.NotFound(w, nil)
			},
			wantErr: errs.ErrNotFound,
		},
		{
			name: "no referer and no cookies",
			handler: func(w http.ResponseWriter, r *http.Request) {
				if r.Header.Get("Referer") != "" || r.Header.Get("Cookie") != "" || r.Header.Get("Authorization") != "" {
					http.Error(w, "leaked", http.StatusBadRequest)

					return
				}

				_, _ = w.Write(png)
			},
			wantType: "image/png",
		},
		{
			name: "redirect to another scheme",
			handler: func(w http.ResponseWriter, r *http.Request) {
				http.Redirect(w, r, "ftp://example.com/a.png", http.StatusFound)
			},
			wantErr: errs.ErrUnavailable,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(tt.handler)
			defer server.Close()

			proxy := NewImageProxy(mail.AnyAddress, time.Second)

			image, err := proxy.Fetch(context.Background(), server.URL+"/a.png")

			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("got %v, want %v", err, tt.wantErr)
				}

				return
			}

			requireNoError(t, err)

			if image.ContentType != tt.wantType {
				t.Errorf("content type: got %q, want %q", image.ContentType, tt.wantType)
			}
		})
	}
}

func TestSniffImageType(t *testing.T) {
	tests := []struct {
		name string
		data []byte
		want string
	}{
		{name: "png", data: []byte("\x89PNG\r\n\x1a\n"), want: "image/png"},
		{name: "jpeg", data: []byte("\xff\xd8\xff\xe0\x00\x10JFIF"), want: "image/jpeg"},
		{name: "gif", data: []byte("GIF89a"), want: "image/gif"},
		{name: "html", data: []byte("<html>"), want: ""},
		{name: "text", data: []byte("hello"), want: ""},
		{name: "empty", data: nil, want: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := SniffImageType(tt.data); got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}
