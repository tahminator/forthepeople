CREATE TABLE IF NOT EXISTS credentials (
    user_id                 uuid        PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
    email                   text        NOT NULL,
    password_ciphertext     text        NOT NULL,
    totp_secret_ciphertext  text        NOT NULL,
    totp_algorithm          text        NOT NULL,
    totp_digits             integer     NOT NULL,
    totp_period_seconds     integer     NOT NULL,
    created_at              timestamptz NOT NULL DEFAULT now(),
    updated_at              timestamptz NOT NULL DEFAULT now()
);
