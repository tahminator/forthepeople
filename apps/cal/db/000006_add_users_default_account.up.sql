ALTER TABLE users
    ADD COLUMN IF NOT EXISTS default_account_id uuid REFERENCES accounts (id) ON DELETE SET NULL;
