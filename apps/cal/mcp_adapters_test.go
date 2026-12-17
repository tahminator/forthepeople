package main

import (
	"context"
	"errors"
	"testing"
	"time"
	"uuid"

	"github.com/tahminator/forthepeople/apps/cal/internal/domain"
	"github.com/tahminator/forthepeople/apps/cal/internal/mcpserver"
	"github.com/tahminator/forthepeople/apps/cal/internal/service"
	"github.com/tahminator/forthepeople/internal/users"
)

var errFake = errors.New("fake service error")

type fakeEventService struct {
	searchReq  service.EventSearchRequest
	rsvpStatus domain.AttendeeStatus
	savedEvent domain.Event
}

func (f *fakeEventService) Range(context.Context, users.User, time.Time, time.Time, *uuid.UUID, *uuid.UUID) ([]domain.Event, error) {
	return nil, errFake
}

func (f *fakeEventService) Search(_ context.Context, _ users.User, req service.EventSearchRequest) (service.EventSearchPage, error) {
	f.searchReq = req

	return service.EventSearchPage{Items: []domain.Event{f.savedEvent}}, nil
}

func (f *fakeEventService) Find(context.Context, users.User, uuid.UUID) (domain.Event, error) {
	return domain.Event{}, errFake
}

func (f *fakeEventService) Respond(_ context.Context, _ users.User, _ uuid.UUID, status domain.AttendeeStatus, _ string) (domain.Event, error) {
	f.rsvpStatus = status

	return f.savedEvent, nil
}

type fakeDraftService struct {
	draftStart service.EventDraftStart
	savedEvent domain.Event
}

func (f *fakeDraftService) Create(_ context.Context, _ users.User, input service.EventDraftStart) (domain.EventDraft, error) {
	f.draftStart = input

	return domain.EventDraft{}, errFake
}

func (f *fakeDraftService) Find(context.Context, users.User, uuid.UUID) (domain.EventDraft, error) {
	return domain.EventDraft{}, errFake
}

func (f *fakeDraftService) Update(context.Context, users.User, uuid.UUID, int, domain.EventDraftUpdate) (domain.EventDraft, error) {
	return domain.EventDraft{}, errFake
}

func (f *fakeDraftService) Save(context.Context, users.User, uuid.UUID) (domain.Event, error) {
	return f.savedEvent, nil
}

func (f *fakeDraftService) Delete(context.Context, users.User, uuid.UUID) error {
	return errFake
}

func TestMCPAdaptersForwardToServices(t *testing.T) {
	evID := uuid.New()
	eventFake := &fakeEventService{savedEvent: domain.Event{ID: evID}}
	draftFake := &fakeDraftService{savedEvent: domain.Event{ID: evID}}
	events := newMCPEvents(eventFake)
	drafts := newMCPDrafts(draftFake)
	user := users.User{ID: uuid.New()}

	page, err := events.Search(t.Context(), user, mcpserver.SearchRequest{Query: "standup", Past: true})
	if err != nil || len(page.Items) != 1 || eventFake.searchReq.Query != "standup" || !eventFake.searchReq.Past {
		t.Fatalf("Search = %+v, %v", page, err)
	}

	out, err := events.Respond(t.Context(), user, evID, domain.AttendeeStatusAccepted, "")
	if err != nil || out.ID != evID || eventFake.rsvpStatus != domain.AttendeeStatusAccepted {
		t.Fatalf("Respond = %+v, %v", out, err)
	}

	if _, err := drafts.Create(t.Context(), user, mcpserver.DraftStart{Mode: domain.EventDraftModeNew, AllDay: true}); !errors.Is(err, errFake) {
		t.Errorf("Create err = %v, want errFake", err)
	}

	if draftFake.draftStart.Mode != domain.EventDraftModeNew || !draftFake.draftStart.AllDay {
		t.Errorf("draftStart = %+v", draftFake.draftStart)
	}
}
