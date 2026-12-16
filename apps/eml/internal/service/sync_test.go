package service

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/apps/eml/internal/mail"
	"github.com/tahminator/forthepeople/apps/eml/internal/metrics"
)

type syncFixture struct {
	store     *memStore
	mailboxes *memMailboxes
	threads   *memThreads
	messages  *memMessages
	provider  *mailFake
	recorder  *syncRecorder
	service   *SyncService
	user      domain.User
	mailbox   domain.Mailbox
}

func newSyncFixture(t *testing.T) *syncFixture {
	t.Helper()

	store := newMemStore()
	user := newTestUser()
	mailbox := newTestMailbox(user.ID)

	f := &syncFixture{
		store:     store,
		mailboxes: &memMailboxes{log: store.log, mailbox: []domain.Mailbox{mailbox}},
		threads:   &memThreads{store: store},
		messages:  &memMessages{store: store},
		provider:  &mailFake{},
		recorder:  &syncRecorder{},
		user:      user,
		mailbox:   mailbox,
	}

	f.service = NewSyncService(
		&mailOpenerFake{provider: f.provider},
		f.mailboxes,
		&memFolders{store: store},
		&memStates{store: store},
		f.threads,
		f.messages,
		NewRateLimiter(&cooldownLimits{}),
		f.recorder,
		SyncSettings{Cooldown: 30 * time.Second, WindowDays: 90, WindowMax: 2000},
		fixedClock,
		syncListener{log: store.log},
	)

	return f
}

func remoteFolders() []mail.RemoteFolder {
	return []mail.RemoteFolder{
		{ExternalID: "INBOX", Name: "Inbox", Role: domain.FolderRoleInbox},
		{ExternalID: "Sent", Name: "Sent", Role: domain.FolderRoleSent},
	}
}

func remoteMessage(externalID, subject string, at time.Time) mail.RemoteMessage {
	return mail.RemoteMessage{
		ExternalID:      externalID,
		MessageIDHeader: ptrTo("<" + externalID + "@example.com>"),
		From:            domain.Address{Name: "Grace", Email: "grace@example.com"},
		To:              []domain.Address{{Email: "ada@example.com"}},
		Subject:         subject,
		Snippet:         "snippet " + externalID,
		ReceivedAt:      at,
		Folders:         []mail.FolderMembership{{FolderExternalID: "INBOX", UID: ptrTo(externalID)}},
	}
}

func replyTo(message mail.RemoteMessage, externalID, subject string, at time.Time) mail.RemoteMessage {
	reply := remoteMessage(externalID, subject, at)
	reply.InReplyTo = message.MessageIDHeader
	reply.References = []string{*message.MessageIDHeader}

	return reply
}

func syncWith(folders []mail.RemoteFolder, messages []mail.RemoteMessage, cursor mail.SyncCursor) func(context.Context, mail.SyncRequest, mail.SyncSink) (mail.SyncCursor, error) {
	return func(ctx context.Context, _ mail.SyncRequest, sink mail.SyncSink) (mail.SyncCursor, error) {
		if err := sink.Folders(ctx, folders); err != nil {
			return mail.SyncCursor{}, err
		}

		if err := sink.Messages(ctx, messages); err != nil {
			return mail.SyncCursor{}, err
		}

		return cursor, nil
	}
}

