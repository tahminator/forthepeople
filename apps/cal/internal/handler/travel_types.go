package handler

import (
	"time"

	"github.com/tahminator/forthepeople/apps/cal/internal/domain"
)

type TravelSettings struct {
	Enabled      bool   `json:"enabled" doc:"Whether the server can plan trips (a Routes API key is configured)"`
	LeaveMinutes *int   `json:"leaveMinutes" doc:"Minutes before the leave time to send a leave alert, or null when off"`
	TravelMode   string `json:"travelMode" enum:"subway,transit,drive,walk,bike" doc:"Default way to travel to events with a location"`
	HomeAddress  string `json:"homeAddress" doc:"Where every trip starts; empty means no leave times"`
}

func newTravelSettings(settings domain.TravelSettings, enabled bool) TravelSettings {
	return TravelSettings{
		Enabled:      enabled,
		LeaveMinutes: settings.LeaveMinutes,
		TravelMode:   string(settings.Mode),
		HomeAddress:  settings.HomeAddress,
	}
}

type TravelSettingsOutput struct {
	Body TravelSettings
}

type PatchTravelSettingsBody struct {
	LeaveMinutes *int    `json:"leaveMinutes,omitempty" enum:"-1,0,5,10,15,20,30" required:"false" doc:"Send -1 to turn leave alerts off"`
	TravelMode   *string `json:"travelMode,omitempty" enum:"subway,transit,drive,walk,bike" required:"false"`
	HomeAddress  *string `json:"homeAddress,omitempty" maxLength:"300" required:"false"`
}

type PatchTravelSettingsInput struct {
	Body PatchTravelSettingsBody
}

type Trip struct {
	EventID       string     `json:"eventId" format:"uuid"`
	Mode          string     `json:"mode" enum:"subway,transit,drive,walk,bike,off" doc:"The way this trip is planned: the event's own choice or the default"`
	Override      *string    `json:"override" enum:"subway,transit,drive,walk,bike,off" doc:"The event's own choice, or null to use the default"`
	Status        string     `json:"status" enum:"ready,no-route,needs-home,not-routable,off,online,pending,unavailable"`
	TravelSeconds *int       `json:"travelSeconds,omitempty" doc:"Travel time when status is ready"`
	LeaveAt       *time.Time `json:"leaveAt,omitempty" doc:"When to leave to arrive at the start, when status is ready"`
	RoutedAt      *time.Time `json:"routedAt,omitempty" doc:"When the travel time was last checked"`
}

func newTrip(trip domain.Trip) Trip {
	out := Trip{
		EventID: trip.EventID.String(),
		Mode:    string(trip.Mode),
		Status:  string(trip.Status),
		LeaveAt: trip.LeaveAt(),
	}

	if trip.Override != nil {
		override := string(*trip.Override)
		out.Override = &override
	}

	if trip.Route != nil {
		out.TravelSeconds = trip.Route.Seconds

		routedAt := trip.Route.At
		out.RoutedAt = &routedAt
	}

	return out
}

type TripOutput struct {
	Body Trip
}

type GetTripInput struct {
	EventID string `path:"eventId" format:"uuid"`
}

type PutTripBody struct {
	Mode string `json:"mode" enum:"default,subway,transit,drive,walk,bike,off" doc:"default follows the travel mode in Settings"`
}

type PutTripInput struct {
	EventID string `path:"eventId" format:"uuid"`
	Body    PutTripBody
}

type PlaceSuggestion struct {
	Text          string `json:"text" doc:"The full address to save"`
	MainText      string `json:"mainText"`
	SecondaryText string `json:"secondaryText"`
}

type PlaceSuggestionList struct {
	Items []PlaceSuggestion `json:"items" nullable:"false"`
}

func newPlaceSuggestions(suggestions []domain.PlaceSuggestion) PlaceSuggestionList {
	items := make([]PlaceSuggestion, 0, len(suggestions))

	for _, suggestion := range suggestions {
		items = append(items, PlaceSuggestion{
			Text:          suggestion.Text,
			MainText:      suggestion.MainText,
			SecondaryText: suggestion.SecondaryText,
		})
	}

	return PlaceSuggestionList{Items: items}
}

type PlaceSuggestionsOutput struct {
	Body PlaceSuggestionList
}

type PlaceSuggestionsInput struct {
	Input string `query:"input" maxLength:"300" doc:"What the user has typed so far"`
}
