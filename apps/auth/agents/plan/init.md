# auth — Init plan

auth is the single sign-on service for the forthepeople apps at `auth.tahmid.io`. It is the only place that signs people in with Google, and the one allow-list: who can use which app and who administers it. The design across every app, its alternatives, the migration from four allow-lists and the rollout are in the root [agents/plan/auth.md](../../../../agents/plan/auth.md); this file owns auth itself.

auth was started from a copy of [sklcreds](../../../sklcreds), the smallest app, with everything about school logins and MCP removed. Commands run from the repository root: `just auth <recipe>`, `just lint auth`, `just test auth`.

## 1. Base features

The first version does exactly this:

- Google sign-in (OIDC with PKCE) for anyone in auth's `users`, with the shared `session` package: `auth_session` cookie, `SameSite=Strict`, hashed tokens.
- An authorization server for the apps (`/sso/*`): authorize with PKCE, a one-time code, a token endpoint that returns the person's claims to the authenticated app, back-channel sign-out and leave.
- A continue page that finishes an app's sign-in right after Google.
- An account page: who you are, your apps, People and access (for admins), sign out (every app on this device) and delete account (everywhere).
- People and access: the allow-list with per-app access and admins, for global admins and app admins.
- Back-channel events to the apps, through an outbox with retries.
- `cmd/seed` and `cmd/import` to bootstrap admins and copy each app's allow-list in.

It leaves out: terms (each app keeps its own), push notifications, MCP and its OAuth server, an installable PWA, third-party OAuth clients, signed ID tokens, and any app data.

## 2. Kept from sklcreds

| Area | What was kept |
| ---- | ------------- |
| Layout | `main.go`, `serve.go`, `openapi.go`, `internal/`, `db/`, `js/`, `infra/`, `agents/plan/`, `Justfile`, `README.md`, `AGENTS.md`, `STYLEGUIDE.md` |
| `internal/config` | `envconfig.Base` with its validation, plus auth's own clients (§6) |
| Shared slices | Google sign-in and sessions (`session`), the shared `users` repository for identities, rate limits, the version and ops endpoints, SPA serving |
| `internal/metrics` | `Recorder`, `Prometheus`, `Noop` and the database snapshot, with the `auth_` prefix |
| Migrations | The shared tables (§7) |
| Tooling | `package.json` scripts, the tsconfigs, `.oxlintrc.json`, `vite.config.ts`, `index.html`, the Dockerfile and compose file |

## 3. Changed

- Every `sklcreds` name became `auth`: import paths, the npm package, HTML title, API title, cookies (`auth_session`, `auth_oauth`), the Prometheus prefix `auth_`, the Docker image `tahminator/auth`, compose database and user, the binary, the chunk reload key `auth:chunk-reload`.
- Local ports: Postgres `5436`, API `:8083`, Vite `5176`.
- The icon is the wordmark `auth.` in Inter Display ExtraBold on the same rounded square, with the same side margins as eml's. auth is not installable, so it ships only `logo.svg`, `favicon.ico` and an Apple touch icon.
- The frontend is a plain web app: `defineAppConfig({ pwa: false })` skips the service worker and manifest, and it uses a browser router and `@forthepeople/ui` only. The install gate would block a sign-in that starts inside another app, and `@forthepeople/platform`'s pages are typed against the apps' API, which auth doesn't serve.
- `users.is_admin` means **global admin**. There are no terms: `terms_accepted_at` stays unused.

## 4. Removed

Removed because they serve school logins or MCP: `internal/totp`, `internal/mcpserver`, the credential domain, repository, service and handler, the `credentials` table, the OAuth server and consent routes, push routes, terms text and route, the app shell and settings, and every sklcreds plan. `MCP_*` and `VAPID_*` are not used.

## 5. New

### 5.1 Backend

| Package | Contents |
| ------- | -------- |
| `internal/domain` | `Client`/`Clients` (an app: ID, origin, service account, whether it gets the Google client), `Link`, `AppKey`, `AppSecrets`, `Access`, `Member`, `MemberInput`, `Authorization`, `SignIn`, `Claims`, `Event` and `EventKind`, `ImportedUser`, errors |
| `internal/repository` | `MemberRepository` (people with their access), `AuthorizationRepository`, `EventRepository`, `MetricsRepository`, and their pgx implementations; `ReadAppUsers` for the import |
| `internal/service` | `AccessService` with the rules in `access_rules.go`, `SSOService`, `EventService` (outbox with `RunOnce`), `Importer` |
| `internal/notify` | The HTTP notifier that posts events to `<app>/auth/events` |
| `internal/handler` | `SSOHandler` (raw `/sso/*`), `RequestHandler`, `MeHandler`, `AdminHandler` |
| `cmd/seed` | `-email`, `-admin` (global), `-app` (repeatable), `-app-admin` |
| `cmd/import` | `-from app=url` (repeatable), `-dry-run`; the rules are in the root plan §8.1 |