func TestSyncMailboxMapsMessages(t *testing.T) {
	f := newSyncFixture(t)
	received := fixedNow.Add(-time.Hour)

	gmail := remoteMessage("g1", "Quarterly numbers", received)
	gmail.ThreadKey = ptrTo("thread-77")
	gmail.IsStarred = true
	gmail.Attachments = []mail.RemoteAttachment{
		{ExternalID: "1", Filename: "q3.pdf", MIMEType: "application/pdf", SizeBytes: 10},
		{ExternalID: "2", Filename: "logo.png", MIMEType: "image/png", ContentID: ptrTo("logo@x"), IsInline: true},
	}
	gmail.Folders = []mail.FolderMembership{{FolderExternalID: "INBOX"}, {FolderExternalID: "Missing"}}

	inlineOnly := remoteMessage("g2", "Newsletter", received)
	inlineOnly.ThreadKey = ptrTo("thread-78")
	inlineOnly.Attachments = []mail.RemoteAttachment{{ExternalID: "1", Filename: "logo.png", IsInline: true}}

	f.provider.sync = syncWith(remoteFolders(), []mail.RemoteMessage{gmail, inlineOnly}, mail.SyncCursor{})

	requireNoError(t, f.service.SyncMailbox(context.Background(), f.user, f.mailbox.ID))

	first := f.store.messages["g1"]

	if got := f.store.keyOf("g1"); got != "thread-77" {
		t.Errorf("thread key: got %q, want thread-77", got)
	}

	if first.FromEmail != "grace@example.com" || first.FromName == nil || *first.FromName != "Grace" {
		t.Errorf("sender not mapped: %+v", first)
	}

	if !first.IsStarred || !first.HasAttachments || first.ReceivedAt != received {
		t.Errorf("flags not mapped: %+v", first)
	}

	if f.store.messages["g2"].HasAttachments {
		t.Error("an inline-only message must not show the paperclip")
	}

	if links := f.store.links["g1"]; len(links) != 1 || links[0].FolderID != f.store.folders["INBOX"].ID {
		t.Errorf("unknown folders must be skipped: %+v", links)
	}

	if got := len(f.store.attachs["g1"]); got != 2 {
		t.Errorf("attachments: got %d, want 2", got)
	}

	request := f.provider.requests[0]

	if !request.Full || request.Max != 2000 || !request.Since.Equal(fixedNow.AddDate(0, 0, -90)) {
		t.Errorf("first sync must be a full window sync: %+v", request)
	}

	if f.store.state == nil || f.store.state.SyncedAt == nil {
		t.Fatal("sync state not saved")
	}
}

func TestSyncMailboxAppliesFlagsAndDeletes(t *testing.T) {
	f := newSyncFixture(t)
	f.store.state = &domain.MailboxSyncState{SyncedAt: ptrTo(fixedNow.Add(-time.Hour)), HistoryID: ptrTo("10")}
	f.store.messages["m1"] = domain.Message{ExternalID: "m1"}
	f.store.messages["m2"] = domain.Message{ExternalID: "m2"}

	f.provider.sync = func(ctx context.Context, _ mail.SyncRequest, sink mail.SyncSink) (mail.SyncCursor, error) {
		if err := sink.Flags(ctx, []mail.FlagChange{{ExternalID: "m1", IsRead: ptrTo(true), IsStarred: ptrTo(true)}}); err != nil {
			return mail.SyncCursor{}, err
		}

		if err := sink.Deleted(ctx, []string{"m2"}); err != nil {
			return mail.SyncCursor{}, err
		}

		return mail.SyncCursor{HistoryID: ptrTo("11")}, nil
	}

	requireNoError(t, f.service.SyncMailbox(context.Background(), f.user, f.mailbox.ID))

	if message := f.store.messages["m1"]; !message.IsRead || !message.IsStarred {
		t.Errorf("flags not applied: %+v", message)
	}

	if _, ok := f.store.messages["m2"]; ok {
		t.Error("deleted message still stored")
	}

	if request := f.provider.requests[0]; request.Full || request.Cursor.HistoryID == nil || *request.Cursor.HistoryID != "10" {
		t.Errorf("incremental sync must send the stored cursor: %+v", request)
	}

	if f.store.log.index("messages.DeleteExcept") != -1 {
		t.Error("only full syncs delete everything missing")
	}

	if got := *f.store.state.HistoryID; got != "11" {
		t.Errorf("history id: got %q, want 11", got)
	}
}

