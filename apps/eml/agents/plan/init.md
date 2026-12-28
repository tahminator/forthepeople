# eml — Init plan

eml is a self-hosted, installable mobile-first PWA email client for a small allow-list of users. You sign in to eml with Google, then add any number of mailboxes: Gmail and Google Workspace accounts through Google, and custom-domain mailboxes through IMAP and SMTP. You read and send mail from one mailbox at a time or from **All inboxes**, with drafts, Cc and Bcc.

eml was started from a copy of [fin](../../../fin) at `6ba039a` ("Let people make their own budget categories (#105)"). This file records what came over from fin, what was changed on the way, and what is new. The feature plans that follow it are new and written for eml; where they reuse a fin mechanism they say so and link the fin file by name.

> **Monorepo.** eml now lives in `apps/eml` of the forthepeople monorepo with cal and fin, and much of what this file says was copied from fin is now shared code instead of a copy. Read the repository structure below with these moves:
>
> - Go module `github.com/tahminator/forthepeople`. Sign-in, sessions, users and admin, the OAuth server and MCP plumbing (`mcpkit`), push, rate limits, encryption, secrets, identity, paging, SPA serving and metrics plumbing live in the root `internal/`; `cmd/seed`, `tools/` (nocomments, secretguard, bccguard) and `.golangci.yml` live at the repository root. Layout and the shared/app split: [AGENTS.md](../../../../AGENTS.md).
> - The app frame, shared components and skeletons, and the theme (`packages/ui/src/theme.css`, imported by eml's `index.css`) come from `packages/ui`; the API client, settings, notifications, account, admin, MCP apps, consent, terms and install pages, the offline query cache and the service worker factory from `packages/platform`; the `ftp` oxlint plugin, tsconfig, oxfmt and Vite config from `packages/config`. Conventions: [STYLEGUIDE.md](../../../../STYLEGUIDE.md).
> - Commands run from the repository root: `just eml <recipe>`, `just lint eml`, `just test eml`. CI/CD is the shared pipeline in the root `.github/` ([ci-cd.md](ci-cd.md)); `/try` and `/revert` take `app=eml`. The local compose project is named `eml`, so a database volume from before the monorepo is not reused.
> - `index.html` is sent with `Content-Security-Policy: frame-ancestors 'none'` and `X-Frame-Options: DENY`, as cal already did. Pull-to-refresh uses cal's pull curve and the shared pull indicator card under the toolbar, works anywhere in the shell, and is off when there are no mailboxes; `DetailPanel` uses cal's scroll lock.

## 1. Kept from fin

Kept means the code or config was copied and still works the same way, with `fin` renamed to `eml` where it names the app.

### 1.1 Repository, tooling and conventions

| Area                 | What was kept                                                                                                                                                                                 |
| -------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Layout               | Go backend at the root, `js/` PWA, `db/` migrations, `infra/` Dockerfile and compose file, `cmd/` helpers, `tools/nocomments`, `agents/plan/` plans                                         |
| Go toolchain         | Go 1.27, huma with the `humago` adapter, `net/http` ServeMux, `log/slog`, pgx, handwritten `config.NewFromEnv()`                                                                             |
| Go lint              | `.golangci.yml` (linters, gofumpt, goimports with local prefix `github.com/tahminator/eml`), the no-comments AST checker                                                                   |
| Frontend toolchain   | Vite, React 19, TypeScript 7 strict, React Router, Tailwind v4, shadcn (`radix-nova`), TanStack Query, `openapi-fetch`, `openapi-react-query`, generated `openapi-typescript` types          |
| Frontend lint/format | oxlint (type-aware, deny warnings) and oxfmt, `.oxlintrc.json`, `.oxfmtrc.json`, `.pnpmfile.mjs`, and the custom plugin, renamed from `lint/fin-plugin.ts` to `lint/eml-plugin.ts` (`eml/*` rules) |
| Package management   | pnpm pinned through `packageManager` and `devEngines`, Node pinned through `devEngines.runtime`                                                                                              |
| Justfile             | Every recipe, so the commands are the same as in fin. `sandbox-reset-login` was removed because it only served Plaid                                                                       |
| Conventions          | [STYLEGUIDE.md](../../STYLEGUIDE.md) and [AGENTS.md](../../AGENTS.md): no comments, natural blank lines, layering, one `useState`, effects only in `lib/hooks`, skeletons, DB-only PRs, PR screenshots |
| PR template          | `.github/pull_request_template.md`, unchanged                                                                                                                                                 |

### 1.2 CI/CD

Kept whole: `ci.yaml`, `cd.yaml`, `slash.yaml`, `try-command.yml`, `revert-command.yml`, every composite action and every script under `.github/scripts`. The contract moved from fin's `init.md` §12 to [ci-cd.md](ci-cd.md). Renamed for eml:

- `src/lib/consts.ts`: `GITHUB_REPOSITORY`, `DOCKER_REPOSITORY` = `eml`, `KUSTOMIZATION_FILE_PATH` = `base/production/eml/kustomization.yaml`.
- `test/migrations` creates an `eml` database. The `/try` state lives in the PR comment keyed `eml-production-try`.
- Composite descriptions, the image upload comment, `package.json` description and the `pr-slash-commands` skill say eml.

One rule changed: the migration check (`src/check/migrations`) skips the DB-only rule when the base branch has no migrations yet. That is only true for the PR that bootstraps eml, which brings its first migrations together with the app. Every later migration PR is DB-only, exactly as in fin.

Before CD can run, the prerequisites in [ci-cd.md](ci-cd.md) §12.8 must exist for eml: the repository secrets, the GitHub App installed on `tahminator/eml`, the Docker Hub repository `tahminator/eml`, and `base/production/eml/` in `k8s-personal`.

### 1.3 Backend

| Package                                 | Kept as is, or what changed                                                                                                                                                                         |
| --------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `main.go`, `serve.go`, `openapi.go`     | `serve` and `openapi` commands. `serve.go` wires only what eml has today                                                                                                                            |
| `internal/config`                       | `APP_ENV`, `HTTP_ADDR`, `DATABASE_URL`, `PUBLIC_URL`, `STATIC_DIR`, cookies, `SESSION_TTL`, Google sign-in, `SECRET_KEY`, `VERSION`, VAPID keys. Plaid, sync and MCP settings were removed         |
| `internal/identity`                     | Google OIDC with PKCE for signing in to eml, unchanged                                                                                                                                              |
| Auth, sessions, allow-list, admin       | `AuthService`, `AuthHandler`, session cookie (`eml_session`), OAuth state cookie (`eml_oauth`), `RequireSession`, `RequireAdmin`, the Admin page API. Users no longer carry Plaid, Alpaca or connection counts |
| Terms                                   | `TermsUpdatedAt`, `PUT /api/me/terms`, `RequireTerms`. The text was rewritten for mail                                                                                                              |
| Account deletion                        | `DELETE /api/me` with the confirmation phrase and the last-admin rule. It now answers `204` with no body, since there are no Plaid items to report                                                   |
| `internal/encryption`                   | AES-256-GCM `Cipher` with bound additional data. [mailboxes.md](mailboxes.md) uses it for refresh tokens and passwords                                                                              |
| `internal/push`, push service and API   | Web Push with VAPID, device subscriptions, the test notification (now titled eml, opening `/settings`)                                                                                             |
| Rate limits                             | `rate_limits` table, `RateLimiter`, `ThrottledError`. Scopes kept: `sync`, `push_test`. The OAuth and MCP scopes left with MCP                                                                      |
| `internal/metrics`                      | `Recorder`, HTTP, route, DB query, login and push metrics, the DB snapshot collector (users, sessions, push devices). Every series is prefixed `eml_`. Provider, sync, OAuth, MCP and budget series were removed |
| `internal/server`                       | API setup, routes, request observation, ops endpoints (`/healthz`, `/readyz`, `/metrics`), SPA serving                                                                                             |
| `cmd/seed`                              | `just eml seed` and `just eml seed-admin`                                                                                                                                                                   |

Every package that stayed keeps its tests; the tests that covered removed behavior were removed with it.

The `consent` query parameter on `/auth/google/login` and its `/consent` redirect stay in `AuthHandler`. They are dormant until [mcp.md](mcp.md) brings back a consent page.

### 1.4 Database

Fresh migrations, so production starts at version 4 with no history from fin:

| Migration                           | Table                                                                                            |
| ----------------------------------- | ------------------------------------------------------------------------------------------------ |
| `000001_create_users`               | `users`, with fin's later `is_admin` and `terms_accepted_at` columns folded in                   |
| `000002_create_sessions`            | `sessions`                                                                                       |
| `000003_create_rate_limits`         | `rate_limits`                                                                                    |
| `000004_create_push_subscriptions`  | `push_subscriptions`                                                                             |

`db/seed/local.sql` only adds a named local user; the mail plans add sample mail when they ship.

### 1.5 Frontend and design language

eml keeps fin's look and behavior so the two apps feel like siblings:

- `index.css`: the iOS system palette (light and dark), the `type-*` scale, `glass` and `toolbar-uniform` surfaces, link resets, and the chart colors, which [reading.md](reading.md) reuses as mailbox colors.
- Every shadcn component in `components/ui` except `chart` and `map`, and the shared components: `page-header`, `detail-panel`, `list-section`, `empty-state`, `error-state`, `form-error`, `text-field`, `select-field`, `load-more-button`, `skeletons`.
- The app frame: `root-layout`, `authenticated-layout`, `app-shell` (background outlet with overlay detail panels), `toolbar` (glass pill with the Settings cog), `tab-bar` (glass pill with the sliding indicator), `update-prompt`, `theme-provider`, `install-guide` with its iOS screenshots, `terms-acceptance`, `sign-out-button`, delete-account dialog.
- Pages: Login, Terms, Settings (Appearance, Admin, Sign out, Delete account, version footer) and Admin.
- Shared hooks: back labels, swipe-back, horizontal swipe, scroll state, standalone detection, theme, app update, push status and resync, copy, `use-now`, `use-once-when`.
- `lib/`: the API client, error handling, query client (30-second staleness, no 4xx retries, 401 to login), pagination helpers, date and time formatting, PWA platform and push helpers.
- PWA: `vite-plugin-pwa` with the `injectManifest` service worker, install gate, navigation fallback denylist, push and notification-click handlers, remote image cache.

## 2. Changed on the way

- Every `fin` name became `eml`: Go module `github.com/tahminator/eml`, npm package, PWA manifest (`eml`, "Email for the people"), HTML title, API title, cookies, Prometheus metric prefix, lint plugin, Docker image, compose database and user, binary name.
- New icon set in the same style as fin's: the wordmark `eml.` in Inter Display ExtraBold on fin's rounded square, black on white and white on black, regenerated with `@vite-pwa/assets-generator` (`minimal-2023`) plus full-bleed Apple touch icons.
- The `.golangci.yml` depguard rule that kept the MCP server away from Plaid now keeps it away from `internal/mail`, `internal/encryption` and `internal/service`, ready for [mcp.md](mcp.md).
- The tab bar has one tab, **Inbox**, and Home is an Inbox page with an empty state until [reading.md](reading.md) lands. The toolbar lost fin's Refresh button; [reading.md](reading.md) brings a mail refresh back.
- STYLEGUIDE.md swaps money, Plaid and transaction rules for mail rules: opaque provider IDs, untrusted message content, sanitized HTML in a sandboxed frame, cursor pagination for mail lists, and an explicit "keep fin's design language" rule.

## 3. Removed

Removed outright because they only serve personal finance: Plaid (`internal/provider`, `react-plaid-link`), Alpaca market data, card art, geocoding and the map (`maplibre-gl`, map fonts and tiles), CSV import, connections, accounts, transactions, investments, budgets and custom categories, subscriptions, the net worth and cash flow charts (`recharts`), provider keys and onboarding, notifications for re-auth and budgets, and fin's 34 migrations and seed data.

Removed for now and planned again: the MCP server and its OAuth authorization server ([mcp.md](mcp.md)), and the scheduled sync goroutine ([reading.md](reading.md)). fin's code for both is the starting point.

All of fin's plans were removed. None of them describe eml.

## 4. New

| Plan                                   | What it adds                                                                                                                                                          |
| -------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| [mailboxes.md](mailboxes.md)           | Adding, renaming, recoloring, reconnecting and removing mailboxes: Google (personal Gmail and Workspace) through OAuth and the Gmail API, custom domains through IMAP and SMTP |
| [reading.md](reading.md)               | Mail sync, the Inbox, the mailbox switcher with **All inboxes**, threads, message bodies, attachments, read, star, archive and trash                                   |
| [compose.md](compose.md)               | Compose, reply, reply all and forward, To, Cc and Bcc, the From picker, sending, and drafts saved to eml and to the provider                                          |
| [notifications.md](notifications.md)   | Web Push for new mail, per mailbox, on top of fin's push code                                                                                                         |
| [mcp.md](mcp.md)                       | A later port of fin's MCP server with mail tools                                                                                                                      |
| [ci-cd.md](ci-cd.md)                   | fin's CI/CD contract, renamed for eml                                                                                                                                 |

## 5. Milestones

Each milestone ships as a DB-only PR (when it has migrations) followed by an app PR, as AGENTS.md requires.

M1 and the mailbox-adding part of M3 shipped together, at the requester's ask: one app PR adds Google and custom-domain mailboxes. Reading custom-domain mail through the same screens stays with M2 and the rest of M3.

| #   | Milestone                     | Done when                                                                                                          |
| --- | ----------------------------- | ------------------------------------------------------------------------------------------------------------------ |
| M0  | Bootstrap (this PR)           | eml builds, lints, tests and deploys with sign-in, terms, settings, admin, push and account deletion               |
| M1  | Google mailboxes              | A user adds and removes a Gmail or Workspace mailbox; tokens are encrypted; re-auth is detected. Shipped with M3's adding |
| M2  | Reading                       | Inbox, mailbox switcher and All inboxes, thread view, read, star, archive, trash, manual and scheduled sync        |
| M3  | Custom domains                | IMAP and SMTP mailboxes with discovery, tested before saving (shipped with M1), reading through the same screens   |
| M4  | Sending                       | Compose, reply, reply all, forward, To, Cc, Bcc, From picker, sent mail appears in Sent                            |
| M5  | Drafts                        | Autosaved drafts in eml and in the provider's Drafts, a Drafts tab, resume and discard                              |
| M6  | Push                          | New-mail notifications per mailbox                                                                                 |
| M7  | MCP                           | fin's MCP server returns with read and draft tools                                                                 |

## 6. Configuration

Unchanged from fin except for what was removed (`SYNC_CRON`, `SYNC_COOLDOWN`, `PLAID_COUNTRY_CODES`, `MCP_*`). [`.env.example`](../../.env.example) is the reference. Later plans add their own variables and list them in their Configuration sections: [mailboxes.md](mailboxes.md) reuses `GOOGLE_CLIENT_ID` and `GOOGLE_CLIENT_SECRET` for the Gmail consent, and [reading.md](reading.md) brings back `SYNC_CRON` and `SYNC_COOLDOWN`.

## 7. Verification

Unit tests follow STYLEGUIDE.md. Flows that cross Google, a mail server and the browser are checked by hand before each milestone's app PR merges, and the PR lists what was checked:

- Sign in with an allow-listed Google account, accept the terms, sign out; a non-listed account is refused.
- Install the PWA on iOS and Android, accept an update prompt, enable push and send the test notification.
- From M1 on: add a personal Gmail and a Workspace mailbox, revoke eml in Google's third-party access page, and see the mailbox ask to reconnect.
- From M3 on: add a custom-domain mailbox against a real IMAP/SMTP host (for example Fastmail or a Migadu test domain) with an app password, and with a wrong password.
- From M4 on: send to yourself with Cc and Bcc, and check the headers that each recipient sees; Bcc recipients never appear in any copy.

## 8. Risks

- **Google verification.** Reading and sending Gmail needs restricted Gmail scopes. Google requires verification and a yearly security assessment for public apps that use them, while an app kept in **Testing** issues refresh tokens that expire after 7 days. eml stays a private app for a small allow-list: publish the OAuth app as **In production** without verification (users see the unverified-app screen, limited to 100 users), or mark it **Internal** when everyone is in one Workspace. [mailboxes.md](mailboxes.md) §7 has the details and the links.
- **Workspace policies.** A Workspace admin can block unverified third-party apps or IMAP. eml reports Google's error on the add-mailbox screen instead of failing silently.
- **Untrusted content.** Mail is the most hostile input eml handles. HTML sanitizing, the sandboxed frame and blocked remote images are part of M2, not polish.

## Sign-in through auth

Since [agents/plan/auth.md](../../../../agents/plan/auth.md), eml no longer signs people in with Google or keeps its own allow-list. This changes the sign-in, allow-list and admin parts of this plan:

- `/auth/google/login` and `/auth/google/callback` keep their paths but go through auth (`identity.SSO`, `SSO_URL`; a public PKCE client, no client secret). The first sign-in creates the local `users` row; `is_admin` mirrors auth's admin flag for eml. Sessions, terms and the MCP OAuth server are unchanged.
- Admins give and remove access at auth's People page; Settings → People and access opens it through `/auth/admin`. The shared `/api/admin/users` endpoints are removed.
- `POST /auth/events` receives auth's back-channel events: `logout` ends the sessions started from that auth session, `access_updated` changes `is_admin`, and `access_removed` deletes the user and their data like the old admin **Remove**.
- Sign out also ends the auth session and signs the other apps out on that device. Delete account first gives up access to eml in auth (`POST /sso/leave`), then deletes the data; if auth can't be reached, nothing is deleted.
- `just eml seed` and `seed-admin` are gone; use `just auth seed <email> eml` and `just auth seed-admin <email>`. `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET` and `SECRET_KEY` are no longer read: auth hands eml its key and the Google client (for linking Gmail mailboxes) at startup.
- MCP: auth is the only OAuth authorization server ([auth.md](../../../../agents/plan/auth.md) §2.6). eml serves `/mcp` as protected resources whose metadata names `SSO_URL`, and checks auth's Ed25519-signed access tokens offline (`session.ResourceVerifier`: signature from auth's JWKS, `aud` = the resource, the person by email). Consent and connected apps are pages in auth (`/connect`, `/apps`); Settings → MCP opens them. eml no longer has `/oauth/*`, `/.well-known/oauth-authorization-server`, the consent page or `MCP_ACCESS_TOKEN_TTL`, `MCP_REFRESH_TOKEN_TTL` and `MCP_GRANT_MAX_AGE`.
