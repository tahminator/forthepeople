package main

import (
	"context"
	"time"
	"uuid"

	"github.com/tahminator/forthepeople/apps/cal/internal/domain"
	"github.com/tahminator/forthepeople/apps/cal/internal/mcpserver"
	"github.com/tahminator/forthepeople/apps/cal/internal/service"
	"github.com/tahminator/forthepeople/internal/users"
)

type eventAPI interface {
	Range(ctx context.Context, user users.User, from, to time.Time, accountID, calendarID *uuid.UUID) ([]domain.Event, error)
	Search(ctx context.Context, user users.User, req service.EventSearchRequest) (service.EventSearchPage, error)
	Find(ctx context.Context, user users.User, id uuid.UUID) (domain.Event, error)
	Respond(ctx context.Context, user users.User, id uuid.UUID, status domain.AttendeeStatus, comment string) (domain.Event, error)
}

type draftAPI interface {
	Create(ctx context.Context, user users.User, input service.EventDraftStart) (domain.EventDraft, error)
	Find(ctx context.Context, user users.User, id uuid.UUID) (domain.EventDraft, error)
	Update(ctx context.Context, user users.User, id uuid.UUID, version int, update domain.EventDraftUpdate) (domain.EventDraft, error)
	Save(ctx context.Context, user users.User, id uuid.UUID) (domain.Event, error)
	Delete(ctx context.Context, user users.User, id uuid.UUID) error
}

type mcpEvents struct {
	events eventAPI
}

func newMCPEvents(events eventAPI) *mcpEvents {
	return &mcpEvents{events: events}
}

func (m *mcpEvents) Range(ctx context.Context, user users.User, from, to time.Time, accountID, calendarID *uuid.UUID) ([]domain.Event, error) {
	return m.events.Range(ctx, user, from, to, accountID, calendarID)
}

func (m *mcpEvents) Search(ctx context.Context, user users.User, req mcpserver.SearchRequest) (mcpserver.SearchPage, error) {
	page, err := m.events.Search(ctx, user, service.EventSearchRequest{
		AccountID: req.AccountID,
		Query:     req.Query,
		Past:      req.Past,
		Cursor:    req.Cursor,
	})
	if err != nil {
		return mcpserver.SearchPage{}, err
	}

	return mcpserver.SearchPage{Items: page.Items, NextCursor: page.NextCursor}, nil
}

func (m *mcpEvents) Find(ctx context.Context, user users.User, id uuid.UUID) (domain.Event, error) {
	return m.events.Find(ctx, user, id)
}

func (m *mcpEvents) Respond(ctx context.Context, user users.User, id uuid.UUID, status domain.AttendeeStatus, comment string) (domain.Event, error) {
	return m.events.Respond(ctx, user, id, status, comment)
}

type mcpDrafts struct {
	drafts draftAPI
}

func newMCPDrafts(drafts draftAPI) *mcpDrafts {
	return &mcpDrafts{drafts: drafts}
}

func (d *mcpDrafts) Create(ctx context.Context, user users.User, input mcpserver.DraftStart) (domain.EventDraft, error) {
	return d.drafts.Create(ctx, user, service.EventDraftStart{
		Mode:       input.Mode,
		CalendarID: input.CalendarID,
		EventID:    input.EventID,
		Scope:      input.Scope,
		Start:      input.Start,
		End:        input.End,
		AllDay:     input.AllDay,
		TimeZone:   input.TimeZone,
	})
}

func (d *mcpDrafts) Find(ctx context.Context, user users.User, id uuid.UUID) (domain.EventDraft, error) {
	return d.drafts.Find(ctx, user, id)
}

func (d *mcpDrafts) Update(ctx context.Context, user users.User, id uuid.UUID, version int, update domain.EventDraftUpdate) (domain.EventDraft, error) {
	return d.drafts.Update(ctx, user, id, version, update)
}

func (d *mcpDrafts) Save(ctx context.Context, user users.User, id uuid.UUID) (domain.Event, error) {
	return d.drafts.Save(ctx, user, id)
}

func (d *mcpDrafts) Delete(ctx context.Context, user users.User, id uuid.UUID) error {
	return d.drafts.Delete(ctx, user, id)
}

var (
	_ mcpserver.EventReader = (*mcpEvents)(nil)
	_ mcpserver.EventWriter = (*mcpEvents)(nil)
	_ mcpserver.DraftWriter = (*mcpDrafts)(nil)
)
