CREATE TABLE IF NOT EXISTS draft_attachments (
    id                    uuid        PRIMARY KEY DEFAULT uuidv7(),
    draft_id              uuid        NOT NULL REFERENCES drafts (id) ON DELETE CASCADE,
    filename              text        NOT NULL,
    mime_type             text        NOT NULL,
    size_bytes            bigint      NOT NULL,
    content               bytea,
    source_attachment_id  uuid        REFERENCES attachments (id) ON DELETE SET NULL,
    created_at            timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS draft_attachments_draft_id_idx ON draft_attachments (draft_id);
