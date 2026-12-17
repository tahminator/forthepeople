package handler

import (
	"context"
	"fmt"
	"net/http"
	"time"
	"uuid"

	"github.com/danielgtaylor/huma/v2"

	"github.com/tahminator/forthepeople/apps/cal/internal/domain"
	"github.com/tahminator/forthepeople/apps/cal/internal/service"
	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/httpkit"
	"github.com/tahminator/forthepeople/internal/users"
)

type EventHandler struct {
	events *service.EventService
}

func NewEventHandler(events *service.EventService) *EventHandler {
	return &EventHandler{events: events}
}

func (h *EventHandler) Register(api huma.API) {
	tags := []string{"events"}

	huma.Register(api, huma.Operation{
		OperationID: "list-events",
		Method:      http.MethodGet,
		Path:        "/events",
		Summary:     "Events overlapping a time range across visible calendars or a specific scope",
		Tags:        tags,
		Security:    httpkit.CookieAuth,
	}, h.list)

	huma.Register(api, huma.Operation{
		OperationID: "search-events",
		Method:      http.MethodGet,
		Path:        "/events/search",
		Summary:     "Search stored events by text and calendar operators",
		Tags:        tags,
		Security:    httpkit.CookieAuth,
	}, h.search)

	huma.Register(api, huma.Operation{
		OperationID: "get-event",
		Method:      http.MethodGet,
		Path:        "/events/{eventId}",
		Summary:     "One stored event",
		Tags:        tags,
		Security:    httpkit.CookieAuth,
	}, h.get)

	huma.Register(api, huma.Operation{
		OperationID: "open-event",
		Method:      http.MethodPost,
		Path:        "/events/open",
		Summary:     "Fetch a live-only event from Google Calendar and store it so it can be viewed and edited",
		Tags:        tags,
		Security:    httpkit.CookieAuth,
	}, h.open)

	huma.Register(api, huma.Operation{
		OperationID:   "delete-event",
		Method:        http.MethodDelete,
		Path:          "/events/{eventId}",
		Summary:       "Delete an event or recurring series from Google Calendar",
		Tags:          tags,
		Security:      httpkit.CookieAuth,
		DefaultStatus: http.StatusNoContent,
	}, h.remove)

	huma.Register(api, huma.Operation{
		OperationID: "respond-event",
		Method:      http.MethodPost,
		Path:        "/events/{eventId}/rsvp",
		Summary:     "Answer an event invitation",
		Tags:        tags,
		Security:    httpkit.CookieAuth,
	}, h.respond)
}

func (h *EventHandler) list(ctx context.Context, input *ListEventsInput) (*EventListOutput, error) {
	from, err := time.Parse(time.RFC3339, input.From)
	if err != nil {
		return nil, problem(ctx, fmt.Errorf("%w: from must be RFC 3339", errs.ErrInvalid))
	}

	to, err := time.Parse(time.RFC3339, input.To)
	if err != nil {
		return nil, problem(ctx, fmt.Errorf("%w: to must be RFC 3339", errs.ErrInvalid))
	}

	accountID, err := parseScope(input.Account)
	if err != nil {
		return nil, err
	}

	var calendarID *uuid.UUID
	if input.Calendar != "" {
		id, err := httpkit.ParseID(input.Calendar)
		if err != nil {
			return nil, err
		}

		calendarID = &id
	}

	events, err := h.events.Range(ctx, users.Current(ctx), from.UTC(), to.UTC(), accountID, calendarID)
	if err != nil {
		return nil, problem(ctx, err)
	}

	return &EventListOutput{Body: EventList{
		Items: httpkit.MapItems(events, newEvent),
		From:  from.UTC(),
		To:    to.UTC(),
	}}, nil
}

func (h *EventHandler) search(ctx context.Context, input *SearchEventsInput) (*EventSearchOutput, error) {
	accountID, err := parseScope(input.Account)
	if err != nil {
		return nil, err
	}

	loc := time.UTC
	if input.TZ != "" {
		loaded, err := time.LoadLocation(input.TZ)
		if err != nil {
			return nil, problem(ctx, fmt.Errorf("%w: unknown time zone", errs.ErrInvalid))
		}

		loc = loaded
	}

	page, err := h.events.Search(ctx, users.Current(ctx), service.EventSearchRequest{
		AccountID: accountID,
		Query:     input.Q,
		Past:      input.Past,
		Location:  loc,
		Cursor:    input.Cursor,
	})
	if err != nil {
		return nil, problem(ctx, err)
	}

	return &EventSearchOutput{Body: EventSearchPage{
		Items:      httpkit.MapItems(page.Items, newEvent),
		NextCursor: page.NextCursor,
	}}, nil
}

func (h *EventHandler) get(ctx context.Context, input *EventPathInput) (*EventOutput, error) {
	id, err := httpkit.ParseID(input.EventID)
	if err != nil {
		return nil, err
	}

	event, err := h.events.Find(ctx, users.Current(ctx), id)
	if err != nil {
		return nil, problem(ctx, err)
	}

	return &EventOutput{Body: newEvent(event)}, nil
}

func (h *EventHandler) open(ctx context.Context, input *OpenEventInput) (*EventOutput, error) {
	event, err := h.events.Open(ctx, users.Current(ctx), input.Body.CalendarID, input.Body.ExternalID)
	if err != nil {
		return nil, problem(ctx, err)
	}

	return &EventOutput{Body: newEvent(event)}, nil
}

func (h *EventHandler) remove(ctx context.Context, input *DeleteEventInput) (*struct{}, error) {
	id, err := httpkit.ParseID(input.EventID)
	if err != nil {
		return nil, err
	}

	if err := h.events.Delete(ctx, users.Current(ctx), id, domain.EditScope(input.Scope), input.Notify); err != nil {
		return nil, problem(ctx, err)
	}

	return nil, nil
}

func (h *EventHandler) respond(ctx context.Context, input *RespondEventInput) (*EventOutput, error) {
	id, err := httpkit.ParseID(input.EventID)
	if err != nil {
		return nil, err
	}

	event, err := h.events.Respond(ctx, users.Current(ctx), id, domain.AttendeeStatus(input.Body.Status), input.Body.Comment)
	if err != nil {
		return nil, problem(ctx, err)
	}

	return &EventOutput{Body: newEvent(event)}, nil
}

func parseScope(raw string) (*uuid.UUID, error) {
	if raw == "" || raw == "all" {
		return nil, nil
	}

	id, err := httpkit.ParseID(raw)
	if err != nil {
		return nil, err
	}

	return &id, nil
}
