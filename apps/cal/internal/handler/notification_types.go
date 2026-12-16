package handler

import "github.com/tahminator/forthepeople/apps/cal/internal/domain"

type AccountNotification struct {
	AccountID string `json:"accountId" format:"uuid"`
	Notify    bool   `json:"notify" doc:"Whether invitations and reminders for this account send push notifications"`
}

type NotificationSettings struct {
	ShowPreviews    bool                  `json:"showPreviews" doc:"Whether notifications show event details"`
	ReminderMinutes *int                  `json:"reminderMinutes" doc:"Minutes before timed events to remind, or null when off"`
	Accounts        []AccountNotification `json:"accounts" nullable:"false" doc:"The user's accounts in display order"`
}

func newNotificationSettings(settings domain.EventNotificationSettings) NotificationSettings {
	accounts := make([]AccountNotification, 0, len(settings.Accounts))

	for _, account := range settings.Accounts {
		accounts = append(accounts, AccountNotification{AccountID: account.AccountID.String(), Notify: account.Notify})
	}

	return NotificationSettings{
		ShowPreviews:    settings.ShowPreviews,
		ReminderMinutes: settings.ReminderMinutes,
		Accounts:        accounts,
	}
}

type NotificationSettingsOutput struct {
	Body NotificationSettings
}

type PatchNotificationSettingsBody struct {
	ShowPreviews    *bool `json:"showPreviews,omitempty" required:"false"`
	ReminderMinutes *int  `json:"reminderMinutes,omitempty" enum:"-1,0,5,10,15,30,60" required:"false" doc:"Send -1 to turn reminders off"`
}

type PatchNotificationSettingsInput struct {
	Body PatchNotificationSettingsBody
}

type PutAccountNotificationBody struct {
	Notify bool `json:"notify"`
}

type PutAccountNotificationInput struct {
	AccountID string `path:"accountId" format:"uuid"`
	Body      PutAccountNotificationBody
}
