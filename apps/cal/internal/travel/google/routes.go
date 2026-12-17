package google

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/tahminator/forthepeople/apps/cal/internal/domain"
	"github.com/tahminator/forthepeople/apps/cal/internal/travel"
	"github.com/tahminator/forthepeople/internal/secret"
)

const (
	computeRoutesURL = "https://routes.googleapis.com/directions/v2:computeRoutes"
	routesFieldMask  = "routes.duration"
	maxErrorBody     = 4 << 10
)

var _ travel.Router = (*Routes)(nil)

type Routes struct {
	client   *http.Client
	apiKey   secret.String
	endpoint string
}

func NewRoutes(client *http.Client, apiKey secret.String) *Routes {
	return &Routes{client: client, apiKey: apiKey, endpoint: computeRoutesURL}
}

type waypoint struct {
	Address string `json:"address"`
}

type transitPreferences struct {
	AllowedTravelModes []string `json:"allowedTravelModes,omitempty"`
}

type routesRequest struct {
	Origin             waypoint            `json:"origin"`
	Destination        waypoint            `json:"destination"`
	TravelMode         string              `json:"travelMode"`
	RoutingPreference  string              `json:"routingPreference,omitempty"`
	ArrivalTime        string              `json:"arrivalTime,omitempty"`
	TransitPreferences *transitPreferences `json:"transitPreferences,omitempty"`
}

type routesResponse struct {
	Routes []struct {
		Duration string `json:"duration"`
	} `json:"routes"`
}

func (r *Routes) Duration(ctx context.Context, request travel.Request) (time.Duration, error) {
	body, err := json.Marshal(newRoutesRequest(request))
	if err != nil {
		return 0, fmt.Errorf("encode routes request: %w", err)
	}

	httpRequest, err := http.NewRequestWithContext(ctx, http.MethodPost, r.endpoint, bytes.NewReader(body))
	if err != nil {
		return 0, fmt.Errorf("build routes request: %w", err)
	}

	httpRequest.Header.Set("Content-Type", "application/json")
	httpRequest.Header.Set("X-Goog-Api-Key", r.apiKey.Reveal())
	httpRequest.Header.Set("X-Goog-FieldMask", routesFieldMask)

	response, err := r.client.Do(httpRequest)
	if err != nil {
		return 0, fmt.Errorf("call routes: %w", err)
	}
	defer func() {
		_ = response.Body.Close()
	}()

	if response.StatusCode != http.StatusOK {
		detail, _ := io.ReadAll(io.LimitReader(response.Body, maxErrorBody))

		return 0, fmt.Errorf("routes returned %d: %s", response.StatusCode, strings.TrimSpace(string(detail)))
	}

	var decoded routesResponse
	if err := json.NewDecoder(response.Body).Decode(&decoded); err != nil {
		return 0, fmt.Errorf("decode routes response: %w", err)
	}

	return firstDuration(decoded)
}

func firstDuration(decoded routesResponse) (time.Duration, error) {
	if len(decoded.Routes) == 0 || decoded.Routes[0].Duration == "" {
		return 0, travel.ErrNoRoute
	}

	duration, err := time.ParseDuration(decoded.Routes[0].Duration)
	if err != nil {
		return 0, fmt.Errorf("parse route duration %q: %w", decoded.Routes[0].Duration, err)
	}

	return duration, nil
}

func newRoutesRequest(request travel.Request) routesRequest {
	body := routesRequest{
		Origin:      waypoint{Address: request.Origin},
		Destination: waypoint{Address: request.Destination},
	}

	switch request.Mode {
	case domain.TravelModeSubway:
		body.TravelMode = "TRANSIT"
		body.ArrivalTime = request.ArriveBy.UTC().Format(time.RFC3339)
		body.TransitPreferences = &transitPreferences{AllowedTravelModes: []string{"SUBWAY"}}
	case domain.TravelModeTransit:
		body.TravelMode = "TRANSIT"
		body.ArrivalTime = request.ArriveBy.UTC().Format(time.RFC3339)
	case domain.TravelModeDrive:
		body.TravelMode = "DRIVE"
		body.RoutingPreference = "TRAFFIC_AWARE"
	case domain.TravelModeWalk:
		body.TravelMode = "WALK"
	case domain.TravelModeBike:
		body.TravelMode = "BICYCLE"
	case domain.TravelModeOff:
	}

	return body
}
