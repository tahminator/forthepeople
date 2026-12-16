package domain

import (
	"time"
	"uuid"
)

type MailboxNotification struct {
	MailboxID uuid.UUID `db:"mailbox_id"`
	Notify    bool      `db:"notify"`
}

type NotificationSettings struct {
	ShowPreviews bool
	Mailboxes    []MailboxNotification
}

type NewMail struct {
	ThreadID   uuid.UUID `db:"thread_id"`
	FromName   *string   `db:"from_name"`
	FromEmail  string    `db:"from_email"`
	Subject    string    `db:"subject"`
	ReceivedAt time.Time `db:"received_at"`
	IsRead     bool      `db:"is_read"`
}

type NewMailClaim struct {
	Baseline     bool
	Notify       bool
	MailboxEmail string
	ShowPreviews bool
	Messages     []NewMail
}
