package service

import (
	"context"
	"fmt"
	netmail "net/mail"
	"strings"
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
	draftPageSize = 50
	maxGuests     = 100
)

const DefaultDeclineMessage = "Declined because I am out of office"

type EventDraftStart struct {
	Mode       domain.EventDraftMode
	CalendarID *uuid.UUID
	EventID    *uuid.UUID
	Scope      domain.EditScope
	Start      *time.Time
	End        *time.Time
	AllDay     bool
	TimeZone   string
	EventType  string
}

type EventDraftPage struct {
	Items      []domain.EventDraft
	NextCursor *string
}

type DraftDependencies struct {
	Access    CalendarOpener
	Accounts  repository.AccountRepository
	Calendars repository.CalendarRepository
	Events    repository.EventRepository
	Drafts    repository.EventDraftRepository
	Syncer    AccountSyncStarter
	Limiter   *ratelimit.Limiter
	Recorder  metrics.Recorder
	Now       func() time.Time
}

type DraftService struct {
	access    CalendarOpener
	accounts  repository.AccountRepository
	calendars repository.CalendarRepository
	events    repository.EventRepository
	drafts    repository.EventDraftRepository
	syncer    AccountSyncStarter
	limiter   *ratelimit.Limiter
	recorder  metrics.Recorder
	now       func() time.Time
}

func NewDraftService(deps DraftDependencies) *DraftService {
	now := deps.Now
	if now == nil {
		now = time.Now
	}

	return &DraftService{
		access:    deps.Access,
		accounts:  deps.Accounts,
		calendars: deps.Calendars,
		events:    deps.Events,
		drafts:    deps.Drafts,
		syncer:    deps.Syncer,
		limiter:   deps.Limiter,
		recorder:  deps.Recorder,
		now:       now,
	}
}

func (s *DraftService) List(ctx context.Context, user users.User, cursor string) (EventDraftPage, error) {
	after, err := domain.ParseEventDraftCursor(cursor)
	if err != nil {
		return EventDraftPage{}, err
	}

	items, err := s.drafts.List(ctx, user.ID, after, draftPageSize+1)
	if err != nil {
		return EventDraftPage{}, err
	}

	var nextCursor *string
	if len(items) > draftPageSize {
		items = items[:draftPageSize]
		last := items[len(items)-1]
		encoded := domain.EventDraftCursor{UpdatedAt: last.UpdatedAt, ID: last.ID}.Encode()
		nextCursor = &encoded
	}

	return EventDraftPage{Items: items, NextCursor: nextCursor}, nil
}

func (s *DraftService) Find(ctx context.Context, user users.User, id uuid.UUID) (domain.EventDraft, error) {
	return s.drafts.Find(ctx, user.ID, id)
}

func (s *DraftService) Create(ctx context.Context, user users.User, input EventDraftStart) (domain.EventDraft, error) {
	if input.EventID != nil || input.Mode == domain.EventDraftModeEdit {
		if input.EventID == nil {
			return domain.EventDraft{}, fmt.Errorf("%w: eventId is required for edit drafts", errs.ErrInvalid)
		}

		return s.createEdit(ctx, user, *input.EventID, input.Scope)
	}

	return s.createNew(ctx, user, input)
}

