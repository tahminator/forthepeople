package google

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync"
	"testing"

	"google.golang.org/api/option"
)

func init() {
	retryBaseWait = 0
}

type recorded struct {
	method string
	path   string
	query  map[string][]string
	body   []byte
}

type fakeGoogle struct {
	mu       sync.Mutex
	mux      *http.ServeMux
	requests []recorded
}

func newFakeGoogle() *fakeGoogle {
	return &fakeGoogle{mux: http.NewServeMux()}
}

func (f *fakeGoogle) handle(pattern string, handler http.HandlerFunc) {
	f.mux.HandleFunc(pattern, handler)
}

func (f *fakeGoogle) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)

	f.mu.Lock()
	f.requests = append(f.requests, recorded{method: r.Method, path: r.URL.Path, query: r.URL.Query(), body: body})
	f.mu.Unlock()

	f.mux.ServeHTTP(w, r)
}

func (f *fakeGoogle) find(method, path string) []recorded {
	f.mu.Lock()
	defer f.mu.Unlock()

	var found []recorded

	for _, request := range f.requests {
		if request.method == method && request.path == path {
			found = append(found, request)
		}
	}

	return found
}

func (f *fakeGoogle) provider(t *testing.T) *Provider {
	t.Helper()

	server := httptest.NewServer(f)
	t.Cleanup(server.Close)

	return &Provider{
		options:   []option.ClientOption{option.WithEndpoint(server.URL + "/"), option.WithHTTPClient(server.Client())},
		requestID: func() string { return "request-1" },
	}
}

func (r recorded) param(name string) string {
	values := r.query[name]
	if len(values) == 0 {
		return ""
	}

	return values[0]
}

func (r recorded) has(name string) bool {
	_, ok := r.query[name]

	return ok
}

func (r recorded) json(t *testing.T) map[string]any {
	t.Helper()

	var body map[string]any

	if err := json.Unmarshal(r.body, &body); err != nil {
		t.Fatalf("decode body %q: %v", r.body, err)
	}

	return body
}

func writeJSON(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(value)
}

func writeStatus(code int) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(code)
		_, _ = w.Write([]byte(`{"error":{"code":` + strconv.Itoa(code) + `,"message":"fake"}}`))
	}
}

func writeReason(code int, reason string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(code)
		_, _ = w.Write([]byte(`{"error":{"code":` + strconv.Itoa(code) + `,"message":"fake","errors":[{"reason":"` + reason + `"}]}}`))
	}
}
