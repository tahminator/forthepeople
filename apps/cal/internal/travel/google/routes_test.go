package google

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/tahminator/forthepeople/apps/cal/internal/domain"
	"github.com/tahminator/forthepeople/apps/cal/internal/travel"
	"github.com/tahminator/forthepeople/internal/secret"
)

func testRoutes(t *testing.T, status int, response string, seen *routesRequest, headers *http.Header) *Routes {
	t.Helper()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*headers = r.Header.Clone()

		if err := json.NewDecoder(r.Body).Decode(seen); err != nil {
			t.Errorf("decode request: %v", err)
		}

		w.WriteHeader(status)
		_, _ = w.Write([]byte(response))
	}))
	t.Cleanup(server.Close)

	routes := NewRoutes(server.Client(), secret.New("test-key"))
	routes.endpoint = server.URL

	return routes
}

func TestDurationSendsModeAndArrivalTime(t *testing.T) {
	arrive := time.Date(2026, time.December, 18, 0, 30, 0, 0, time.UTC)

	tests := []struct {
		mode        domain.TravelMode
		travelMode  string
		arrival     string
		allowed     []string
		routingPref string
	}{
		{mode: domain.TravelModeSubway, travelMode: "TRANSIT", arrival: "2026-12-18T00:30:00Z", allowed: []string{"SUBWAY"}},
		{mode: domain.TravelModeTransit, travelMode: "TRANSIT", arrival: "2026-12-18T00:30:00Z"},
		{mode: domain.TravelModeDrive, travelMode: "DRIVE", routingPref: "TRAFFIC_AWARE"},
		{mode: domain.TravelModeWalk, travelMode: "WALK"},
		{mode: domain.TravelModeBike, travelMode: "BICYCLE"},
	}

	for _, tt := range tests {
		t.Run(string(tt.mode), func(t *testing.T) {
			var seen routesRequest
			var headers http.Header
			routes := testRoutes(t, http.StatusOK, `{"routes":[{"duration":"1930s"}]}`, &seen, &headers)

			got, err := routes.Duration(context.Background(), travel.Request{
				Origin:      "1 Main St, Brooklyn",
				Destination: "205 E Houston St",
				Mode:        tt.mode,
				ArriveBy:    arrive,
			})
			if err != nil {
				t.Fatal(err)
			}

			if got != 1930*time.Second {
				t.Fatalf("duration = %v", got)
			}

			if headers.Get("X-Goog-Api-Key") != "test-key" || headers.Get("X-Goog-FieldMask") != routesFieldMask {
				t.Fatalf("headers = %v", headers)
			}

			if seen.Origin.Address != "1 Main St, Brooklyn" || seen.Destination.Address != "205 E Houston St" {
				t.Fatalf("waypoints = %+v", seen)
			}

			if seen.TravelMode != tt.travelMode || seen.ArrivalTime != tt.arrival || seen.RoutingPreference != tt.routingPref {
				t.Fatalf("request = %+v", seen)
			}

			var allowed []string
			if seen.TransitPreferences != nil {
				allowed = seen.TransitPreferences.AllowedTravelModes
			}

			if len(allowed) != len(tt.allowed) || len(allowed) > 0 && allowed[0] != tt.allowed[0] {
				t.Fatalf("allowed = %v, want %v", allowed, tt.allowed)
			}
		})
	}
}

func TestDurationErrors(t *testing.T) {
	tests := []struct {
		name     string
		status   int
		response string
		noRoute  bool
	}{
		{name: "empty response", status: http.StatusOK, response: `{}`, noRoute: true},
		{name: "bad key", status: http.StatusForbidden, response: `{"error":{"status":"PERMISSION_DENIED"}}`},
		{name: "bad duration", status: http.StatusOK, response: `{"routes":[{"duration":"soon"}]}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var seen routesRequest
			var headers http.Header
			routes := testRoutes(t, tt.status, tt.response, &seen, &headers)

			_, err := routes.Duration(context.Background(), travel.Request{Origin: "a", Destination: "b", Mode: domain.TravelModeWalk})
			if err == nil {
				t.Fatal("want an error")
			}

			if errors.Is(err, travel.ErrNoRoute) != tt.noRoute {
				t.Fatalf("err = %v, no route = %v", err, tt.noRoute)
			}
		})
	}
}
