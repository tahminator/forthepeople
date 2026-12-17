CREATE TABLE IF NOT EXISTS event_trips (
    event_id           uuid        PRIMARY KEY REFERENCES events (id) ON DELETE CASCADE,
    user_id            uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    travel_mode        text,
    travel_seconds     integer,
    routed_origin      text        NOT NULL DEFAULT '',
    routed_location    text        NOT NULL DEFAULT '',
    routed_start_at    timestamptz,
    routed_mode        text        NOT NULL DEFAULT '',
    routed_at          timestamptz,
    alerted_start_at   timestamptz,
    created_at         timestamptz NOT NULL DEFAULT now(),
    updated_at         timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS event_trips_user_idx ON event_trips (user_id);
