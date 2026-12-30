package postgres

import (
	"context"
	"fmt"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/tahminator/forthepeople/apps/spot/internal/domain"
)

type PeopleRepository struct {
	pool *pgxpool.Pool
}

func NewPeopleRepository(pool *pgxpool.Pool) *PeopleRepository {
	return &PeopleRepository{pool: pool}
}

const seenOnWeb = `
INSERT INTO spotify_people (
    spotify_user_id,
    display_name,
    user_id,
    web_seen_at
)
VALUES ($1, $2, $3, now())
ON CONFLICT (spotify_user_id) DO UPDATE SET
    display_name = EXCLUDED.display_name,
    user_id = EXCLUDED.user_id,
    web_seen_at = EXCLUDED.web_seen_at
RETURNING (xmax = 0) AS added;
`

func (r *PeopleRepository) SeenOnWeb(ctx context.Context, seen domain.PersonSeen) (bool, error) {
	return r.seen(ctx, seenOnWeb, seen.SpotifyUserID, seen.DisplayName, seen.UserID)
}

const seenOnMac = `
INSERT INTO spotify_people (
    spotify_user_id,
    display_name,
    mac_seen_at
)
VALUES ($1, $2, now())
ON CONFLICT (spotify_user_id) DO UPDATE SET
    display_name = EXCLUDED.display_name,
    mac_seen_at = EXCLUDED.mac_seen_at
RETURNING (xmax = 0) AS added;
`

func (r *PeopleRepository) SeenOnMac(ctx context.Context, seen domain.PersonSeen) (bool, error) {
	return r.seen(ctx, seenOnMac, seen.SpotifyUserID, seen.DisplayName)
}

const listPeople = `
SELECT
    p.spotify_user_id,
    p.display_name,
    u.email,
    p.web_seen_at,
    p.mac_seen_at,
    p.created_at
FROM spotify_people AS p
LEFT JOIN users AS u ON u.id = p.user_id
ORDER BY p.created_at, p.spotify_user_id;
`

func (r *PeopleRepository) List(ctx context.Context) ([]domain.Person, error) {
	rows, err := r.pool.Query(ctx, listPeople)
	if err != nil {
		return nil, fmt.Errorf("list people: %w", err)
	}

	people, err := pgx.CollectRows(rows, pgx.RowToStructByName[domain.Person])
	if err != nil {
		return nil, fmt.Errorf("list people: %w", err)
	}

	return people, nil
}

const deletePerson = `
DELETE FROM spotify_people
WHERE spotify_user_id = $1;
`

func (r *PeopleRepository) Delete(ctx context.Context, spotifyUserID string) error {
	if _, err := r.pool.Exec(ctx, deletePerson, spotifyUserID); err != nil {
		return fmt.Errorf("delete person: %w", err)
	}

	return nil
}

const listAdminIDs = `
SELECT id
FROM users
WHERE is_admin;
`

func (r *PeopleRepository) AdminIDs(ctx context.Context) ([]uuid.UUID, error) {
	rows, err := r.pool.Query(ctx, listAdminIDs)
	if err != nil {
		return nil, fmt.Errorf("list admins: %w", err)
	}

	ids, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
	if err != nil {
		return nil, fmt.Errorf("list admins: %w", err)
	}

	return ids, nil
}

func (r *PeopleRepository) seen(ctx context.Context, query string, args ...any) (bool, error) {
	var added bool

	if err := r.pool.QueryRow(ctx, query, args...).Scan(&added); err != nil {
		return false, fmt.Errorf("save person: %w", err)
	}

	return added, nil
}
