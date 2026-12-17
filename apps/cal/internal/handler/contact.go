package handler

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/tahminator/forthepeople/apps/cal/internal/service"
	"github.com/tahminator/forthepeople/internal/httpkit"
	"github.com/tahminator/forthepeople/internal/users"
)

type ContactHandler struct {
	contacts *service.ContactService
}

func NewContactHandler(contacts *service.ContactService) *ContactHandler {
	return &ContactHandler{contacts: contacts}
}

func (h *ContactHandler) Register(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "search-contacts",
		Method:      http.MethodGet,
		Path:        "/contacts",
		Summary:     "Suggest guests from past events and Google Contacts",
		Tags:        []string{"contacts"},
		Security:    httpkit.CookieAuth,
	}, h.suggest)
}

func (h *ContactHandler) suggest(ctx context.Context, input *SearchContactsInput) (*ContactListOutput, error) {
	contacts, err := h.contacts.Suggest(ctx, users.Current(ctx), input.Q)
	if err != nil {
		return nil, problem(ctx, err)
	}

	return &ContactListOutput{Body: ContactList{Items: httpkit.MapItems(contacts, newContact)}}, nil
}
