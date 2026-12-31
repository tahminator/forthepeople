# AGENTS.md

forthepeople is one repository for five self-hosted PWAs: [cal](apps/cal) (calendar), [eml](apps/eml) (email), [fin](apps/fin) (personal finance), [sklcreds](apps/sklcreds) (school logins for AI assistants) and [spot](apps/spot) (Spotify client). They share one Go module (`github.com/tahminator/forthepeople`), one pnpm workspace, one design language and one CI/CD, but each app has its own database, migrations, Docker image, release tags and production deployment.

spot also ships as a Mac and Windows app: the same frontend in a [Wails](https://v3.wails.io/) window, built from `apps/spot/cmd/desktop`.

## Read first

- [STYLEGUIDE.md](STYLEGUIDE.md): the engineering conventions and hard rules every app follows (no comments, natural blank lines, layering, secret handling, shared design language, lint, tests, database changes, CI/CD). Follow it for every change.
- The AGENTS.md of each app you touch, which links its own style guide and plans:
  - [apps/cal/AGENTS.md](apps/cal/AGENTS.md)
  - [apps/eml/AGENTS.md](apps/eml/AGENTS.md)
  - [apps/fin/AGENTS.md](apps/fin/AGENTS.md)
  - [apps/sklcreds/AGENTS.md](apps/sklcreds/AGENTS.md)
  - [apps/spot/AGENTS.md](apps/spot/AGENTS.md)
- The app's plans in `apps/<app>/agents/plan/`, the source of truth for behavior, endpoints, configuration and deployment. The CI/CD contract for every app is [agents/plan/ci-cd.md](agents/plan/ci-cd.md) §12 (cal's, eml's, sklcreds' and spot's `ci-cd.md` and fin's `init.md` §12 point to it), and the PR slash commands are in [.agents/skills/pr-slash-commands/SKILL.md](.agents/skills/pr-slash-commands/SKILL.md).
- [.agents/skills/new-app/SKILL.md](.agents/skills/new-app/SKILL.md) when adding a new app: the whole process, from its subdomain and database to testing it in production.

## Layout

```
.
├── apps/
│   └── <app>/                 cal, eml, fin, sklcreds or spot
│       ├── *.go               package main: main.go, serve.go (wiring), openapi.go
│       ├── internal/          app code: config, domain, handler, service, repository, server, metrics, mcpserver, providers
│       ├── cmd/               app-only commands (fin: sandbox-reset-login)
│       ├── db/                the app's golang-migrate migrations; db/seed/ holds local sample data
│       ├── js/                the app's Vite + React PWA (src/app routes, src/components, src/lib, server-paths.ts, app-config.tsx, sw.ts)
│       ├── infra/             Dockerfile (built from the repo root) and compose.yaml for local Postgres
│       ├── agents/plan/       the app's plans
│       ├── Justfile           the app's recipes, run as `just <app> <recipe>`
│       └── README.md, AGENTS.md, STYLEGUIDE.md
├── internal/                  shared Go
│   ├── users, session, oauthserver, pushsub, ratelimit   vertical feature slices: models, stores, pgx repositories, services, handlers
│   ├── httpkit, pgkit, schedule, token                   plumbing: API setup, paging, problems, SPA, ops endpoints; Postgres; cron loops; tokens
│   ├── errs                                              shared sentinel errors
│   ├── oauth, identity, encryption, secret, push, envconfig, telemetry, mcpkit   leaf libraries
├── cmd/seed/                  allow an email to sign in (`just <app> seed`, `seed-admin`)
├── tools/                     nocomments, secretguard, bccguard (Go lint tools run by `just lint-go`)
├── packages/
│   ├── ui/                    @forthepeople/ui: API-agnostic components, hooks, src/theme.css
│   ├── platform/              @forthepeople/platform: API client, shared queries, pages (settings, notifications, account, admin, MCP apps, consent, terms, install), query cache, service worker, server paths, AppConfig
│   └── config/                tsconfig, oxlint config and the `ftp` plugin (lint/), oxfmt, Vite (vite.ts)
├── .github/                   one CI/CD for all apps (workflows, composite actions, Bun scripts)
├── .golangci.yml              Go lint for the whole module
├── Justfile                   repo-wide recipes, and `mod` entries for each app
└── go.mod, package.json, pnpm-workspace.yaml
```

## Shared or app code

Put code in `internal/` or `packages/` only when every app needs the same behavior and nothing app-specific leaks into it. Otherwise it stays in the app, even when two apps look alike today.

