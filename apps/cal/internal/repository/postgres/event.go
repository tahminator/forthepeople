package postgres

import (
	"context"
	"fmt"
	"strings"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/tahminator/forthepeople/apps/cal/internal/domain"
	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/pgkit"
)

type EventRepository struct {
	pool *pgxpool.Pool
}

func NewEventRepository(pool *pgxpool.Pool) *EventRepository {
	return &EventRepository{pool: pool}
}

const rangeEvents = `
SELECT` + eventColumns + `
FROM events AS e
JOIN calendars AS c ON c.id = e.calendar_id
WHERE e.user_id = $1
  AND e.start_at < $3
  AND e.end_at > $2
  AND e.status <> 'cancelled'
  AND ($4::uuid IS NULL OR e.account_id = $4)
  AND ($5::uuid IS NULL OR e.calendar_id = $5)
  AND (c.visible OR $6::boolean OR $5::uuid IS NOT NULL)
ORDER BY e.start_at, e.end_at DESC, e.id;
`

func (r *EventRepository) Range(ctx context.Context, userID uuid.UUID, query domain.EventQuery) ([]domain.Event, error) {
	return r.many(ctx, rangeEvents,
		userID,
		query.From,
		query.To,
		query.AccountID,
		query.CalendarID,
		query.IncludeHidden,
	)
}

const findEvent = `
SELECT` + eventColumns + `
FROM events AS e
WHERE e.user_id = $1
  AND e.id = $2;
`

func (r *EventRepository) Find(ctx context.Context, userID, id uuid.UUID) (domain.Event, error) {
	rows, err := r.pool.Query(ctx, findEvent, userID, id)
	if err != nil {
		return domain.Event{}, fmt.Errorf("query event: %w", err)
	}

	row, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[eventRow])
	if err != nil {
		return domain.Event{}, pgkit.NotFound(err)
	}

	return row.domain(), nil
}

const findEventsByICalUID = `
SELECT` + eventColumns + `,
    a.email AS account_email
FROM events AS e
JOIN accounts AS a ON a.id = e.account_id
WHERE e.user_id = $1
  AND e.ical_uid = $2
  AND e.ical_uid <> ''
ORDER BY e.start_at, e.id;
`

type icalEventRow struct {
	eventRow
	AccountEmail string `db:"account_email"`
}

func (r *EventRepository) FindByICalUID(ctx context.Context, userID uuid.UUID, icalUID string) ([]domain.ICalEvent, error) {
	rows, err := r.pool.Query(ctx, findEventsByICalUID, userID, icalUID)
	if err != nil {
		return nil, fmt.Errorf("query events by ical uid: %w", err)
	}

	collected, err := pgx.CollectRows(rows, pgx.RowToStructByName[icalEventRow])
	if err != nil {
		return nil, fmt.Errorf("collect events by ical uid: %w", err)
	}

	events := make([]domain.ICalEvent, 0, len(collected))

	for _, row := range collected {
		events = append(events, domain.ICalEvent{Event: row.domain(), AccountEmail: row.AccountEmail})
	}

	return events, nil
}

const upsertEvent = `
INSERT INTO events AS e (
    user_id,
    account_id,
    calendar_id,
    external_id,
    ical_uid,
    recurring_event_id,
    status,
    summary,
    description,
    location,
    start_at,
    end_at,
    all_day,
    time_zone,
    recurrence_rule,
    html_link,
    conference_url,
    organizer,
    attendees,
    self_status,
    guests_can_see_other_guests,
    guests_can_modify,
    transparency,
    event_type,
    etag,
    remote_updated_at,
    out_of_office_decline_mode,
    out_of_office_decline_message
)
SELECT
    c.user_id,
    c.account_id,
    c.id,
    $4,
    $5,
    $6,
    $7,
    $8,
    $9,
    $10,
    $11,
    $12,
    $13,
    $14,
    $15,
    $16,
    $17,
    $18::jsonb,
    $19::jsonb,
    $20,
    $21,
    $22,
    $23,
    $24,
    $25,
    $26,
    $27,
    $28
FROM calendars AS c
WHERE c.user_id = $1
  AND c.account_id = $2
  AND c.id = $3
ON CONFLICT (calendar_id, external_id) DO UPDATE
SET ical_uid                    = EXCLUDED.ical_uid,
    recurring_event_id          = EXCLUDED.recurring_event_id,
    status                      = EXCLUDED.status,
    summary                     = EXCLUDED.summary,
    description                 = EXCLUDED.description,
    location                    = EXCLUDED.location,
    start_at                    = EXCLUDED.start_at,
    end_at                      = EXCLUDED.end_at,
    all_day                     = EXCLUDED.all_day,
    time_zone                   = EXCLUDED.time_zone,
    recurrence_rule             = EXCLUDED.recurrence_rule,
    html_link                   = EXCLUDED.html_link,
    conference_url              = EXCLUDED.conference_url,
    organizer                   = EXCLUDED.organizer,
    attendees                   = EXCLUDED.attendees,
    self_status                 = EXCLUDED.self_status,
    guests_can_see_other_guests = EXCLUDED.guests_can_see_other_guests,
    guests_can_modify           = EXCLUDED.guests_can_modify,
    transparency                = EXCLUDED.transparency,
    event_type                  = EXCLUDED.event_type,
    etag                        = EXCLUDED.etag,
    remote_updated_at           = EXCLUDED.remote_updated_at,
    out_of_office_decline_mode    = EXCLUDED.out_of_office_decline_mode,
    out_of_office_decline_message = EXCLUDED.out_of_office_decline_message,
    reminded_at                 = CASE WHEN e.start_at = EXCLUDED.start_at THEN e.reminded_at END,
    updated_at                  = now()
RETURNING` + eventColumns + `;
`

