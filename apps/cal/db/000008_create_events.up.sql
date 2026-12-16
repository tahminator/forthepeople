CREATE TABLE IF NOT EXISTS events (
    id                           uuid        PRIMARY KEY DEFAULT uuidv7(),
    user_id                      uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    account_id                   uuid        NOT NULL REFERENCES accounts (id) ON DELETE CASCADE,
    calendar_id                  uuid        NOT NULL REFERENCES calendars (id) ON DELETE CASCADE,
    external_id                  text        NOT NULL,
    ical_uid                     text        NOT NULL DEFAULT '',
    recurring_event_id           text,
    status                       text        NOT NULL DEFAULT 'confirmed',
    summary                      text        NOT NULL DEFAULT '',
    description                  text        NOT NULL DEFAULT '',
    location                     text        NOT NULL DEFAULT '',
    start_at                     timestamptz NOT NULL,
    end_at                       timestamptz NOT NULL,
    all_day                      boolean     NOT NULL DEFAULT false,
    time_zone                    text        NOT NULL DEFAULT '',
    recurrence_rule              text        NOT NULL DEFAULT '',
    html_link                    text        NOT NULL DEFAULT '',
    conference_url               text        NOT NULL DEFAULT '',
    organizer                    jsonb,
    attendees                    jsonb       NOT NULL DEFAULT '[]',
    self_status                  text,
    guests_can_see_other_guests  boolean     NOT NULL DEFAULT true,
    guests_can_modify            boolean     NOT NULL DEFAULT false,
    transparency                 text        NOT NULL DEFAULT 'opaque',
    event_type                   text        NOT NULL DEFAULT 'default',
    etag                         text        NOT NULL DEFAULT '',
    remote_updated_at            timestamptz,
    reminded_at                  timestamptz,
    search_vector                tsvector    GENERATED ALWAYS AS (
        setweight(to_tsvector('simple', summary), 'A')
        || setweight(to_tsvector('simple', location), 'B')
        || setweight(jsonb_to_tsvector('simple', attendees, '["string"]'), 'B')
        || setweight(to_tsvector('simple', description), 'C')
    ) STORED,
    created_at                   timestamptz NOT NULL DEFAULT now(),
    updated_at                   timestamptz NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX IF NOT EXISTS events_calendar_external_id_idx ON events (calendar_id, external_id);

CREATE INDEX IF NOT EXISTS events_user_start_idx ON events (user_id, start_at, id);

CREATE INDEX IF NOT EXISTS events_user_ical_uid_idx ON events (user_id, ical_uid);

CREATE INDEX IF NOT EXISTS events_search_vector_idx ON events USING gin (search_vector);
