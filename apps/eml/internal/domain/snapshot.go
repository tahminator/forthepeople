package domain

type MetricsSnapshot struct {
	Users   int
	PerUser []UserSnapshot
}

type UserSnapshot struct {
	Email             string `db:"email"`
	ActiveSessions    int    `db:"active_sessions"`
	PushSubscriptions int    `db:"push_subscriptions"`
}
