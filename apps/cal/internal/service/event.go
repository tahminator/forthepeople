package service

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"time"
	"uuid"

	"github.com/tahminator/forthepeople/apps/cal/internal/domain"
	"github.com/tahminator/forthepeople/apps/cal/internal/metrics"
	"github.com/tahminator/forthepeople/apps/cal/internal/repository"
	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/ratelimit"
	"github.com/tahminator/forthepeople/internal/users"
)

const (
	maxRangeSpan   = 92 * 24 * time.Hour
	searchPageSize = 50
	maxSearchQuery = 500
)

var eventWriteLimit = ratelimit.Limit{Scope: domain.RateLimitScopeEventWrite, Max: 200, Window: time.Hour}

type EventSearchRequest struct {
	AccountID *uuid.UUID
	Query     string
	Past      bool
	Location  *time.Location
	Cursor    string
}

type EventSearchPage struct {
	Items      []domain.Event
	NextCursor *string
}

type EventService struct {
	access    CalendarOpener
	accounts  repository.AccountRepository
	calendars repository.CalendarRepository
	events    repository.EventRepository
	syncer    AccountSyncStarter
	limiter   *ratelimit.Limiter
	recorder  metrics.Recorder
	now       func() time.Time
}

func NewEventService(
	access CalendarOpener,
	accounts repository.AccountRepository,
	calendars repository.CalendarRepository,
	events repository.EventRepository,
	syncer AccountSyncStarter,
	limiter *ratelimit.Limiter,
	recorder metrics.Recorder,
) *EventService {
	return &EventService{
		access:    access,
		accounts:  accounts,
		calendars: calendars,
		events:    events,
		syncer:    syncer,
		limiter:   limiter,
		recorder:  recorder,
		now:       time.Now,
	}
}

func (s *EventService) Range(ctx context.Context, user users.User, from, to time.Time, accountID, calendarID *uuid.UUID) ([]domain.Event, error) {
	if !to.After(from) {
		return nil, fmt.Errorf("%w: end must be after start", errs.ErrInvalid)
	}

	if to.Sub(from) > maxRangeSpan {
		return nil, fmt.Errorf("%w: range must be at most 92 days", errs.ErrInvalid)
	}

	stored, err := s.events.Range(ctx, user.ID, domain.EventQuery{
		From:          from,
		To:            to,
		AccountID:     accountID,
		CalendarID:    calendarID,
		IncludeHidden: calendarID != nil,
	})
	if err != nil {
		return nil, err
	}

	calendars, err := s.targetCalendars(ctx, user.ID, accountID, calendarID)
	if err != nil {
		return nil, err
	}

	if len(calendars) == 0 {
		return stored, nil
	}

	accounts, err := s.accountsByID(ctx, user.ID)
	if err != nil {
		return nil, err
	}

	seen := make(map[string]struct{}, len(stored))
	for _, ev := range stored {
		seen[ev.CalendarID.String()+"|"+ev.ExternalID] = struct{}{}
	}

	merged := slices.Clone(stored)

	for _, cal := range calendars {
		if !cal.Visible && calendarID == nil {
			continue
		}

		account, ok := accounts[cal.AccountID]
		if !ok || account.Status == domain.AccountStatusNeedsReauth {
			continue
		}

		gaps := uncoveredRanges(from, to, cal.WindowStart, cal.WindowEnd)
		if len(gaps) == 0 {
			continue
		}

		open, err := s.access.For(account)
		if err != nil {
			continue
		}

		for _, gap := range gaps {
			live, err := open.Provider.Events(ctx, open.Credentials, cal.ExternalID, gap.from, gap.to)
			recordProviderCall(s.recorder, metrics.ProviderOperationEvents, err)

			if err != nil {
				_ = providerFailure(ctx, s.accounts, open, err)
				slog.WarnContext(ctx, "live calendar read outside window", "calendar", cal.ID, "err", err)

				continue
			}

			for _, item := range live {
				if item.Status == domain.EventStatusCancelled {
					continue
				}

				key := cal.ID.String() + "|" + item.ExternalID
				if _, exists := seen[key]; exists {
					continue
				}

				seen[key] = struct{}{}
				merged = append(merged, domain.Event{
					UserID:     user.ID,
					AccountID:  cal.AccountID,
					CalendarID: cal.ID,
					EventData:  item,
				})
			}
		}
	}

	slices.SortFunc(merged, func(a, b domain.Event) int {
		if c := a.Start.Compare(b.Start); c != 0 {
			return c
		}

		if c := b.End.Compare(a.End); c != 0 {
			return c
		}

		return cmp.Compare(a.ExternalID, b.ExternalID)
	})

	return merged, nil
}

