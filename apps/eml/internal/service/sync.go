package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"sync"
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

const (
	alreadySyncingRetry = 5 * time.Second
	syncMailboxTimeout  = 3 * time.Minute
	syncSaveTimeout     = 5 * time.Second
)

type SyncOutcome string

const (
	SyncOutcomeSynced      SyncOutcome = "synced"
	SyncOutcomeThrottled   SyncOutcome = "throttled"
	SyncOutcomeNeedsReauth SyncOutcome = "needs_reauth"
	SyncOutcomeFailed      SyncOutcome = "failed"
)

type MailboxSyncResult struct {
	MailboxID  uuid.UUID
	Outcome    SyncOutcome
	RetryAfter time.Duration
}

type SyncSettings struct {
	Cooldown   time.Duration
	WindowDays int
	WindowMax  int
}

type SyncService struct {
	access    MailOpener
	mailboxes repository.MailboxRepository
	folders   repository.FolderRepository
	states    repository.SyncStateRepository
	threads   repository.ThreadRepository
	messages  repository.MessageRepository
	limiter   *ratelimit.Limiter
	recorder  metrics.Recorder
	settings  SyncSettings
	now       func() time.Time
	newMail   MailSyncListener
	mu        sync.Mutex
	running   map[uuid.UUID]struct{}
}

func NewSyncService(
	access MailOpener,
	mailboxes repository.MailboxRepository,
	folders repository.FolderRepository,
	states repository.SyncStateRepository,
	threads repository.ThreadRepository,
	messages repository.MessageRepository,
	limiter *ratelimit.Limiter,
	recorder metrics.Recorder,
	settings SyncSettings,
	now func() time.Time,
	newMail MailSyncListener,
) *SyncService {
	return &SyncService{
		access:    access,
		mailboxes: mailboxes,
		folders:   folders,
		states:    states,
		threads:   threads,
		messages:  messages,
		limiter:   limiter,
		recorder:  recorder,
		settings:  settings,
		now:       now,
		newMail:   newMail,
		running:   map[uuid.UUID]struct{}{},
	}
}

func (s *SyncService) SyncNow(ctx context.Context, user users.User, mailboxID *uuid.UUID) ([]MailboxSyncResult, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	var (
		mailboxes []domain.Mailbox
		err       error
	)

	if mailboxID != nil {
		var mailbox domain.Mailbox

		mailbox, err = s.mailboxes.Find(ctx, user.ID, *mailboxID)
		mailboxes = []domain.Mailbox{mailbox}
	} else {
		mailboxes, err = s.mailboxes.List(ctx, user.ID)
	}

	if err != nil {
		return nil, err
	}

	results := make([]MailboxSyncResult, 0, len(mailboxes))

	for _, mailbox := range mailboxes {
		runCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), syncMailboxTimeout)
		result := s.syncOne(runCtx, mailbox, metrics.SyncTriggerManual, true)
		cancel()

		results = append(results, result)
	}

	return results, nil
}

func (s *SyncService) SyncMailbox(ctx context.Context, user users.User, mailboxID uuid.UUID) error {
	mailbox, err := s.mailboxes.Find(ctx, user.ID, mailboxID)
	if err != nil {
		return err
	}

	_, err = s.run(ctx, mailbox, metrics.SyncTriggerManual)

	return err
}

