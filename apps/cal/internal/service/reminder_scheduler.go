package service

import (
	"context"
	"time"

	"github.com/robfig/cron/v3"

	"github.com/tahminator/forthepeople/internal/schedule"
)

type ReminderScheduler struct {
	notifications *NotificationService
	when          cron.Schedule
	now           func() time.Time
}

func NewReminderScheduler(notifications *NotificationService, when cron.Schedule, now func() time.Time) *ReminderScheduler {
	if now == nil {
		now = time.Now
	}

	return &ReminderScheduler{notifications: notifications, when: when, now: now}
}

func (s *ReminderScheduler) Run(ctx context.Context) {
	schedule.Run(ctx, s.when, s.now, s.RunOnce)
}

func (s *ReminderScheduler) RunOnce(ctx context.Context) {
	s.notifications.SendReminders(ctx, s.now())
}
