CREATE TABLE IF NOT EXISTS event_drafts (
    id                           uuid        PRIMARY KEY DEFAULT uuidv7(),
    user_id                      uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    calendar_id                  uuid        REFERENCES calendars (id) ON DELETE SET NULL,
    event_id                     uuid        REFERENCES events (id) ON DELETE SET NULL,
    mode                         text        NOT NULL DEFAULT 'new',
    scope                        text        NOT NULL DEFAULT 'instance',
    summary                      text        NOT NULL DEFAULT '',
    description                  text        NOT NULL DEFAULT '',
    location                     text        NOT NULL DEFAULT '',
    start_at                     timestamptz NOT NULL,
    end_at                       timestamptz NOT NULL,
    all_day                      boolean     NOT NULL DEFAULT false,
    time_zone                    text        NOT NULL DEFAULT 'UTC',
    recurrence_rule              text        NOT NULL DEFAULT '',
    attendees                    jsonb       NOT NULL DEFAULT '[]',
    guests_can_see_other_guests  boolean     NOT NULL DEFAULT true,
    add_conference               boolean     NOT NULL DEFAULT false,
    send_updates                 boolean     NOT NULL DEFAULT true,
    version                      integer     NOT NULL DEFAULT 1,
    created_at                   timestamptz NOT NULL DEFAULT now(),
    updated_at                   timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS event_drafts_user_updated_idx ON event_drafts (user_id, updated_at DESC, id DESC);
