package service

import (
	"context"
	"log/slog"
	"time"
	"uuid"

	"github.com/robfig/cron/v3"

	"github.com/tahminator/forthepeople/apps/fin/internal/domain"
	"github.com/tahminator/forthepeople/apps/fin/internal/metrics"
	"github.com/tahminator/forthepeople/apps/fin/internal/repository"
	"github.com/tahminator/forthepeople/internal/schedule"
)

type connectionSyncer interface {
	Sync(ctx context.Context, userID, connectionID uuid.UUID, trigger metrics.SyncTrigger) error
}

type SyncScheduler struct {
	when        cron.Schedule
	connections repository.ConnectionRepository
	syncer      connectionSyncer
	recorder    metrics.Recorder
	logger      *slog.Logger
	now         func() time.Time
}

func NewSyncScheduler(
	when cron.Schedule,
	connections repository.ConnectionRepository,
	syncer connectionSyncer,
	recorder metrics.Recorder,
	logger *slog.Logger,
) *SyncScheduler {
	return &SyncScheduler{
		when:        when,
		connections: connections,
		syncer:      syncer,
		recorder:    recorder,
		logger:      logger,
		now:         time.Now,
	}
}

func (s *SyncScheduler) Run(ctx context.Context) {
	schedule.Run(ctx, s.when, s.now, s.RunOnce)
}

func (s *SyncScheduler) RunOnce(ctx context.Context) {
	started := s.now()

	connections, err := s.connections.ListByStatusWithAcceptedTerms(ctx, domain.ConnectionStatusActive, domain.TermsUpdatedAt)
	if err != nil {
		s.logger.ErrorContext(ctx, "scheduled sync: list connections", "err", err)
		s.finish(metrics.ScheduledRunFailure, 0, started)

		return
	}

	failed := 0

	for _, connection := range connections {
		err := s.syncer.Sync(ctx, connection.UserID, connection.ID, metrics.SyncTriggerScheduled)
		if err != nil {
			failed++
			s.logger.WarnContext(ctx, "scheduled sync: connection failed", "connection_id", connection.ID, "err", err)
		}
	}

	outcome := metrics.ScheduledRunSuccess

	if failed > 0 {
		outcome = metrics.ScheduledRunPartialFailure
	}

	s.finish(outcome, failed, started)
}

func (s *SyncScheduler) finish(outcome metrics.ScheduledRunOutcome, failed int, started time.Time) {
	finished := s.now()

	s.recorder.ScheduledRunFinished(metrics.ScheduledRun{
		Outcome:           outcome,
		FailedConnections: failed,
		Elapsed:           finished.Sub(started),
		FinishedAt:        finished,
	})
}
