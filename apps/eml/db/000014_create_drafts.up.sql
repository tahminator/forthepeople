CREATE TABLE IF NOT EXISTS drafts (
    id                   uuid        PRIMARY KEY DEFAULT uuidv7(),
    user_id              uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    mailbox_id           uuid        NOT NULL REFERENCES mailboxes (id) ON DELETE CASCADE,
    thread_id            uuid        REFERENCES threads (id) ON DELETE SET NULL,
    reply_to_message_id  uuid        REFERENCES messages (id) ON DELETE SET NULL,
    mode                 text        NOT NULL DEFAULT 'new',
    "to"                 jsonb       NOT NULL DEFAULT '[]',
    cc                   jsonb       NOT NULL DEFAULT '[]',
    bcc                  jsonb       NOT NULL DEFAULT '[]',
    subject              text        NOT NULL DEFAULT '',
    body_html            text        NOT NULL DEFAULT '',
    body_text            text        NOT NULL DEFAULT '',
    in_reply_to          text,
    "references"         text[]      NOT NULL DEFAULT '{}',
    provider_draft_id    text,
    needs_sync           boolean     NOT NULL DEFAULT false,
    version              integer     NOT NULL DEFAULT 1,
    created_at           timestamptz NOT NULL DEFAULT now(),
    updated_at           timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS drafts_user_updated_idx ON drafts (user_id, updated_at DESC, id DESC);
