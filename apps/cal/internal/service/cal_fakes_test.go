package service

import (
	"context"
	"strings"
	"time"
	"uuid"

	"github.com/tahminator/forthepeople/apps/cal/internal/calendar"
	"github.com/tahminator/forthepeople/apps/cal/internal/domain"
	"github.com/tahminator/forthepeople/apps/cal/internal/repository"
	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/secret"
)

type fakeSealer struct{}

func (fakeSealer) EncryptBound(plaintext, context string) string {
	return context + "|" + plaintext
}

func (fakeSealer) DecryptBound(encoded, context string) (string, error) {
	prefix := context + "|"
	if !strings.HasPrefix(encoded, prefix) {
		return "", errs.ErrInvalid
	}

	return strings.TrimPrefix(encoded, prefix), nil
}

type fakeAuthorizer struct {
	authCodeURL    func(state, nonce, verifier, loginHint string) string
	exchange       func(ctx context.Context, code, verifier, nonce string) (calendar.GoogleGrant, error)
	revoke         func(ctx context.Context, refreshToken secret.String) error
	requiredScopes []string
}

func (f fakeAuthorizer) AuthCodeURL(state, nonce, verifier, loginHint string) string {
	if f.authCodeURL != nil {
		return f.authCodeURL(state, nonce, verifier, loginHint)
	}

	return "https://accounts.google.com/auth?state=" + state
}

func (f fakeAuthorizer) Exchange(ctx context.Context, code, verifier, nonce string) (calendar.GoogleGrant, error) {
	return f.exchange(ctx, code, verifier, nonce)
}

func (f fakeAuthorizer) Revoke(ctx context.Context, refreshToken secret.String) error {
	if f.revoke != nil {
		return f.revoke(ctx, refreshToken)
	}

	return nil
}

func (f fakeAuthorizer) RequiredScopes() []string {
	if len(f.requiredScopes) > 0 {
		return f.requiredScopes
	}

	return []string{"https://www.googleapis.com/auth/calendar.events"}
}

type fakeCalendarProvider struct {
	verify        func(ctx context.Context, credentials calendar.Credentials) (calendar.Identity, error)
	calendars     func(ctx context.Context, credentials calendar.Credentials) ([]domain.CalendarUpsert, error)
	syncEvents    func(ctx context.Context, credentials calendar.Credentials, calendarID string, request calendar.SyncRequest) (calendar.SyncPage, error)
	events        func(ctx context.Context, credentials calendar.Credentials, calendarID string, from, to time.Time) ([]domain.EventData, error)
	findByICalUID func(ctx context.Context, credentials calendar.Credentials, calendarID, icalUID string) ([]domain.EventData, error)
	event         func(ctx context.Context, credentials calendar.Credentials, calendarID, eventID string) (domain.EventData, error)
	createEvent   func(ctx context.Context, credentials calendar.Credentials, calendarID string, write calendar.EventWrite) (domain.EventData, error)
	updateEvent   func(ctx context.Context, credentials calendar.Credentials, calendarID, eventID string, write calendar.EventWrite) (domain.EventData, error)
	deleteEvent   func(ctx context.Context, credentials calendar.Credentials, calendarID, eventID string, sendUpdates bool) error
	respond       func(ctx context.Context, credentials calendar.Credentials, calendarID, eventID string, status domain.AttendeeStatus, comment string) (domain.EventData, error)
}

func (f *fakeCalendarProvider) Verify(ctx context.Context, credentials calendar.Credentials) (calendar.Identity, error) {
	if f.verify != nil {
		return f.verify(ctx, credentials)
	}

	return calendar.Identity{Email: credentials.Email}, nil
}

func (f *fakeCalendarProvider) Calendars(ctx context.Context, credentials calendar.Credentials) ([]domain.CalendarUpsert, error) {
	return f.calendars(ctx, credentials)
}

func (f *fakeCalendarProvider) SyncEvents(ctx context.Context, credentials calendar.Credentials, calendarID string, request calendar.SyncRequest) (calendar.SyncPage, error) {
	return f.syncEvents(ctx, credentials, calendarID, request)
}

func (f *fakeCalendarProvider) Events(ctx context.Context, credentials calendar.Credentials, calendarID string, from, to time.Time) ([]domain.EventData, error) {
	if f.events != nil {
		return f.events(ctx, credentials, calendarID, from, to)
	}

	return nil, nil
}

