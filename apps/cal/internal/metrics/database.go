package metrics

import (
	"context"

	"github.com/prometheus/client_golang/prometheus"

	"github.com/tahminator/forthepeople/apps/cal/internal/domain"
	"github.com/tahminator/forthepeople/apps/cal/internal/repository"
	"github.com/tahminator/forthepeople/internal/telemetry"
)

var (
	usersDesc             = telemetry.NewDesc("cal_users", "Allow-listed users.")
	accountsDesc          = telemetry.NewDesc("cal_accounts", "Connected Google accounts per user.", "user")
	eventsDesc            = telemetry.NewDesc("cal_events", "Stored calendar events per user.", "user")
	activeSessionsDesc    = telemetry.NewDesc("cal_active_sessions", "Unexpired sessions per user.", "user")
	pushSubscriptionsDesc = telemetry.NewDesc("cal_push_subscriptions", "Devices with push notifications enabled, per user.", "user")
)

type snapshotCollector struct {
	repo repository.MetricsRepository
}

func WatchDatabase(repo repository.MetricsRepository, pool telemetry.PoolStater) {
	telemetry.WatchDatabase(namespace, pool, snapshotCollector{repo: repo})
}

func (c snapshotCollector) Describe(descs chan<- *prometheus.Desc) {
	for _, desc := range []*prometheus.Desc{usersDesc, accountsDesc, eventsDesc, activeSessionsDesc, pushSubscriptionsDesc} {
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
	metrics <- telemetry.Gauge(accountsDesc, float64(user.Accounts), user.Email)
	metrics <- telemetry.Gauge(eventsDesc, float64(user.Events), user.Email)
	metrics <- telemetry.Gauge(activeSessionsDesc, float64(user.ActiveSessions), user.Email)
	metrics <- telemetry.Gauge(pushSubscriptionsDesc, float64(user.PushSubscriptions), user.Email)
}
