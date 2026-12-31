package repository

import (
	"context"
	"uuid"
)

type TaskTimeRepository interface {
	List(ctx context.Context, accountID uuid.UUID) (map[string]int, error)
	Set(ctx context.Context, accountID uuid.UUID, taskID string, startMinute int) error
	Delete(ctx context.Context, accountID uuid.UUID, taskID string) error
}
