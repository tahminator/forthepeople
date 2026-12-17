package postgres

import (
	"context"
	"fmt"
	"uuid"

	"github.com/jackc/pgx/v5/pgxpool"
)

type ImageSenderRepository struct {
	pool *pgxpool.Pool
}

func NewImageSenderRepository(pool *pgxpool.Pool) *ImageSenderRepository {
	return &ImageSenderRepository{pool: pool}
}

const imageSenderAllowed = `
SELECT EXISTS (
    SELECT 1
    FROM image_senders AS s
    WHERE s.user_id = $1
      AND s.email = lower($2)
) AS allowed;
`

func (r *ImageSenderRepository) Allowed(ctx context.Context, userID uuid.UUID, email string) (bool, error) {
	var allowed bool

	if err := r.pool.QueryRow(ctx, imageSenderAllowed, userID, email).Scan(&allowed); err != nil {
		return false, fmt.Errorf("query image sender: %w", err)
	}

	return allowed, nil
}

const allowImageSender = `
INSERT INTO image_senders (
    user_id,
    email
)
VALUES ($1, lower($2))
ON CONFLICT (user_id, email) DO NOTHING;
`

func (r *ImageSenderRepository) Allow(ctx context.Context, userID uuid.UUID, email string) error {
	if _, err := r.pool.Exec(ctx, allowImageSender, userID, email); err != nil {
		return fmt.Errorf("allow image sender: %w", err)
	}

	return nil
}
