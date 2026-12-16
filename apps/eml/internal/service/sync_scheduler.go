package service

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/robfig/cron/v3"

	"github.com/tahminator/forthepeople/apps/eml/internal/config"
	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/apps/eml/internal/metrics"
	"github.com/tahminator/forthepeople/apps/eml/internal/repository"
)

type SyncScheduler struct {
	sync      *SyncService
	mailboxes repository.MailboxRepository
	recorder  metrics.Recorder
	spec      string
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
	spec string,
	now func() time.Time,
) *SyncScheduler {
	return &SyncScheduler{sync: sync, mailboxes: mailboxes, recorder: recorder, spec: spec, now: now}
}

func (s *SyncScheduler) Run(ctx context.Context) error {
	if s.spec == config.SyncCronOff {
		return nil
	}

	schedule, err := cron.ParseStandard(s.spec)
	if err != nil {
		return fmt.Errorf("parse sync schedule: %w", err)
	}

	for {
		wait := schedule.Next(s.now()).Sub(s.now())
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
