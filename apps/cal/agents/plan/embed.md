# cal — eml embed plan

eml draws a calendar invite card from the `.ics` part of a message. When the user connects eml to cal, eml instead shows a live widget served by cal: the same card, drawn by cal from the event in Google Calendar as it is now (moved, cancelled, who answered), with RSVP buttons. If cal cannot show the event, eml keeps its own card. Depends on [sync.md](sync.md), [events.md](events.md) and [mcp.md](mcp.md).

```mermaid
sequenceDiagram
  participant B as eml PWA
  participant E as eml server
  participant C as cal server
  participant F as cal embed frame
  B->>E: POST /api/cal/embeds {icalUid, start, mailboxId}
  E->>C: POST /api/embeds (Bearer cal:embed token) {icalUid, start, accountEmail, origin}
  C-->>E: 201 {url, expiresAt} or 404
  E-->>B: {url, expiresAt} or 404
  B->>F: iframe src=url (token in #fragment)
  F->>C: GET /api/embed/event (Bearer embed token)
  C-->>F: live event
  F-->>B: postMessage resize / status
```

## 1. Decisions

| Topic               | Decision                                                                                                                                                                                                                         | Why                                                                                                       |
| ------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------- |
| Connecting          | OAuth 2.1 against cal's authorization server ([mcp.md](mcp.md)) with scope `cal:embed` and resource `<CAL>/api/embeds`. eml registers itself with dynamic client registration at connect time (public client, PKCE, `token_endpoint_auth_method: none`) and stores the client ID with the connection | Reuses cal's audited OAuth server; works on localhost, where client ID metadata documents cannot be fetched |
| Authenticating the frame | A short-lived embed token in the frame URL's fragment, not cookies                                                                                                                                                         | An installed eml PWA has its own cookie jar on iOS, so cal's session cookie is never there; fragments are not sent to servers or in `Referer` |
| Embed token         | `v1.<payload>.<mac>`: base64url JSON `{ "u": userId, "e": eventId, "o": parentOrigin, "x": expiryUnix }` and base64url HMAC-SHA256 over `v1.<payload>` with a key derived from `SECRET_KEY` (`HMAC-SHA256(SECRET_KEY, "cal embed token v1")`). Stateless; lifetime `EMBED_TOKEN_TTL` (1h) | One event, one origin, short-lived; nothing to store or clean up                                         |
| Which events        | Every invite eml parses, not only Google-made ones. cal looks the `UID` up as an iCalUID among the user's stored events, preferring the account whose address received the mail, then live with `Provider.FindByICalUID` on that account's primary calendar. Nothing found is a 404 and eml keeps its own card. A recurring series has many instances with one iCalUID: cal picks the instance whose start equals the invite's `start`, else the next upcoming instance, else the latest one | Outlook invites sent to a Google account land in Google Calendar too                                     |
| Live                | The frame reads the event live from Google (`Provider.Event`) on load and every 30 seconds while visible, upserting what it reads; when Google fails it shows the stored copy                                                    | The point of the widget                                                                                   |
| RSVP                | The frame shows **Going / Maybe / No** when the user is a guest, through `EventService.Respond` (counted in `event_write`)                                                                                                       | Answering from the mail is the common action                                                             |
| Framing             | `/embed/event` answers `Content-Security-Policy: frame-ancestors <EMBED_ALLOWED_ORIGINS>` and `Cache-Control: no-store`. Every other cal HTML response answers `frame-ancestors 'none'` and `X-Frame-Options: DENY`. The token's origin must be one of `EMBED_ALLOWED_ORIGINS` | Only eml can frame cal, and only the embed page                                                          |
| Sizing and status   | The frame posts `{ source: "cal-embed", type: "resize", height }` on every size change (`ResizeObserver`) and `{ source: "cal-embed", type: "status", status }` with `ready`, `not_found`, `expired` or `error`, with `targetOrigin` set to the token's origin. eml accepts messages only from the cal origin and its own frame's `contentWindow` | No scrollbars; eml decides when to swap cards                                                            |
| Theme and text size | The frame follows `prefers-color-scheme` and accepts `?theme=light|dark` and `?scale=<number>` so eml can pass its theme and text-size scale                                                                                       | The card looks native inside eml                                                                          |

## 2. cal

### 2.1 Configuration

`EMBED_ALLOWED_ORIGINS` (comma-separated origins, for example `https://eml.tahmid.io`; empty disables the embed endpoints, which then answer 404) and `EMBED_TOKEN_TTL` (default `1h`).

### 2.2 API

| Method and path                  | Auth                                   | Purpose                                                                                                                                       |
| -------------------------------- | -------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------- |
| `POST /api/embeds`               | OAuth bearer token with `cal:embed` for resource `<PUBLIC_URL>/api/embeds` | `{ icalUid, accountEmail?, start?, origin }` → `201 { url, expiresAt }`; `404` when the event is not found; `422` when `origin` is not allowed |
| `GET /api/embed/event`           | `Authorization: Bearer <embed token>`  | `{ event, calendar: { name, color }, accountEmail, canRespond, appUrl, parentOrigin }`; `401` with `{ status: "expired" }` when expired      |
| `POST /api/embed/event/rsvp`     | `Authorization: Bearer <embed token>`  | `{ status }` → same shape                                                                                                                     |
| `GET /embed/event`               | none                                   | The embed page (`embed.html`)                                                                                                                 |

