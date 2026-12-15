CREATE TABLE IF NOT EXISTS folders (
    id              uuid PRIMARY KEY DEFAULT uuidv7(),
    user_id         uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    mailbox_id      uuid NOT NULL REFERENCES mailboxes (id) ON DELETE CASCADE,
    external_id     text NOT NULL,
    name            text NOT NULL,
    role            text NOT NULL,
    uid_validity    text,
    last_uid        text,
    highest_modseq  text
);

CREATE UNIQUE INDEX IF NOT EXISTS folders_mailbox_external_id_idx ON folders (mailbox_id, external_id);

CREATE INDEX IF NOT EXISTS folders_user_role_idx ON folders (user_id, role);
