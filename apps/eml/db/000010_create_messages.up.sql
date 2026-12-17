CREATE TABLE IF NOT EXISTS messages (
    id                 uuid        PRIMARY KEY DEFAULT uuidv7(),
    user_id            uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    mailbox_id         uuid        NOT NULL REFERENCES mailboxes (id) ON DELETE CASCADE,
    thread_id          uuid        NOT NULL REFERENCES threads (id) ON DELETE CASCADE,
    external_id        text        NOT NULL,
    message_id_header  text,
    in_reply_to        text,
    "references"       text[]      NOT NULL DEFAULT '{}',
    from_name          text,
    from_email         text        NOT NULL DEFAULT '',
    "to"               jsonb       NOT NULL DEFAULT '[]',
    cc                 jsonb       NOT NULL DEFAULT '[]',
    reply_to           jsonb       NOT NULL DEFAULT '[]',
    subject            text        NOT NULL DEFAULT '',
    snippet            text        NOT NULL DEFAULT '',
    sent_at            timestamptz,
    received_at        timestamptz NOT NULL,
    is_read            boolean     NOT NULL DEFAULT false,
    is_starred         boolean     NOT NULL DEFAULT false,
    has_attachments    boolean     NOT NULL DEFAULT false,
    size_bytes         bigint      NOT NULL DEFAULT 0,
    search_vector      tsvector    GENERATED ALWAYS AS (
        setweight(to_tsvector('simple', subject), 'A')
        || setweight(to_tsvector('simple', coalesce(from_name, '') || ' ' || from_email), 'A')
        || setweight(jsonb_to_tsvector('simple', "to" || cc, '["string"]'), 'B')
        || setweight(to_tsvector('simple', snippet), 'C')
    ) STORED,
    created_at         timestamptz NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX IF NOT EXISTS messages_mailbox_external_id_idx ON messages (mailbox_id, external_id);

CREATE INDEX IF NOT EXISTS messages_user_received_idx ON messages (user_id, received_at DESC, id DESC);

CREATE INDEX IF NOT EXISTS messages_thread_id_idx ON messages (thread_id);

CREATE INDEX IF NOT EXISTS messages_search_vector_idx ON messages USING gin (search_vector);