func (s *DraftService) createNew(ctx context.Context, user users.User, input EventDraftStart) (domain.EventDraft, error) {
	eventType := input.EventType
	if eventType == "" {
		eventType = domain.EventTypeDefault
	}

	if eventType != domain.EventTypeDefault && eventType != domain.EventTypeOutOfOffice {
		return domain.EventDraft{}, fmt.Errorf("%w: eventType must be default or outOfOffice", errs.ErrInvalid)
	}

	cal, err := s.resolveNewCalendar(ctx, user.ID, input.CalendarID)
	if err != nil {
		return domain.EventDraft{}, err
	}

	zone := strings.TrimSpace(input.TimeZone)
	if zone == "" && cal != nil && cal.TimeZone != "" {
		zone = cal.TimeZone
	}

	if zone == "" {
		zone = "UTC"
	}

	if _, err := time.LoadLocation(zone); err != nil {
		return domain.EventDraft{}, fmt.Errorf("%w: unknown time zone", errs.ErrInvalid)
	}

	start := nextHalfHour(s.now().UTC())
	if input.Start != nil {
		start = input.Start.UTC()
	}

	end := start.Add(time.Hour)
	if input.AllDay && input.End == nil {
		end = start.AddDate(0, 0, 1)
	} else if input.End != nil {
		end = input.End.UTC()
	}

	if !end.After(start) {
		return domain.EventDraft{}, fmt.Errorf("%w: end must be after start", errs.ErrInvalid)
	}

	var calendarID *uuid.UUID
	if cal != nil {
		calendarID = &cal.ID
	}

	fields := domain.EventFields{
		Start:                   start,
		End:                     end,
		AllDay:                  input.AllDay,
		TimeZone:                zone,
		Guests:                  []domain.Guest{},
		GuestsCanSeeOtherGuests: true,
		EventType:               eventType,
	}

	if fields.IsOutOfOffice() {
		fields.OutOfOffice = domain.OutOfOffice{DeclineMode: domain.DeclineModeAll, DeclineMessage: DefaultDeclineMessage}
	}

	return s.drafts.Create(ctx, user.ID, domain.EventDraft{
		CalendarID:  calendarID,
		Mode:        domain.EventDraftModeNew,
		Scope:       domain.EditScopeInstance,
		SendUpdates: true,
		Fields:      fields,
	})
}

func (s *DraftService) createEdit(ctx context.Context, user users.User, eventID uuid.UUID, scope domain.EditScope) (domain.EventDraft, error) {
	if scope == "" {
		scope = domain.EditScopeInstance
	}

	if !scope.Valid() {
		return domain.EventDraft{}, fmt.Errorf("%w: scope must be instance or series", errs.ErrInvalid)
	}

	event, err := s.events.Find(ctx, user.ID, eventID)
	if err != nil {
		return domain.EventDraft{}, err
	}

	cal, err := s.calendars.Find(ctx, user.ID, event.CalendarID)
	if err != nil {
		return domain.EventDraft{}, err
	}

	if !cal.AccessRole.Writable() {
		return domain.EventDraft{}, fmt.Errorf("%w: this calendar is read-only", errs.ErrNotAllowed)
	}

	data := event.EventData

	liveID := ""

	switch {
	case scope == domain.EditScopeSeries && event.RecurringEventID != nil:
		liveID = *event.RecurringEventID
	case event.IsOutOfOffice() && !event.OutOfOffice.DeclineMode.Valid():
		liveID = event.ExternalID
	}

	if liveID != "" {
		open, err := s.access.Open(ctx, user, cal.AccountID)
		if err != nil {
			return domain.EventDraft{}, err
		}

		master, err := open.Provider.Event(ctx, open.Credentials, cal.ExternalID, liveID)
		recordProviderCall(s.recorder, metrics.ProviderOperationEvent, err)

		if err != nil {
			return domain.EventDraft{}, providerFailure(ctx, s.accounts, open, err)
		}

		data = master
	}

	zone := data.TimeZone
	if zone == "" {
		zone = cal.TimeZone
	}

	if zone == "" {
		zone = "UTC"
	}

	return s.drafts.Create(ctx, user.ID, domain.EventDraft{
		CalendarID:  &cal.ID,
		EventID:     &event.ID,
		Mode:        domain.EventDraftModeEdit,
		Scope:       scope,
		SendUpdates: true,
		Fields: domain.EventFields{
			Summary:                 data.Summary,
			Description:             data.Description,
			Location:                data.Location,
			Start:                   data.Start,
			End:                     data.End,
			AllDay:                  data.AllDay,
			TimeZone:                zone,
			RecurrenceRule:          data.RecurrenceRule,
			Guests:                  guestsFromAttendees(data.Attendees),
			GuestsCanSeeOtherGuests: data.GuestsCanSeeOtherGuests,
			AddConference:           data.ConferenceURL != "",
			EventType:               event.EventType,
			OutOfOffice:             data.OutOfOffice,
		},
	})
}

