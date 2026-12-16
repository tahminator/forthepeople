package handler

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/tahminator/forthepeople/apps/cal/internal/domain"
	"github.com/tahminator/forthepeople/apps/cal/internal/service"
)

type EventDraftHandler struct {
	drafts *service.DraftService
}

func NewEventDraftHandler(drafts *service.DraftService) *EventDraftHandler {
	return &EventDraftHandler{drafts: drafts}
}

func (h *EventDraftHandler) Register(api huma.API) {
	tags := []string{"drafts"}

	huma.Register(api, huma.Operation{
		OperationID: "list-drafts",
		Method:      http.MethodGet,
		Path:        "/drafts",
		Summary:     "Event drafts, newest first",
		Tags:        tags,
		Security:    cookieAuth,
	}, h.list)

	huma.Register(api, huma.Operation{
		OperationID:   "create-draft",
		Method:        http.MethodPost,
		Path:          "/drafts",
		Summary:       "Start a new event draft or an edit draft of an existing event",
		Tags:          tags,
		Security:      cookieAuth,
		DefaultStatus: http.StatusCreated,
	}, h.create)

	huma.Register(api, huma.Operation{
		OperationID: "get-draft",
		Method:      http.MethodGet,
		Path:        "/drafts/{draftId}",
		Summary:     "One event draft",
		Tags:        tags,
		Security:    cookieAuth,
	}, h.get)

	huma.Register(api, huma.Operation{
		OperationID: "update-draft",
		Method:      http.MethodPut,
		Path:        "/drafts/{draftId}",
		Summary:     "Autosave an event draft with optimistic version locking",
		Tags:        tags,
		Security:    cookieAuth,
	}, h.update)

	huma.Register(api, huma.Operation{
		OperationID:   "delete-draft",
		Method:        http.MethodDelete,
		Path:          "/drafts/{draftId}",
		Summary:       "Discard an event draft",
		Tags:          tags,
		Security:      cookieAuth,
		DefaultStatus: http.StatusNoContent,
	}, h.remove)

	huma.Register(api, huma.Operation{
		OperationID: "save-draft",
		Method:      http.MethodPost,
		Path:        "/drafts/{draftId}/save",
		Summary:     "Save an event draft to Google Calendar and delete the draft",
		Tags:        tags,
		Security:    cookieAuth,
	}, h.save)
}

func (h *EventDraftHandler) list(ctx context.Context, input *ListDraftsInput) (*EventDraftPageOutput, error) {
	page, err := h.drafts.List(ctx, UserFrom(ctx), input.Cursor)
	if err != nil {
		return nil, problem(ctx, err)
	}

	return &EventDraftPageOutput{Body: EventDraftPage{
		Items:      mapItems(page.Items, newEventDraft),
		NextCursor: page.NextCursor,
	}}, nil
}

func (h *EventDraftHandler) create(ctx context.Context, input *CreateDraftInput) (*EventDraftOutput, error) {
	draft, err := h.drafts.Create(ctx, UserFrom(ctx), service.EventDraftStart{
		Mode:       domain.EventDraftMode(input.Body.Mode),
		CalendarID: input.Body.CalendarID,
		EventID:    input.Body.EventID,
		Scope:      domain.EditScope(input.Body.Scope),
		Start:      input.Body.Start,
		End:        input.Body.End,
		AllDay:     input.Body.AllDay,
		TimeZone:   input.Body.TimeZone,
	})
	if err != nil {
		return nil, problem(ctx, err)
	}

	return &EventDraftOutput{Body: newEventDraft(draft)}, nil
}

func (h *EventDraftHandler) get(ctx context.Context, input *DraftPathInput) (*EventDraftOutput, error) {
	id, err := parseID(input.DraftID)
	if err != nil {
		return nil, err
	}

	draft, err := h.drafts.Find(ctx, UserFrom(ctx), id)
	if err != nil {
		return nil, problem(ctx, err)
	}

	return &EventDraftOutput{Body: newEventDraft(draft)}, nil
}

func (h *EventDraftHandler) update(ctx context.Context, input *UpdateDraftInput) (*EventDraftOutput, error) {
	id, err := parseID(input.DraftID)
	if err != nil {
		return nil, err
	}

	guests := make([]domain.Guest, 0, len(input.Body.Guests))
	for _, guest := range input.Body.Guests {
		guests = append(guests, domain.Guest{
			Name:     guest.Name,
			Email:    guest.Email,
			Optional: guest.Optional,
		})
	}

	draft, err := h.drafts.Update(ctx, UserFrom(ctx), id, input.Body.Version, domain.EventDraftUpdate{
		CalendarID:  input.Body.CalendarID,
		Scope:       domain.EditScope(input.Body.Scope),
		SendUpdates: input.Body.SendUpdates,
		Fields: domain.EventFields{
			Summary:                 input.Body.Summary,
			Description:             input.Body.Description,
			Location:                input.Body.Location,
			Start:                   input.Body.Start.UTC(),
			End:                     input.Body.End.UTC(),
			AllDay:                  input.Body.AllDay,
			TimeZone:                input.Body.TimeZone,
			RecurrenceRule:          input.Body.RecurrenceRule,
			Guests:                  guests,
			GuestsCanSeeOtherGuests: input.Body.GuestsCanSeeOtherGuests,
			AddConference:           input.Body.AddConference,
		},
	})
	if err != nil {
		return nil, problem(ctx, err)
	}

	return &EventDraftOutput{Body: newEventDraft(draft)}, nil
}

func (h *EventDraftHandler) remove(ctx context.Context, input *DraftPathInput) (*struct{}, error) {
	id, err := parseID(input.DraftID)
	if err != nil {
		return nil, err
	}

	if err := h.drafts.Delete(ctx, UserFrom(ctx), id); err != nil {
		return nil, problem(ctx, err)
	}

	return nil, nil
}

func (h *EventDraftHandler) save(ctx context.Context, input *DraftPathInput) (*EventOutput, error) {
	id, err := parseID(input.DraftID)
	if err != nil {
		return nil, err
	}

	event, err := h.drafts.Save(ctx, UserFrom(ctx), id)
	if err != nil {
		return nil, problem(ctx, err)
	}

	return &EventOutput{Body: newEvent(event)}, nil
}
