package metrics

import (
	"context"

	"github.com/prometheus/client_golang/prometheus"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/apps/eml/internal/repository"
	"github.com/tahminator/forthepeople/internal/telemetry"
)

var (
	usersDesc             = telemetry.NewDesc("eml_users", "Allow-listed users.")
	activeSessionsDesc    = telemetry.NewDesc("eml_active_sessions", "Unexpired sessions per user.", "user")
	pushSubscriptionsDesc = telemetry.NewDesc("eml_push_subscriptions", "Devices with push notifications enabled, per user.", "user")
)

type snapshotCollector struct {
	repo repository.MetricsRepository
}

func WatchDatabase(repo repository.MetricsRepository, pool telemetry.PoolStater) {
	telemetry.WatchDatabase(namespace, pool, snapshotCollector{repo: repo})
}

func (c snapshotCollector) Describe(descs chan<- *prometheus.Desc) {
	for _, desc := range []*prometheus.Desc{usersDesc, activeSessionsDesc, pushSubscriptionsDesc} {
		descs <- desc
	}
}

func (c snapshotCollector) CollectSnapshot(ctx context.Context, metrics chan<- prometheus.Metric) error {
	snapshot, err := c.repo.Snapshot(ctx)
	if err != nil {
		return err
	}

	metrics <- telemetry.Gauge(usersDesc, float64(snapshot.Users))

	for _, user := range snapshot.PerUser {
		collectUser(metrics, user)
	}

	return nil
}

func collectUser(metrics chan<- prometheus.Metric, user domain.UserSnapshot) {
	metrics <- telemetry.Gauge(activeSessionsDesc, float64(user.ActiveSessions), user.Email)
	metrics <- telemetry.Gauge(pushSubscriptionsDesc, float64(user.PushSubscriptions), user.Email)
}
