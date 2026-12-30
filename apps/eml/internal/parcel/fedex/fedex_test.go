package fedex

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/apps/eml/internal/parcel"
	"github.com/tahminator/forthepeople/internal/secret"
)

func track(t *testing.T, answer string) (domain.PackageStatus, error) {
	t.Helper()

	mux := http.NewServeMux()
	mux.HandleFunc("POST /oauth/token", func(w http.ResponseWriter, r *http.Request) {
		if r.FormValue("client_id") != "id" || r.FormValue("client_secret") != "shh" || r.FormValue("grant_type") != "client_credentials" {
			t.Errorf("token form = %v", r.Form)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"access_token":"tok","token_type":"bearer","expires_in":3599,"scope":"CXS"}`))
	})
	mux.HandleFunc("POST /track/v1/trackingnumbers", func(w http.ResponseWriter, r *http.Request) {
		var seen trackRequest

		if err := json.NewDecoder(r.Body).Decode(&seen); err != nil {
			t.Errorf("decode request: %v", err)
		}

		if r.Header.Get("Authorization") != "Bearer tok" || len(seen.TrackingInfo) != 1 || seen.TrackingInfo[0].TrackingNumberInfo.TrackingNumber != "986578788855" {
			t.Errorf("authorization = %q, request = %+v", r.Header.Get("Authorization"), seen)
		}

		_, _ = w.Write([]byte(answer))
	})

	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)

	return newClient(server.Client(), server.URL, "id", secret.New("shh")).Status(t.Context(), "986578788855")
}

func TestStatusPicksTheNewestShipment(t *testing.T) {
	status, err := track(t, `{"output":{"completeTrackResults":[{"trackResults":[
		{"latestStatusDetail":{"code":"DL","derivedCode":"DL"},"scanEvents":[{"date":"2024-01-02T10:00:00-05:00","eventDescription":"Delivered"}]},
		{"latestStatusDetail":{"code":"OD","derivedCode":"OD"},
		 "estimatedDeliveryTimeWindow":{"window":{"ends":"2026-12-29T20:00:00-05:00"}},
		 "scanEvents":[
			{"date":"2026-12-28T22:00:00-05:00","eventDescription":"Departed FedEx hub","scanLocation":{"city":"MEMPHIS","stateOrProvinceCode":"TN","countryCode":"US"}},
			{"date":"2026-12-29T08:12:00-05:00","eventDescription":"On FedEx vehicle for delivery"}
		 ]}
	]}]}}`)
	if err != nil {
		t.Fatal(err)
	}

	if status.Stage != domain.PackageStageOut || status.EstimatedOn != "2026-12-29" || len(status.Events) != 2 {
		t.Fatalf("status = %+v", status)
	}

	if status.Events[0].Description != "On FedEx vehicle for delivery" || status.Events[1].Location != "MEMPHIS, TN, US" {
		t.Fatalf("events = %+v", status.Events)
	}
}

func TestStatusReportsErrors(t *testing.T) {
	tests := []struct {
		code string
		want error
	}{
		{code: "TRACKING.TRACKINGNUMBER.NOTFOUND", want: parcel.ErrNotFound},
		{code: "TRACKING.DATA.UNAVAILABLE", want: parcel.ErrUnavailable},
	}

	for _, tt := range tests {
		_, err := track(t, `{"output":{"completeTrackResults":[{"trackResults":[{"error":{"code":"`+tt.code+`"}}]}]}}`)
		if !errors.Is(err, tt.want) {
			t.Errorf("%s: err = %v, want %v", tt.code, err, tt.want)
		}
	}
}
