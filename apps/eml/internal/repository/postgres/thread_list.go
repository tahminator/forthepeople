package postgres

import (
	"context"
	"fmt"
	"strings"
	"time"
	"unicode"
	"uuid"

	"github.com/jackc/pgx/v5"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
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
          WHERE m.from_email ILIKE p.pattern ESCAPE '\' OR COALESCE(m.from_name, '') ILIKE p.pattern ESCAPE '\'
      )
      AND NOT EXISTS (
          SELECT 1
          FROM unnest($7::text[]) AS p (pattern)
          WHERE NOT EXISTS (
              SELECT 1
              FROM jsonb_array_elements(m."to" || m.cc) AS a (recipient)
              WHERE a.recipient ->> 'email' ILIKE p.pattern ESCAPE '\'
                 OR a.recipient ->> 'name' ILIKE p.pattern ESCAPE '\'
          )
      )
      AND NOT EXISTS (
          SELECT 1
          FROM unnest($8::text[]) AS p (pattern)
          WHERE EXISTS (
              SELECT 1
              FROM jsonb_array_elements(m."to" || m.cc) AS a (recipient)
              WHERE a.recipient ->> 'email' ILIKE p.pattern ESCAPE '\'
                 OR a.recipient ->> 'name' ILIKE p.pattern ESCAPE '\'
          )
      )
      AND NOT EXISTS (
          SELECT 1
          FROM unnest($9::text[]) AS p (pattern)
          WHERE NOT EXISTS (
              SELECT 1
              FROM jsonb_array_elements(m.cc) AS a (recipient)
              WHERE a.recipient ->> 'email' ILIKE p.pattern ESCAPE '\'
                 OR a.recipient ->> 'name' ILIKE p.pattern ESCAPE '\'
          )
      )
      AND NOT EXISTS (
          SELECT 1
          FROM unnest($10::text[]) AS p (pattern)
          WHERE EXISTS (
              SELECT 1
              FROM jsonb_array_elements(m.cc) AS a (recipient)
              WHERE a.recipient ->> 'email' ILIKE p.pattern ESCAPE '\'
                 OR a.recipient ->> 'name' ILIKE p.pattern ESCAPE '\'
          )
      )
      AND NOT EXISTS (
          SELECT 1
          FROM unnest($11::text[]) AS p (pattern)
          WHERE NOT (m.subject ILIKE p.pattern ESCAPE '\')
      )
      AND NOT EXISTS (
          SELECT 1
          FROM unnest($12::text[]) AS p (pattern)
          WHERE m.subject ILIKE p.pattern ESCAPE '\'
      )
      AND NOT EXISTS (
          SELECT 1
          FROM unnest($13::text[]) AS p (pattern)
          WHERE NOT EXISTS (
              SELECT 1
              FROM attachments AS att
              WHERE att.message_id = m.id
                AND att.filename ILIKE p.pattern ESCAPE '\'
          )
      )
      AND NOT EXISTS (
          SELECT 1
          FROM unnest($14::text[]) AS p (pattern)
          WHERE EXISTS (
              SELECT 1
              FROM attachments AS att
              WHERE att.message_id = m.id
                AND att.filename ILIKE p.pattern ESCAPE '\'
          )
      )
      AND NOT EXISTS (
          SELECT 1
          FROM unnest($15::text[]) AS p (pattern)
          WHERE NOT (
              m.subject ILIKE p.pattern ESCAPE '\'
              OR m.snippet ILIKE p.pattern ESCAPE '\'
              OR COALESCE(m.from_name, '') ILIKE p.pattern ESCAPE '\'
              OR m.from_email ILIKE p.pattern ESCAPE '\'
              OR EXISTS (
                  SELECT 1
                  FROM attachments AS att
                  WHERE att.message_id = m.id
                    AND att.filename ILIKE p.pattern ESCAPE '\'
              )
          )
      )
      AND NOT EXISTS (
          SELECT 1
          FROM unnest($16::text[]) AS p (pattern)
          WHERE m.subject ILIKE p.pattern ESCAPE '\'
             OR m.snippet ILIKE p.pattern ESCAPE '\'
             OR COALESCE(m.from_name, '') ILIKE p.pattern ESCAPE '\'
             OR m.from_email ILIKE p.pattern ESCAPE '\'
             OR EXISTS (
                 SELECT 1
                 FROM attachments AS att
                 WHERE att.message_id = m.id
                   AND att.filename ILIKE p.pattern ESCAPE '\'
             )
      )
      AND NOT EXISTS (
          SELECT 1
          FROM unnest($17::text[]) AS k (kind)
          WHERE NOT EXISTS (
              SELECT 1
              FROM attachments AS att
              WHERE att.message_id = m.id
                AND (
                    (k.kind = 'image' AND (att.mime_type ILIKE 'image/%' OR att.filename ~* '\.(png|jpe?g|gif|webp|bmp|svg|heic|heif|avif|tiff?)$'))
                    OR (k.kind = 'pdf' AND (lower(att.mime_type) = 'application/pdf' OR att.filename ~* '\.pdf$'))
                    OR (k.kind = 'video' AND (att.mime_type ILIKE 'video/%' OR att.filename ~* '\.(mp4|mov|m4v|avi|mkv|webm|wmv)$'))
                    OR (k.kind = 'audio' AND (att.mime_type ILIKE 'audio/%' OR att.filename ~* '\.(mp3|wav|m4a|ogg|flac|aac|opus)$'))
                    OR (k.kind = 'document' AND (
                        lower(att.mime_type) IN (
                            'application/pdf',
                            'application/msword',
                            'application/vnd.openxmlformats-officedocument.wordprocessingml.document',
                            'application/vnd.oasis.opendocument.text',
                            'application/rtf',
                            'text/plain',
                            'text/rtf'
                        )
                        OR att.filename ~* '\.(pdf|docx?|txt|rtf|odt)$'
                    ))
                )
          )
      )
      AND NOT EXISTS (
          SELECT 1
          FROM unnest($18::text[]) AS k (kind)
          WHERE EXISTS (
              SELECT 1
              FROM attachments AS att
              WHERE att.message_id = m.id
                AND (
                    (k.kind = 'image' AND (att.mime_type ILIKE 'image/%' OR att.filename ~* '\.(png|jpe?g|gif|webp|bmp|svg|heic|heif|avif|tiff?)$'))
                    OR (k.kind = 'pdf' AND (lower(att.mime_type) = 'application/pdf' OR att.filename ~* '\.pdf$'))
                    OR (k.kind = 'video' AND (att.mime_type ILIKE 'video/%' OR att.filename ~* '\.(mp4|mov|m4v|avi|mkv|webm|wmv)$'))
                    OR (k.kind = 'audio' AND (att.mime_type ILIKE 'audio/%' OR att.filename ~* '\.(mp3|wav|m4a|ogg|flac|aac|opus)$'))
                    OR (k.kind = 'document' AND (
                        lower(att.mime_type) IN (
                            'application/pdf',
                            'application/msword',
                            'application/vnd.openxmlformats-officedocument.wordprocessingml.document',
                            'application/vnd.oasis.opendocument.text',
                            'application/rtf',
                            'text/plain',
                            'text/rtf'
                        )
                        OR att.filename ~* '\.(pdf|docx?|txt|rtf|odt)$'
                    ))
                )
          )
      )
      AND ($19::boolean IS NULL OR m.is_read <> $19::boolean)
      AND ($20::boolean IS NULL OR m.is_starred = $20::boolean)
      AND (
          $21::boolean IS NULL
          OR (
              m.is_starred
              OR m.subject ~* '(verification|security alert|2fa|otp|one-time|password reset|receipt|invoice|urgent|action required)'
              OR (
                  m.from_email !~* '(no-?reply|noreply|newsletter|marketing|digest|notifications?@|updates?@|promo|bounce)'
                  AND m.snippet !~* 'unsubscribe'
                  AND (
                      (
                          jsonb_array_length(m."to") <= 4
                          AND EXISTS (
                              SELECT 1
                              FROM mailboxes AS mb
                              WHERE mb.id = m.mailbox_id
                                AND EXISTS (
                                    SELECT 1
                                    FROM jsonb_array_elements(m."to") AS r (rec)
                                    WHERE lower(r.rec ->> 'email') = lower(mb.email)
                                )
                          )
                      )
                      OR m.in_reply_to IS NOT NULL
                      OR m.subject ~* '^re:'
                      OR m.subject ~* '(urgent|important|action required|deadline|asap|invoice|receipt|payment|security|verification|code|otp|alert|interview|offer|flight|reservation|contract|meeting|invite)'
                      OR m.snippet ~* '(urgent|action required|verification code|security alert|due date|invoice|flight)'
                  )
              )
          ) = $21::boolean
      )
      AND ($22::boolean IS NULL OR m.has_attachments = $22::boolean)
      AND ($23::bigint IS NULL OR m.size_bytes > $23::bigint)
      AND ($24::bigint IS NULL OR m.size_bytes < $24::bigint)
      AND ($25::timestamptz IS NULL OR m.received_at >= $25::timestamptz)
      AND ($26::timestamptz IS NULL OR m.received_at < $26::timestamptz)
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
    WHERE $27::timestamptz IS NULL
       OR (c.received_at, c.id) < ($27::timestamptz, $28::uuid)
    ORDER BY c.received_at DESC, c.id DESC
    LIMIT $29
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
		SearchTextQuery(query.Search.Text, query.Search.ExcludeText),
		likePatterns(query.Search.From),
		likePatterns(query.Search.ExcludeFrom),
		likePatterns(query.Search.To),
		likePatterns(query.Search.ExcludeTo),
		likePatterns(query.Search.Cc),
		likePatterns(query.Search.ExcludeCc),
		likePatterns(query.Search.Subject),
		likePatterns(query.Search.ExcludeSubject),
		likePatterns(query.Search.Filename),
		likePatterns(query.Search.ExcludeFilename),
		likePatterns(query.Search.ContainsText),
		likePatterns(query.Search.ExcludeContainsText),
		attachmentKinds(query.Search.AttachmentKinds),
		attachmentKinds(query.Search.ExcludeAttachmentKinds),
		query.Search.Unread,
		query.Search.Starred,
		query.Search.Important,
		query.Search.HasAttachment,
		query.Search.MinSizeBytes,
		query.Search.MaxSizeBytes,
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

func attachmentKinds(kinds []domain.AttachmentKind) []string {
	values := make([]string, 0, len(kinds))

	for _, kind := range kinds {
		values = append(values, string(kind))
	}

	return values
}

func TextSearchQuery(phrases []string) *string {
	return SearchTextQuery(phrases, nil)
}

func SearchTextQuery(include, exclude []string) *string {
	groups := make([]string, 0, len(include)+len(exclude))

	for _, phrase := range include {
		if group := phraseTSQuery(phrase); group != "" {
			groups = append(groups, group)
		}
	}

	for _, phrase := range exclude {
		if group := phraseTSQuery(phrase); group != "" {
			groups = append(groups, "!"+group)
		}
	}

	if len(groups) == 0 {
		return nil
	}

	query := strings.Join(groups, " & ")

	return &query
}

func phraseTSQuery(phrase string) string {
	var words []string

	for _, field := range strings.Fields(phrase) {
		if word := searchWord(field); word != "" {
			words = append(words, "'"+word+"'")
		}
	}

	if len(words) == 0 {
		return ""
	}

	words[len(words)-1] += ":*"

	return "(" + strings.Join(words, " <-> ") + ")"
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
