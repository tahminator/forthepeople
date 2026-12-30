\set ON_ERROR_STOP on

INSERT INTO users (email, name)
VALUES (:'email', 'Local User')
ON CONFLICT (lower(email)) DO NOTHING;
