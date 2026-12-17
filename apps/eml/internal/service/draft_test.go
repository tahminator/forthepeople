package service

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/apps/eml/internal/mail"
	"github.com/tahminator/forthepeople/apps/eml/internal/metrics"
	"github.com/tahminator/forthepeople/apps/eml/internal/repository"
	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/ratelimit"
	"github.com/tahminator/forthepeople/internal/users"
)

type memDrafts struct {
	repository.DraftRepository
	rows        map[uuid.UUID]domain.Draft
	attachments map[uuid.UUID][]domain.DraftAttachment
	contents    map[uuid.UUID][]byte
	updates     int
}

func newMemDrafts() *memDrafts {
	return &memDrafts{
		rows:        map[uuid.UUID]domain.Draft{},
		attachments: map[uuid.UUID][]domain.DraftAttachment{},
		contents:    map[uuid.UUID][]byte{},
	}
}

func (m *memDrafts) Create(_ context.Context, userID uuid.UUID, next domain.NewDraft) (domain.Draft, error) {
	draft := domain.Draft{
		ID:               uuid.New(),
		UserID:           userID,
		MailboxID:        next.MailboxID,
		ThreadID:         next.ThreadID,
		ReplyToMessageID: next.ReplyToMessageID,
		Mode:             next.Mode,
		To:               next.Content.To,
		Cc:               next.Content.Cc,
		Subject:          next.Content.Subject,
		BodyHTML:         next.Content.BodyHTML,
		BodyText:         next.Content.BodyText,
		InReplyTo:        next.InReplyTo,
		References:       next.References,
		Version:          1,
	}

	m.rows[draft.ID] = draft

	return draft, nil
}

func (m *memDrafts) Find(_ context.Context, _, draftID uuid.UUID) (domain.Draft, error) {
	draft, ok := m.rows[draftID]
	if !ok {
		return domain.Draft{}, errs.ErrNotFound
	}

	return draft, nil
}

func (m *memDrafts) Update(_ context.Context, _, draftID uuid.UUID, version int, content domain.DraftContent) (domain.Draft, error) {
	draft, ok := m.rows[draftID]
	if !ok {
		return domain.Draft{}, errs.ErrNotFound
	}

	if draft.Version != version {
		return domain.Draft{}, errs.ErrConflict
	}

	draft.MailboxID = content.MailboxID
	draft.To, draft.Cc, draft.Bcc = content.To, content.Cc, content.Bcc
	draft.Subject, draft.BodyHTML, draft.BodyText = content.Subject, content.BodyHTML, content.BodyText
	draft.Version++

	m.rows[draftID] = draft
	m.updates++

	return draft, nil
}

func (m *memDrafts) SetProviderState(_ context.Context, _, draftID uuid.UUID, providerDraftID *string, needsSync bool) error {
	draft := m.rows[draftID]

	draft.ProviderDraftID = providerDraftID
	draft.NeedsSync = needsSync

	m.rows[draftID] = draft

	return nil
}

func (m *memDrafts) Delete(_ context.Context, _, draftID uuid.UUID) error {
	delete(m.rows, draftID)

	return nil
}

func (m *memDrafts) Attachments(_ context.Context, _, draftID uuid.UUID) ([]domain.DraftAttachment, error) {
	return m.attachments[draftID], nil
}

func (m *memDrafts) AttachmentContent(_ context.Context, _, _, attachmentID uuid.UUID) ([]byte, error) {
	return m.contents[attachmentID], nil
}

func (m *memDrafts) AddAttachment(_ context.Context, _, draftID uuid.UUID, attachment domain.NewDraftAttachment) (domain.DraftAttachment, error) {
	added := domain.DraftAttachment{
		ID:                 uuid.New(),
		DraftID:            draftID,
		Filename:           attachment.Filename,
		MIMEType:           attachment.MIMEType,
		SizeBytes:          int64(len(attachment.Content)),
		SourceAttachmentID: attachment.SourceAttachmentID,
	}

	m.attachments[draftID] = append(m.attachments[draftID], added)
	m.contents[added.ID] = attachment.Content

	return added, nil
}

type draftMemMailboxes struct {
	repository.MailboxRepository
	list []domain.Mailbox
}

func (m *draftMemMailboxes) List(context.Context, uuid.UUID) ([]domain.Mailbox, error) {
	return m.list, nil
}

func (m *draftMemMailboxes) Find(_ context.Context, _, id uuid.UUID) (domain.Mailbox, error) {
	for _, mailbox := range m.list {
		if mailbox.ID == id {
			return mailbox, nil
		}
	}

	return domain.Mailbox{}, errs.ErrNotFound
}

type draftMemMessages struct {
	repository.MessageRepository
	message     domain.MessageWithLocations
	attachments []domain.Attachment
}

func (m *draftMemMessages) Find(_ context.Context, _, id uuid.UUID) (domain.MessageWithLocations, error) {
	if m.message.ID != id {
		return domain.MessageWithLocations{}, errs.ErrNotFound
	}

	return m.message, nil
}

