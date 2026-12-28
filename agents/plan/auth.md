# Single sign-on with the auth service

cal, eml, fin and sklcreds each run the same sign-in today: their own Google OAuth callback (`https://<app>.tahmid.io/auth/google/callback`), their own `users` allow-list and admins, their own `sessions` table and `<app>_session` cookie, and their own terms acceptance, each in its own database. This plan adds **auth** (`auth.tahmid.io`), a new app in the monorepo that becomes the only place that talks to Google and the only place an admin manages who may use which app. The other apps sign in through it.

This plan spans every app, so it lives in the root `agents/plan/`. The auth app's own plan is [apps/auth/agents/plan/init.md](../../apps/auth/agents/plan/init.md); it owns auth's endpoints, screens, configuration and verification. Each app plan that this one changes is listed in §11.

## 1. Goals

- One Google sign-in for every app. Signing in to one app signs you in to the others without another trip to Google.
- One allow-list and one admin UI, with **per-app access**: a person may use only some apps, and may be an admin of some apps and not others.
- Signing out signs you out of every app on that device. Removing someone's access ends their sessions in that app.
- Nobody is locked out by the migration. Every existing user keeps their data, admins stay admins of the apps they ran, and every MCP client keeps working without reconnecting.
- Every app keeps working when auth is down for anyone who is already signed in.

Not goals: auth is not an OAuth provider for third parties, it does not replace each app's MCP OAuth server, and it does not hold any app data.

## 2. Design

**auth is an OpenID Connect–style authorization server for the four apps, which stay relying parties with their own sessions.**

1. A signed-out user taps **Sign in with Google** in cal. cal's `/auth/google/login` redirects to `https://auth.tahmid.io/sso/authorize` with `client_id=cal`, its registered `redirect_uri`, a random `state` and `nonce`, and a PKCE S256 `code_challenge`. The `state`, `nonce` and verifier stay in cal's short-lived `cal_oauth` cookie, exactly as they did for Google.
2. auth checks `client_id` and that `redirect_uri` is exactly the one registered for cal. If it isn't, auth shows an error page and never redirects.
3. If the browser has an auth session, auth checks that the user has access to cal and redirects straight back to `https://cal.tahmid.io/auth/google/callback` with a one-time `code` (or `error=access_denied`). There is no screen in between.
4. If it has no auth session, auth stores the request and sends the browser to its own Google sign-in. After Google, auth's continue page finishes the request and sends the browser back to cal the same way.
5. cal's callback checks `state` against its cookie and exchanges the code at `POST https://auth.tahmid.io/sso/token` as a **public client** (no client secret), with the PKCE verifier and a **session proof**: before the exchange it generates the session token it is about to set and sends `base64url(sha256("forthepeople-sso-proof:" + token))`; auth stores the proof's hash with the auth session. The response carries the person's Google subject, email, name, whether they are an admin of cal, the auth session ID and the `nonce`, which cal compares with its own.
6. cal finds or creates its local `users` row by email, checks the Google subject as it always has, updates `is_admin`, and creates its own `sessions` row and `cal_session` cookie, now also recording the auth session ID.

From then on cal checks its own session on every request, as it does today. auth is involved only when someone signs in, signs out, or an admin changes access.

### 2.1 Why this design

