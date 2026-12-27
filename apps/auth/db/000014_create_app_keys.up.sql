CREATE TABLE IF NOT EXISTS app_keys (
    app                    text        PRIMARY KEY,
    secret_key_ciphertext  text        NOT NULL,
    created_at             timestamptz NOT NULL DEFAULT now()
);