### 5.2 The sign-in protocol

`GET /sso/authorize` takes `client_id`, `redirect_uri`, `state`, `nonce`, `code_challenge` and `code_challenge_method=S256`.

1. An unknown `client_id`, or a `redirect_uri` other than `<client url>/auth/google/callback`, gets an HTML error page (`frame-ancestors 'none'`), never a redirect.
2. A missing or bad `state`, `nonce` or challenge redirects back with `error=invalid_request`.
3. With an `auth_session` cookie: if the person has access to the app, a code (60 seconds, single use, stored hashed with the person, the auth session, the nonce and the challenge) goes back as `?code=…&state=…&iss=…`; otherwise `?error=access_denied&state=…&iss=…`.
4. Without one: the request is stored for 10 minutes under a random 43-character token and the browser goes to `/consent?request=<token>`.

`POST /sso/token` (`application/x-www-form-urlencoded`, a **public client**: no client secret): `client_id`, `grant_type=authorization_code`, `code`, `redirect_uri`, `code_verifier`, `session_proof`. What makes a secret unnecessary is that a code is single use, lives 60 seconds, and is bound to the client, the exact redirect URI (only ever the app's own callback), the PKCE challenge (only the app's server holds the verifier, in its `<app>_oauth` cookie) and the nonce; a stolen code is useless without the verifier. `session_proof` is 43 base64url characters the app derives from the session token it is about to set (`base64url(sha256("forthepeople-sso-proof:" + token))`); auth stores its SHA-256 in `sso_links` with the app, the auth session and the person. It consumes the code, checks the client, redirect URI, PKCE and proof, and that the person still has access, and answers:

```json
{ "sub": "<auth user id>", "google_sub": "…", "email": "…", "email_verified": true, "name": "…", "is_admin": false, "sid": "<auth session id>", "nonce": "…" }
```

`is_admin` is `app_access.is_admin OR users.is_admin`. Errors use the OAuth error body (`invalid_client` is 401, the rest 400).

`POST /sso/logout` (`client_id`, `session_proof`): finds the link by the proof's hash, sends `logout` to every other app and deletes the auth session. `POST /sso/leave` (`client_id`, `session_proof`): removes the linked person's access to the linked app; it sends that app no event, since the app deletes the person's data itself once leave succeeds. A `client_id` other than the linked app is `invalid_grant`. Both answer 204; an unknown or malformed proof is `invalid_grant`/`invalid_request`. The proof can only come from the person's own session cookie in that app (the app's database keeps only `sha256(token)`, from which the proof can't be computed), so a caller can end or leave only the session it holds; the calls take no session ID or email to forge. Links go with their auth session (`ON DELETE CASCADE`).

### 5.3 Events

