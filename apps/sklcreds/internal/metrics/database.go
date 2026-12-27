package metrics

import (
	"context"

	"github.com/prometheus/client_golang/prometheus"

	"github.com/tahminator/forthepeople/apps/sklcreds/internal/domain"
	"github.com/tahminator/forthepeople/apps/sklcreds/internal/repository"
	"github.com/tahminator/forthepeople/internal/telemetry"
)

var (
	usersDesc          = telemetry.NewDesc("sklcreds_users", "Allow-listed users.")
	credentialsDesc    = telemetry.NewDesc("sklcreds_credentials", "Saved school logins per user, 0 or 1.", "user")
	connectedAppsDesc  = telemetry.NewDesc("sklcreds_connected_apps", "Unexpired MCP grants per user.", "user")
	activeSessionsDesc = telemetry.NewDesc("sklcreds_active_sessions", "Unexpired sessions per user.", "user")
)

type snapshotCollector struct {
	repo repository.MetricsRepository
}

func WatchDatabase(repo repository.MetricsRepository, pool telemetry.PoolStater) {
	telemetry.WatchDatabase(namespace, pool, snapshotCollector{repo: repo})
}

func (c snapshotCollector) Describe(descs chan<- *prometheus.Desc) {
	for _, desc := range []*prometheus.Desc{usersDesc, credentialsDesc, connectedAppsDesc, activeSessionsDesc} {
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
	metrics <- telemetry.Gauge(credentialsDesc, float64(user.Credentials), user.Email)
	metrics <- telemetry.Gauge(connectedAppsDesc, float64(user.ConnectedApps), user.Email)
	metrics <- telemetry.Gauge(activeSessionsDesc, float64(user.ActiveSessions), user.Email)
}
