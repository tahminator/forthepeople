package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"
	"uuid"

	"github.com/tahminator/forthepeople/apps/cal/internal/calendar"
	"github.com/tahminator/forthepeople/apps/cal/internal/domain"
	"github.com/tahminator/forthepeople/apps/cal/internal/metrics"
	"github.com/tahminator/forthepeople/apps/cal/internal/repository"
	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/ratelimit"
	"github.com/tahminator/forthepeople/internal/users"
)

const (
	alreadySyncingRetry = 5 * time.Second
	syncAccountTimeout  = 3 * time.Minute
	syncSaveTimeout     = 5 * time.Second
	windowRollThreshold = 24 * time.Hour
)

type SyncOutcome string

const (
	SyncOutcomeSynced      SyncOutcome = "synced"
	SyncOutcomeThrottled   SyncOutcome = "throttled"
	SyncOutcomeNeedsReauth SyncOutcome = "needs_reauth"
	SyncOutcomeFailed      SyncOutcome = "failed"
)

type AccountSyncOutcome struct {
	AccountID  uuid.UUID
	Outcome    SyncOutcome
	RetryAfter time.Duration
}

type SyncSettings struct {
	Cooldown   time.Duration
	PastDays   int
	FutureDays int
}

type CalendarSyncListener interface {
	AccountSynced(ctx context.Context, userID, accountID uuid.UUID)
}

type NoopCalendarSyncListener struct{}

func (NoopCalendarSyncListener) AccountSynced(context.Context, uuid.UUID, uuid.UUID) {}

type SyncService struct {
	access    CalendarOpener
	accounts  repository.AccountRepository
	calendars repository.CalendarRepository
	events    repository.EventRepository
	limiter   *ratelimit.Limiter
	recorder  metrics.Recorder
	settings  SyncSettings
	now       func() time.Time
	listener  CalendarSyncListener
	mu        sync.Mutex
	running   map[uuid.UUID]struct{}
}

func NewSyncService(
	access CalendarOpener,
	accounts repository.AccountRepository,
	calendars repository.CalendarRepository,
	events repository.EventRepository,
	limiter *ratelimit.Limiter,
	recorder metrics.Recorder,
	settings SyncSettings,
	now func() time.Time,
	listener CalendarSyncListener,
) *SyncService {
	if now == nil {
		now = time.Now
	}

	if listener == nil {
		listener = NoopCalendarSyncListener{}
	}

	return &SyncService{
		access:    access,
		accounts:  accounts,
		calendars: calendars,
		events:    events,
		limiter:   limiter,
		recorder:  recorder,
		settings:  settings,
		now:       now,
		listener:  listener,
		running:   map[uuid.UUID]struct{}{},
	}
}

func (s *SyncService) SyncNow(ctx context.Context, user users.User, accountID *uuid.UUID) ([]AccountSyncOutcome, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	var (
		accounts []domain.Account
		err      error
	)

	if accountID != nil {
		var account domain.Account

		account, err = s.accounts.Find(ctx, user.ID, *accountID)
		accounts = []domain.Account{account}
	} else {
		accounts, err = s.accounts.List(ctx, user.ID)
	}

	if err != nil {
		return nil, err
	}

	results := make([]AccountSyncOutcome, 0, len(accounts))

	for _, account := range accounts {
		runCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), syncAccountTimeout)
		result := s.syncOne(runCtx, account, metrics.SyncTriggerManual, true)
		cancel()
		results = append(results, result)
	}

	return results, nil
}

func (s *SyncService) SyncAccount(ctx context.Context, user users.User, accountID uuid.UUID) error {
	account, err := s.accounts.Find(ctx, user.ID, accountID)
	if err != nil {
		return err
	}

	result := s.syncOne(ctx, account, metrics.SyncTriggerManual, false)
	if result.Outcome == SyncOutcomeFailed {
		return errs.ErrUnavailable
	}

	return nil
}

func (s *SyncService) SyncInBackground(userID, accountID uuid.UUID) {
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), syncAccountTimeout)
		defer cancel()

		account, err := s.accounts.Find(ctx, userID, accountID)
		if err != nil {
			slog.WarnContext(ctx, "load account for background sync", "account", accountID, "err", err)

			return
		}

		s.syncOne(ctx, account, metrics.SyncTriggerManual, false)
	}()
}