func (m *draftMemMessages) Attachments(context.Context, uuid.UUID, uuid.UUID) ([]domain.Attachment, error) {
	return m.attachments, nil
}

func (m *draftMemMessages) FindAttachment(_ context.Context, _, _, id uuid.UUID) (domain.Attachment, error) {
	for _, attachment := range m.attachments {
		if attachment.ID == id {
			return attachment, nil
		}
	}

	return domain.Attachment{}, errs.ErrNotFound
}

type draftMemThreads struct {
	repository.ThreadRepository
}

func (draftMemThreads) Find(context.Context, uuid.UUID, uuid.UUID) (domain.ThreadDetail, error) {
	return domain.ThreadDetail{Key: "thread-key"}, nil
}

type draftFolders struct {
	repository.FolderRepository
}

func (draftFolders) List(context.Context, uuid.UUID, uuid.UUID) ([]domain.Folder, error) {
	return []domain.Folder{{ExternalID: "Sent", Name: "Sent", Role: domain.FolderRoleSent}}, nil
}

type fakeMailProvider struct {
	mail.MailProvider
	body        mail.RemoteBody
	bodyErr     error
	saveErr     error
	deleteErr   error
	sendErr     error
	sent        []mail.Outgoing
	saved       []mail.DraftRequest
	deleted     []string
	fetched     []string
	attachBytes []byte
}

func (f *fakeMailProvider) Body(context.Context, mail.Account, mail.MessageRef) (mail.RemoteBody, error) {
	return f.body, f.bodyErr
}

func (f *fakeMailProvider) Attachment(_ context.Context, _ mail.Account, _ mail.MessageRef, id string) ([]byte, error) {
	f.fetched = append(f.fetched, id)

	return f.attachBytes, nil
}

func (f *fakeMailProvider) SaveDraft(_ context.Context, _ mail.Account, request mail.DraftRequest) (string, error) {
	if f.saveErr != nil {
		return "", f.saveErr
	}

	f.saved = append(f.saved, request)

	return "remote-" + strconv.Itoa(len(f.saved)), nil
}

func (f *fakeMailProvider) DeleteDraft(_ context.Context, _ mail.Account, ref mail.DraftRef) error {
	f.deleted = append(f.deleted, ref.ProviderDraftID)

	return f.deleteErr
}

func (f *fakeMailProvider) Send(_ context.Context, _ mail.Account, message mail.Outgoing) (mail.SentMessage, error) {
	if f.sendErr != nil {
		return mail.SentMessage{}, f.sendErr
	}

	f.sent = append(f.sent, message)

	return mail.SentMessage{}, nil
}

type fakeOpener struct {
	provider *fakeMailProvider
}

func (o fakeOpener) Open(_ context.Context, _ users.User, id uuid.UUID) (OpenMailbox, error) {
	return OpenMailbox{Mailbox: domain.Mailbox{ID: id}, Provider: o.provider}, nil
}

func (o fakeOpener) For(mailbox domain.Mailbox) (OpenMailbox, error) {
	return OpenMailbox{Mailbox: mailbox, Provider: o.provider}, nil
}

type fakeSyncer struct {
	synced []uuid.UUID
}

func (f *fakeSyncer) SyncMailbox(_ context.Context, _ users.User, id uuid.UUID) error {
	f.synced = append(f.synced, id)

	return errors.New("sync failed")
}

type sendRecorder struct {
	metrics.Noop
	kinds    []metrics.SendKind
	outcomes []metrics.SendOutcome
}

func (r *sendRecorder) MessageSent(kind metrics.SendKind, outcome metrics.SendOutcome) {
	r.kinds = append(r.kinds, kind)
	r.outcomes = append(r.outcomes, outcome)
}

type draftHarness struct {
	service   *DraftService
	user      users.User
	drafts    *memDrafts
	messages  *draftMemMessages
	provider  *fakeMailProvider
	syncer    *fakeSyncer
	limits    *fakeRateLimits
	recorder  *sendRecorder
	work      domain.Mailbox
	personal  domain.Mailbox
	mailboxes *draftMemMailboxes
}

func newDraftHarness() *draftHarness {
	user := users.User{ID: uuid.New(), Email: "me@example.com"}

	work := domain.Mailbox{ID: uuid.New(), UserID: user.ID, Email: "Me@Work.example", Status: domain.MailboxStatusActive, IsDefault: true}
	personal := domain.Mailbox{ID: uuid.New(), UserID: user.ID, Email: "me@home.example", Status: domain.MailboxStatusActive}

	h := &draftHarness{
		user:      user,
		drafts:    newMemDrafts(),
		messages:  &draftMemMessages{},
		provider:  &fakeMailProvider{},
		syncer:    &fakeSyncer{},
		limits:    &fakeRateLimits{hit: ratelimit.Hit{Hits: 1}},
		recorder:  &sendRecorder{},
		work:      work,
		personal:  personal,
		mailboxes: &draftMemMailboxes{list: []domain.Mailbox{personal, work}},
	}

	h.service = NewDraftService(DraftDependencies{
		Access:    fakeOpener{provider: h.provider},
		Drafts:    h.drafts,
		Messages:  h.messages,
		Threads:   draftMemThreads{},
		Folders:   draftFolders{},
		Mailboxes: h.mailboxes,
		Syncer:    h.syncer,
		Limiter:   ratelimit.NewLimiter(h.limits),
		Recorder:  h.recorder,
		Now:       fixedClock,
	})

	h.service.background = func(task func()) { task() }

	return h
}