`sso_events` holds one row per app and event. An access change and its events are written in one transaction (`MemberRepository.Apply` and `Remove`), so a change is never left without its events or the other way round, and the events are delivered only after it commits; `EventService.Publish` does the same for sign-out. A request delivers only its own apps' events, up to the last one it wrote; the `SSO_EVENTS_CRON` loop (every minute) runs `RunOnce` for anything left. Each pass holds a per-app `pg_advisory_xact_lock` while it sends, so a request and the loop never send the same row twice. A pass delivers due events oldest first and stops at an app's first failure, so each app sees its events in order; a failed event is retried after 1, 2, 4 … minutes, at most an hour apart, until the app answers 2xx. An event for an app no longer in `SSO_CLIENTS` is dropped with a warning. Every delivery is signed: auth derives an Ed25519 key from its `SECRET_KEY` with HKDF-SHA256 (info `forthepeople auth signing key v1`), signs the exact JSON body (`id`, `iss` (auth's `PUBLIC_URL`), `app` (the receiving app), `kind`, `sessionId`/`email`/`isAdmin`, `issuedAt` in Unix seconds, set at each delivery) and sends `SSO-Key-Id` and `SSO-Signature` (base64url). The public key is at `GET /.well-known/jwks.json` (one `OKP`/`Ed25519` JWK, `kid` = the first 8 bytes of its SHA-256). Apps verify the signature, refuse an event whose `app` isn't their own or whose `iss` isn't their `SSO_URL`, accept `issuedAt` within 5 minutes, and acknowledge an `id` they already applied without applying it again.

### 5.4 App keys

Each app's `SECRET_KEY` (and, for `SSO_GOOGLE_CLIENTS`, the Google client) comes from auth, so apps hold no secrets of their own.

- `GET /internal/app-config` on `INTERNAL_HTTP_ADDR` only. The caller sends `Authorization: Bearer <projected service account token>` with audience `auth`. auth checks it with a Kubernetes `TokenReview` (with `audiences: ["auth"]`) and maps `system:serviceaccount:<namespace>:<app>` to the app in `SSO_CLIENTS`; anything else is 403. It answers `{ app, secretKey, google? }` with `Cache-Control: no-store` and logs `app secrets fetched` with the app and service account.
- Why TokenReview over the cluster's OIDC JWKS: it needs no issuer discovery exposed or trusted, honours token expiry and pod or service account deletion at once, and works the same on any distribution; the cost is one API server call per app start, which is rare. auth's service account needs `system:auth-delegator`.
- Keys live in `app_keys`, sealed with auth's `SECRET_KEY` (additional data `app_keys/<app>/secret_key`). `just auth import-key <app> < key` loads an app's current `SECRET_KEY` once, so everything it already encrypted stays readable; a different key for the same app is refused. An app with no key gets 503 ("import-key first"), so nothing ever runs with a key that can't open its data; a brand-new app with no encrypted data gets one with `just auth import-key <app> -generate`.
- In development, `SSO_DEV_IDENTITIES=true` accepts `dev:<app>` instead of a service account token.

### 5.5 API endpoints

| Method and path | Auth | Does |
| --------------- | ---- | ---- |
| `GET /api/me` | Session | The person, `apps` (`app`, `url`, `isAdmin`) and `manages` (apps whose access they manage) |
| `POST /api/auth/logout` | Session | Sends `logout` to every app for this session, deletes it and clears the cookie |
| `DELETE /api/me` | Session | `{ "confirmation": "I want to delete my account" }`; sends `access_removed` to each of their apps, then deletes them. The only global admin can't |
| `GET /api/sso/requests/{requestId}` | — | The pending request's `app`, `url`, `expiresAt`; 404 once used or expired |
| `POST /api/sso/requests/{requestId}/continue` | Session | `{ "redirectTo" }`: the app's callback with a code, or `access_denied` |
| `GET /api/admin/users` | Session; global or app admin | Paged people with `access`; an app admin sees people with access to an app they administer |
| `POST /api/admin/users` | Session; global or app admin | `{ email, isAdmin, access: [{ app, isAdmin }] }`. A global admin gets 409 for an existing email; an app admin adding an existing person only adds access to their apps |
| `PUT /api/admin/users/{userId}` | Session; global or app admin | Same body. Only global admins change the email (before the first sign-in) and `isAdmin`; an app admin's changes apply to their apps only. Removed access sends `access_removed`, a changed admin flag `access_updated` |
| `DELETE /api/admin/users/{userId}` | Session; global admin | Sends `access_removed` for every app, then deletes the person. Not yourself |

Plus `/auth/google/login`, `/auth/google/callback`, `/.well-known/jwks.json`, `/version`, `/openapi.json`, `/healthz`, `/readyz`, `/metrics`. Rate limits: `sso_authorize` 60 per minute per IP; `sso_back_channel` 60 per minute per app (`client_id`) and IP for token, logout and leave, so the apps, which share the cluster's address, never use up each other's limit.

### 5.6 Frontend

| Route | Screen | States | Pieces |
| ----- | ------ | ------ | ------ |
| `/login` | Logo, tagline, **Sign in with Google**; an alert for `?error=not_allowed` or `failed` | — | `Alert`, `Button` |
| `/consent?request=` | Continue to an app: signed out shows **Sign in with Google** to continue to it; after a failed sign-in, the error with **Try another Google account** and **Back to <app>**; signed in, "Signing you in to <app> as <email>" while it continues, then the browser goes back to the app | Loading skeleton; expired or unknown request; continue error with retry | `LoadingRegion`, `Skeleton`, `ActivityIndicator`, `ErrorState` |
| `/` | **Account**: Signed in (name, email, Global admin badge); Your apps (logo, name, host, Admin; links to the app); People and access (admins); Sign out; Delete account | Loading skeleton; load error; no apps yet | `ListSection`, `ListRow`, `ListLinkRow`, `Badge`, `Card`, `Dialog`, `TextField`, `FormError` |
| `/admin` | **People**: every person (or the people in your apps) with badges for You, Global admin and each app; edit; remove (global admins) | Loading skeleton; empty; load error; Load more | `PagedListSection`, `FormDialog`, `ConfirmActionButton`, `EmptyState`, `Checkbox` |

The add and edit dialogs have the email (locked once they signed in, and for app admins), Global admin (global admins only, never your own), and one row per app you manage with Access and Admin checkboxes; apps you don't manage are listed as text.

## 6. Configuration and secrets

[`.env.example`](../../.env.example) is the reference.

| Variable | Secret | Value |
| -------- | ------ | ----- |
| `APP_ENV`, `HTTP_ADDR`, `PUBLIC_URL`, `STATIC_DIR`, `COOKIE_DOMAIN`, `COOKIE_SECURE`, `SESSION_TTL`, `VERSION` | No | `PUBLIC_URL=https://auth.tahmid.io`, `COOKIE_DOMAIN=auth.tahmid.io`; `SESSION_TTL` is how long one Google sign-in lasts for every app (default `720h`) |
| `DATABASE_URL` | Yes | Built by the deployment from the `POSTGRES_*` keys omnis writes into `auth-production-secrets` |
| `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET` | Yes | The Google OAuth client, with `https://auth.tahmid.io/auth/google/callback` registered |
| `SECRET_KEY` | Yes | 32 characters, never changed. Seals the apps' keys in `app_keys` and derives the Ed25519 signing key |
| `SSO_CLIENTS` | No | `app=origin` pairs, comma separated; origins must be `https` in production |
| `SSO_GOOGLE_CLIENTS` | No | Apps that get the Google client ID and secret with their key, `cal,eml` |
| `SSO_SERVICE_ACCOUNT_NAMESPACE` | No | Default `production`; app `<app>` is the service account `system:serviceaccount:<namespace>:<app>` |
| `INTERNAL_HTTP_ADDR` | No | Default `:8081`; the in-cluster listener that serves only `GET /internal/app-config`, never routed by the ingress |
| `SSO_DEV_IDENTITIES` | No | Development only: accept `dev:<app>` as an app identity |
| `SSO_EVENTS_CRON` | No | Default `* * * * *`; `off` disables the retry loop (events are still sent at once) |

## 7. Migrations

`000001`–`000008`: the shared tables, copied from the other apps. `000009`: `sessions.auth_session_id`, the same shared-table change every app gets, so the schema matches `shared-schema.json` (auth leaves it `NULL`). `000010_create_app_access`, `000011_create_sso_authorizations`, `000012_create_sso_events`, `000013_create_sso_links`, `000014_create_app_keys`, as in the root plan §3.1. `000015`: the unique index on `oauth_grants (user_id, client_id, resource)`, the shared-table change every app gets. `000016`: `sso_applied_events`, the shared table the apps use to apply each event once (auth leaves it empty).

## 8. Milestones and manual verification

After omnis, k8s-personal and `/try app=auth` (root plan §8):

1. `just auth seed-admin <you>` against production. Open `https://auth.tahmid.io`: Google once, then the Account page with Global admin and no apps.
2. People and access: add yourself to an app and another person to one app as its admin. Sign in as that person: they see People with only that app and can add someone to it, but not change the other apps or remove anyone.
3. `/sso/authorize` with an unknown `client_id`, then with another app's `redirect_uri`: an error page, no redirect.
4. Run `just auth import -dry-run -from …` against the apps' production databases, read the report, then run it for real; People lists everyone with the same apps and admins as before, and a second run reports nothing to do.
5. Once an app runs the switch (root plan §10): sign in to it from a private window (Google, then back in the app), sign in to a second app (no Google screen), sign out in one and check the other is signed out within a minute.
6. `kubectl exec` into an app pod and `curl -H "Authorization: Bearer $(cat /var/run/secrets/tokens/auth)" http://auth.production.svc:8081/internal/app-config`: the app's key; the same path on `https://auth.tahmid.io` is the SPA, and another pod's token is 403. auth's log has `app secrets fetched` with the app and service account, never the values.
7. Stop one app, sign out in auth, and check `auth_pending_events` on `/metrics` is above zero; start it again and check it drops to zero within a few minutes and the app's session is gone.
