package handler

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/tahminator/forthepeople/apps/fin/internal/repository"
	"github.com/tahminator/forthepeople/apps/fin/internal/service"
	"github.com/tahminator/forthepeople/internal/httpkit"
	"github.com/tahminator/forthepeople/internal/users"
)

type SubscriptionHandler struct {
	streams       repository.RecurringStreamRepository
	subscriptions *service.SubscriptionService
}

func NewSubscriptionHandler(streams repository.RecurringStreamRepository, subscriptions *service.SubscriptionService) *SubscriptionHandler {
	return &SubscriptionHandler{streams: streams, subscriptions: subscriptions}
}

func (h *SubscriptionHandler) Register(api huma.API) {
	tags := []string{"subscriptions"}

	huma.Register(api, huma.Operation{
		OperationID: "list-subscriptions",
		Method:      http.MethodGet,
		Path:        "/subscriptions",
		Summary:     "Per-currency subscriptions with their monthly total",
		Tags:        tags,
		Security:    httpkit.CookieAuth,
	}, h.list)

	huma.Register(api, huma.Operation{
		OperationID: "get-subscription",
		Method:      http.MethodGet,
		Path:        "/subscriptions/{subscriptionId}",
		Summary:     "Get a subscription",
		Tags:        tags,
		Security:    httpkit.CookieAuth,
	}, h.get)

	huma.Register(api, huma.Operation{
		OperationID:   "remove-subscription",
		Method:        http.MethodDelete,
		Path:          "/subscriptions/{subscriptionId}",
		Summary:       "Mark a subscription as not a subscription",
		Tags:          tags,
		Security:      httpkit.CookieAuth,
		DefaultStatus: http.StatusNoContent,
	}, h.remove)
}

func (h *SubscriptionHandler) list(ctx context.Context, input *ListSubscriptionsInput) (*SubscriptionsOutput, error) {
	excludeAccountIDs, err := parseExcludeAccountIDs(input.ExcludeAccountID)
	if err != nil {
		return nil, err
	}

	userID := users.Current(ctx).ID
	filter := repository.SubscriptionFilter{ExcludeAccountIDs: excludeAccountIDs, ExcludeAccountTypes: input.ExcludeAccountType}

	streams, err := h.streams.ListSubscriptions(ctx, userID, filter)
	if err != nil {
		return nil, problem(ctx, err)
	}

	totals, err := h.streams.SubscriptionTotals(ctx, userID, filter)
	if err != nil {
		return nil, problem(ctx, err)
	}

	return &SubscriptionsOutput{Body: newSubscriptions(streams, totals)}, nil
}

func (h *SubscriptionHandler) get(ctx context.Context, input *SubscriptionPathInput) (*SubscriptionOutput, error) {
	id, err := httpkit.ParseID(input.SubscriptionID)
	if err != nil {
		return nil, err
	}

	stream, err := h.streams.GetSubscription(ctx, users.Current(ctx).ID, id)
	if err != nil {
		return nil, problem(ctx, err)
	}

	return &SubscriptionOutput{Body: newSubscription(stream)}, nil
}

func (h *SubscriptionHandler) remove(ctx context.Context, input *SubscriptionPathInput) (*struct{}, error) {
	id, err := httpkit.ParseID(input.SubscriptionID)
	if err != nil {
		return nil, err
	}

	if err := h.subscriptions.Remove(ctx, users.Current(ctx).ID, id); err != nil {
		return nil, problem(ctx, err)
	}

	return nil, nil
}
