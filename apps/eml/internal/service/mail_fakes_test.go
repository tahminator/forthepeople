package service

import (
	"context"
	"slices"
	"sync"
	"testing"
	"time"
	"uuid"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/apps/eml/internal/mail"
	"github.com/tahminator/forthepeople/apps/eml/internal/metrics"
	"github.com/tahminator/forthepeople/apps/eml/internal/repository"
	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/ratelimit"
	"github.com/tahminator/forthepeople/internal/telemetry"
	"github.com/tahminator/forthepeople/internal/users"
)

type callLog struct {
	mu    sync.Mutex
	calls []string
}

func (l *callLog) add(call string) {
	l.mu.Lock()
	defer l.mu.Unlock()

	l.calls = append(l.calls, call)
}

type syncListener struct {
	log *callLog
}

func (l syncListener) MailboxSynced(context.Context, uuid.UUID, uuid.UUID) {
	l.log.add("listener.MailboxSynced")
}

func (l *callLog) all() []string {
	l.mu.Lock()
	defer l.mu.Unlock()

	return slices.Clone(l.calls)
}

func (l *callLog) index(call string) int {
	return slices.Index(l.all(), call)
}

type memStore struct {
	log        *callLog
	folders    map[string]domain.Folder
	threadIDs  map[string]uuid.UUID
	threadKeys map[uuid.UUID]string
	messages   map[string]domain.Message
	links      map[string][]domain.MessageFolderLink
	attachs    map[string][]domain.Attachment
	state      *domain.MailboxSyncState
	seenAll    [][]string
	deleted    []string
	moves      []moveCall
	threadSets []domain.ThreadChange
	flagCalls  [][]domain.FlagUpdate
}

type moveCall struct {
	from []uuid.UUID
	to   *uuid.UUID
}

func newMemStore() *memStore {
	return &memStore{
		log:        &callLog{},
		folders:    map[string]domain.Folder{},
		threadIDs:  map[string]uuid.UUID{},
		threadKeys: map[uuid.UUID]string{},
		messages:   map[string]domain.Message{},
		links:      map[string][]domain.MessageFolderLink{},
		attachs:    map[string][]domain.Attachment{},
	}
}

func (s *memStore) threadCount() int {
	return len(s.threadIDs)
}

func (s *memStore) keyOf(externalID string) string {
	return s.threadKeys[s.messages[externalID].ThreadID]
}

type memFolders struct {
	repository.FolderRepository
	store *memStore
}

func (f *memFolders) List(_ context.Context, _, _ uuid.UUID) ([]domain.Folder, error) {
	folders := make([]domain.Folder, 0, len(f.store.folders))

	for _, folder := range f.store.folders {
		folders = append(folders, folder)
	}

	slices.SortFunc(folders, func(a, b domain.Folder) int {
		if a.ExternalID < b.ExternalID {
			return -1
		}

		return 1
	})

	return folders, nil
}

func (f *memFolders) Upsert(_ context.Context, userID, mailboxID uuid.UUID, folders []domain.Folder) ([]domain.Folder, error) {
	f.store.log.add("folders.Upsert")

	saved := make([]domain.Folder, 0, len(folders))

	for _, folder := range folders {
		existing, ok := f.store.folders[folder.ExternalID]
		if !ok {
			existing = domain.Folder{ID: uuid.New(), UserID: userID, MailboxID: mailboxID, ExternalID: folder.ExternalID}
		}

		existing.Name = folder.Name
		existing.Role = folder.Role
		f.store.folders[folder.ExternalID] = existing
		saved = append(saved, existing)
	}

	return saved, nil
}

func (f *memFolders) SaveCursor(_ context.Context, _ uuid.UUID, folder domain.Folder) error {
	f.store.log.add("folders.SaveCursor")
	f.store.folders[folder.ExternalID] = folder

	return nil
}

type memStates struct {
	repository.SyncStateRepository
	store *memStore
}

