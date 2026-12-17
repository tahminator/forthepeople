package pushsub

import (
	"context"
	"encoding/json"
	"errors"
	"maps"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
	"uuid"

	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/push"
	"github.com/tahminator/forthepeople/internal/ratelimit"
	"github.com/tahminator/forthepeople/internal/telemetry"
)

type fakePushSubscriptions struct {
	Store
	subscriptions []Subscription
	listErr       error
	lists         int
	upserted      []Subscription
	deleted       []string
	marked        map[uuid.UUID]time.Time
}

func (f *fakePushSubscriptions) Upsert(_ context.Context, _ uuid.UUID, subscription Subscription) error {
	f.upserted = append(f.upserted, subscription)

	return nil
}

func (f *fakePushSubscriptions) ListByUser(context.Context, uuid.UUID) ([]Subscription, error) {
	f.lists++

	return f.subscriptions, f.listErr
}

func (f *fakePushSubscriptions) DeleteByEndpoint(_ context.Context, endpoint string) error {
	f.deleted = append(f.deleted, endpoint)

	return nil
}

func (f *fakePushSubscriptions) MarkSuccess(_ context.Context, id uuid.UUID, at time.Time) error {
	f.marked[id] = at

	return nil
}

type sentPush struct {
	endpoint    string
	payload     []byte
	ctxErr      error
	hasDeadline bool
}

type fakePushSender struct {
	mu   sync.Mutex
	errs map[string]error
	sent []sentPush
}

func (f *fakePushSender) Send(ctx context.Context, target push.Target, payload []byte) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	_, hasDeadline := ctx.Deadline()
	f.sent = append(f.sent, sentPush{endpoint: target.Endpoint, payload: payload, ctxErr: ctx.Err(), hasDeadline: hasDeadline})

	return f.errs[target.Endpoint]
}

func (f *fakePushSender) sentCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()

	return len(f.sent)
}

type pushRecorder struct {
	telemetry.Noop
	outcomes chan telemetry.PushOutcome
}

func (r *pushRecorder) PushSent(outcome telemetry.PushOutcome) {
	r.outcomes <- outcome
}

type pushTestLimits struct {
	ratelimit.Store
	hits    int
	scopes  []ratelimit.Scope
	keys    []string
	windows []time.Duration
}

func (f *pushTestLimits) Hit(_ context.Context, scope ratelimit.Scope, key string, window time.Duration) (ratelimit.Hit, error) {
	f.hits++
	f.scopes = append(f.scopes, scope)
	f.keys = append(f.keys, key)
	f.windows = append(f.windows, window)

	return ratelimit.Hit{Hits: f.hits, RetryAfter: 42 * time.Second}, nil
}

func (f *pushTestLimits) DeleteExpired(context.Context) error {
	return nil
}

type pushFixture struct {
	service       *Service
	subscriptions *fakePushSubscriptions
	sender        *fakePushSender
	recorder      *pushRecorder
	limits        *pushTestLimits
	waits         chan time.Duration
	timer         chan time.Time
}

func newPushFixture(enabled bool, subscriptions ...Subscription) *pushFixture {
	f := &pushFixture{
		subscriptions: &fakePushSubscriptions{subscriptions: subscriptions, marked: map[uuid.UUID]time.Time{}},
		sender:        &fakePushSender{errs: map[string]error{}},
		recorder:      &pushRecorder{outcomes: make(chan telemetry.PushOutcome, 8)},
		limits:        &pushTestLimits{},
		waits:         make(chan time.Duration, 1),
		timer:         make(chan time.Time),
	}

	f.service = NewService(f.subscriptions, f.sender, Config{Enabled: enabled, PublicKey: "BPublic", TestTitle: "app", TestURL: "/settings"}, ratelimit.NewLimiter(f.limits), f.recorder)
	f.service.now = fixedClock
	f.service.after = func(d time.Duration) <-chan time.Time {
		f.waits <- d

		return f.timer
	}

	return f
}

