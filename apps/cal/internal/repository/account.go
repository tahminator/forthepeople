package repository

import (
	"context"
	"time"
	"uuid"

	"github.com/tahminator/forthepeople/apps/cal/internal/domain"
)

type AccountRepository interface {
	List(ctx context.Context, userID uuid.UUID) ([]domain.Account, error)
	Find(ctx context.Context, userID, id uuid.UUID) (domain.Account, error)
	FindByEmail(ctx context.Context, userID uuid.UUID, email string) (domain.Account, error)
	Create(ctx context.Context, userID uuid.UUID, account domain.NewAccount, limit int) (domain.Account, error)
	Update(ctx context.Context, userID, id uuid.UUID, update domain.AccountUpdate) (domain.Account, error)
	Reorder(ctx context.Context, userID uuid.UUID, ids []uuid.UUID) error
	Reconnect(ctx context.Context, userID, id uuid.UUID, credentials domain.AccountCredentials) (domain.Account, error)
	SetDefault(ctx context.Context, userID uuid.UUID, id *uuid.UUID) error
	Delete(ctx context.Context, userID, id uuid.UUID) error
	SetSyncResult(ctx context.Context, userID, id uuid.UUID, result domain.AccountSyncResult) error
	ListSyncable(ctx context.Context, termsAcceptedSince time.Time) ([]domain.Account, error)
}
