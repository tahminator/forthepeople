CREATE TABLE IF NOT EXISTS sso_events (
    id               uuid        PRIMARY KEY DEFAULT uuidv7(),
    app              text        NOT NULL,
    kind             text        NOT NULL,
    session_id       uuid,
    email            text,
    is_admin         boolean,
    attempts         integer     NOT NULL DEFAULT 0,
    next_attempt_at  timestamptz NOT NULL DEFAULT now(),
    created_at       timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS sso_events_next_attempt_at_idx ON sso_events (next_attempt_at);