func (h *draftHarness) original() domain.MessageWithLocations {
	id := "<orig@remote>"
	name := "Alice"
	sent := time.Date(2026, time.March, 1, 15, 4, 0, 0, time.UTC)

	message := domain.MessageWithLocations{
		Message: domain.Message{
			ID:              uuid.New(),
			UserID:          h.user.ID,
			MailboxID:       h.work.ID,
			ThreadID:        uuid.New(),
			MessageIDHeader: &id,
			References:      []string{"<root@remote>"},
			FromName:        &name,
			FromEmail:       "alice@remote.example",
			To:              []domain.Address{{Email: "me@work.example"}, {Name: "Bob", Email: "bob@remote.example"}},
			Cc:              []domain.Address{{Email: "BOB@remote.example"}, {Email: "carol@remote.example"}, {Email: "ME@home.example"}},
			Subject:         "Plans",
			SentAt:          &sent,
		},
		ThreadKey: "thread-key",
	}

	h.messages.message = message

	return message
}

func emails(addresses []domain.Address) []string {
	out := make([]string, 0, len(addresses))

	for _, address := range addresses {
		out = append(out, address.Email)
	}

	return out
}

func TestCreateReplyMath(t *testing.T) {
	tests := []struct {
		name    string
		mode    domain.DraftMode
		replyTo []domain.Address
		subject string
		wantTo  []string
		wantCc  []string
		wantSub string
	}{
		{name: "reply goes to sender", mode: domain.DraftModeReply, subject: "Plans", wantTo: []string{"alice@remote.example"}, wantSub: "Re: Plans"},
		{name: "reply prefers reply-to", mode: domain.DraftModeReply, replyTo: []domain.Address{{Email: "list@remote.example"}}, subject: "Plans", wantTo: []string{"list@remote.example"}, wantSub: "Re: Plans"},
		{name: "reply keeps a single prefix", mode: domain.DraftModeReply, subject: "RE: Plans", wantTo: []string{"alice@remote.example"}, wantSub: "RE: Plans"},
		{name: "reply all drops own addresses and duplicates", mode: domain.DraftModeReplyAll, subject: "Plans", wantTo: []string{"alice@remote.example", "bob@remote.example"}, wantCc: []string{"carol@remote.example"}, wantSub: "Re: Plans"},
		{name: "forward has no recipients", mode: domain.DraftModeForward, subject: "Plans", wantSub: "Fwd: Plans"},
		{name: "forward keeps a single prefix", mode: domain.DraftModeForward, subject: "Fwd: Plans", wantSub: "Fwd: Plans"},
		{name: "forward recognises fw", mode: domain.DraftModeForward, subject: "FW: Plans", wantSub: "FW: Plans"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := newDraftHarness()
			message := h.original()

			h.messages.message.Subject = tt.subject
			h.messages.message.ReplyTo = tt.replyTo
			h.provider.bodyErr = errors.New("offline")

			detail, err := h.service.Create(context.Background(), h.user, DraftStart{Mode: tt.mode, MessageID: &message.ID})
			if err != nil {
				t.Fatal(err)
			}

			draft := detail.Draft

			if got := emails(draft.To); !slices.Equal(got, tt.wantTo) {
				t.Errorf("to = %v, want %v", got, tt.wantTo)
			}

			if got := emails(draft.Cc); !slices.Equal(got, tt.wantCc) {
				t.Errorf("cc = %v, want %v", got, tt.wantCc)
			}

			if draft.Subject != tt.wantSub {
				t.Errorf("subject = %q, want %q", draft.Subject, tt.wantSub)
			}

			if draft.MailboxID != h.work.ID {
				t.Errorf("mailbox = %v, want the message's mailbox", draft.MailboxID)
			}
		})
	}
}

