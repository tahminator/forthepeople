# auth Style Guide

Follow the repository [STYLEGUIDE.md](../../STYLEGUIDE.md) for everything shared by the apps. This guide adds only auth's own rules, collected from [agents/plan/init.md](agents/plan/init.md) and the root [agents/plan/auth.md](../../agents/plan/auth.md). Paths are relative to `apps/auth` unless they start with `internal/` at the repository root, `packages/` or `tools/`.

## Go backend

- auth is the only app that talks to Google for sign-in. The other apps sign in through it with the shared `identity.SSO` provider; never add a second way in.
- The apps are configuration (`SSO_CLIENTS`), not rows, and public clients: no client secrets anywhere. A client's redirect URI is always `<url>/auth/google/callback` and its events URL `<url>/auth/events`; compare redirect URIs byte for byte and never redirect anywhere else.
- Who may change what is decided in `internal/service/access_rules.go` and nowhere else: global admins change everything, an app admin changes only access to the apps they administer, and nobody removes their own admin access. Handlers never check roles themselves.
- Every change an app must hear about (sign-out, access removed, admin changed) writes its outbox rows in the same transaction as the change (`MemberRepository.Apply`, `Remove`, or `EventService.Publish` for sign-out) and delivers them only after the commit, with `EventService.Deliver`. Never send an event outside the per-app advisory lock in `EventRepository.Deliver`.
- Services take `now func() time.Time`, and scheduled delivery is tested through `EventService.RunOnce`.

## Security and operations

- App keys and the Google client secret are `secret.String`. `tools/secretguard` allows `Reveal()` in auth only in `internal/service` (to seal app keys) and `internal/handler` (the internal app-config response), and `*Ciphertext` fields in `internal/domain`, `internal/repository` and `internal/service`.
- `GET /internal/app-config` is registered only on the internal mux (`INTERNAL_HTTP_ADDR`); never add it to the public mux. Log who fetched it, never what.
- Events are signed with the Ed25519 key derived from `SECRET_KEY` (`notify.SigningKey`); never add a shared secret to an app.
- `/sso/authorize` answers an unknown client or redirect URI with an error page, never a redirect. Codes live 60 seconds, are single-use and are stored only as SHA-256 hashes; pending requests live 10 minutes.
- depguard (`auth-*` rules in the root `.golangci.yml`): `internal/handler` and `internal/server` never import encryption, pgkit, pgx, `internal/repository/postgres`, `internal/notify` or `internal/kube` (their tests may); repositories never import service or notify; `internal/notify` and `internal/kube` never import repository or service.

## Frontend

- auth is a plain web app, not an installable PWA: no service worker, install gate or update prompt (`defineAppConfig({ pwa: false })`), and it doesn't use `@forthepeople/platform`, whose pages are typed against the apps' API. It builds its screens from `@forthepeople/ui` with its own API client in `src/lib/api`.
- auth's pages take no return URL. The continue page (`/consent`) and the MCP consent page (`/connect`) carry only a 43-character request token; signing in from them uses `/auth/google/login?consent=` or `?connect=`, and the session package only returns to those two pages.
- The MCP consent copy for every app lives in `src/lib/app-consent.ts`, keyed by app. A new app with MCP adds its entry there; its resources and scopes come from `internal/catalog`, which the app's `domain` scopes and auth both compile from.
