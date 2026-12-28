# sklcreds — Init plan

sklcreds is a self-hosted, installable mobile-first PWA for a small allow-list of users. Each person saves one school login (school email, password and the authenticator key behind their school's two-step sign-in) and connects an AI assistant to sklcreds' MCP server, which hands the assistant that login with a fresh authenticator code so it can sign in to school sites for them.

sklcreds was started from a copy of [cal](../../../cal), the smallest app in the forthepeople monorepo, with everything about calendars removed. This file records what came over from cal, what changed, what was removed and what is new. [credentials.md](credentials.md) owns the credential set and the authenticator codes, [mcp.md](mcp.md) the MCP tool and its scope, and [ci-cd.md](ci-cd.md) the app's CI/CD.

Repository structure, shared code and conventions are the monorepo's: [AGENTS.md](../../../../AGENTS.md) and [STYLEGUIDE.md](../../../../STYLEGUIDE.md). Commands run from the repository root: `just sklcreds <recipe>`, `just lint sklcreds`, `just test sklcreds`.

## 1. Base features

The first version does exactly this:

- Google sign-in for an admin-managed allow-list, operator terms written for sklcreds, sign-out and self-service account deletion.
- One credential set per user: school email, password and an authenticator (TOTP) key, saved, replaced or deleted from the main page. The password and the key are write-only.
- A **Test** button on the main page that shows the same JSON the MCP tool returns, with the password masked until tapped.
- An MCP server at `/mcp` with one read tool, `get_credentials`, behind the OAuth scope `sklcreds:read`, and the shared OAuth 2.1 authorization server, consent page and Settings → Apps.
- Settings with Appearance & Text, Apps, Admin and Account, and the Admin page.
- Installable PWA with the install gate and update prompt.

It leaves out: more than one credential set per user, HOTP (counter-based) authenticators, any request to the school's own systems (sklcreds never signs in anywhere itself), push notifications, an offline cache and scheduled jobs.

## 2. Kept from cal

Kept means the code or config was copied and works the same way, with `cal` renamed to `sklcreds` where it names the app.

| Area | What was kept |
| ---- | ------------- |
| Layout | `main.go`, `serve.go`, `openapi.go`, `internal/`, `db/`, `js/`, `infra/`, `agents/plan/`, `Justfile`, `README.md`, `AGENTS.md`, `STYLEGUIDE.md` |
| Commands | `serve` and `openapi` |
| `internal/config` | `envconfig.Base` with its validation, and nothing else: sklcreds has no variables of its own (§6) |
| `internal/domain` | `App`, `TermsUpdatedAt`, the OAuth scopes, the metrics snapshot |
| Shared slices | Sign-in (`session`), the allow-list, admin, terms and account deletion (`users` handlers), rate limits, the OAuth server and consent (`oauthserver`), push subscriptions (`pushsub`, see §4), the version and ops endpoints, SPA serving |
| `internal/server` | `NewAPI`, `RegisterRoutes`, `RouteGroupOf` (the standard groups only), `OAuthResources` (the MCP resource only) |
| `internal/metrics` | `Recorder`, `Prometheus`, `Noop`, the MCP tool series and the database snapshot, with the `sklcreds_` prefix |
| `internal/mcpserver` | `server.go`, `registry.go`, `definitions.go`, `openapi.go`, `interfaces.go`, on `mcpkit` |
| Migrations | The shared tables (§7) |
| Frontend | `main.tsx`, `router.ts` with the shared routes, `app-config.tsx`, `server-paths.ts`, `sw.ts`, `index.css` importing the shared theme, the root and authenticated layouts, the app shell and toolbar, `route-error.tsx` and `chunk-reload.ts`, `terms-text.tsx` (rewritten), the settings page |
| Tooling | `package.json` scripts and dependencies, the tsconfigs, `.oxlintrc.json`, `vite.config.ts`, `index.html`, the Dockerfile and compose file |

## 3. Changed

- Every `cal` name became `sklcreds`: Go packages' import paths, the npm package, PWA manifest (`sklcreds`, "School logins for your AI assistant"), HTML title, API title, cookies (`sklcreds_session`, `sklcreds_oauth`), the Prometheus prefix `sklcreds_`, the Docker image `tahminator/sklcreds`, compose database and user, the binary name, the chunk reload key `sklcreds:chunk-reload`.
- Local ports moved so sklcreds runs next to the other apps: Postgres `5435`, API `:8082`, Vite `5175`.
- New icon set in the same style: the wordmark `sklcreds.` in Inter Display ExtraBold on the same rounded square, black on white and white on black, generated with `@vite-pwa/assets-generator` (`minimal-2023`) plus full-bleed Apple touch icons. The nine-letter wordmark is set smaller than cal's so it keeps the same side margins as eml's.
- The terms text says what sklcreds stores (a school login), that the password and authenticator key are encrypted, and that connected apps receive them in plain text.
- The consent page asks for one scope and warns that the assistant receives the password and codes.
- The app shell has no tab bar: sklcreds has one main page, and Settings is reached from the toolbar's cog. The toolbar has no other actions.
- `users.NewService` takes no grant revokers: deleting a user deletes their credential set through `ON DELETE CASCADE`, and there is no outside account to revoke.
- There is no `mcp_adapters.go`: `mcpserver` declares a `CredentialReader` with the same signature as `CredentialService.Login`, so the service is passed in directly.

## 4. Removed

Removed outright because they only serve calendars: `internal/calendar` and `internal/travel` with their Google clients, every calendar, account, event, draft, sync, search, contact, free/busy, reminder, trip, embed and notification-settings service, repository, handler and table, the three schedulers, the embed page, `embed.html` and its server path, every calendar view, sheet, event card, guest field and calendar skeleton, the event cache and boot cache, the Places and Storage settings, the `cal:draft`, `cal:write` and `cal:embed` scopes, the `sync`, `event_write` and `embed` rate-limit scopes, and every calendar plan.

Configuration removed with them: `SYNC_*`, `REMINDER_CRON`, `ROUTES_API_KEY`, `TRAVEL_CRON`, `EMBED_*`.

**Push notifications are removed, except what the shared base needs.** sklcreds never sends a notification, so it has no Notifications settings row or page, no `vapid-keys` recipe, no `VAPID_*` lines in `.env.example` and no VAPID keys in production. The shared base still needs two pieces: `push_subscriptions` is a shared table that must match `shared-schema.json`, and `@forthepeople/platform` types its push queries against every app's API schema, so `pushsub`'s routes are still registered. `serve.go` wires them with `push.Disabled{}` and `pushsub.Config{Enabled: false}`, so `GET /api/push/config` reports push as off whatever the environment says, and nothing can subscribe.

## 5. New

| Plan | What it adds |
| ---- | ------------ |
| [credentials.md](credentials.md) | The `credentials` table, authenticator parsing, RFC 6238 codes, encryption, the API endpoints and the main page |
| [mcp.md](mcp.md) | The `get_credentials` tool, the `sklcreds:read` scope and the consent text |
| [ci-cd.md](ci-cd.md) | sklcreds' entry in the shared pipeline |

### 5.1 Backend

| Package | Contents |
| ------- | -------- |
| `internal/domain` | `Credentials` (stored row with ciphertext), `NewCredentials`, `TOTPAlgorithm`, `TOTPSettings`, `TOTPCode`, `Login`, `ErrNoCredentials` |
| `internal/totp` | `Parse` (base32 key or `otpauth://totp/` URI) and `Generate` (RFC 6238 with `crypto/hmac` and `encoding/base32`, no new dependency) |
| `internal/repository` | `CredentialRepository` (`Find`, `Upsert`, `Delete`), `MetricsRepository`, and their pgx implementations |
| `internal/service` | `CredentialService`: `Find`, `Save`, `Delete`, `Login`, with an injected clock and `Sealer` |
| `internal/handler` | `CredentialHandler` and its DTOs, `errors.go`, `docs.go` |
| `internal/mcpserver` | `get_credentials` |

### 5.2 API endpoints

All under the signed-in, terms-accepted group, cookie authenticated. Details in [credentials.md](credentials.md) §5.

| Method and path | Does |
| --------------- | ---- |
| `GET /api/credentials` | The saved set without its secrets, or no `credentials` field when nothing is saved |
| `PUT /api/credentials` | Saves or replaces the whole set; all three fields are required |
| `DELETE /api/credentials` | Deletes the set; `204` whether or not one was saved |
| `POST /api/credentials/test` | Returns exactly what `get_credentials` returns, or `404` when nothing is saved |

Plus the shared endpoints every app has: `/auth/google/*`, `/api/me`, `/api/me/terms`, `/api/auth/logout`, `/api/admin/users`, `/api/oauth/*`, `/oauth/*`, `/.well-known/*`, `/mcp`, `/api/push/*` (always disabled, §4), `/version`, `/openapi.json`.

### 5.3 MCP tool and scope

One scope, `sklcreds:read`, on the resource `<PUBLIC_URL>/mcp`, and one tool, `get_credentials`, with no arguments. It returns `{ "email", "password", "totp": { "code", "remainingMs" } }`. See [mcp.md](mcp.md).

### 5.4 Frontend

| Route | Screen | Pieces |
| ----- | ------ | ------ |
| `/` | **Login**, the main page ([credentials.md](credentials.md) §6) | `Page`, `QueryContent`, `DetailListSkeleton`, `ListSection` with `ListRow` and `ListButtonRow`, `EmptyState`, `FormDialog`, `TextField`, `FormError`, `ConfirmActionButton`, `Badge`, `Card` |
| `/settings` | Settings | `SettingsLayout` with `appearance`, `mcp`, `admin` and `account` from `useSettingsItems()` |
| `/settings/appearance`, `/settings/apps`, `/settings/admin`, `/settings/account` | Shared pages | `@forthepeople/platform` routes |
| `/login`, `/terms`, `/consent` | Shared pages | `@forthepeople/platform` routes |

sklcreds has no server paths of its own: `serverPathPatterns([])`.

## 6. Configuration and secrets

[`.env.example`](../../.env.example) is the reference. sklcreds reads only the shared `envconfig.Base`:

| Variable | Secret | Value |
| -------- | ------ | ----- |
| `APP_ENV`, `HTTP_ADDR`, `PUBLIC_URL`, `STATIC_DIR`, `COOKIE_DOMAIN`, `COOKIE_SECURE`, `SESSION_TTL`, `VERSION` | No | The deployment (`PUBLIC_URL=https://sklcreds.tahmid.io`, `COOKIE_DOMAIN=sklcreds.tahmid.io`); `STATIC_DIR` and `VERSION` come from the image |
| `DATABASE_URL` | Yes | Built by the deployment from the `POSTGRES_*` keys omnis writes into `sklcreds-production-secrets` |
| `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET` | Yes | The Google OAuth client used for sign-in |
| `SECRET_KEY` | Yes | Exactly 32 random characters (command in `.env.example`). It encrypts every saved password and authenticator key, so it must never change after launch |
| `MCP_ENABLED`, `MCP_ACCESS_TOKEN_TTL`, `MCP_REFRESH_TOKEN_TTL`, `MCP_GRANT_MAX_AGE`, `MCP_ALLOWED_ORIGINS` | No | Defaults: on, `1h`, `720h`, `2160h`, empty |

`VAPID_*` are not set (§4). Register `https://sklcreds.tahmid.io/auth/google/callback` (and `http://localhost:5175/auth/google/callback` for local development) with the Google OAuth client. No Google APIs need enabling beyond sign-in.

Production secret keys besides `POSTGRES_*`: `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET`, `SECRET_KEY`.

## 7. Database

Fresh migrations from `000001`, so production starts at version 9.

| Migration | Table |
| --------- | ----- |
| `000001_create_users` | `users`, the shared core columns only |
| `000002_create_sessions` | `sessions` |
| `000003_create_rate_limits` | `rate_limits` |
| `000004_create_push_subscriptions` | `push_subscriptions` |
| `000005_create_oauth_clients` | `oauth_clients` |
| `000006_create_oauth_grants` | `oauth_grants` |
| `000007_create_oauth_authorizations` | `oauth_authorizations` |
| `000008_create_oauth_tokens` | `oauth_tokens` |
| `000009_create_credentials` | `credentials` ([credentials.md](credentials.md) §2) |

`000001` to `000008` match `.github/scripts/src/test/migrations/shared-schema.json`; the snapshot is not regenerated. `db/seed/local.sql` adds a named local user.

## 8. CI/CD

The shared pipeline covers sklcreds once it is in `APPS` ([ci-cd.md](ci-cd.md)). Repository-wide entries:

| File | Change |
| ---- | ------ |
| `.github/scripts/src/lib/consts.ts` | `sklcreds` in `APPS` |
| `Justfile` | `sklcreds` in `apps` and `mod sklcreds 'apps/sklcreds'` |
| `.golangci.yml` | `sklcreds-handlers`, `sklcreds-repositories`, `sklcreds-domain`, `sklcreds-totp` and `sklcreds-mcpserver` depguard rules |
| `tools/secretguard/main.go` | `revealAllowed`: `apps/sklcreds/internal/service/`, `apps/sklcreds/internal/handler/` and `apps/sklcreds/internal/mcpserver/`; `ciphertextAllowed`: sklcreds' `domain`, `repository` and `service` |
| `packages/platform/typecheck.ts`, `tsconfig.json`, `tsconfig.sklcreds.json` | The app list and its schema alias |
| `pnpm-lock.yaml` | `pnpm install` |
| `README.md`, `AGENTS.md`, `STYLEGUIDE.md`, `agents/plan/ci-cd.md`, `.agents/skills/pr-slash-commands`, `.agents/skills/new-app` | Every list of the apps, and "three apps" |

`packages/config/oxfmtrc.json` needs no override: sklcreds' `index.css` adds no tokens. GitHub Actions needs no new secrets. Outside this repository: the DNS record and the `sklcreds` database owned by `forthepeople-sa` (omnis), and the manifests and secrets in `k8s-personal` (`base/production/sklcreds/`, secret `sklcreds-production-secrets`).

The bootstrap PR brings every migration in §7 with the app, which the migration check allows because main has no sklcreds migrations yet. Every later migration is a DB-only PR.

## 9. Milestones

| # | Milestone | Done when |
| - | --------- | --------- |
| M0 | Bootstrap | sklcreds builds, lints, tests and deploys with sign-in, terms, settings, admin, account deletion and the MCP apps page |
| M1 | Credentials | A user saves, replaces and deletes their school login; the password and key are encrypted; Test shows the login with a valid code |
| M2 | MCP | An assistant connects with `sklcreds:read` and `get_credentials` returns the login and a valid code |

All three ship in the bootstrap PR.

## 10. Manual verification

Before the app PR merges, after `/try app=sklcreds`:

- Sign in with an allow-listed Google account, accept the terms, sign out; a non-listed account is refused.
- Install the PWA on iOS and Android and accept an update prompt.
- Save a login with a base32 key, then replace it with the `otpauth://totp/` link from a QR code. Test shows a code that matches an authenticator app holding the same key, and `remainingMs` counts down to the next period.
- Try an `otpauth://hotp/` link, a key with a typo and an 8-digit SHA256 link; the first two are refused with a clear message, the last one saves and its codes match.
- Check in `psql` that `credentials` holds base64 ciphertext and no plaintext password or key.
- Connect an MCP client (for example Claude) to `https://sklcreds.tahmid.io/mcp`, approve `sklcreds:read`, and call `get_credentials`; it returns the same email and password as Test and a current code. Delete the login and call it again: it answers that no login is saved.
- Delete the account from Settings → Account; the credential set and connected apps are gone.

## 11. Risks

- **The point of the app is handing out a password.** Anyone holding an MCP token with `sklcreds:read` can sign in as the person at school. Tokens are bound to `/mcp`, expire after an hour, refresh for at most 30 days, and grants end after 90 days or when revoked from Settings → Apps. The consent page says plainly what the assistant receives.
- **`SECRET_KEY`.** Losing or changing it makes every saved password and key unreadable; people would have to save their login again.
- **Clock drift.** Codes are generated from the server clock; Kubernetes nodes run NTP, and `remainingMs` lets the assistant wait for a fresh code instead of racing an expiring one.

## Sign-in through auth

Since [agents/plan/auth.md](../../../../agents/plan/auth.md), sklcreds no longer signs people in with Google or keeps its own allow-list. This changes the sign-in, allow-list and admin parts of this plan:

- `/auth/google/login` and `/auth/google/callback` keep their paths but go through auth (`identity.SSO`, `SSO_URL`; a public PKCE client, no client secret). The first sign-in creates the local `users` row; `is_admin` mirrors auth's admin flag for sklcreds. Sessions, terms and the MCP OAuth server are unchanged.
- Admins give and remove access at auth's People page; Settings → People and access opens it through `/auth/admin`. The shared `/api/admin/users` endpoints are removed.
- `POST /auth/events` receives auth's back-channel events: `logout` ends the sessions started from that auth session, `access_updated` changes `is_admin`, and `access_removed` deletes the user and their data like the old admin **Remove**.
- Sign out also ends the auth session and signs the other apps out on that device. Delete account first gives up access to sklcreds in auth (`POST /sso/leave`), then deletes the data; if auth can't be reached, nothing is deleted.
- `just sklcreds seed` and `seed-admin` are gone; use `just auth seed <email> sklcreds` and `just auth seed-admin <email>`. `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET` and `SECRET_KEY` are no longer read: auth hands the app its key at startup.
- MCP: auth is the only OAuth authorization server ([auth.md](../../../../agents/plan/auth.md) §2.6). sklcreds serves `/mcp` as protected resources whose metadata names `SSO_URL`, and checks auth's Ed25519-signed access tokens offline (`session.ResourceVerifier`: signature from auth's JWKS, `aud` = the resource, the person by email). Consent and connected apps are pages in auth (`/connect`, `/apps`); Settings → MCP opens them. sklcreds no longer has `/oauth/*`, `/.well-known/oauth-authorization-server`, the consent page or `MCP_ACCESS_TOKEN_TTL`, `MCP_REFRESH_TOKEN_TTL` and `MCP_GRANT_MAX_AGE`.
