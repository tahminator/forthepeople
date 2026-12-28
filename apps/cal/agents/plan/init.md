# cal — Init plan

cal is a self-hosted, installable mobile-first PWA calendar client for a small allow-list of users. You sign in to cal with Google, then add any number of Google accounts (personal Gmail or Google Workspace). You see one account's calendars or **All calendars** at once in a schedule, day, week or month view, open events in a rich event card, create and edit events with guests, optional guests and a hidden guest list, keep drafts of events you have not saved yet, and answer invitations. cal is also the live source for calendar invites shown inside [eml](https://github.com/tahminator/eml): eml can embed cal's event card instead of drawing its own ([embed.md](embed.md)).

cal is a prettier calendar skin on eml's engine. It was started from a copy of eml at `e33ab2b` ("Point Helium users to its push settings instead of saying it cannot receive push (#25)"). This file records what came over from eml, what was repurposed on the way, what was removed, and what is new. The feature plans that follow it are written for cal; where they reuse an eml mechanism they say so and name the eml file.

> **Monorepo.** cal now lives in `apps/cal` of the forthepeople monorepo with eml and fin, and much of what this file says was copied from eml is now shared code instead of a copy. Read the repository structure below with these moves:
>
> - Go module `github.com/tahminator/forthepeople`. Sign-in, sessions, users and admin, the OAuth server and MCP plumbing (`mcpkit`), push, rate limits, encryption, secrets, identity, paging, SPA serving and metrics plumbing live in the root `internal/`; `cmd/seed`, `tools/` (nocomments, secretguard, bccguard) and `.golangci.yml` live at the repository root. cal's embed OAuth resource is declared in `apps/cal/internal/server/oauth.go`. Layout and the shared/app split: [AGENTS.md](../../../../AGENTS.md).
> - The app frame, shared components and skeletons, and the theme (`packages/ui/src/theme.css`, imported by cal's `index.css`) come from `packages/ui`; the API client, settings, account, admin, MCP apps, consent, terms and install pages, the offline query cache and the service worker factory from `packages/platform`; the `ftp` oxlint plugin, tsconfig, oxfmt and Vite config from `packages/config`. Conventions: [STYLEGUIDE.md](../../../../STYLEGUIDE.md).
> - Commands run from the repository root: `just cal <recipe>`, `just lint cal`, `just test cal`. CI/CD is the shared pipeline in the root `.github/` ([ci-cd.md](ci-cd.md)); the `/try` state lives in the PR comment keyed `cal-production-try`, and `/try` and `/revert` take `app=cal`.
> - The toolbar pill uses the 44px `icon-lg` buttons with 20px icons that eml and fin use, and the reconnect banner is the shared linked card.

## 1. Kept from eml

Kept means the code or config was copied and works the same way, with `eml` renamed to `cal` where it names the app.

### 1.1 Repository, tooling and conventions

| Area                 | What was kept                                                                                                                                                                       |
| -------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Layout               | Go backend at the root, `js/` PWA, `db/` migrations, `infra/` Dockerfile and compose file, `cmd/seed`, `tools/nocomments`, `tools/secretguard`, `agents/plan/` plans               |
| Go toolchain         | Go 1.27, huma with `humago`, `net/http` ServeMux, `log/slog`, pgx, handwritten `config.NewFromEnv()`                                                                                |
| Go lint              | `.golangci.yml` (linters, gofumpt, goimports with local prefix `github.com/tahminator/cal`), the no-comments AST checker, the secret-handling checker                               |
| Frontend toolchain   | Vite, React 19, TypeScript 7 strict, React Router, Tailwind v4, shadcn, TanStack Query, `openapi-fetch`, `openapi-react-query`, generated `openapi-typescript` types                 |
| Frontend lint/format | oxlint (type-aware, deny warnings) and oxfmt, `.oxlintrc.json`, `.oxfmtrc.json`, `.pnpmfile.mjs`, and the custom plugin, renamed from `lint/eml-plugin.ts` to `lint/cal-plugin.ts` (`cal/*` rules) |
| Package management   | pnpm pinned through `packageManager` and `devEngines`, Node pinned through `devEngines.runtime`                                                                                    |
| Justfile             | Every recipe except the Bcc check in `lint-go`                                                                                                                                       |
| Conventions          | [STYLEGUIDE.md](../../STYLEGUIDE.md) and [AGENTS.md](../../AGENTS.md): no comments, natural blank lines, layering, one `useState`, effects only in `lib/hooks`, skeletons, DB-only PRs, PR screenshots |
| PR template, skills  | `.github/pull_request_template.md` and `.agents/skills/pr-slash-commands`, renamed                                                                                                  |

### 1.2 CI/CD

Kept whole: `ci.yaml`, `cd.yaml`, `slash.yaml`, `try-command.yml`, `revert-command.yml`, every composite action and every script under `.github/scripts`. The contract is [ci-cd.md](ci-cd.md). Renamed for cal:

- `src/lib/consts.ts`: `GITHUB_REPOSITORY`, `DOCKER_REPOSITORY` = `cal`, `KUSTOMIZATION_FILE_PATH` = `base/production/cal/kustomization.yaml`.
- `test/migrations` creates a `cal` database. The `/try` state lives in the PR comment keyed `cal-production-try`.
- Composite descriptions, the image upload comment, `package.json` description and the `pr-slash-commands` skill say cal.

The migration check keeps eml's bootstrap rule: it skips the DB-only rule when the base branch has no migrations yet, which is only true for the PR that bootstraps cal. Every later migration PR is DB-only.

Before CD can run, the prerequisites in [ci-cd.md](ci-cd.md) §12.8 must exist for cal: the repository secrets, the GitHub App installed on `tahminator/cal`, the Docker Hub repository `tahminator/cal`, and `base/production/cal/` in `k8s-personal`.

### 1.3 Backend

| Package                               | Kept as is, or what changed                                                                                                                                         |
| ------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `main.go`, `serve.go`, `openapi.go`   | `serve` and `openapi` commands. `serve.go` wires cal's services                                                                                                      |
| `internal/config`                     | Everything eml had except the mail sync window; adds the calendar window, reminders and embed settings (§6)                                                          |
| `internal/identity`                   | Google OIDC with PKCE for signing in to cal, unchanged                                                                                                               |
| Auth, sessions, allow-list, admin     | `AuthService`, `AuthHandler`, `cal_session`, `cal_oauth`, `RequireSession`, `RequireTerms`, `RequireAdmin`, the Admin page API                                      |
| Terms                                 | `TermsUpdatedAt`, `PUT /api/me/terms`. The text was rewritten for calendars                                                                                          |
| Account deletion                      | `DELETE /api/me` with the confirmation phrase and the last-admin rule; it revokes every Google account first                                                         |
| `internal/encryption`, `internal/secret` | AES-256-GCM `Cipher` with bound additional data and `secret.String`, now for Google refresh tokens only                                                          |
| `internal/push`, push service and API | Web Push with VAPID, device subscriptions, the test notification                                                                                                     |
| Rate limits                           | `rate_limits`, `RateLimiter`, `ThrottledError`. Scopes kept: `sync`, `push_test`, the OAuth and MCP scopes. New: `event_write`, `embed` ([events.md](events.md), [embed.md](embed.md)) |
| `internal/metrics`                    | `Recorder`, HTTP, route, DB, login, push, sync, OAuth and MCP series with the `cal_` prefix. Mail provider and send series became calendar provider and event write series |
| `internal/server`                     | API setup, routes, request observation, ops endpoints, SPA serving. Adds the embed page route with its own `frame-ancestors` ([embed.md](embed.md))                  |
| `internal/oauth`, OAuth service and handlers, `internal/mcpserver` core | Kept; the scopes and tools are calendar ones ([mcp.md](mcp.md)) and the authorization server also issues tokens for eml ([embed.md](embed.md)) |
| `cmd/seed`                            | `just cal seed` and `just cal seed-admin`                                                                                                                                    |

### 1.4 Frontend and design language

cal keeps eml's look and behavior so the two apps feel like siblings:

- `index.css`: the iOS system palette (light and dark), the `type-*` scale and `--type-scale`, `glass` and `toolbar-uniform` surfaces, link resets, and the chart colors, which are the account colors.
- Every shadcn component in `components/ui`, and the shared components: `page-header`, `detail-panel`, `list-section`, `empty-state`, `error-state`, `form-error`, `text-field`, `select-field`, `search-field`, `load-more-button`, `pull-indicator`, `skeletons`.
- The app frame: `root-layout`, `authenticated-layout`, `app-shell` (background outlet with overlay detail panels), `toolbar`, `tab-bar`, `update-prompt`, `theme-provider`, `text-size-provider`, `install-guide` with its iOS screenshots, `terms-acceptance`, `sign-out-button`, delete-account dialog.
- Pages: Login, Terms, Settings (Appearance, Text size, Notifications, Storage, Admin, Apps, Account) and Admin, and the OAuth consent page.
- Shared hooks: back labels, swipe-back, horizontal swipe, pull to refresh, scroll state, standalone detection, theme, text size, app update, app badge, push status and resync, copy, `use-now`, `use-once-when`, `use-on-visible`, `use-sync-on-open`, `use-debounced-*`, `use-keyboard-inset`, `use-lifecycle`.
- `lib/`: the API client, errors, query client, pagination, formatting, PWA platform, push and server-path helpers.
- PWA: `vite-plugin-pwa` with the `injectManifest` service worker, install gate, navigation fallback denylist, push and notification-click handlers.

## 2. Repurposed from eml

Each of these is eml code reshaped for calendars rather than rewritten. The plan in the right column owns the new behavior.

| eml                                                                                 | cal                                                                                                                              | Plan                                   |
| ----------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------- |
| Mailboxes (`google` and `imap`), `MailboxService`, Settings → Mailboxes              | Google accounts only, `AccountService`, Settings → Accounts. Same OAuth start, callback and finish dance, limit, colors, default, reconnect, remove | [accounts.md](accounts.md)             |
| `internal/mail` provider interface, `gmail.OAuth`, Google People contacts            | `internal/calendar` provider interface and `internal/calendar/google` over the Calendar API; `OAuth` and contacts moved there     | [accounts.md](accounts.md), [sync.md](sync.md) |
| `MailAccess` (decrypt and pick a provider)                                           | `CalendarAccess` (decrypt and build `calendar.Credentials`)                                                                     | [sync.md](sync.md)                     |
| Mail sync (`SyncService`, `SyncScheduler`, window, cooldown, history expiry fallback) | Calendar list and event sync with Google sync tokens, a rolling window, `ErrSyncExpired` fallback                               | [sync.md](sync.md)                     |
| ICS parser (`service/calendar.go`): RRULE to text, meeting URL extraction            | `internal/calendar/google` recurrence text and conference URL picking for Google events                                         | [sync.md](sync.md)                     |
| Inbox, mailbox switcher, **All inboxes**, thread rows, filter chips                  | Schedule, Day, Week and Month views, the account switcher with calendar toggles, **All calendars**                               | [views.md](views.md)                   |
| The calendar invite card (`calendar-event-card.tsx`, `-format.ts`, `-guests.tsx`)    | `components/event-card/`: the one way cal draws an event, in the event view, the switcher previews and the eml embed             | [views.md](views.md) §4                |
| Composer, drafts with versions and autosave, recipient chip field, From picker, Cc/Bcc toggle | Event editor, event drafts with the same versioning and autosave, the guest chip field, the calendar picker, **Optional guests** and **Hide guest list** | [events.md](events.md) |
| Contacts suggestions (`/api/contacts`)                                               | Guest suggestions from past attendees and Google People                                                                         | [events.md](events.md)                 |
| Mail search syntax                                                                    | Event search syntax                                                                                                             | [search.md](search.md)                 |
| New-mail push                                                                          | New-invitation push and event reminders                                                                                          | [notifications.md](notifications.md)   |
| Mail cache in IndexedDB                                                               | Event cache in IndexedDB (`cal-event-cache`)                                                                                    | [views.md](views.md) §6                |
| MCP mail tools and scopes                                                              | MCP calendar tools and scopes, plus the `cal:embed` scope for eml                                                               | [mcp.md](mcp.md)                       |
| Text size                                                                              | Unchanged except the storage key `cal-text-size`                                                                                | [text-size.md](text-size.md)           |

Other changes on the way:

- Every `eml` name became `cal`: Go module, npm package, PWA manifest (`cal`, "Calendar for the people"), HTML title, API title, cookies, Prometheus prefix, lint plugin, Docker image, compose database and user, binary name.
- Local development ports moved so eml and cal run side by side: Postgres `5434`, API `:8081`, Vite `5174`.
- New icon set in eml's style: the wordmark `cal.` in Inter Display ExtraBold on the same rounded square, black on white and white on black, regenerated with `@vite-pwa/assets-generator` (`minimal-2023`) plus full-bleed Apple touch icons.
- `.golangci.yml` depguard rules guard `internal/calendar` the way they guarded `internal/mail`. `tools/secretguard` allows `Reveal()` in `internal/calendar` instead of `internal/mail`.
- STYLEGUIDE.md swaps the mail rules (untrusted HTML bodies, Bcc, IMAP) for calendar rules (event time handling, untrusted event text, the embed boundary).

## 3. Removed

Removed outright because they only serve email: IMAP and SMTP (`internal/mail/imap`), settings discovery (`internal/mail/discover`), the MIME builder (`internal/mail/mime`), `tools/bccguard`, the HTML sanitizer (`internal/sanitize`, `bluemonday`), the image proxy and remote-image senders, attachments, attachment previews and uploads, threads, folders, messages, the message frame and its fit hook, signatures, the `contenteditable` editor and its toolbar, swipe-to-archive and trash confirmation, the email context menu, and eml's mail migrations.

All of eml's mail plans (`mailboxes.md`, `reading.md`, `compose.md`) were removed. Their cal replacements are listed in §4.

## 4. New

| Plan                                 | What it adds                                                                                                                                  |
| ------------------------------------ | --------------------------------------------------------------------------------------------------------------------------------------------- |
| [accounts.md](accounts.md)           | Adding, renaming, recoloring, reconnecting and removing Google accounts with Calendar scopes                                                 |
| [sync.md](sync.md)                   | Calendar list and event sync, the stored window, live reads outside it, calendar visibility                                                    |
| [views.md](views.md)                 | Schedule, Day, Week and Month views, the account switcher and **All calendars**, the event view and the shared event card                     |
| [events.md](events.md)               | Creating, editing and deleting events, guests, optional guests, hidden guest lists, Google Meet, repeats, RSVP, and event drafts                |
| [search.md](search.md)               | Event search                                                                                                                                  |
| [notifications.md](notifications.md) | Push for new invitations and event reminders                                                                                                  |
| [embed.md](embed.md)                 | The live event widget for eml: OAuth connection, embed tokens, the framed page, and eml's side                                               |
| [mcp.md](mcp.md)                     | MCP tools for reading calendars and preparing or saving events                                                                                |
| [ci-cd.md](ci-cd.md)                 | eml's CI/CD contract, renamed for cal                                                                                                         |

## 5. Milestones

Each milestone ships as a DB-only PR (when it has migrations) followed by an app PR, as AGENTS.md requires. The bootstrap PR is the exception the migration check allows: it brings all of §7's migrations with the app.

| #   | Milestone            | Done when                                                                                                                         |
| --- | -------------------- | --------------------------------------------------------------------------------------------------------------------------------- |
| M0  | Bootstrap            | cal builds, lints, tests and deploys with sign-in, terms, settings, admin, push and account deletion                              |
| M1  | Accounts             | A user adds, reconnects and removes Google accounts; tokens are encrypted; re-auth is detected                                    |
| M2  | Sync and views       | Calendars and events sync on open, on refresh and on a schedule; Schedule, Day, Week and Month views; **All calendars**; event view |
| M3  | Events               | Create, edit, delete and RSVP, with guests, optional guests, hidden guest list, Meet and repeats; drafts                          |
| M4  | Search               | Event search                                                                                                                      |
| M5  | Notifications        | Invitation push and reminders                                                                                                     |
| M6  | MCP                  | Calendar tools                                                                                                                    |
| M7  | eml embed            | eml connects to cal and shows cal's live card for invites                                                                        |

## 6. Configuration

[`.env.example`](../../.env.example) is the reference. Compared with eml:

| Variable                     | Default             | Change                                                                                                 |
| ---------------------------- | ------------------- | ------------------------------------------------------------------------------------------------------ |
| `SYNC_CRON`, `SYNC_COOLDOWN` | `*/5 * * * *`, `5s` | Kept                                                                                                   |
| `SYNC_WINDOW_DAYS`, `SYNC_WINDOW_MAX` | —          | Removed                                                                                                |
| `SYNC_PAST_DAYS`             | `90`                | New: how far back the stored window reaches ([sync.md](sync.md))                                       |
| `SYNC_FUTURE_DAYS`           | `365`               | New: how far ahead the stored window reaches                                                           |
| `REMINDER_CRON`              | `* * * * *`         | New: reminder sweep schedule, or `off` ([notifications.md](notifications.md))                          |
| `ROUTES_API_KEY`, `TRAVEL_CRON` | empty, `* * * * *` | New: Google Routes API key for leave alerts (empty turns them off) and the trip sweep schedule, or `off` ([travel.md](travel.md)) |
| `EMBED_ALLOWED_ORIGINS`      | empty               | New: comma-separated origins allowed to frame the embed, such as `https://eml.tahmid.io`; empty turns embedding off ([embed.md](embed.md)) |
| `EMBED_TOKEN_TTL`            | `1h`                | New: lifetime of an embed token                                                                        |
| `MCP_*`                      | as eml              | Kept                                                                                                   |

The Google OAuth client used for sign-in gains the Calendar API, the Calendar scopes on its consent screen, and the redirect URI `<PUBLIC_URL>/accounts/google/callback`.

## 7. Database

Fresh migrations, so production starts at version 13 with no history from eml. Columns eml added in later migrations are folded into the table that owns them.

| Migration                           | Table                                                                                                      |
| ----------------------------------- | ---------------------------------------------------------------------------------------------------------- |
| `000001_create_users`               | `users`, with `is_admin`, `terms_accepted_at`, `push_previews` and the new `reminder_minutes`               |
| `000002_create_sessions`            | `sessions`                                                                                                 |
| `000003_create_rate_limits`         | `rate_limits`                                                                                              |
| `000004_create_push_subscriptions`  | `push_subscriptions`                                                                                       |
| `000005_create_accounts`            | `accounts` ([accounts.md](accounts.md)), with eml's `notify` and `notified_through` folded in               |
| `000006_add_users_default_account`  | `users.default_account_id`                                                                                 |
| `000007_create_calendars`           | `calendars` ([sync.md](sync.md))                                                                           |
| `000008_create_events`              | `events` ([sync.md](sync.md), [search.md](search.md))                                                      |
| `000009_create_event_drafts`        | `event_drafts` ([events.md](events.md))                                                                    |
| `000010` … `000013`                 | `oauth_clients`, `oauth_grants`, `oauth_authorizations`, `oauth_tokens`, as in eml                          |

`db/seed/local.sql` adds a named local user.

## 8. Verification

Unit tests follow STYLEGUIDE.md. Flows that cross Google, eml and the browser are checked by hand before each milestone's app PR merges, and the PR lists what was checked:

- Sign in with an allow-listed Google account, accept the terms, sign out; a non-listed account is refused.
- Install the PWA on iOS and Android, accept an update prompt, enable push and send the test notification.
- Add a personal Gmail and a Workspace account, revoke cal in Google's third-party access page, and see the account ask to reconnect.
- Create an event with guests, optional guests and a hidden guest list from cal; check what each guest sees in Google Calendar.
- RSVP to an invitation in cal and in the eml embed; Google Calendar shows the answer.
- Connect eml to cal, open an invite in eml, change the event in Google Calendar, and see the embed update within a minute.

## 9. Risks

- **Google verification.** Calendar scopes are sensitive, not restricted, so verification is lighter than eml's Gmail scopes, but an unverified app is still limited to 100 users and shows the unverified-app screen. cal stays a private app for a small allow-list and is published **In production** without verification, or **Internal** when everyone is in one Workspace ([accounts.md](accounts.md) §7).
- **Time.** Time zones, all-day events and recurring instances are where calendars go wrong. Every time computation has a test, and the frontend never formats a time without an explicit zone decision ([views.md](views.md) §2).
- **Embedding.** A framed page is a clickjacking surface; only origins in `EMBED_ALLOWED_ORIGINS` may frame the embed page, every other cal page refuses framing, and embed tokens are bound to one event and one origin ([embed.md](embed.md)).

## Sign-in through auth

Since [agents/plan/auth.md](../../../../agents/plan/auth.md), cal no longer signs people in with Google or keeps its own allow-list. This changes the sign-in, allow-list and admin parts of this plan:

- `/auth/google/login` and `/auth/google/callback` keep their paths but go through auth (`identity.SSO`, `SSO_URL`; a public PKCE client, no client secret). The first sign-in creates the local `users` row; `is_admin` mirrors auth's admin flag for cal. Sessions, terms and the MCP OAuth server are unchanged.
- Admins give and remove access at auth's People page; Settings → People and access opens it through `/auth/admin`. The shared `/api/admin/users` endpoints are removed.
- `POST /auth/events` receives auth's back-channel events: `logout` ends the sessions started from that auth session, `access_updated` changes `is_admin`, and `access_removed` deletes the user and their data like the old admin **Remove**.
- Sign out also ends the auth session and signs the other apps out on that device. Delete account first gives up access to cal in auth (`POST /sso/leave`), then deletes the data; if auth can't be reached, nothing is deleted.
- `just cal seed` and `seed-admin` are gone; use `just auth seed <email> cal` and `just auth seed-admin <email>`. `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET` and `SECRET_KEY` are no longer read: auth hands cal its key and the Google client (for linking calendar accounts) at startup.
- MCP: auth is the only OAuth authorization server ([auth.md](../../../../agents/plan/auth.md) §2.6). cal serves `/mcp` and `/api/embeds` as protected resources whose metadata names `SSO_URL`, and checks auth's Ed25519-signed access tokens offline (`session.ResourceVerifier`: signature from auth's JWKS, `aud` = the resource, the person by email). Consent and connected apps are pages in auth (`/connect`, `/apps`); Settings → MCP opens them. cal no longer has `/oauth/*`, `/.well-known/oauth-authorization-server`, the consent page or `MCP_ACCESS_TOKEN_TTL`, `MCP_REFRESH_TOKEN_TTL` and `MCP_GRANT_MAX_AGE`.