func TestCreateReplyChainAndQuote(t *testing.T) {
	h := newDraftHarness()
	message := h.original()

	html := "<p>Lunch at noon?</p><script>alert(1)</script>"
	text := "Lunch at noon?\n\nBring cash"

	h.provider.body = mail.RemoteBody{HTML: &html, Text: &text}

	detail, err := h.service.Create(context.Background(), h.user, DraftStart{Mode: domain.DraftModeReply, MessageID: &message.ID})
	if err != nil {
		t.Fatal(err)
	}

	draft := detail.Draft

	if draft.InReplyTo == nil || *draft.InReplyTo != "<orig@remote>" {
		t.Errorf("in-reply-to = %v", draft.InReplyTo)
	}

	if want := []string{"<root@remote>", "<orig@remote>"}; !slices.Equal(draft.References, want) {
		t.Errorf("references = %v, want %v", draft.References, want)
	}

	if draft.ThreadID == nil || *draft.ThreadID != message.ThreadID {
		t.Errorf("thread = %v", draft.ThreadID)
	}

	wantHeader := "On Sun, Mar 1, 2026 at 3:04 PM, Alice wrote:"

	if !strings.Contains(draft.BodyHTML, wantHeader) || !strings.Contains(draft.BodyHTML, "<blockquote>") {
		t.Errorf("html quote = %q", draft.BodyHTML)
	}

	if strings.Contains(draft.BodyHTML, "script") {
		t.Errorf("quote was not sanitized: %q", draft.BodyHTML)
	}

	if want := "\n\n" + wantHeader + "\n> Lunch at noon?\n>\n> Bring cash"; draft.BodyText != want {
		t.Errorf("text quote = %q, want %q", draft.BodyText, want)
	}
}

func TestCreateWithoutQuoteWhenBodyFails(t *testing.T) {
	h := newDraftHarness()
	message := h.original()

	h.provider.bodyErr = errors.New("offline")

	detail, err := h.service.Create(context.Background(), h.user, DraftStart{Mode: domain.DraftModeReply, MessageID: &message.ID})
	if err != nil {
		t.Fatal(err)
	}

	if detail.Draft.BodyHTML != "" || detail.Draft.BodyText != "" {
		t.Errorf("expected empty body, got %q %q", detail.Draft.BodyHTML, detail.Draft.BodyText)
	}
}

func TestCreateNewPicksMailbox(t *testing.T) {
	h := newDraftHarness()

	detail, err := h.service.Create(context.Background(), h.user, DraftStart{Mode: domain.DraftModeNew})
	if err != nil {
		t.Fatal(err)
	}

	if detail.Draft.MailboxID != h.work.ID {
		t.Errorf("default mailbox not used")
	}

	h.mailboxes.list[1].IsDefault = false

	detail, err = h.service.Create(context.Background(), h.user, DraftStart{Mode: domain.DraftModeNew})
	if err != nil {
		t.Fatal(err)
	}

	if detail.Draft.MailboxID != h.personal.ID {
		t.Errorf("first active mailbox not used")
	}

	detail, err = h.service.Create(context.Background(), h.user, DraftStart{Mode: domain.DraftModeNew, MailboxID: &h.work.ID})
	if err != nil {
		t.Fatal(err)
	}

	if detail.Draft.MailboxID != h.work.ID {
		t.Errorf("requested mailbox not used")
	}
}

func TestCreateForwardAttachesOriginals(t *testing.T) {
	h := newDraftHarness()
	message := h.original()

	h.messages.attachments = []domain.Attachment{
		{ID: uuid.New(), MessageID: message.ID, ExternalID: "att-1", Filename: "report.pdf", MIMEType: "application/pdf", SizeBytes: 10},
		{ID: uuid.New(), MessageID: message.ID, ExternalID: "att-2", Filename: "logo.png", MIMEType: "image/png", IsInline: true},
	}

	detail, err := h.service.Create(context.Background(), h.user, DraftStart{Mode: domain.DraftModeForward, MessageID: &message.ID})
	if err != nil {
		t.Fatal(err)
	}

	if len(detail.Attachments) != 1 || detail.Attachments[0].Filename != "report.pdf" {
		t.Fatalf("attachments = %+v", detail.Attachments)
	}

	if detail.Attachments[0].SourceAttachmentID == nil || *detail.Attachments[0].SourceAttachmentID != h.messages.attachments[0].ID {
		t.Errorf("source attachment not recorded")
	}

	if len(h.provider.fetched) != 0 {
		t.Errorf("attachments must not be fetched before send")
	}
}

func TestSendFetchesForwardedAttachments(t *testing.T) {
	h := newDraftHarness()
	message := h.original()

	h.messages.attachments = []domain.Attachment{{ID: uuid.New(), MessageID: message.ID, ExternalID: "att-1", Filename: "report.pdf", MIMEType: "application/pdf", SizeBytes: 3}}
	h.provider.attachBytes = []byte("pdf")

	detail, err := h.service.Create(context.Background(), h.user, DraftStart{Mode: domain.DraftModeForward, MessageID: &message.ID})
	if err != nil {
		t.Fatal(err)
	}

	own, err := h.service.AddAttachment(context.Background(), h.user, detail.Draft.ID, NewAttachment{Filename: "../notes.txt", MIMEType: "text/plain; charset=utf-8", Content: []byte("hi")})
	if err != nil {
		t.Fatal(err)
	}

	if own.Filename != "notes.txt" || own.MIMEType != "text/plain" {
		t.Errorf("attachment not cleaned: %+v", own)
	}

	h.drafts.rows[detail.Draft.ID] = withTo(h.drafts.rows[detail.Draft.ID], "dave@remote.example")

	if _, err := h.service.Send(context.Background(), h.user, detail.Draft.ID); err != nil {
		t.Fatal(err)
	}

	if !slices.Equal(h.provider.fetched, []string{"att-1"}) {
		t.Errorf("fetched = %v", h.provider.fetched)
	}

	sent := h.provider.sent[0]

	if len(sent.Attachments) != 2 || string(sent.Attachments[0].Content) != "pdf" || string(sent.Attachments[1].Content) != "hi" {
		t.Errorf("attachments = %+v", sent.Attachments)
	}
}

