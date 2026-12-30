package dhl

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/internal/secret"
)

func TestStatusReadsTheShipment(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/track/shipments" || r.URL.Query().Get("trackingNumber") != "3318810025" || r.Header.Get("DHL-API-Key") != "shh" {
			t.Errorf("request = %s, key = %q", r.URL, r.Header.Get("DHL-API-Key"))
		}

		_, _ = w.Write([]byte(`{"shipments":[{
			"status":{"statusCode":"transit","status":"Shipment is out with courier for delivery","description":"With delivery courier"},
			"estimatedTimeOfDelivery":"2026-12-31T00:00:00Z",
			"events":[
				{"timestamp":"2026-12-28T19:30:00","statusCode":"transit","description":"Processed","location":{"address":{"addressLocality":"CINCINNATI","countryCode":"US"}}},
				{"timestamp":"2026-12-30T09:10:00Z","statusCode":"transit","status":"With delivery courier"}
			]}]}`))
	}))
	t.Cleanup(server.Close)

	client := NewClient(server.Client(), secret.New("shh"))
	client.baseURL = server.URL

	status, err := client.Status(t.Context(), "3318810025")
	if err != nil {
		t.Fatal(err)
	}

	if status.Stage != domain.PackageStageOut || status.EstimatedOn != "2026-12-31" || len(status.Events) != 2 {
		t.Fatalf("status = %+v", status)
	}

	if status.Events[0].Description != "With delivery courier" || status.Events[1].Location != "CINCINNATI, US" {
		t.Fatalf("events = %+v", status.Events)
	}
}