func (s *memStates) Find(_ context.Context, _, _ uuid.UUID) (domain.MailboxSyncState, error) {
	if s.store.state == nil {
		return domain.MailboxSyncState{}, errs.ErrNotFound
	}

	return *s.store.state, nil
}

func (s *memStates) Save(_ context.Context, _ uuid.UUID, state domain.MailboxSyncState) error {
	s.store.log.add("states.Save")
	s.store.state = &state

	return nil
}

type memThreads struct {
	repository.ThreadRepository
	store *memStore

	listQuery   domain.ThreadQuery
	listResult  []domain.ThreadSummary
	findResult  domain.ThreadDetail
	threadMsgs  []domain.MessageWithLocations
	unreadCount []domain.UnreadCount
}

func (t *memThreads) Ensure(_ context.Context, _, _ uuid.UUID, key string) (uuid.UUID, error) {
	if id, ok := t.store.threadIDs[key]; ok {
		return id, nil
	}

	id := uuid.New()
	t.store.threadIDs[key] = id
	t.store.threadKeys[id] = key

	return id, nil
}

func (t *memThreads) KeyForMessageIDs(_ context.Context, _, _ uuid.UUID, ids []string) (string, error) {
	for _, message := range t.store.messages {
		if message.MessageIDHeader != nil && slices.Contains(ids, *message.MessageIDHeader) {
			return t.store.threadKeys[message.ThreadID], nil
		}

		if message.InReplyTo != nil && slices.Contains(ids, *message.InReplyTo) {
			return t.store.threadKeys[message.ThreadID], nil
		}
	}

	return "", nil
}

func (t *memThreads) KeyForSubject(_ context.Context, _, _ uuid.UUID, subject string, since time.Time) (string, error) {
	for _, message := range t.store.messages {
		if NormalizeSubject(message.Subject) == subject && !message.ReceivedAt.Before(since) {
			return t.store.threadKeys[message.ThreadID], nil
		}
	}

	return "", nil
}

func (t *memThreads) List(_ context.Context, query domain.ThreadQuery) ([]domain.ThreadSummary, error) {
	t.listQuery = query

	return t.listResult, nil
}

func (t *memThreads) Find(_ context.Context, _, _ uuid.UUID) (domain.ThreadDetail, error) {
	return t.findResult, nil
}

func (t *memThreads) Messages(_ context.Context, _, _ uuid.UUID) ([]domain.MessageWithLocations, error) {
	return t.threadMsgs, nil
}

func (t *memThreads) UnreadCounts(_ context.Context, _ uuid.UUID) ([]domain.UnreadCount, error) {
	return t.unreadCount, nil
}

type memMessages struct {
	repository.MessageRepository
	store *memStore

	found       domain.MessageWithLocations
	attachments []domain.Attachment
	saved       []domain.Attachment
}

func (m *memMessages) Upsert(_ context.Context, _, _ uuid.UUID, messages []domain.SyncedMessage) error {
	m.store.log.add("messages.Upsert")

	for _, synced := range messages {
		m.store.messages[synced.Message.ExternalID] = synced.Message
		m.store.links[synced.Message.ExternalID] = synced.Folders
		m.store.attachs[synced.Message.ExternalID] = synced.Attachments
	}

	return nil
}

func (m *memMessages) ListExternalIDs(_ context.Context, _, _ uuid.UUID) ([]string, error) {
	ids := make([]string, 0, len(m.store.messages))

	for id := range m.store.messages {
		ids = append(ids, id)
	}

	return ids, nil
}

func (m *memMessages) ApplyFlags(_ context.Context, _, _ uuid.UUID, updates []domain.FlagUpdate) error {
	m.store.log.add("messages.ApplyFlags")
	m.store.flagCalls = append(m.store.flagCalls, updates)

	for _, update := range updates {
		message, ok := m.store.messages[update.ExternalID]
		if !ok {
			continue
		}

		if update.IsRead != nil {
			message.IsRead = *update.IsRead
		}

		if update.IsStarred != nil {
			message.IsStarred = *update.IsStarred
		}

		m.store.messages[update.ExternalID] = message

		if update.Folders != nil {
			m.store.links[update.ExternalID] = update.Folders
		}
	}

	return nil
}