func withTo(draft domain.Draft, email string) domain.Draft {
	draft.To = []domain.Address{{Email: email}}

	return draft
}

func newSavable(t *testing.T, h *draftHarness) domain.Draft {
	t.Helper()

	detail, err := h.service.Create(context.Background(), h.user, DraftStart{Mode: domain.DraftModeNew})
	if err != nil {
		t.Fatal(err)
	}

	return detail.Draft
}

func content(h *draftHarness, subject string) domain.DraftContent {
	return domain.DraftContent{
		MailboxID: h.work.ID,
		To:        []domain.Address{{Name: "Dave", Email: "dave@remote.example"}},
		Bcc:       []domain.Address{{Email: "hidden@remote.example"}},
		Subject:   subject,
		BodyHTML:  "<p>hi</p><script>x</script>",
		BodyText:  "hi",
	}
}

func TestSaveMirrorsAndVersions(t *testing.T) {
	h := newDraftHarness()
	draft := newSavable(t, h)

	detail, err := h.service.Save(context.Background(), h.user, draft.ID, 1, content(h, "Hello"))
	if err != nil {
		t.Fatal(err)
	}

	if detail.Draft.Version != 2 || detail.Draft.ProviderDraftID == nil || detail.Draft.NeedsSync {
		t.Fatalf("draft = %+v", detail.Draft)
	}

	if strings.Contains(detail.Draft.BodyHTML, "script") {
		t.Errorf("body not sanitized")
	}

	if len(h.provider.saved) != 1 || len(h.provider.saved[0].Message.Bcc) != 1 {
		t.Fatalf("saved = %+v", h.provider.saved)
	}

	_, err = h.service.Save(context.Background(), h.user, draft.ID, 2, content(h, "Hello again"))
	if err != nil {
		t.Fatal(err)
	}

	if previous := h.provider.saved[1].Previous; previous == nil || previous.ProviderDraftID != *detail.Draft.ProviderDraftID {
		t.Errorf("previous provider draft not passed: %+v", previous)
	}
}

func TestSaveStaleVersionConflicts(t *testing.T) {
	h := newDraftHarness()
	draft := newSavable(t, h)

	if _, err := h.service.Save(context.Background(), h.user, draft.ID, 1, content(h, "One")); err != nil {
		t.Fatal(err)
	}

	_, err := h.service.Save(context.Background(), h.user, draft.ID, 1, content(h, "Two"))
	if !errors.Is(err, errs.ErrConflict) {
		t.Fatalf("err = %v, want conflict", err)
	}

	if len(h.provider.saved) != 1 {
		t.Errorf("a stale save must not reach the provider")
	}
}

func TestSaveUnchangedSkipsMirror(t *testing.T) {
	h := newDraftHarness()
	draft := newSavable(t, h)

	if _, err := h.service.Save(context.Background(), h.user, draft.ID, 1, content(h, "One")); err != nil {
		t.Fatal(err)
	}

	again, err := h.service.Save(context.Background(), h.user, draft.ID, 2, content(h, "One"))
	if err != nil {
		t.Fatal(err)
	}

	if again.Draft.Version != 2 || h.drafts.updates != 1 || len(h.provider.saved) != 1 {
		t.Errorf("version %d, updates %d, mirrors %d", again.Draft.Version, h.drafts.updates, len(h.provider.saved))
	}
}

func TestSaveMirrorFailureSetsNeedsSyncAndRetries(t *testing.T) {
	h := newDraftHarness()
	draft := newSavable(t, h)

	h.provider.saveErr = mail.ErrUnavailable

	detail, err := h.service.Save(context.Background(), h.user, draft.ID, 1, content(h, "One"))
	if err != nil {
		t.Fatalf("a provider failure must not fail the save: %v", err)
	}

	if !detail.Draft.NeedsSync || h.drafts.rows[draft.ID].Subject != "One" || !h.drafts.rows[draft.ID].NeedsSync {
		t.Fatalf("draft = %+v", detail.Draft)
	}

	h.provider.saveErr = nil

	detail, err = h.service.Save(context.Background(), h.user, draft.ID, 2, content(h, "One"))
	if err != nil {
		t.Fatal(err)
	}

	if detail.Draft.NeedsSync || detail.Draft.ProviderDraftID == nil || len(h.provider.saved) != 1 {
		t.Errorf("retry did not mirror: %+v", detail.Draft)
	}
}

