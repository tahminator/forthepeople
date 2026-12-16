package handler

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/tahminator/forthepeople/apps/eml/internal/service"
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
		Summary:     "Notification settings and each mailbox's switch for the signed-in user",
		Tags:        tags,
		Security:    cookieAuth,
	}, h.settings)

	huma.Register(api, huma.Operation{
		OperationID: "patch-notification-settings",
		Method:      http.MethodPatch,
		Path:        "/notifications/settings",
		Summary:     "Turn message previews in notifications on or off",
		Tags:        tags,
		Security:    cookieAuth,
	}, h.patchSettings)

	huma.Register(api, huma.Operation{
		OperationID:   "put-mailbox-notification",
		Method:        http.MethodPut,
		Path:          "/notifications/mailboxes/{mailboxId}",
		Summary:       "Turn new mail notifications on or off for one mailbox",
		Tags:          tags,
		Security:      cookieAuth,
		DefaultStatus: http.StatusNoContent,
	}, h.putMailbox)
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

	if err := h.notifications.SetShowPreviews(ctx, userID, input.Body.ShowPreviews); err != nil {
		return nil, problem(ctx, err)
	}

	settings, err := h.notifications.Settings(ctx, userID)
	if err != nil {
		return nil, problem(ctx, err)
	}

	return &NotificationSettingsOutput{Body: newNotificationSettings(settings)}, nil
}

func (h *NotificationHandler) putMailbox(ctx context.Context, input *PutMailboxNotificationInput) (*struct{}, error) {
	mailboxID, err := parseID(input.MailboxID)
	if err != nil {
		return nil, err
	}

	if err := h.notifications.SetMailboxNotify(ctx, UserFrom(ctx).ID, mailboxID, input.Body.Notify); err != nil {
		return nil, problem(ctx, err)
	}

	return nil, nil
}
