package users

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/tahminator/forthepeople/internal/httpkit"
)

type AccountDeletionHandler struct {
	users        *Service
	clearSession func() *http.Cookie
}

func NewAccountDeletionHandler(users *Service, clearSession func() *http.Cookie) *AccountDeletionHandler {
	return &AccountDeletionHandler{users: users, clearSession: clearSession}
}

func (h *AccountDeletionHandler) Register(api huma.API) {
	huma.Register(api, DeleteMeOperation(), h.remove)
}

func DeleteMeOperation() huma.Operation {
	return huma.Operation{
		OperationID: "delete-me",
		Method:      http.MethodDelete,
		Path:        "/me",
		Summary:     "Permanently delete the current user and all of their data",
		Tags:        []string{"auth"},
		Security:    httpkit.CookieAuth,
	}
}

type DeleteAccountBody struct {
	Confirmation string `json:"confirmation" maxLength:"100" doc:"Must be the exact phrase \"I want to delete my account\""`
}

type DeleteAccountInput struct {
	Body DeleteAccountBody
}

type DeleteAccountOutput struct {
	SetCookie http.Cookie `header:"Set-Cookie"`
}

func (h *AccountDeletionHandler) remove(ctx context.Context, input *DeleteAccountInput) (*DeleteAccountOutput, error) {
	if err := h.users.DeleteAccount(ctx, Current(ctx), input.Body.Confirmation); err != nil {
		return nil, httpkit.Problem(ctx, err)
	}

	return &DeleteAccountOutput{SetCookie: *h.clearSession()}, nil
}
