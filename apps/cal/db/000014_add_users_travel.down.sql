ALTER TABLE users
    DROP COLUMN IF EXISTS home_address,
    DROP COLUMN IF EXISTS travel_mode,
    DROP COLUMN IF EXISTS leave_minutes;
