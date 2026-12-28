package handler

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/tahminator/forthepeople/apps/fin/internal/domain"
	"github.com/tahminator/forthepeople/apps/fin/internal/repository"
	"github.com/tahminator/forthepeople/apps/fin/internal/service"
	"github.com/tahminator/forthepeople/internal/httpkit"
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
		Summary:     "List fin's users with their provider keys and connection counts",
		Tags:        tags,
		Security:    httpkit.CookieAuth,
	}, h.list)

	huma.Register(api, huma.Operation{
		OperationID: "update-allowed-user",
		Method:      http.MethodPut,
		Path:        "/users/{userId}",
		Summary:     "Change a user's lifetime connection count",
		Tags:        tags,
		Security:    httpkit.CookieAuth,
	}, h.update)
}

func (h *AdminUserHandler) list(ctx context.Context, input *ListAllowedUsersInput) (*httpkit.PageOutput[AllowedUser], error) {
	users, total, err := h.users.List(ctx, input.Limit(), input.Offset())
	if err != nil {
		return nil, problem(ctx, err)
	}

	return &httpkit.PageOutput[AllowedUser]{Body: httpkit.NewPage(httpkit.MapItems(users, newAllowedUser), input.PageParams, total)}, nil
}

func (h *AdminUserHandler) update(ctx context.Context, input *UpdateAllowedUserInput) (*AllowedUserOutput, error) {
	id, err := httpkit.ParseID(input.UserID)
	if err != nil {
		return nil, err
	}

	user, err := h.service.Update(ctx, id, domain.UserUpdate{ConnectionsLinked: input.Body.ConnectionsLinked})
	if err != nil {
		return nil, problem(ctx, err)
	}

	return &AllowedUserOutput{Body: newAllowedUser(user)}, nil
}
