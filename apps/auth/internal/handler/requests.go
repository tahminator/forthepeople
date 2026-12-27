package handler

import (
	"context"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/tahminator/forthepeople/apps/auth/internal/service"
	"github.com/tahminator/forthepeople/internal/httpkit"
)

type SignInRequest struct {
	App       string    `json:"app" doc:"The app asking the person to sign in"`
	URL       string    `json:"url" format:"uri"`
	ExpiresAt time.Time `json:"expiresAt"`
}

type SignInRequestOutput struct {
	Body SignInRequest
}

type SignInRequestPathInput struct {
	RequestID string `path:"requestId" minLength:"43" maxLength:"43" pattern:"^[A-Za-z0-9_-]+$"`
}

type ContinueInput struct {
	RequestID string `path:"requestId" minLength:"43" maxLength:"43" pattern:"^[A-Za-z0-9_-]+$"`
	Session   string `cookie:"auth_session"`
}

type ContinueRedirect struct {
	RedirectTo string `json:"redirectTo" format:"uri" doc:"Where to send the browser: the app's callback with a code or an error"`
}

type ContinueOutput struct {
	Body ContinueRedirect
}

type RequestHandler struct {
	sso *service.SSOService
}

func NewRequestHandler(sso *service.SSOService) *RequestHandler {
	return &RequestHandler{sso: sso}
}

func (h *RequestHandler) RegisterPublic(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "get-sign-in-request",
		Method:      http.MethodGet,
		Path:        "/sso/requests/{requestId}",
		Summary:     "Describe a pending sign-in from an app",
		Tags:        []string{"sso"},
	}, h.get)
}

func (h *RequestHandler) Register(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "continue-sign-in-request",
		Method:      http.MethodPost,
		Path:        "/sso/requests/{requestId}/continue",
		Summary:     "Finish a pending sign-in as the signed-in person",
		Tags:        []string{"sso"},
		Security:    httpkit.CookieAuth,
	}, h.proceed)
}

func (h *RequestHandler) get(ctx context.Context, input *SignInRequestPathInput) (*SignInRequestOutput, error) {
	client, expiresAt, err := h.sso.Pending(ctx, input.RequestID)
	if err != nil {
		return nil, problem(ctx, err)
	}

	return &SignInRequestOutput{Body: SignInRequest{App: client.ID, URL: client.URL, ExpiresAt: expiresAt}}, nil
}

func (h *RequestHandler) proceed(ctx context.Context, input *ContinueInput) (*ContinueOutput, error) {
	signIn, ok := h.sso.SignedIn(ctx, input.Session)
	if !ok {
		return nil, huma.Error401Unauthorized("sign in required")
	}

	redirectTo, err := h.sso.Continue(ctx, input.RequestID, signIn)
	if err != nil {
		return nil, problem(ctx, err)
	}

	return &ContinueOutput{Body: ContinueRedirect{RedirectTo: redirectTo}}, nil
}
