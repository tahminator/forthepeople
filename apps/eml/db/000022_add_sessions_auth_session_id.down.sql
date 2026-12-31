DROP INDEX IF EXISTS sessions_auth_session_id_idx;

ALTER TABLE sessions
    DROP COLUMN IF EXISTS auth_session_id;
