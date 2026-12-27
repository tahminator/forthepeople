package domain

type MetricsSnapshot struct {
	Users   int
	PerUser []UserSnapshot
}

type UserSnapshot struct {
	Email          string `db:"email"`
	Credentials    int    `db:"credentials"`
	ConnectedApps  int    `db:"connected_apps"`
	ActiveSessions int    `db:"active_sessions"`
}
