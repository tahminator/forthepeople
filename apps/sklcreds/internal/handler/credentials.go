package handler

import (
	"context"
	"errors"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/tahminator/forthepeople/apps/sklcreds/internal/domain"
	"github.com/tahminator/forthepeople/apps/sklcreds/internal/service"
	"github.com/tahminator/forthepeople/internal/httpkit"
	"github.com/tahminator/forthepeople/internal/users"
)

type CredentialHandler struct {
	credentials *service.CredentialService
}

func NewCredentialHandler(credentials *service.CredentialService) *CredentialHandler {
	return &CredentialHandler{credentials: credentials}
}

func (h *CredentialHandler) Register(api huma.API) {
	tags := []string{"credentials"}

	huma.Register(api, huma.Operation{
		OperationID: "get-credentials",
		Method:      http.MethodGet,
		Path:        "/credentials",
		Summary:     "The saved school login, without its password or authenticator key",
		Tags:        tags,
		Security:    httpkit.CookieAuth,
	}, h.get)

	huma.Register(api, huma.Operation{
		OperationID: "save-credentials",
		Method:      http.MethodPut,
		Path:        "/credentials",
		Summary:     "Save or replace the school email, password and authenticator key",
		Tags:        tags,
		Security:    httpkit.CookieAuth,
	}, h.save)

	huma.Register(api, huma.Operation{
		OperationID:   "delete-credentials",
		Method:        http.MethodDelete,
		Path:          "/credentials",
		Summary:       "Delete the saved school login",
		Tags:          tags,
		Security:      httpkit.CookieAuth,
		DefaultStatus: http.StatusNoContent,
	}, h.delete)

	huma.Register(api, huma.Operation{
		OperationID: "test-credentials",
		Method:      http.MethodPost,
		Path:        "/credentials/test",
		Summary:     "Return exactly what the get_credentials MCP tool returns",
		Tags:        tags,
		Security:    httpkit.CookieAuth,
	}, h.test)
}

func (h *CredentialHandler) get(ctx context.Context, _ *struct{}) (*CredentialStatusOutput, error) {
	credentials, err := h.credentials.Find(ctx, users.Current(ctx).ID)
	if errors.Is(err, domain.ErrNoCredentials) {
		return &CredentialStatusOutput{}, nil
	}

	if err != nil {
		return nil, problem(ctx, err)
	}

	saved := toSavedCredentials(credentials)

	return &CredentialStatusOutput{Body: CredentialStatus{Credentials: &saved}}, nil
}

func (h *CredentialHandler) save(ctx context.Context, input *SaveCredentialsInput) (*SavedCredentialsOutput, error) {
	credentials, err := h.credentials.Save(ctx, users.Current(ctx).ID, service.CredentialInput{
		Email:         input.Body.Email,
		Password:      input.Body.Password,
		Authenticator: input.Body.Authenticator,
	})
	if err != nil {
		return nil, problem(ctx, err)
	}

	return &SavedCredentialsOutput{Body: toSavedCredentials(credentials)}, nil
}

func (h *CredentialHandler) delete(ctx context.Context, _ *struct{}) (*struct{}, error) {
	if err := h.credentials.Delete(ctx, users.Current(ctx).ID); err != nil {
		return nil, problem(ctx, err)
	}

	return nil, nil
}

func (h *CredentialHandler) test(ctx context.Context, _ *struct{}) (*LoginOutput, error) {
	login, err := h.credentials.Login(ctx, users.Current(ctx).ID)
	if err != nil {
		return nil, problem(ctx, err)
	}

	return &LoginOutput{Body: toLogin(login)}, nil
}