func TestSaveValidation(t *testing.T) {
	many := make([]domain.Address, domain.MaxRecipients+1)

	for i := range many {
		many[i] = domain.Address{Email: "a" + strings.Repeat("b", i%5) + string(rune('a'+i%26)) + "@x.example"}
	}

	tests := []struct {
		name   string
		change func(*domain.DraftContent)
	}{
		{name: "too many recipients", change: func(c *domain.DraftContent) { c.To = many }},
		{name: "bad address", change: func(c *domain.DraftContent) { c.Cc = []domain.Address{{Email: "not-an-address"}} }},
		{name: "multi-line subject", change: func(c *domain.DraftContent) { c.Subject = "a\r\nBcc: x@y.example" }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := newDraftHarness()
			draft := newSavable(t, h)
			c := content(h, "s")

			tt.change(&c)

			if _, err := h.service.Save(context.Background(), h.user, draft.ID, 1, c); !errors.Is(err, errs.ErrInvalid) {
				t.Fatalf("err = %v, want invalid", err)
			}
		})
	}

	t.Run("foreign mailbox", func(t *testing.T) {
		h := newDraftHarness()
		draft := newSavable(t, h)
		c := content(h, "s")

		c.MailboxID = uuid.New()

		if _, err := h.service.Save(context.Background(), h.user, draft.ID, 1, c); !errors.Is(err, errs.ErrNotFound) {
			t.Fatalf("err = %v, want not found", err)
		}
	})
}

func TestAttachmentCap(t *testing.T) {
	h := newDraftHarness()
	draft := newSavable(t, h)

	big := make([]byte, domain.MaxMessageSizeBytes-5)

	if _, err := h.service.AddAttachment(context.Background(), h.user, draft.ID, NewAttachment{Filename: "a.bin", Content: big}); err != nil {
		t.Fatal(err)
	}

	_, err := h.service.AddAttachment(context.Background(), h.user, draft.ID, NewAttachment{Filename: "b.bin", Content: make([]byte, 6)})
	if !errors.Is(err, errs.ErrInvalid) {
		t.Fatalf("err = %v, want invalid", err)
	}

	if _, err := h.service.AddAttachment(context.Background(), h.user, draft.ID, NewAttachment{Filename: "c.bin", Content: make([]byte, 5)}); err != nil {
		t.Fatalf("exactly at the cap must pass: %v", err)
	}
}

func TestSendDeletesDraftsAndSyncs(t *testing.T) {
	h := newDraftHarness()
	message := h.original()

	h.provider.body = mail.RemoteBody{}

	reply, err := h.service.Create(context.Background(), h.user, DraftStart{Mode: domain.DraftModeReply, MessageID: &message.ID})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := h.service.Save(context.Background(), h.user, reply.Draft.ID, 1, content(h, "Re: Plans")); err != nil {
		t.Fatal(err)
	}

	h.provider.deleteErr = mail.ErrNotFound

	result, err := h.service.Send(context.Background(), h.user, reply.Draft.ID)
	if err != nil {
		t.Fatal(err)
	}

	if result.MailboxID != h.work.ID || result.ThreadID == nil || *result.ThreadID != message.ThreadID {
		t.Errorf("result = %+v", result)
	}

	if _, ok := h.drafts.rows[reply.Draft.ID]; ok {
		t.Errorf("draft row not deleted")
	}

	if len(h.provider.deleted) != 1 {
		t.Errorf("provider draft not deleted: %v", h.provider.deleted)
	}

	sent := h.provider.sent[0]

	if sent.ThreadKey == nil || *sent.ThreadKey != "thread-key" || len(sent.Bcc) != 1 || sent.From.Email != "Me@Work.example" {
		t.Errorf("sent = %+v", sent)
	}

	if len(h.syncer.synced) != 1 || h.syncer.synced[0] != h.work.ID {
		t.Errorf("synced = %v", h.syncer.synced)
	}

	if len(h.recorder.kinds) != 1 || h.recorder.kinds[0] != metrics.SendKindReply || h.recorder.outcomes[0] != metrics.SendOutcomeSuccess {
		t.Errorf("metrics = %v %v", h.recorder.kinds, h.recorder.outcomes)
	}
}

func TestSendFailureKeepsDraft(t *testing.T) {
	h := newDraftHarness()
	draft := newSavable(t, h)

	if _, err := h.service.Save(context.Background(), h.user, draft.ID, 1, content(h, "One")); err != nil {
		t.Fatal(err)
	}

	h.provider.sendErr = mail.ErrUnavailable

	_, err := h.service.Send(context.Background(), h.user, draft.ID)
	if !errors.Is(err, errs.ErrUnavailable) {
		t.Fatalf("err = %v, want unavailable", err)
	}

	if _, ok := h.drafts.rows[draft.ID]; !ok {
		t.Errorf("draft must survive a failed send")
	}

	if len(h.limits.released) != 1 || h.recorder.outcomes[0] != metrics.SendOutcomeError || len(h.syncer.synced) != 0 {
		t.Errorf("released %v outcomes %v synced %v", h.limits.released, h.recorder.outcomes, h.syncer.synced)
	}
}

