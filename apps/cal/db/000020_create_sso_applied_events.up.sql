CREATE TABLE IF NOT EXISTS sso_applied_events (
    id         uuid        PRIMARY KEY,
    applied_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS sso_applied_events_applied_at_idx ON sso_applied_events (applied_at);
