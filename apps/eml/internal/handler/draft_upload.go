package handler

import (
	"context"
	"io"
	"net/http"
	"strings"

	"github.com/danielgtaylor/huma/v2"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/apps/eml/internal/service"
)

type uploadGrantKey struct{}

type DraftUploadHandler struct {
	uploads *service.DraftUploadService
}

func NewDraftUploadHandler(uploads *service.DraftUploadService) *DraftUploadHandler {
	return &DraftUploadHandler{uploads: uploads}
}

func (h *DraftUploadHandler) Register(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID:   "upload-draft-attachment",
		Method:        http.MethodPost,
		Path:          "/draft-uploads",
		Summary:       "Attach one file to a draft with the short-lived upload link from the create_attachment_upload MCP tool, sent as a bearer Authorization header",
		Tags:          []string{"drafts"},
		DefaultStatus: http.StatusCreated,
		MaxBodyBytes:  domain.MaxMessageSizeBytes + 1<<20,
		Middlewares:   huma.Middlewares{h.requireTicket(api)},
	}, h.upload)
}

func (h *DraftUploadHandler) requireTicket(api huma.API) func(ctx huma.Context, next func(huma.Context)) {
	return func(ctx huma.Context, next func(huma.Context)) {
		scheme, ticket, _ := strings.Cut(ctx.Header("Authorization"), " ")

		grant, err := h.uploads.Verify(strings.TrimSpace(ticket))
		if err != nil || !strings.EqualFold(scheme, "Bearer") {
			ctx.SetHeader("WWW-Authenticate", "Bearer")

			_ = huma.WriteErr(api, ctx, http.StatusUnauthorized, "this upload link is invalid or has expired; ask for a new one")

			return
		}

		next(huma.WithValue(ctx, uploadGrantKey{}, grant))
	}
}

func (h *DraftUploadHandler) upload(ctx context.Context, input *UploadDraftAttachmentInput) (*DraftAttachmentOutput, error) {
	grant, ok := ctx.Value(uploadGrantKey{}).(domain.DraftUploadGrant)
	if !ok {
		return nil, huma.Error401Unauthorized("an upload link is required")
	}

	files := input.RawBody.Data().File
	if len(files) != 1 {
		return nil, huma.Error422UnprocessableEntity("send exactly one file per request")
	}

	content, err := io.ReadAll(io.LimitReader(files[0], domain.MaxMessageSizeBytes+1))
	if err != nil {
		return nil, huma.Error400BadRequest("could not read the upload")
	}

	attachment, err := h.uploads.Upload(ctx, grant, service.NewAttachment{
		Filename: files[0].Filename,
		MIMEType: files[0].ContentType,
		Content:  content,
	})
	if err != nil {
		return nil, problem(ctx, err)
	}

	return &DraftAttachmentOutput{Body: newDraftAttachment(attachment)}, nil
}
