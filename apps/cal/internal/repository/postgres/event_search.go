package postgres

import (
	"context"
	"strings"
	"time"
	"unicode"
	"uuid"

	"github.com/tahminator/forthepeople/apps/cal/internal/domain"
)

const searchEventsFilter = `
SELECT` + eventColumns + `
FROM events AS e
JOIN calendars AS c ON c.id = e.calendar_id
WHERE e.user_id = $1
  AND e.status <> 'cancelled'
  AND ($2::uuid IS NULL OR e.account_id = $2)
  AND ($3::text IS NULL OR e.search_vector @@ to_tsquery('simple', $3::text))
  AND NOT EXISTS (
      SELECT 1
      FROM unnest($4::text[]) AS p (pattern)
      WHERE NOT (
          COALESCE(e.organizer ->> 'email', '') ILIKE p.pattern ESCAPE '\'
          OR COALESCE(e.organizer ->> 'name', '') ILIKE p.pattern ESCAPE '\'
          OR EXISTS (
              SELECT 1
              FROM jsonb_array_elements(e.attendees) AS g (guest)
              WHERE g.guest ->> 'email' ILIKE p.pattern ESCAPE '\'
                 OR g.guest ->> 'name' ILIKE p.pattern ESCAPE '\'
          )
      )
  )
  AND NOT EXISTS (
      SELECT 1
      FROM unnest($5::text[]) AS p (pattern)
      WHERE COALESCE(e.organizer ->> 'email', '') ILIKE p.pattern ESCAPE '\'
         OR COALESCE(e.organizer ->> 'name', '') ILIKE p.pattern ESCAPE '\'
         OR EXISTS (
             SELECT 1
             FROM jsonb_array_elements(e.attendees) AS g (guest)
             WHERE g.guest ->> 'email' ILIKE p.pattern ESCAPE '\'
                OR g.guest ->> 'name' ILIKE p.pattern ESCAPE '\'
         )
  )
  AND NOT EXISTS (
      SELECT 1
      FROM unnest($6::text[]) AS p (pattern)
      WHERE NOT (e.summary ILIKE p.pattern ESCAPE '\')
  )
  AND NOT EXISTS (
      SELECT 1
      FROM unnest($7::text[]) AS p (pattern)
      WHERE e.summary ILIKE p.pattern ESCAPE '\'
  )
  AND NOT EXISTS (
      SELECT 1
      FROM unnest($8::text[]) AS p (pattern)
      WHERE NOT (e.location ILIKE p.pattern ESCAPE '\')
  )
  AND NOT EXISTS (
      SELECT 1
      FROM unnest($9::text[]) AS p (pattern)
      WHERE e.location ILIKE p.pattern ESCAPE '\'
  )
  AND NOT EXISTS (
      SELECT 1
      FROM unnest($10::text[]) AS p (pattern)
      WHERE NOT (c.name ILIKE p.pattern ESCAPE '\')
  )
  AND NOT EXISTS (
      SELECT 1
      FROM unnest($11::text[]) AS p (pattern)
      WHERE c.name ILIKE p.pattern ESCAPE '\'
  )
  AND COALESCE(e.self_status, '') = ALL($12::text[])
  AND COALESCE(e.self_status, '') <> ALL($13::text[])
  AND ($14::boolean IS NULL OR (e.recurring_event_id IS NOT NULL OR e.recurrence_rule <> '') = $14::boolean)
  AND ($15::boolean IS NULL OR e.all_day = $15::boolean)
  AND ($16::boolean IS NULL OR (e.conference_url <> '') = $16::boolean)
  AND ($17::timestamptz IS NULL OR e.start_at >= $17::timestamptz)
  AND ($18::timestamptz IS NULL OR e.start_at < $18::timestamptz)
`

const searchUpcomingEvents = searchEventsFilter + `
  AND ($19::boolean OR e.end_at > $20::timestamptz)
  AND ($21::timestamptz IS NULL OR (e.start_at, e.id) > ($21::timestamptz, $22::uuid))
ORDER BY e.start_at, e.id
LIMIT $23;
`

const searchPastEvents = searchEventsFilter + `
  AND ($19::boolean OR e.end_at <= $20::timestamptz)
  AND ($21::timestamptz IS NULL OR (e.start_at, e.id) < ($21::timestamptz, $22::uuid))
ORDER BY e.start_at DESC, e.id DESC
LIMIT $23;
`

func (r *EventRepository) Search(ctx context.Context, userID uuid.UUID, query domain.EventSearchQuery) ([]domain.Event, error) {
	search := query.Search
	statement := searchUpcomingEvents

	if query.Past {
		statement = searchPastEvents
	}

	var (
		cursorAt *time.Time
		cursorID *uuid.UUID
	)

	if query.Cursor != nil {
		cursorAt = &query.Cursor.Start
		cursorID = &query.Cursor.ID
	}

	return r.many(ctx, statement,
		userID,
		query.AccountID,
		eventTextQuery(search.Text, search.ExcludeText),
		containsPatterns(search.With),
		containsPatterns(search.ExcludeWith),
		containsPatterns(search.Title),
		containsPatterns(search.ExcludeTitle),
		containsPatterns(search.Where),
		containsPatterns(search.ExcludeWhere),
		containsPatterns(search.Calendar),
		containsPatterns(search.ExcludeCalendar),
		attendeeStatuses(search.Status),
		attendeeStatuses(search.ExcludeStatus),
		search.Recurring,
		search.AllDay,
		search.HasConference,
		search.After,
		search.Before,
		search.Dated(),
		query.Now,
		cursorAt,
		cursorID,
		query.Limit,
	)
}

func attendeeStatuses(statuses []domain.AttendeeStatus) []string {
	values := make([]string, 0, len(statuses))

	for _, status := range statuses {
		values = append(values, string(status))
	}

	return values
}

func likeEscape(value string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(value)
}

func containsPatterns(values []string) []string {
	patterns := make([]string, 0, len(values))

	for _, value := range values {
		patterns = append(patterns, "%"+likeEscape(value)+"%")
	}

	return patterns
}

func eventTextQuery(include, exclude []string) *string {
	groups := make([]string, 0, len(include)+len(exclude))

	for _, phrase := range include {
		if group := tsPhrase(phrase); group != "" {
			groups = append(groups, group)
		}
	}

	for _, phrase := range exclude {
		if group := tsPhrase(phrase); group != "" {
			groups = append(groups, "!"+group)
		}
	}

	if len(groups) == 0 {
		return nil
	}

	query := strings.Join(groups, " & ")

	return &query
}

func tsPhrase(phrase string) string {
	var words []string

	for _, field := range strings.Fields(phrase) {
		if word := tsWord(field); word != "" {
			words = append(words, "'"+word+"'")
		}
	}

	if len(words) == 0 {
		return ""
	}

	words[len(words)-1] += ":*"

	return "(" + strings.Join(words, " <-> ") + ")"
}

func tsWord(field string) string {
	var builder strings.Builder

	for _, r := range field {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || strings.ContainsRune("@._-+", r) {
			builder.WriteRune(r)
		}
	}

	return strings.Trim(builder.String(), "@._-+")
}