func TestSyncMailboxFallsBackToFullSyncWhenHistoryExpires(t *testing.T) {
	f := newSyncFixture(t)
	f.store.state = &domain.MailboxSyncState{SyncedAt: ptrTo(fixedNow.Add(-time.Hour)), HistoryID: ptrTo("old")}
	f.store.messages["gone"] = domain.Message{ExternalID: "gone"}

	calls := 0

	f.provider.sync = func(ctx context.Context, request mail.SyncRequest, sink mail.SyncSink) (mail.SyncCursor, error) {
		calls++

		if calls == 1 {
			return mail.SyncCursor{}, fmt.Errorf("gmail: %w", mail.ErrHistoryExpired)
		}

		return syncWith(remoteFolders(), []mail.RemoteMessage{remoteMessage("a", "Hello", fixedNow)}, mail.SyncCursor{HistoryID: ptrTo("new")})(ctx, request, sink)
	}

	requireNoError(t, f.service.SyncMailbox(context.Background(), f.user, f.mailbox.ID))

	if calls != 2 {
		t.Fatalf("provider calls: got %d, want 2", calls)
	}

	retry := f.provider.requests[1]

	if !retry.Full || retry.Cursor.HistoryID != nil || len(retry.Cursor.Folders) != 0 {
		t.Errorf("retry must be a full sync with an empty cursor: %+v", retry)
	}

	if _, ok := f.store.messages["gone"]; ok {
		t.Error("message missing from the full sync was not deleted")
	}

	if got := f.store.seenAll; len(got) != 1 || !slices.Equal(got[0], []string{"a"}) {
		t.Errorf("DeleteExcept ids: %v", got)
	}

	if got := *f.store.state.HistoryID; got != "new" {
		t.Errorf("history id: got %q, want new", got)
	}
}

func TestSyncMailboxDoesNotRetryAFullSyncThatExpires(t *testing.T) {
	f := newSyncFixture(t)

	f.provider.sync = func(context.Context, mail.SyncRequest, mail.SyncSink) (mail.SyncCursor, error) {
		return mail.SyncCursor{}, mail.ErrHistoryExpired
	}

	if err := f.service.SyncMailbox(context.Background(), f.user, f.mailbox.ID); !errors.Is(err, mail.ErrHistoryExpired) {
		t.Fatalf("got %v, want history expired", err)
	}

	if len(f.provider.requests) != 1 {
		t.Fatalf("provider calls: got %d, want 1", len(f.provider.requests))
	}
}

func TestSyncMailboxIsIdempotent(t *testing.T) {
	f := newSyncFixture(t)

	root := remoteMessage("a", "Plan", fixedNow.Add(-2*time.Hour))
	reply := replyTo(root, "b", "Re: Plan", fixedNow.Add(-time.Hour))

	f.provider.sync = syncWith(remoteFolders(), []mail.RemoteMessage{root, reply}, mail.SyncCursor{HistoryID: ptrTo("1")})

	requireNoError(t, f.service.SyncMailbox(context.Background(), f.user, f.mailbox.ID))

	messages, links, threads := maps.Clone(f.store.messages), maps.Clone(f.store.links), f.store.threadCount()

	requireNoError(t, f.service.SyncMailbox(context.Background(), f.user, f.mailbox.ID))

	if !reflect.DeepEqual(messages, f.store.messages) || !reflect.DeepEqual(links, f.store.links) || threads != f.store.threadCount() {
		t.Error("a second run changed the data")
	}

	if len(f.store.messages) != 2 || f.store.threadCount() != 1 {
		t.Errorf("got %d messages in %d threads, want 2 in 1", len(f.store.messages), f.store.threadCount())
	}
}

func TestSyncMailboxSavesCursorsLast(t *testing.T) {
	f := newSyncFixture(t)

	cursor := mail.SyncCursor{
		HistoryID: ptrTo("9"),
		Folders:   []mail.FolderCursor{{ExternalID: "INBOX", UIDValidity: ptrTo("7"), LastUID: ptrTo("42")}, {ExternalID: "Unknown", LastUID: ptrTo("1")}},
	}

	f.provider.sync = syncWith(remoteFolders(), []mail.RemoteMessage{remoteMessage("a", "Hi", fixedNow)}, cursor)

	requireNoError(t, f.service.SyncMailbox(context.Background(), f.user, f.mailbox.ID))

	calls := f.store.log.all()
	want := []string{"folders.Upsert", "messages.Upsert", "messages.DeleteExcept", "folders.SaveCursor", "states.Save", "listener.MailboxSynced", "mailboxes.SetSyncResult"}

	if !slices.Equal(calls, want) {
		t.Fatalf("write order:\n got %v\nwant %v", calls, want)
	}

	inbox := f.store.folders["INBOX"]

	if inbox.UIDValidity == nil || *inbox.UIDValidity != "7" || inbox.LastUID == nil || *inbox.LastUID != "42" {
		t.Errorf("folder cursor not saved: %+v", inbox)
	}
}

