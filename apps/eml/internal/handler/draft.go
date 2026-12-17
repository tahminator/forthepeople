package handler

import (
	"context"
	"io"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/apps/eml/internal/service"
	"github.com/tahminator/forthepeople/internal/httpkit"
	"github.com/tahminator/forthepeople/internal/users"
)

type DraftHandler struct {
	drafts *service.DraftService
}

func NewDraftHandler(drafts *service.DraftService) *DraftHandler {
	return &DraftHandler{drafts: drafts}
}

func (h *DraftHandler) Register(api huma.API) {
	tags := []string{"drafts"}

	huma.Register(api, huma.Operation{
		OperationID: "list-drafts",
		Method:      http.MethodGet,
		Path:        "/drafts",
		Summary:     "Drafts in one mailbox or all of them, most recently edited first",
		Tags:        tags,
		Security:    httpkit.CookieAuth,
	}, h.list)

	huma.Register(api, huma.Operation{
		OperationID:   "create-draft",
		Method:        http.MethodPost,
		Path:          "/drafts",
		Summary:       "Start a draft: new, or prefilled to reply, reply all or forward",
		Tags:          tags,
		Security:      httpkit.CookieAuth,
		DefaultStatus: http.StatusCreated,
	}, h.create)

	huma.Register(api, huma.Operation{
		OperationID: "get-draft",
		Method:      http.MethodGet,
		Path:        "/drafts/{draftId}",
		Summary:     "One draft with its attachments",
		Tags:        tags,
		Security:    httpkit.CookieAuth,
	}, h.get)

	huma.Register(api, huma.Operation{
		OperationID: "save-draft",
		Method:      http.MethodPut,
		Path:        "/drafts/{draftId}",
		Summary:     "Autosave a draft; answers 409 when another device saved a newer version",
		Tags:        tags,
		Security:    httpkit.CookieAuth,
	}, h.save)

	huma.Register(api, huma.Operation{
		OperationID:   "delete-draft",
		Method:        http.MethodDelete,
		Path:          "/drafts/{draftId}",
		Summary:       "Discard a draft here and on the mail server",
		Tags:          tags,
		Security:      httpkit.CookieAuth,
		DefaultStatus: http.StatusNoContent,
	}, h.remove)

	huma.Register(api, huma.Operation{
		OperationID:   "add-draft-attachment",
		Method:        http.MethodPost,
		Path:          "/drafts/{draftId}/attachments",
		Summary:       "Attach a file; a message holds at most 25 MB",
		Tags:          tags,
		Security:      httpkit.CookieAuth,
		DefaultStatus: http.StatusCreated,
		MaxBodyBytes:  domain.MaxMessageSizeBytes + 1<<20,
	}, h.addAttachment)

	huma.Register(api, huma.Operation{
		OperationID:   "remove-draft-attachment",
		Method:        http.MethodDelete,
		Path:          "/drafts/{draftId}/attachments/{attachmentId}",
		Summary:       "Remove an attachment from a draft",
		Tags:          tags,
		Security:      httpkit.CookieAuth,
		DefaultStatus: http.StatusNoContent,
	}, h.removeAttachment)

	huma.Register(api, huma.Operation{
		OperationID: "send-draft",
		Method:      http.MethodPost,
		Path:        "/drafts/{draftId}/send",
		Summary:     "Send a draft from its mailbox, then remove it from Drafts",
		Tags:        tags,
		Security:    httpkit.CookieAuth,
	}, h.send)

	huma.Register(api, huma.Operation{
		OperationID: "list-contacts",
		Method:      http.MethodGet,
		Path:        "/contacts",
		Summary:     "Recipient suggestions from the addresses in your mail",
		Tags:        tags,
		Security:    httpkit.CookieAuth,
	}, h.contacts)
}

func (h *DraftHandler) list(ctx context.Context, input *ListDraftsInput) (*CursorPageOutput[DraftSummary], error) {
	mailboxID, err := parseScope(input.Mailbox)
	if err != nil {
		return nil, err
	}

	page, err := h.drafts.List(ctx, users.Current(ctx), mailboxID, input.Cursor)
	if err != nil {
		return nil, problem(ctx, err)
	}

	return &CursorPageOutput[DraftSummary]{Body: CursorPage[DraftSummary]{
		Items:      httpkit.MapItems(page.Items, newDraftSummary),
		NextCursor: page.NextCursor,
	}}, nil
}

