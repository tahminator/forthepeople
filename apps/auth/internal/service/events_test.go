package service

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"
	"uuid"

	"github.com/tahminator/forthepeople/apps/auth/internal/domain"
	"github.com/tahminator/forthepeople/apps/auth/internal/repository"
)

type fakeEvents struct {
	repository.EventRepository
	now  func() time.Time
	rows []domain.Event
}

func newFakeEvents(now func() time.Time) *fakeEvents {
	return &fakeEvents{now: now}
}

func (f *fakeEvents) add(events ...domain.Event) []domain.Event {
	created := make([]domain.Event, 0, len(events))
	for _, event := range events {
		event.ID = uuid.New()
		event.NextAttemptAt = f.now()
		f.rows = append(f.rows, event)
		created = append(created, event)
	}

	return created
}

func (f *fakeEvents) Create(_ context.Context, events []domain.Event) ([]domain.Event, error) {
	return f.add(events...), nil
}

func (f *fakeEvents) DueApps(context.Context) ([]string, error) {
	var apps []string
	for _, event := range f.rows {
		if !event.NextAttemptAt.After(f.now()) && !slices.Contains(apps, event.App) {
			apps = append(apps, event.App)
		}
	}

	slices.Sort(apps)

	return apps, nil
}

func (f *fakeEvents) Deliver(ctx context.Context, app string, through *uuid.UUID, limit int, send repository.EventSender) error {
	for i := 0; i < len(f.rows) && limit > 0; {
		event := f.rows[i]
		if event.App != app {
			i++

			continue
		}

		if event.NextAttemptAt.After(f.now()) {
			return nil
		}

		if retryAt, failed := send(ctx, event); failed {
			f.rows[i].Attempts++
			f.rows[i].NextAttemptAt = retryAt

			return nil
		}

		f.rows = slices.Delete(f.rows, i, i+1)
		limit--

		if through != nil && event.ID == *through {
			return nil
		}
	}

	return nil
}

func (f *fakeEvents) pending() []string {
	var out []string
	for _, event := range f.rows {
		out = append(out, describeEvent(event))
	}

	return out
}

type fakeNotifier struct {
	down      map[string]bool
	delivered []string
}

func (f *fakeNotifier) Notify(_ context.Context, client domain.Client, event domain.Event) error {
	if f.down[client.ID] {
		return errors.New("connection refused")
	}

	f.delivered = append(f.delivered, describeEvent(event))

	return nil
}

type clock struct {
	at time.Time
}

func (c *clock) now() time.Time {
	return c.at
}

func newEventService(events *fakeEvents, notifier *fakeNotifier, c *clock) *EventService {
	service := NewEventService(events, notifier, testClients())
	service.now = c.now

	return service
}

func TestRunOnceKeepsEachAppsEventsInOrderAcrossRuns(t *testing.T) {
	c := &clock{at: fixedNow}
	events := newFakeEvents(c.now)
	events.add(
		domain.AccessRemovedEvent("cal", "ada@example.com"),
		domain.AccessUpdatedEvent("cal", "ada@example.com", true),
		domain.AccessRemovedEvent("old", "ada@example.com"),
		domain.AccessRemovedEvent("eml", "ada@example.com"),
	)
	notifier := &fakeNotifier{down: map[string]bool{"cal": true}}
	service := newEventService(events, notifier, c)

	service.RunOnce(t.Context())

	if want := []string{"eml removed ada@example.com"}; !slices.Equal(notifier.delivered, want) {
		t.Errorf("first run delivered %v, want %v and the unconfigured app's event dropped", notifier.delivered, want)
	}

	if want := []string{"cal removed ada@example.com", "cal admin ada@example.com"}; !slices.Equal(events.pending(), want) {
		t.Fatalf("pending = %v, want %v", events.pending(), want)
	}

	if first := events.rows[0]; first.Attempts != 1 || !first.NextAttemptAt.Equal(fixedNow.Add(time.Minute)) {
		t.Errorf("first cal event = %d attempts, next %v; want 1 and a retry in a minute", first.Attempts, first.NextAttemptAt)
	}

	notifier.down["cal"] = false
	c.at = fixedNow.Add(30 * time.Second)
	service.RunOnce(t.Context())

	if len(notifier.delivered) != 1 {
		t.Errorf("second run delivered %v; the second cal event must wait for the first", notifier.delivered[1:])
	}

	c.at = fixedNow.Add(time.Minute)
	service.RunOnce(t.Context())

	want := []string{"eml removed ada@example.com", "cal removed ada@example.com", "cal admin ada@example.com"}
	if !slices.Equal(notifier.delivered, want) {
		t.Errorf("delivered = %v, want %v", notifier.delivered, want)
	}

	if len(events.rows) != 0 {
		t.Errorf("pending = %v, want none", events.pending())
	}
}

func TestPublishDeliversItsOwnEventsAndWhatIsAheadOfThem(t *testing.T) {
	c := &clock{at: fixedNow}
	events := newFakeEvents(c.now)
	events.add(domain.AccessRemovedEvent("fin", "grace@example.com"), domain.AccessRemovedEvent("eml", "grace@example.com"))
	notifier := &fakeNotifier{}
	service := newEventService(events, notifier, c)
	sessionID := uuid.New()

	if err := service.Publish(t.Context(), domain.LogoutEvent("fin", sessionID)); err != nil {
		t.Fatalf("Publish: %v", err)
	}

	if want := []string{"fin removed grace@example.com", "fin logout " + sessionID.String()}; !slices.Equal(notifier.delivered, want) {
		t.Errorf("delivered = %v, want %v", notifier.delivered, want)
	}

	if want := []string{"eml removed grace@example.com"}; !slices.Equal(events.pending(), want) {
		t.Errorf("pending = %v, want another app's event left to the worker", events.pending())
	}
}

func TestDeliverStopsAtTheLastEventItWasGiven(t *testing.T) {
	c := &clock{at: fixedNow}
	events := newFakeEvents(c.now)
	mine := events.add(domain.AccessUpdatedEvent("cal", "ada@example.com", true))
	events.add(domain.AccessRemovedEvent("cal", "ada@example.com"))
	notifier := &fakeNotifier{}

	newEventService(events, notifier, c).Deliver(t.Context(), mine...)

	if want := []string{"cal admin ada@example.com"}; !slices.Equal(notifier.delivered, want) {
		t.Errorf("delivered = %v, want %v", notifier.delivered, want)
	}

	if want := []string{"cal removed ada@example.com"}; !slices.Equal(events.pending(), want) {
		t.Errorf("pending = %v, want %v", events.pending(), want)
	}
}

func TestPublishNothingWritesNothing(t *testing.T) {
	events := newFakeEvents(fixedClock)
	service := NewEventService(events, &fakeNotifier{}, testClients())

	if err := service.Publish(t.Context()); err != nil {
		t.Fatalf("Publish: %v", err)
	}

	if len(events.rows) != 0 {
		t.Errorf("created = %v, want none", events.pending())
	}
}

func TestEventBackoff(t *testing.T) {
	tests := []struct {
		attempts int
		want     time.Duration
	}{
		{attempts: 1, want: time.Minute},
		{attempts: 2, want: 2 * time.Minute},
		{attempts: 6, want: 32 * time.Minute},
		{attempts: 7, want: time.Hour},
		{attempts: 40, want: time.Hour},
	}

	for _, tt := range tests {
		if got := eventBackoff(tt.attempts); got != tt.want {
			t.Errorf("eventBackoff(%d) = %v, want %v", tt.attempts, got, tt.want)
		}
	}
}
