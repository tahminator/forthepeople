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

type EventDraftRepository struct {
	pool *pgxpool.Pool
}

func NewEventDraftRepository(pool *pgxpool.Pool) *EventDraftRepository {
	return &EventDraftRepository{pool: pool}
}

const eventDraftColumns = `
    d.id,
    d.user_id,
    d.calendar_id,
    d.event_id,
    d.mode,
    d.scope,
    d.summary,
    d.description,
    d.location,
    d.start_at,
    d.end_at,
    d.all_day,
    d.time_zone,
    d.recurrence_rule,
    d.attendees,
    d.guests_can_see_other_guests,
    d.add_conference,
    d.send_updates,
    d.event_type,
    d.out_of_office_decline_mode,
    d.out_of_office_decline_message,
    d.version,
    d.created_at,
    d.updated_at`

type eventDraftRow struct {
	ID                      uuid.UUID             `db:"id"`
	UserID                  uuid.UUID             `db:"user_id"`
	CalendarID              *uuid.UUID            `db:"calendar_id"`
	EventID                 *uuid.UUID            `db:"event_id"`
	Mode                    domain.EventDraftMode `db:"mode"`
	Scope                   domain.EditScope      `db:"scope"`
	Summary                 string                `db:"summary"`
	Description             string                `db:"description"`
	Location                string                `db:"location"`
	StartAt                 time.Time             `db:"start_at"`
	EndAt                   time.Time             `db:"end_at"`
	AllDay                  bool                  `db:"all_day"`
	TimeZone                string                `db:"time_zone"`
	RecurrenceRule          string                `db:"recurrence_rule"`
	Attendees               guestList             `db:"attendees"`
	GuestsCanSeeOtherGuests bool                  `db:"guests_can_see_other_guests"`
	AddConference           bool                  `db:"add_conference"`
	SendUpdates             bool                  `db:"send_updates"`
	EventType               string                `db:"event_type"`
	DeclineMode             domain.DeclineMode    `db:"out_of_office_decline_mode"`
	DeclineMessage          string                `db:"out_of_office_decline_message"`
	Version                 int                   `db:"version"`
	CreatedAt               time.Time             `db:"created_at"`
	UpdatedAt               time.Time             `db:"updated_at"`
}

func (r eventDraftRow) domain() domain.EventDraft {
	return domain.EventDraft{
		ID:         r.ID,
		UserID:     r.UserID,
		CalendarID: r.CalendarID,
		EventID:    r.EventID,
		Mode:       r.Mode,
		Scope:      r.Scope,
		Fields: domain.EventFields{
			Summary:                 r.Summary,
			Description:             r.Description,
			Location:                r.Location,
			Start:                   r.StartAt,
			End:                     r.EndAt,
			AllDay:                  r.AllDay,
			TimeZone:                r.TimeZone,
			RecurrenceRule:          r.RecurrenceRule,
			Guests:                  r.Attendees.domain(),
			GuestsCanSeeOtherGuests: r.GuestsCanSeeOtherGuests,
			AddConference:           r.AddConference,
			EventType:               r.EventType,
			OutOfOffice:             domain.OutOfOffice{DeclineMode: r.DeclineMode, DeclineMessage: r.DeclineMessage},
		},
		SendUpdates: r.SendUpdates,
		Version:     r.Version,
		CreatedAt:   r.CreatedAt,
		UpdatedAt:   r.UpdatedAt,
	}
}

func (r *EventDraftRepository) one(ctx context.Context, query string, args ...any) (domain.EventDraft, error) {
	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return domain.EventDraft{}, fmt.Errorf("query event draft: %w", err)
	}

	row, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[eventDraftRow])
	if err != nil {
		return domain.EventDraft{}, pgkit.NotFound(err)
	}

	return row.domain(), nil
}

const createEventDraft = `
INSERT INTO event_drafts AS d (
    user_id,
    calendar_id,
    event_id,
    mode,
    scope,
    summary,
    description,
    location,
    start_at,
    end_at,
    all_day,
    time_zone,
    recurrence_rule,
    attendees,
    guests_can_see_other_guests,
    add_conference,
    send_updates,
    event_type,
    out_of_office_decline_mode,
    out_of_office_decline_message
)
SELECT
    u.id,
    $2,
    $3,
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
    $14::jsonb,
    $15,
    $16,
    $17,
    $18,
    $19,
    $20
FROM users AS u
WHERE u.id = $1
  AND (
      $2::uuid IS NULL
      OR EXISTS (
          SELECT 1
          FROM calendars AS c
          WHERE c.user_id = $1
            AND c.id = $2
      )
  )
  AND (
      $3::uuid IS NULL
      OR EXISTS (
          SELECT 1
          FROM events AS e
          WHERE e.user_id = $1
            AND e.id = $3
      )
  )
RETURNING` + eventDraftColumns + `;
`

