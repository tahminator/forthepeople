package mcpserver

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/tahminator/forthepeople/apps/cal/internal/domain"
	"github.com/tahminator/forthepeople/apps/cal/internal/metrics"
	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/mcpkit"
	"github.com/tahminator/forthepeople/internal/oauth"
	"github.com/tahminator/forthepeople/internal/users"
)

type stubEvents struct {
	rangeResult []domain.Event
	responded   domain.AttendeeStatus
	comment     string
}

func (s *stubEvents) Range(context.Context, users.User, time.Time, time.Time, *uuid.UUID, *uuid.UUID) ([]domain.Event, error) {
	return s.rangeResult, nil
}

func (s *stubEvents) Search(context.Context, users.User, SearchRequest) (SearchPage, error) {
	return SearchPage{}, nil
}

func (s *stubEvents) Find(context.Context, users.User, uuid.UUID) (domain.Event, error) {
	return domain.Event{}, errs.ErrNotFound
}

func (s *stubEvents) Respond(_ context.Context, _ users.User, id uuid.UUID, status domain.AttendeeStatus, comment string) (domain.Event, error) {
	s.responded = status
	s.comment = comment

	return domain.Event{ID: id, EventData: domain.EventData{SelfStatus: &status}}, nil
}

type stubDrafts struct {
	created domain.EventDraft
	saveErr error
	deleted []uuid.UUID
}

func (s *stubDrafts) Create(context.Context, users.User, DraftStart) (domain.EventDraft, error) {
	return s.created, nil
}

func (s *stubDrafts) Find(context.Context, users.User, uuid.UUID) (domain.EventDraft, error) {
	return s.created, nil
}

func (s *stubDrafts) Update(_ context.Context, _ users.User, _ uuid.UUID, version int, update domain.EventDraftUpdate) (domain.EventDraft, error) {
	s.created.Version = version + 1
	s.created.Fields = update.Fields

	return s.created, nil
}

func (s *stubDrafts) Save(context.Context, users.User, uuid.UUID) (domain.Event, error) {
	if s.saveErr != nil {
		return domain.Event{}, s.saveErr
	}

	return domain.Event{ID: uuid.New()}, nil
}

func (s *stubDrafts) Delete(_ context.Context, _ users.User, id uuid.UUID) error {
	s.deleted = append(s.deleted, id)

	return nil
}

func TestServerRegistersOnlyGrantedToolsAndHasNoDeleteTool(t *testing.T) {
	cache := newServer(Deps{Recorder: metrics.Noop{}}, oauth.AccessGrant{
		User:   users.User{ID: uuid.New()},
		Scopes: []oauth.Scope{domain.ScopeRead},
	}, nil)

	if cache == nil {
		t.Fatal("newServer returned nil")
	}

	for _, name := range metrics.AllMCPTools() {
		if name.String() == "delete_event" {
			t.Error("unexpected delete_event tool")
		}

		if _, ok := Definitions()[name]; !ok {
			t.Errorf("missing definition for %s", name)
		}
	}
}

func TestListEventsValidatesRangeAndCreateEventDeletesFailedDraft(t *testing.T) {
	draftID := uuid.New()
	calID := uuid.New()
	events := &stubEvents{rangeResult: []domain.Event{{ID: uuid.New(), EventData: domain.EventData{Summary: "Untrusted"}}}}
	drafts := &stubDrafts{
		created: domain.EventDraft{ID: draftID, Version: 1, Fields: domain.EventFields{TimeZone: "UTC"}},
		saveErr: errors.New("boom"),
	}
	tools := &toolset{
		deps: Deps{
			Events: events,
			Writer: events,
			Drafts: drafts,
			Config: Config{PublicURL: "https://cal.example.test"},
		},
		grant: oauth.AccessGrant{User: users.User{ID: uuid.New()}, Scopes: domain.MCPScopes()},
	}

	if _, err := tools.listEvents(t.Context(), ListEventsInput{From: "2026-01-01", To: "2026-06-01"}); !errors.Is(err, mcpkit.ErrInvalidParams) {
		t.Fatalf("long range err = %v, want errInvalidParams", err)
	}

	out, err := tools.listEvents(t.Context(), ListEventsInput{From: "2026-03-01", To: "2026-03-07"})
	if err != nil || len(out.Events) != 1 || out.Notice == "" {
		t.Fatalf("listEvents = %+v, %v", out, err)
	}

	_, err = tools.createEvent(t.Context(), CreateEventInput{
		CalendarID: calID.String(),
		Summary:    "Lunch",
		Start:      "2026-03-14T12:00:00Z",
		End:        "2026-03-14T13:00:00Z",
	})
	if err == nil || !slices.Equal(drafts.deleted, []uuid.UUID{draftID}) {
		t.Fatalf("failed create err=%v deleted=%v, want draft %s deleted", err, drafts.deleted, draftID)
	}

	if _, err := tools.respondToEvent(t.Context(), RespondToEventInput{EventID: uuid.New().String(), Status: "maybe"}); !errors.Is(err, mcpkit.ErrInvalidParams) {
		t.Fatalf("invalid rsvp err = %v, want errInvalidParams", err)
	}

	rsvpOut, err := tools.respondToEvent(t.Context(), RespondToEventInput{EventID: uuid.New().String(), Status: "declined", Comment: "out sick"})
	if err != nil || events.responded != domain.AttendeeStatusDeclined || events.comment != "out sick" || rsvpOut.URL == "" {
		t.Fatalf("respondToEvent = %+v, %v", rsvpOut, err)
	}
}

func TestRequireBearerAdvertisesOnlyMCPScopes(t *testing.T) {
	handler := NewHandler(Deps{
		Config: Config{ResourceMetadataURL: "https://cal.example.test/.well-known/oauth-protected-resource/mcp"},
	})

	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/mcp", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}

	header := rec.Header().Get("WWW-Authenticate")
	if !strings.Contains(header, `scope="cal:read cal:draft cal:write"`) {
		t.Fatalf("WWW-Authenticate = %q, want MCP scopes only", header)
	}

	if strings.Contains(header, string(domain.ScopeEmbed)) {
		t.Fatalf("WWW-Authenticate = %q, must not advertise cal:embed", header)
	}
}
