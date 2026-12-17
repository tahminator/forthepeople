package handler

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/tahminator/forthepeople/apps/cal/internal/domain"
	"github.com/tahminator/forthepeople/apps/cal/internal/service"
	"github.com/tahminator/forthepeople/internal/httpkit"
	"github.com/tahminator/forthepeople/internal/users"
)

type TravelHandler struct {
	travel *service.TravelService
}

func NewTravelHandler(travel *service.TravelService) *TravelHandler {
	return &TravelHandler{travel: travel}
}

func (h *TravelHandler) Register(api huma.API) {
	tags := []string{"travel"}

	huma.Register(api, huma.Operation{
		OperationID: "get-travel-settings",
		Method:      http.MethodGet,
		Path:        "/travel/settings",
		Summary:     "Leave alert lead time, default travel mode and home address",
		Tags:        tags,
		Security:    httpkit.CookieAuth,
	}, h.settings)

	huma.Register(api, huma.Operation{
		OperationID: "patch-travel-settings",
		Method:      http.MethodPatch,
		Path:        "/travel/settings",
		Summary:     "Update leave alerts, the default travel mode or the home address",
		Tags:        tags,
		Security:    httpkit.CookieAuth,
	}, h.patchSettings)

	huma.Register(api, huma.Operation{
		OperationID: "suggest-places",
		Method:      http.MethodGet,
		Path:        "/travel/places",
		Summary:     "Address suggestions for the home address field",
		Tags:        tags,
		Security:    httpkit.CookieAuth,
	}, h.places)

	huma.Register(api, huma.Operation{
		OperationID: "get-event-trip",
		Method:      http.MethodGet,
		Path:        "/events/{eventId}/trip",
		Summary:     "Travel time and leave time for one event, planned from home",
		Tags:        tags,
		Security:    httpkit.CookieAuth,
	}, h.trip)

	huma.Register(api, huma.Operation{
		OperationID: "put-event-trip",
		Method:      http.MethodPut,
		Path:        "/events/{eventId}/trip",
		Summary:     "Choose how to travel to one event; stored only in cal",
		Tags:        tags,
		Security:    httpkit.CookieAuth,
	}, h.putTrip)
}

func (h *TravelHandler) settings(ctx context.Context, _ *struct{}) (*TravelSettingsOutput, error) {
	settings, err := h.travel.Settings(ctx, users.Current(ctx).ID)
	if err != nil {
		return nil, problem(ctx, err)
	}

	return &TravelSettingsOutput{Body: newTravelSettings(settings, h.travel.Enabled())}, nil
}

func (h *TravelHandler) patchSettings(ctx context.Context, input *PatchTravelSettingsInput) (*TravelSettingsOutput, error) {
	userID := users.Current(ctx).ID
	body := input.Body

	if body.LeaveMinutes != nil {
		var minutes *int
		if *body.LeaveMinutes >= 0 {
			minutes = body.LeaveMinutes
		}

		if err := h.travel.SetLeaveMinutes(ctx, userID, minutes); err != nil {
			return nil, problem(ctx, err)
		}
	}

	if body.TravelMode != nil {
		if err := h.travel.SetTravelMode(ctx, userID, domain.TravelMode(*body.TravelMode)); err != nil {
			return nil, problem(ctx, err)
		}
	}

	if body.HomeAddress != nil {
		if err := h.travel.SetHomeAddress(ctx, userID, *body.HomeAddress); err != nil {
			return nil, problem(ctx, err)
		}
	}

	return h.settings(ctx, nil)
}

func (h *TravelHandler) places(ctx context.Context, input *PlaceSuggestionsInput) (*PlaceSuggestionsOutput, error) {
	suggestions, err := h.travel.SuggestPlaces(ctx, input.Input)
	if err != nil {
		return nil, problem(ctx, err)
	}

	return &PlaceSuggestionsOutput{Body: newPlaceSuggestions(suggestions)}, nil
}

func (h *TravelHandler) trip(ctx context.Context, input *GetTripInput) (*TripOutput, error) {
	eventID, err := httpkit.ParseID(input.EventID)
	if err != nil {
		return nil, err
	}

	trip, err := h.travel.Trip(ctx, users.Current(ctx).ID, eventID)
	if err != nil {
		return nil, problem(ctx, err)
	}

	return &TripOutput{Body: newTrip(trip)}, nil
}

func (h *TravelHandler) putTrip(ctx context.Context, input *PutTripInput) (*TripOutput, error) {
	eventID, err := httpkit.ParseID(input.EventID)
	if err != nil {
		return nil, err
	}

	var mode *domain.TravelMode
	if input.Body.Mode != "default" {
		chosen := domain.TravelMode(input.Body.Mode)
		mode = &chosen
	}

	trip, err := h.travel.SetMode(ctx, users.Current(ctx).ID, eventID, mode)
	if err != nil {
		return nil, problem(ctx, err)
	}

	return &TripOutput{Body: newTrip(trip)}, nil
}
