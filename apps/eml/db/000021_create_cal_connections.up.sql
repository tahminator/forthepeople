CREATE TABLE IF NOT EXISTS cal_connections (
    user_id                   uuid        PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
    client_id                 text        NOT NULL,
    refresh_token_ciphertext  text        NOT NULL,
    access_token_ciphertext   text,
    access_token_expires_at   timestamptz,
    scope                     text        NOT NULL,
    created_at                timestamptz NOT NULL DEFAULT now(),
    updated_at                timestamptz NOT NULL DEFAULT now()
);
