package postgres

import (
	"context"
	"fmt"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/tahminator/forthepeople/apps/cal/internal/domain"
	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/pgkit"
)

type CalendarRepository struct {
	pool *pgxpool.Pool
}

func NewCalendarRepository(pool *pgxpool.Pool) *CalendarRepository {
	return &CalendarRepository{pool: pool}
}

const selectCalendar = `
SELECT
    c.id,
    c.user_id,
    c.account_id,
    c.external_id,
    c.name,
    c.description,
    c.time_zone,
    c.color,
    c.access_role,
    c.is_primary,
    c.visible,
    c.position,
    c.sync_token,
    c.window_start,
    c.window_end,
    c.synced_at,
    c.created_at
FROM calendars AS c
`

const listCalendars = selectCalendar + `
JOIN accounts AS a ON a.id = c.account_id
WHERE c.user_id = $1
ORDER BY a.position, a.created_at, a.id, c.is_primary DESC, c.position, c.name, c.id;
`

func (r *CalendarRepository) List(ctx context.Context, userID uuid.UUID) ([]domain.Calendar, error) {
	return r.many(ctx, listCalendars, userID)
}

const listAccountCalendars = selectCalendar + `
WHERE c.user_id = $1
  AND c.account_id = $2
ORDER BY c.is_primary DESC, c.position, c.name, c.id;
`

func (r *CalendarRepository) ListForAccount(ctx context.Context, userID, accountID uuid.UUID) ([]domain.Calendar, error) {
	return r.many(ctx, listAccountCalendars, userID, accountID)
}

const findCalendar = selectCalendar + `
WHERE c.user_id = $1
  AND c.id = $2;
`

func (r *CalendarRepository) Find(ctx context.Context, userID, id uuid.UUID) (domain.Calendar, error) {
	rows, err := r.pool.Query(ctx, findCalendar, userID, id)
	if err != nil {
		return domain.Calendar{}, fmt.Errorf("query calendar: %w", err)
	}

	calendar, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[domain.Calendar])
	if err != nil {
		return domain.Calendar{}, pgkit.NotFound(err)
	}

	return calendar, nil
}

const upsertCalendars = `
INSERT INTO calendars AS c (
    user_id,
    account_id,
    external_id,
    name,
    description,
    time_zone,
    color,
    access_role,
    is_primary,
    visible,
    position
)
SELECT
    a.user_id,
    a.id,
    t.external_id,
    t.name,
    t.description,
    t.time_zone,
    t.color,
    t.access_role,
    t.is_primary,
    t.selected,
    t.position
FROM accounts AS a
CROSS JOIN unnest(
    $3::text[],
    $4::text[],
    $5::text[],
    $6::text[],
    $7::text[],
    $8::text[],
    $9::boolean[],
    $10::boolean[],
    $11::integer[]
) AS t (external_id, name, description, time_zone, color, access_role, is_primary, selected, position)
WHERE a.user_id = $1
  AND a.id = $2
ON CONFLICT (account_id, external_id) DO UPDATE
SET name        = EXCLUDED.name,
    description = EXCLUDED.description,
    time_zone   = EXCLUDED.time_zone,
    color       = EXCLUDED.color,
    access_role = EXCLUDED.access_role,
    is_primary  = EXCLUDED.is_primary,
    position    = EXCLUDED.position;
`

const deleteRemovedCalendars = `
DELETE FROM calendars
WHERE user_id = $1
  AND account_id = $2
  AND external_id <> ALL($3::text[]);
`

func (r *CalendarRepository) Upsert(ctx context.Context, userID, accountID uuid.UUID, calendars []domain.CalendarUpsert) ([]domain.Calendar, error) {
	var (
		externalIDs  = make([]string, 0, len(calendars))
		names        = make([]string, 0, len(calendars))
		descriptions = make([]*string, 0, len(calendars))
		timeZones    = make([]string, 0, len(calendars))
		colors       = make([]string, 0, len(calendars))
		accessRoles  = make([]string, 0, len(calendars))
		primaries    = make([]bool, 0, len(calendars))
		selected     = make([]bool, 0, len(calendars))
		positions    = make([]int, 0, len(calendars))
	)

	for _, calendar := range calendars {
		externalIDs = append(externalIDs, calendar.ExternalID)
		names = append(names, calendar.Name)
		descriptions = append(descriptions, calendar.Description)
		timeZones = append(timeZones, calendar.TimeZone)
		colors = append(colors, calendar.Color)
		accessRoles = append(accessRoles, string(calendar.AccessRole))
		primaries = append(primaries, calendar.IsPrimary)
		selected = append(selected, calendar.Selected)
		positions = append(positions, calendar.Position)
	}

	_, err := r.pool.Exec(ctx, upsertCalendars,
		userID,
		accountID,
		externalIDs,
		names,
		descriptions,
		timeZones,
		colors,
		accessRoles,
		primaries,
		selected,
		positions,
	)
	if err != nil {
		return nil, fmt.Errorf("upsert calendars: %w", err)
	}

	if _, err := r.pool.Exec(ctx, deleteRemovedCalendars, userID, accountID, externalIDs); err != nil {
		return nil, fmt.Errorf("delete removed calendars: %w", err)
	}

	return r.ListForAccount(ctx, userID, accountID)
}

const updateCalendar = `
UPDATE calendars
SET visible = COALESCE($3, visible)
WHERE user_id = $1
  AND id = $2;
`

func (r *CalendarRepository) Update(ctx context.Context, userID, id uuid.UUID, update domain.CalendarUpdate) (domain.Calendar, error) {
	tag, err := r.pool.Exec(ctx, updateCalendar, userID, id, update.Visible)
	if err != nil {
		return domain.Calendar{}, fmt.Errorf("update calendar: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return domain.Calendar{}, errs.ErrNotFound
	}

	return r.Find(ctx, userID, id)
}

const saveCalendarSyncState = `
UPDATE calendars
SET sync_token   = $3,
    window_start = $4,
    window_end   = $5,
    synced_at    = $6
WHERE user_id = $1
  AND id = $2;
`

func (r *CalendarRepository) SaveSyncState(ctx context.Context, userID, id uuid.UUID, state domain.CalendarSyncState) error {
	tag, err := r.pool.Exec(ctx, saveCalendarSyncState, userID, id, state.SyncToken, state.WindowStart, state.WindowEnd, state.SyncedAt)
	if err != nil {
		return fmt.Errorf("save calendar sync state: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return errs.ErrNotFound
	}

	return nil
}

const clearCalendarSyncToken = `
UPDATE calendars
SET sync_token = NULL
WHERE user_id = $1
  AND id = $2;
`

func (r *CalendarRepository) ClearSyncToken(ctx context.Context, userID, id uuid.UUID) error {
	tag, err := r.pool.Exec(ctx, clearCalendarSyncToken, userID, id)
	if err != nil {
		return fmt.Errorf("clear calendar sync token: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return errs.ErrNotFound
	}

	return nil
}

func (r *CalendarRepository) many(ctx context.Context, query string, args ...any) ([]domain.Calendar, error) {
	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query calendars: %w", err)
	}

	calendars, err := pgx.CollectRows(rows, pgx.RowToStructByName[domain.Calendar])
	if err != nil {
		return nil, fmt.Errorf("collect calendars: %w", err)
	}

	return calendars, nil
}
