CREATE UNIQUE INDEX IF NOT EXISTS oauth_grants_user_id_client_id_resource_key ON oauth_grants (user_id, client_id, resource);
