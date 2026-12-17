ALTER TABLE users
    ADD COLUMN IF NOT EXISTS default_mailbox_id uuid REFERENCES mailboxes (id) ON DELETE SET NULL;
