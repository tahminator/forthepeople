package google

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/tahminator/forthepeople/internal/secret"
)

func TestSuggestMapsPredictions(t *testing.T) {
	var seen autocompleteRequest
	var key string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key = r.Header.Get("X-Goog-Api-Key")

		if err := json.NewDecoder(r.Body).Decode(&seen); err != nil {
			t.Errorf("decode request: %v", err)
		}

		_, _ = w.Write([]byte(`{"suggestions":[
			{"placePrediction":{"text":{"text":"480 Atlantic Ave, Brooklyn, NY, USA"},"structuredFormat":{"mainText":{"text":"480 Atlantic Ave"},"secondaryText":{"text":"Brooklyn, NY, USA"}}}},
			{"queryPrediction":{"text":{"text":"atlantic ave pizza"}}}
		]}`))
	}))
	t.Cleanup(server.Close)

	places := NewPlaces(server.Client(), secret.New("test-key"))
	places.endpoint = server.URL

	got, err := places.Suggest(context.Background(), "480 Atl")
	if err != nil {
		t.Fatal(err)
	}

	if key != "test-key" || seen.Input != "480 Atl" {
		t.Fatalf("key = %q, request = %+v", key, seen)
	}

	if len(got) != 1 || got[0].Text != "480 Atlantic Ave, Brooklyn, NY, USA" || got[0].MainText != "480 Atlantic Ave" || got[0].SecondaryText != "Brooklyn, NY, USA" {
		t.Fatalf("got = %+v", got)
	}
}

func TestSuggestReportsErrors(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusForbidden)
	}))
	t.Cleanup(server.Close)

	places := NewPlaces(server.Client(), secret.New("test-key"))
	places.endpoint = server.URL

	if _, err := places.Suggest(context.Background(), "480 Atl"); err == nil {
		t.Fatal("want an error")
	}
}