| Option | Verdict |
| ------ | ------- |
| **auth as an authorization server; apps mint their own sessions (chosen)** | Each app keeps its session table, cookie, terms and every foreign key to `users.id`, so the switch changes only how a session starts. A compromised or buggy app can't read another app's cookie. auth being down blocks new sign-ins only. |
| A parent-domain `.tahmid.io` session cookie that every app validates | Sends one credential to every host under `tahmid.io` (and any future one), so one XSS or a hostile subdomain steals a session for every app. Every app would need auth's database or an introspection call on every request, coupling availability and adding latency, and per-app revocation and per-app admin would still need a second mechanism. Rejected. |
| Apps call auth to introspect every request | Same availability coupling and latency; nothing gained over app-local sessions with back-channel events. Rejected. |
| One shared users database for all apps | Breaks "each app has its own database", forces every app's foreign keys, migrations and deploys onto one database, and still needs per-app access. Rejected. |
| Signed ID tokens for sign-in | The token endpoint answers the claims directly over TLS to the app that holds the PKCE verifier, which gives the same guarantees: one-time 60-second code bound to client, exact redirect URI, verifier and nonce. auth still has an Ed25519 key (derived from its `SECRET_KEY`, published at `/.well-known/jwks.json`), but uses it where a third party must verify offline: back-channel events and MCP access tokens. |
| Client secrets per app | Replaced by public PKCE clients plus the session proof: a stolen code is useless without the verifier, and back-channel calls need a proof only the browser's own session cookie can produce, so no shared secret has to be deployed to five places. |

### 2.2 Cookies, CSRF and redirects

- auth's own session is the shared `session` package: `auth_session`, `HttpOnly`, `Secure`, `SameSite=Strict`, `Domain=auth.tahmid.io`, token stored as a SHA-256 hash. Each app's session is unchanged: `<app>_session` on its own host. No cookie is ever scoped to `.tahmid.io`.
- `SameSite=Strict` works across the flow because `cal.tahmid.io` and `auth.tahmid.io` are the same site. The one cross-site hop is Google's redirect to auth's callback; after it, the continue page finishes with a same-origin `fetch`.
- Login CSRF: an app's callback accepts a code only with the `state` in its own `<app>_oauth` cookie (SameSite=Lax, path-scoped, 10 minutes). Code injection: a code is single use, lives 60 seconds and is bound to `client_id`, the exact redirect URI, the PKCE challenge and the nonce.
- auth's JSON API is cookie-authenticated with `SameSite=Strict` and JSON bodies. `/sso/token`, `/sso/logout` and `/sso/leave` take no cookies and no secrets: token is PKCE-bound, logout and leave need the session proof.
- Open redirects: `/sso/authorize` redirects only to `<client url>/auth/google/callback`, compared byte for byte; `/oauth/authorize` only to a redirect URI the MCP client registered. auth's pages take no return URL: `/consent` and `/connect` carry only a 43-character request token, and the login handler returns only to those two pages.
- Every HTML response keeps `frame-ancestors 'none'` and `X-Frame-Options: DENY`.

### 2.3 Back-channel events

