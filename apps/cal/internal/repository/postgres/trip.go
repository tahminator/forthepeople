package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/tahminator/forthepeople/apps/cal/internal/domain"
	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/pgkit"
)

type TripRepository struct {
	pool *pgxpool.Pool
}

func NewTripRepository(pool *pgxpool.Pool) *TripRepository {
	return &TripRepository{pool: pool}
}

const selectTravelSettings = `
SELECT
    u.leave_minutes,
    u.travel_mode,
    u.home_address
FROM users AS u
WHERE u.id = $1;
`

func (r *TripRepository) Settings(ctx context.Context, userID uuid.UUID) (domain.TravelSettings, error) {
	var settings domain.TravelSettings

	err := r.pool.QueryRow(ctx, selectTravelSettings, userID).Scan(&settings.LeaveMinutes, &settings.Mode, &settings.HomeAddress)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.TravelSettings{}, errs.ErrNotFound
	}

	if err != nil {
		return domain.TravelSettings{}, fmt.Errorf("query travel settings: %w", err)
	}

	return settings, nil
}

const updateLeaveMinutes = `
UPDATE users
SET leave_minutes = $2
WHERE id = $1;
`

func (r *TripRepository) SetLeaveMinutes(ctx context.Context, userID uuid.UUID, minutes *int) error {
	return r.updateUser(ctx, updateLeaveMinutes, userID, minutes)
}

const updateTravelMode = `
UPDATE users
SET travel_mode = $2
WHERE id = $1;
`

func (r *TripRepository) SetTravelMode(ctx context.Context, userID uuid.UUID, mode domain.TravelMode) error {
	return r.updateUser(ctx, updateTravelMode, userID, mode)
}

const updateHomeAddress = `
UPDATE users
SET home_address = $2
WHERE id = $1;
`

func (r *TripRepository) SetHomeAddress(ctx context.Context, userID uuid.UUID, address string) error {
	return r.updateUser(ctx, updateHomeAddress, userID, address)
}

func (r *TripRepository) updateUser(ctx context.Context, query string, userID uuid.UUID, value any) error {
	tag, err := r.pool.Exec(ctx, query, userID, value)
	if err != nil {
		return fmt.Errorf("update travel settings: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return errs.ErrNotFound
	}

	return nil
}

const tripSourceColumns = eventColumns + `,
    t.travel_mode AS override_mode,
    t.travel_seconds,
    COALESCE(t.routed_origin, '') AS routed_origin,
    COALESCE(t.routed_location, '') AS routed_location,
    t.routed_start_at,
    COALESCE(t.routed_mode, '') AS routed_mode,
    t.routed_at,
    u.leave_minutes,
    u.travel_mode AS default_mode,
    u.home_address`

type tripSourceRow struct {
	eventRow
	OverrideMode   *domain.TravelMode `db:"override_mode"`
	TravelSeconds  *int               `db:"travel_seconds"`
	RoutedOrigin   string             `db:"routed_origin"`
	RoutedLocation string             `db:"routed_location"`
	RoutedStartAt  *time.Time         `db:"routed_start_at"`
	RoutedMode     domain.TravelMode  `db:"routed_mode"`
	RoutedAt       *time.Time         `db:"routed_at"`
	LeaveMinutes   *int               `db:"leave_minutes"`
	DefaultMode    domain.TravelMode  `db:"default_mode"`
	HomeAddress    string             `db:"home_address"`
}

func (r tripSourceRow) domain() domain.TripSource {
	source := domain.TripSource{
		Event:    r.eventRow.domain(),
		Override: r.OverrideMode,
		Settings: domain.TravelSettings{
			LeaveMinutes: r.LeaveMinutes,
			Mode:         r.DefaultMode,
			HomeAddress:  r.HomeAddress,
		},
	}

	if r.RoutedAt != nil && r.RoutedStartAt != nil {
		source.Route = &domain.TripRoute{
			Seconds:  r.TravelSeconds,
			Origin:   r.RoutedOrigin,
			Location: r.RoutedLocation,
			Start:    *r.RoutedStartAt,
			Mode:     r.RoutedMode,
			At:       *r.RoutedAt,
		}
	}

	return source
}

const findTripSource = `
SELECT` + tripSourceColumns + `
FROM events AS e
JOIN users AS u ON u.id = e.user_id
LEFT JOIN event_trips AS t ON t.event_id = e.id
WHERE e.user_id = $1
  AND e.id = $2;
`

func (r *TripRepository) Source(ctx context.Context, userID, eventID uuid.UUID) (domain.TripSource, error) {
	rows, err := r.pool.Query(ctx, findTripSource, userID, eventID)
	if err != nil {
		return domain.TripSource{}, fmt.Errorf("query trip source: %w", err)
	}

	row, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[tripSourceRow])
	if err != nil {
		return domain.TripSource{}, pgkit.NotFound(err)
	}

	return row.domain(), nil
}