- Shared code never names an app or its concepts: no calendars, mailboxes, Plaid, embeds or app scopes. `internal/` and `packages/` never import app code; `@forthepeople/platform` reaches each app's generated API types only through the `@app/api-schema` alias, which every app points at its own `schema.gen.ts`.
- These always stay in the app: the terms date (`domain.TermsUpdatedAt`), OAuth and MCP scopes, protected OAuth resources (`internal/server/oauth.go`, such as cal's embed resource), telemetry route groups, error mappings (`handler/errors.go`, `mcpserver/registry.go`), the app's server paths (`js/src/server-paths.ts`), the app's settings rows and groups, its `AppConfig` (`js/src/app-config.tsx`) and its terms text.
- Shared pieces take app specifics as parameters: `session.RequireTerms(api, app, termsUpdatedAt)`, `oauthserver.Config.Resources`, `httpkit.RouteGrouper(authPrefixes...)`, `mcpkit.Call.MapError`, `SettingsLayout` groups, `serverPathPatterns(appPaths)`, `registerAppServiceWorker({ serverPaths, extraRoutes })`.
- In the frontend, `@forthepeople/ui` holds components with no API knowledge, and `@forthepeople/platform` holds features that call the shared API. Lint forbids ui from importing platform, React Query, OpenAPI or the API schema.
- A change to shared code affects every app that depends on it: CI runs each one (see [Commands](#commands) to run the same checks locally).

## Commands

Run from the repository root. `just --list --list-submodules` lists every recipe.

```sh
just install                 # Go modules and JS dependencies
just gen                     # openapi.json and TypeScript API types for every app
just lint [app]              # lint-go and lint-js, for everything or one app plus the shared code it uses
just lint-go [app]           # golangci-lint, nocomments, secretguard and bccguard
just lint-js [app]           # codegen for every app (platform types check against every app), then typecheck, oxlint and oxfmt --check
just fmt-check-go [app]      # Go formatting without changing files
just fmt                     # format Go and JS
just fix                     # apply lint autofixes
just test [app]              # go test -race
just cover                   # tests with a coverage report
just outdated                # outdated Go and JS dependencies

just <app> dev               # Postgres, migrations, codegen, API and web (add --no-db to skip Postgres)
just <app> db | db-stop      # local Postgres from apps/<app>/infra/compose.yaml
just <app> migrate | migrate-down [n] | migrate-version
just <app> migration <name>  # new numbered migration pair in apps/<app>/db
just <app> seed <email> | seed-admin <email> | seed-dev <email>
just <app> gen | build | docker-build | vapid-keys
just fin sandbox-reset-login <connection_id>
```

Each app recipe loads `apps/<app>/.env`. For one JS package, `pnpm --dir apps/<app>/js check` or `pnpm --dir packages/<package> check`. The `@forthepeople/platform` typecheck needs every app's `schema.gen.ts`, so run `just gen` first. The CI scripts are checked with `bun run test` in `.github/scripts`, and workflows with `actionlint`.

## Pull requests

- Fill in [.github/pull_request_template.md](.github/pull_request_template.md): summary, testing, and mobile screenshots.
- Database migrations go in DB-only PRs (any number of migrations, nothing outside `apps/*/db/` except `shared-schema.json` for a shared-table change), merged before the app PR that uses them. Keep at most one open DB PR per app. Follow [Database changes](STYLEGUIDE.md#database-changes); CI fails a PR that mixes migrations with other files, collides on a migration number, or adds a migration that deletes or rewrites data without a `-- data-change: <reason>` line (CI prints the reason).
- A PR that adds or changes UI must embed mobile screenshots of every new or changed screen, dialog, and state (loading, empty, and error included when they changed), in each app it changes. A PR without them is not ready for review. Write "No UI changes" when nothing visible changed. A change to `packages/ui` or `packages/platform` changes every app that renders it.
- Capture them in a real browser (such as Playwright) at a 390x844 viewport with `deviceScaleFactor: 2`, once with `colorScheme: "light"` and once with `colorScheme: "dark"`. Mock the API when there is no backend with data.
- Never commit PR screenshots, not even temporarily: they stay in git history. The only committed screenshots are README screenshots taken with demo data, such as `apps/fin/screenshots/`. Upload each PNG the way the web editor does and embed the returned `https://github.com/user-attachments/assets/...` URL:

  ```sh
  curl -sS -X POST \
    "https://uploads.github.com/user-attachments/assets?name=home-light.png&content_type=image/png&repository_id=$(gh api repos/tahminator/forthepeople --jq .id)" \
    -H "Authorization: Bearer $(gh auth token)" -H "Accept: application/json" \
    --data-binary @home-light.png
  ```

  The endpoint is undocumented and may change. If it fails, or your environment can't reach it, share the screenshots where the requester can see them, such as the chat or thread that asked for the PR, and say in the PR's Mobile screenshots section where they are.

- `/try app=<app>` deploys the PR's image of one app to production and `/revert app=<app>` rolls it back. Without `app=`, the command works only when the PR affects exactly one app.

## Shared tables

`users` (its core columns `id`, `email`, `google_sub`, `name`, `is_admin`, `terms_accepted_at`, `created_at`), `sessions`, `rate_limits`, `push_subscriptions`, `oauth_clients`, `oauth_grants`, `oauth_authorizations` and `oauth_tokens` are read and written by shared Go code, so they must have the same schema in every app's database.

- Change a shared table only through coordinated migrations in every app: the same change, one new migration in each `apps/<app>/db`, in one DB PR, deployed to every app before any code uses it.
- CI's migration test compares each app's migrated shared tables with [`.github/scripts/src/test/migrations/shared-schema.json`](.github/scripts/src/test/migrations/shared-schema.json) and fails on any difference. After an intended change, regenerate the snapshot with `bun run .github/scripts/src/test/migrations --app <app> --updateSharedSchema` (it needs Docker for its local Postgres) and commit it with the migrations.
- App-specific columns on `users` (such as cal's and eml's extra columns) and app tables are not part of the snapshot.
