package handler

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/tahminator/forthepeople/apps/auth/internal/service"
	"github.com/tahminator/forthepeople/internal/httpkit"
	"github.com/tahminator/forthepeople/internal/users"
)

type AdminHandler struct {
	access *service.AccessService
}

func NewAdminHandler(access *service.AccessService) *AdminHandler {
	return &AdminHandler{access: access}
}

func (h *AdminHandler) Register(api huma.API) {
	tags := []string{"admin"}

	huma.Register(api, huma.Operation{
		OperationID: "list-members",
		Method:      http.MethodGet,
		Path:        "/users",
		Summary:     "List people and their access; app admins see the people in their apps",
		Tags:        tags,
		Security:    httpkit.CookieAuth,
	}, h.list)

	huma.Register(api, huma.Operation{
		OperationID:   "create-member",
		Method:        http.MethodPost,
		Path:          "/users",
		Summary:       "Give a Google account email access to apps",
		Tags:          tags,
		Security:      httpkit.CookieAuth,
		DefaultStatus: http.StatusCreated,
	}, h.create)

	huma.Register(api, huma.Operation{
		OperationID: "update-member",
		Method:      http.MethodPut,
		Path:        "/users/{userId}",
		Summary:     "Change a person's email, global admin or app access; removed access deletes their data in that app",
		Tags:        tags,
		Security:    httpkit.CookieAuth,
	}, h.update)

	huma.Register(api, huma.Operation{
		OperationID:   "delete-member",
		Method:        http.MethodDelete,
		Path:          "/users/{userId}",
		Summary:       "Remove a person and their data in every app",
		Tags:          tags,
		Security:      httpkit.CookieAuth,
		DefaultStatus: http.StatusNoContent,
	}, h.remove)
}

func (h *AdminHandler) list(ctx context.Context, input *ListMembersInput) (*httpkit.PageOutput[Member], error) {
	members, total, err := h.access.List(ctx, users.Current(ctx), input.Limit(), input.Offset())
	if err != nil {
		return nil, problem(ctx, err)
	}

	return &httpkit.PageOutput[Member]{Body: httpkit.NewPage(httpkit.MapItems(members, newMember), input.PageParams, total)}, nil
}

func (h *AdminHandler) create(ctx context.Context, input *CreateMemberInput) (*MemberOutput, error) {
	member, err := h.access.Create(ctx, users.Current(ctx), input.Body.input())
	if err != nil {
		return nil, problem(ctx, err)
	}

	return &MemberOutput{Body: newMember(member)}, nil
}

func (h *AdminHandler) update(ctx context.Context, input *UpdateMemberInput) (*MemberOutput, error) {
	id, err := httpkit.ParseID(input.UserID)
	if err != nil {
		return nil, err
	}

	member, err := h.access.Update(ctx, users.Current(ctx), id, input.Body.input())
	if err != nil {
		return nil, problem(ctx, err)
	}

	return &MemberOutput{Body: newMember(member)}, nil
}

func (h *AdminHandler) remove(ctx context.Context, input *MemberPathInput) (*struct{}, error) {
	id, err := httpkit.ParseID(input.UserID)
	if err != nil {
		return nil, err
	}

	if err := h.access.Delete(ctx, users.Current(ctx), id); err != nil {
		return nil, problem(ctx, err)
	}

	return nil, nil
}