func TestSyncMailboxSavesNothingWhenTheProviderFails(t *testing.T) {
	f := newSyncFixture(t)

	f.provider.sync = func(ctx context.Context, request mail.SyncRequest, sink mail.SyncSink) (mail.SyncCursor, error) {
		if _, err := syncWith(remoteFolders(), []mail.RemoteMessage{remoteMessage("a", "Hi", fixedNow)}, mail.SyncCursor{})(ctx, request, sink); err != nil {
			return mail.SyncCursor{}, err
		}

		return mail.SyncCursor{}, errors.New("connection reset")
	}

	if err := f.service.SyncMailbox(context.Background(), f.user, f.mailbox.ID); err == nil {
		t.Fatal("expected an error")
	}

	if f.store.state != nil {
		t.Error("sync state must not be saved after a failure")
	}

	if f.store.log.index("folders.SaveCursor") != -1 {
		t.Error("folder cursors must not be saved after a failure")
	}
}

func TestSyncMailboxThreadsIMAPMessages(t *testing.T) {
	f := newSyncFixture(t)
	base := fixedNow.Add(-10 * 24 * time.Hour)

	root := remoteMessage("root", "Lunch plans", base)
	reply := replyTo(root, "reply", "Re: Lunch plans", base.Add(time.Hour))
	deep := remoteMessage("deep", "Fwd: Re: Lunch plans", base.Add(2*time.Hour))
	deep.References = []string{*reply.MessageIDHeader, "<unknown@example.com>"}
	bySubject := remoteMessage("subject", "AW: lunch plans", base.Add(3*time.Hour))
	other := remoteMessage("other", "Budget", base.Add(4*time.Hour))
	stale := remoteMessage("stale", "Re: Lunch plans", base.Add(60*24*time.Hour))
	headerless := remoteMessage("bare", "", base.Add(5*time.Hour))
	headerless.MessageIDHeader = nil

	f.provider.sync = syncWith(remoteFolders(), []mail.RemoteMessage{root, reply, deep, bySubject, other, stale, headerless}, mail.SyncCursor{})

	requireNoError(t, f.service.SyncMailbox(context.Background(), f.user, f.mailbox.ID))

	rootKey := "<root@example.com>"

	for _, id := range []string{"root", "reply", "deep", "subject"} {
		if got := f.store.keyOf(id); got != rootKey {
			t.Errorf("%s: thread key %q, want %q", id, got, rootKey)
		}
	}

	if got := f.store.keyOf("other"); got != "<other@example.com>" {
		t.Errorf("unrelated subject joined a thread: %q", got)
	}

	if got := f.store.keyOf("stale"); got != "<stale@example.com>" {
		t.Errorf("a same-subject message 50 days later must start its own thread: %q", got)
	}

	if got := f.store.keyOf("bare"); got != "ext:bare" {
		t.Errorf("a message without Message-ID must key on its external id: %q", got)
	}
}

func TestSyncMailboxThreadsReplyThatArrivesBeforeTheOriginalInTheSameBatch(t *testing.T) {
	f := newSyncFixture(t)

	root := remoteMessage("root", "Offsite", fixedNow.Add(-2*time.Hour))
	reply := replyTo(root, "reply", "Re: Offsite", fixedNow.Add(-time.Hour))

	f.provider.sync = syncWith(remoteFolders(), []mail.RemoteMessage{reply, root}, mail.SyncCursor{})

	requireNoError(t, f.service.SyncMailbox(context.Background(), f.user, f.mailbox.ID))

	if f.store.keyOf("root") != f.store.keyOf("reply") {
		t.Errorf("root and reply must share a thread: %q vs %q", f.store.keyOf("root"), f.store.keyOf("reply"))
	}
}