func (s *SyncService) syncOne(ctx context.Context, account domain.Account, trigger metrics.SyncTrigger, respectCooldown bool) AccountSyncOutcome {
	if account.Status == domain.AccountStatusNeedsReauth {
		s.recorder.SyncFinished(trigger, metrics.SyncNeedsReauth)

		return AccountSyncOutcome{AccountID: account.ID, Outcome: SyncOutcomeNeedsReauth}
	}

	if respectCooldown && s.settings.Cooldown > 0 && s.limiter != nil {
		decision, err := s.limiter.Allow(ctx, ratelimit.Limit{Scope: domain.RateLimitScopeSync, Max: 1, Window: s.settings.Cooldown}, account.ID.String())
		if err != nil {
			slog.WarnContext(ctx, "check sync cooldown", "account", account.ID, "err", err)
		} else if !decision.Allowed {
			s.recorder.SyncFinished(trigger, metrics.SyncThrottled)

			return AccountSyncOutcome{AccountID: account.ID, Outcome: SyncOutcomeThrottled, RetryAfter: decision.RetryAfter}
		}
	}

	if !s.tryLock(account.ID) {
		if trigger == metrics.SyncTriggerScheduled {
			s.recorder.SyncFinished(trigger, metrics.SyncSkipped)
		} else {
			s.recorder.SyncFinished(trigger, metrics.SyncThrottled)
		}

		return AccountSyncOutcome{AccountID: account.ID, Outcome: SyncOutcomeThrottled, RetryAfter: alreadySyncingRetry}
	}
	defer s.unlock(account.ID)

	err := s.runAccount(ctx, account)
	outcome := s.recordOutcome(ctx, account, trigger, err)

	if outcome.Outcome == SyncOutcomeSynced {
		s.listener.AccountSynced(ctx, account.UserID, account.ID)
	}

	return outcome
}

func (s *SyncService) runAccount(ctx context.Context, account domain.Account) error {
	open, err := s.access.For(account)
	if err != nil {
		return err
	}

	remoteCalendars, err := open.Provider.Calendars(ctx, open.Credentials)
	recordProviderCall(s.recorder, metrics.ProviderOperationCalendars, err)

	if err != nil {
		return err
	}

	calendars, err := s.calendars.Upsert(ctx, account.UserID, account.ID, remoteCalendars)
	if err != nil {
		return fmt.Errorf("upsert calendars: %w", err)
	}

	for _, cal := range calendars {
		if err := s.syncCalendar(ctx, open, cal); err != nil {
			return err
		}
	}

	return nil
}

func (s *SyncService) syncCalendar(ctx context.Context, open OpenAccount, cal domain.Calendar) error {
	now := s.now().UTC()
	windowStart := now.AddDate(0, 0, -s.settings.PastDays)
	windowEnd := now.AddDate(0, 0, s.settings.FutureDays)

	full := cal.SyncToken == nil || *cal.SyncToken == "" || cal.WindowStart == nil || cal.WindowStart.Before(windowStart.Add(-windowRollThreshold))

	if !full {
		err := s.runCalendarSync(ctx, open, cal, *cal.SyncToken, windowStart, windowEnd)
		if !errors.Is(err, calendar.ErrSyncExpired) {
			return err
		}

		if clearErr := s.calendars.ClearSyncToken(ctx, cal.UserID, cal.ID); clearErr != nil {
			return fmt.Errorf("clear expired sync token: %w", clearErr)
		}
	}

	return s.runCalendarSync(ctx, open, cal, "", windowStart, windowEnd)
}

