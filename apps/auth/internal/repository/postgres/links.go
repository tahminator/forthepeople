package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/tahminator/forthepeople/apps/auth/internal/domain"
	"github.com/tahminator/forthepeople/internal/pgkit"
)

type LinkRepository struct {
	pool *pgxpool.Pool
}

func NewLinkRepository(pool *pgxpool.Pool) *LinkRepository {
	return &LinkRepository{pool: pool}
}

const createLink = `
INSERT INTO sso_links (
    app,
    session_id,
    user_id,
    proof_hash
)
VALUES ($1, $2, $3, $4);
`

func (r *LinkRepository) Create(ctx context.Context, link domain.NewLink) error {
	_, err := r.pool.Exec(ctx, createLink, link.App, link.SessionID, link.UserID, link.ProofHash)
	if err != nil {
		return fmt.Errorf("create sso link: %w", err)
	}

	return nil
}

const findLinkByProof = `
SELECT
    l.app,
    l.session_id,
    l.user_id
FROM sso_links AS l
WHERE l.proof_hash = $1;
`

func (r *LinkRepository) FindByProof(ctx context.Context, proofHash []byte) (domain.Link, error) {
	rows, err := r.pool.Query(ctx, findLinkByProof, proofHash)
	if err != nil {
		return domain.Link{}, fmt.Errorf("query sso link: %w", err)
	}

	link, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[domain.Link])
	if err != nil {
		return domain.Link{}, pgkit.NotFound(err)
	}

	return link, nil
}
