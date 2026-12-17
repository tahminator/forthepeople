package users

import (
	"context"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/tahminator/forthepeople/internal/httpkit"
)

type TermsAccepter interface {
	AcceptTerms(ctx context.Context, actor User) (User, error)
}

type MeHandler struct {
	users          TermsAccepter
	termsUpdatedAt time.Time
}

func NewMeHandler(users TermsAccepter, termsUpdatedAt time.Time) *MeHandler {
	return &MeHandler{users: users, termsUpdatedAt: termsUpdatedAt}
}

func (h *MeHandler) Register(api huma.API, termsDescription string) {
	huma.Register(api, huma.Operation{
		OperationID: "get-me",
		Method:      http.MethodGet,
		Path:        "/me",
		Summary:     "Current user",
		Tags:        []string{"auth"},
		Security:    httpkit.CookieAuth,
	}, h.me)

	huma.Register(api, huma.Operation{
		OperationID: "accept-terms",
		Method:      http.MethodPut,
		Path:        "/me/terms",
		Summary:     "Accept the terms for the current user",
		Description: termsDescription,
		Tags:        []string{"auth"},
		Security:    httpkit.CookieAuth,
	}, h.acceptTerms)
}

func (h *MeHandler) me(ctx context.Context, _ *struct{}) (*MeOutput, error) {
	return &MeOutput{Body: newUser(Current(ctx), h.termsUpdatedAt)}, nil
}

func (h *MeHandler) acceptTerms(ctx context.Context, _ *struct{}) (*MeOutput, error) {
	accepted, err := h.users.AcceptTerms(ctx, Current(ctx))
	if err != nil {
		return nil, httpkit.Problem(ctx, err)
	}

	return &MeOutput{Body: newUser(accepted, h.termsUpdatedAt)}, nil
}
