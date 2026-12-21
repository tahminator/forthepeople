ALTER TABLE events
    DROP COLUMN IF EXISTS out_of_office_decline_message,
    DROP COLUMN IF EXISTS out_of_office_decline_mode;
