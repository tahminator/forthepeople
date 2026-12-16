package handler

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/tahminator/forthepeople/apps/cal/internal/domain"
	"github.com/tahminator/forthepeople/apps/cal/internal/service"
)

type CalendarHandler struct {
	calendars *service.CalendarService
}

func NewCalendarHandler(calendars *service.CalendarService) *CalendarHandler {
	return &CalendarHandler{calendars: calendars}
}

func (h *CalendarHandler) Register(api huma.API) {
	tags := []string{"calendars"}

	huma.Register(api, huma.Operation{
		OperationID: "list-calendars",
		Method:      http.MethodGet,
		Path:        "/calendars",
		Summary:     "Every calendar across the signed-in user's accounts",
		Tags:        tags,
		Security:    cookieAuth,
	}, h.list)

	huma.Register(api, huma.Operation{
		OperationID: "update-calendar",
		Method:      http.MethodPatch,
		Path:        "/calendars/{calendarId}",
		Summary:     "Show or hide a calendar in cal",
		Tags:        tags,
		Security:    cookieAuth,
	}, h.update)
}

func (h *CalendarHandler) list(ctx context.Context, _ *struct{}) (*CalendarListOutput, error) {
	calendars, err := h.calendars.List(ctx, UserFrom(ctx))
	if err != nil {
		return nil, problem(ctx, err)
	}

	return &CalendarListOutput{Body: CalendarList{Items: mapItems(calendars, newCalendar)}}, nil
}

func (h *CalendarHandler) update(ctx context.Context, input *UpdateCalendarInput) (*CalendarOutput, error) {
	id, err := parseID(input.CalendarID)
	if err != nil {
		return nil, err
	}

	cal, err := h.calendars.Update(ctx, UserFrom(ctx), id, domain.CalendarUpdate{Visible: &input.Body.Visible})
	if err != nil {
		return nil, problem(ctx, err)
	}

	return &CalendarOutput{Body: newCalendar(cal)}, nil
}
