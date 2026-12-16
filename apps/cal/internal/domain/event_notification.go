package domain

import "uuid"

type AccountNotification struct {
	AccountID uuid.UUID `db:"account_id"`
	Notify    bool      `db:"notify"`
}

type EventNotificationSettings struct {
	ShowPreviews    bool
	ReminderMinutes *int
	Accounts        []AccountNotification
}

type InvitationClaim struct {
	Baseline     bool
	Notify       bool
	AccountEmail string
	ShowPreviews bool
	Events       []Event
}

type ReminderClaim struct {
	Event           Event
	Send            bool
	AccountEmail    string
	ShowPreviews    bool
	ReminderMinutes int
}
