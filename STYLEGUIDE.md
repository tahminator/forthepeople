# forthepeople Style Guide

These are the engineering conventions and technical constraints shared by auth, cal, eml, fin and sklcreds. Each app's style guide ([auth](apps/auth/STYLEGUIDE.md), [cal](apps/cal/STYLEGUIDE.md), [eml](apps/eml/STYLEGUIDE.md), [fin](apps/fin/STYLEGUIDE.md), [sklcreds](apps/sklcreds/STYLEGUIDE.md)) adds only the rules specific to that app. The plans under `apps/<app>/agents/plan/` remain the source for feature behavior, endpoint details, milestones, and deployment configuration. These conventions describe the intended design; they do not imply every part is already implemented.

Paths below are relative to the repository root. `apps/<app>/...` means each app's copy; bare `internal/...` and `packages/...` are the shared code.

## General

- Keep implementations simple and group related behavior by resource or responsibility.
- Share code only when every app needs the same behavior and nothing app-specific leaks in; see "Shared or app code" in [AGENTS.md](AGENTS.md#shared-or-app-code).
- Use natural blank lines between logical blocks in every written file, including Go, TypeScript, SQL, Justfiles, Dockerfiles, YAML, and env files. Separate declaration blocks, independent groups of statements, functions and types; put a blank line before a return following other logic. In Go, keep `value, err := f()` immediately adjacent to its error check.
- Do not write comments in code or configuration. Go permits `//go:` directives; the `SECRET_KEY` generation hint in auth's `.env.example` and the `-- data-change: <reason>` line in a migration (see [Database changes](#database-changes)) are the only other exceptions. Use Justfile `[doc()]` attributes instead of comments. Generated frontend files are excluded from the comment rule. In `.github`, comments are limited to the version next to a pinned action SHA and the reason behind a setting that is not obvious.
- Split types with more than a couple of small methods into sibling files. Move DTOs into a sibling such as `account_types.go` when they make a handler file longer than a screen.
- Add dependencies at their latest version when scaffolding; use the repository's pinned versions and lockfiles thereafter. Use `just outdated` to inspect drift.

## Go backend

### Structure and dependencies

- Use Go, `net/http` ServeMux patterns, `log/slog`, and huma with the `humago` adapter. Wire dependencies explicitly with constructors in each app's `serve.go`; do not introduce a dependency-injection framework.
- One Go module, `github.com/tahminator/forthepeople`. Each app is `package main` in `apps/<app>` with its code in `apps/<app>/internal`. Shared Go lives in root `internal/`:
  - feature slices that own their models, stores, pgx repositories, services and handlers: `users`, `session`, `oauthserver`, `pushsub`, `ratelimit`;
  - plumbing: `httpkit` (API setup, `Problem`, paging, SPA, ops endpoints, `Run`), `pgkit` (pool, `NotFound`, `Conflict`, `Count`), `schedule` (cron loops), `token`;
  - leaf libraries that import none of the above: `errs`, `oauth`, `identity`, `encryption`, `secret`, `push`, `envconfig`, `telemetry`, and `mcpkit`.
- Keep an app's domain types, string enums, and app sentinel errors in `apps/<app>/internal/domain`. Domain types have no JSON tags. Shared sentinels (`ErrNotFound`, `ErrNotAllowed`, `ErrConflict`, `ErrReauthRequired`, `ErrUnavailable`, `ErrThrottled` and the rest) live in `internal/errs`; app errors wrap them. Define repository interfaces in `internal/repository` and pgx implementations with raw SQL in `internal/repository/postgres`, inside each app.
- Handlers may depend on repository interfaces and concrete services. Services depend on interfaces for repositories, providers, and identity. Read-only endpoints may use repositories directly rather than adding pass-through services.
- Keep sign-in details behind `IdentityProvider` (`internal/identity`) and each provider's details behind the app's provider interface. Providers accept decrypted secrets as `secret.String`; encryption belongs to the service layer.
- Group each resource's HTTP operations in a handler with `Register(api huma.API)`. List all of an app's routes centrally in `apps/<app>/internal/server/routes.go`; shared slices expose `RegisterRoutes` for it to call.
- Keep API DTOs in the handler package, separate from domain types, with JSON and huma documentation and enum tags. Map explicitly so internal fields such as tokens and cursors cannot leak.
- Represent domain enums as named string types with constants and `Valid()`; expose their values with huma `enum` tags. Map sentinel errors to HTTP errors at the handler boundary: each app's `handler/errors.go` handles its own errors, then delegates to the shared mapping. MCP tools do the same in `mcpserver/registry.go` through `mcpkit.Call.MapError`.
- Configuration is handwritten in each app's `config.NewFromEnv()` with the shared `envconfig.Reader` and `envconfig.Base`, with defaults, aggregated errors, and cross-field validation. Do not add an env library or app config tests.
- App concepts stay in the app: the terms date, scopes, OAuth protected resources, telemetry route groups and error mappings are declared in `apps/<app>/internal` and passed to shared code as parameters.

### API and persistence

- Use offset pagination: `page` is 1-based, `pageSize` defaults to 25 and is capped at 100. Return `httpkit.Page[T]` with `items`, `page`, `pageSize`, `total`, and `hasNext`; `items` must be an empty array rather than null.
- Generate the OpenAPI document from huma (`go run ./apps/<app> openapi`) without requiring a database or environment. Generate frontend types from that document; do not commit generated `openapi.json` or `schema.gen.ts`.
- Enforce user-data tenancy in SQL: repository methods that access user-owned data take a user ID and filter on it. Translate `pgx.ErrNoRows` to `errs.ErrNotFound` with `pgkit.NotFound`.
- Use Postgres `uuid DEFAULT uuidv7()` for IDs. Store enums in `text` columns without `CHECK` constraints.
- Store provider identifiers as opaque `text` and compare them only for equality. Store timestamps as `timestamptz` in UTC. Store email addresses as given and compare them with `lower()`.
- Use raw SQL constants near the methods that execute them. Use `pgx.CollectRows` and `pgx.RowToStructByName` with `db` tags where appropriate. Use separate readable page and count queries for lists.
- Format SQL with uppercase keywords, one column per line, aligned types in table definitions, explicit `AS` aliases, and trailing semicolons. Apply the same style in migrations and Go SQL strings.
- Use sequential golang-migrate migrations in `apps/<app>/db`, one table per migration, with matching up and down files, shipped as described in [Database changes](#database-changes). Run migrations explicitly through the CLI or `just <app> migrate`, never from the application at startup. Do not use database transactions unless the app's plan calls for one; sync writes are idempotent and each sync cursor is saved last.

### Security and operations

- Sign in through [auth](apps/auth/README.md) ([agents/plan/auth.md](agents/plan/auth.md)): it alone authenticates with Google OIDC and PKCE and holds the allow-list with per-app access and admins. Every other app is its client through `identity.SSO` (authorization code with PKCE, then a back-channel token exchange), provisions its local `users` row from the claims, mirrors `is_admin`, and keeps its own sessions; it never manages the allow-list itself. Use random session tokens, store only their SHA-256 hashes, and keep session cookies `HttpOnly`, `Secure`, and `SameSite=Strict`; the short-lived OAuth callback cookie uses `SameSite=Lax`.
- Encrypt stored credentials at rest with AES-256-GCM (`internal/encryption`, `cipher.NewGCMWithRandomNonce`) and the app's 32-byte `SECRET_KEY`, which only auth holds in configuration (apps fetch theirs from auth at startup with `identity.SSO.WaitForAppConfig` and keep it in memory; never add `SECRET_KEY` to an app's config; start the listener with `httpkit.Start` and an `httpkit.Startup` first, so `/healthz` answers while `/readyz` and the app answer 503 until the key arrives), with additional data binding each value to its owner and column. Repositories store the opaque base64 ciphertext in `text` columns; API DTOs never include it. There is no key versioning.
- Carry passwords and tokens as `secret.String` (`internal/secret`), never as `string`. It redacts itself in `fmt` and `slog`, refuses JSON and text marshaling, and is documented as a write-only string. Call `Reveal()` only where the plaintext is used.
- `tools/secretguard` runs in `just lint-go` and CI over the whole repository and fails when `Reveal()` is called outside `internal/secret` and the allow-listed app packages; when a `*Ciphertext` field is touched outside each app's `internal/domain`, `internal/repository` and `internal/service`; or when a log call (`slog`, a logger, `log.Print*`) is passed a `Password`, `RefreshToken`, `AccessToken`, `SecretKey` or `Token` field, a `*Ciphertext` field, a variable named `password`, `token`, `refreshToken` or `secretKey`, or a revealed secret. The allow-lists name full `apps/<app>/...` paths in `tools/secretguard/main.go`. Fix the code; do not rename things to get past it.
- depguard in the root `.golangci.yml` enforces the layering:
  - shared handlers (`internal/{users,session,oauthserver,pushsub}` handler files and `internal/httpkit`) never import `encryption`, `pgkit`, pgx or `identity`;
  - shared repositories and `pgkit` never import `encryption`, huma or `httpkit`;
  - leaf libraries never import `httpkit`, `pgkit` or the feature slices;
  - `mcpkit` never imports `encryption`, `users`, `session`, `oauthserver`, `pushsub`, `httpkit`, `pgkit` or pgx;
  - each app's `internal/mcpserver` never imports the app's providers, `encryption` or services, nor `session`, `oauthserver`, `pushsub`, `httpkit`, `pgkit` or pgx;
  - each app's own handler, repository, provider and domain rules are listed in its style guide.
- forbidigo, applied only to `apps/*/internal/mcpserver/`, forbids every `users` service, rule, repository and handler identifier; the MCP server only uses `users.User`.
- Every HTML response sends `Content-Security-Policy: frame-ancestors 'none'` and `X-Frame-Options: DENY` (`httpkit.NewSPA`, the consent page), unless the app's style guide names a framed page.
- Fetch OAuth client ID metadata documents only through the public-addresses-only fetcher in `internal/oauthserver`.
- auth is the only OAuth authorization server for MCP: only auth instantiates `internal/oauthserver` (depguard `apps-oauth`), and it issues Ed25519-signed JWT access tokens (`internal/accesstoken`, `MCP_ACCESS_TOKEN_TTL`, 10 minutes) with `aud` set to one app resource. Apps serve only protected resource metadata naming auth (`mcpkit.RegisterResources`) and verify tokens offline with `session.ResourceVerifier`, which checks the signature against auth's JWKS, the issuer, the audience and the expiry, and maps the person by email. `internal/catalog` is the one shared package that names the apps: each app's MCP resources and scopes, which both the app's `domain` and auth import (like the app list in `.github/scripts/src/lib/consts.ts`). Revoking a grant or someone's access stops refreshes at once; an access token already issued keeps working until it expires, so keep the TTL short.
- Serve `/healthz`, `/readyz`, and `/metrics` on the main listener outside request observation; block them at the ingress. Serve static assets from `STATIC_DIR`, not `go:embed`; do not let unknown `/api/` routes fall through to the SPA.
- Only `internal/telemetry` and each app's `internal/metrics` manipulate Prometheus instruments. Other packages record through the app's `metrics.Recorder`; use zero-sized `metrics.Prometheus{}` in production and `metrics.Noop{}` or embedding fakes in tests.
- Metric labels use typed enums with exhaustive `String()` switches, and known series are pre-initialized. The sole data-derived label is `user` on database snapshot gauges, sourced from allow-listed emails. The code-derived `route` (matched mux pattern) and `method` (calling repository method) labels are bounded by the compiled routes and methods and are not pre-initialized. Shared repositories keep their type names (`UserRepository`, `SessionRepository`, ...) because they are `method` labels. Do not add arbitrary high-cardinality labels.
- Log requests as structured JSON with `slog`. Scheduled work uses a cron parser (`envconfig.Reader.Schedule`, so a bad expression fails at startup) and application-owned goroutines run by `schedule.Run` and `schedule.Start`; `SYNC_CRON=off` disables scheduled sync.

### Go quality and tests

- Use golangci-lint v2 with `gofumpt` and `goimports` (local prefix `github.com/tahminator/forthepeople`), configured once in the root `.golangci.yml`. Enable the security, error, context, SQL, exhaustiveness, and resource-closing linters. Disable checks that require package or exported-symbol comments.
- `just lint-go [app]` runs golangci-lint (on everything, or one app plus `internal`, `cmd` and `tools`), `tools/nocomments` (allows only Go directives), `tools/secretguard` and `tools/bccguard ./apps/eml`.
- Unit-test backend business logic in adjacent `*_test.go` files using standard `testing`, table-driven `t.Run`, `humatest`, and handwritten interface fakes. Embed interfaces or `metrics.Noop` when a fake only needs to override selected methods. Do not add mocking or assertion libraries. Test shared behavior once, in the shared package.
- Keep unit tests deterministic and isolated: no network, database, or sleeps. Inject time where needed and test scheduler work through `RunOnce`. Run `just test [app]` (`go test -race`).
- Config, raw Postgres repositories, the thin Google identity wrapper, dependency wiring, and seed flag parsing are excluded from unit tests. Verify complex cross-system flows manually as described in each app's `init.md`. There are no frontend tests yet.

## Frontend

### Stack and organization

- Use Vite, React, TypeScript, React Router, Tailwind CSS v4, shadcn, TanStack Query, `openapi-fetch`, `openapi-react-query`, and generated `openapi-typescript` types.
- One pnpm workspace (`pnpm-workspace.yaml`: `apps/*/js` and `packages/*`). The root `package.json` pins pnpm and Node with `devEngines`. Each app is `apps/<app>/js`; shared code is `@forthepeople/ui` (`packages/ui`), `@forthepeople/platform` (`packages/platform`) and `@forthepeople/config` (`packages/config`: `tsconfig.*.json`, `oxlintrc.json` with the `ftp` plugin in `lint/`, `oxfmtrc.json`, and `vite.ts`'s `defineAppConfig`).
- Use an explicit route table in each app's `src/router.ts`; shared routes (`loginRoute`, `consentRoute`, `termsRoute`, `appearanceRoute`, `accountRoute`, `appsRoute`, `adminRoute`, `serverPathRoute(appConfig)`) come from `@forthepeople/platform/lib/router`. Mirror URL paths under `src/app/`; route entry points use `name.Page.tsx`. Prefix private route directories with `_` and restrict `_components/` and `_hooks/` imports to their owning route subtree. Other frontend filenames use kebab-case.
- Use the `@/` alias for internal app imports, exports, and dynamic imports, and the package name for shared code (`@forthepeople/ui/...`, `@forthepeople/platform/...`, which also use their own name inside the package); do not use relative imports. Prefer named exports. Keep app-only UI in `src/components`, app logic in `src/lib`, and route-private code under its route.
- Enable strict TypeScript, including `noUncheckedIndexedAccess`, `exactOptionalPropertyTypes`, `noImplicitOverride`, `noPropertyAccessFromIndexSignature`, unused checks, `verbatimModuleSyntax`, and `erasableSyntaxOnly`. Do not use TypeScript enums or explicit `any`; use consistent type imports and handle promises.
- Expose aliases for generated API schemas from `lib/types/api.ts` (the app's for app types, the platform's for shared types); components do not index generated schema types directly.

### Shared or app frontend code

- `@forthepeople/ui` is API-agnostic: components, hooks, formatting and `src/theme.css`. Lint (`packages/ui/.oxlintrc.json`) forbids it from importing `@app/api-schema`, `@forthepeople/platform`, `@tanstack/*` or `openapi-*`.
- `@forthepeople/platform` holds features backed by the shared API: the typed client, shared queries, `AppConfig`, the login, install, terms, consent, settings, notifications, appearance, storage, account, admin and MCP apps pages, the offline query cache, the service worker factory and server paths. It reads each app's schema through the `@app/api-schema` alias, and its typecheck needs every app's `schema.gen.ts` (`just gen`).
- Each app declares its `AppConfig` once in `src/app-config.tsx`, grouped as `{ name, tagline, serverPaths, terms, account: { erasedOnDelete, announceDeletion?, clearLocalData? }, apps: { mcpReads }, consent, admin }`. `clearLocalData` belongs only in `AppConfig.account`; `createQueryClient` and account deletion read it from there.
- Server paths (routes the Go server answers, not the SPA) are listed once per app in `src/server-paths.ts` with `serverPathPatterns([...])`, where a trailing `*` is a prefix. The Vite dev proxy (`defineAppConfig({ serverPaths })`), the router's catch-all and the service worker's navigation denylist all read that list; never add a path anywhere else.
- Settings are declared, not hand-built: each app's settings page passes `SettingsLayout` a list of groups, using the built-ins from `useSettingsItems()` (`notifications`, `appearance`, `storage`, `mcp`, `admin`, `preferences(...)`, `workspace(...)`, `account`) and adding its own groups or items in between. Every item has search `terms` and an optional `available` flag; search results and the "No matching settings" state come from that one list.
- Keep settings quiet: a row is its title plus, when it helps, a `value` (current state such as "On", "Dark · 100%"). Give a row a dimmed `subtitle` only for data the title can't carry, such as the email that tells two accounts apart, a sync error or a size, never for a description of what the row does. Section footers are for consequences that aren't obvious (privacy, limits, device-only data), not for restating the section.
- The service worker is `registerAppServiceWorker({ serverPaths, extraRoutes })` from `@forthepeople/platform/sw`. Do not cache API responses in the service worker. Any offline copy of data is an explicit, planned feature built on the platform query cache (`createQueryCache`, `useQueryCache`, `OfflineCacheSection`), not a side effect of caching.
- The PWA install gate precedes login and authenticated routes, with a development-only escape hatch (`VITE_SKIP_INSTALL_GATE=true` in `apps/<app>/js/.env.local`).

### Data and components

- The typed API client is `@forthepeople/platform/lib/api/client`. Access it, and React Query's hooks, only inside `src/lib` (lint-enforced); components consume resource-specific composite hooks from `lib/queries`. Keep React Query as the source of truth for server data and let mutations own their query invalidations.
- Infinite queries explicitly start at page 1, use `hasNext` to determine the next page, and flatten pages with `select`. `createQueryClient` sets the 30-second staleness, no retries on 4xx, and clears the query client and navigates to login on 401.
- Pages handle loading, error, and empty states before rendering view components with guaranteed data, through `QueryContent`, `Page` and `PanelPage`, with the shared `ErrorState` and `EmptyState`.
- Show loading as skeletons shaped like the content they replace, not spinners. Build them from `Skeleton` (`@forthepeople/ui/components/ui/skeleton`) and the generic shapes in `@forthepeople/ui/components/skeletons` (`ListSkeleton`, `DetailListSkeleton`, `FormCardSkeleton`, `ComposeSkeleton`, `PageSkeleton`), wrapped in `LoadingRegion` so assistive tech hears one busy status. Skeletons shaped like one app's content live in that app's `src/components/skeletons.tsx`. Keep a section's real title or header visible while its body loads. `Spinner` is only for pending actions inside a button (submit, delete, load more) and toasts; `ToolbarRefreshButton` keeps its spinning icon.
- Do not call `useEffect`, `useLayoutEffect`, or `useInsertionEffect` outside a package's `src/lib/hooks/`. Put browser subscriptions in shared hooks using `useSyncExternalStore`.
- Use at most one `useState` per component; move additional state into a composite hook, page-local under `_hooks/` or shared under `lib/hooks/`.
- The apps are mobile-first, so prefer icon-only buttons when the icon is self-describing. Use an `icon` (or `icon-lg` in the toolbar) button size and keep an `aria-label` that names the action. Keep visible text when the icon alone would be ambiguous, or for the primary call to action in an empty state.
- Links do not look like web links: the base styles in `packages/ui/src/theme.css` give every `a` the default cursor, no text decoration, and `-webkit-touch-callout: none` so a long press on iOS doesn't open the link preview. They still navigate on click. Do not add `underline`, `hover:underline`, or `cursor-pointer` to links.
- Links to other sites leave the app. In an iOS Home Screen app, a link to another origin would open in an in-app Safari view, so `PlatformRoot` (`useExternalLinks`) hands every `http`/`https` link to another origin to Safari as `x-safari-https://…`; eml's message frame can't rely on a click listener (WebKit doesn't run listeners on a sandboxed frame without scripts), so on load it rewrites those links in mail to `x-safari-https://…` with `target="_top"`, which its `allow-top-navigation-by-user-activation` sandbox allows. Use plain `<a href target="_blank" rel="noopener noreferrer">` links and don't call `window.open` for other sites.
- Use shadcn components for UI (`packages/ui/src/components/ui`, configured by `packages/ui/components.json`). Custom UI is reserved for the install guide, list rows and the app-specific pieces each app's style guide lists. Keep the implementation simple.

### Shared design language

All the apps look and behave as one family. Build new screens from these pieces in `@forthepeople/ui` before adding new ones, and add a new shared piece to `packages/ui` only when every app can use it unchanged.

- Theme: the iOS-style system palette (light and dark), the `type-*` scale scaled by text size, and the `glass` and `toolbar-uniform` surfaces, all in `packages/ui/src/theme.css`. Each app's `src/index.css` imports it and adds only app tokens.
- Shell: `AppShell` owns the background outlet, bottom clearance, pull-to-refresh and the shell context (`useShell`); `TabBar` is the floating glass tab bar (with `badgeCount`), hidden while a panel or overlay is open. `ShellToolbar` is the glass toolbar pill with the Settings cog built in; its `ToolbarButton`s are 44px `icon-lg` buttons with 20px icons, and `ToolbarRefreshButton` is the refresh action. `PullIndicator` is the one pull-to-refresh look.
- Pages: `Page` for in-shell tab pages with a large title (`PageHeader`); `PanelPage` for pushed detail panels (`DetailPanel`, with swipe-back and a back label from the shell's tab titles); `QueryContent` for skeleton, error, empty and data states.
- Lists: grouped `ListSection` cards with `ListLinkRow`, `ListButtonRow` and `ListLabelRow` (`leading`, `title`, `subtitle`, `value`, `trailing`, `chevron`, `tone`, `accessory`), which share one pressed and focus style and align separators with the text. Paged lists use `PagedListSection` (or `LoadMoreRow` and `LoadMoreSection` for lists split across sections), with "Load more" as the last row inside the card; `autoLoad` loads as the row scrolls into view.
- Actions and dialogs: `ConfirmActionButton` for destructive actions behind a confirmation, `FormDialog` for add and edit forms, `ReconnectBanner` for accounts that need the user to sign in again, `SearchInput` and `SearchField` for search, `SwipePager` for swiping between adjacent pages, such as days.
- Skeletons: the generic shapes in `@forthepeople/ui/components/skeletons`, plus app-shaped ones in the app.

### Frontend quality

- Use oxlint and oxfmt only, not ESLint or Prettier. Oxlint may load `eslint-plugin-react-hooks` as a JS plugin; ESLint itself is not the lint runner. Enable type-aware linting and deny warnings.
- Every package extends `packages/config/oxlintrc.json`. Its `ftp` plugin (`packages/config/lint/plugin.ts`) enforces alias imports, no comments, route-private imports, effect placement and the component state limit, and its security rules forbid dangerous HTML, unsandboxed iframes and `contenteditable` outside the files an app allows. Restrict direct API client and React Query hook imports outside `src/lib`. Exclude generated API types from lint and formatting.
- Enable the correctness, suspicious, pedantic, performance, and style categories, accessibility and React rules, exhaustive switches, strict booleans, promise checks, import-cycle checks, and no-console rule. Turn off noisy rules explicitly in config, not with inline disables.
- Use oxfmt (`packages/config/oxfmtrc.json`) with a 100-column print width, sorted imports and Tailwind classes, preserving natural blank lines. Run `pnpm check` in a package for typecheck, lint, and format checks; run `just lint-js [app]` for the repository entry point.

## Database changes

CI enforces the first three rules and the data rule below with `.github/scripts/src/check/migrations`, per app.

- Ship migrations in DB-only PRs. A DB PR may hold any number of migrations, but it changes nothing outside `apps/*/db/` except the regenerated `shared-schema.json` of a shared-table change: Go, frontend, plans and CI changes go in a separate PR. `apps/<app>/db/seed/` may change with either.
- Never edit, rename or delete a migration that is on main; production may already have applied it. Add a new migration instead.
- Number a new migration one after the app's latest on main (`just <app> migration name`), with matching up and down files. Versions run 1, 2, 3 and so on with no gaps or duplicates. Rebase onto main and renumber before pushing if another migration landed first.
- Never lose production data by accident. The check fails a new up migration that drops a table, column or schema, drops with `CASCADE`, truncates, deletes or updates rows, or changes a column's type. When that is the point, put `-- data-change: <reason>` on its own line in the migration, saying what goes and why; CI prints the reason on the PR, so reviewers see it. A deliberate change still keeps people's own data (users, their settings and everything they saved) unless the plan says otherwise.
- Make every migration backward compatible so that both the image running in production and the next image work against the new schema. Use expand and contract: add nullable columns or columns with defaults, new tables and new indexes first; ship the app change that uses them; then remove old columns or tables in a later DB PR once no running image reads them. Never rename or drop something the current production image uses, and never add a `NOT NULL` column without a default in the same step.
- Make each migration safe to re-run after a partial failure with `IF NOT EXISTS` and `IF EXISTS`. Create an index on a large table with `CREATE INDEX CONCURRENTLY` as the only statement in its migration.
- Order the work as DB PR first, then the app PR that depends on it. The app PR can be open meanwhile, but it is rebased, tried and merged only after the DB PR is merged, so no image ever runs ahead of its schema.
- Roll back with a follow-up DB-only PR that applies the reverse change as a new migration, not with `/revert` down-migrations. Down files still exist for local development and the CI migration test, but production only moves forward.
- Shared tables (`users`' core columns, `sessions`, `rate_limits`, `push_subscriptions`, the four `oauth_*` tables and `sso_applied_events`) change only through the same migration in every app, in one DB PR. The migration test checks them against `.github/scripts/src/test/migrations/shared-schema.json`; regenerate it with `bun run .github/scripts/src/test/migrations --app <app> --updateSharedSchema` after an intended change. See [AGENTS.md](AGENTS.md#shared-tables).

### DB PR merge queue

- Keep at most one open DB PR per app at a time. Before opening one, check open PRs for changes under `apps/<app>/db/`; if another exists, wait for it to merge, then rebase and renumber.
- Merge a DB PR right after its `/try app=<app>` lands and `/version` shows its image, before any other `/try` of that app runs. A `/try` that applied a migration main does not have yet makes CD on main fail at the migrate step until that PR merges.
- Do not `/try` an app PR while a DB PR for the same app is between its `/try` and its merge.

## CI/CD scripts and infrastructure

- One CI/CD in the root `.github/` serves every app; [agents/plan/ci-cd.md](agents/plan/ci-cd.md) §12 is its contract. It follows the reference repositories identified there; do not invent new mechanisms when the references specify one. Use the `@tahminator/pipeline` APIs for Docker, GitHub, Git, versioning, golang-migrate, and local Postgres instead of calling Octokit, Docker Hub, or the `git` and `migrate` CLIs directly; drop to Bun Shell only where the pipeline has no API. Every `GitHubClient` authenticates as the GitHub App with `GitHubClient.createWithGithubAppTokenFromEnv()`, never the default CI token or a PAT, even for steps that only write job outputs.
- Per-app constants (the app list, image, kustomization path and `FIRST_VERSION`) live only in `.github/scripts/src/lib/consts.ts`. Scripts that act on one app take `--app` or read the app from the `<app>/<semver>` release tag.
- The JS workspace uses pnpm; `.github/scripts` is a separate Bun-based tooling package. Callable scripts live in grouped directories with an `index.ts`, and reusable modules live in `src/lib/`.
- Parse script arguments at module scope with strict yargs when arguments exist; omit yargs otherwise. Put work in `async function main()`, parse required environment variables with `Utils.requiredEnv`, and exit explicitly on success or failure.
- Composite actions use named inputs and a named bash step, and pass inputs through `env` rather than interpolating them into shell commands. Pin external actions to a full commit SHA.
- Keep migrations an explicit deployment step before rollout. The runtime image contains neither migration files nor migration code. Use a multi-stage build from the repository root (`docker build -f apps/<app>/infra/Dockerfile .` or `just <app> docker-build`) and a nonroot distroless runtime; derive build tool versions from `go.mod` and the root `package.json`.
- Keep local secrets in gitignored env files (`apps/<app>/.env`); do not commit credentials, generated build output, or generated API schemas. Use Justfile recipes as the common interface for local development, checks, migrations, and builds.