func (m *memMessages) DeleteByExternalIDs(_ context.Context, _, _ uuid.UUID, ids []string) error {
	m.store.log.add("messages.DeleteByExternalIDs")

	for _, id := range ids {
		delete(m.store.messages, id)
		m.store.deleted = append(m.store.deleted, id)
	}

	return nil
}

func (m *memMessages) DeleteExcept(_ context.Context, _, _ uuid.UUID, keep []string) error {
	m.store.log.add("messages.DeleteExcept")
	m.store.seenAll = append(m.store.seenAll, keep)

	for id := range m.store.messages {
		if !slices.Contains(keep, id) {
			delete(m.store.messages, id)
			m.store.deleted = append(m.store.deleted, id)
		}
	}

	return nil
}

func (m *memMessages) Find(_ context.Context, _, _ uuid.UUID) (domain.MessageWithLocations, error) {
	return m.found, nil
}

func (m *memMessages) Attachments(_ context.Context, _, _ uuid.UUID) ([]domain.Attachment, error) {
	return append(slices.Clone(m.attachments), m.saved...), nil
}

func (m *memMessages) SaveAttachments(_ context.Context, _, _ uuid.UUID, attachments []domain.Attachment) error {
	for _, attachment := range attachments {
		attachment.ID = uuid.New()
		m.saved = append(m.saved, attachment)
	}

	return nil
}

func (m *memMessages) FindAttachment(_ context.Context, _, _, id uuid.UUID) (domain.Attachment, error) {
	for _, attachment := range m.attachments {
		if attachment.ID == id {
			return attachment, nil
		}
	}

	return domain.Attachment{}, errs.ErrNotFound
}

func (m *memMessages) SetThreadFlags(_ context.Context, _, _ uuid.UUID, change domain.ThreadChange) error {
	m.store.log.add("messages.SetThreadFlags")
	m.store.threadSets = append(m.store.threadSets, change)

	return nil
}

func (m *memMessages) MoveThread(_ context.Context, _, _ uuid.UUID, from []uuid.UUID, to *uuid.UUID) error {
	m.store.log.add("messages.MoveThread")
	m.store.moves = append(m.store.moves, moveCall{from: from, to: to})

	return nil
}

type memMailboxes struct {
	repository.MailboxRepository
	log      *callLog
	mailbox  []domain.Mailbox
	results  []domain.SyncResult
	syncable []domain.Mailbox
}

func (m *memMailboxes) List(_ context.Context, _ uuid.UUID) ([]domain.Mailbox, error) {
	return m.mailbox, nil
}

func (m *memMailboxes) Find(_ context.Context, _, id uuid.UUID) (domain.Mailbox, error) {
	for _, mailbox := range m.mailbox {
		if mailbox.ID == id {
			return mailbox, nil
		}
	}

	return domain.Mailbox{}, errs.ErrNotFound
}

func (m *memMailboxes) SetSyncResult(_ context.Context, _, _ uuid.UUID, result domain.SyncResult) error {
	m.log.add("mailboxes.SetSyncResult")
	m.results = append(m.results, result)

	return nil
}

func (m *memMailboxes) ListSyncable(_ context.Context, since time.Time) ([]domain.Mailbox, error) {
	if !since.Equal(domain.TermsUpdatedAt) {
		return nil, errs.ErrInvalid
	}

	return m.syncable, nil
}

type mailFake struct {
	mail.MailProvider
	sync      func(ctx context.Context, request mail.SyncRequest, sink mail.SyncSink) (mail.SyncCursor, error)
	body      func(ctx context.Context) (mail.RemoteBody, error)
	modify    func(ctx context.Context, request mail.ModifyRequest) error
	download  func(ctx context.Context, externalID string) ([]byte, error)
	requests  []mail.SyncRequest
	modified  []mail.ModifyRequest
	deleted   [][]mail.MessageRef
	deleteErr error
}

