package pushsub

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"
	"uuid"

	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/push"
	"github.com/tahminator/forthepeople/internal/ratelimit"
	"github.com/tahminator/forthepeople/internal/telemetry"
)

const (
	pushTestDelay   = 10 * time.Second
	pushTestTimeout = 30 * time.Second
)

const scopePushTest ratelimit.Scope = "push_test"

var pushTestLimit = ratelimit.Limit{Scope: scopePushTest, Max: 1, Window: time.Minute}

type Sender interface {
	Send(ctx context.Context, target push.Target, payload []byte) error
}

type Config struct {
	Enabled   bool
	PublicKey string
	TestTitle string
	TestURL   string
}

type Service struct {
	subscriptions Store
	sender        Sender
	config        Config
	limiter       *ratelimit.Limiter
	recorder      telemetry.Recorder
	now           func() time.Time
	after         func(time.Duration) <-chan time.Time
}

func NewService(
	subscriptions Store,
	sender Sender,
	config Config,
	limiter *ratelimit.Limiter,
	recorder telemetry.Recorder,
) *Service {
	return &Service{
		subscriptions: subscriptions,
		sender:        sender,
		config:        config,
		limiter:       limiter,
		recorder:      recorder,
		now:           time.Now,
		after:         time.After,
	}
}

type pushPayload struct {
	Title string `json:"title"`
	Body  string `json:"body"`
	Tag   string `json:"tag"`
	URL   string `json:"url"`
	Badge *int   `json:"badge,omitempty"`
}

func (s *Service) Enabled() bool {
	return s.config.Enabled
}

func (s *Service) PublicKey() string {
	return s.config.PublicKey
}

func (s *Service) Subscribe(ctx context.Context, userID uuid.UUID, subscription Subscription) error {
	if !s.config.Enabled {
		return fmt.Errorf("%w: push notifications are not configured", errs.ErrConflict)
	}

	if err := s.subscriptions.Upsert(ctx, userID, subscription); err != nil {
		return fmt.Errorf("save push subscription: %w", err)
	}

	return nil
}

func (s *Service) Unsubscribe(ctx context.Context, userID uuid.UUID, endpoint string) error {
	if err := s.subscriptions.Delete(ctx, userID, endpoint); err != nil {
		return fmt.Errorf("delete push subscription: %w", err)
	}

	return nil
}

func (s *Service) SendToUser(ctx context.Context, userID uuid.UUID, message Message) error {
	if !s.config.Enabled {
		return nil
	}

	subscriptions, err := s.subscriptions.ListByUser(ctx, userID)
	if err != nil {
		return fmt.Errorf("list push subscriptions: %w", err)
	}

	payload, err := json.Marshal(pushPayload(message))
	if err != nil {
		return fmt.Errorf("encode push payload: %w", err)
	}

	for _, subscription := range subscriptions {
		s.recorder.PushSent(s.deliver(ctx, subscription, payload))
	}

	return nil
}

func (s *Service) deliver(ctx context.Context, subscription Subscription, payload []byte) telemetry.PushOutcome {
	err := s.sender.Send(ctx, subscription.Target(), payload)

	switch {
	case errors.Is(err, push.ErrGone):
		if deleteErr := s.subscriptions.DeleteByEndpoint(ctx, subscription.Endpoint); deleteErr != nil {
			slog.WarnContext(ctx, "delete gone push subscription", "subscription_id", subscription.ID, "err", deleteErr)
		}

		return telemetry.PushOutcomeGone
	case err != nil:
		slog.WarnContext(ctx, "send push", "subscription_id", subscription.ID, "err", err)

		return telemetry.PushOutcomeError
	}

	if markErr := s.subscriptions.MarkSuccess(ctx, subscription.ID, s.now()); markErr != nil {
		slog.WarnContext(ctx, "mark push subscription success", "subscription_id", subscription.ID, "err", markErr)
	}

	return telemetry.PushOutcomeSuccess
}

func (s *Service) ScheduleTest(ctx context.Context, userID uuid.UUID) (time.Time, error) {
	if !s.config.Enabled {
		return time.Time{}, fmt.Errorf("%w: push notifications are not configured", errs.ErrConflict)
	}

	subscriptions, err := s.subscriptions.ListByUser(ctx, userID)
	if err != nil {
		return time.Time{}, fmt.Errorf("list push subscriptions: %w", err)
	}

	if len(subscriptions) == 0 {
		return time.Time{}, fmt.Errorf("%w: no device has alerts turned on", errs.ErrConflict)
	}

	decision, err := s.limiter.Allow(ctx, pushTestLimit, userID.String())
	if err != nil {
		return time.Time{}, fmt.Errorf("check push test cooldown: %w", err)
	}

	if !decision.Allowed {
		return time.Time{}, &errs.ThrottledError{RetryAfter: decision.RetryAfter}
	}

	sendAt := s.now().Add(pushTestDelay)

	go s.sendTest(context.WithoutCancel(ctx), userID)

	return sendAt, nil
}

func (s *Service) sendTest(ctx context.Context, userID uuid.UUID) {
	<-s.after(pushTestDelay)

	ctx, cancel := context.WithTimeout(ctx, pushTestTimeout)
	defer cancel()

	if err := s.SendToUser(ctx, userID, Message{Title: s.config.TestTitle, Body: "Test notification", Tag: "test", URL: s.config.TestURL}); err != nil {
		slog.WarnContext(ctx, "send test push", "err", err)
	}
}