func (s *SyncService) runCalendarSync(ctx context.Context, open OpenAccount, cal domain.Calendar, syncToken string, windowStart, windowEnd time.Time) error {
	full := syncToken == ""
	pageToken := ""
	var nextSyncToken string
	var keepIDs []string

	for {
		page, err := open.Provider.SyncEvents(ctx, open.Credentials, cal.ExternalID, calendar.SyncRequest{
			SyncToken:   syncToken,
			PageToken:   pageToken,
			WindowStart: windowStart,
			WindowEnd:   windowEnd,
		})
		recordProviderCall(s.recorder, metrics.ProviderOperationSync, err)

		if err != nil {
			return err
		}

		if len(page.Events) > 0 {
			if _, err := s.events.Upsert(ctx, cal.UserID, cal.AccountID, cal.ID, page.Events); err != nil {
				return fmt.Errorf("upsert events: %w", err)
			}

			if full {
				for _, ev := range page.Events {
					keepIDs = append(keepIDs, ev.ExternalID)
				}
			}
		}

		if len(page.Removed) > 0 {
			if err := s.events.DeleteExternal(ctx, cal.UserID, cal.ID, page.Removed); err != nil {
				return fmt.Errorf("delete removed events: %w", err)
			}
		}

		if page.NextSyncToken != "" {
			nextSyncToken = page.NextSyncToken
		}

		if page.NextPageToken == "" {
			break
		}

		pageToken = page.NextPageToken
	}

	if full {
		if err := s.events.DeleteOutside(ctx, cal.UserID, cal.ID, keepIDs, windowStart, windowEnd); err != nil {
			return fmt.Errorf("delete outside window: %w", err)
		}
	}

	var tokenPtr *string
	if nextSyncToken != "" {
		tokenPtr = &nextSyncToken
	} else if !full {
		tokenPtr = cal.SyncToken
	}

	savedWindowStart := windowStart
	savedWindowEnd := windowEnd

	if !full && cal.WindowStart != nil && cal.WindowEnd != nil {
		savedWindowStart = *cal.WindowStart
		savedWindowEnd = *cal.WindowEnd
	}

	return s.calendars.SaveSyncState(ctx, cal.UserID, cal.ID, domain.CalendarSyncState{
		SyncToken:   tokenPtr,
		WindowStart: savedWindowStart,
		WindowEnd:   savedWindowEnd,
		SyncedAt:    s.now().UTC(),
	})
}

func (s *SyncService) recordOutcome(ctx context.Context, account domain.Account, trigger metrics.SyncTrigger, err error) AccountSyncOutcome {
	saveCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), syncSaveTimeout)
	defer cancel()

	switch {
	case err == nil:
		now := s.now().UTC()
		if saveErr := s.accounts.SetSyncResult(saveCtx, account.UserID, account.ID, domain.AccountSyncResult{
			Status:   domain.AccountStatusActive,
			SyncedAt: &now,
		}); saveErr != nil {
			slog.WarnContext(ctx, "save sync success", "account", account.ID, "err", saveErr)
		}

		s.recorder.SyncFinished(trigger, metrics.SyncSuccess)

		return AccountSyncOutcome{AccountID: account.ID, Outcome: SyncOutcomeSynced}
	case isReauth(err):
		if saveErr := s.accounts.SetSyncResult(saveCtx, account.UserID, account.ID, domain.AccountSyncResult{
			Status:    domain.AccountStatusNeedsReauth,
			LastError: new(reauthMessage),
		}); saveErr != nil {
			slog.WarnContext(ctx, "save sync reauth", "account", account.ID, "err", saveErr)
		}

		s.recorder.SyncFinished(trigger, metrics.SyncNeedsReauth)

		return AccountSyncOutcome{AccountID: account.ID, Outcome: SyncOutcomeNeedsReauth}
	default:
		msg := failedMessage
		if errors.Is(err, calendar.ErrUnavailable) {
			msg = unavailableMessage
		}

		slog.WarnContext(ctx, "account sync failed", "account", account.ID, "err", err)

		if saveErr := s.accounts.SetSyncResult(saveCtx, account.UserID, account.ID, domain.AccountSyncResult{
			Status:    domain.AccountStatusError,
			LastError: new(msg),
		}); saveErr != nil {
			slog.WarnContext(ctx, "save sync error", "account", account.ID, "err", saveErr)
		}

		s.recorder.SyncFinished(trigger, metrics.SyncError)

		return AccountSyncOutcome{AccountID: account.ID, Outcome: SyncOutcomeFailed}
	}
}

func (s *SyncService) tryLock(id uuid.UUID) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, busy := s.running[id]; busy {
		return false
	}

	s.running[id] = struct{}{}

	return true
}

func (s *SyncService) unlock(id uuid.UUID) {
	s.mu.Lock()
	delete(s.running, id)
	s.mu.Unlock()
}