func (s *SyncService) syncOne(ctx context.Context, mailbox domain.Mailbox, trigger metrics.SyncTrigger, throttle bool) MailboxSyncResult {
	result := MailboxSyncResult{MailboxID: mailbox.ID}

	if mailbox.Status == domain.MailboxStatusNeedsReauth {
		s.recorder.SyncFinished(trigger, metrics.SyncNeedsReauth)

		result.Outcome = SyncOutcomeNeedsReauth

		return result
	}

	if throttle {
		decision, err := s.limiter.Allow(ctx, s.limit(), mailbox.ID.String())
		if err != nil {
			slog.WarnContext(ctx, "check sync cooldown", "mailbox", mailbox.ID, "err", err)

			s.recorder.SyncFinished(trigger, metrics.SyncError)

			result.Outcome = SyncOutcomeFailed

			return result
		}

		if !decision.Allowed {
			s.recorder.SyncFinished(trigger, metrics.SyncThrottled)

			result.Outcome = SyncOutcomeThrottled
			result.RetryAfter = decision.RetryAfter

			return result
		}
	}

	outcome, err := s.run(ctx, mailbox, trigger)

	switch outcome {
	case metrics.SyncSuccess:
		result.Outcome = SyncOutcomeSynced
	case metrics.SyncSkipped, metrics.SyncThrottled:
		result.Outcome = SyncOutcomeThrottled
		result.RetryAfter = alreadySyncingRetry
	case metrics.SyncNeedsReauth:
		result.Outcome = SyncOutcomeNeedsReauth
	case metrics.SyncError:
		result.Outcome = SyncOutcomeFailed
	}

	if err != nil {
		slog.WarnContext(ctx, "mailbox sync failed", "mailbox", mailbox.ID, "trigger", trigger.String(), "err", err)
	}

	return result
}

func (s *SyncService) limit() ratelimit.Limit {
	return ratelimit.Limit{Scope: domain.RateLimitScopeSync, Max: 1, Window: s.settings.Cooldown}
}

func (s *SyncService) begin(id uuid.UUID) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, busy := s.running[id]; busy {
		return false
	}

	s.running[id] = struct{}{}

	return true
}

func (s *SyncService) end(id uuid.UUID) {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.running, id)
}

func (s *SyncService) run(ctx context.Context, mailbox domain.Mailbox, trigger metrics.SyncTrigger) (metrics.SyncOutcome, error) {
	if !s.begin(mailbox.ID) {
		s.recorder.SyncFinished(trigger, metrics.SyncSkipped)

		return metrics.SyncSkipped, nil
	}

	defer s.end(mailbox.ID)

	open, err := s.access.For(mailbox)
	if err == nil {
		err = s.sync(ctx, open)
	}

	outcome := s.finish(ctx, mailbox, err)

	s.recorder.SyncFinished(trigger, outcome)

	return outcome, err
}

func (s *SyncService) finish(ctx context.Context, mailbox domain.Mailbox, syncErr error) metrics.SyncOutcome {
	result := domain.SyncResult{Status: domain.MailboxStatusActive}
	outcome := metrics.SyncSuccess

	switch {
	case syncErr == nil:
		syncedAt := s.now().UTC()
		result.SyncedAt = &syncedAt
	case isReauth(syncErr):
		result.Status = domain.MailboxStatusNeedsReauth
		result.LastError = stringPtr(reauthMessage)
		outcome = metrics.SyncNeedsReauth
	case errors.Is(syncErr, mail.ErrUnavailable):
		result.Status = domain.MailboxStatusError
		result.LastError = stringPtr(unavailableMessage)
		outcome = metrics.SyncError
	default:
		result.Status = domain.MailboxStatusError
		result.LastError = stringPtr(failedMessage)
		outcome = metrics.SyncError
	}

	saveCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), syncSaveTimeout)
	defer cancel()

	if err := s.mailboxes.SetSyncResult(saveCtx, mailbox.UserID, mailbox.ID, result); err != nil {
		slog.WarnContext(saveCtx, "save mailbox sync result", "mailbox", mailbox.ID, "err", err)
	}

	return outcome
}