func (s *EventService) Find(ctx context.Context, user users.User, id uuid.UUID) (domain.Event, error) {
	return s.events.Find(ctx, user.ID, id)
}

func (s *EventService) Open(ctx context.Context, user users.User, calendarID uuid.UUID, externalID string) (domain.Event, error) {
	if strings.TrimSpace(externalID) == "" {
		return domain.Event{}, fmt.Errorf("%w: externalId is required", errs.ErrInvalid)
	}

	cal, err := s.calendars.Find(ctx, user.ID, calendarID)
	if err != nil {
		return domain.Event{}, err
	}

	open, err := s.access.Open(ctx, user, cal.AccountID)
	if err != nil {
		return domain.Event{}, err
	}

	data, err := open.Provider.Event(ctx, open.Credentials, cal.ExternalID, externalID)
	recordProviderCall(s.recorder, metrics.ProviderOperationEvent, err)

	if err != nil {
		return domain.Event{}, providerFailure(ctx, s.accounts, open, err)
	}

	stored, err := s.events.Upsert(ctx, user.ID, cal.AccountID, cal.ID, []domain.EventData{data})
	if err != nil {
		return domain.Event{}, err
	}

	if len(stored) == 0 {
		return domain.Event{}, errs.ErrNotFound
	}

	return stored[0], nil
}

func (s *EventService) Delete(ctx context.Context, user users.User, id uuid.UUID, scope domain.EditScope, notify bool) error {
	if scope == "" {
		scope = domain.EditScopeInstance
	}

	if !scope.Valid() {
		return fmt.Errorf("%w: scope must be instance or series", errs.ErrInvalid)
	}

	event, err := s.events.Find(ctx, user.ID, id)
	if err != nil {
		return err
	}

	cal, err := s.calendars.Find(ctx, user.ID, event.CalendarID)
	if err != nil {
		return err
	}

	if !cal.AccessRole.Writable() {
		return fmt.Errorf("%w: this calendar is read-only", errs.ErrNotAllowed)
	}

	if err := allowEventWrite(ctx, s.limiter, user.ID); err != nil {
		return err
	}

	open, err := s.access.Open(ctx, user, cal.AccountID)
	if err != nil {
		return err
	}

	targetExternalID := event.ExternalID
	if scope == domain.EditScopeSeries && event.RecurringEventID != nil {
		targetExternalID = *event.RecurringEventID
	}

	err = open.Provider.DeleteEvent(ctx, open.Credentials, cal.ExternalID, targetExternalID, notify)
	recordProviderCall(s.recorder, metrics.ProviderOperationDelete, err)
	recordEventWrite(s.recorder, metrics.EventWriteDelete, err)

	if err != nil {
		return providerFailure(ctx, s.accounts, open, err)
	}

	if scope == domain.EditScopeSeries && event.RecurringEventID != nil {
		err = s.events.DeleteExternal(ctx, user.ID, cal.ID, []string{*event.RecurringEventID})
	} else {
		err = s.events.Delete(ctx, user.ID, event.ID)
	}

	if err != nil && !errors.Is(err, errs.ErrNotFound) {
		return err
	}

	if s.syncer != nil {
		s.syncer.SyncInBackground(user.ID, cal.AccountID)
	}

	return nil
}

func (s *EventService) Respond(ctx context.Context, user users.User, id uuid.UUID, status domain.AttendeeStatus, comment string) (domain.Event, error) {
	if status != domain.AttendeeStatusAccepted && status != domain.AttendeeStatusTentative && status != domain.AttendeeStatusDeclined {
		return domain.Event{}, fmt.Errorf("%w: status must be accepted, tentative or declined", errs.ErrInvalid)
	}

	event, err := s.events.Find(ctx, user.ID, id)
	if err != nil {
		return domain.Event{}, err
	}

	cal, err := s.calendars.Find(ctx, user.ID, event.CalendarID)
	if err != nil {
		return domain.Event{}, err
	}

	if !cal.AccessRole.Writable() {
		return domain.Event{}, fmt.Errorf("%w: this calendar is read-only", errs.ErrNotAllowed)
	}

	if err := allowEventWrite(ctx, s.limiter, user.ID); err != nil {
		return domain.Event{}, err
	}

	open, err := s.access.Open(ctx, user, cal.AccountID)
	if err != nil {
		return domain.Event{}, err
	}

	updated, err := open.Provider.Respond(ctx, open.Credentials, cal.ExternalID, event.ExternalID, status, comment)
	recordProviderCall(s.recorder, metrics.ProviderOperationRespond, err)
	recordEventWrite(s.recorder, metrics.EventWriteRespond, err)

	if err != nil {
		return domain.Event{}, providerFailure(ctx, s.accounts, open, err)
	}

	stored, err := s.events.Upsert(ctx, user.ID, cal.AccountID, cal.ID, []domain.EventData{updated})
	if err != nil {
		return domain.Event{}, err
	}

	if s.syncer != nil {
		s.syncer.SyncInBackground(user.ID, cal.AccountID)
	}

	if len(stored) == 0 {
		return domain.Event{}, errs.ErrNotFound
	}

	return stored[0], nil
}

