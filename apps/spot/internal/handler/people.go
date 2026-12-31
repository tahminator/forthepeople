package handler

import (
	"context"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/tahminator/forthepeople/apps/spot/internal/domain"
	"github.com/tahminator/forthepeople/apps/spot/internal/service"
	"github.com/tahminator/forthepeople/internal/httpkit"
)

type PeopleHandler struct {
	people *service.PeopleService
}

type SpotifyPerson struct {
	ID          string     `json:"id" doc:"Spotify user ID"`
	DisplayName string     `json:"displayName"`
	Email       *string    `json:"email,omitempty" doc:"Their spot account, missing for people counted before the desktop app needed one"`
	WebSeenAt   *time.Time `json:"webSeenAt,omitempty" doc:"Last Spotify sign-in on the web app"`
	MacSeenAt   *time.Time `json:"macSeenAt,omitempty" doc:"Last time the desktop app was used"`
}

type SpotifyPeople struct {
	Limit  int             `json:"limit" doc:"People Spotify allows on one Client ID in development mode"`
	People []SpotifyPerson `json:"people" nullable:"false"`
}

type SpotifyPeopleOutput struct {
	Body SpotifyPeople
}

type SpotifyPersonInput struct {
	SpotifyUserID string `path:"spotifyUserId" maxLength:"256"`
}

func NewPeopleHandler(people *service.PeopleService) *PeopleHandler {
	return &PeopleHandler{people: people}
}

func (h *PeopleHandler) RegisterAdmin(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "list-spotify-people",
		Method:      http.MethodGet,
		Path:        "/spotify-people",
		Summary:     "Everyone who has signed in with spot's Spotify Client ID",
		Tags:        []string{"admin"},
		Security:    httpkit.CookieAuth,
	}, h.list)

	huma.Register(api, huma.Operation{
		OperationID:   "remove-spotify-person",
		Method:        http.MethodDelete,
		Path:          "/spotify-people/{spotifyUserId}",
		Summary:       "Stop counting a person",
		Tags:          []string{"admin"},
		Security:      httpkit.CookieAuth,
		DefaultStatus: http.StatusNoContent,
	}, h.remove)
}

func (h *PeopleHandler) list(ctx context.Context, _ *struct{}) (*SpotifyPeopleOutput, error) {
	people, err := h.people.List(ctx)
	if err != nil {
		return nil, problem(ctx, err)
	}

	body := SpotifyPeople{Limit: domain.SpotifyPeopleLimit, People: make([]SpotifyPerson, 0, len(people))}

	for _, person := range people {
		body.People = append(body.People, SpotifyPerson{
			ID:          person.SpotifyUserID,
			DisplayName: person.DisplayName,
			Email:       person.Email,
			WebSeenAt:   person.WebSeenAt,
			MacSeenAt:   person.MacSeenAt,
		})
	}

	return &SpotifyPeopleOutput{Body: body}, nil
}

func (h *PeopleHandler) remove(ctx context.Context, input *SpotifyPersonInput) (*struct{}, error) {
	if err := h.people.Remove(ctx, input.SpotifyUserID); err != nil {
		return nil, problem(ctx, err)
	}

	return nil, nil
}
