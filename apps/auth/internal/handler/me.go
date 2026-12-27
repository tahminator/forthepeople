package handler

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/tahminator/forthepeople/apps/auth/internal/service"
	"github.com/tahminator/forthepeople/internal/httpkit"
	"github.com/tahminator/forthepeople/internal/users"
)

type MeHandler struct {
	access       *service.AccessService
	sso          *service.SSOService
	clearSession func() *http.Cookie
}

func NewMeHandler(access *service.AccessService, sso *service.SSOService, clearSession func() *http.Cookie) *MeHandler {
	return &MeHandler{access: access, sso: sso, clearSession: clearSession}
}

func (h *MeHandler) Register(api huma.API) {
	tags := []string{"auth"}

	huma.Register(api, huma.Operation{
		OperationID: "get-me",
		Method:      http.MethodGet,
		Path:        "/me",
		Summary:     "The signed-in person and the apps they can use",
		Tags:        tags,
		Security:    httpkit.CookieAuth,
	}, h.me)

	huma.Register(api, huma.Operation{
		OperationID:   "logout",
		Method:        http.MethodPost,
		Path:          "/auth/logout",
		Summary:       "Sign out here and in every app signed in through this session",
		Tags:          tags,
		Security:      httpkit.CookieAuth,
		DefaultStatus: http.StatusNoContent,
	}, h.logout)

	huma.Register(api, huma.Operation{
		OperationID: "delete-me",
		Method:      http.MethodDelete,
		Path:        "/me",
		Summary:     "Delete this person everywhere: their access, and their data in every app",
		Tags:        tags,
		Security:    httpkit.CookieAuth,
	}, h.remove)
}

func (h *MeHandler) me(ctx context.Context, _ *struct{}) (*MeOutput, error) {
	member, err := h.access.Member(ctx, users.Current(ctx))
	if err != nil {
		return nil, problem(ctx, err)
	}

	return &MeOutput{Body: newMe(member, h.access.Clients(), h.access.ManagedApps(member))}, nil
}

func (h *MeHandler) logout(ctx context.Context, input *SessionCookieInput) (*ClearedCookieOutput, error) {
	if signIn, ok := h.sso.SignedIn(ctx, input.Session); ok {
		if err := h.sso.SignOut(ctx, signIn.SessionID); err != nil {
			return nil, problem(ctx, err)
		}
	}

	return &ClearedCookieOutput{SetCookie: *h.clearSession()}, nil
}

func (h *MeHandler) remove(ctx context.Context, input *DeleteAccountInput) (*ClearedCookieOutput, error) {
	if err := h.access.DeleteAccount(ctx, users.Current(ctx), input.Body.Confirmation); err != nil {
		return nil, problem(ctx, err)
	}

	return &ClearedCookieOutput{SetCookie: *h.clearSession()}, nil
}