func TestSyncMailboxJoinsStoredThreadsAcrossRuns(t *testing.T) {
	f := newSyncFixture(t)

	root := remoteMessage("root", "Offsite", fixedNow.Add(-2*time.Hour))
	f.provider.sync = syncWith(remoteFolders(), []mail.RemoteMessage{root}, mail.SyncCursor{})

	requireNoError(t, f.service.SyncMailbox(context.Background(), f.user, f.mailbox.ID))

	reply := replyTo(root, "reply", "Totally different subject", fixedNow)
	f.provider.sync = syncWith(remoteFolders(), []mail.RemoteMessage{reply}, mail.SyncCursor{})

	requireNoError(t, f.service.SyncMailbox(context.Background(), f.user, f.mailbox.ID))

	if f.store.keyOf("reply") != "<root@example.com>" {
		t.Errorf("reply thread key %q", f.store.keyOf("reply"))
	}
}

func TestNormalizeSubject(t *testing.T) {
	tests := []struct {
		subject string
		want    string
	}{
		{subject: "Hello", want: "hello"},
		{subject: "Re: Hello", want: "hello"},
		{subject: "RE:RE: Hello", want: "hello"},
		{subject: "Fwd: Re: Hello  ", want: "hello"},
		{subject: "Fw: Hello", want: "hello"},
		{subject: "AW: Hello", want: "hello"},
		{subject: "SV: Re: Hello", want: "hello"},
		{subject: "  re : Hello", want: "hello"},
		{subject: "Regarding lunch", want: "regarding lunch"},
		{subject: "Re:", want: ""},
		{subject: "", want: ""},
	}

	for _, tt := range tests {
		t.Run(tt.subject, func(t *testing.T) {
			if got := NormalizeSubject(tt.subject); got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestSyncMailboxStatus(t *testing.T) {
	tests := []struct {
		name        string
		err         error
		wantStatus  domain.MailboxStatus
		wantOutcome metrics.SyncOutcome
		wantSynced  bool
		wantError   string
	}{
		{name: "success", wantStatus: domain.MailboxStatusActive, wantOutcome: metrics.SyncSuccess, wantSynced: true},
		{
			name:        "reauth",
			err:         fmt.Errorf("%w: google revoked access for refresh token abc", mail.ErrReauthRequired),
			wantStatus:  domain.MailboxStatusNeedsReauth,
			wantOutcome: metrics.SyncNeedsReauth,
			wantError:   reauthMessage,
		},
		{
			name:        "unavailable",
			err:         fmt.Errorf("%w: dial imap.example.com", mail.ErrUnavailable),
			wantStatus:  domain.MailboxStatusError,
			wantOutcome: metrics.SyncError,
			wantError:   unavailableMessage,
		},
		{
			name:        "other",
			err:         errors.New("LOGIN password=hunter2 failed: tls handshake"),
			wantStatus:  domain.MailboxStatusError,
			wantOutcome: metrics.SyncError,
			wantError:   failedMessage,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newSyncFixture(t)
			f.provider.sync = func(context.Context, mail.SyncRequest, mail.SyncSink) (mail.SyncCursor, error) {
				return mail.SyncCursor{}, tt.err
			}

			_ = f.service.SyncMailbox(context.Background(), f.user, f.mailbox.ID)

			if len(f.mailboxes.results) != 1 {
				t.Fatalf("sync results saved: %d", len(f.mailboxes.results))
			}

			result := f.mailboxes.results[0]

			if result.Status != tt.wantStatus {
				t.Errorf("status: got %q, want %q", result.Status, tt.wantStatus)
			}

			if (result.SyncedAt != nil) != tt.wantSynced {
				t.Errorf("synced at: got %v", result.SyncedAt)
			}

			if tt.wantError == "" && result.LastError != nil {
				t.Errorf("last error: got %q, want none", *result.LastError)
			}

			if tt.wantError != "" && (result.LastError == nil || *result.LastError != tt.wantError) {
				t.Errorf("last error: got %v, want %q", result.LastError, tt.wantError)
			}

			if got := f.recorder.syncs; len(got) != 1 || got[0].outcome != tt.wantOutcome || got[0].trigger != metrics.SyncTriggerManual {
				t.Errorf("sync metrics: %+v", got)
			}

			if got := f.recorder.provider; len(got) != 1 || got[0].operation != metrics.ProviderOperationSync || got[0].kind != metrics.ProviderKindIMAP {
				t.Errorf("provider metrics: %+v", got)
			}
		})
	}
}

func TestSyncNowReportsEachMailbox(t *testing.T) {
	f := newSyncFixture(t)
	reauth := newTestMailbox(f.user.ID)
	reauth.Status = domain.MailboxStatusNeedsReauth
	failing := newTestMailbox(f.user.ID)

	f.mailboxes.mailbox = []domain.Mailbox{f.mailbox, reauth, failing}

	f.provider.sync = func(context.Context, mail.SyncRequest, mail.SyncSink) (mail.SyncCursor, error) {
		if len(f.provider.requests) == 2 {
			return mail.SyncCursor{}, errors.New("boom")
		}

		return mail.SyncCursor{}, nil
	}

	results, err := f.service.SyncNow(context.Background(), f.user, nil)
	requireNoError(t, err)

	want := []SyncOutcome{SyncOutcomeSynced, SyncOutcomeNeedsReauth, SyncOutcomeFailed}

	if len(results) != len(want) {
		t.Fatalf("results: %+v", results)
	}

	for i, outcome := range want {
		if results[i].Outcome != outcome {
			t.Errorf("mailbox %d: got %q, want %q", i, results[i].Outcome, outcome)
		}
	}

	if len(f.provider.requests) != 2 {
		t.Errorf("a mailbox that needs reauth must not be contacted: %d provider calls", len(f.provider.requests))
	}
}

func TestSyncNowThrottlesAMailboxWithinTheCooldown(t *testing.T) {
	f := newSyncFixture(t)
	f.provider.sync = syncWith(remoteFolders(), nil, mail.SyncCursor{})

	first, err := f.service.SyncNow(context.Background(), f.user, &f.mailbox.ID)
	requireNoError(t, err)

	second, err := f.service.SyncNow(context.Background(), f.user, &f.mailbox.ID)
	requireNoError(t, err)

	if first[0].Outcome != SyncOutcomeSynced {
		t.Errorf("first: %+v", first[0])
	}

	if second[0].Outcome != SyncOutcomeThrottled || second[0].RetryAfter != 30*time.Second {
		t.Errorf("second: %+v", second[0])
	}

	if len(f.provider.requests) != 1 {
		t.Errorf("provider calls: got %d, want 1", len(f.provider.requests))
	}

	if got := f.recorder.syncs[1]; got.outcome != metrics.SyncThrottled {
		t.Errorf("metrics: %+v", f.recorder.syncs)
	}
}

func TestSyncNowUnknownMailbox(t *testing.T) {
	f := newSyncFixture(t)
	other := newTestMailbox(f.user.ID)

	if _, err := f.service.SyncNow(context.Background(), f.user, &other.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("got %v, want not found", err)
	}
}

func TestSyncSkipsAMailboxThatIsAlreadySyncing(t *testing.T) {
	f := newSyncFixture(t)

	var nested []MailboxSyncResult

	f.provider.sync = func(ctx context.Context, _ mail.SyncRequest, _ mail.SyncSink) (mail.SyncCursor, error) {
		var err error

		nested, err = f.service.SyncNow(ctx, f.user, &f.mailbox.ID)
		requireNoError(t, err)

		return mail.SyncCursor{}, nil
	}

	requireNoError(t, f.service.SyncMailbox(context.Background(), f.user, f.mailbox.ID))

	if len(nested) != 1 || nested[0].Outcome != SyncOutcomeThrottled {
		t.Fatalf("nested sync: %+v", nested)
	}

	if len(f.provider.requests) != 1 {
		t.Errorf("provider calls: got %d, want 1", len(f.provider.requests))
	}

	skipped := 0

	for _, record := range f.recorder.syncs {
		if record.outcome == metrics.SyncSkipped {
			skipped++
		}
	}

	if skipped != 1 {
		t.Errorf("skipped metrics: %+v", f.recorder.syncs)
	}

	requireNoError(t, f.service.SyncMailbox(context.Background(), f.user, f.mailbox.ID))

	if len(f.provider.requests) != 2 {
		t.Error("the mailbox must be released after a sync")
	}
}

func TestSyncSchedulerRunOnce(t *testing.T) {
	f := newSyncFixture(t)
	good := newTestMailbox(f.user.ID)
	bad := newTestMailbox(f.user.ID)

	f.mailboxes.syncable = []domain.Mailbox{good, bad}
	f.mailboxes.mailbox = nil

	f.provider.sync = func(context.Context, mail.SyncRequest, mail.SyncSink) (mail.SyncCursor, error) {
		if len(f.provider.requests) == 2 {
			return mail.SyncCursor{}, errors.New("boom")
		}

		return mail.SyncCursor{}, nil
	}

	scheduler := NewSyncScheduler(f.service, f.mailboxes, f.recorder, "*/5 * * * *", fixedClock)

	summary := scheduler.RunOnce(context.Background())

	if summary != (SyncRunSummary{Mailboxes: 2, Failures: 1}) {
		t.Errorf("summary: %+v", summary)
	}

	if len(f.recorder.scheduled) != 1 || f.recorder.scheduled[0] != summary {
		t.Errorf("scheduled metrics: %+v", f.recorder.scheduled)
	}

	for _, record := range f.recorder.syncs {
		if record.trigger != metrics.SyncTriggerScheduled {
			t.Errorf("trigger: %+v", record)
		}
	}

	again := scheduler.RunOnce(context.Background())

	if again.Mailboxes != 2 {
		t.Errorf("scheduled runs are not throttled by the manual cooldown: %+v", again)
	}
}

func TestSyncSchedulerOffReturnsImmediately(t *testing.T) {
	f := newSyncFixture(t)

	scheduler := NewSyncScheduler(f.service, f.mailboxes, f.recorder, "off", fixedClock)

	requireNoError(t, scheduler.Run(context.Background()))
}

func TestSyncSchedulerRejectsABadSchedule(t *testing.T) {
	f := newSyncFixture(t)

	scheduler := NewSyncScheduler(f.service, f.mailboxes, f.recorder, "every now and then", fixedClock)

	if err := scheduler.Run(context.Background()); err == nil {
		t.Fatal("expected an error")
	}
}

func TestSyncMailboxResumesPartialInitialSync(t *testing.T) {
	f := newSyncFixture(t)
	first := remoteMessage("m1", "First", fixedNow.Add(-2*time.Hour))
	second := remoteMessage("m2", "Second", fixedNow.Add(-time.Hour))

	calls := 0
	f.provider.sync = func(ctx context.Context, request mail.SyncRequest, sink mail.SyncSink) (mail.SyncCursor, error) {
		calls++

		if err := sink.Folders(ctx, remoteFolders()); err != nil {
			return mail.SyncCursor{}, err
		}

		if calls == 1 {
			if err := sink.Messages(ctx, []mail.RemoteMessage{first}); err != nil {
				return mail.SyncCursor{}, err
			}

			return mail.SyncCursor{}, mail.ErrUnavailable
		}

		if _, ok := request.KnownExternalIDs["m1"]; !ok {
			t.Fatalf("expected m1 in KnownExternalIDs, got %+v", request.KnownExternalIDs)
		}

		if err := sink.Messages(ctx, []mail.RemoteMessage{second}); err != nil {
			return mail.SyncCursor{}, err
		}

		return mail.SyncCursor{HistoryID: ptrTo("100")}, nil
	}

	if err := f.service.SyncMailbox(context.Background(), f.user, f.mailbox.ID); !errors.Is(err, mail.ErrUnavailable) {
		t.Fatalf("first sync err = %v", err)
	}

	if err := f.service.SyncMailbox(context.Background(), f.user, f.mailbox.ID); err != nil {
		t.Fatalf("second sync err = %v", err)
	}

	if len(f.store.messages) != 2 {
		t.Fatalf("messages = %d, want 2: %+v", len(f.store.messages), f.store.messages)
	}
}
