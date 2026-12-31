package handler

import (
	"time"

	"github.com/tahminator/forthepeople/apps/spot/internal/domain"
)

type SpotifyAccount struct {
	ID          string    `json:"id" doc:"Spotify user ID"`
	DisplayName string    `json:"displayName"`
	ConnectedAt time.Time `json:"connectedAt"`
}

type SpotifyStatus struct {
	Account *SpotifyAccount `json:"account,omitempty" doc:"Missing until a Spotify account is connected"`
}

type SpotifyToken struct {
	AccessToken string    `json:"accessToken" doc:"Short-lived Spotify access token for the browser player and the Web API"`
	ExpiresAt   time.Time `json:"expiresAt"`
}

type SpotifyStatusOutput struct {
	Body SpotifyStatus
}

type SpotifyTokenInput struct {
	App string `header:"X-Spot-App" maxLength:"32" doc:"desktop when the desktop app asks"`
}

type SpotifyTokenOutput struct {
	CacheControl string `header:"Cache-Control"`
	Body         SpotifyToken
}

func newSpotifyAccount(connection domain.Connection) *SpotifyAccount {
	return &SpotifyAccount{
		ID:          connection.SpotifyUserID,
		DisplayName: connection.DisplayName,
		ConnectedAt: connection.UpdatedAt,
	}
}