func (f *pushFixture) awaitOutcomes(t *testing.T, n int) []telemetry.PushOutcome {
	t.Helper()

	outcomes := make([]telemetry.PushOutcome, 0, n)

	for range n {
		select {
		case outcome := <-f.recorder.outcomes:
			outcomes = append(outcomes, outcome)
		case <-t.Context().Done():
			t.Fatalf("got %d push outcomes, want %d", len(outcomes), n)
		}
	}

	return outcomes
}

var testPushMessage = Message{Title: "app", Body: "Test notification", Tag: "test", URL: "/settings"}

func newPushSubscription(endpoint string) Subscription {
	return Subscription{ID: uuid.New(), Endpoint: endpoint, P256DH: "p256dh", Auth: "auth"}
}

func TestPushSendToUserHandlesEveryOutcome(t *testing.T) {
	ok := newPushSubscription("https://push.example.com/ok")
	gone := newPushSubscription("https://push.example.com/gone")
	failing := newPushSubscription("https://push.example.com/failing")
	f := newPushFixture(true, ok, gone, failing)
	f.sender.errs[gone.Endpoint] = errors.Join(errors.New("push service returned 410"), push.ErrGone)
	f.sender.errs[failing.Endpoint] = errors.New("push service returned 500")
	message := Message{Title: "Over budget", Body: "Food and drink: $512.40 of $500.00 this month", Tag: "budget-1", URL: "/budgets"}

	if err := f.service.SendToUser(t.Context(), uuid.New(), message); err != nil {
		t.Fatalf("SendToUser: %v", err)
	}

	outcomes := f.awaitOutcomes(t, 3)
	want := []telemetry.PushOutcome{telemetry.PushOutcomeSuccess, telemetry.PushOutcomeGone, telemetry.PushOutcomeError}

	if !slices.Equal(outcomes, want) {
		t.Errorf("outcomes = %v, want %v", outcomes, want)
	}

	if !slices.Equal(f.subscriptions.deleted, []string{gone.Endpoint}) {
		t.Errorf("deleted = %v, want only %q", f.subscriptions.deleted, gone.Endpoint)
	}

	if len(f.subscriptions.marked) != 1 || !f.subscriptions.marked[ok.ID].Equal(fixedNow) {
		t.Errorf("marked = %v, want only %s at %s", f.subscriptions.marked, ok.ID, fixedNow)
	}

	for _, sent := range f.sender.sent {
		var payload map[string]string

		if err := json.Unmarshal(sent.payload, &payload); err != nil {
			t.Fatalf("payload %q: %v", sent.payload, err)
		}

		wantPayload := map[string]string{"title": message.Title, "body": message.Body, "tag": message.Tag, "url": message.URL}

		if !maps.Equal(payload, wantPayload) {
			t.Errorf("payload = %v, want %v", payload, wantPayload)
		}
	}
}

func TestPushSendToUserReturnsListError(t *testing.T) {
	f := newPushFixture(true)
	f.subscriptions.listErr = errors.New("database down")

	err := f.service.SendToUser(t.Context(), uuid.New(), testPushMessage)
	if !errors.Is(err, f.subscriptions.listErr) {
		t.Errorf("SendToUser error = %v, want %v", err, f.subscriptions.listErr)
	}
}

func TestPushDisabledSendsNothing(t *testing.T) {
	f := newPushFixture(false, newPushSubscription("https://push.example.com/a"))

	if err := f.service.SendToUser(t.Context(), uuid.New(), testPushMessage); err != nil {
		t.Fatalf("SendToUser: %v", err)
	}

	if err := f.service.Subscribe(t.Context(), uuid.New(), newPushSubscription("https://push.example.com/b")); !errors.Is(err, errs.ErrConflict) {
		t.Errorf("Subscribe error = %v, want ErrConflict", err)
	}

	if f.subscriptions.lists != 0 || f.sender.sentCount() != 0 || len(f.subscriptions.upserted) != 0 {
		t.Errorf("lists %d, sent %d, upserted %d; want nothing", f.subscriptions.lists, f.sender.sentCount(), len(f.subscriptions.upserted))
	}
}

