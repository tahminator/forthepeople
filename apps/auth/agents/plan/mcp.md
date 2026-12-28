# auth: the MCP authorization server

auth becomes the only OAuth 2.1 authorization server for every app's MCP server and for cal's embed resource. The apps keep serving `/mcp` (and cal `/api/embeds`) as protected resources, but no longer issue, store or look up tokens. The root plan is [auth.md](../../../../agents/plan/auth.md) §2.6.

## 1. Why one authorization server

- One consent page and one list of connected apps for every app, next to People and access.
- Removing someone's access to an app in auth also ends their MCP connections to it, without a back-channel call.
- No app keeps OAuth clients, grants or refresh tokens, so the apps hold no long-lived bearer credentials.
- The cost: apps trust an access token until it expires. Access tokens live 10 minutes (`MCP_ACCESS_TOKEN_TTL`), so revoking a grant, removing access or deleting someone takes effect within 10 minutes; refreshes stop at once.

## 2. Resources and scopes

The shared `internal/catalog` package lists each app's resources, relative to the app's `SSO_CLIENTS` origin. Each app's `domain` scope constants and `Scopes()` are defined from it, and auth builds its resources from it, so both sides compile from one source; each app's `TestAdvertisedResourcesMatchAuthsCatalog` fails if what it advertises differs:

| App | Resource | Scopes | Required |
| --- | -------- | ------ | -------- |
| cal | `/mcp` | `cal:read`, `cal:draft`, `cal:write` | `cal:read` |
| cal | `/api/embeds` | `cal:embed` | `cal:embed` |
| eml | `/mcp` | `eml:read`, `eml:draft`, `eml:send`, `eml:organize` | `eml:read` |
| fin | `/mcp` | `fin:read`, `fin:sync`, `fin:write` | `fin:read` |
| sklcreds | `/mcp` | `sklcreds:read` | `sklcreds:read` |

Scopes are prefixed with the app, so one catalog holds them all. A request without `resource` (RFC 8707) gets the resource whose scopes include every requested scope; without either, `invalid_target`.

## 3. Protocol

`internal/oauthserver` (shared code until the cleanup, then moved to `apps/auth/internal/oauthserver`, its only user) serves, on auth's origin:

- `GET /.well-known/oauth-authorization-server` (and `/.well-known/openid-configuration`): issuer `https://auth.tahmid.io`, every scope.
- `GET /oauth/authorize`: as before (client ID metadata documents or registered clients, PKCE S256, exact redirect URI), then `303` to `/connect?request=<43 characters>`.
- `POST /oauth/token`: authorization code and refresh token grants. Before issuing, auth checks the person still has access to the resource's app (`OAuthMembers`); if not, it deletes the grant and answers `invalid_grant`.
- `POST /oauth/register` (RFC 7591) and `POST /oauth/revoke` (RFC 7009).

Grants are unique per person, client and resource (`oauth_grants (user_id, client_id, resource)`), so one MCP client can connect to several apps.

### 3.1 Access tokens

A JWT (`typ: at+jwt`, `alg: EdDSA`, RFC 9068 shape) signed with auth's Ed25519 key, the one derived from `SECRET_KEY` with HKDF that also signs events and is published at `/.well-known/jwks.json` (`kid` = the first 8 bytes of the public key's SHA-256):

```json
{ "iss": "https://auth.tahmid.io", "sub": "<auth user id>", "aud": "https://cal.tahmid.io/mcp", "email": "…", "name": "…", "client_id": "…", "grant_id": "…", "scope": "cal:read cal:draft", "jti": "…", "iat": 0, "exp": 0 }
```

Access tokens are not stored. Refresh tokens stay opaque, single use and rotated, stored hashed in auth's `oauth_tokens`; reuse revokes the grant.

### 3.2 What the apps do

- Serve `GET /.well-known/oauth-protected-resource/mcp` (cal also `/.well-known/oauth-protected-resource/api/embeds`) with `authorization_servers: ["<SSO_URL>"]` (`mcpkit.RegisterResources`).
- On every MCP call, `session.ResourceVerifier` checks the token offline: the signature against auth's JWKS (fetched from `SSO_URL`, cached, refetched at most once a minute for an unknown `kid`), `iss` = `SSO_URL`, `aud` = the resource URL, `exp` (30 seconds of clock skew). It finds the local person by `email`; someone who never signed in to the app gets `403` asking them to sign in and accept the terms, the same message as for unaccepted terms.
- Scopes outside the app's catalog are dropped; the grant ID keys the per-connection rate limit.

## 4. Frontend

| Route | Screen | States |
| ----- | ------ | ------ |
| `/connect?request=` | "<client> wants to access <app>" with the app's logo, a Verified or Unverified badge, the app's scopes (the required one checked and locked, the optional ones with their defaults), what it can't do, the data notice, where you return; **Deny** and **Approve** | Nothing to approve; signed out (**Sign in with Google**, back here through `?connect=`); expired request; not one of your apps; load errors with retry |
| `/apps` | **Connected apps**: each of your apps' MCP server URL with a copy button and how to add it to Claude; every connection with the client, the app, its access summary, when it was connected and last used, and **Revoke** | Loading skeleton; no connections; load error; Load more |

The Account page links to Connected apps. The copy per app (scope titles, limits, data notice) moves from each app's `app-config.tsx` to `src/lib/app-consent.ts`. In the apps, Settings → MCP opens `/auth/apps`, which redirects to auth.

## 5. Configuration

| Variable | Default | Value |
| -------- | ------- | ----- |
| `MCP_ACCESS_TOKEN_TTL` | `10m` | At most `1h`; how long a revoked connection can keep working |
| `MCP_REFRESH_TOKEN_TTL` | `720h` | |
| `MCP_GRANT_MAX_AGE` | `2160h` | |

The apps drop `MCP_ACCESS_TOKEN_TTL`, `MCP_REFRESH_TOKEN_TTL` and `MCP_GRANT_MAX_AGE`; `MCP_ENABLED` and `MCP_ALLOWED_ORIGINS` stay.

## 6. The switch

Every MCP client connected to an app stops working once that app runs this change: its old opaque tokens are unknown to the verifier, so it gets `401` with `resource_metadata` pointing at the app's metadata, which now names auth. Clients that follow the MCP authorization spec re-discover and ask the person to approve again on auth's `/connect`; others need to be removed and added again. The apps' `oauth_*` rows are deleted afterwards in a DB PR (root plan §7).

## 7. Manual verification

1. `curl https://cal.tahmid.io/.well-known/oauth-protected-resource/mcp`: `authorization_servers` is `["https://auth.tahmid.io"]`; `https://cal.tahmid.io/.well-known/oauth-authorization-server` is 404.
2. Add cal as a custom connector in Claude: the browser opens `auth.tahmid.io/connect`, shows cal's logo and scopes; Approve; Claude lists cal's tools and a call works.
3. Connect the same Claude to fin: a second row on auth's `/apps`, and cal still works.
4. Revoke the cal row: within 10 minutes the next call fails with 401 and Claude asks to connect again.
5. Remove someone's cal access in People: their cal connection disappears from `/apps` and stops within 10 minutes; their fin connection keeps working.
6. Call `/mcp` on fin with a cal token: 401.
