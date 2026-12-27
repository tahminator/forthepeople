\set ON_ERROR_STOP on

INSERT INTO users (email, name, is_admin)
VALUES (:'email', 'Local User', true)
ON CONFLICT (lower(email)) DO UPDATE
SET is_admin = true;

INSERT INTO app_access (user_id, app, is_admin)
SELECT
    u.id,
    a.app,
    true
FROM users AS u
CROSS JOIN (VALUES ('cal'), ('eml'), ('fin'), ('sklcreds')) AS a (app)
WHERE lower(u.email) = lower(:'email')
ON CONFLICT (user_id, app) DO UPDATE
SET is_admin = true;
