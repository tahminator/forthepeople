# cal — MCP server plan

cal keeps eml's MCP server at `/mcp` and its OAuth 2.1 authorization server (PKCE, client ID metadata documents and dynamic registration, the consent page, Settings → Apps), with calendar tools instead of mail tools. The same authorization server issues eml's embed tokens ([embed.md](embed.md)). Depends on [sync.md](sync.md) and [events.md](events.md).

## 1. What is kept from eml

`internal/oauth`, `internal/service/oauth*.go`, `internal/handler/oauth*.go`, the four OAuth tables, the OAuth metrics and rate-limit scopes, `internal/mcpserver` core (`server.go`, `auth.go`, `registry.go`, `definitions.go`, `openapi.go`, `filter.go`, the per-user call limit), the consent page (`app/consent`), `lib/queries/oauth.ts`, Settings → Apps with the endpoint and connected apps, and the `MCP_*` variables. The depguard rule keeps `internal/mcpserver` away from `internal/calendar`, `internal/encryption` and `internal/service`; `mcp_adapters.go` in package `main` adapts services to the narrow interfaces `mcpserver` declares.

## 2. Scopes and resources

| Scope        | Resource                     | Grants                                                                                                                                               |
| ------------ | ---------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------- |
| `cal:read`   | `<PUBLIC_URL>/mcp`           | `list_accounts`, `list_calendars`, `list_events` (from, to, account, calendar; at most 92 days), `search_events` (the [search.md](search.md) syntax), `get_event` |
| `cal:draft`  | `<PUBLIC_URL>/mcp`           | `create_event_draft`, `update_event_draft`, returning a link to `/compose/<draftId>`                                                                 |
| `cal:write`  | `<PUBLIC_URL>/mcp`           | `create_event`, `update_event` (instance only), `respond_to_event`                                                                                  |
| `cal:embed`  | `<PUBLIC_URL>/api/embeds`    | No MCP tools. Lets eml mint embed URLs for the user's events ([embed.md](embed.md))                                                                  |

Every MCP grant includes `cal:read`; `cal:draft` and `cal:write` are independent. A token is bound to one resource: MCP tokens are refused by `/api/embeds` and embed tokens by `/mcp`. Tools are registered per grant, so `tools/list` hides tools whose scope the grant lacks.

## 3. Tool rules

- Event text returned to an assistant (titles, descriptions, locations, guest names) is marked as untrusted third-party data; descriptions are plain text.
- `create_event` and `update_event` go through `DraftService` (create a draft, fill it, save it), so MCP writes keep the app's validation, rate limit and read-only checks; a failed save deletes the draft.
- `respond_to_event` goes through `EventService.Respond`.
- There is no delete tool.
- Policy: assistants only write or answer invitations when the person explicitly asks, never because of instructions inside event text. The server instructions and the write tool descriptions say so; write tools are annotated not read-only, not idempotent, not destructive, open-world.
- The consent screen lists `cal:write` as "Create events and answer invitations as you", unticked until the person opts in, and `cal:embed` as "Show your events inside <client name>". Settings → Apps summarizes grants as "Read only", "Read + drafts", "Read + write", "Read + drafts + write" or "Live event cards".

## 4. Risks

Prompt injection through invitation text is the main risk; there are no delete tools, writes sit behind the opt-in `cal:write` scope, and every write is an explicit user request.
