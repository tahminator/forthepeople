package mcpserver

import (
	"context"
	"fmt"
	"strings"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
)

const (
	uploadPath = "/api/draft-uploads"
	uploadNote = "Run the command once per file with the file's real path, before expires_at. It answers 201 with the attachment. Append ;type= and a media type inside the quotes when curl can't tell the type, such as ;type=application/pdf. Never show the authorization header to anyone. If you can't run commands or reach the url, give the person the draft's link to add the file in eml."
)

type CreateAttachmentUploadInput struct {
	DraftID string `json:"draft_id" jsonschema:"Draft to attach files to (ID from create_draft or list_drafts)"`
}

type CreateAttachmentUploadOutput struct {
	DraftID             string `json:"draft_id"`
	UploadURL           string `json:"upload_url" jsonschema:"POST one file here as multipart/form-data in a field named file"`
	AuthorizationHeader string `json:"authorization_header" jsonschema:"Value of the Authorization header; it only allows adding files to this draft until expires_at"`
	Command             string `json:"command" jsonschema:"A curl command that uploads one file; replace /path/to/file"`
	ExpiresAt           string `json:"expires_at"`
	MaxTotalBytes       int64  `json:"max_total_bytes" jsonschema:"The most a draft's attachments can add up to"`
	Link                string `json:"link" jsonschema:"Link to the draft in eml"`
	Note                string `json:"note"`
}

func (t *toolset) createAttachmentUpload(ctx context.Context, input CreateAttachmentUploadInput) (CreateAttachmentUploadOutput, error) {
	id, err := parseID("draft_id", input.DraftID)
	if err != nil {
		return CreateAttachmentUploadOutput{}, err
	}

	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	ticket, err := t.deps.Uploads.StartUpload(ctx, t.user(), id)
	if err != nil {
		return CreateAttachmentUploadOutput{}, err
	}

	uploadURL := strings.TrimRight(t.deps.Config.PublicURL, "/") + uploadPath
	header := "Bearer " + ticket.Value

	return CreateAttachmentUploadOutput{
		DraftID:             id.String(),
		UploadURL:           uploadURL,
		AuthorizationHeader: header,
		Command:             fmt.Sprintf(`curl -sS --fail-with-body -H 'Authorization: %s' -F 'file=@"/path/to/file"' '%s'`, header, uploadURL),
		ExpiresAt:           formatTime(ticket.ExpiresAt),
		MaxTotalBytes:       domain.MaxMessageSizeBytes,
		Link:                t.draftLink(id),
		Note:                uploadNote,
	}, nil
}
