package postgres

import (
	"context"
	"fmt"
	"strings"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/tahminator/eml/internal/domain"
)

type ContactRepository struct {
	pool *pgxpool.Pool
}

func NewContactRepository(pool *pgxpool.Pool) *ContactRepository {
	return &ContactRepository{pool: pool}
}

const searchContacts = `
WITH sent AS (
    SELECT
        m.id,
        m.received_at,
        m."to" || m.cc AS recipients
    FROM messages AS m
    WHERE m.user_id = $1
      AND EXISTS (
          SELECT 1
          FROM message_folders AS mf
          JOIN folders AS f ON f.id = mf.folder_id
          WHERE mf.message_id = m.id
            AND f.role = 'sent'
      )
),
seen AS (
    SELECT
        lower(r.value ->> 'email') AS email,
        coalesce(r.value ->> 'name', '') AS name,
        s.received_at AS at,
        2.0::float8 AS weight
    FROM sent AS s
    CROSS JOIN LATERAL jsonb_array_elements(s.recipients) AS r (value)
    UNION ALL
    SELECT
        lower(m.from_email),
        coalesce(m.from_name, ''),
        m.received_at,
        1.0::float8 AS weight
    FROM messages AS m
    WHERE m.user_id = $1
      AND m.from_email <> ''
      AND NOT EXISTS (SELECT 1 FROM sent AS s WHERE s.id = m.id)
    UNION ALL
    SELECT
        lower(r.value ->> 'email') AS email,
        coalesce(r.value ->> 'name', '') AS name,
        m.received_at AS at,
        0.25::float8 AS weight
    FROM messages AS m
    CROSS JOIN LATERAL jsonb_array_elements(m."to" || m.cc) AS r (value)
    WHERE m.user_id = $1
      AND NOT EXISTS (SELECT 1 FROM sent AS s WHERE s.id = m.id)
),
ranked AS (
    SELECT
        s.email,
        (array_agg(s.name ORDER BY s.at DESC) FILTER (WHERE s.name <> ''))[1] AS name,
        sum(s.weight / (1.0 + extract(epoch FROM now() - s.at) / 2592000.0)) AS score
    FROM seen AS s
    WHERE s.email <> ''
      AND s.email NOT IN (
          SELECT lower(b.email)
          FROM mailboxes AS b
          WHERE b.user_id = $1
      )
    GROUP BY s.email
)
SELECT
    coalesce(r.name, '') AS name,
    r.email
FROM ranked AS r
WHERE $2::text = ''
   OR r.email ILIKE $2 || '%' ESCAPE '\'
   OR coalesce(r.name, '') ILIKE $2 || '%' ESCAPE '\'
   OR coalesce(r.name, '') ILIKE '% ' || $2 || '%' ESCAPE '\'
ORDER BY r.score DESC, r.email
LIMIT $3;
`

func (r *ContactRepository) Search(ctx context.Context, userID uuid.UUID, query string, limit int) ([]domain.Contact, error) {
	rows, err := r.pool.Query(ctx, searchContacts, userID, escapeLike(strings.TrimSpace(query)), limit)
	if err != nil {
		return nil, fmt.Errorf("query contacts: %w", err)
	}

	contacts, err := pgx.CollectRows(rows, pgx.RowToStructByName[domain.Contact])
	if err != nil {
		return nil, fmt.Errorf("collect contacts: %w", err)
	}

	return contacts, nil
}
