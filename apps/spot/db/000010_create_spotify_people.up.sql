CREATE TABLE IF NOT EXISTS spotify_people (
    spotify_user_id  text        PRIMARY KEY,
    display_name     text        NOT NULL,
    user_id          uuid        REFERENCES users (id) ON DELETE CASCADE,
    web_seen_at      timestamptz,
    mac_seen_at      timestamptz,
    created_at       timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS spotify_people_user_id_idx ON spotify_people (user_id);