`url` is `<PUBLIC_URL>/embed/event#token=<token>`. `appUrl` is `<PUBLIC_URL>/events/<eventId>`. The embed endpoints sit outside the cookie-authenticated `/api` group, use their own middleware, are rate-limited by `RateLimitScope` `embed` (120 per minute per user), and are counted under a new route group `embed`. `RequireTerms` applies to the token's user: a user who has not accepted the terms gets 403.

`EmbedService` (`internal/service/embed.go`): `Mint(user, icalUid, accountEmail, origin)`, `Verify(token) (EmbedClaims, error)`, `Event(claims)`, `Respond(claims, status)`. Token comparison uses `hmac.Equal`.

### 2.3 Frontend

The embed is a second Vite entry, `js/embed.html` with `src/embed.tsx`, so the frame does not load the app shell, the router, the install gate or the service worker registration. It renders `EventCard` ([views.md](views.md) §4) with the RSVP control in its actions slot and an **Open in cal** link (`target="_blank"`) to `appUrl`, inside a transparent page with no margins. It reads the token from `location.hash`, removes the fragment with `history.replaceState`, keeps the token in memory, refetches every 30 seconds while visible, and posts its status and size to the parent. An expired token posts `expired`. In development, Vite serves `embed.html` for `/embed/event`; the PWA navigation fallback denylist includes `/embed/`.

## 3. eml

eml's side ships in the eml repository as its own plan (`agents/plan/cal.md`), DB-only PR first.

### 3.1 Data and configuration

`CAL_URL` (for example `https://cal.tahmid.io`; empty hides the feature). One table:

```sql
CREATE TABLE IF NOT EXISTS cal_connections (
    user_id                   uuid        PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
    client_id                 text        NOT NULL,
    refresh_token_ciphertext  text        NOT NULL,
    access_token_ciphertext   text,
    access_token_expires_at   timestamptz,
    scope                     text        NOT NULL,
    created_at                timestamptz NOT NULL DEFAULT now(),
    updated_at                timestamptz NOT NULL DEFAULT now()
);
```

Tokens are sealed with eml's `encryption.Cipher`, bound to `cal_connections/<user_id>/<column>`, and travel as `secret.String`.

### 3.2 Flow and API

| Method and path                 | Purpose                                                                                                                                         |
| ------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------- |
| `GET /cal/connect/start`        | Plain mux route behind the session: registers a client at `<CAL_URL>/oauth/register` (`client_name` "eml", `redirect_uris` `[<PUBLIC_URL>/cal/connect/callback]`), sets `eml_cal_oauth` (state, verifier, client ID; `SameSite=Lax`, path `/cal/connect/`) and redirects to `<CAL_URL>/oauth/authorize` with `scope=cal:embed` and `resource=<CAL_URL>/api/embeds` |
| `GET /cal/connect/callback`     | Reads no session; answers a page that navigates to `/cal/connect/finish` with `code`, `state` and `error`, as eml's Google mailbox callback does |
| `GET /cal/connect/finish`       | Exchanges the code at `<CAL_URL>/oauth/token`, stores the connection, redirects to `/settings/cal?connected=1` or `/settings/cal?error=<reason>` |
| `GET /api/cal`                  | `{ available, connected, calUrl, connectedAt }`                                                                                                |
| `DELETE /api/cal`               | Revokes at `<CAL_URL>/oauth/revoke` (failure logged and ignored) and deletes the connection                                                    |
| `POST /api/cal/embeds`          | `{ icalUid, start, mailboxId }` → `{ url, expiresAt }`. Checks the mailbox is the user's, refreshes the access token when it expires within a minute (rotating the stored refresh token), and calls cal's `POST /api/embeds` with the mailbox address and eml's origin. `404` when not connected or cal answers 404; `409` when cal rejects the refresh token, which also deletes the connection |

`CalService` talks to cal through a small `CalClient` interface (register, authorize URL, exchange, refresh, revoke, mint) implemented over `net/http` with a 10 s timeout, so the service is unit-tested with a fake. Account deletion deletes the connection by cascade after a best-effort revoke.

### 3.3 Frontend

- Settings gains a **cal** row (shown when `available`) to `/settings/cal`: connected state, **Connect to cal** (navigates to `/cal/connect/start`) or **Disconnect** with an `AlertDialog`.
- In the thread view, `message-body.tsx` renders `CalEventEmbed` instead of `CalendarEventCard` when the body has a `calendarEvent` and cal is connected. It mints the URL with a React Query query keyed by `icalUid` and `mailboxId` (stale just before `expiresAt`), renders eml's own card while the frame loads, and mounts the iframe (`sandbox="allow-scripts allow-same-origin allow-popups allow-popups-to-escape-sandbox"`, `title` the event title, height from `resize` messages, no border) hidden until it reports `ready`, then shows only the frame. `not_found`, `error`, a failed mint or no `ready` within 10 seconds keep eml's card; `expired` re-mints once. The `postMessage` subscription lives in a `lib/hooks` hook.

## 4. Tests

cal: token round trip, tampering, expiry, origin not allowed, resource and scope checks on `/api/embeds`, iCalUID lookup preferring the receiving account and falling back to live, live read falling back to stored, RSVP when not a guest, frame headers on `/embed/event` versus other pages. eml: connect start and finish with a fake `CalClient`, refresh rotation and expiry window, 404 and 409 mapping, tenancy on `mailboxId`.

## 5. Risks

- The frame is cross-origin content inside eml; it can only post size and status, eml checks the message origin and source, and the sandbox has no `allow-top-navigation`.
- An embed token in a leaked URL grants one event's view and RSVP for at most an hour.
