package metrics

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus"

	"github.com/tahminator/forthepeople/apps/cal/internal/domain"
	"github.com/tahminator/forthepeople/apps/cal/internal/repository"
)

const snapshotTimeout = 3 * time.Second

var (
	usersDesc             = newDesc("cal_users", "Allow-listed users.")
	accountsDesc          = newDesc("cal_accounts", "Connected Google accounts per user.", "user")
	eventsDesc            = newDesc("cal_events", "Stored calendar events per user.", "user")
	activeSessionsDesc    = newDesc("cal_active_sessions", "Unexpired sessions per user.", "user")
	pushSubscriptionsDesc = newDesc("cal_push_subscriptions", "Devices with push notifications enabled, per user.", "user")
	poolAcquiredDesc      = newDesc("cal_db_pool_acquired_conns", "Database connections currently in use.")
	poolIdleDesc          = newDesc("cal_db_pool_idle_conns", "Idle database connections.")
	poolTotalDesc         = newDesc("cal_db_pool_total_conns", "Total database connections.")
	snapshotUpDesc        = newDesc("cal_metrics_snapshot_up", "Whether the last database snapshot succeeded.")
)

type poolStater interface {
	Stat() *pgxpool.Stat
}

type databaseCollector struct {
	repo repository.MetricsRepository
	pool poolStater
}

func WatchDatabase(repo repository.MetricsRepository, pool poolStater) {
	registry.MustRegister(databaseCollector{repo: repo, pool: pool})
}

func (c databaseCollector) Describe(descs chan<- *prometheus.Desc) {
	for _, desc := range []*prometheus.Desc{
		usersDesc,
		accountsDesc,
		eventsDesc,
		activeSessionsDesc,
		pushSubscriptionsDesc,
		poolAcquiredDesc,
		poolIdleDesc,
		poolTotalDesc,
		snapshotUpDesc,
	} {
		descs <- desc
	}
}

func (c databaseCollector) Collect(metrics chan<- prometheus.Metric) {
	stat := c.pool.Stat()

	metrics <- gauge(poolAcquiredDesc, float64(stat.AcquiredConns()))
	metrics <- gauge(poolIdleDesc, float64(stat.IdleConns()))
	metrics <- gauge(poolTotalDesc, float64(stat.TotalConns()))

	ctx, cancel := context.WithTimeout(context.Background(), snapshotTimeout)
	defer cancel()

	snapshot, err := c.repo.Snapshot(ctx)
	if err != nil {
		metrics <- gauge(snapshotUpDesc, 0)

		return
	}

	metrics <- gauge(snapshotUpDesc, 1)
	metrics <- gauge(usersDesc, float64(snapshot.Users))

	for _, user := range snapshot.PerUser {
		collectUser(metrics, user)
	}
}

func collectUser(metrics chan<- prometheus.Metric, user domain.UserSnapshot) {
	metrics <- gauge(accountsDesc, float64(user.Accounts), user.Email)
	metrics <- gauge(eventsDesc, float64(user.Events), user.Email)
	metrics <- gauge(activeSessionsDesc, float64(user.ActiveSessions), user.Email)
	metrics <- gauge(pushSubscriptionsDesc, float64(user.PushSubscriptions), user.Email)
}

func newDesc(name, help string, labels ...string) *prometheus.Desc {
	return prometheus.NewDesc(name, help, labels, nil)
}

func gauge(desc *prometheus.Desc, value float64, labels ...string) prometheus.Metric {
	return prometheus.MustNewConstMetric(desc, prometheus.GaugeValue, value, labels...)
}
