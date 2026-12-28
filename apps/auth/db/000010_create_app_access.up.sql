CREATE TABLE IF NOT EXISTS app_access (
    user_id     uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    app         text        NOT NULL,
    is_admin    boolean     NOT NULL DEFAULT false,
    created_at  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, app)
);

CREATE INDEX IF NOT EXISTS app_access_app_idx ON app_access (app);
