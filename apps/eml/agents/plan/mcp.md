# eml — MCP server plan

Bring back fin's MCP server at `/mcp` and its OAuth 2.1 authorization server, so AI assistants can read a user's mail and prepare drafts with the user's permission. This is the last milestone (M7 in [init.md](init.md) §5) and depends on [reading.md](reading.md) and [compose.md](compose.md).

## 1. What to port from fin

Copy from fin at `6ba039a`, renaming `fin` to `eml`, with no change in behavior:

- `internal/oauth` (PKCE, redirect URI rules, client ID metadata documents with the public-address-only fetcher, scopes), `internal/service/oauth*.go`, `internal/handler/oauth*.go`, the OAuth migrations (`oauth_clients`, `oauth_grants`, `oauth_authorizations`, `oauth_tokens`) as new eml migrations, and the OAuth metrics and rate-limit scopes.
- `internal/mcpserver` core: `server.go`, `auth.go`, `registry.go`, `definitions.go`, `openapi.go`, `filter.go`, with fin's per-user call limit.
- The frontend consent page (`app/consent`), `lib/queries/oauth.ts`, and the Settings → **MCP** page with the endpoint and connected apps. `/consent` becomes addressable again, and `queryClient`'s 401 handler skips it, as in fin. The login `consent` parameter is already in `AuthHandler` ([init.md](init.md) §1.3).
- `MCP_ENABLED`, `MCP_ACCESS_TOKEN_TTL`, `MCP_REFRESH_TOKEN_TTL`, `MCP_GRANT_MAX_AGE`, `MCP_ALLOWED_ORIGINS`.
- The `.golangci.yml` depguard rule is already in place: `internal/mcpserver` may not import `internal/mail`, `internal/encryption` or `internal/service`.

## 2. Scopes and tools

| Scope        | Tools                                                                                                                                                                    |
| ------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `eml:read`   | `list_mailboxes`, `search_messages` (mailbox, role, sender, subject text, date range, unread), `get_thread` (headers and plain-text bodies, attachments listed not fetched), `unread_counts` |
| `eml:draft`  | `create_draft`, `update_draft` (To, Cc, Bcc, subject, plain text), returning a link to the draft in eml                                                                   |

There is no send tool. An assistant can only leave a draft for the user to review and send in eml. Bodies returned to an assistant are plain text only, and every tool result marks message content as untrusted data from third parties.

## 3. Risks

- Prompt injection through email content is the main risk: the server never acts on content, offers no send or delete tools, and the consent screen says assistants will read mail written by other people.
