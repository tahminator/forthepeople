package service

import (
	"context"
	"log/slog"
	"time"
	"uuid"

	"github.com/tahminator/forthepeople/apps/auth/internal/domain"
	"github.com/tahminator/forthepeople/apps/auth/internal/repository"
)

const (
	eventBatchSize    = 100
	maxEventBackoff   = time.Hour
	firstEventBackoff = time.Minute
)

type Notifier interface {
	Notify(ctx context.Context, client domain.Client, event domain.Event) error
}

type EventService struct {
	events   repository.EventRepository
	notifier Notifier
	clients  domain.Clients
	now      func() time.Time
}

func NewEventService(events repository.EventRepository, notifier Notifier, clients domain.Clients) *EventService {
	return &EventService{events: events, notifier: notifier, clients: clients, now: time.Now}
}

func (s *EventService) Publish(ctx context.Context, events ...domain.Event) error {
	if len(events) == 0 {
		return nil
	}

	created, err := s.events.Create(ctx, events)
	if err != nil {
		return err
	}

	s.Deliver(ctx, created...)

	return nil
}

func (s *EventService) Deliver(ctx context.Context, events ...domain.Event) {
	var apps []string

	through := map[string]uuid.UUID{}
	for _, event := range events {
		if _, seen := through[event.App]; !seen {
			apps = append(apps, event.App)
		}

		through[event.App] = event.ID
	}

	for _, app := range apps {
		last := through[app]
		s.deliverApp(ctx, app, &last)
	}
}

func (s *EventService) RunOnce(ctx context.Context) {
	apps, err := s.events.DueApps(ctx)
	if err != nil {
		slog.WarnContext(ctx, "list apps with due sso events", "err", err)

		return
	}

	for _, app := range apps {
		s.deliverApp(ctx, app, nil)
	}
}

func (s *EventService) deliverApp(ctx context.Context, app string, through *uuid.UUID) {
	if err := s.events.Deliver(ctx, app, through, eventBatchSize, s.send); err != nil {
		slog.WarnContext(ctx, "deliver sso events", "app", app, "err", err)
	}
}

func (s *EventService) send(ctx context.Context, event domain.Event) (time.Time, bool) {
	client, ok := s.clients.Find(event.App)
	if !ok {
		slog.WarnContext(ctx, "drop sso event for an app that is no longer configured", "app", event.App, "kind", event.Kind)

		return time.Time{}, false
	}

	if err := s.notifier.Notify(ctx, client, event); err != nil {
		attempts := event.Attempts + 1
		slog.WarnContext(ctx, "deliver sso event", "app", event.App, "kind", event.Kind, "attempts", attempts, "err", err)

		return s.now().Add(eventBackoff(attempts)), true
	}

	return time.Time{}, false
}

func eventBackoff(attempts int) time.Duration {
	backoff := firstEventBackoff
	for range attempts - 1 {
		backoff *= 2
		if backoff >= maxEventBackoff {
			return maxEventBackoff
		}
	}

	return backoff
}
