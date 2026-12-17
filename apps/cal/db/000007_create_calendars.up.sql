CREATE TABLE IF NOT EXISTS calendars (
    id                 uuid        PRIMARY KEY DEFAULT uuidv7(),
    user_id            uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    account_id         uuid        NOT NULL REFERENCES accounts (id) ON DELETE CASCADE,
    external_id        text        NOT NULL,
    name               text        NOT NULL,
    description        text,
    time_zone          text        NOT NULL DEFAULT 'UTC',
    color              text        NOT NULL,
    access_role        text        NOT NULL,
    is_primary         boolean     NOT NULL DEFAULT false,
    visible            boolean     NOT NULL DEFAULT true,
    position           integer     NOT NULL DEFAULT 0,
    sync_token         text,
    window_start       timestamptz,
    window_end         timestamptz,
    synced_at          timestamptz,
    created_at         timestamptz NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX IF NOT EXISTS calendars_account_external_id_idx ON calendars (account_id, external_id);

CREATE INDEX IF NOT EXISTS calendars_user_id_idx ON calendars (user_id);