func TestSendNeedsRecipient(t *testing.T) {
	h := newDraftHarness()
	draft := newSavable(t, h)

	if _, err := h.service.Send(context.Background(), h.user, draft.ID); !errors.Is(err, errs.ErrInvalid) {
		t.Fatalf("err = %v, want invalid", err)
	}

	if len(h.limits.hits) != 0 {
		t.Errorf("an invalid send must not use up the limit")
	}
}

func TestSendRateLimited(t *testing.T) {
	h := newDraftHarness()
	draft := newSavable(t, h)

	if _, err := h.service.Save(context.Background(), h.user, draft.ID, 1, content(h, "One")); err != nil {
		t.Fatal(err)
	}

	h.limits.hit = ratelimit.Hit{Hits: sendLimit.Max + 1, RetryAfter: time.Minute}

	_, err := h.service.Send(context.Background(), h.user, draft.ID)

	var throttled *errs.ThrottledError

	if !errors.As(err, &throttled) || throttled.RetryAfter != time.Minute {
		t.Fatalf("err = %v, want throttled", err)
	}

	if len(h.provider.sent) != 0 {
		t.Errorf("throttled send reached the provider")
	}

	if want := "send:" + h.user.ID.String(); len(h.limits.hits) != 1 || h.limits.hits[0] != want {
		t.Errorf("hits = %v", h.limits.hits)
	}
}

func TestDeleteIgnoresMissingProviderDraft(t *testing.T) {
	h := newDraftHarness()
	draft := newSavable(t, h)

	if _, err := h.service.Save(context.Background(), h.user, draft.ID, 1, content(h, "One")); err != nil {
		t.Fatal(err)
	}

	h.provider.deleteErr = mail.ErrNotFound

	if err := h.service.Delete(context.Background(), h.user, draft.ID); err != nil {
		t.Fatal(err)
	}

	if _, ok := h.drafts.rows[draft.ID]; ok || len(h.provider.deleted) != 1 {
		t.Errorf("rows %v deleted %v", h.drafts.rows, h.provider.deleted)
	}
}

func TestDraftCursorRoundTrip(t *testing.T) {
	want := domain.DraftCursor{UpdatedAt: time.Date(2026, time.March, 1, 2, 3, 4, 5000, time.UTC), ID: uuid.New()}

	got, err := decodeDraftCursor(encodeDraftCursor(want))
	if err != nil || got == nil || !got.UpdatedAt.Equal(want.UpdatedAt) || got.ID != want.ID {
		t.Fatalf("got %+v, %v", got, err)
	}

	if _, err := decodeDraftCursor("???"); !errors.Is(err, errs.ErrInvalid) {
		t.Errorf("err = %v, want invalid", err)
	}
}

type fakeContactsRepo struct {
	results []domain.Contact
	err     error
	queries []string
	limits  []int
}

func (f *fakeContactsRepo) Search(_ context.Context, _ uuid.UUID, query string, limit int) ([]domain.Contact, error) {
	f.queries = append(f.queries, query)
	f.limits = append(f.limits, limit)

	return f.results, f.err
}

type fakeContactProvider struct {
	mail.MailProvider
	contacts []domain.Contact
	err      error
	queries  []string
	limits   []int
}

func (f *fakeContactProvider) Contacts(_ context.Context, _ mail.Account, query string, limit int) ([]domain.Contact, error) {
	f.queries = append(f.queries, query)
	f.limits = append(f.limits, limit)

	return f.contacts, f.err
}

type routedOpener struct {
	byID map[uuid.UUID]OpenMailbox
}

func (o routedOpener) Open(_ context.Context, _ users.User, id uuid.UUID) (OpenMailbox, error) {
	open, ok := o.byID[id]
	if !ok {
		return OpenMailbox{}, errs.ErrNotFound
	}

	return open, nil
}

func (o routedOpener) For(mailbox domain.Mailbox) (OpenMailbox, error) {
	open, ok := o.byID[mailbox.ID]
	if !ok {
		return OpenMailbox{}, errs.ErrNotFound
	}

	return open, nil
}

