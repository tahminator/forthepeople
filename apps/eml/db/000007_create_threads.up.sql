CREATE TABLE IF NOT EXISTS threads (
    id            uuid        PRIMARY KEY DEFAULT uuidv7(),
    user_id       uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    mailbox_id    uuid        NOT NULL REFERENCES mailboxes (id) ON DELETE CASCADE,
    external_key  text        NOT NULL,
    created_at    timestamptz NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX IF NOT EXISTS threads_mailbox_external_key_idx ON threads (mailbox_id, external_key);

CREATE INDEX IF NOT EXISTS threads_user_id_idx ON threads (user_id);
