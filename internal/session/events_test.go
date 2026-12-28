package session

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
	"uuid"

	"github.com/tahminator/forthepeople/internal/identity"
)

type fakeOpener struct {
	event identity.Event
	err   error
}

func (f fakeOpener) OpenEvent(context.Context, string, string, []byte) (identity.Event, error) {
	return f.event, f.err
}

type accountEvents struct {
	mu       sync.Mutex
	removing chan struct{}
	release  chan struct{}
	failures int
	removed  []string
	admins   map[string]bool
}

func (a *accountEvents) RemoveByEmail(_ context.Context, email string) error {
	if a.removing != nil {
		a.removing <- struct{}{}
		<-a.release
	}

	a.mu.Lock()
	defer a.mu.Unlock()

	if a.failures > 0 {
		a.failures--

		return errors.New("database unavailable")
	}

	a.removed = append(a.removed, email)

	return nil
}

type appliedEvents struct {
	mu        sync.Mutex
	locks     map[uuid.UUID]*sync.Mutex
	at        map[uuid.UUID]time.Time
	now       func() time.Time
	pruned    []time.Time
	contended chan struct{}
}

func newAppliedEvents() *appliedEvents {
	return &appliedEvents{locks: map[uuid.UUID]*sync.Mutex{}, at: map[uuid.UUID]time.Time{}, now: fixedClock, contended: make(chan struct{}, 1)}
}

func (f *appliedEvents) Apply(ctx context.Context, id uuid.UUID, apply func(ctx context.Context) error) (bool, error) {
	f.mu.Lock()
	lock, ok := f.locks[id]
	if !ok {
		lock = &sync.Mutex{}
		f.locks[id] = lock
	}
	f.mu.Unlock()

	if !lock.TryLock() {
		f.contended <- struct{}{}
		lock.Lock()
	}

	defer lock.Unlock()

	f.mu.Lock()
	_, done := f.at[id]
	f.mu.Unlock()

	if done {
		return false, nil
	}

	if err := apply(ctx); err != nil {
		return false, err
	}

	f.mu.Lock()
	f.at[id] = f.now()
	f.mu.Unlock()

	return true, nil
}

func (f *appliedEvents) Prune(_ context.Context, before time.Time) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.pruned = append(f.pruned, before)

	for id, at := range f.at {
		if at.Before(before) {
			delete(f.at, id)
		}
	}

	return nil
}

func (a *accountEvents) SetAdmin(_ context.Context, email string, isAdmin bool) error {
	a.admins[email] = isAdmin

	return nil
}

func postEvent(t *testing.T, handler *SSOHandler) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/auth/events", strings.NewReader(`{}`))
	rec := httptest.NewRecorder()
	handler.Events(rec, req)

	return rec
}

func TestEvents(t *testing.T) {
	authSessionID := uuid.New()
	email := "ada@example.com"
	isAdmin := true

	tests := []struct {
		name        string
		opener      fakeOpener
		status      int
		wantEnded   []uuid.UUID
		wantRemoved []string
		wantAdmins  map[string]bool
	}{
		{name: "logout ends the sessions it started", opener: fakeOpener{event: identity.Event{ID: uuid.New(), Kind: "logout", SessionID: &authSessionID}}, status: http.StatusNoContent, wantEnded: []uuid.UUID{authSessionID}},
		{name: "access removed deletes the account", opener: fakeOpener{event: identity.Event{ID: uuid.New(), Kind: "access_removed", Email: &email}}, status: http.StatusNoContent, wantRemoved: []string{email}},
		{name: "access updated changes admin", opener: fakeOpener{event: identity.Event{ID: uuid.New(), Kind: "access_updated", Email: &email, IsAdmin: &isAdmin}}, status: http.StatusNoContent, wantAdmins: map[string]bool{email: true}},
		{name: "a bad or expired signature is refused", opener: fakeOpener{err: identity.ErrBadEvent}, status: http.StatusUnauthorized},
		{name: "keys that can't be fetched ask auth to retry", opener: fakeOpener{err: identity.ErrSSORejected}, status: http.StatusServiceUnavailable},
		{name: "an unknown kind is refused", opener: fakeOpener{event: identity.Event{ID: uuid.New(), Kind: "delete_everything"}}, status: http.StatusBadRequest},
		{name: "an incomplete event is refused", opener: fakeOpener{event: identity.Event{ID: uuid.New(), Kind: "access_updated", Email: &email}}, status: http.StatusBadRequest},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var ended []uuid.UUID
			sessions := &fakeSessions{deleteByAuthSession: func(_ context.Context, id uuid.UUID) error {
				ended = append(ended, id)

				return nil
			}}
			accounts := &accountEvents{admins: map[string]bool{}}

			rec := postEvent(t, NewSSOHandler(tt.opener, sessions, newAppliedEvents(), accounts, "https://auth.example.com"))

			if rec.Code != tt.status {
				t.Fatalf("status = %d, want %d; body %s", rec.Code, tt.status, rec.Body.String())
			}

			if !slices.Equal(ended, tt.wantEnded) || !slices.Equal(accounts.removed, tt.wantRemoved) {
				t.Errorf("ended %v and removed %v, want %v and %v", ended, accounts.removed, tt.wantEnded, tt.wantRemoved)
			}

			if len(accounts.admins) != len(tt.wantAdmins) || accounts.admins[email] != tt.wantAdmins[email] {
				t.Errorf("admins = %v, want %v", accounts.admins, tt.wantAdmins)
			}
		})
	}
}

