CREATE TABLE IF NOT EXISTS users (
    id                 uuid        PRIMARY KEY DEFAULT uuidv7(),
    email              text        NOT NULL,
    google_sub         text        UNIQUE,
    name               text,
    is_admin           boolean     NOT NULL DEFAULT false,
    terms_accepted_at  timestamptz,
    push_previews      boolean     NOT NULL DEFAULT true,
    reminder_minutes   integer     DEFAULT 10,
    created_at         timestamptz NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX IF NOT EXISTS users_email_lower_idx ON users (lower(email));
