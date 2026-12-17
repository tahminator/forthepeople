package handler

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/tahminator/forthepeople/apps/fin/internal/service"
	"github.com/tahminator/forthepeople/internal/session"
	"github.com/tahminator/forthepeople/internal/users"
)

type AccountDeletionHandler struct {
	users   *service.UserService
	cookies session.CookieConfig
}

func NewAccountDeletionHandler(users *service.UserService, cookies session.CookieConfig) *AccountDeletionHandler {
	return &AccountDeletionHandler{users: users, cookies: cookies}
}

func (h *AccountDeletionHandler) Register(api huma.API) {
	huma.Register(api, users.DeleteMeOperation(), h.remove)
}

type DeletedAccount struct {
	UnrevokedInstitutions []string `json:"unrevokedInstitutions" nullable:"false" doc:"Banks that could not be disconnected at Plaid; remove them from the Plaid dashboard"`
}

type DeleteAccountOutput struct {
	SetCookie http.Cookie `header:"Set-Cookie"`
	Body      DeletedAccount
}

func (h *AccountDeletionHandler) remove(ctx context.Context, input *users.DeleteAccountInput) (*DeleteAccountOutput, error) {
	unrevoked, err := h.users.DeleteAccount(ctx, users.Current(ctx), input.Body.Confirmation)
	if err != nil {
		return nil, problem(ctx, err)
	}

	return &DeleteAccountOutput{
		SetCookie: *h.cookies.Cleared(),
		Body:      DeletedAccount{UnrevokedInstitutions: unrevoked},
	}, nil
}
