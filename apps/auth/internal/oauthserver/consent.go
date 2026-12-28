package oauthserver

import (
	"context"
	"net/http"
	"net/url"
	"time"
	"uuid"

	"github.com/danielgtaylor/huma/v2"

	"github.com/tahminator/forthepeople/internal/httpkit"
	"github.com/tahminator/forthepeople/internal/oauth"
	"github.com/tahminator/forthepeople/internal/users"
)

type ConsentHandler struct {
	service *Service
}

func NewConsentHandler(oauthService *Service) *ConsentHandler {
	return &ConsentHandler{service: oauthService}
}

type ConsentRequest struct {
	ClientName   string        `json:"clientName"`
	ClientHost   string        `json:"clientHost" doc:"Host that identifies the app: its client ID URL's host when verified"`
	Verified     bool          `json:"verified" doc:"True when the app proved its identity with a client metadata document on its own domain"`
	LogoURL      *string       `json:"logoUrl"`
	RedirectHost string        `json:"redirectHost" doc:"Where the user returns after deciding"`
	Resource     string        `json:"resource" doc:"The app's protected resource the token is for"`
	Scopes       []oauth.Scope `json:"scopes" nullable:"false"`
	ExpiresAt    time.Time     `json:"expiresAt"`
}

type ConsentDecisionBody struct {
	Scopes []oauth.Scope `json:"scopes" nullable:"false" minItems:"1"`
}

type ConsentRedirect struct {
	RedirectTo string `json:"redirectTo" doc:"URL to send the browser to"`
}

type OAuthGrant struct {
	ID         uuid.UUID     `json:"id"`
	ClientName string        `json:"clientName"`
	ClientHost string        `json:"clientHost"`
	Verified   bool          `json:"verified"`
	Resource   string        `json:"resource" doc:"The app's protected resource the grant is for"`
	Scopes     []oauth.Scope `json:"scopes" nullable:"false"`
	CreatedAt  time.Time     `json:"createdAt"`
	LastUsedAt *time.Time    `json:"lastUsedAt"`
	ExpiresAt  time.Time     `json:"expiresAt"`
}

type ConsentPathInput struct {
	RequestID string `path:"requestId" minLength:"43" maxLength:"43" pattern:"^[A-Za-z0-9_-]+$"`
}

type ApproveConsentInput struct {
	RequestID string `path:"requestId" minLength:"43" maxLength:"43" pattern:"^[A-Za-z0-9_-]+$"`
	Body      ConsentDecisionBody
}

type ConsentRequestOutput struct {
	Body ConsentRequest
}

type ConsentRedirectOutput struct {
	Body ConsentRedirect
}

type ListGrantsInput struct {
	httpkit.PageParams
}

type GrantPathInput struct {
	GrantID string `path:"grantId" format:"uuid"`
}

func (h *ConsentHandler) Register(api huma.API) {
	tags := []string{"oauth"}

	huma.Register(api, huma.Operation{
		OperationID: "get-oauth-request",
		Method:      http.MethodGet,
		Path:        "/oauth/requests/{requestId}",
		Summary:     "Describe a pending app authorization request for the consent page",
		Tags:        tags,
		Security:    httpkit.CookieAuth,
	}, h.get)

	huma.Register(api, huma.Operation{
		OperationID: "approve-oauth-request",
		Method:      http.MethodPost,
		Path:        "/oauth/requests/{requestId}/approve",
		Summary:     "Approve an app authorization request",
		Tags:        tags,
		Security:    httpkit.CookieAuth,
	}, h.approve)

	huma.Register(api, huma.Operation{
		OperationID: "deny-oauth-request",
		Method:      http.MethodPost,
		Path:        "/oauth/requests/{requestId}/deny",
		Summary:     "Deny an app authorization request",
		Tags:        tags,
		Security:    httpkit.CookieAuth,
	}, h.deny)

	huma.Register(api, huma.Operation{
		OperationID: "list-oauth-grants",
		Method:      http.MethodGet,
		Path:        "/oauth/grants",
		Summary:     "Apps the user has connected",
		Tags:        tags,
		Security:    httpkit.CookieAuth,
	}, h.listGrants)

	huma.Register(api, huma.Operation{
		OperationID:   "revoke-oauth-grant",
		Method:        http.MethodDelete,
		Path:          "/oauth/grants/{grantId}",
		Summary:       "Disconnect an app and revoke all of its tokens",
		Tags:          tags,
		Security:      httpkit.CookieAuth,
		DefaultStatus: http.StatusNoContent,
	}, h.revokeGrant)
}