func (s *DraftService) Update(ctx context.Context, user users.User, id uuid.UUID, version int, update domain.EventDraftUpdate) (domain.EventDraft, error) {
	if !update.Scope.Valid() {
		return domain.EventDraft{}, fmt.Errorf("%w: scope must be instance or series", errs.ErrInvalid)
	}

	fields, err := validateEventFields(update.Fields)
	if err != nil {
		return domain.EventDraft{}, err
	}

	update.Fields = fields

	return s.drafts.Update(ctx, user.ID, id, version, update)
}

func (s *DraftService) Delete(ctx context.Context, user users.User, id uuid.UUID) error {
	return s.drafts.Delete(ctx, user.ID, id)
}

func (s *DraftService) Save(ctx context.Context, user users.User, id uuid.UUID) (domain.Event, error) {
	draft, err := s.drafts.Find(ctx, user.ID, id)
	if err != nil {
		return domain.Event{}, err
	}

	if draft.CalendarID == nil {
		return domain.Event{}, fmt.Errorf("%w: choose a calendar before saving", errs.ErrInvalid)
	}

	fields, err := validateEventFields(draft.Fields)
	if err != nil {
		return domain.Event{}, err
	}

	cal, err := s.calendars.Find(ctx, user.ID, *draft.CalendarID)
	if err != nil {
		return domain.Event{}, err
	}

	if !cal.AccessRole.Writable() {
		return domain.Event{}, fmt.Errorf("%w: this calendar is read-only", errs.ErrNotAllowed)
	}

	if fields.IsOutOfOffice() {
		if err := s.allowOutOfOffice(ctx, user.ID, cal); err != nil {
			return domain.Event{}, err
		}

		fields.Guests = []domain.Guest{}
		fields.AddConference = false
		fields.Location = ""
	}

	if err := allowEventWrite(ctx, s.limiter, user.ID); err != nil {
		return domain.Event{}, err
	}

	open, err := s.access.Open(ctx, user, cal.AccountID)
	if err != nil {
		return domain.Event{}, err
	}

	write := calendar.EventWrite{Fields: fields, SendUpdates: draft.SendUpdates}

	var saved domain.EventData

	if draft.Mode == domain.EventDraftModeEdit && draft.EventID != nil {
		existing, err := s.events.Find(ctx, user.ID, *draft.EventID)
		if err != nil {
			return domain.Event{}, err
		}

		targetExternalID := existing.ExternalID
		if draft.Scope == domain.EditScopeSeries && existing.RecurringEventID != nil {
			targetExternalID = *existing.RecurringEventID
		}

		saved, err = open.Provider.UpdateEvent(ctx, open.Credentials, cal.ExternalID, targetExternalID, write)
		recordProviderCall(s.recorder, metrics.ProviderOperationUpdate, err)
		recordEventWrite(s.recorder, metrics.EventWriteUpdate, err)

		if err != nil {
			return domain.Event{}, providerFailure(ctx, s.accounts, open, err)
		}
	} else {
		saved, err = open.Provider.CreateEvent(ctx, open.Credentials, cal.ExternalID, write)
		recordProviderCall(s.recorder, metrics.ProviderOperationCreate, err)
		recordEventWrite(s.recorder, metrics.EventWriteCreate, err)

		if err != nil {
			return domain.Event{}, providerFailure(ctx, s.accounts, open, err)
		}
	}

	stored, err := s.events.Upsert(ctx, user.ID, cal.AccountID, cal.ID, []domain.EventData{saved})
	if err != nil {
		return domain.Event{}, err
	}

	_ = s.drafts.Delete(ctx, user.ID, draft.ID)

	if s.syncer != nil {
		s.syncer.SyncInBackground(user.ID, cal.AccountID)
	}

	if len(stored) == 0 {
		return domain.Event{}, errs.ErrNotFound
	}

	return stored[0], nil
}

