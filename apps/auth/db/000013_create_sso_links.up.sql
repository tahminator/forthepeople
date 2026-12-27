CREATE TABLE IF NOT EXISTS sso_links (
    id          uuid        PRIMARY KEY DEFAULT uuidv7(),
    app         text        NOT NULL,
    session_id  uuid        NOT NULL REFERENCES sessions (id) ON DELETE CASCADE,
    user_id     uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    proof_hash  bytea       NOT NULL UNIQUE,
    created_at  timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS sso_links_session_id_idx ON sso_links (session_id);
