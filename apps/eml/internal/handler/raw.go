package handler

import (
	"context"
	"mime"
	"net/http"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/danielgtaylor/huma/v2"

	"github.com/tahminator/forthepeople/apps/eml/internal/service"
	"github.com/tahminator/forthepeople/internal/httpkit"
	"github.com/tahminator/forthepeople/internal/users"
)

const (
	rawPolicy         = "default-src 'none'; sandbox"
	attachmentType    = "application/octet-stream"
	fallbackFilename  = "attachment"
	maxFilenameLength = 150
)

func (h *ThreadHandler) registerRaw(api huma.API, tags []string) {
	huma.Register(api, huma.Operation{
		OperationID: "get-attachment",
		Method:      http.MethodGet,
		Path:        "/messages/{messageId}/attachments/{attachmentId}",
		Summary:     "An attachment's bytes, fetched from the mail server; downloaded unless requested inline and its content is an image, PDF, audio, video or text",
		Tags:        tags,
		Security:    httpkit.CookieAuth,
		Responses: map[string]*huma.Response{
			"200": {Description: "The attachment", Content: map[string]*huma.MediaType{"application/octet-stream": {}}},
		},
	}, h.attachment)

	huma.Register(api, huma.Operation{
		OperationID: "get-image-proxy",
		Method:      http.MethodGet,
		Path:        "/image-proxy",
		Summary:     "A remote image referenced by one of the user's messages, fetched by the server so the sender never sees the user's address",
		Tags:        tags,
		Security:    httpkit.CookieAuth,
		Responses: map[string]*huma.Response{
			"200": {Description: "The image", Content: map[string]*huma.MediaType{"image/*": {}}},
		},
	}, h.imageProxy)
}

func (h *ThreadHandler) attachment(ctx context.Context, input *AttachmentInput) (*RawOutput, error) {
	messageID, err := httpkit.ParseID(input.MessageID)
	if err != nil {
		return nil, err
	}

	attachmentID, err := httpkit.ParseID(input.AttachmentID)
	if err != nil {
		return nil, err
	}

	content, err := h.messages.Attachment(ctx, users.Current(ctx), messageID, attachmentID)
	if err != nil {
		return nil, problem(ctx, err)
	}

	output := &RawOutput{
		ContentType:        attachmentType,
		ContentTypeOptions: "nosniff",
		CacheControl:       "private, no-store",
		Policy:             rawPolicy,
		ReferrerPolicy:     "no-referrer",
		Body:               content.Data,
	}

	disposition := "attachment"

	if input.Inline {
		if previewType := service.SniffPreviewType(content.Data); previewType != "" {
			disposition = "inline"
			output.ContentType = previewType
		}
	}

	output.ContentDisposition = mime.FormatMediaType(disposition, map[string]string{"filename": SafeFilename(content.Attachment.Filename)})

	return output, nil
}

func (h *ThreadHandler) imageProxy(ctx context.Context, input *ImageProxyInput) (*RawOutput, error) {
	messageID, err := httpkit.ParseID(input.Message)
	if err != nil {
		return nil, err
	}

	image, err := h.messages.ProxyImage(ctx, users.Current(ctx), messageID, input.URL)
	if err != nil {
		return nil, problem(ctx, err)
	}

	return &RawOutput{
		ContentType:        image.ContentType,
		ContentDisposition: "inline",
		ContentTypeOptions: "nosniff",
		CacheControl:       "private, max-age=86400",
		Policy:             rawPolicy,
		ReferrerPolicy:     "no-referrer",
		Body:               image.Data,
	}, nil
}

func SafeFilename(name string) string {
	var builder strings.Builder

	for _, r := range name {
		switch {
		case r == '/' || r == '\\' || r == '"' || r == ';' || r == ':' || r == utf8.RuneError:
			builder.WriteRune('_')
		case unicode.IsControl(r) || unicode.Is(unicode.Cf, r):
			continue
		default:
			builder.WriteRune(r)
		}
	}

	cleaned := strings.Trim(strings.TrimSpace(builder.String()), ".")

	if runes := []rune(cleaned); len(runes) > maxFilenameLength {
		cleaned = string(runes[:maxFilenameLength])
	}

	if cleaned == "" {
		return fallbackFilename
	}

	return cleaned
}
