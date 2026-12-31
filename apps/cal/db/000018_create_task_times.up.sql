CREATE TABLE IF NOT EXISTS task_times (
    account_id         uuid        NOT NULL REFERENCES accounts (id) ON DELETE CASCADE,
    task_external_id   text        NOT NULL,
    start_minute       smallint    NOT NULL CHECK (start_minute BETWEEN 0 AND 1439),
    created_at         timestamptz NOT NULL DEFAULT now(),
    updated_at         timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (account_id, task_external_id)
);
