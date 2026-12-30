package ups

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/apps/eml/internal/parcel"
	"github.com/tahminator/forthepeople/internal/secret"
)

const number = "1Z999AA10123456784"

func track(t *testing.T, code int, answer string) (domain.PackageStatus, error) {
	t.Helper()

	mux := http.NewServeMux()
	mux.HandleFunc("POST /security/v1/oauth/token", func(w http.ResponseWriter, r *http.Request) {
		if id, password, ok := r.BasicAuth(); !ok || id != "id" || password != "shh" {
			t.Errorf("basic auth = %q, %v", id, ok)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"access_token":"tok","token_type":"Bearer","expires_in":"14399"}`))
	})
	mux.HandleFunc("GET /api/track/v1/details/{number}", func(w http.ResponseWriter, r *http.Request) {
		if r.PathValue("number") != number || r.Header.Get("Authorization") != "Bearer tok" || r.Header.Get("transId") == "" || r.Header.Get("transactionSrc") == "" {
			t.Errorf("request = %s %v", r.URL, r.Header)
		}

		w.WriteHeader(code)
		_, _ = w.Write([]byte(answer))
	})

	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)

	return newClient(server.Client(), server.URL, "id", secret.New("shh")).Status(t.Context(), number)
}

func TestStatusReadsThePackage(t *testing.T) {
	status, err := track(t, http.StatusOK, `{"trackResponse":{"shipment":[{"package":[{
		"trackingNumber":"1Z999AA10123456784",
		"currentStatus":{"code":"021","description":"Out For Delivery Today"},
		"deliveryDate":[{"type":"SDD","date":"20261229"},{"type":"RDD","date":"20261230"}],
		"activity":[
			{"date":"20261229","time":"071356","gmtDate":"20261229","gmtTime":"74700","location":{"address":{"city":"Wayne","stateProvince":"NJ","countryCode":"US"}},"status":{"type":"I","description":"Out For Delivery Today "}},
			{"date":"20261228","time":"210000","gmtOffset":"-05:00","status":{"type":"I","description":"Departed from Facility"}}
		]}]}]}}`)
	if err != nil {
		t.Fatal(err)
	}

	if status.Stage != domain.PackageStageOut || status.EstimatedOn != "2026-12-30" || len(status.Events) != 2 {
		t.Fatalf("status = %+v", status)
	}

	first, second := status.Events[0], status.Events[1]

	if first.Location != "Wayne, NJ, US" || !first.OccurredAt.Equal(time.Date(2026, time.December, 29, 7, 47, 0, 0, time.UTC)) {
		t.Fatalf("first event = %+v", first)
	}

	if !second.OccurredAt.Equal(time.Date(2026, time.December, 29, 2, 0, 0, 0, time.UTC)) {
		t.Fatalf("second event = %+v", second)
	}
}

func TestStatusReportsErrors(t *testing.T) {
	tests := []struct {
		name   string
		code   int
		answer string
		want   error
	}{
		{name: "not found", code: http.StatusNotFound, answer: `{}`, want: parcel.ErrNotFound},
		{name: "warning only", code: http.StatusOK, answer: `{"trackResponse":{"shipment":[{"warnings":[{"code":"TW0001"}]}]}}`, want: parcel.ErrNotFound},
		{name: "blocked", code: http.StatusForbidden, answer: `{}`, want: parcel.ErrUnavailable},
	}

	for _, tt := range tests {
		if _, err := track(t, tt.code, tt.answer); !errors.Is(err, tt.want) {
			t.Errorf("%s: err = %v, want %v", tt.name, err, tt.want)
		}
	}
}