func (s *EventService) Search(ctx context.Context, user users.User, req EventSearchRequest) (EventSearchPage, error) {
	if len([]rune(req.Query)) > maxSearchQuery {
		return EventSearchPage{}, fmt.Errorf("%w: search query is too long", errs.ErrInvalid)
	}

	cursor, err := domain.ParseEventCursor(req.Cursor)
	if err != nil {
		return EventSearchPage{}, err
	}

	now := s.now().UTC()
	loc := req.Location
	if loc == nil {
		loc = time.UTC
	}

	parsed := ParseEventSearchAt(req.Query, loc)

	items, err := s.events.Search(ctx, user.ID, domain.EventSearchQuery{
		Search:    parsed,
		AccountID: req.AccountID,
		Past:      req.Past,
		Now:       now,
		Cursor:    cursor,
		Limit:     searchPageSize + 1,
	})
	if err != nil {
		return EventSearchPage{}, err
	}

	var nextCursor *string
	if len(items) > searchPageSize {
		items = items[:searchPageSize]
		last := items[len(items)-1]
		encoded := domain.EventCursor{Start: last.Start, ID: last.ID}.Encode()
		nextCursor = &encoded
	}

	return EventSearchPage{Items: items, NextCursor: nextCursor}, nil
}

func (s *EventService) targetCalendars(ctx context.Context, userID uuid.UUID, accountID, calendarID *uuid.UUID) ([]domain.Calendar, error) {
	if calendarID != nil {
		cal, err := s.calendars.Find(ctx, userID, *calendarID)
		if err != nil {
			return nil, err
		}

		if accountID != nil && cal.AccountID != *accountID {
			return nil, nil
		}

		return []domain.Calendar{cal}, nil
	}

	if accountID != nil {
		return s.calendars.ListForAccount(ctx, userID, *accountID)
	}

	return s.calendars.List(ctx, userID)
}

func (s *EventService) accountsByID(ctx context.Context, userID uuid.UUID) (map[uuid.UUID]domain.Account, error) {
	list, err := s.accounts.List(ctx, userID)
	if err != nil {
		return nil, err
	}

	byID := make(map[uuid.UUID]domain.Account, len(list))
	for _, account := range list {
		byID[account.ID] = account
	}

	return byID, nil
}

type timeGap struct {
	from time.Time
	to   time.Time
}

func uncoveredRanges(from, to time.Time, windowStart, windowEnd *time.Time) []timeGap {
	if windowStart == nil || windowEnd == nil {
		return []timeGap{{from: from, to: to}}
	}

	var gaps []timeGap

	if from.Before(*windowStart) {
		end := to
		if windowStart.Before(end) {
			end = *windowStart
		}

		gaps = append(gaps, timeGap{from: from, to: end})
	}

	if to.After(*windowEnd) {
		start := from
		if windowEnd.After(start) {
			start = *windowEnd
		}

		if to.After(start) {
			gaps = append(gaps, timeGap{from: start, to: to})
		}
	}

	return gaps
}

func allowEventWrite(ctx context.Context, limiter *ratelimit.Limiter, userID uuid.UUID) error {
	if limiter == nil {
		return nil
	}

	decision, err := limiter.Allow(ctx, eventWriteLimit, userID.String())
	if err != nil {
		return fmt.Errorf("check event write rate limit: %w", err)
	}

	if !decision.Allowed {
		return &errs.ThrottledError{RetryAfter: decision.RetryAfter}
	}

	return nil
}

func recordEventWrite(recorder metrics.Recorder, op metrics.EventWriteOperation, err error) {
	outcome := metrics.EventWriteOutcomeSuccess
	if err != nil {
		outcome = metrics.EventWriteOutcomeError
	}

	recorder.EventWritten(op, outcome)
}