func TestEventsIgnoresAReplayAfterARestart(t *testing.T) {
	email := "ada@example.com"
	opener := fakeOpener{event: identity.Event{ID: uuid.New(), Kind: "access_removed", Email: &email}}
	accounts := &accountEvents{admins: map[string]bool{}}
	applied := newAppliedEvents()

	for range 2 {
		restarted := NewSSOHandler(opener, &fakeSessions{}, applied, accounts, "")
		restarted.now = fixedClock

		if rec := postEvent(t, restarted); rec.Code != http.StatusNoContent {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusNoContent)
		}
	}

	if len(accounts.removed) != 1 {
		t.Errorf("applied %d times, want once; a replay is acknowledged without applying it", len(accounts.removed))
	}

	if want := []time.Time{fixedNow.Add(-2 * identity.EventMaxAge)}; !slices.Equal(applied.pruned, want) {
		t.Errorf("pruned before %v, want IDs kept for twice the accepted age", applied.pruned)
	}
}

func TestEventsAppliesOverlappingDuplicatesOnce(t *testing.T) {
	email := "ada@example.com"
	opener := fakeOpener{event: identity.Event{ID: uuid.New(), Kind: "access_removed", Email: &email}}
	accounts := &accountEvents{admins: map[string]bool{}, removing: make(chan struct{}, 2), release: make(chan struct{})}
	applied := newAppliedEvents()
	handler := NewSSOHandler(opener, &fakeSessions{}, applied, accounts, "")
	handler.now = fixedClock

	codes := make(chan int, 2)
	post := func() {
		codes <- postEvent(t, handler).Code
	}

	go post()
	<-accounts.removing

	go post()
	<-applied.contended
	close(accounts.release)

	for range 2 {
		if code := <-codes; code != http.StatusNoContent {
			t.Errorf("status = %d, want %d", code, http.StatusNoContent)
		}
	}

	if len(accounts.removed) != 1 {
		t.Errorf("applied %d times, want once", len(accounts.removed))
	}
}

func TestEventsRetriesAnEventThatFailedToApply(t *testing.T) {
	email := "ada@example.com"
	opener := fakeOpener{event: identity.Event{ID: uuid.New(), Kind: "access_removed", Email: &email}}
	accounts := &accountEvents{admins: map[string]bool{}, failures: 1}
	handler := NewSSOHandler(opener, &fakeSessions{}, newAppliedEvents(), accounts, "")

	if rec := postEvent(t, handler); rec.Code != http.StatusInternalServerError {
		t.Fatalf("first status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}

	if rec := postEvent(t, handler); rec.Code != http.StatusNoContent {
		t.Fatalf("retry status = %d, want %d", rec.Code, http.StatusNoContent)
	}

	if len(accounts.removed) != 1 {
		t.Errorf("applied %d times, want once after the retry", len(accounts.removed))
	}
}

func TestPagesThatMovedToTheSignInService(t *testing.T) {
	handler := NewSSOHandler(fakeOpener{}, nil, nil, nil, "https://auth.example.com")

	for _, tt := range []struct {
		name  string
		serve http.HandlerFunc
		want  string
	}{
		{name: "people and access", serve: handler.Access, want: "https://auth.example.com/admin"},
		{name: "connected apps", serve: handler.Apps, want: "https://auth.example.com/apps"},
	} {
		rec := httptest.NewRecorder()
		tt.serve(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/auth/x", nil))

		if rec.Code != http.StatusFound || rec.Header().Get("Location") != tt.want {
			t.Errorf("%s: got %d to %q, want %s", tt.name, rec.Code, rec.Header().Get("Location"), tt.want)
		}
	}
}