const upsertTripOverride = `
INSERT INTO event_trips (
    event_id,
    user_id,
    travel_mode
)
SELECT
    e.id,
    e.user_id,
    $3
FROM events AS e
WHERE e.user_id = $1
  AND e.id = $2
ON CONFLICT (event_id) DO UPDATE
SET travel_mode = EXCLUDED.travel_mode,
    updated_at = now();
`

func (r *TripRepository) SetOverride(ctx context.Context, userID, eventID uuid.UUID, mode *domain.TravelMode) error {
	tag, err := r.pool.Exec(ctx, upsertTripOverride, userID, eventID, mode)
	if err != nil {
		return fmt.Errorf("save trip mode: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return errs.ErrNotFound
	}

	return nil
}

const listDueTripSources = `
SELECT` + tripSourceColumns + `
FROM events AS e
JOIN users AS u ON u.id = e.user_id
JOIN calendars AS c ON c.id = e.calendar_id
JOIN accounts AS a ON a.id = e.account_id
LEFT JOIN event_trips AS t ON t.event_id = e.id
WHERE NOT e.all_day
  AND e.status <> 'cancelled'
  AND COALESCE(e.self_status, '') <> 'declined'
  AND e.location <> ''
  AND e.location !~* '^\s*https?://'
  AND u.home_address <> ''
  AND c.visible
  AND a.notify
  AND u.leave_minutes IS NOT NULL
  AND e.start_at > $1
  AND e.start_at <= $1::timestamptz + $2::interval
  AND COALESCE(t.travel_mode, CASE WHEN e.conference_url <> '' THEN 'off' ELSE u.travel_mode END) <> 'off'
  AND t.alerted_start_at IS DISTINCT FROM e.start_at
  AND (
      t.routed_at IS NULL
      OR t.routed_at < $3
      OR t.routed_location <> e.location
      OR t.routed_origin <> u.home_address
      OR t.routed_start_at IS DISTINCT FROM e.start_at
      OR t.routed_mode <> COALESCE(t.travel_mode, CASE WHEN e.conference_url <> '' THEN 'off' ELSE u.travel_mode END)
  )
ORDER BY e.start_at, e.id
LIMIT $4;
`

func (r *TripRepository) DueSources(ctx context.Context, now time.Time, horizon, stale time.Duration, limit int) ([]domain.TripSource, error) {
	rows, err := r.pool.Query(ctx, listDueTripSources, now, horizon, now.Add(-stale), limit)
	if err != nil {
		return nil, fmt.Errorf("query due trips: %w", err)
	}

	collected, err := pgx.CollectRows(rows, pgx.RowToStructByName[tripSourceRow])
	if err != nil {
		return nil, fmt.Errorf("collect due trips: %w", err)
	}

	sources := make([]domain.TripSource, 0, len(collected))
	for _, row := range collected {
		sources = append(sources, row.domain())
	}

	return sources, nil
}

const upsertTripRoute = `
INSERT INTO event_trips (
    event_id,
    user_id,
    travel_seconds,
    routed_origin,
    routed_location,
    routed_start_at,
    routed_mode,
    routed_at
)
SELECT
    e.id,
    e.user_id,
    $3,
    $4,
    $5,
    $6,
    $7,
    $8
FROM events AS e
WHERE e.user_id = $1
  AND e.id = $2
ON CONFLICT (event_id) DO UPDATE
SET travel_seconds = EXCLUDED.travel_seconds,
    routed_origin = EXCLUDED.routed_origin,
    routed_location = EXCLUDED.routed_location,
    routed_start_at = EXCLUDED.routed_start_at,
    routed_mode = EXCLUDED.routed_mode,
    routed_at = EXCLUDED.routed_at,
    updated_at = now();
`

func (r *TripRepository) SaveRoute(ctx context.Context, userID, eventID uuid.UUID, route domain.TripRoute) error {
	_, err := r.pool.Exec(ctx, upsertTripRoute,
		userID,
		eventID,
		route.Seconds,
		route.Origin,
		route.Location,
		route.Start,
		route.Mode,
		route.At,
	)
	if err != nil {
		return fmt.Errorf("save trip route: %w", err)
	}

	return nil
}

const claimLeaveAlerts = `
UPDATE event_trips AS t
SET alerted_start_at = e.start_at,
    updated_at = now()
FROM events AS e,
     calendars AS c,
     accounts AS a,
     users AS u
WHERE e.id = t.event_id
  AND c.id = e.calendar_id
  AND a.id = e.account_id
  AND u.id = e.user_id
  AND t.alerted_start_at IS DISTINCT FROM e.start_at
  AND t.travel_seconds IS NOT NULL
  AND t.routed_location = e.location
  AND t.routed_origin = u.home_address
  AND t.routed_start_at = e.start_at
  AND t.routed_mode = COALESCE(t.travel_mode, CASE WHEN e.conference_url <> '' THEN 'off' ELSE u.travel_mode END)
  AND t.routed_mode <> 'off'
  AND NOT e.all_day
  AND e.status <> 'cancelled'
  AND COALESCE(e.self_status, '') <> 'declined'
  AND c.visible
  AND a.notify
  AND u.leave_minutes IS NOT NULL
  AND e.start_at - make_interval(secs => t.travel_seconds) - make_interval(mins => u.leave_minutes) <= $1
  AND e.start_at > $1::timestamptz - interval '1 day'
RETURNING` + eventColumns + `,
    t.travel_seconds,
    t.routed_origin,
    t.routed_mode,
    t.routed_at,
    (e.start_at > $1 AND e.start_at - make_interval(secs => t.travel_seconds) >= $2) AS send,
    a.email AS account_email,
    u.push_previews AS show_previews,
    u.leave_minutes;
`

type leaveClaimRow struct {
	eventRow
	TravelSeconds int               `db:"travel_seconds"`
	RoutedOrigin  string            `db:"routed_origin"`
	RoutedMode    domain.TravelMode `db:"routed_mode"`
	RoutedAt      time.Time         `db:"routed_at"`
	Send          bool              `db:"send"`
	AccountEmail  string            `db:"account_email"`
	ShowPreviews  bool              `db:"show_previews"`
	LeaveMinutes  int               `db:"leave_minutes"`
}

func (r *TripRepository) ClaimLeaveAlerts(ctx context.Context, now time.Time, late time.Duration) ([]domain.LeaveClaim, error) {
	rows, err := r.pool.Query(ctx, claimLeaveAlerts, now, now.Add(-late))
	if err != nil {
		return nil, fmt.Errorf("claim leave alerts: %w", err)
	}

	collected, err := pgx.CollectRows(rows, pgx.RowToStructByName[leaveClaimRow])
	if err != nil {
		return nil, fmt.Errorf("collect leave alerts: %w", err)
	}

	claims := make([]domain.LeaveClaim, 0, len(collected))

	for _, row := range collected {
		event := row.domain()
		seconds := row.TravelSeconds

		claims = append(claims, domain.LeaveClaim{
			Event: event,
			Route: domain.TripRoute{
				Seconds:  &seconds,
				Origin:   row.RoutedOrigin,
				Location: event.Location,
				Start:    event.Start,
				Mode:     row.RoutedMode,
				At:       row.RoutedAt,
			},
			Send:         row.Send,
			AccountEmail: row.AccountEmail,
			ShowPreviews: row.ShowPreviews,
			LeaveMinutes: row.LeaveMinutes,
		})
	}

	return claims, nil
}
