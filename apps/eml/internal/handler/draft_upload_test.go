package handler_test

import (
	"bytes"
	"context"
	"mime/multipart"
	"net/http"
	"testing"
	"time"
	"uuid"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/humatest"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/apps/eml/internal/handler"
	"github.com/tahminator/forthepeople/apps/eml/internal/repository"
	"github.com/tahminator/forthepeople/apps/eml/internal/service"
	"github.com/tahminator/forthepeople/internal/encryption"
	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/users"
)

type uploadDrafts struct {
	repository.DraftRepository
	userID  uuid.UUID
	draftID uuid.UUID
	added   []domain.NewDraftAttachment
}

func (d *uploadDrafts) Find(_ context.Context, userID, draftID uuid.UUID) (domain.Draft, error) {
	if userID != d.userID || draftID != d.draftID {
		return domain.Draft{}, errs.ErrNotFound
	}

	return domain.Draft{ID: draftID, UserID: userID}, nil
}

func (d *uploadDrafts) Attachments(context.Context, uuid.UUID, uuid.UUID) ([]domain.DraftAttachment, error) {
	return nil, nil
}

func (d *uploadDrafts) AddAttachment(_ context.Context, _, _ uuid.UUID, attachment domain.NewDraftAttachment) (domain.DraftAttachment, error) {
	d.added = append(d.added, attachment)

	return domain.DraftAttachment{ID: uuid.New(), Filename: attachment.Filename, MIMEType: attachment.MIMEType, SizeBytes: int64(len(attachment.Content))}, nil
}

func multipartFiles(t *testing.T, names ...string) (string, *bytes.Buffer) {
	t.Helper()

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	for _, name := range names {
		part, err := writer.CreateFormFile("file", name)
		if err != nil {
			t.Fatal(err)
		}

		_, _ = part.Write([]byte("%PDF"))
	}

	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}

	return "Content-Type: " + writer.FormDataContentType(), body
}

func TestDraftUpload(t *testing.T) {
	user := newUser()
	drafts := &uploadDrafts{userID: user.ID, draftID: uuid.New()}

	sealer, err := encryption.New([]byte("0123456789abcdef0123456789abcdef"))
	if err != nil {
		t.Fatal(err)
	}

	uploads := service.NewDraftUploadService(service.NewDraftService(service.DraftDependencies{Drafts: drafts}), sealer, time.Now)

	ticket, err := uploads.StartUpload(t.Context(), users.User{ID: user.ID}, drafts.draftID)
	if err != nil {
		t.Fatal(err)
	}

	_, api := humatest.New(t)
	handler.NewDraftUploadHandler(uploads).Register(huma.NewGroup(api, "/api"))

	tests := []struct {
		name          string
		authorization string
		files         []string
		status        int
	}{
		{name: "valid ticket attaches the file", authorization: "Bearer " + ticket.Value, files: []string{"report.pdf"}, status: http.StatusCreated},
		{name: "two files are refused instead of dropping one", authorization: "Bearer " + ticket.Value, files: []string{"a.pdf", "b.pdf"}, status: http.StatusUnprocessableEntity},
		{name: "missing ticket", files: []string{"report.pdf"}, status: http.StatusUnauthorized},
		{name: "forged ticket", authorization: "Bearer eml_up_forged", files: []string{"report.pdf"}, status: http.StatusUnauthorized},
		{name: "wrong scheme", authorization: "Basic " + ticket.Value, files: []string{"report.pdf"}, status: http.StatusUnauthorized},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			drafts.added = nil
			contentType, body := multipartFiles(t, tt.files...)

			rec := api.Post("/api/draft-uploads", contentType, "Authorization: "+tt.authorization, body)
			if rec.Code != tt.status {
				t.Fatalf("status = %d, want %d: %s", rec.Code, tt.status, rec.Body)
			}

			if attached := len(drafts.added) == 1; attached != (tt.status == http.StatusCreated) {
				t.Errorf("added = %+v", drafts.added)
			}
		})
	}

	drafts.draftID = uuid.New()
	contentType, body := multipartFiles(t, "report.pdf")

	if rec := api.Post("/api/draft-uploads", contentType, "Authorization: Bearer "+ticket.Value, body); rec.Code != http.StatusNotFound {
		t.Errorf("upload after the draft is gone = %d, want 404", rec.Code)
	}
}
