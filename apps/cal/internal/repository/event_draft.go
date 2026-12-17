package repository

import (
	"context"
	"uuid"

	"github.com/tahminator/forthepeople/apps/cal/internal/domain"
)

type EventDraftRepository interface {
	Create(ctx context.Context, userID uuid.UUID, draft domain.EventDraft) (domain.EventDraft, error)
	Find(ctx context.Context, userID, id uuid.UUID) (domain.EventDraft, error)
	Update(ctx context.Context, userID, id uuid.UUID, version int, update domain.EventDraftUpdate) (domain.EventDraft, error)
	Delete(ctx context.Context, userID, id uuid.UUID) error
	List(ctx context.Context, userID uuid.UUID, cursor *domain.EventDraftCursor, limit int) ([]domain.EventDraft, error)
}