func (r *EventRepository) Upsert(ctx context.Context, userID, accountID, calendarID uuid.UUID, events []domain.EventData) ([]domain.Event, error) {
	if len(events) == 0 {
		return []domain.Event{}, nil
	}

	var batch pgx.Batch

	for _, event := range events {
		batch.Queue(upsertEvent,
			userID,
			accountID,
			calendarID,
			event.ExternalID,
			event.ICalUID,
			event.RecurringEventID,
			event.Status,
			event.Summary,
			event.Description,
			event.Location,
			event.Start,
			event.End,
			event.AllDay,
			event.TimeZone,
			event.RecurrenceRule,
			event.HTMLLink,
			event.ConferenceURL,
			newOrganizer(event.Organizer),
			newAttendeeList(event.Attendees),
			event.SelfStatus,
			event.GuestsCanSeeOtherGuests,
			event.GuestsCanModify,
			event.Transparency,
			event.EventType,
			event.ETag,
			event.RemoteUpdatedAt,
			event.OutOfOffice.DeclineMode,
			event.OutOfOffice.DeclineMessage,
		)
	}

	results := r.pool.SendBatch(ctx, &batch)
	stored := make([]domain.Event, 0, len(events))

	for range events {
		rows, err := results.Query()
		if err != nil {
			_ = results.Close()

			return nil, fmt.Errorf("upsert event: %w", err)
		}

		row, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[eventRow])
		if err != nil {
			_ = results.Close()

			return nil, pgkit.NotFound(err)
		}

		stored = append(stored, row.domain())
	}

	if err := results.Close(); err != nil {
		return nil, fmt.Errorf("close upsert batch: %w", err)
	}

	return stored, nil
}

const deleteExternalEvents = `
DELETE FROM events
WHERE user_id = $1
  AND calendar_id = $2
  AND (
      external_id = ANY($3::text[])
      OR recurring_event_id = ANY($3::text[])
  );
`

func (r *EventRepository) DeleteExternal(ctx context.Context, userID, calendarID uuid.UUID, externalIDs []string) error {
	if len(externalIDs) == 0 {
		return nil
	}

	if _, err := r.pool.Exec(ctx, deleteExternalEvents, userID, calendarID, externalIDs); err != nil {
		return fmt.Errorf("delete external events: %w", err)
	}

	return nil
}

const deleteEventsOutside = `
DELETE FROM events
WHERE user_id = $1
  AND calendar_id = $2
  AND (
      external_id <> ALL($3::text[])
      OR end_at <= $4
      OR start_at >= $5
  );
`

func (r *EventRepository) DeleteOutside(ctx context.Context, userID, calendarID uuid.UUID, keepExternalIDs []string, windowStart, windowEnd time.Time) error {
	if keepExternalIDs == nil {
		keepExternalIDs = []string{}
	}

	if _, err := r.pool.Exec(ctx, deleteEventsOutside, userID, calendarID, keepExternalIDs, windowStart, windowEnd); err != nil {
		return fmt.Errorf("delete events outside window: %w", err)
	}

	return nil
}

const deleteEvent = `
DELETE FROM events
WHERE user_id = $1
  AND id = $2;
`

