CREATE TABLE IF NOT EXISTS spotify_connections (
    user_id                   uuid        PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
    spotify_user_id           text        NOT NULL,
    display_name              text        NOT NULL,
    refresh_token_ciphertext  text        NOT NULL,
    created_at                timestamptz NOT NULL DEFAULT now(),
    updated_at                timestamptz NOT NULL DEFAULT now()
);
