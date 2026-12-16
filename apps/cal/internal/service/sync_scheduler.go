package service

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/robfig/cron/v3"

	"github.com/tahminator/forthepeople/apps/cal/internal/config"
	"github.com/tahminator/forthepeople/apps/cal/internal/domain"
	"github.com/tahminator/forthepeople/apps/cal/internal/metrics"
	"github.com/tahminator/forthepeople/apps/cal/internal/repository"
)

type SyncScheduler struct {
	sync     *SyncService
	accounts repository.AccountRepository
	recorder metrics.Recorder
	spec     string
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
	spec string,
	now func() time.Time,
) *SyncScheduler {
	if now == nil {
		now = time.Now
	}

	return &SyncScheduler{sync: sync, accounts: accounts, recorder: recorder, spec: spec, now: now}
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
