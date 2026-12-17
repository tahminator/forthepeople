package postgres

import (
	"context"
	"fmt"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/internal/errs"
)

type FolderRepository struct {
	pool *pgxpool.Pool
}

func NewFolderRepository(pool *pgxpool.Pool) *FolderRepository {
	return &FolderRepository{pool: pool}
}

const folderColumns = `
    f.id,
    f.user_id,
    f.mailbox_id,
    f.external_id,
    f.name,
    f.role,
    f.uid_validity,
    f.last_uid,
    f.highest_modseq
`

const listFolders = `
SELECT` + folderColumns + `
FROM folders AS f
WHERE f.user_id = $1
  AND f.mailbox_id = $2
ORDER BY f.name, f.id;
`

func (r *FolderRepository) List(ctx context.Context, userID, mailboxID uuid.UUID) ([]domain.Folder, error) {
	rows, err := r.pool.Query(ctx, listFolders, userID, mailboxID)
	if err != nil {
		return nil, fmt.Errorf("query folders: %w", err)
	}

	folders, err := pgx.CollectRows(rows, pgx.RowToStructByName[domain.Folder])
	if err != nil {
		return nil, fmt.Errorf("collect folders: %w", err)
	}

	return folders, nil
}

const upsertFolders = `
INSERT INTO folders AS f (
    user_id,
    mailbox_id,
    external_id,
    name,
    role
)
SELECT
    mb.user_id,
    mb.id,
    t.external_id,
    t.name,
    t.role
FROM mailboxes AS mb
CROSS JOIN unnest($3::text[], $4::text[], $5::text[]) AS t (external_id, name, role)
WHERE mb.user_id = $1
  AND mb.id = $2
ON CONFLICT (mailbox_id, external_id) DO UPDATE
SET name = EXCLUDED.name,
    role = EXCLUDED.role
RETURNING
    f.id,
    f.user_id,
    f.mailbox_id,
    f.external_id,
    f.name,
    f.role,
    f.uid_validity,
    f.last_uid,
    f.highest_modseq;
`

func (r *FolderRepository) Upsert(ctx context.Context, userID, mailboxID uuid.UUID, folders []domain.Folder) ([]domain.Folder, error) {
	if len(folders) == 0 {
		return []domain.Folder{}, nil
	}

	externalIDs := make([]string, 0, len(folders))
	names := make([]string, 0, len(folders))
	roles := make([]string, 0, len(folders))

	for _, folder := range folders {
		externalIDs = append(externalIDs, folder.ExternalID)
		names = append(names, folder.Name)
		roles = append(roles, string(folder.Role))
	}

	rows, err := r.pool.Query(ctx, upsertFolders, userID, mailboxID, externalIDs, names, roles)
	if err != nil {
		return nil, fmt.Errorf("upsert folders: %w", err)
	}

	saved, err := pgx.CollectRows(rows, pgx.RowToStructByName[domain.Folder])
	if err != nil {
		return nil, fmt.Errorf("collect upserted folders: %w", err)
	}

	return saved, nil
}

const saveFolderCursor = `
UPDATE folders
SET uid_validity   = $3,
    last_uid       = $4,
    highest_modseq = $5
WHERE user_id = $1
  AND id = $2;
`

func (r *FolderRepository) SaveCursor(ctx context.Context, userID uuid.UUID, folder domain.Folder) error {
	tag, err := r.pool.Exec(ctx, saveFolderCursor, userID, folder.ID, folder.UIDValidity, folder.LastUID, folder.HighestModSeq)
	if err != nil {
		return fmt.Errorf("save folder cursor: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return errs.ErrNotFound
	}

	return nil
}
