package handler

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/tahminator/forthepeople/apps/cal/internal/service"
)

type NotificationHandler struct {
	notifications *service.NotificationService
}

func NewNotificationHandler(notifications *service.NotificationService) *NotificationHandler {
	return &NotificationHandler{notifications: notifications}
}

func (h *NotificationHandler) Register(api huma.API) {
	tags := []string{"notifications"}

	huma.Register(api, huma.Operation{
		OperationID: "get-notification-settings",
		Method:      http.MethodGet,
		Path:        "/notifications/settings",
		Summary:     "Notification settings, reminder lead time and each account's switch",
		Tags:        tags,
		Security:    cookieAuth,
	}, h.settings)

	huma.Register(api, huma.Operation{
		OperationID: "patch-notification-settings",
		Method:      http.MethodPatch,
		Path:        "/notifications/settings",
		Summary:     "Update notification previews and reminder lead time",
		Tags:        tags,
		Security:    cookieAuth,
	}, h.patchSettings)

	huma.Register(api, huma.Operation{
		OperationID:   "put-account-notification",
		Method:        http.MethodPut,
		Path:          "/notifications/accounts/{accountId}",
		Summary:       "Turn invitation and reminder notifications on or off for one account",
		Tags:          tags,
		Security:      cookieAuth,
		DefaultStatus: http.StatusNoContent,
	}, h.putAccount)
}

func (h *NotificationHandler) settings(ctx context.Context, _ *struct{}) (*NotificationSettingsOutput, error) {
	settings, err := h.notifications.Settings(ctx, UserFrom(ctx).ID)
	if err != nil {
		return nil, problem(ctx, err)
	}

	return &NotificationSettingsOutput{Body: newNotificationSettings(settings)}, nil
}

func (h *NotificationHandler) patchSettings(ctx context.Context, input *PatchNotificationSettingsInput) (*NotificationSettingsOutput, error) {
	userID := UserFrom(ctx).ID

	if input.Body.ShowPreviews != nil {
		if err := h.notifications.SetShowPreviews(ctx, userID, *input.Body.ShowPreviews); err != nil {
			return nil, problem(ctx, err)
		}
	}

	if input.Body.ReminderMinutes != nil {
		var minutes *int
		if *input.Body.ReminderMinutes >= 0 {
			minutes = input.Body.ReminderMinutes
		}

		if err := h.notifications.SetReminderMinutes(ctx, userID, minutes); err != nil {
			return nil, problem(ctx, err)
		}
	}

	settings, err := h.notifications.Settings(ctx, userID)
	if err != nil {
		return nil, problem(ctx, err)
	}

	return &NotificationSettingsOutput{Body: newNotificationSettings(settings)}, nil
}

func (h *NotificationHandler) putAccount(ctx context.Context, input *PutAccountNotificationInput) (*struct{}, error) {
	accountID, err := parseID(input.AccountID)
	if err != nil {
		return nil, err
	}

	if err := h.notifications.SetAccountNotify(ctx, UserFrom(ctx).ID, accountID, input.Body.Notify); err != nil {
		return nil, problem(ctx, err)
	}

	return nil, nil
}
