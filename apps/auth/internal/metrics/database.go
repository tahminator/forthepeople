package metrics

import (
	"context"

	"github.com/prometheus/client_golang/prometheus"

	"github.com/tahminator/forthepeople/apps/auth/internal/repository"
	"github.com/tahminator/forthepeople/internal/telemetry"
)

var (
	usersDesc         = telemetry.NewDesc("auth_users", "People who can sign in to at least one app, or could once.")
	pendingEventsDesc = telemetry.NewDesc("auth_pending_events", "Back-channel events not yet delivered to their app.")
)

type snapshotCollector struct {
	repo repository.MetricsRepository
}

func WatchDatabase(repo repository.MetricsRepository, pool telemetry.PoolStater) {
	telemetry.WatchDatabase(namespace, pool, snapshotCollector{repo: repo})
}

func (c snapshotCollector) Describe(descs chan<- *prometheus.Desc) {
	descs <- usersDesc
	descs <- pendingEventsDesc
}

func (c snapshotCollector) CollectSnapshot(ctx context.Context, metrics chan<- prometheus.Metric) error {
	snapshot, err := c.repo.Snapshot(ctx)
	if err != nil {
		return err
	}

	metrics <- telemetry.Gauge(usersDesc, float64(snapshot.Users))
	metrics <- telemetry.Gauge(pendingEventsDesc, float64(snapshot.PendingEvents))

	return nil
}
