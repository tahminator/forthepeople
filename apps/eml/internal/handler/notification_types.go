package handler

import "github.com/tahminator/forthepeople/apps/eml/internal/domain"

type MailboxNotification struct {
	MailboxID string `json:"mailboxId" format:"uuid"`
	Notify    bool   `json:"notify" doc:"Whether new mail in this mailbox sends a push notification"`
}

type NotificationSettings struct {
	ShowPreviews bool                  `json:"showPreviews" doc:"Whether notifications show the sender and subject instead of New message"`
	Mailboxes    []MailboxNotification `json:"mailboxes" nullable:"false" doc:"The user's mailboxes in their display order"`
}

func newNotificationSettings(settings domain.NotificationSettings) NotificationSettings {
	mailboxes := make([]MailboxNotification, 0, len(settings.Mailboxes))

	for _, mailbox := range settings.Mailboxes {
		mailboxes = append(mailboxes, MailboxNotification{MailboxID: mailbox.MailboxID.String(), Notify: mailbox.Notify})
	}

	return NotificationSettings{ShowPreviews: settings.ShowPreviews, Mailboxes: mailboxes}
}

type NotificationSettingsOutput struct {
	Body NotificationSettings
}

type PatchNotificationSettingsBody struct {
	ShowPreviews bool `json:"showPreviews"`
}

type PatchNotificationSettingsInput struct {
	Body PatchNotificationSettingsBody
}

type PutMailboxNotificationBody struct {
	Notify bool `json:"notify"`
}

type PutMailboxNotificationInput struct {
	MailboxID string `path:"mailboxId" format:"uuid"`
	Body      PutMailboxNotificationBody
}