func (f *fakeCalendarProvider) FindByICalUID(ctx context.Context, credentials calendar.Credentials, calendarID, icalUID string) ([]domain.EventData, error) {
	if f.findByICalUID != nil {
		return f.findByICalUID(ctx, credentials, calendarID, icalUID)
	}

	return nil, nil
}

func (f *fakeCalendarProvider) Event(ctx context.Context, credentials calendar.Credentials, calendarID, eventID string) (domain.EventData, error) {
	return f.event(ctx, credentials, calendarID, eventID)
}

func (f *fakeCalendarProvider) CreateEvent(ctx context.Context, credentials calendar.Credentials, calendarID string, write calendar.EventWrite) (domain.EventData, error) {
	return f.createEvent(ctx, credentials, calendarID, write)
}

func (f *fakeCalendarProvider) UpdateEvent(ctx context.Context, credentials calendar.Credentials, calendarID, eventID string, write calendar.EventWrite) (domain.EventData, error) {
	return f.updateEvent(ctx, credentials, calendarID, eventID, write)
}

func (f *fakeCalendarProvider) DeleteEvent(ctx context.Context, credentials calendar.Credentials, calendarID, eventID string, sendUpdates bool) error {
	return f.deleteEvent(ctx, credentials, calendarID, eventID, sendUpdates)
}

func (f *fakeCalendarProvider) Respond(ctx context.Context, credentials calendar.Credentials, calendarID, eventID string, status domain.AttendeeStatus, comment string) (domain.EventData, error) {
	return f.respond(ctx, credentials, calendarID, eventID, status, comment)
}

type fakeAccounts struct {
	repository.AccountRepository
	list         func(ctx context.Context, userID uuid.UUID) ([]domain.Account, error)
	find         func(ctx context.Context, userID, id uuid.UUID) (domain.Account, error)
	findByEmail  func(ctx context.Context, userID uuid.UUID, email string) (domain.Account, error)
	create       func(ctx context.Context, userID uuid.UUID, account domain.NewAccount, limit int) (domain.Account, error)
	update       func(ctx context.Context, userID, id uuid.UUID, update domain.AccountUpdate) (domain.Account, error)
	reconnect    func(ctx context.Context, userID, id uuid.UUID, credentials domain.AccountCredentials) (domain.Account, error)
	remove       func(ctx context.Context, userID, id uuid.UUID) error
	setSyncState func(ctx context.Context, userID, id uuid.UUID, result domain.AccountSyncResult) error
}

func (f *fakeAccounts) List(ctx context.Context, userID uuid.UUID) ([]domain.Account, error) {
	if f.list != nil {
		return f.list(ctx, userID)
	}

	return nil, nil
}

func (f *fakeAccounts) Find(ctx context.Context, userID, id uuid.UUID) (domain.Account, error) {
	return f.find(ctx, userID, id)
}

func (f *fakeAccounts) FindByEmail(ctx context.Context, userID uuid.UUID, email string) (domain.Account, error) {
	if f.findByEmail != nil {
		return f.findByEmail(ctx, userID, email)
	}

	return domain.Account{}, errs.ErrNotFound
}

func (f *fakeAccounts) Create(ctx context.Context, userID uuid.UUID, account domain.NewAccount, limit int) (domain.Account, error) {
	return f.create(ctx, userID, account, limit)
}

func (f *fakeAccounts) Update(ctx context.Context, userID, id uuid.UUID, update domain.AccountUpdate) (domain.Account, error) {
	return f.update(ctx, userID, id, update)
}

func (f *fakeAccounts) Reconnect(ctx context.Context, userID, id uuid.UUID, credentials domain.AccountCredentials) (domain.Account, error) {
	return f.reconnect(ctx, userID, id, credentials)
}

func (f *fakeAccounts) Delete(ctx context.Context, userID, id uuid.UUID) error {
	return f.remove(ctx, userID, id)
}

func (f *fakeAccounts) SetSyncResult(ctx context.Context, userID, id uuid.UUID, result domain.AccountSyncResult) error {
	if f.setSyncState != nil {
		return f.setSyncState(ctx, userID, id, result)
	}

	return nil
}

