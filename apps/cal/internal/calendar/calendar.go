package calendar

import (
	"context"
	"errors"
	"time"

	"github.com/tahminator/forthepeople/apps/cal/internal/domain"
	"github.com/tahminator/forthepeople/internal/secret"
)

var (
	ErrReauthRequired = errors.New("google account sign-in rejected")
	ErrAdminPolicy    = errors.New("workspace admin policy blocks access")
	ErrUnavailable    = errors.New("google calendar unavailable")
	ErrSyncExpired    = errors.New("calendar sync token expired")
	ErrNotFound       = errors.New("calendar or event not found")
	ErrForbidden      = errors.New("calendar does not allow this change")
	ErrTasksConsent   = errors.New("google tasks access not granted")
)

type Credentials struct {
	Email        string
	RefreshToken secret.String
}

type Identity struct {
	Email string
}

type SyncRequest struct {
	SyncToken   string
	PageToken   string
	WindowStart time.Time
	WindowEnd   time.Time
}

type SyncPage struct {
	Events        []domain.EventData
	Removed       []string
	NextPageToken string
	NextSyncToken string
}

type EventWrite struct {
	Fields      domain.EventFields
	SendUpdates bool
}

type Provider interface {
	Verify(ctx context.Context, credentials Credentials) (Identity, error)
	Calendars(ctx context.Context, credentials Credentials) ([]domain.CalendarUpsert, error)
	SyncEvents(ctx context.Context, credentials Credentials, calendarID string, request SyncRequest) (SyncPage, error)
	Events(ctx context.Context, credentials Credentials, calendarID string, from, to time.Time) ([]domain.EventData, error)
	FindByICalUID(ctx context.Context, credentials Credentials, calendarID, icalUID string) ([]domain.EventData, error)
	Event(ctx context.Context, credentials Credentials, calendarID, eventID string) (domain.EventData, error)
	CreateEvent(ctx context.Context, credentials Credentials, calendarID string, write EventWrite) (domain.EventData, error)
	UpdateEvent(ctx context.Context, credentials Credentials, calendarID, eventID string, write EventWrite) (domain.EventData, error)
	DeleteEvent(ctx context.Context, credentials Credentials, calendarID, eventID string, sendUpdates bool) error
	Respond(ctx context.Context, credentials Credentials, calendarID, eventID string, status domain.AttendeeStatus, comment string) (domain.EventData, error)
}

type ContactFinder interface {
	Contacts(ctx context.Context, credentials Credentials, query string, limit int) ([]domain.Contact, error)
}

type BusyRange struct {
	Start time.Time
	End   time.Time
}

type BusyFinder interface {
	FreeBusy(ctx context.Context, credentials Credentials, emails []string, from, to time.Time) (map[string][]BusyRange, error)
}

type TaskProvider interface {
	TaskLists(ctx context.Context, credentials Credentials) ([]domain.TaskList, error)
	Tasks(ctx context.Context, credentials Credentials, listID string, completedSince time.Time) ([]domain.Task, error)
	CreateTask(ctx context.Context, credentials Credentials, listID string, task domain.NewTask) (domain.Task, error)
	UpdateTask(ctx context.Context, credentials Credentials, listID, taskID string, update domain.TaskUpdate) (domain.Task, error)
	DeleteTask(ctx context.Context, credentials Credentials, listID, taskID string) error
}

type GoogleGrant struct {
	Subject       string
	Email         string
	EmailVerified bool
	HostedDomain  *string
	RefreshToken  secret.String
	Scopes        []string
}

type GoogleAuthorizer interface {
	AuthCodeURL(state, nonce, verifier, loginHint string) string
	Exchange(ctx context.Context, code, verifier, nonce string) (GoogleGrant, error)
	Revoke(ctx context.Context, refreshToken secret.String) error
	RequiredScopes() []string
}
