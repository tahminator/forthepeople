ALTER TABLE sessions
    ADD COLUMN IF NOT EXISTS auth_session_id uuid;

CREATE INDEX IF NOT EXISTS sessions_auth_session_id_idx ON sessions (auth_session_id);
