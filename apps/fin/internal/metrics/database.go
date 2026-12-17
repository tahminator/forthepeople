package metrics

import (
	"context"

	"github.com/prometheus/client_golang/prometheus"

	"github.com/tahminator/forthepeople/apps/fin/internal/domain"
	"github.com/tahminator/forthepeople/apps/fin/internal/repository"
	"github.com/tahminator/forthepeople/internal/telemetry"
)

var (
	usersDesc                 = telemetry.NewDesc("fin_users", "Allow-listed users.")
	usersWithCredentialsDesc  = telemetry.NewDesc("fin_users_with_credentials", "Users with stored provider credentials.", "provider")
	activeSessionsDesc        = telemetry.NewDesc("fin_active_sessions", "Unexpired sessions per user.", "user")
	connectionsDesc           = telemetry.NewDesc("fin_connections", "Connections per user and status.", "user", "status")
	connectionsWithErrorsDesc = telemetry.NewDesc("fin_connections_with_errors", "Connections whose last sync failed, per user.", "user")
	accountsDesc              = telemetry.NewDesc("fin_accounts", "Accounts per user.", "user")
	transactionsDesc          = telemetry.NewDesc("fin_transactions", "Transactions per user.", "user")
	oldestSyncDesc            = telemetry.NewDesc("fin_connection_oldest_sync_timestamp_seconds", "Unix time of the least recently synced connection per user.", "user")
	pushSubscriptionsDesc     = telemetry.NewDesc("fin_push_subscriptions", "Devices with push notifications enabled, per user.", "user")
)

type snapshotCollector struct {
	repo repository.MetricsRepository
}

func WatchDatabase(repo repository.MetricsRepository, pool telemetry.PoolStater) {
	telemetry.WatchDatabase(namespace, pool, snapshotCollector{repo: repo})
}

func (c snapshotCollector) Describe(descs chan<- *prometheus.Desc) {
	for _, desc := range []*prometheus.Desc{
		usersDesc,
		usersWithCredentialsDesc,
		activeSessionsDesc,
		connectionsDesc,
		connectionsWithErrorsDesc,
		accountsDesc,
		transactionsDesc,
		oldestSyncDesc,
		pushSubscriptionsDesc,
	} {
		descs <- desc
	}
}

func (c snapshotCollector) CollectSnapshot(ctx context.Context, metrics chan<- prometheus.Metric) error {
	snapshot, err := c.repo.Snapshot(ctx)
	if err != nil {
		return err
	}

	metrics <- telemetry.Gauge(usersDesc, float64(snapshot.Users))

	for _, provider := range allProviders() {
		count := snapshot.UsersWithCredentials[domainProviderOf(provider)]

		metrics <- telemetry.Gauge(usersWithCredentialsDesc, float64(count), provider.String())
	}

	for _, user := range snapshot.PerUser {
		collectUser(metrics, user)
	}

	return nil
}

func collectUser(metrics chan<- prometheus.Metric, user domain.UserSnapshot) {
	metrics <- telemetry.Gauge(activeSessionsDesc, float64(user.ActiveSessions), user.Email)
	metrics <- telemetry.Gauge(connectionsWithErrorsDesc, float64(user.ConnectionsWithErrors), user.Email)
	metrics <- telemetry.Gauge(accountsDesc, float64(user.Accounts), user.Email)
	metrics <- telemetry.Gauge(transactionsDesc, float64(user.Transactions), user.Email)
	metrics <- telemetry.Gauge(pushSubscriptionsDesc, float64(user.PushSubscriptions), user.Email)

	byStatus := make(map[ConnectionStatus]int)

	for status, count := range user.ConnectionsByStatus {
		byStatus[connectionStatusOf(status)] += count
	}

	for _, status := range allConnectionStatuses() {
		metrics <- telemetry.Gauge(connectionsDesc, float64(byStatus[status]), user.Email, status.String())
	}

	if user.OldestSyncAt != nil {
		metrics <- telemetry.Gauge(oldestSyncDesc, unixSeconds(*user.OldestSyncAt), user.Email)
	}
}

func domainProviderOf(provider Provider) domain.Provider {
	if provider == ProviderPlaid {
		return domain.ProviderPlaid
	}

	return ""
}

func connectionStatusOf(status domain.ConnectionStatus) ConnectionStatus {
	switch status {
	case domain.ConnectionStatusActive:
		return ConnectionStatusActive
	case domain.ConnectionStatusNeedsReauth:
		return ConnectionStatusNeedsReauth
	}

	return ConnectionStatusOther
}
