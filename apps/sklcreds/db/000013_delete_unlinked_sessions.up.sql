-- data-change: sessions from before single sign-on are not linked to an auth session, so signing out everywhere and account deletion cannot reach them; people sign in once more
DELETE FROM sessions
WHERE auth_session_id IS NULL;
