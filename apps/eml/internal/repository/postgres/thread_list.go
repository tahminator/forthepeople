package postgres

import (
	"context"
	"fmt"
	"strings"
	"time"
	"unicode"
	"uuid"

	"github.com/jackc/pgx/v5"

	"github.com/tahminator/eml/internal/domain"
)

const listThreads = `
WITH latest AS (
    SELECT DISTINCT ON (m.thread_id)` + messageColumns + `
    FROM messages AS m
    WHERE m.user_id = $1
      AND ($2::uuid IS NULL OR m.mailbox_id = $2)
      AND (
          (
              $3::text = 'starred'
              AND m.is_starred
              AND NOT EXISTS (
                  SELECT 1
                  FROM message_folders AS mf
                  JOIN folders AS f ON f.id = mf.folder_id
                  WHERE mf.message_id = m.id
                    AND f.role IN ('trash', 'spam')
              )
          )
          OR (
              $3::text <> 'starred'
              AND EXISTS (
                  SELECT 1
                  FROM message_folders AS mf
                  JOIN folders AS f ON f.id = mf.folder_id
                  WHERE mf.message_id = m.id
                    AND f.role = $3::text
              )
          )
      )
      AND ($4::text IS NULL OR m.search_vector @@ to_tsquery('simple', $4::text))
      AND NOT EXISTS (
          SELECT 1
          FROM unnest($5::text[]) AS p (pattern)
          WHERE NOT (m.from_email ILIKE p.pattern ESCAPE '\' OR COALESCE(m.from_name, '') ILIKE p.pattern ESCAPE '\')
      )
      AND NOT EXISTS (
          SELECT 1
          FROM unnest($6::text[]) AS p (pattern)
          WHERE NOT EXISTS (
              SELECT 1
              FROM jsonb_array_elements(m."to" || m.cc) AS a (recipient)
              WHERE a.recipient ->> 'email' ILIKE p.pattern ESCAPE '\'
                 OR a.recipient ->> 'name' ILIKE p.pattern ESCAPE '\'
          )
      )
      AND NOT EXISTS (
          SELECT 1
          FROM unnest($7::text[]) AS p (pattern)
          WHERE NOT (m.subject ILIKE p.pattern ESCAPE '\')
      )
      AND ($8::boolean IS NULL OR m.is_read <> $8::boolean)
      AND ($9::boolean IS NULL OR m.is_starred = $9::boolean)
      AND ($10::boolean IS NULL OR m.has_attachments = $10::boolean)
      AND ($11::timestamptz IS NULL OR m.received_at >= $11::timestamptz)
      AND ($12::timestamptz IS NULL OR m.received_at < $12::timestamptz)
    ORDER BY m.thread_id, m.received_at DESC, m.id DESC
)
SELECT
    l.id,
    l.user_id,
    l.mailbox_id,
    l.thread_id,
    l.external_id,
    l.message_id_header,
    l.in_reply_to,
    l.message_references,
    l.from_name,
    l.from_email,
    l.recipients,
    l.cc,
    l.reply_to,
    l.subject,
    l.snippet,
    l.sent_at,
    l.received_at,
    l.is_read,
    l.is_starred,
    l.has_attachments,
    l.size_bytes,
    a.message_count,
    a.unread_count,
    a.thread_starred,
    a.thread_attachments,
    p.participants
FROM (
    SELECT c.*
    FROM latest AS c
    WHERE $13::timestamptz IS NULL
       OR (c.received_at, c.id) < ($13::timestamptz, $14::uuid)
    ORDER BY c.received_at DESC, c.id DESC
    LIMIT $15
) AS l
CROSS JOIN LATERAL (
    SELECT
        count(*)::integer                           AS message_count,
        (count(*) FILTER (WHERE NOT t.is_read))::integer AS unread_count,
        COALESCE(bool_or(t.is_starred), false)      AS thread_starred,
        COALESCE(bool_or(t.has_attachments), false) AS thread_attachments
    FROM messages AS t
    WHERE t.user_id = $1
      AND t.thread_id = l.thread_id
) AS a
CROSS JOIN LATERAL (
    SELECT COALESCE(
        jsonb_agg(jsonb_build_object('name', s.name, 'email', s.email) ORDER BY s.first_at, s.email),
        '[]'::jsonb
    ) AS participants
    FROM (
        SELECT
            (array_agg(t.from_email ORDER BY t.received_at DESC))[1] AS email,
            COALESCE(
                (array_agg(t.from_name ORDER BY (t.from_name IS NULL OR t.from_name = ''), t.received_at DESC))[1],
                ''
            )                                                         AS name,
            min(t.received_at)                                        AS first_at
        FROM messages AS t
        WHERE t.user_id = $1
          AND t.thread_id = l.thread_id
        GROUP BY lower(t.from_email)
    ) AS s
) AS p
ORDER BY l.received_at DESC, l.id DESC;
`