func (h *DraftHandler) create(ctx context.Context, input *CreateDraftInput) (*DraftOutput, error) {
	mode := domain.DraftMode(input.Body.Mode)

	if mode == "" {
		mode = domain.DraftModeNew
	}

	detail, err := h.drafts.Create(ctx, users.Current(ctx), service.DraftStart{
		MailboxID: input.Body.MailboxID,
		Mode:      mode,
		MessageID: input.Body.MessageID,
	})
	if err != nil {
		return nil, problem(ctx, err)
	}

	return &DraftOutput{Body: newDraft(detail)}, nil
}

func (h *DraftHandler) get(ctx context.Context, input *DraftPathInput) (*DraftOutput, error) {
	id, err := httpkit.ParseID(input.DraftID)
	if err != nil {
		return nil, err
	}

	detail, err := h.drafts.Get(ctx, users.Current(ctx), id)
	if err != nil {
		return nil, problem(ctx, err)
	}

	return &DraftOutput{Body: newDraft(detail)}, nil
}

func (h *DraftHandler) save(ctx context.Context, input *SaveDraftInput) (*DraftOutput, error) {
	id, err := httpkit.ParseID(input.DraftID)
	if err != nil {
		return nil, err
	}

	detail, err := h.drafts.Save(ctx, users.Current(ctx), id, input.Body.Version, domain.DraftContent{
		MailboxID: input.Body.MailboxID,
		To:        domainAddresses(input.Body.To),
		Cc:        domainAddresses(input.Body.Cc),
		Bcc:       domainAddresses(input.Body.Bcc),
		Subject:   input.Body.Subject,
		BodyHTML:  input.Body.BodyHTML,
		BodyText:  input.Body.BodyText,
	})
	if err != nil {
		return nil, problem(ctx, err)
	}

	return &DraftOutput{Body: newDraft(detail)}, nil
}

func (h *DraftHandler) remove(ctx context.Context, input *DraftPathInput) (*struct{}, error) {
	id, err := httpkit.ParseID(input.DraftID)
	if err != nil {
		return nil, err
	}

	if err := h.drafts.Delete(ctx, users.Current(ctx), id); err != nil {
		return nil, problem(ctx, err)
	}

	return &struct{}{}, nil
}

func (h *DraftHandler) addAttachment(ctx context.Context, input *AddDraftAttachmentInput) (*DraftAttachmentOutput, error) {
	id, err := httpkit.ParseID(input.DraftID)
	if err != nil {
		return nil, err
	}

	file := input.RawBody.Data().File

	content, err := io.ReadAll(io.LimitReader(file, domain.MaxMessageSizeBytes+1))
	if err != nil {
		return nil, huma.Error400BadRequest("could not read the upload")
	}

	attachment, err := h.drafts.AddAttachment(ctx, users.Current(ctx), id, service.NewAttachment{
		Filename: file.Filename,
		MIMEType: file.ContentType,
		Content:  content,
	})
	if err != nil {
		return nil, problem(ctx, err)
	}

	return &DraftAttachmentOutput{Body: newDraftAttachment(attachment)}, nil
}

func (h *DraftHandler) removeAttachment(ctx context.Context, input *DraftAttachmentPathInput) (*struct{}, error) {
	id, err := httpkit.ParseID(input.DraftID)
	if err != nil {
		return nil, err
	}

	attachmentID, err := httpkit.ParseID(input.AttachmentID)
	if err != nil {
		return nil, err
	}

	if err := h.drafts.RemoveAttachment(ctx, users.Current(ctx), id, attachmentID); err != nil {
		return nil, problem(ctx, err)
	}

	return &struct{}{}, nil
}

func (h *DraftHandler) send(ctx context.Context, input *DraftPathInput) (*SendDraftOutput, error) {
	id, err := httpkit.ParseID(input.DraftID)
	if err != nil {
		return nil, err
	}

	result, err := h.drafts.Send(ctx, users.Current(ctx), id)
	if err != nil {
		return nil, problem(ctx, err)
	}

	return &SendDraftOutput{Body: SendDraftResult{MailboxID: result.MailboxID, ThreadID: result.ThreadID}}, nil
}

func (h *DraftHandler) contacts(ctx context.Context, input *ContactsInput) (*ContactListOutput, error) {
	contacts, err := h.drafts.Contacts(ctx, users.Current(ctx), input.Q)
	if err != nil {
		return nil, problem(ctx, err)
	}

	return &ContactListOutput{Body: ContactList{Items: httpkit.MapItems(contacts, func(contact domain.Contact) Contact {
		return Contact{Name: contact.Name, Email: contact.Email}
	})}}, nil
}
