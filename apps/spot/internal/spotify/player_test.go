package spotify

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

const testTrack = "spotify:track:4cOdK2wGLETKBW3PvgPWqT"

type staticToken string

func (s staticToken) AccessToken() (string, error) {
	return string(s), nil
}

func TestParseTrack(t *testing.T) {
	tests := map[string]string{
		testTrack:               testTrack,
		"\n" + testTrack + "\n": testTrack,
		"https://open.spotify.com/track/4cOdK2wGLETKBW3PvgPWqT":              testTrack,
		"https://open.spotify.com/intl-de/track/4cOdK2wGLETKBW3PvgPWqT?si=1": testTrack,
		"https://open.spotify.com/album/4cOdK2wGLETKBW3PvgPWqT":              "",
		"https://example.com/track/4cOdK2wGLETKBW3PvgPWqT":                   "",
		"": "",
	}

	for link, want := range tests {
		t.Run(link, func(t *testing.T) {
			got, err := ParseTrack(link)
			if got != want || (err == nil) != (want != "") {
				t.Fatalf("ParseTrack(%q) = %q, %v, want %q", link, got, err, want)
			}
		})
	}
}

func TestPlay(t *testing.T) {
	tests := map[string]struct {
		statuses   []int
		wantCalls  int
		wantStatus int
	}{
		"plays":                          {statuses: []int{204}, wantCalls: 1},
		"waits for a new device":         {statuses: []int{404, 404, 204}, wantCalls: 3},
		"gives up on a missing device":   {statuses: []int{404, 404, 404, 404, 204}, wantCalls: 4, wantStatus: 404},
		"does not retry without Premium": {statuses: []int{403, 204}, wantCalls: 1, wantStatus: 403},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			calls := 0

			api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				body, _ := io.ReadAll(r.Body)

				if r.Method != http.MethodPut || r.URL.String() != "/me/player/play?device_id=mac" ||
					r.Header.Get("Authorization") != "Bearer token" || string(body) != `{"uris":["`+testTrack+`"]}` {
					t.Errorf("unexpected request %s %s %s", r.Method, r.URL, body)
				}

				w.WriteHeader(test.statuses[calls])
				calls++

				_, _ = io.WriteString(w, `{"error":{"message":"No","reason":"PREMIUM_REQUIRED"}}`)
			}))
			defer api.Close()

			err := NewPlayer(api.URL, staticToken("token"), 0).Play(t.Context(), "mac", testTrack)

			if calls != test.wantCalls {
				t.Fatalf("called Spotify %d times, want %d", calls, test.wantCalls)
			}

			var apiErr *APIError
			if test.wantStatus == 0 {
				if err != nil {
					t.Fatal(err)
				}
			} else if !errors.As(err, &apiErr) || apiErr.Status != test.wantStatus || apiErr.Message != "No (PREMIUM_REQUIRED)" {
				t.Fatalf("Play() = %v, want status %d with Spotify's reason", err, test.wantStatus)
			}
		})
	}
}
