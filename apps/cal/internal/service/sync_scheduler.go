package service

import (
	"context"
	"log/slog"
	"time"

	"github.com/tahminator/forthepeople/apps/cal/internal/domain"
	"github.com/tahminator/forthepeople/internal/schedule"

	"github.com/robfig/cron/v3"

	"github.com/tahminator/forthepeople/apps/cal/internal/metrics"
	"github.com/tahminator/forthepeople/apps/cal/internal/repository"
)

type SyncScheduler struct {
	sync     *SyncService
	accounts repository.AccountRepository
	recorder metrics.Recorder
	when     cron.Schedule
	now      func() time.Time
}

type SyncRunSummary struct {
	Accounts int
	Failures int
}

func NewSyncScheduler(
	sync *SyncService,
	accounts repository.AccountRepository,
	recorder metrics.Recorder,
	when cron.Schedule,
	now func() time.Time,
) *SyncScheduler {
	if now == nil {
		now = time.Now
	}

	return &SyncScheduler{sync: sync, accounts: accounts, recorder: recorder, when: when, now: now}
}

func (s *SyncScheduler) Run(ctx context.Context) {
	schedule.Run(ctx, s.when, s.now, func(ctx context.Context) { s.RunOnce(ctx) })
}

func (s *SyncScheduler) RunOnce(ctx context.Context) SyncRunSummary {
	started := s.now()

	accounts, err := s.accounts.ListSyncable(ctx, domain.TermsUpdatedAt)
	if err != nil {
		slog.ErrorContext(ctx, "list accounts for scheduled sync", "err", err)

		return SyncRunSummary{}
	}

	summary := SyncRunSummary{Accounts: len(accounts)}

	for _, account := range accounts {
		if ctx.Err() != nil {
			break
		}

		result := s.sync.syncOne(ctx, account, metrics.SyncTriggerScheduled, false)

		if result.Outcome == SyncOutcomeFailed || result.Outcome == SyncOutcomeNeedsReauth {
			summary.Failures++
		}
	}

	s.recorder.ScheduledSyncFinished(summary.Accounts, summary.Failures, s.now().Sub(started))

	slog.InfoContext(ctx, "scheduled sync finished", "accounts", summary.Accounts, "failures", summary.Failures)

	return summary
}
