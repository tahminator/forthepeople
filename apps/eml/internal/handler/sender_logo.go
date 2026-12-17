package handler

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/tahminator/forthepeople/apps/eml/internal/service"
	"github.com/tahminator/forthepeople/internal/httpkit"
)

const senderLogoPolicy = "default-src 'none'; style-src 'unsafe-inline'; sandbox"

type SenderLogoInput struct {
	Domain string `path:"domain" maxLength:"253" doc:"The sender's email domain, such as github.com"`
}

type SenderLogoHandler struct {
	logos *service.SenderLogoService
}

func NewSenderLogoHandler(logos *service.SenderLogoService) *SenderLogoHandler {
	return &SenderLogoHandler{logos: logos}
}

func (h *SenderLogoHandler) Register(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "get-sender-logo",
		Method:      http.MethodGet,
		Path:        "/sender-logos/{domain}",
		Summary:     "A sender domain's logo: its sanitized BIMI SVG, else its site icon; 404 when it has neither",
		Tags:        []string{"mail"},
		Security:    httpkit.CookieAuth,
		Responses: map[string]*huma.Response{
			"200": {Description: "The logo", Content: map[string]*huma.MediaType{"image/*": {}}},
		},
	}, h.logo)
}

func (h *SenderLogoHandler) logo(ctx context.Context, input *SenderLogoInput) (*RawOutput, error) {
	logo, err := h.logos.Logo(ctx, input.Domain)
	if err != nil {
		return nil, problem(ctx, err)
	}

	return &RawOutput{
		ContentType:        logo.ContentType,
		ContentDisposition: "inline",
		ContentTypeOptions: "nosniff",
		CacheControl:       "private, max-age=604800",
		Policy:             senderLogoPolicy,
		ReferrerPolicy:     "no-referrer",
		Body:               logo.Data,
	}, nil
}
