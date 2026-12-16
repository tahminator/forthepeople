CREATE TABLE IF NOT EXISTS accounts (
    id                        uuid        PRIMARY KEY DEFAULT uuidv7(),
    user_id                   uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    email                     text        NOT NULL,
    display_name              text,
    color                     text        NOT NULL,
    position                  integer     NOT NULL DEFAULT 0,
    status                    text        NOT NULL DEFAULT 'active',
    google_sub                text        NOT NULL,
    google_hosted_domain      text,
    refresh_token_ciphertext  text,
    notify                    boolean     NOT NULL DEFAULT true,
    notified_through          timestamptz,
    last_synced_at            timestamptz,
    last_error                text,
    created_at                timestamptz NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX IF NOT EXISTS accounts_user_email_idx ON accounts (user_id, lower(email));