auth tells apps about changes with `POST https://<app>/auth/events`. The body is signed with auth's Ed25519 key (HKDF-SHA256 from `SECRET_KEY`, info `forthepeople auth signing key v1`): headers `SSO-Key-Id` and `SSO-Signature`. Every body carries `id`, `iss` (auth's URL), `app` (the app it is for), `kind` and `issuedAt`. Apps verify against `https://auth.tahmid.io/.well-known/jwks.json` (cached; an unknown key is refetched at most once a minute, and a failed fetch is retried after 5 seconds), refuse an event whose `app` isn't their own client ID or whose `iss` isn't their `SSO_URL` (so an event signed for fin can't be replayed to cal), and accept `issuedAt` within 5 minutes. Each app records the event ID in its `sso_applied_events` table in a transaction held while it applies the change, and commits it only once the change succeeded: a replay after a restart or a duplicate that arrives while the first copy is still being applied is acknowledged without applying it again. IDs are kept 10 minutes (twice the accepted age), after which a replayed body is refused as expired anyway.

| Kind | Body | The app |
| ---- | ---- | ------- |
| `logout` | `sessionId` | Deletes its sessions started from that auth session |
| `access_updated` | `email`, `isAdmin` | Updates the local user's `is_admin` |
| `access_removed` | `email` | Deletes the local user and all of their data, like the old admin **Remove** |

Events are written to an outbox in the same transaction as the change that causes them, delivered once it commits, and retried every minute with backoff until the app answers `2xx`, in order per app. Requests and the retry loop deliver an app's events under one per-app advisory lock, so no row is ever sent twice at once. Leaving an app (`/sso/leave`) sends that app nothing: it deletes the person's data itself once auth answers.

### 2.4 Logout, deletion and rate limits

- **Sign out in an app** deletes that app's session and calls `POST /sso/logout` with the session proof recomputed from the request's cookie. auth finds the link, deletes its session and sends `logout` to every other app on that device. If auth can't be reached, the app's own sign-out still succeeds.
- **Delete account in an app** calls `POST /sso/leave` with the proof; auth removes access to that app (and its MCP grants), then the app deletes its data. If auth is down, nothing is deleted (503). A session with no link (from before the switch) gets 409, "sign out and sign in again"; the cleanup PR removes such sessions anyway.
- **Delete account in auth** removes the person everywhere. The last global admin can't delete themselves.
- **Rate limits**: `/sso/authorize`, `/oauth/authorize` and `/oauth/token` 60 per minute per IP; `/sso/token`, `/sso/logout` and `/sso/leave` 60 per minute per app (`client_id`) and IP, since every app calls them from the cluster's one address; `/oauth/register` 10 per hour.

### 2.5 App keys and identity

No app holds a secret of its own. Each app's 32-byte `SECRET_KEY` (and, for cal and eml, the Google client ID and secret) is kept by auth, encrypted under auth's own `SECRET_KEY` in `app_keys`. At startup an app reads its projected Kubernetes service account token (audience `auth`, `/var/run/secrets/tokens/auth`) and calls `GET http://auth.production.svc:8081/internal/app-config`, retrying with backoff until auth answers, and keeps the key in memory. auth validates the token with a `TokenReview` (audience `auth`), maps `system:serviceaccount:production:<app>` to the app, logs the fetch (app and service account, never values) and answers with `Cache-Control: no-store`. The internal port is never routed by the ingress. `just auth import-key <app>` loads each app's current key once, so existing ciphertext stays readable; an app without a key gets 503 until then; `import-key -generate` gives a brand-new app a random key. In development `SSO_DEV_IDENTITY=true` sends `dev:<app>`, which auth accepts only with `SSO_DEV_IDENTITIES=true` and `APP_ENV=development`.

TokenReview over the cluster's OIDC JWKS: no issuer discovery to expose or trust, and it honours pod and service account deletion at once; it needs `system:auth-delegator` for auth's service account.

### 2.6 MCP

auth is the only OAuth 2.1 authorization server for every app's MCP server and cal's embed resource ([apps/auth/agents/plan/mcp.md](../../apps/auth/agents/plan/mcp.md)). It issues Ed25519-signed JWT access tokens (10 minutes) with `aud` set to the resource; apps verify them offline and find the person by email. Each app's resources and scopes are defined once in `internal/catalog`, imported by the app's `domain` and by auth. Consent (`/connect`) and connected apps (`/apps`) are auth pages. Revoking a grant or someone's access stops refreshes at once; issued access tokens keep working until they expire, at most 10 minutes.

## 3. Data model

### 3.1 auth's database (`auth`)

The shared tables (`users`, `sessions`, `rate_limits`, `push_subscriptions`, the four `oauth_*`, `sso_applied_events`), now used by auth's MCP server, plus:

| Table | Notes |
| ----- | ----- |
| `app_access (user_id, app, is_admin)` | Which apps a person may use, and whether they are its admin |
| `sso_authorizations` | A pending sign-in request (10 minutes) or an issued code (60 seconds) |
| `sso_events` | The back-channel outbox |
| `sso_links (proof_hash, app, session_id, user_id)` | Which app session belongs to which auth session; cascades with the session |
| `app_keys (app, secret_key_ciphertext)` | Each app's `SECRET_KEY`, sealed with additional data `app_keys/<app>/secret_key` |

The apps are configuration: `SSO_CLIENTS=cal=https://cal.tahmid.io,...`.

### 3.2 Every app's database

Shared-table changes, the same migrations in every app and auth: `sessions.auth_session_id` with an index; a unique index on `oauth_grants (user_id, client_id, resource)`; the `sso_applied_events (id, applied_at)` table of applied event IDs (§2.3); later the old `(user_id, client_id)` constraint is dropped. The cleanup DB PR deletes sessions without `auth_session_id` and every row of the apps' `oauth_*` tables (by deleting `oauth_clients`). Nothing else: users, their foreign keys, terms, settings and saved data stay.

## 4. Per-app access and admins

- A person can sign in to an app only with a row in `app_access` for it; global admins too.
- The app's `is_admin` is `app_access.is_admin OR users.is_admin`.
- A **global admin** manages everyone and every app; an **app admin** manages the people of their apps only. Nobody removes their own admin access or deletes themselves from the admin UI.
- Removing someone's access to an app deletes their data in that app and their MCP grants for it.
- Settings → People and access and Settings → MCP open auth through `/auth/admin` and `/auth/apps`. fin keeps its Users page for Plaid and Alpaca setup.

## 5. What stays per app

Terms (`TermsUpdatedAt`, `users.terms_accepted_at`), sessions and their TTL, the middleware, account deletion and the MCP servers themselves. MCP authorization, consent and connected apps move to auth (§2.6).

## 6. Endpoints

| Where | Method and path | Auth | Does |
| ----- | --------------- | ---- | ---- |
| auth | `GET /sso/authorize`, `POST /sso/token` | Session cookie if any; PKCE and proof | Sign-in for an app |
| auth | `POST /sso/logout`, `POST /sso/leave` | Session proof | Sign out everywhere; give up access to the calling app |
| auth | `GET /.well-known/jwks.json` | — | The Ed25519 public key |
| auth | `GET /.well-known/oauth-authorization-server`, `/oauth/authorize`, `POST /oauth/token`, `/oauth/register`, `/oauth/revoke` | — | MCP authorization server |
| auth | `GET/POST /api/oauth/requests/…`, `GET/DELETE /api/oauth/grants…` | Session | Consent and connected apps |
| auth | `GET /api/me`, `DELETE /api/me`, `POST /api/auth/logout`, `/api/sso/requests/…`, `/api/admin/users…` | Session | Account, continue page, people and access |
| auth internal `:8081` | `GET /internal/app-config` | Service account token | The app's `SECRET_KEY` (and Google client) |
| every app | `GET /auth/google/login`, `/auth/google/callback` | — | Through auth instead of Google |
| every app | `POST /auth/events` | Ed25519 signature | §2.3 |
| every app | `GET /auth/admin`, `/auth/apps` | — | Redirect to auth |
| every app | `GET /.well-known/oauth-protected-resource/mcp` (cal also `/api/embeds`) | — | Names auth as the authorization server |
| every app | removed | | `/oauth/*`, `/.well-known/oauth-authorization-server`, `/api/oauth/*`, the allow-list API (fin keeps its Users page) |

## 7. Configuration

| Where | Variable | Secret | Value |
| ----- | -------- | ------ | ----- |
| auth | `DATABASE_URL` | Yes | From the `POSTGRES_*` keys omnis writes |
| auth | `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET` | Yes | The one Google OAuth client |
| auth | `SECRET_KEY` | Yes | 32 characters, never changed: seals `app_keys`, derives the signing key |
| auth | `SSO_CLIENTS` | No | `cal=https://cal.tahmid.io,eml=https://eml.tahmid.io,fin=https://fin.tahmid.io,sklcreds=https://sklcreds.tahmid.io` |
| auth | `SSO_GOOGLE_CLIENTS` | No | `cal,eml` |
| auth | `SSO_SERVICE_ACCOUNT_NAMESPACE`, `INTERNAL_HTTP_ADDR` | No | Defaults `production`, `:8081` |
| auth | `MCP_ACCESS_TOKEN_TTL`, `MCP_REFRESH_TOKEN_TTL`, `MCP_GRANT_MAX_AGE` | No | Defaults `10m`, `720h`, `2160h` |
| every app | `DATABASE_URL` | Yes | From the `POSTGRES_*` keys omnis writes, the only secret left |
| every app | `SSO_URL` | No | Default `https://auth.tahmid.io`; set only to override |
| every app | `SSO_INTERNAL_URL`, `SSO_IDENTITY_TOKEN_FILE` | No | Defaults `http://auth.production.svc:8081`, `/var/run/secrets/tokens/auth` |
| every app | removed | | `SECRET_KEY`, `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET`, `MCP_ACCESS_TOKEN_TTL`, `MCP_REFRESH_TOKEN_TTL`, `MCP_GRANT_MAX_AGE` |

## 8. Migration and pull requests

| # | Pull request | Kind | Contents | Merge when |
| - | ------------ | ---- | -------- | ---------- |
| 1 | Plan | Docs | This file | Reviewed |
| 2 | CI | CI | The data-preservation check (`-- data-change: <reason>`), `shared-schema.json` allowed in DB PRs, scripts tests in CI | Reviewed |
| 3 | DB | DB | `sessions.auth_session_id`, the `oauth_grants` per-resource index and `sso_applied_events` in every app | After 2, `/try` and merge per app |
| 4 | auth | App | `apps/auth` with migrations 1–16, seed, import, import-key | After 3 and the infra (§9) |
| 5 | Switch | App | Sign-in through auth, app keys from auth, signed events | After 4 is live and every key is imported |
| 6 | MCP | App | auth as the only MCP authorization server, `internal/catalog`, consent and connected apps in auth | After 5; release auth first, then each app |
| 7 | Cleanup | DB | Delete unlinked sessions and the apps' `oauth_*` rows; drop the old grants constraint (auth 17) | After 6 is live in every app |
| 8 | Move oauthserver | App | `internal/oauthserver` → `apps/auth/internal/oauthserver` | After 7 |

Order of operations:

1. Merge 1 and 2, then 3 per app.
2. Infra for auth (§9). `/try app=auth` on 4, `just auth seed-admin <email>`, check `auth.tahmid.io`.
3. `just auth import -dry-run`, then for real (§8.1). `just auth import-key <app>` with each app's current `SECRET_KEY` (from its `secrets.yaml`), for all four.
4. Give every app its `ServiceAccount` and projected token (§9). `/try` 5 per app, starting with sklcreds; check §10. Merge 5.
5. Remove `SECRET_KEY` and `GOOGLE_*` from the apps' secrets once 5 runs everywhere.
6. Release 6: auth first, then each app. Merge 7, then 8.
7. Remove the four old `https://<app>.tahmid.io/auth/google/callback` redirect URIs from the Google client.

### 8.1 Import

`just auth import -from cal=<url> …` reads each app's `users` and creates one central user per lowercase email with `app_access` for every app the email was in, with that app's `is_admin`. It never removes anything; conflicting Google subjects are reported and skipped; `-dry-run` prints the plan. Nobody becomes a global admin through the import.

### 8.2 What breaks once, and what never does

- **Everyone signs in once more** per device after the cleanup PR (unlinked sessions are deleted). Google once, then one tap for every other app.
- **Every MCP connection reconnects once** when an app releases PR 6: old tokens are unknown, the client gets 401 pointing at the app's metadata, which now names auth, and the person approves again on auth's `/connect`. Clients that don't follow the MCP authorization spec must be removed and added again.
- Until PR 7 is deployed, the same AI client can connect to only one app: approving a second app answers 409 and asks to disconnect the first on `/apps`.
- **No user data is lost**: users and everything keyed to them, events, mail, fin data, sklcreds logins, settings, terms and admin flags stay. Encrypted data stays readable because each app's existing key is imported into auth before the switch.

## 9. Infra follow-ups

Outside this repository, done by tahminator; nothing in omnis or k8s-personal changes from this work.

- **omnis**: a `tahmid.io` A record `auth` → `K8S_IP_ADDR`; `DATABASES["auth"]` owned by `forthepeople-sa`, and `auth` in its `manifests`, which writes `base/production/auth/secrets.yaml`.
- **auth's secrets** (`auth-production-secrets`): the `POSTGRES_*` keys from omnis, `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET`, `SECRET_KEY`. Nothing else.
- **auth's deployment** (`base/production/auth/`: certificate, deployment, ingress, kustomization, monitor, service; `environments/production/auth/`): `PUBLIC_URL=https://auth.tahmid.io`, `COOKIE_DOMAIN=auth.tahmid.io`, `SSO_CLIENTS`, `SSO_GOOGLE_CLIENTS=cal,eml`. The Service exposes `8080` (http, behind the ingress) and `8081` (`internal`, cluster only; the ingress never routes it). The ingress blocks `/healthz`, `/readyz`, `/metrics`.
- **RBAC**: a `ServiceAccount` `auth` in `production` for auth's pod, and a `ClusterRoleBinding` from `system:auth-delegator` to it, so it can create `TokenReview`s.
- **Every app**: a `ServiceAccount` named after the app in `production`, `serviceAccountName: <app>` on its deployment, and a projected volume `serviceAccountToken` with `audience: auth` and `expirationSeconds: 600` mounted at `/var/run/secrets/tokens/auth`. Its env needs nothing new (`SSO_URL` defaults to `https://auth.tahmid.io`); its secrets shrink to the `POSTGRES_*` keys from omnis.
- **Internal listener**: plain HTTP inside the cluster for now; a NetworkPolicy lets only the app pods reach auth's port `8081`, and the projected tokens live 600 seconds.
- **Startup dependency**: the deployments use `strategy: Recreate`. An app that starts while auth is down retries the key fetch with backoff (1, 2, 4 … seconds, up to 30 seconds apart). Its listener starts before the fetch: `/healthz` answers 200 at once, so a liveness probe on it never restarts a waiting pod, while `/readyz` and every app route answer 503 until the key arrives. Restart auth first, and expect apps to wait during an auth outage at start.
- **Google OAuth client**: register `https://auth.tahmid.io/auth/google/callback` (sign-in, the only sign-in callback) and keep `https://cal.tahmid.io/accounts/google/callback` and `https://eml.tahmid.io/mailboxes/google/callback` (account linking, still with the same client). Remove the four `https://<app>.tahmid.io/auth/google/callback` after PR 5.

## 10. Rollout checks and rollback

After `/try` of PR 5 and 6 for an app:

1. Private window: sign in (Google once), open another switched app (one tap). Sign out in one: the others on this device sign out within a minute.
2. An account without access sees the app's login error.
3. Remove someone's access in auth: their data in the app is gone and their session ends.
4. The app starts with only `DATABASE_URL`: its log shows the key fetch succeeded, auth's log shows `app secrets fetched` for it, and existing encrypted data (cal accounts, eml mailboxes, fin connections, sklcreds logins) still opens.
5. MCP: connect Claude to the app through auth's `/connect`, connect the same Claude to a second app (after PR 7), call a tool in each, revoke one on auth's `/apps` and see it stop within 10 minutes.
6. Delete an account in the app: data gone, access gone in auth, other apps keep working.

Rollback: `/revert app=<app>` before the cleanup PR restores the previous image with its sessions and MCP tokens; its `SECRET_KEY` must still be in the app's secrets until step 5 of §8. After PR 7 a revert works but users sign in and reconnect MCP clients again; rolling the schema back is a new forward DB PR.

## 11. Plans this changes

- Each app's `init.md` sign-in, allow-list, admin and MCP sections; fin's onboarding and account-deletion plans; the shared [ci-cd.md](ci-cd.md) §12.
- [STYLEGUIDE.md](../../STYLEGUIDE.md): sign-in through auth, app keys from auth, the data-preservation rule, auth as the MCP authorization server.
