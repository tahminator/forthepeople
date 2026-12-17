CREATE TABLE IF NOT EXISTS mailboxes (
    id                        uuid        PRIMARY KEY DEFAULT uuidv7(),
    user_id                   uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    kind                      text        NOT NULL,
    email                     text        NOT NULL,
    display_name              text,
    sender_name               text,
    color                     text        NOT NULL,
    position                  integer     NOT NULL DEFAULT 0,
    status                    text        NOT NULL DEFAULT 'active',
    google_sub                text,
    google_hosted_domain      text,
    refresh_token_ciphertext  text,
    imap_host                 text,
    imap_port                 integer,
    imap_security             text,
    smtp_host                 text,
    smtp_port                 integer,
    smtp_security             text,
    username                  text,
    password_ciphertext       text,
    last_synced_at            timestamptz,
    last_error                text,
    created_at                timestamptz NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX IF NOT EXISTS mailboxes_user_email_idx ON mailboxes (user_id, lower(email));
