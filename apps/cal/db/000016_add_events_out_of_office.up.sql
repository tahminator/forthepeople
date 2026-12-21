ALTER TABLE events
    ADD COLUMN IF NOT EXISTS out_of_office_decline_mode     text NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS out_of_office_decline_message  text NOT NULL DEFAULT '';