func (s *DraftService) allowOutOfOffice(ctx context.Context, userID uuid.UUID, cal domain.Calendar) error {
	if !cal.IsPrimary || cal.AccessRole != domain.CalendarAccessOwner {
		return fmt.Errorf("%w: out of office can only be set on your own primary calendar", errs.ErrInvalid)
	}

	account, err := s.accounts.Find(ctx, userID, cal.AccountID)
	if err != nil {
		return err
	}

	if account.GoogleHostedDomain == nil {
		return fmt.Errorf("%w: Google only offers out of office on Workspace accounts", errs.ErrInvalid)
	}

	return nil
}

func (s *DraftService) resolveNewCalendar(ctx context.Context, userID uuid.UUID, requested *uuid.UUID) (*domain.Calendar, error) {
	if requested != nil {
		cal, err := s.calendars.Find(ctx, userID, *requested)
		if err != nil {
			return nil, err
		}

		if !cal.AccessRole.Writable() {
			return nil, fmt.Errorf("%w: this calendar is read-only", errs.ErrNotAllowed)
		}

		return &cal, nil
	}

	accounts, err := s.accounts.List(ctx, userID)
	if err != nil {
		return nil, err
	}

	var defaultAccountID uuid.UUID
	for _, account := range accounts {
		if account.IsDefault {
			defaultAccountID = account.ID
			break
		}
	}

	calendars, err := s.calendars.List(ctx, userID)
	if err != nil {
		return nil, err
	}

	var fallback *domain.Calendar

	for i := range calendars {
		cal := &calendars[i]
		if !cal.AccessRole.Writable() {
			continue
		}

		if cal.AccountID == defaultAccountID && cal.IsPrimary {
			return cal, nil
		}

		if fallback == nil {
			fallback = cal
		}
	}

	return fallback, nil
}

func validateEventFields(fields domain.EventFields) (domain.EventFields, error) {
	if !fields.End.After(fields.Start) {
		return domain.EventFields{}, fmt.Errorf("%w: end must be after start", errs.ErrInvalid)
	}

	zone := strings.TrimSpace(fields.TimeZone)
	if zone == "" {
		zone = "UTC"
	}

	if _, err := time.LoadLocation(zone); err != nil {
		return domain.EventFields{}, fmt.Errorf("%w: unknown time zone", errs.ErrInvalid)
	}

	fields.TimeZone = zone

	if fields.OutOfOffice.DeclineMode != "" && !fields.OutOfOffice.DeclineMode.Valid() {
		return domain.EventFields{}, fmt.Errorf("%w: unknown decline mode", errs.ErrInvalid)
	}

	fields.OutOfOffice.DeclineMessage = strings.TrimSpace(fields.OutOfOffice.DeclineMessage)

	if len(fields.Guests) > maxGuests {
		return domain.EventFields{}, fmt.Errorf("%w: at most %d guests are allowed", errs.ErrInvalid, maxGuests)
	}

	guests := make([]domain.Guest, 0, len(fields.Guests))
	for _, guest := range fields.Guests {
		parsed, err := netmail.ParseAddress(strings.TrimSpace(guest.Email))
		if err != nil || parsed.Address == "" {
			return domain.EventFields{}, fmt.Errorf("%w: invalid guest email address", errs.ErrInvalid)
		}

		name := strings.TrimSpace(guest.Name)
		if name == "" && parsed.Name != "" {
			name = parsed.Name
		}

		guests = append(guests, domain.Guest{Name: name, Email: parsed.Address, Optional: guest.Optional})
	}

	fields.Guests = guests

	return fields, nil
}

func guestsFromAttendees(attendees []domain.Attendee) []domain.Guest {
	guests := make([]domain.Guest, 0, len(attendees))

	for _, attendee := range attendees {
		if attendee.Email == "" {
			continue
		}

		guests = append(guests, domain.Guest{
			Name:     attendee.Name,
			Email:    attendee.Email,
			Optional: attendee.Optional,
		})
	}

	return guests
}

func nextHalfHour(now time.Time) time.Time {
	truncated := now.UTC().Truncate(30 * time.Minute)
	if !truncated.After(now) {
		return truncated.Add(30 * time.Minute)
	}

	return truncated
}
