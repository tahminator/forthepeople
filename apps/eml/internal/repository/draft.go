package repository

import (
	"context"
	"uuid"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
)

type DraftRepository interface {
	Create(ctx context.Context, userID uuid.UUID, draft domain.NewDraft) (domain.Draft, error)
	Find(ctx context.Context, userID, draftID uuid.UUID) (domain.Draft, error)
	List(ctx context.Context, userID uuid.UUID, mailboxID *uuid.UUID, cursor *domain.DraftCursor, limit int) ([]domain.Draft, error)
	Update(ctx context.Context, userID, draftID uuid.UUID, version int, content domain.DraftContent) (domain.Draft, error)
	SetProviderState(ctx context.Context, userID, draftID uuid.UUID, providerDraftID *string, needsSync bool) error
	Delete(ctx context.Context, userID, draftID uuid.UUID) error
	Attachments(ctx context.Context, userID, draftID uuid.UUID) ([]domain.DraftAttachment, error)
	AttachmentContent(ctx context.Context, userID, draftID, attachmentID uuid.UUID) ([]byte, error)
	AddAttachment(ctx context.Context, userID, draftID uuid.UUID, attachment domain.NewDraftAttachment) (domain.DraftAttachment, error)
	DeleteAttachment(ctx context.Context, userID, draftID, attachmentID uuid.UUID) error
}

type ContactRepository interface {
	Search(ctx context.Context, userID uuid.UUID, query string, limit int) ([]domain.Contact, error)
}
