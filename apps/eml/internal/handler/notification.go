package handler

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/tahminator/forthepeople/apps/eml/internal/service"
	"github.com/tahminator/forthepeople/internal/httpkit"
	"github.com/tahminator/forthepeople/internal/users"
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
		Security:    httpkit.CookieAuth,
	}, h.settings)

	huma.Register(api, huma.Operation{
		OperationID: "patch-notification-settings",
		Method:      http.MethodPatch,
		Path:        "/notifications/settings",
		Summary:     "Turn message previews in notifications on or off",
		Tags:        tags,
		Security:    httpkit.CookieAuth,
	}, h.patchSettings)

	huma.Register(api, huma.Operation{
		OperationID:   "put-mailbox-notification",
		Method:        http.MethodPut,
		Path:          "/notifications/mailboxes/{mailboxId}",
		Summary:       "Turn new mail notifications on or off for one mailbox",
		Tags:          tags,
		Security:      httpkit.CookieAuth,
		DefaultStatus: http.StatusNoContent,
	}, h.putMailbox)
}

func (h *NotificationHandler) settings(ctx context.Context, _ *struct{}) (*NotificationSettingsOutput, error) {
	settings, err := h.notifications.Settings(ctx, users.Current(ctx).ID)
	if err != nil {
		return nil, problem(ctx, err)
	}

	return &NotificationSettingsOutput{Body: newNotificationSettings(settings)}, nil
}

func (h *NotificationHandler) patchSettings(ctx context.Context, input *PatchNotificationSettingsInput) (*NotificationSettingsOutput, error) {
	userID := users.Current(ctx).ID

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
	mailboxID, err := httpkit.ParseID(input.MailboxID)
	if err != nil {
		return nil, err
	}

	if err := h.notifications.SetMailboxNotify(ctx, users.Current(ctx).ID, mailboxID, input.Body.Notify); err != nil {
		return nil, problem(ctx, err)
	}

	return nil, nil
}
