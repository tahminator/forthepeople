ALTER TABLE event_drafts
    DROP COLUMN IF EXISTS out_of_office_decline_message,
    DROP COLUMN IF EXISTS out_of_office_decline_mode,
    DROP COLUMN IF EXISTS event_type;