func TestPushScheduleTestSendsAfterTimerDespiteCancelledRequest(t *testing.T) {
	subscriptions := []Subscription{newPushSubscription("https://push.example.com/a"), newPushSubscription("https://push.example.com/b")}
	f := newPushFixture(true, subscriptions...)
	ctx, cancel := context.WithCancel(t.Context())

	sendAt, err := f.service.ScheduleTest(ctx, uuid.New())
	if err != nil {
		t.Fatalf("ScheduleTest: %v", err)
	}

	cancel()

	if want := fixedNow.Add(10 * time.Second); !sendAt.Equal(want) {
		t.Errorf("sendAt = %s, want %s", sendAt, want)
	}

	if wait := <-f.waits; wait != 10*time.Second {
		t.Errorf("waited %s, want 10s", wait)
	}

	if sent := f.sender.sentCount(); sent != 0 {
		t.Fatalf("sent %d pushes before the timer fired, want 0", sent)
	}

	f.timer <- fixedNow.Add(10 * time.Second)
	f.awaitOutcomes(t, len(subscriptions))

	for _, sent := range f.sender.sent {
		if sent.ctxErr != nil || !sent.hasDeadline {
			t.Errorf("send to %s: ctx err %v, deadline %v; want live context with a deadline", sent.endpoint, sent.ctxErr, sent.hasDeadline)
		}

		var payload map[string]string

		if err := json.Unmarshal(sent.payload, &payload); err != nil || payload["title"] != "app" || payload["tag"] != "test" {
			t.Errorf("payload = %s, want the test message", sent.payload)
		}
	}
}

func TestPushScheduleTestThrottlesSecondCall(t *testing.T) {
	f := newPushFixture(true, newPushSubscription("https://push.example.com/a"))
	userID := uuid.New()

	if _, err := f.service.ScheduleTest(t.Context(), userID); err != nil {
		t.Fatalf("first ScheduleTest: %v", err)
	}

	<-f.waits
	f.timer <- fixedNow
	f.awaitOutcomes(t, 1)

	_, err := f.service.ScheduleTest(t.Context(), userID)

	var throttled *errs.ThrottledError

	if !errors.As(err, &throttled) || throttled.RetryAfter != 42*time.Second {
		t.Fatalf("second ScheduleTest error = %v, want ThrottledError retrying after 42s", err)
	}

	for i := range f.limits.hits {
		if f.limits.scopes[i] != scopePushTest || f.limits.keys[i] != userID.String() || f.limits.windows[i] != time.Minute {
			t.Errorf("hit %d = (%s, %s, %s), want (push_test, %s, 1m)", i, f.limits.scopes[i], f.limits.keys[i], f.limits.windows[i], userID)
		}
	}

	if sent := f.sender.sentCount(); sent != 1 {
		t.Errorf("sent %d pushes, want 1", sent)
	}
}

func TestPushScheduleTestConflictsWithoutStampingCooldown(t *testing.T) {
	tests := []struct {
		name    string
		fixture *pushFixture
	}{
		{name: "push disabled", fixture: newPushFixture(false, newPushSubscription("https://push.example.com/a"))},
		{name: "no subscriptions", fixture: newPushFixture(true)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := tt.fixture.service.ScheduleTest(t.Context(), uuid.New())

			if !errors.Is(err, errs.ErrConflict) {
				t.Errorf("ScheduleTest error = %v, want ErrConflict", err)
			}

			if tt.fixture.limits.hits != 0 {
				t.Errorf("cooldown stamped %d times, want 0", tt.fixture.limits.hits)
			}
		})
	}
}

func TestPushPayloadOmitsBadgeWhenUnset(t *testing.T) {
	f := newPushFixture(true, newPushSubscription("https://push.example.com/a"))

	if err := f.service.SendToUser(t.Context(), uuid.New(), Message{Title: "t", Body: "b", Tag: "x", URL: "/"}); err != nil {
		t.Fatalf("SendToUser: %v", err)
	}

	if strings.Contains(string(f.sender.sent[0].payload), "badge") {
		t.Errorf("payload %s includes a badge", f.sender.sent[0].payload)
	}
}

var fixedNow = time.Date(2026, time.March, 14, 9, 30, 0, 0, time.UTC)

func fixedClock() time.Time {
	return fixedNow
}
