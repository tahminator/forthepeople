package service

import (
	"context"
	"log/slog"
	"time"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/internal/schedule"

	"github.com/robfig/cron/v3"

	"github.com/tahminator/forthepeople/apps/eml/internal/metrics"
	"github.com/tahminator/forthepeople/apps/eml/internal/repository"
)

type SyncScheduler struct {
	sync      *SyncService
	mailboxes repository.MailboxRepository
	recorder  metrics.Recorder
	when      cron.Schedule
	now       func() time.Time
}

type SyncRunSummary struct {
	Mailboxes int
	Failures  int
}

func NewSyncScheduler(
	sync *SyncService,
	mailboxes repository.MailboxRepository,
	recorder metrics.Recorder,
	when cron.Schedule,
	now func() time.Time,
) *SyncScheduler {
	if now == nil {
		now = time.Now
	}

	return &SyncScheduler{sync: sync, mailboxes: mailboxes, recorder: recorder, when: when, now: now}
}

func (s *SyncScheduler) Run(ctx context.Context) {
	schedule.Run(ctx, s.when, s.now, func(ctx context.Context) { s.RunOnce(ctx) })
}

func (s *SyncScheduler) RunOnce(ctx context.Context) SyncRunSummary {
	started := s.now()

	mailboxes, err := s.mailboxes.ListSyncable(ctx, domain.TermsUpdatedAt)
	if err != nil {
		slog.ErrorContext(ctx, "list mailboxes for scheduled sync", "err", err)

		return SyncRunSummary{}
	}

	summary := SyncRunSummary{Mailboxes: len(mailboxes)}

	for _, mailbox := range mailboxes {
		if ctx.Err() != nil {
			break
		}

		result := s.sync.syncOne(ctx, mailbox, metrics.SyncTriggerScheduled, false)

		if result.Outcome == SyncOutcomeFailed || result.Outcome == SyncOutcomeNeedsReauth {
			summary.Failures++
		}
	}

	s.recorder.ScheduledSyncFinished(summary.Mailboxes, summary.Failures, s.now().Sub(started))

	slog.InfoContext(ctx, "scheduled sync finished", "mailboxes", summary.Mailboxes, "failures", summary.Failures)

	return summary
}
