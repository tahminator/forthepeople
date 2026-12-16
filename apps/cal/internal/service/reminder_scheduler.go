package service

import (
	"context"
	"fmt"
	"time"

	"github.com/robfig/cron/v3"

	"github.com/tahminator/forthepeople/apps/cal/internal/config"
)

type ReminderScheduler struct {
	notifications *NotificationService
	spec          string
	now           func() time.Time
}

func NewReminderScheduler(notifications *NotificationService, spec string, now func() time.Time) *ReminderScheduler {
	if now == nil {
		now = time.Now
	}

	return &ReminderScheduler{notifications: notifications, spec: spec, now: now}
}

func (s *ReminderScheduler) Run(ctx context.Context) error {
	if s.spec == config.CronOff {
		return nil
	}

	schedule, err := cron.ParseStandard(s.spec)
	if err != nil {
		return fmt.Errorf("parse reminder schedule: %w", err)
	}

	for {
		wait := max(schedule.Next(s.now()).Sub(s.now()), 0)
		timer := time.NewTimer(wait)

		select {
		case <-ctx.Done():
			timer.Stop()

			return nil
		case <-timer.C:
			s.RunOnce(ctx)
		}
	}
}

func (s *ReminderScheduler) RunOnce(ctx context.Context) {
	s.notifications.SendReminders(ctx, s.now())
}