func (h *ConsentHandler) get(ctx context.Context, input *ConsentPathInput) (*ConsentRequestOutput, error) {
	request, err := h.service.PendingRequest(ctx, input.RequestID)
	if err != nil {
		return nil, httpkit.Problem(ctx, err)
	}

	return &ConsentRequestOutput{Body: ConsentRequest{
		ClientName:   request.Client.ClientName,
		ClientHost:   clientHost(request.Client),
		Verified:     request.Client.Source == ClientSourceMetadataDocument,
		LogoURL:      verifiedLogo(request.Client),
		RedirectHost: redirectHost(request.RedirectURI),
		Resource:     request.Resource,
		Scopes:       request.Scopes,
		ExpiresAt:    request.ExpiresAt,
	}}, nil
}

func (h *ConsentHandler) approve(ctx context.Context, input *ApproveConsentInput) (*ConsentRedirectOutput, error) {
	redirectTo, err := h.service.Approve(ctx, users.Current(ctx).ID, input.RequestID, input.Body.Scopes)
	if err != nil {
		return nil, httpkit.Problem(ctx, err)
	}

	return &ConsentRedirectOutput{Body: ConsentRedirect{RedirectTo: redirectTo}}, nil
}

func (h *ConsentHandler) deny(ctx context.Context, input *ConsentPathInput) (*ConsentRedirectOutput, error) {
	redirectTo, err := h.service.Deny(ctx, input.RequestID)
	if err != nil {
		return nil, httpkit.Problem(ctx, err)
	}

	return &ConsentRedirectOutput{Body: ConsentRedirect{RedirectTo: redirectTo}}, nil
}

func (h *ConsentHandler) listGrants(ctx context.Context, input *ListGrantsInput) (*httpkit.PageOutput[OAuthGrant], error) {
	grants, total, err := h.service.ListGrants(ctx, users.Current(ctx).ID, input.Limit(), input.Offset())
	if err != nil {
		return nil, httpkit.Problem(ctx, err)
	}

	return &httpkit.PageOutput[OAuthGrant]{Body: httpkit.NewPage(httpkit.MapItems(grants, h.newOAuthGrant), input.PageParams, total)}, nil
}

func (h *ConsentHandler) revokeGrant(ctx context.Context, input *GrantPathInput) (*struct{}, error) {
	id, err := httpkit.ParseID(input.GrantID)
	if err != nil {
		return nil, err
	}

	if err := h.service.RevokeGrant(ctx, users.Current(ctx).ID, id); err != nil {
		return nil, httpkit.Problem(ctx, err)
	}

	return nil, nil
}

func (h *ConsentHandler) newOAuthGrant(grant Grant) OAuthGrant {
	client := Client{ID: grant.ClientID, Source: grant.ClientSource}

	return OAuthGrant{
		ID:         grant.ID,
		ClientName: grant.ClientName,
		ClientHost: clientHost(client),
		Verified:   grant.ClientSource == ClientSourceMetadataDocument,
		Resource:   grant.Resource,
		Scopes:     h.parsedScopes(grant.Scope),
		CreatedAt:  grant.CreatedAt,
		LastUsedAt: grant.LastUsedAt,
		ExpiresAt:  grant.ExpiresAt,
	}
}

func clientHost(client Client) string {
	if client.Source == ClientSourceMetadataDocument {
		return redirectHost(client.ID)
	}

	if client.ClientURI != nil {
		return redirectHost(*client.ClientURI)
	}

	return ""
}

func verifiedLogo(client Client) *string {
	if client.Source != ClientSourceMetadataDocument {
		return nil
	}

	return client.LogoURI
}

func redirectHost(raw string) string {
	parsed, err := url.Parse(raw)
	if err != nil {
		return ""
	}

	if parsed.Host != "" {
		return parsed.Host
	}

	return parsed.Scheme + ":"
}

func (h *ConsentHandler) parsedScopes(raw string) []oauth.Scope {
	scopes, err := h.service.Config().Scopes.Parse(raw)
	if err != nil || scopes == nil {
		return []oauth.Scope{}
	}

	return scopes
}
