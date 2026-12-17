package handler

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/tahminator/forthepeople/apps/fin/internal/domain"
	"github.com/tahminator/forthepeople/apps/fin/internal/repository"
	"github.com/tahminator/forthepeople/apps/fin/internal/service"
	"github.com/tahminator/forthepeople/internal/httpkit"
	"github.com/tahminator/forthepeople/internal/users"
)

type AdminUserHandler struct {
	users   repository.UserRepository
	service *service.UserService
}

func NewAdminUserHandler(users repository.UserRepository, userService *service.UserService) *AdminUserHandler {
	return &AdminUserHandler{users: users, service: userService}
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
	users, total, err := h.users.List(ctx, input.Limit(), input.Offset())
	if err != nil {
		return nil, problem(ctx, err)
	}

	return &httpkit.PageOutput[AllowedUser]{Body: httpkit.NewPage(httpkit.MapItems(users, newAllowedUser), input.PageParams, total)}, nil
}

func (h *AdminUserHandler) create(ctx context.Context, input *CreateAllowedUserInput) (*AllowedUserOutput, error) {
	user, err := h.service.Create(ctx, input.Body.Email, input.Body.IsAdmin)
	if err != nil {
		return nil, problem(ctx, err)
	}

	return &AllowedUserOutput{Body: newAllowedUser(user)}, nil
}

func (h *AdminUserHandler) update(ctx context.Context, input *UpdateAllowedUserInput) (*AllowedUserOutput, error) {
	id, err := httpkit.ParseID(input.UserID)
	if err != nil {
		return nil, err
	}

	user, err := h.service.Update(ctx, users.Current(ctx), id, domain.UserUpdate{
		Email:             input.Body.Email,
		IsAdmin:           input.Body.IsAdmin,
		ConnectionsLinked: input.Body.ConnectionsLinked,
	})
	if err != nil {
		return nil, problem(ctx, err)
	}

	return &AllowedUserOutput{Body: newAllowedUser(user)}, nil
}

func (h *AdminUserHandler) remove(ctx context.Context, input *AllowedUserPathInput) (*struct{}, error) {
	id, err := httpkit.ParseID(input.UserID)
	if err != nil {
		return nil, err
	}

	if err := h.service.Delete(ctx, users.Current(ctx), id); err != nil {
		return nil, problem(ctx, err)
	}

	return nil, nil
}
