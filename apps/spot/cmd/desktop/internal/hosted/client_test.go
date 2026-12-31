package hosted

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/tahminator/forthepeople/internal/secret"
)

func TestClientID(t *testing.T) {
	tests := map[string]struct {
		status  int
		body    string
		want    string
		wantErr bool
	}{
		"served":     {status: http.StatusOK, body: `{"clientId":"abc"}`, want: "abc"},
		"down":       {status: http.StatusServiceUnavailable, wantErr: true},
		"not spot":   {status: http.StatusOK, body: `<html>`, wantErr: true},
		"no ID":      {status: http.StatusOK, body: `{}`},
		"wrong path": {status: http.StatusNotFound, body: `{}`, wantErr: true},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != clientPath {
					t.Errorf("asked for %s, want %s", r.URL.Path, clientPath)
				}

				w.WriteHeader(test.status)
				_, _ = io.WriteString(w, test.body)
			}))
			defer upstream.Close()

			got, err := NewClient(upstream.URL).ClientID(t.Context())
			if got != test.want || (err != nil) != test.wantErr {
				t.Fatalf("ClientID() = %q, %v, want %q", got, err, test.want)
			}
		})
	}
}

func TestReportSignIn(t *testing.T) {
	status, body := http.StatusNoContent, ""

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sent, _ := io.ReadAll(r.Body)
		body = r.Method + r.URL.Path + string(sent)

		w.WriteHeader(status)
	}))
	defer upstream.Close()

	client := NewClient(upstream.URL)

	if err := client.ReportSignIn(t.Context(), secret.New("token")); err != nil || body != `POST/api/spotify/mac-sign-ins{"accessToken":"token"}` {
		t.Fatalf("ReportSignIn() = %v after sending %s", err, body)
	}

	status = http.StatusTooManyRequests

	if err := client.ReportSignIn(t.Context(), secret.New("token")); err == nil {
		t.Fatal("ReportSignIn() hid a refusal")
	}
}
