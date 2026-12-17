ALTER TABLE users DROP COLUMN IF EXISTS push_previews;

ALTER TABLE mailboxes DROP COLUMN IF EXISTS notified_through;

ALTER TABLE mailboxes DROP COLUMN IF EXISTS notify;