func TestDraftContactsMergesAndDeduplicates(t *testing.T) {
	user := users.User{ID: uuid.New(), Email: "me@example.com"}

	googleBox := domain.Mailbox{ID: uuid.New(), UserID: user.ID, Email: "me@company.com", Status: domain.MailboxStatusActive}
	imapBox := domain.Mailbox{ID: uuid.New(), UserID: user.ID, Email: "me@custom.example", Status: domain.MailboxStatusActive}
	reauthBox := domain.Mailbox{ID: uuid.New(), UserID: user.ID, Email: "stale@company.com", Status: domain.MailboxStatusNeedsReauth}

	tests := []struct {
		name      string
		query     string
		local     []domain.Contact
		remote    []domain.Contact
		remoteErr error
		want      []domain.Contact
	}{
		{
			name:  "fills missing local name and appends directory contacts",
			query: "company",
			local: []domain.Contact{
				{Name: "", Email: "alice@company.com"},
				{Name: "Bob Local", Email: "bob@company.com"},
			},
			remote: []domain.Contact{
				{Name: "Alice Workspace", Email: "ALICE@company.com"},
				{Name: "Bob Directory", Email: "bob@company.com"},
				{Name: "Self User", Email: "me@company.com"},
				{Name: "Carol Directory", Email: "carol@company.com"},
			},
			want: []domain.Contact{
				{Name: "Alice Workspace", Email: "alice@company.com"},
				{Name: "Bob Local", Email: "bob@company.com"},
				{Name: "Self User", Email: "me@company.com"},
				{Name: "Carol Directory", Email: "carol@company.com"},
			},
		},
		{
			name:  "empty query skips own mailbox email from provider",
			query: "",
			local: []domain.Contact{
				{Name: "Alice", Email: "alice@company.com"},
			},
			remote: []domain.Contact{
				{Name: "Self User", Email: "ME@company.com"},
				{Name: "Carol", Email: "carol@company.com"},
			},
			want: []domain.Contact{
				{Name: "Alice", Email: "alice@company.com"},
				{Name: "Carol", Email: "carol@company.com"},
			},
		},
		{
			name:      "provider error still returns local contacts",
			query:     "alice",
			local:     []domain.Contact{{Name: "Alice", Email: "alice@company.com"}},
			remoteErr: errors.New("people api down"),
			want:      []domain.Contact{{Name: "Alice", Email: "alice@company.com"}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeContactsRepo{results: tt.local}
			googleProvider := &fakeContactProvider{contacts: tt.remote, err: tt.remoteErr}
			reauthProvider := &fakeContactProvider{contacts: []domain.Contact{{Name: "Stale", Email: "stale@example.com"}}}

			svc := NewDraftService(DraftDependencies{
				Contacts:  repo,
				Mailboxes: &draftMemMailboxes{list: []domain.Mailbox{googleBox, imapBox, reauthBox}},
				Access: routedOpener{byID: map[uuid.UUID]OpenMailbox{
					googleBox.ID: {Mailbox: googleBox, Provider: googleProvider},
					imapBox.ID:   {Mailbox: imapBox, Provider: &fakeMailProvider{}},
					reauthBox.ID: {Mailbox: reauthBox, Provider: reauthProvider},
				}},
			})

			got, err := svc.Contacts(context.Background(), user, tt.query)
			if err != nil {
				t.Fatal(err)
			}

			if !slices.Equal(got, tt.want) {
				t.Fatalf("contacts = %+v, want %+v", got, tt.want)
			}

			if len(repo.limits) != 1 || repo.limits[0] != contactLimit {
				t.Errorf("local limits = %v, want [%d]", repo.limits, contactLimit)
			}

			if len(googleProvider.queries) != 1 || googleProvider.queries[0] != strings.TrimSpace(tt.query) {
				t.Errorf("provider queries = %v", googleProvider.queries)
			}

			if len(reauthProvider.queries) != 0 {
				t.Errorf("inactive mailbox provider should not be called")
			}
		})
	}
}

func TestDraftContactsCapsMergedAtLimit(t *testing.T) {
	user := users.User{ID: uuid.New(), Email: "me@example.com"}
	googleBox := domain.Mailbox{ID: uuid.New(), UserID: user.ID, Email: "me@company.com", Status: domain.MailboxStatusActive}

	local := make([]domain.Contact, 10)
	for i := range local {
		local[i] = domain.Contact{Name: "Local", Email: "local" + strconv.Itoa(i) + "@example.com"}
	}

	remote := make([]domain.Contact, 10)
	for i := range remote {
		remote[i] = domain.Contact{Name: "Remote", Email: "remote" + strconv.Itoa(i) + "@company.com"}
	}

	svc := NewDraftService(DraftDependencies{
		Contacts:  &fakeContactsRepo{results: local},
		Mailboxes: &draftMemMailboxes{list: []domain.Mailbox{googleBox}},
		Access: routedOpener{byID: map[uuid.UUID]OpenMailbox{
			googleBox.ID: {Mailbox: googleBox, Provider: &fakeContactProvider{contacts: remote}},
		}},
	})

	got, err := svc.Contacts(context.Background(), user, "e")
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != contactLimit {
		t.Fatalf("len(contacts) = %d, want %d", len(got), contactLimit)
	}

	if got[0].Email != "local0@example.com" || got[14].Email != "remote4@company.com" {
		t.Fatalf("unexpected order/cap: first=%+v last=%+v", got[0], got[14])
	}
}
