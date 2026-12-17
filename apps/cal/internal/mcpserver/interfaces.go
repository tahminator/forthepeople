package mcpserver

import (
	"context"
	"time"
	"uuid"

	"github.com/tahminator/forthepeople/apps/cal/internal/domain"
	"github.com/tahminator/forthepeople/internal/users"
)

type AccountLister interface {
	List(ctx context.Context, user users.User) ([]domain.Account, error)
}

type CalendarLister interface {
	List(ctx context.Context, user users.User) ([]domain.Calendar, error)
}

type SearchRequest struct {
	AccountID *uuid.UUID
	Query     string
	Past      bool
	Cursor    string
}

type SearchPage struct {
	Items      []domain.Event
	NextCursor *string
}

type EventReader interface {
	Range(ctx context.Context, user users.User, from, to time.Time, accountID, calendarID *uuid.UUID) ([]domain.Event, error)
	Search(ctx context.Context, user users.User, request SearchRequest) (SearchPage, error)
	Find(ctx context.Context, user users.User, id uuid.UUID) (domain.Event, error)
}

type EventWriter interface {
	Respond(ctx context.Context, user users.User, id uuid.UUID, status domain.AttendeeStatus, comment string) (domain.Event, error)
}

type DraftStart struct {
	Mode       domain.EventDraftMode
	CalendarID *uuid.UUID
	EventID    *uuid.UUID
	Scope      domain.EditScope
	Start      *time.Time
	End        *time.Time
	AllDay     bool
	TimeZone   string
}

type DraftWriter interface {
	Create(ctx context.Context, user users.User, input DraftStart) (domain.EventDraft, error)
	Find(ctx context.Context, user users.User, id uuid.UUID) (domain.EventDraft, error)
	Update(ctx context.Context, user users.User, id uuid.UUID, version int, update domain.EventDraftUpdate) (domain.EventDraft, error)
	Save(ctx context.Context, user users.User, id uuid.UUID) (domain.Event, error)
	Delete(ctx context.Context, user users.User, id uuid.UUID) error
}
