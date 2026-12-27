CREATE TABLE IF NOT EXISTS sso_authorizations (
    id              uuid        PRIMARY KEY DEFAULT uuidv7(),
    app             text        NOT NULL,
    request_hash    bytea       UNIQUE,
    code_hash       bytea       UNIQUE,
    user_id         uuid        REFERENCES users (id) ON DELETE CASCADE,
    session_id      uuid        REFERENCES sessions (id) ON DELETE CASCADE,
    state           text        NOT NULL,
    nonce           text        NOT NULL,
    code_challenge  text        NOT NULL,
    expires_at      timestamptz NOT NULL
);

CREATE INDEX IF NOT EXISTS sso_authorizations_expires_at_idx ON sso_authorizations (expires_at);