func (r *EventDraftRepository) Create(ctx context.Context, userID uuid.UUID, draft domain.EventDraft) (domain.EventDraft, error) {
	fields := draft.Fields

	return r.one(ctx, createEventDraft,
		userID,
		draft.CalendarID,
		draft.EventID,
		draft.Mode,
		draft.Scope,
		fields.Summary,
		fields.Description,
		fields.Location,
		fields.Start,
		fields.End,
		fields.AllDay,
		fields.TimeZone,
		fields.RecurrenceRule,
		newGuestList(fields.Guests),
		fields.GuestsCanSeeOtherGuests,
		fields.AddConference,
		draft.SendUpdates,
		fields.EventType,
		fields.OutOfOffice.DeclineMode,
		fields.OutOfOffice.DeclineMessage,
	)
}

const findEventDraft = `
SELECT` + eventDraftColumns + `
FROM event_drafts AS d
WHERE d.user_id = $1
  AND d.id = $2;
`

func (r *EventDraftRepository) Find(ctx context.Context, userID, id uuid.UUID) (domain.EventDraft, error) {
	return r.one(ctx, findEventDraft, userID, id)
}

const updateEventDraft = `
UPDATE event_drafts AS d
SET calendar_id                 = $4,
    scope                       = $5,
    summary                     = $6,
    description                 = $7,
    location                    = $8,
    start_at                    = $9,
    end_at                      = $10,
    all_day                     = $11,
    time_zone                   = $12,
    recurrence_rule             = $13,
    attendees                   = $14::jsonb,
    guests_can_see_other_guests = $15,
    add_conference              = $16,
    send_updates                = $17,
    out_of_office_decline_mode    = $18,
    out_of_office_decline_message = $19,
    version                     = d.version + 1,
    updated_at                  = now()
WHERE d.user_id = $1
  AND d.id = $2
  AND d.version = $3
  AND (
      $4::uuid IS NULL
      OR EXISTS (
          SELECT 1
          FROM calendars AS c
          WHERE c.user_id = $1
            AND c.id = $4
      )
  )
RETURNING` + eventDraftColumns + `;
`

const eventDraftVersion = `
SELECT
    d.version
FROM event_drafts AS d
WHERE d.user_id = $1
  AND d.id = $2;
`

func (r *EventDraftRepository) Update(ctx context.Context, userID, id uuid.UUID, version int, update domain.EventDraftUpdate) (domain.EventDraft, error) {
	fields := update.Fields

	draft, err := r.one(ctx, updateEventDraft,
		userID,
		id,
		version,
		update.CalendarID,
		update.Scope,
		fields.Summary,
		fields.Description,
		fields.Location,
		fields.Start,
		fields.End,
		fields.AllDay,
		fields.TimeZone,
		fields.RecurrenceRule,
		newGuestList(fields.Guests),
		fields.GuestsCanSeeOtherGuests,
		fields.AddConference,
		update.SendUpdates,
		fields.OutOfOffice.DeclineMode,
		fields.OutOfOffice.DeclineMessage,
	)
	if !errors.Is(err, errs.ErrNotFound) {
		return draft, err
	}

	var current int

	err = r.pool.QueryRow(ctx, eventDraftVersion, userID, id).Scan(&current)
	if err != nil {
		return domain.EventDraft{}, pgkit.NotFound(err)
	}

	if current != version {
		return domain.EventDraft{}, fmt.Errorf("%w: this draft was changed on another device", errs.ErrConflict)
	}

	return domain.EventDraft{}, errs.ErrNotFound
}

const deleteEventDraft = `
DELETE FROM event_drafts AS d
WHERE d.user_id = $1
  AND d.id = $2;
`

func (r *EventDraftRepository) Delete(ctx context.Context, userID, id uuid.UUID) error {
	tag, err := r.pool.Exec(ctx, deleteEventDraft, userID, id)
	if err != nil {
		return fmt.Errorf("delete event draft: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return errs.ErrNotFound
	}

	return nil
}

const listEventDrafts = `
SELECT` + eventDraftColumns + `
FROM event_drafts AS d
WHERE d.user_id = $1
  AND ($2::timestamptz IS NULL OR (d.updated_at, d.id) < ($2::timestamptz, $3::uuid))
ORDER BY d.updated_at DESC, d.id DESC
LIMIT $4;
`

func (r *EventDraftRepository) List(ctx context.Context, userID uuid.UUID, cursor *domain.EventDraftCursor, limit int) ([]domain.EventDraft, error) {
	var (
		updatedAt *time.Time
		lastID    *uuid.UUID
	)

	if cursor != nil {
		updatedAt = &cursor.UpdatedAt
		lastID = &cursor.ID
	}

	rows, err := r.pool.Query(ctx, listEventDrafts, userID, updatedAt, lastID, limit)
	if err != nil {
		return nil, fmt.Errorf("query event drafts: %w", err)
	}

	collected, err := pgx.CollectRows(rows, pgx.RowToStructByName[eventDraftRow])
	if err != nil {
		return nil, fmt.Errorf("collect event drafts: %w", err)
	}

	drafts := make([]domain.EventDraft, 0, len(collected))

	for _, row := range collected {
		drafts = append(drafts, row.domain())
	}

	return drafts, nil
}