func (s *SyncService) sync(ctx context.Context, open OpenMailbox) error {
	userID, mailboxID := open.Mailbox.UserID, open.Mailbox.ID

	state, err := s.states.Find(ctx, userID, mailboxID)
	if err != nil && !errors.Is(err, errs.ErrNotFound) {
		return fmt.Errorf("load sync state: %w", err)
	}

	folders, err := s.folders.List(ctx, userID, mailboxID)
	if err != nil {
		return fmt.Errorf("load folders: %w", err)
	}

	now := s.now().UTC()
	since := now.AddDate(0, 0, -s.settings.WindowDays)

	request := mail.SyncRequest{
		Cursor: cursorOf(state, folders),
		Since:  since,
		Max:    s.settings.WindowMax,
		Full:   state.SyncedAt == nil,
	}

	if request.Full {
		known, err := s.knownExternalIDs(ctx, userID, mailboxID)
		if err != nil {
			return err
		}

		request.KnownExternalIDs = known
	}

	run := newSyncRun(s, userID, mailboxID, folders)

	cursor, err := s.provide(ctx, open, request, run)

	if errors.Is(err, mail.ErrHistoryExpired) && !request.Full {
		request.Full = true
		request.Cursor = mail.SyncCursor{}
		run = newSyncRun(s, userID, mailboxID, folders)

		cursor, err = s.provide(ctx, open, request, run)
	}

	if err != nil {
		return err
	}

	if request.Full {
		keep := keepIDs(run.seenIDs(), request.KnownExternalIDs)
		if err := s.messages.DeleteExcept(ctx, userID, mailboxID, keep); err != nil {
			return fmt.Errorf("delete messages gone from the server: %w", err)
		}
	}

	return s.saveCursors(ctx, userID, mailboxID, state, cursor, run, request, now)
}

func (s *SyncService) provide(ctx context.Context, open OpenMailbox, request mail.SyncRequest, run *syncRun) (mail.SyncCursor, error) {
	cursor, err := open.Provider.Sync(ctx, open.Account, request, run)

	recordProviderCall(s.recorder, open, metrics.ProviderOperationSync, err)

	return cursor, err
}

func (s *SyncService) saveCursors(
	ctx context.Context,
	userID, mailboxID uuid.UUID,
	state domain.MailboxSyncState,
	cursor mail.SyncCursor,
	run *syncRun,
	request mail.SyncRequest,
	now time.Time,
) error {
	for _, folderCursor := range cursor.Folders {
		folder, ok := run.folder(folderCursor.ExternalID)
		if !ok {
			continue
		}

		folder.UIDValidity = folderCursor.UIDValidity
		folder.LastUID = folderCursor.LastUID
		folder.HighestModSeq = folderCursor.HighestModSeq

		if err := s.folders.SaveCursor(ctx, userID, folder); err != nil {
			return fmt.Errorf("save folder cursor: %w", err)
		}
	}

	windowStarted := state.WindowStartedAt
	if request.Full || windowStarted == nil {
		windowStarted = &request.Since
	}

	saved := domain.MailboxSyncState{
		MailboxID:       mailboxID,
		HistoryID:       cursor.HistoryID,
		WindowStartedAt: windowStarted,
		SyncedAt:        &now,
	}

	if err := s.states.Save(ctx, userID, saved); err != nil {
		return fmt.Errorf("save sync state: %w", err)
	}

	s.newMail.MailboxSynced(ctx, userID, mailboxID)

	return nil
}

func cursorOf(state domain.MailboxSyncState, folders []domain.Folder) mail.SyncCursor {
	cursor := mail.SyncCursor{HistoryID: state.HistoryID}

	for _, folder := range folders {
		if folder.UIDValidity == nil && folder.LastUID == nil && folder.HighestModSeq == nil {
			continue
		}

		cursor.Folders = append(cursor.Folders, mail.FolderCursor{
			ExternalID:    folder.ExternalID,
			UIDValidity:   folder.UIDValidity,
			LastUID:       folder.LastUID,
			HighestModSeq: folder.HighestModSeq,
		})
	}

	return cursor
}

func (s *SyncService) knownExternalIDs(ctx context.Context, userID, mailboxID uuid.UUID) (map[string]struct{}, error) {
	existing, err := s.messages.ListExternalIDs(ctx, userID, mailboxID)
	if err != nil {
		return nil, fmt.Errorf("load synced message ids: %w", err)
	}

	if len(existing) == 0 {
		return nil, nil
	}

	known := make(map[string]struct{}, len(existing))
	for _, id := range existing {
		known[id] = struct{}{}
	}

	return known, nil
}

func keepIDs(seen []string, known map[string]struct{}) []string {
	if len(known) == 0 {
		return seen
	}

	out := slices.Clone(seen)

	for id := range known {
		if !slices.Contains(seen, id) {
			out = append(out, id)
		}
	}

	return out
}
