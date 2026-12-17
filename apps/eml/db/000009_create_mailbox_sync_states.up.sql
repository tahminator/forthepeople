CREATE TABLE IF NOT EXISTS mailbox_sync_states (
    mailbox_id         uuid        PRIMARY KEY REFERENCES mailboxes (id) ON DELETE CASCADE,
    history_id         text,
    window_started_at  timestamptz,
    synced_at          timestamptz
);
