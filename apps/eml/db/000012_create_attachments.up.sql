CREATE TABLE IF NOT EXISTS attachments (
    id           uuid    PRIMARY KEY DEFAULT uuidv7(),
    message_id   uuid    NOT NULL REFERENCES messages (id) ON DELETE CASCADE,
    external_id  text    NOT NULL,
    filename     text    NOT NULL DEFAULT '',
    mime_type    text    NOT NULL DEFAULT 'application/octet-stream',
    size_bytes   bigint  NOT NULL DEFAULT 0,
    content_id   text,
    is_inline    boolean NOT NULL DEFAULT false
);

CREATE UNIQUE INDEX IF NOT EXISTS attachments_message_external_id_idx ON attachments (message_id, external_id);