type threadRow struct {
	messageRow
	MessageCount      int         `db:"message_count"`
	UnreadCount       int         `db:"unread_count"`
	ThreadStarred     bool        `db:"thread_starred"`
	ThreadAttachments bool        `db:"thread_attachments"`
	Participants      addressList `db:"participants"`
}

func (r *ThreadRepository) List(ctx context.Context, query domain.ThreadQuery) ([]domain.ThreadSummary, error) {
	role := query.Role
	if query.Search.Role != nil {
		role = *query.Search.Role
	}

	var (
		cursorAt *time.Time
		cursorID *uuid.UUID
	)

	if query.Cursor != nil {
		cursorAt = &query.Cursor.ReceivedAt
		cursorID = &query.Cursor.ID
	}

	rows, err := r.pool.Query(ctx, listThreads,
		query.UserID,
		query.MailboxID,
		string(role),
		TextSearchQuery(query.Search.Text),
		likePatterns(query.Search.From),
		likePatterns(query.Search.To),
		likePatterns(query.Search.Subject),
		query.Search.Unread,
		query.Search.Starred,
		query.Search.HasAttachment,
		query.Search.After,
		query.Search.Before,
		cursorAt,
		cursorID,
		query.Limit+1,
	)
	if err != nil {
		return nil, fmt.Errorf("query threads: %w", err)
	}

	collected, err := pgx.CollectRows(rows, pgx.RowToStructByName[threadRow])
	if err != nil {
		return nil, fmt.Errorf("collect threads: %w", err)
	}

	summaries := make([]domain.ThreadSummary, 0, len(collected))

	for _, row := range collected {
		summaries = append(summaries, domain.ThreadSummary{
			ThreadID:       row.ThreadID,
			MailboxID:      row.MailboxID,
			Latest:         row.domain(),
			Participants:   row.Participants.domain(),
			MessageCount:   row.MessageCount,
			UnreadCount:    row.UnreadCount,
			IsStarred:      row.ThreadStarred,
			HasAttachments: row.ThreadAttachments,
		})
	}

	return summaries, nil
}

func EscapeLike(value string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(value)
}

func likePatterns(values []string) []string {
	patterns := make([]string, 0, len(values))

	for _, value := range values {
		patterns = append(patterns, "%"+EscapeLike(value)+"%")
	}

	return patterns
}

func TextSearchQuery(phrases []string) *string {
	groups := make([]string, 0, len(phrases))

	for _, phrase := range phrases {
		var words []string

		for _, field := range strings.Fields(phrase) {
			if word := searchWord(field); word != "" {
				words = append(words, "'"+word+"'")
			}
		}

		if len(words) == 0 {
			continue
		}

		words[len(words)-1] += ":*"
		groups = append(groups, "("+strings.Join(words, " <-> ")+")")
	}

	if len(groups) == 0 {
		return nil
	}

	query := strings.Join(groups, " & ")

	return &query
}

func searchWord(field string) string {
	var builder strings.Builder

	for _, r := range field {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || strings.ContainsRune("@._-+", r) {
			builder.WriteRune(r)
		}
	}

	return strings.Trim(builder.String(), "@._-+")
}
