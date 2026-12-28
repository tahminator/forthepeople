-- data-change: auth is now the only MCP authorization server, so this app's OAuth clients, grants, authorizations and tokens (deleted with them) are no longer used; MCP clients approve again on auth
DELETE FROM oauth_clients;
