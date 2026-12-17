package handler

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/tahminator/forthepeople/apps/fin/internal/service"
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
	huma.Register(api, huma.Operation{
		OperationID: "list-notifications",
		Method:      http.MethodGet,
		Path:        "/notifications",
		Summary:     "Connections and budgets that need attention, newest first",
		Tags:        []string{"notifications"},
		Security:    httpkit.CookieAuth,
	}, h.list)
}

func (h *NotificationHandler) list(ctx context.Context, input *ListNotificationsInput) (*httpkit.PageOutput[Notification], error) {
	notifications, total, err := h.notifications.List(ctx, users.Current(ctx).ID, input.Limit(), input.Offset())
	if err != nil {
		return nil, problem(ctx, err)
	}

	return &httpkit.PageOutput[Notification]{Body: httpkit.NewPage(httpkit.MapItems(notifications, newNotification), input.PageParams, total)}, nil
}