func (r *EventRepository) Delete(ctx context.Context, userID, id uuid.UUID) error {
	tag, err := r.pool.Exec(ctx, deleteEvent, userID, id)
	if err != nil {
		return fmt.Errorf("delete event: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return errs.ErrNotFound
	}

	return nil
}

const searchAttendees = `
WITH own AS (
    SELECT
        lower(a.email) AS email
    FROM accounts AS a
    WHERE a.user_id = $1
),
stored AS (
    SELECT
        e.start_at,
        e.organizer,
        e.attendees,
        lower(COALESCE(e.organizer ->> 'email', '')) IN (SELECT o.email FROM own AS o) AS hosted
    FROM events AS e
    WHERE e.user_id = $1
      AND e.status <> 'cancelled'
),
seen AS (
    SELECT
        lower(g.guest ->> 'email') AS email,
        COALESCE(g.guest ->> 'name', '') AS name,
        s.start_at AS at,
        CASE WHEN s.hosted THEN 2.0 ELSE 0.25 END::float8 AS weight
    FROM stored AS s
    CROSS JOIN LATERAL jsonb_array_elements(s.attendees) AS g (guest)
    UNION ALL
    SELECT
        lower(s.organizer ->> 'email') AS email,
        COALESCE(s.organizer ->> 'name', '') AS name,
        s.start_at AS at,
        1.0::float8 AS weight
    FROM stored AS s
    WHERE s.organizer IS NOT NULL
      AND NOT s.hosted
    UNION ALL
    SELECT
        lower(a.email) AS email,
        COALESCE(a.display_name, '') AS name,
        a.created_at AS at,
        0.1::float8 AS weight
    FROM accounts AS a
    WHERE a.user_id = $1
      AND cardinality($2::text[]) > 0
),
ranked AS (
    SELECT
        s.email,
        (array_agg(s.name ORDER BY s.at DESC) FILTER (WHERE s.name <> ''))[1] AS name,
        CASE
            WHEN s.email IN (SELECT o.email FROM own AS o) THEN 0.1::float8
            ELSE sum(s.weight / (1.0 + abs(extract(epoch FROM now() - s.at)) / 2592000.0))
        END AS score
    FROM seen AS s
    WHERE COALESCE(s.email, '') <> ''
      AND s.email NOT LIKE '%calendar.google.com'
      AND (
          cardinality($2::text[]) > 0
          OR s.email NOT IN (SELECT o.email FROM own AS o)
      )
    GROUP BY s.email
)
SELECT
    COALESCE(r.name, '') AS name,
    r.email
FROM ranked AS r
WHERE NOT EXISTS (
    SELECT 1
    FROM unnest($2::text[]) AS p (pattern)
    WHERE NOT (r.email ILIKE p.pattern ESCAPE '\' OR COALESCE(r.name, '') ILIKE p.pattern ESCAPE '\')
)
ORDER BY
    CASE
        WHEN $3::text = '' THEN 0
        WHEN r.email ILIKE $3 ESCAPE '\'
          OR COALESCE(r.name, '') ILIKE $3 ESCAPE '\'
        THEN 0
        WHEN r.email ILIKE $3 || '%' ESCAPE '\'
          OR COALESCE(r.name, '') ILIKE $3 || '%' ESCAPE '\'
          OR COALESCE(r.name, '') ILIKE '% ' || $3 || '%' ESCAPE '\'
        THEN 1
        ELSE 2
    END,
    r.score DESC,
    r.email
LIMIT $4;
`

func (r *EventRepository) Attendees(ctx context.Context, userID uuid.UUID, query string, limit int) ([]domain.Contact, error) {
	tokens := strings.Fields(query)
	prefix := likeEscape(strings.Join(tokens, " "))

	rows, err := r.pool.Query(ctx, searchAttendees, userID, containsPatterns(tokens), prefix, limit)
	if err != nil {
		return nil, fmt.Errorf("query attendees: %w", err)
	}

	contacts, err := pgx.CollectRows(rows, pgx.RowToStructByName[domain.Contact])
	if err != nil {
		return nil, fmt.Errorf("collect attendees: %w", err)
	}

	return contacts, nil
}

func (r *EventRepository) many(ctx context.Context, query string, args ...any) ([]domain.Event, error) {
	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query events: %w", err)
	}

	collected, err := pgx.CollectRows(rows, pgx.RowToStructByName[eventRow])
	if err != nil {
		return nil, fmt.Errorf("collect events: %w", err)
	}

	return eventsFromRows(collected), nil
}
