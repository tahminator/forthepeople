ALTER TABLE oauth_grants
    ADD CONSTRAINT oauth_grants_user_id_client_id_key UNIQUE (user_id, client_id);
