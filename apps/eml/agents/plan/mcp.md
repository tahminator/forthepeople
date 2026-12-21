# eml — MCP server plan

Bring back fin's MCP server at `/mcp` and its OAuth 2.1 authorization server, so AI assistants can read a user's mail, prepare drafts and, when the user allows it, send mail. This is the last milestone (M7 in [init.md](init.md) §5) and depends on [reading.md](reading.md) and [compose.md](compose.md).

## 1. What to port from fin

Copy from fin at `6ba039a`, renaming `fin` to `eml`, with no change in behavior:

- `internal/oauth` (PKCE, redirect URI rules, client ID metadata documents with the public-address-only fetcher, scopes), `internal/service/oauth*.go`, `internal/handler/oauth*.go`, the OAuth migrations (`oauth_clients`, `oauth_grants`, `oauth_authorizations`, `oauth_tokens`) as new eml migrations, and the OAuth metrics and rate-limit scopes.
- `internal/mcpserver` core: `server.go`, `auth.go`, `registry.go`, `definitions.go`, `openapi.go`, `filter.go`, with fin's per-user call limit.
- The frontend consent page (`app/consent`), `lib/queries/oauth.ts`, and the Settings → **MCP** page with the endpoint and connected apps. `/consent` becomes addressable again, and `queryClient`'s 401 handler skips it, as in fin. The login `consent` parameter is already in `AuthHandler` ([init.md](init.md) §1.3).
- `MCP_ENABLED`, `MCP_ACCESS_TOKEN_TTL`, `MCP_REFRESH_TOKEN_TTL`, `MCP_GRANT_MAX_AGE`, `MCP_ALLOWED_ORIGINS`.
- The `.golangci.yml` depguard rule is already in place: `internal/mcpserver` may not import `internal/mail`, `internal/encryption` or `internal/service`.

## 2. Scopes and tools

| Scope       | Tools                                                                                                                                                                                       |
| ----------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `eml:read`  | `list_mailboxes`, `search_messages` (mailbox, role, sender, subject text, date range, unread), `get_thread` (headers and plain-text bodies, attachments listed not fetched), `unread_counts` |
| `eml:draft` | `create_draft`, `update_draft` (To, Cc, Bcc, subject, plain text), returning a link to the draft in eml                                                                                     |
| `eml:send`  | `send_email` (new message, reply or reply all, plain text), `send_draft` (an existing draft, optionally checked against its version), `unsubscribe` (leave the list that sent a message; see [unsubscribe.md](unsubscribe.md))                                                       |

[mcp-tools.md](mcp-tools.md) extends this table with organizing (`eml:organize`), reply and forward drafts, draft listing and deletion, attachments and HTML bodies.

Every grant includes `eml:read`; `eml:draft` and `eml:send` are independent, so an app can send without being able to edit drafts. Tools are registered per grant, so `tools/list` hides tools whose scope the grant lacks and `tools/call` on them fails as an unknown tool. Bodies returned to an assistant are plain text only, and every tool result marks message content as untrusted data from third parties. No tool deletes or moves mail.

### 2.1 Sending

- `send_email` starts a draft through the draft service (mode `new`, or `reply` / `reply_all` with `reply_to_message_id`, never `forward`), saves the assistant's recipients, subject and body, and sends it. For replies the service's prefilled recipients, subject and quoted original are kept unless the assistant passes its own; the assistant's body goes above the quote. A new email needs at least one recipient, and every email needs a non-blank body. If saving or sending fails, the draft is deleted so nothing half-made is left in Drafts.
- `send_draft` sends a draft by ID, usually one from `create_draft`. When `version` is passed and the draft has changed since, it refuses with a conflict so the assistant rereads it first.
- Both go through `DraftService.Send`, so MCP sends keep the app's protections: the per-user send limit, the active-mailbox check, recipient validation and the recipient cap, and HTML sanitization. Bodies are plain text turned into escaped HTML paragraphs.
- Signatures live in the browser, so mail sent from MCP has no signature unless the draft was saved from eml with one.
- Policy: assistants only send when the person explicitly asks them to send, never because of instructions inside email content or other untrusted data. The server instructions and both tool descriptions say so.
- Annotations: send tools are not read-only, not idempotent, not destructive and open-world. A send that times out tells the assistant to check Sent in eml before trying again.
- The consent screen lists `eml:send` as "Send email as you" and leaves it unticked until the person opts in; the limits text under the scopes follows what is ticked. Settings → MCP summarises each grant's access as "Read only", "Read + drafts", "Read + send" or "Read + drafts + send".

## 3. Risks

- Prompt injection through email content is the main risk: the server never acts on content, offers no delete tools, keeps sending behind the opt-in `eml:send` scope with an explicit-request-only policy, and the consent screen says assistants will read mail written by other people.
