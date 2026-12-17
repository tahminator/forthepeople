ALTER TABLE users
    ADD COLUMN IF NOT EXISTS leave_minutes  integer DEFAULT 10,
    ADD COLUMN IF NOT EXISTS travel_mode    text    NOT NULL DEFAULT 'subway',
    ADD COLUMN IF NOT EXISTS home_address   text    NOT NULL DEFAULT '';