func (p *mailFake) Sync(ctx context.Context, _ mail.Account, request mail.SyncRequest, sink mail.SyncSink) (mail.SyncCursor, error) {
	p.requests = append(p.requests, request)

	return p.sync(ctx, request, sink)
}

func (p *mailFake) Body(ctx context.Context, _ mail.Account, _ mail.MessageRef) (mail.RemoteBody, error) {
	return p.body(ctx)
}

func (p *mailFake) Modify(ctx context.Context, _ mail.Account, request mail.ModifyRequest) error {
	p.modified = append(p.modified, request)

	return p.modify(ctx, request)
}

func (p *mailFake) Delete(_ context.Context, _ mail.Account, messages []mail.MessageRef) error {
	p.deleted = append(p.deleted, messages)

	return p.deleteErr
}

func (p *mailFake) Attachment(ctx context.Context, _ mail.Account, _ mail.MessageRef, externalID string) ([]byte, error) {
	return p.download(ctx, externalID)
}

type mailOpenerFake struct {
	provider *mailFake
	openErr  error
}

func (o *mailOpenerFake) Open(_ context.Context, _ users.User, _ uuid.UUID) (OpenMailbox, error) {
	return OpenMailbox{Provider: o.provider, Mailbox: domain.Mailbox{Kind: domain.MailboxKindIMAP}}, o.openErr
}

func (o *mailOpenerFake) For(mailbox domain.Mailbox) (OpenMailbox, error) {
	return OpenMailbox{Mailbox: mailbox, Provider: o.provider}, o.openErr
}

type cooldownLimits struct {
	ratelimit.Store
	hits map[string]int
}

func (c *cooldownLimits) Hit(_ context.Context, scope ratelimit.Scope, key string, window time.Duration) (ratelimit.Hit, error) {
	if c.hits == nil {
		c.hits = map[string]int{}
	}

	c.hits[string(scope)+key]++

	return ratelimit.Hit{Hits: c.hits[string(scope)+key], RetryAfter: window}, nil
}

func (c *cooldownLimits) DeleteExpired(context.Context) error {
	return nil
}

type syncRecorder struct {
	metrics.Noop
	syncs     []syncRecord
	scheduled []SyncRunSummary
	provider  []providerRecord
}

type syncRecord struct {
	trigger metrics.SyncTrigger
	outcome metrics.SyncOutcome
}

type providerRecord struct {
	kind      metrics.ProviderKind
	operation metrics.ProviderOperation
	outcome   telemetry.CallOutcome
}

func (r *syncRecorder) SyncFinished(trigger metrics.SyncTrigger, outcome metrics.SyncOutcome) {
	r.syncs = append(r.syncs, syncRecord{trigger: trigger, outcome: outcome})
}

func (r *syncRecorder) ScheduledSyncFinished(mailboxes, failures int, _ time.Duration) {
	r.scheduled = append(r.scheduled, SyncRunSummary{Mailboxes: mailboxes, Failures: failures})
}

func (r *syncRecorder) MailProviderRequested(kind metrics.ProviderKind, operation metrics.ProviderOperation, outcome telemetry.CallOutcome) {
	r.provider = append(r.provider, providerRecord{kind: kind, operation: operation, outcome: outcome})
}

func newTestUser() users.User {
	return users.User{ID: uuid.New(), Email: "ada@example.com"}
}

func newTestMailbox(userID uuid.UUID) domain.Mailbox {
	return domain.Mailbox{ID: uuid.New(), UserID: userID, Kind: domain.MailboxKindIMAP, Email: "ada@example.com", Status: domain.MailboxStatusActive}
}

func ptrTo[T any](value T) *T {
	return &value
}

func requireNoError(t *testing.T, err error) {
	t.Helper()

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