type fakeCalendars struct {
	repository.CalendarRepository
	list           func(ctx context.Context, userID uuid.UUID) ([]domain.Calendar, error)
	listForAccount func(ctx context.Context, userID, accountID uuid.UUID) ([]domain.Calendar, error)
	find           func(ctx context.Context, userID, id uuid.UUID) (domain.Calendar, error)
	upsert         func(ctx context.Context, userID, accountID uuid.UUID, calendars []domain.CalendarUpsert) ([]domain.Calendar, error)
	saveSyncState  func(ctx context.Context, userID, id uuid.UUID, state domain.CalendarSyncState) error
	clearSyncToken func(ctx context.Context, userID, id uuid.UUID) error
}

func (f *fakeCalendars) List(ctx context.Context, userID uuid.UUID) ([]domain.Calendar, error) {
	return f.list(ctx, userID)
}

func (f *fakeCalendars) ListForAccount(ctx context.Context, userID, accountID uuid.UUID) ([]domain.Calendar, error) {
	if f.listForAccount != nil {
		return f.listForAccount(ctx, userID, accountID)
	}

	return nil, nil
}

func (f *fakeCalendars) Find(ctx context.Context, userID, id uuid.UUID) (domain.Calendar, error) {
	return f.find(ctx, userID, id)
}

func (f *fakeCalendars) Upsert(ctx context.Context, userID, accountID uuid.UUID, calendars []domain.CalendarUpsert) ([]domain.Calendar, error) {
	return f.upsert(ctx, userID, accountID, calendars)
}

func (f *fakeCalendars) SaveSyncState(ctx context.Context, userID, id uuid.UUID, state domain.CalendarSyncState) error {
	if f.saveSyncState != nil {
		return f.saveSyncState(ctx, userID, id, state)
	}

	return nil
}

func (f *fakeCalendars) ClearSyncToken(ctx context.Context, userID, id uuid.UUID) error {
	if f.clearSyncToken != nil {
		return f.clearSyncToken(ctx, userID, id)
	}

	return nil
}

type fakeEvents struct {
	repository.EventRepository
	rangeFn        func(ctx context.Context, userID uuid.UUID, query domain.EventQuery) ([]domain.Event, error)
	find           func(ctx context.Context, userID, id uuid.UUID) (domain.Event, error)
	findByICalUID  func(ctx context.Context, userID uuid.UUID, icalUID string) ([]domain.ICalEvent, error)
	upsert         func(ctx context.Context, userID, accountID, calendarID uuid.UUID, events []domain.EventData) ([]domain.Event, error)
	deleteExternal func(ctx context.Context, userID, calendarID uuid.UUID, externalIDs []string) error
	deleteOutside  func(ctx context.Context, userID, calendarID uuid.UUID, keepExternalIDs []string, windowStart, windowEnd time.Time) error
	deleteFn       func(ctx context.Context, userID, id uuid.UUID) error
}

func (f *fakeEvents) Range(ctx context.Context, userID uuid.UUID, query domain.EventQuery) ([]domain.Event, error) {
	return f.rangeFn(ctx, userID, query)
}

func (f *fakeEvents) Find(ctx context.Context, userID, id uuid.UUID) (domain.Event, error) {
	return f.find(ctx, userID, id)
}

func (f *fakeEvents) FindByICalUID(ctx context.Context, userID uuid.UUID, icalUID string) ([]domain.ICalEvent, error) {
	if f.findByICalUID != nil {
		return f.findByICalUID(ctx, userID, icalUID)
	}

	return nil, nil
}

func (f *fakeEvents) Upsert(ctx context.Context, userID, accountID, calendarID uuid.UUID, events []domain.EventData) ([]domain.Event, error) {
	if f.upsert != nil {
		return f.upsert(ctx, userID, accountID, calendarID, events)
	}

	return nil, nil
}

func (f *fakeEvents) DeleteExternal(ctx context.Context, userID, calendarID uuid.UUID, externalIDs []string) error {
	if f.deleteExternal != nil {
		return f.deleteExternal(ctx, userID, calendarID, externalIDs)
	}

	return nil
}

func (f *fakeEvents) DeleteOutside(ctx context.Context, userID, calendarID uuid.UUID, keepExternalIDs []string, windowStart, windowEnd time.Time) error {
	if f.deleteOutside != nil {
		return f.deleteOutside(ctx, userID, calendarID, keepExternalIDs, windowStart, windowEnd)
	}

	return nil
}

func (f *fakeEvents) Delete(ctx context.Context, userID, id uuid.UUID) error {
	if f.deleteFn != nil {
		return f.deleteFn(ctx, userID, id)
	}

	return nil
}
