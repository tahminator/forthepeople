---
name: pr-slash-commands
description: How the PR slash commands /try and /revert deploy one app (auth, cal, eml, fin or sklcreds) from a PR to production and roll it back, including migrations. Use when changing slash.yaml, try-command.yml, revert-command.yml, src/resolve-app, src/try or src/revert, or when running /try or /revert on a PR.
---

# PR slash commands

`slash.yaml` uses `tahminator/pipeline/actions/commands`, which checks that the commenter has write access and dispatches `try-command.yml` or `revert-command.yml` on the PR head ref. Each command acts on one app:

- `/try app=<app>` and `/revert app=<app>`, where `<app>` is `auth`, `cal`, `eml`, `fin` or `sklcreds`. Only named arguments reach the workflow, so `/try eml` does not name the app.
- `/try` and `/revert` without `app=` infer the app from the PR's changes against the default branch (`src/resolve-app`, using `affectedApps` in `src/lib/changes.ts`): the PR's changes must affect exactly one app. A change counts for every app whose Go packages (`go list -deps -test`) or JS workspace dependencies reach it; root files that no app owns (`.github/`, `cmd/`, `tools/`, Go and pnpm manifests, root `Justfile`, `.dockerignore`) count for every app, and `*.md` files anywhere and `.agents/` count for none. Otherwise the command fails and comments which `app=` values to use.

The resolved app picks everything else: the `tahminator/<app>` image, `base/production/<app>/kustomization.yaml` in `k8s-personal`, migrations in `apps/<app>/db`, and the production database named after the app (for example `eml`), reached as its owner, `forthepeople-sa`, through the shared `PRODUCTION_MIGRATION_DATABASE_{HOST,PORT,USERNAME,PASSWORD}` secrets, which omnis publishes and the setup action exposes as environment variables (`productionDatabaseUrl` in `src/lib/env.ts` builds the URL). Both workflows deploy in a job that shares the `deploy-production-<app>` concurrency group with CD, and report through a per-app PR comment and a per-app status check on the PR head, so different apps can be tried from the same PR.

- `/try` (`src/try`): waits for the PR's `staging-<short>` image of the app, reads the app's production tag from `k8s-personal`, then applies pending migrations from the PR branch to the app's production database with `just <app> migrate` (up only, never down), then deploys the staging image with the `deploy` mechanism. The workflow installs just and golang-migrate in setup (`INSTALL_JUST: true`, `INSTALL_MIGRATE: "true"`). Migrations run only once the image exists, so a missing image never migrates production. The script reads `migrate version` before and after and reports, for example, `Migrated production from version 8 to version 13` or `No pending migrations (version 8)`. A dirty database or a failed migration fails without deploying; the PR comment and status check point to the run logs and never include raw migrate output. The comment (key `<app>-production-try`) records the tried image, the image to revert to and both schema versions as its hidden `sendPrMessage` data (`TryState` in `src/lib/production.ts`).
- `/revert` (`src/revert`): restores the app's image and database state from before the PR's `/try`, as long as production still runs the tried image and the production database is still at the schema version recorded after `/try`. It first checks that the database is clean and has not advanced, rolls migrations down to the recorded pre-`/try` version, verifies the resulting version, then deploys the restored image. A dirty or changed database or a failed rollback fails without deploying.

Per-app values (image, kustomization path, migrations directory) come from `appConfig(app)` in `.github/scripts/src/lib/consts.ts`, next to `APPS`.

Source of truth: [agents/plan/ci-cd.md §12.11](../../../agents/plan/ci-cd.md). Update both together when behavior changes.
