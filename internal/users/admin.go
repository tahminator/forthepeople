package users

import (
	"context"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/tahminator/forthepeople/internal/httpkit"
)

type AdminUserHandler struct {
	users          AllowList
	service        *Service
	termsUpdatedAt time.Time
}

func NewAdminUserHandler(users AllowList, service *Service, termsUpdatedAt time.Time) *AdminUserHandler {
	return &AdminUserHandler{users: users, service: service, termsUpdatedAt: termsUpdatedAt}
}

func (h *AdminUserHandler) Register(api huma.API) {
	tags := []string{"admin"}

	huma.Register(api, huma.Operation{
		OperationID: "list-allowed-users",
		Method:      http.MethodGet,
		Path:        "/users",
		Summary:     "List allowed users",
		Tags:        tags,
		Security:    httpkit.CookieAuth,
	}, h.list)

	huma.Register(api, huma.Operation{
		OperationID:   "create-allowed-user",
		Method:        http.MethodPost,
		Path:          "/users",
		Summary:       "Allow a Google account email to sign in",
		Tags:          tags,
		Security:      httpkit.CookieAuth,
		DefaultStatus: http.StatusCreated,
	}, h.create)

	huma.Register(api, huma.Operation{
		OperationID: "update-allowed-user",
		Method:      http.MethodPut,
		Path:        "/users/{userId}",
		Summary:     "Change an allowed user's email or admin access",
		Tags:        tags,
		Security:    httpkit.CookieAuth,
	}, h.update)

	huma.Register(api, huma.Operation{
		OperationID:   "delete-allowed-user",
		Method:        http.MethodDelete,
		Path:          "/users/{userId}",
		Summary:       "Remove a user and all of their data",
		Tags:          tags,
		Security:      httpkit.CookieAuth,
		DefaultStatus: http.StatusNoContent,
	}, h.remove)
}

func (h *AdminUserHandler) list(ctx context.Context, input *ListAllowedUsersInput) (*httpkit.PageOutput[AllowedUser], error) {
	list, total, err := h.users.List(ctx, input.Limit(), input.Offset())
	if err != nil {
		return nil, httpkit.Problem(ctx, err)
	}

	return &httpkit.PageOutput[AllowedUser]{Body: httpkit.NewPage(httpkit.MapItems(list, h.allowedUser), input.PageParams, total)}, nil
}

func (h *AdminUserHandler) create(ctx context.Context, input *CreateAllowedUserInput) (*AllowedUserOutput, error) {
	created, err := h.service.Create(ctx, input.Body.Email, input.Body.IsAdmin)
	if err != nil {
		return nil, httpkit.Problem(ctx, err)
	}

	return &AllowedUserOutput{Body: h.allowedUser(created)}, nil
}

func (h *AdminUserHandler) update(ctx context.Context, input *UpdateAllowedUserInput) (*AllowedUserOutput, error) {
	id, err := httpkit.ParseID(input.UserID)
	if err != nil {
		return nil, err
	}

	updated, err := h.service.Update(ctx, Current(ctx), id, Update{
		Email:   input.Body.Email,
		IsAdmin: input.Body.IsAdmin,
	})
	if err != nil {
		return nil, httpkit.Problem(ctx, err)
	}

	return &AllowedUserOutput{Body: h.allowedUser(updated)}, nil
}

func (h *AdminUserHandler) remove(ctx context.Context, input *AllowedUserPathInput) (*struct{}, error) {
	id, err := httpkit.ParseID(input.UserID)
	if err != nil {
		return nil, err
	}

	if err := h.service.Delete(ctx, Current(ctx), id); err != nil {
		return nil, httpkit.Problem(ctx, err)
	}

	return nil, nil
}

func (h *AdminUserHandler) allowedUser(u User) AllowedUser {
	return newAllowedUser(u, h.termsUpdatedAt)
}
