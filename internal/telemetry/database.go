package telemetry

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus"
)

const snapshotTimeout = 3 * time.Second

type PoolStater interface {
	Stat() *pgxpool.Stat
}

type Snapshotter interface {
	Describe(descs chan<- *prometheus.Desc)
	CollectSnapshot(ctx context.Context, metrics chan<- prometheus.Metric) error
}

type databaseCollector struct {
	pool         PoolStater
	snapshot     Snapshotter
	poolAcquired *prometheus.Desc
	poolIdle     *prometheus.Desc
	poolTotal    *prometheus.Desc
	snapshotUp   *prometheus.Desc
}

func WatchDatabase(namespace string, pool PoolStater, snapshot Snapshotter) {
	registry.MustRegister(databaseCollector{
		pool:         pool,
		snapshot:     snapshot,
		poolAcquired: NewDesc(namespace+"_db_pool_acquired_conns", "Database connections currently in use."),
		poolIdle:     NewDesc(namespace+"_db_pool_idle_conns", "Idle database connections."),
		poolTotal:    NewDesc(namespace+"_db_pool_total_conns", "Total database connections."),
		snapshotUp:   NewDesc(namespace+"_metrics_snapshot_up", "Whether the last database snapshot succeeded."),
	})
}

func (c databaseCollector) Describe(descs chan<- *prometheus.Desc) {
	c.snapshot.Describe(descs)

	for _, desc := range []*prometheus.Desc{c.poolAcquired, c.poolIdle, c.poolTotal, c.snapshotUp} {
		descs <- desc
	}
}

func (c databaseCollector) Collect(metrics chan<- prometheus.Metric) {
	stat := c.pool.Stat()

	metrics <- Gauge(c.poolAcquired, float64(stat.AcquiredConns()))
	metrics <- Gauge(c.poolIdle, float64(stat.IdleConns()))
	metrics <- Gauge(c.poolTotal, float64(stat.TotalConns()))

	ctx, cancel := context.WithTimeout(context.Background(), snapshotTimeout)
	defer cancel()

	if err := c.snapshot.CollectSnapshot(ctx, metrics); err != nil {
		metrics <- Gauge(c.snapshotUp, 0)

		return
	}

	metrics <- Gauge(c.snapshotUp, 1)
}

func NewDesc(name, help string, labels ...string) *prometheus.Desc {
	return prometheus.NewDesc(name, help, labels, nil)
}

func Gauge(desc *prometheus.Desc, value float64, labels ...string) prometheus.Metric {
	return prometheus.MustNewConstMetric(desc, prometheus.GaugeValue, value, labels...)
}
