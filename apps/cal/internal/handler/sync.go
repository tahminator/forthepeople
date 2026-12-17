package handler

import (
	"context"
	"net/http"
	"uuid"

	"github.com/danielgtaylor/huma/v2"

	"github.com/tahminator/forthepeople/apps/cal/internal/service"
	"github.com/tahminator/forthepeople/internal/httpkit"
	"github.com/tahminator/forthepeople/internal/users"
)

type SyncHandler struct {
	sync *service.SyncService
}

func NewSyncHandler(sync *service.SyncService) *SyncHandler {
	return &SyncHandler{sync: sync}
}

func (h *SyncHandler) Register(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "sync-accounts",
		Method:      http.MethodPost,
		Path:        "/sync",
		Summary:     "Sync calendars and events for one account or all of them",
		Tags:        []string{"sync"},
		Security:    httpkit.CookieAuth,
	}, h.syncNow)
}

func (h *SyncHandler) syncNow(ctx context.Context, input *SyncInput) (*SyncOutput, error) {
	var accountID *uuid.UUID

	if input.Account != "" && input.Account != "all" {
		id, err := httpkit.ParseID(input.Account)
		if err != nil {
			return nil, err
		}

		accountID = &id
	}

	results, err := h.sync.SyncNow(ctx, users.Current(ctx), accountID)
	if err != nil {
		return nil, problem(ctx, err)
	}

	return &SyncOutput{Body: SyncResult{Results: httpkit.MapItems(results, newSyncOutcome)}}, nil
}
