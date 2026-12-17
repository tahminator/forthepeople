package gmail

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync"
	"testing"

	"google.golang.org/api/option"

	"github.com/tahminator/forthepeople/apps/eml/internal/mail"
	"github.com/tahminator/forthepeople/apps/eml/internal/mail/mime"
)

type recorded struct {
	method string
	path   string
	query  map[string][]string
	body   []byte
}

type fakeGmail struct {
	mu       sync.Mutex
	mux      *http.ServeMux
	requests []recorded
}

func newFakeGmail() *fakeGmail {
	return &fakeGmail{mux: http.NewServeMux()}
}

func (f *fakeGmail) handle(pattern string, handler http.HandlerFunc) {
	f.mux.HandleFunc(pattern, handler)
}

func (f *fakeGmail) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)

	f.mu.Lock()
	f.requests = append(f.requests, recorded{method: r.Method, path: r.URL.Path, query: r.URL.Query(), body: body})
	f.mu.Unlock()

	f.mux.ServeHTTP(w, r)
}

func (f *fakeGmail) find(method, path string) []recorded {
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

func (f *fakeGmail) paths() []string {
	f.mu.Lock()
	defer f.mu.Unlock()

	paths := make([]string, 0, len(f.requests))

	for _, request := range f.requests {
		paths = append(paths, request.method+" "+request.path)
	}

	return paths
}

func (f *fakeGmail) provider(t *testing.T) *Provider {
	t.Helper()

	server := httptest.NewServer(f)
	t.Cleanup(server.Close)

	return &Provider{
		options: []option.ClientOption{option.WithEndpoint(server.URL + "/"), option.WithHTTPClient(server.Client())},
		build: func(mail.Outgoing, mime.Options) ([]byte, error) {
			return []byte("built message"), nil
		},
	}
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

type fakeSink struct {
	folders  []mail.RemoteFolder
	messages []mail.RemoteMessage
	flags    []mail.FlagChange
	deleted  []string
}

func (s *fakeSink) Folders(_ context.Context, folders []mail.RemoteFolder) error {
	s.folders = append(s.folders, folders...)

	return nil
}

func (s *fakeSink) Messages(_ context.Context, messages []mail.RemoteMessage) error {
	s.messages = append(s.messages, messages...)

	return nil
}

func (s *fakeSink) Flags(_ context.Context, changes []mail.FlagChange) error {
	s.flags = append(s.flags, changes...)

	return nil
}

func (s *fakeSink) Deleted(_ context.Context, externalIDs []string) error {
	s.deleted = append(s.deleted, externalIDs...)

	return nil
}
