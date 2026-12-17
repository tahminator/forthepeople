package handler

import (
	"context"
	"net/http"
	"strings"

	"github.com/danielgtaylor/huma/v2"

	"github.com/tahminator/forthepeople/apps/fin/internal/service"
	"github.com/tahminator/forthepeople/internal/httpkit"
	"github.com/tahminator/forthepeople/internal/users"
)

type TransactionImportHandler struct {
	service *service.TransactionImportService
}

func NewTransactionImportHandler(importService *service.TransactionImportService) *TransactionImportHandler {
	return &TransactionImportHandler{service: importService}
}

func (h *TransactionImportHandler) Register(api huma.API) {
	tags := []string{"accounts"}

	huma.Register(api, huma.Operation{
		OperationID: "get-account-import",
		Method:      http.MethodGet,
		Path:        "/accounts/{accountId}/import",
		Summary:     "Whether an account's bank export can be imported, and what was imported",
		Tags:        tags,
		Security:    httpkit.CookieAuth,
	}, h.status)

	huma.Register(api, huma.Operation{
		OperationID:  "import-account-transactions",
		Method:       http.MethodPost,
		Path:         "/accounts/{accountId}/import",
		Summary:      "Import transactions older than the bank sync's history from the bank's CSV export",
		Tags:         tags,
		Security:     httpkit.CookieAuth,
		MaxBodyBytes: maxImportBytes * 2,
	}, h.importFile)

	huma.Register(api, huma.Operation{
		OperationID: "clear-account-import",
		Method:      http.MethodDelete,
		Path:        "/accounts/{accountId}/import",
		Summary:     "Remove every imported transaction from an account",
		Tags:        tags,
		Security:    httpkit.CookieAuth,
	}, h.clear)
}

func (h *TransactionImportHandler) status(ctx context.Context, input *GetAccountInput) (*AccountImportOutput, error) {
	id, err := httpkit.ParseID(input.AccountID)
	if err != nil {
		return nil, err
	}

	status, err := h.service.Status(ctx, users.Current(ctx).ID, id)
	if err != nil {
		return nil, problem(ctx, err)
	}

	return &AccountImportOutput{Body: newAccountImport(status)}, nil
}

func (h *TransactionImportHandler) importFile(ctx context.Context, input *ImportTransactionsInput) (*ImportResultOutput, error) {
	id, err := httpkit.ParseID(input.AccountID)
	if err != nil {
		return nil, err
	}

	result, err := h.service.Import(ctx, users.Current(ctx).ID, id, strings.NewReader(input.Body.CSV))
	if err != nil {
		return nil, problem(ctx, err)
	}

	return &ImportResultOutput{Body: ImportResult{
		Rows:             result.Rows,
		Imported:         result.Imported,
		Overlapping:      result.Overlapping,
		ProviderStartsOn: result.ProviderStart.Format(dateLayout),
	}}, nil
}

func (h *TransactionImportHandler) clear(ctx context.Context, input *GetAccountInput) (*ClearImportedOutput, error) {
	id, err := httpkit.ParseID(input.AccountID)
	if err != nil {
		return nil, err
	}

	deleted, err := h.service.Clear(ctx, users.Current(ctx).ID, id)
	if err != nil {
		return nil, problem(ctx, err)
	}

	output := &ClearImportedOutput{}
	output.Body.Deleted = deleted

	return output, nil
}
