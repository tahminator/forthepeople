# forthepeople — CI/CD plan

Carried over from the per-repository pipelines: fin's `agents/plan/init.md` §12, copied to eml's and cal's `agents/plan/ci-cd.md`. Since cal, eml and fin moved into the forthepeople monorepo, one pipeline in the root `.github/` builds, tags and deploys every app, and this file is its contract for every app; eml's, cal's, sklcreds' and spot's `ci-cd.md` and fin's `init.md` §12 point here. sklcreds and spot were added later as new apps on the same pipeline. Section numbers keep the `12.x` prefix so links from earlier docs still line up. §12.12 lists what changed from the per-repository pipeline.

Below, `<app>` is `cal`, `eml`, `fin`, `sklcreds` or `spot`, and paths are relative to the repository root.

## 12. CI/CD

### 12.1 Approach

Copy the reference repositories; do not invent mechanisms they do not use. When this section is silent, do what the reference does. Deliberate deviations are listed in §12.9 and nowhere else.

| Reference (local checkout)                                | What to take from it                                                                                                                                                                                             |
| --------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `~/github/Patina-Network/members-admin-dashboard/.github` | **Primary template.** Backend + frontend app with one image: `ci.yml`/`cd.yml` job graph, composite actions, `src/consts.ts`, `build-image`, `create-tag`, `promote-image`, `deploy`, `pretest`, `test` scripts. |
| `~/github/Patina-Network/members-grpc-service/.github`    | Migration testing (`src/test/run-migration-tests.ts` with `LocalPostgresClient`), production migration step inside the deploy job (`composite/migrate`).                                                         |
| `~/github/Patina-Network/codebloom/.github`               | Separate backend pre-test vs test, frontend pre-test (lint, typecheck, build; no tests).                                                                                                                         |
| `~/github/tahminator/abclang/.github`                     | Personal-account variant: hardcoded Docker Hub username, `k8s-personal` deploy target.                                                                                                                           |
| `~/github/tahminator/pipeline`                            | `DockerClient`, `GitHubClient`, `GitClient`, `MigrateClient`, `VersioningClient`, `LocalPostgresClient`, `Utils`, and the setup action. Use these APIs rather than Octokit, Docker Hub, or the `git` and `migrate` CLIs directly. |

```mermaid
flowchart LR
  subgraph CI[ci.yaml]
    CH[changes] -->|each affected app| BT
    subgraph APP[app-ci.yaml]
      BT[backendTest] --> BI[buildImage]
      FT[frontendTest] --> BI
      TM[testMigrations] --> BI
      CT[createTag]
    end
    BI --> R[CI result]
  end
  BI -->|PR| PRC[PR comment with staging tags]
  CT -->|main only, tag push app/X.Y.Z| RT
  subgraph CD[cd.yaml]
    RT[release] --> PI[promoteImage]
    PI --> DP[deployProduction: migrate, then GitOps PR]
    RT -->|spot only| RM[releaseDesktop: GitHub release with the Mac and Windows apps]
  end
```

- **Change detection:** `changes` lists the apps the push or PR affects (§12.4). Each affected app gets its own run of `app-ci.yaml`, so one app's failure does not block another app's image or tag.
- **PR:** checks → build `tahminator/<app>` tagged `staging-<short-sha>` and `sha-<full-sha>` → PR comment listing the tags and the `/try app=<app>` command. Nothing is deployed; there is no staging infrastructure.
- **main:** checks → build `tahminator/<app>` tagged `<short-sha>` and `sha-<full-sha>`. In parallel, `createTag` puts the next `<app>/X.Y.Z` Git tag directly on the pushed commit, which starts CD.
- **CD:** read the app and version from the tag → wait for that commit's `<short-sha>` image and promote it to `X.Y.Z` and `latest` → apply the app's production migrations → open and merge the image-tag PR for `base/production/<app>/kustomization.yaml` in `tahminator/k8s-personal`. Flux reconciles; CI never touches the cluster. A commit whose checks or build failed has no image, so its tag never deploys.
- **CI result:** one job that fails when any app's run failed or was cancelled. It is the only required check, because the per-app checks come and go with the changes.

### 12.2 Layout

```text
.github/
├── actionlint.yaml                 runner labels actionlint does not know yet
├── pull_request_template.md
├── workflows/
│   ├── ci.yaml                     change detection, one app-ci run per affected app, CI result
│   ├── app-ci.yaml                 reusable: one app's checks, image and tag
│   ├── cd.yaml                     <app>/<semver> tags
│   ├── slash.yaml                  dispatches /try and /revert
│   ├── try-command.yml
│   └── revert-command.yml
├── composite/
│   ├── pretest/action.yaml
│   ├── frontend-pretest/action.yaml
│   ├── test/action.yaml
│   ├── build-image/action.yaml
│   ├── create-tag/action.yaml
│   ├── promote-image/action.yaml
│   ├── migrate/action.yaml
│   ├── release-desktop/action.yaml
│   └── deploy/action.yaml
└── scripts/
    ├── .gitignore
    ├── package.json
    ├── bun.lock, pnpm-lock.yaml, pnpm-workspace.yaml
    ├── tsconfig.json
    ├── oxlint.config.ts
    ├── oxfmt.config.ts
    └── src/
        ├── lib/
        │   ├── consts.ts           apps, per-app config, release tag helpers
        │   ├── env.ts              productionDatabaseUrl, githubAppToken
        │   ├── changes.ts          affectedApps
        │   ├── changelog.ts        commits of a release that affect its app
        │   ├── shared-schema.ts    read and diff the shared tables
        │   ├── migrations.ts, production.ts
        ├── changes/index.ts
        ├── resolve-app/index.ts
        ├── pretest/
        │   ├── backend/index.ts
        │   └── frontend/index.ts
        ├── test/
        │   ├── backend/index.ts
        │   └── migrations/
        │       ├── index.ts
        │       └── shared-schema.json
        ├── check/migrations/index.ts
        ├── build-image/index.ts
        ├── create-tag/index.ts
        ├── release-tag/index.ts
        ├── promote-image/index.ts
        ├── migrate/index.ts
        ├── deploy/index.ts
        ├── release-desktop/index.ts
        ├── load-slash-commands/
        ├── try/index.ts
        └── revert/index.ts
```

Every callable script is an `index.ts` under at least one grouping directory and is invoked by directory, as the references do: `bun run .github/scripts/src/<dir>`. Non-callable modules live only in `src/lib/`.

### 12.3 Script conventions

Copied from the references:

- Scripts with arguments parse them at module level, before `main`, with static imports:
  ```ts
  const { releaseTag } = await yargs(hideBin(process.argv))
    .option("releaseTag", { type: "string", describe: "…", demandOption: true })
    .strict()
    .parse();
  ```
  Scripts without arguments do not import yargs. Scripts for one app take `--app` with the shared `appOption` (choices `cal`, `eml`, `fin`, `sklcreds`, `spot`), or read the app from a release tag with `parseReleaseTag`.
- All work happens in `async function main()`. Each file ends with:
  ```ts
  main()
    .then(() => {
      process.exit(0);
    })
    .catch((e) => {
      console.error(e);
      process.exit(1);
    });
  ```
- `main` reads every environment variable it needs with `Utils.requiredEnv([...])` (a typed record; throws listing all missing names). Every `GitHubClient` is the GitHub App's, from `GitHubClient.createWithGithubAppTokenFromEnv()`, including in scripts that only write job outputs; nothing uses the default CI token, so every job that runs a script with a `GitHubClient` passes `SECRETS`.
- `src/lib/consts.ts`: `GITHUB_OWNER = "tahminator"`, `GITHUB_REPOSITORY = "forthepeople"`, `K8S_MANIFESTS_REPOSITORY = "k8s-personal"`, `DOCKER_HUB_USERNAME = "tahminator"`, `APPS = ["cal", "eml", "fin", "sklcreds", "spot"]`, and `appConfig(app)`, which derives everything per app: `dir` (`apps/<app>`), `migrationsDir` (`apps/<app>/db`), `dockerfile` (`apps/<app>/infra/Dockerfile`), `dockerRepository` (`<app>`), `dockerImage` (`tahminator/<app>`), `kustomizationFilePath` (`base/production/<app>/kustomization.yaml`). `FIRST_VERSION = "2.0.0"` is every app's first monorepo release. Also `releaseTag(app, version)`, `parseReleaseTag(tag)`, `shortSha(sha)` (throws unless 40 lowercase hex characters; returns the first 7) and `stagingTag(sha)`. Per-app values live nowhere else.
- `package.json`: scripts `typecheck`, `test`, `fix`, `lint`, `lint:fix`, `fmt`, `fmt:fix` as in the references. Dependencies are `@tahminator/pipeline`, `@octokit/auth-app` for the token the `gh` CLI needs in `release-desktop`, `yargs`, and `zod` for the `/try` state schema. Dev dependencies are `@types/bun`, `@types/yargs`, `oxfmt`, `oxlint` and `typescript`. Keep the existing `tsconfig.json`, `oxlint.config.ts` and `oxfmt.config.ts`, rather than the Patina-only `@Patina-Network/cicd-config`.
- Repository style applies: natural blank lines between logical blocks and no extra validation beyond what the references do. Comments are limited to the version next to a pinned action SHA and the reason behind a setting or step that is not obvious. Composites pass inputs to scripts through `env`, never by interpolating `${{ inputs.X }}` into the shell command, so a user-supplied `app=` cannot inject shell.

### 12.4 Scripts

| Script             | Args                                                                                | Env                                                                                              | Behavior                                                                                                                                                                                                                                                                                                                                                                                                                       |
| ------------------ | ----------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `changes`          | `--base`                                                                            | GitHub App vars                                                                                  | Outputs `apps`, the apps affected by `git diff` against `base` (`affectedApps` in `src/lib/changes.ts`). A path counts for the app whose `apps/<app>/` holds it; for every app whose `go list -deps -test ./apps/<app>/...` includes the path's nearest Go package; and for every app whose `apps/<app>/js` reaches the path's workspace package through its dependencies. A `*.md` file anywhere and anything under `.agents/` count for no app; any other path no app owns (`.github/`, `cmd/`, `tools/`, `go.mod`, `package.json`, the lockfile, `.golangci.yml`, the root `Justfile`, an orphan file under `internal/` or `packages/`) counts for every app. An empty, all-zero or unreachable base selects every app. |
| `resolve-app`      | `--app` (default `""`), `--command`, `--prId`, `--base`, `--runUrl`                 | GitHub App vars                                                                                  | Outputs the app a slash command targets: the named `app=` if valid, otherwise the single app `affectedApps` finds in the PR's changes since its merge base. Zero or several apps fail and comment on the PR asking for `app=<app>`.                                                                                                                                                                                              |
| `pretest/backend`  | `--app`                                                                             | —                                                                                                | `just lint-go <app>` (golangci-lint on `./apps/<app>/...` plus `internal`, `cmd` and `tools`; nocomments, secretguard, bccguard), then `just fmt-check-go <app>`.                                                                                                                                                                                                                                                               |
| `pretest/frontend` | `--app`                                                                             | —                                                                                                | `pnpm install --frozen-lockfile --filter '{apps/<app>/js}...'`, `just lint-js <app>` (`just <app> gen`, then `pnpm check` in the app and the packages it uses), `pnpm --dir apps/<app>/js build`. No frontend tests.                                                                                                                                                                                                              |
| `test/backend`     | `--app`                                                                             | —                                                                                                | `just test <app>`.                                                                                                                                                                                                                                                                                                                                                                                                              |
| `check/migrations` | `--app`, `--base`                                                                   | —                                                                                                | Enforces [Database changes](../../STYLEGUIDE.md#database-changes) against `base` for `apps/<app>/db`: a PR that adds migrations changes nothing outside `apps/*/db/` except `shared-schema.json`, which a shared-table change regenerates in the same PR, migrations already on the base are not modified, and versions run 1, 2, 3 without gaps or duplicates with an up and a down file each. Nothing to compare when the base has no migrations.                                                              |
| `test/migrations`  | `--app`, `--updateSharedSchema` (default `false`)                                    | —                                                                                                | `await using pgClient = await LocalPostgresClient.create({ database: app, version: 19 })`, set `DATABASE_URL` to `pgClient.state.url` (`sslmode=disable`), then run `just <app> migrate && just <app> migrate && just <app> migrate-down 1 && just <app> migrate && just <app> migrate-down -all && just <app> migrate`. Then compare the shared tables (`readSharedSchema` in `src/lib/shared-schema.ts`) with `src/test/migrations/shared-schema.json` and fail with a `-`/`+` diff; `--updateSharedSchema` rewrites the snapshot instead. |
| `build-image`      | `--app`, `--environment staging\|production`, `--sha` (required), `--prId` (default `""`) | `DOCKER_HUB_PAT`, `_GITHUB_APP_APP_ID`, `_GITHUB_APP_INSTALLATION_ID`, `_GITHUB_APP_PEM_CONTENT` | Builds `apps/<app>/infra/Dockerfile` from the repository root into `tahminator/<app>` for `linux/amd64`. Tags: staging `[staging-<short>, sha-<sha>]`, production `[<short>, sha-<sha>]`. Build args `GO_VERSION` (the `go` directive in `go.mod`), `NODE_VERSION` (root `package.json` `devEngines.runtime.version`) and `PNPM_VERSION` (`packageManager` without the `pnpm@` prefix and `+hash` suffix), matching `just <app> docker-build`. If `prId` is set, comments the pushed tags and the `/try app=<app>` and `/revert app=<app>` commands on the PR. |
| `create-tag`       | `--app`, `--sha`                                                                    | GitHub App vars                                                                                  | `VersioningClient.next` with `prefix: "<app>/"` takes the newest `<app>/X.Y.Z` tag and adds one to the patch (or uses `initialVersion: FIRST_VERSION`, `2.0.0`, when there is none), then `GitHubClient.createTag({ sha })` creates the tag `<app>/X.Y.Z` on `sha` with a GitHub App token, so the tag push triggers CD.                                                                                                                                                                                                |
| `release-tag`      | `--releaseTag`                                                                      | GitHub App vars                                                                                  | Splits `<app>/X.Y.Z` into `app` and `version` outputs; any other tag fails.                                                                                                                                                                                                                                                                                                                                                     |
| `promote-image`    | `--releaseTag`, `--sha` (both required)                                             | `DOCKER_HUB_PAT`                                                                                 | Waits up to 30 minutes (`IMAGE_WAIT_ATTEMPTS` × `IMAGE_WAIT_INTERVAL_MS`) for `tahminator/<app>:<short>` to exist, then `promoteDockerImage({ originalTag: shortSha(sha), newGithubTags: [version, "latest"], repository: <app> })`.                                                                                                                                                                                            |
| `migrate`          | `--app`                                                                             | `PRODUCTION_MIGRATION_DATABASE_{HOST,PORT,USERNAME,PASSWORD}`                                    | `just <app> migrate` with `DATABASE_URL` built by `productionDatabaseUrl(app)` in `src/lib/env.ts`: `postgres://<USERNAME>:<PASSWORD>@<HOST>:<PORT>/<app>`.                                                                                                                                                                                                                                                                                                                                                                          |
| `deploy`           | `--releaseTag` (required)                                                           | GitHub App vars                                                                                  | `updateK8sTagWithPR` in `k8s-personal` for the app's `kustomizationFilePath` and `tahminator/<app>`, with `newTag` the version, `environment: "production"`.                                                                                                                                                                                                                                                                     |
| `release-desktop`      | `--releaseTag` (required) | GitHub App vars, `SPOT_UPDATE_KEY` | On macOS: installs the app's JS packages, runs `just <app> desktop-build <version>` and `just <app> desktop-build-windows <version>`, zips both, signs them into `<app>-update.json` with `wails3 updater manifest`, and publishes all three with `gh release create` on the tag. The release description ends with a changelog: every commit since the app's previous tag that affects the app, by the same `affectedApps` rule that decides whether CI releases it. |
| `try`, `revert`    | `--app`, `--prId`, `--sha`, `--author`, `--runUrl`                                  | GitHub App vars, `PRODUCTION_MIGRATION_DATABASE_*`                                               | §12.11.                                                                                                                                                                                                                                                                                                                                                                                                                        |

### 12.5 Composite actions

Same shape as members-admin-dashboard: `name`, `description`, UPPER_SNAKE `inputs` with descriptions, `runs.using: composite`, and one named step with `shell: bash` that passes the inputs through `env` to `bun run .github/scripts/src/<dir>`.

| Composite          | Inputs                                              | Runs                  |
| ------------------ | --------------------------------------------------- | --------------------- |
| `pretest`          | `APP`                                               | `src/pretest/backend` |
| `frontend-pretest` | `APP`                                               | `src/pretest/frontend` |
| `test`             | `APP`                                               | `src/test/backend`    |
| `build-image`      | `APP`, `ENVIRONMENT`, `SHA`, `PR_ID` (default `""`) | `src/build-image`     |
| `create-tag`       | `APP`, `SHA`                                        | `src/create-tag`      |
| `promote-image`    | `RELEASE_TAG`, `SHA`                                | `src/promote-image`   |
| `migrate`          | `APP`                                               | `src/migrate`         |
| `deploy`           | `RELEASE_TAG`                                       | `src/deploy`          |
| `release-desktop`      | `RELEASE_TAG`                                       | `src/release-desktop`     |

The workflow steps run `check/migrations`, `test/migrations`, `changes`, `release-tag` and `resolve-app` directly; they have no composite.

### 12.6 `ci.yaml` and `app-ci.yaml`

`ci.yaml`: `name: CI`, `run-name: Running continuous integration on ${{ github.actor }}'s commits`, top-level `permissions: contents: read`, `on: push: branches: [main]` and `pull_request`. Concurrency is `ci-<ref>` for PRs with `cancel-in-progress: true`, and `ci-<sha>` for pushes, so a push to main is never cancelled: a later push only runs the apps it changes, and a cancelled push would never tag its apps.

Every job: camelCase id with a `name`, `runs-on: ubuntu-26.04`, step `Checkout Repository` using `actions/checkout` pinned to a SHA, then step `Setup Pipeline` calling `tahminator/pipeline/actions/setup` pinned to a SHA directly, with `LINT_CI: true` plus the job's install inputs, and `SECRETS: ${{ toJSON(secrets) }}` where the job needs secrets. There is no local setup wrapper.

| `ci.yaml` job              | Details                                                                                                                                                                                         |
| -------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `changes` "Detect changed apps" | Checkout with `fetch-depth: 2`; setup with `SECRETS`, `INSTALL_GO: true`, `GO_VERSION_FILE: go.mod`; `bun run .github/scripts/src/changes --base "$BASE"` with `BASE` `HEAD^1` (the merge commit's first parent) on PRs and `github.event.before` on pushes. Output `apps`. |
| `app` (`${{ matrix.app }}`) | `needs: changes`, skipped when `apps` is `[]`; matrix over `apps` with `fail-fast: false`; `uses: ./.github/workflows/app-ci.yaml` with `APP`, `secrets: inherit`.                            |
| `result` "CI result"       | `needs: [changes, app]`, `if: always()`; fails when any needed job failed or was cancelled.                                                                                                     |

`app-ci.yaml` is `on: workflow_call` with the input `APP`. Caches are keyed per app.

| Job                                                       | Needs / condition                                                                                          | Extra setup inputs                                                                                                                                                     | Steps                                                                                                                                                                                                                                                                                       |
| --------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `backendTest` "Backend tests"                             | —                                                                                                          | `INSTALL_GO: true`, `GO_VERSION_FILE: go.mod`, per-app `-race` Go cache keys, `INSTALL_JUST: true`, `INSTALL_GOLANGCI_LINT: true`, per-app golangci-lint cache keys   | `pretest`, then `test` composites with `APP`                                                                                                                                                                                                                                                 |
| `frontendTest` "Frontend tests"                           | —                                                                                                          | `INSTALL_GO: true`, `GO_VERSION_FILE: go.mod`, `INSTALL_JUST: true`, `INSTALL_NPM: true`, `NODE_VERSION: "26.13.1"`, `INSTALL_PNPM: true`, `PNPM_VERSION: "12.21.0"`  | `frontend-pretest` composite with `APP`                                                                                                                                                                                                                                                      |
| `testMigrations` "Test database migrations"               | `timeout-minutes: 10`                                                                                      | `INSTALL_JUST: true`, `INSTALL_MIGRATE: "true"`                                                                                                                        | Checkout with `fetch-depth: 2`; `bun run .github/scripts/src/check/migrations --app "$APP" --base HEAD^1`, then `bun run .github/scripts/src/test/migrations --app "$APP"`                                                                                                                       |
| `buildImage` "Build `<app>` staging or production image"  | needs all three checks; no `if` (PR and main)                                                              | —                                                                                                                                                                      | Checkout with `ref: ${{ github.event.pull_request.head.sha \|\| github.sha }}`; `build-image` composite with `APP`, `ENVIRONMENT` (staging on PR, else production), `SHA: ${{ github.event.pull_request.head.sha \|\| github.sha }}`, `PR_ID: ${{ github.event.pull_request.number }}` |
| `createTag` "Create new `<app>` tag"                      | `if: github.event_name == 'push' && github.ref_name == 'main'`; concurrency `create-tag-<app>`, not cancelled | —                                                                                                                                                                      | `create-tag` composite with `APP` and `SHA: ${{ github.sha }}`                                                                                                                                                                                                                               |

### 12.7 `cd.yaml`

`name: CD`, `run-name: Running continuous deployment of ${{ github.ref_name }}`, `permissions: contents: read`, `on: push: tags: ["*/*"]` (`*` does not match `/`, so only `<app>/<version>` tags start CD).

| Job                                                       | Details                                                                                                                                                                                                                                                                                                   |
| --------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `release` "Read release tag"                              | Setup with `SECRETS`; `bun run .github/scripts/src/release-tag --releaseTag "$RELEASE_TAG"`; output `app`.                                                                                                                                                                                                                     |
| `promoteImage` "Promote `<app>` image to `<tag>`"         | `needs: release`; `timeout-minutes: 40`; concurrency `cd-<app>`, not cancelled; `promote-image` composite with `RELEASE_TAG: ${{ github.ref_name }}` and `SHA: ${{ github.sha }}`, the tagged commit itself.                                                                                               |
| `deployProduction` "Deploy `<app>` to production"         | `needs: [release, promoteImage]`; `timeout-minutes: 20`; concurrency `deploy-production-<app>`, not cancelled, shared with `/try` and `/revert`; setup adds `TAILSCALE_AUTHKEY`, `INSTALL_JUST: true`, `INSTALL_MIGRATE: "true"`; step `Migrate production database` uses the `migrate` composite with `APP`; step `Deploy` uses the `deploy` composite with `RELEASE_TAG: ${{ github.ref_name }}`. |
| `releaseDesktop` "Release `<app>` for desktop" | `needs: release`; only for spot; `macos-26`; `timeout-minutes: 30`; sets up its tools with the individual actions, because the pipeline's setup action only runs on Ubuntu; `release-desktop` composite with `RELEASE_TAG: ${{ github.ref_name }}`. Checks out the full history for the changelog. No job needs it, so a slow or failed desktop build never holds up a deployment. The Windows app is cross-compiled in the same job. The Mac app has an ad hoc signature and the Windows app has none, so the release notes say how to open them. |

The tag sits on the exact commit CI built, so CD promotes that commit's image and migrates with that commit's migrations. Docker image tags stay plain semver in each `tahminator/<app>` repository, so they keep counting up from the app's standalone releases. The first deploy of an app replaces the `newTag: changeme` placeholder in `k8s-personal`.

### 12.8 Secrets and prerequisites

Repository-level Actions secrets on `tahminator/forthepeople`; no GitHub environments. The setup action exposes `SECRETS` as environment variables, which is how scripts read the shared database credentials.

| Secret                                                                                       | Use                                                                                         |
| -------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------- |
| `DOCKER_HUB_PAT`                                                                             | `DockerClient` as `tahminator`: build, push and promote `tahminator/cal`, `eml`, `fin`, `sklcreds` and `spot`. |
| `_GITHUB_APP_APP_ID`, `_GITHUB_APP_INSTALLATION_ID`, `_GITHUB_APP_PEM_CONTENT`                | PR comments, status checks, release tags, GitOps PRs.                                       |
| `PRODUCTION_MIGRATION_DATABASE_HOST`, `PRODUCTION_MIGRATION_DATABASE_PORT`, `PRODUCTION_MIGRATION_DATABASE_USERNAME`, `PRODUCTION_MIGRATION_DATABASE_PASSWORD` | The `forthepeople-sa` role, which owns every app's database on the shared production Postgres server. omnis manages the role and publishes these secrets from it. The database name is the app name (`cal`, `eml`, `fin`, `sklcreds`, `spot`), so a new app needs only its database in omnis, no new secret. `productionDatabaseUrl(app)` builds `DATABASE_URL` for `just <app> migrate` in CD, `/try` and `/revert`. |
| `SPOT_UPDATE_KEY` | Ed25519 private key, as PEM, that signs spot's desktop updates. omnis publishes it. `release-desktop` builds its public half into the apps, so changing it makes installed apps refuse later updates. |
| `TAILSCALE_AUTHKEY`                                                                          | Lets the deploy, `/try` and `/revert` jobs reach the production databases.                  |

`LocalPostgresClient.create({ database, version: 19 })` runs the migration test on Postgres 19, because every app's migrations use `uuidv7()`, which needs Postgres 18 or newer.

Other prerequisites:

- Install the GitHub App on `tahminator/forthepeople` and `tahminator/k8s-personal` with permission to create tags, write PR comments and checks, open and merge pull requests, and dispatch workflows.
- In branch protection, require only the **CI result** check.
- Disable the workflows of the old `tahminator/cal`, `tahminator/eml` and `tahminator/fin` repositories so nothing deploys twice. Versions restart in the monorepo instead of continuing the old repositories' `1.0.x` tags: the first tags are `cal/2.0.0`, `eml/2.0.0` and `fin/2.0.0` (and `sklcreds/2.0.0` and `spot/2.0.0` for the apps added later), so the promoted images `tahminator/<app>:2.0.0` sort above every old release.
- Keep the Docker Hub images publicly readable, or provision a pull secret. Production nodes must support linux/amd64.
- In `k8s-personal/base/production/<app>/secrets.yaml`, fill `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET` and `SECRET_KEY` with `just edit`. omnis writes the `POSTGRES_*` keys, and the deployment builds `DATABASE_URL` from them. Keep each app's 32-byte `SECRET_KEY` stable across deployments, or its stored credentials (cal's refresh tokens, eml's mailbox tokens and passwords, fin's Plaid tokens and provider keys, sklcreds' school passwords and authenticator keys, spot's Spotify refresh tokens) become unreadable.
- Register the OAuth callbacks and configure DNS: `https://cal.tahmid.io/auth/google/callback` and `https://cal.tahmid.io/accounts/google/callback` ([accounts.md](../../apps/cal/agents/plan/accounts.md)); `https://eml.tahmid.io/auth/google/callback` and `https://eml.tahmid.io/mailboxes/google/callback` ([eml's mailboxes.md](../../apps/eml/agents/plan/mailboxes.md)); `https://fin.tahmid.io/auth/google/callback` with Google and `https://fin.tahmid.io/connections/oauth` with Plaid; `https://sklcreds.tahmid.io/auth/google/callback` with Google; `https://spot.tahmid.io/auth/google/callback` with Google and `https://spot.tahmid.io/spotify/callback` in the Spotify app. No server migrates on startup.

### 12.9 Deviations from the references

- One repository, several apps: change detection, a reusable per-app workflow, a "CI result" check, `<app>/<semver>` tags and per-app concurrency groups. None of the references has more than one app.
- One `linux/amd64` image and Docker repository per app: no arch matrix and no `-arm` repository.
- No Sonar or coverage upload and no staging deploy jobs. The `/try` and `/revert` slash commands (§12.11) are our own.
- No same-repository `if` guard on `buildImage`; it runs on every PR.
- Docker Hub username is a constant (`abclang` style); there is no `DOCKER_HUB_USERNAME` secret.
- `build-image` passes `GO_VERSION`, `NODE_VERSION` and `PNPM_VERSION` build args, which `apps/<app>/infra/Dockerfile` requires.
- `create-tag` passes `sha` to `GitHubClient.createTag` to tag the built commit, instead of letting it create an empty release commit on top of whatever main is at that moment. In a monorepo that commit's parent might not touch the app and so have no image.
- Production migrations use one database URL secret per app and the existing `just <app> migrate` recipe, not grpc's `DATABASE_*` parts and `migrate-prod` recipe.
- Constants live in `src/lib/consts.ts` instead of `src/consts.ts`; scripts have a second grouping level (`pretest/backend`, `test/migrations`, …).

### 12.10 Acceptance

1. `bun run test` in `.github/scripts` passes (typecheck, oxfmt, oxlint), which is what `LINT_CI` runs.
2. `actionlint` passes on `.github/workflows`.
3. Locally, `pretest/backend`, `pretest/frontend` and `test/backend` succeed for each app with `--app <app>`.
4. `bun run .github/scripts/src/test/migrations --app <app>` passes for every app against `LocalPostgresClient` Postgres 19, and the shared tables match the snapshot.
5. `bun run .github/scripts/src/changes --base <sha>` lists the expected apps: a change in `apps/fin/js` affects fin; `internal/secret` affects cal and eml; `packages/ui` and `.github/` affect every app; a `README.md` or `.agents/` change affects none.
6. Scripts reject unknown arguments (strict yargs) and report missing environment variables.
7. `just <app> docker-build` builds each image with the same build arguments `build-image` passes.
8. Remote delivery is proven only by real runs once secrets exist:
   - a PR run pushes `staging-<short>` and `sha-<sha>` for each affected app and comments on the PR;
   - a main run pushes `<short>` and `sha-<sha>` and creates the next `<app>/X.Y.Z` tag;
   - CD promotes that image, migrates and merges the `k8s-personal` PR.

   Flux reconciliation and app health are checked separately.

### 12.11 PR slash commands

`slash.yaml` uses `tahminator/pipeline/actions/commands`, which checks that the commenter has write access and dispatches `try-command.yml` or `revert-command.yml` on the PR head ref. Each command acts on one app: `/try app=<app>` and `/revert app=<app>`. Without `app=`, the `resolveApp` job (`src/resolve-app`) infers the app when the PR's changes affect exactly one app, counted through Go and JS dependencies as in `changes`; otherwise it fails and comments which `app=` values to use. Only named arguments reach the workflow, so `/try eml` does not name the app.

The deploy job runs in the `deploy-production-<app>` concurrency group shared with CD, migrates the app's database (named after the app) through the shared `PRODUCTION_MIGRATION_DATABASE_*` secrets, and reports through a per-app PR comment and a per-app status check on the PR head, so several apps can be tried from the same PR.

- `/try` (`src/try`): waits for the PR's `staging-<short>` image of the app, reads the app's production tag from `k8s-personal`, then applies pending migrations from the PR branch to the app's production database with `just <app> migrate` (up only, never down), then deploys the staging image with the `deploy` mechanism. Migrations run only once the image exists, so a missing image never migrates production. The script reads `migrate version` before and after and reports, for example, `Migrated production from version 8 to version 13` or `No pending migrations (version 8)`. A dirty database or a failed migration fails `/try` without deploying; the PR comment and status check point to the run logs and never include raw migrate output. The comment (key `<app>-production-try`) records the tried image, the image to revert to and both schema versions as its hidden `sendPrMessage` data.
- `/revert` (`src/revert`): restores the app's image and database state from before the PR's `/try`, as long as production still runs the tried image and the production database is still at the schema version recorded after `/try`. It first checks that the database is clean and has not advanced, rolls migrations down to the recorded pre-`/try` version, verifies the resulting version, then deploys the restored image. A dirty or changed database or a failed rollback fails without deploying.

The skill [.agents/skills/pr-slash-commands/SKILL.md](../../.agents/skills/pr-slash-commands/SKILL.md) describes the same commands for agents.

### 12.12 Changes from the per-repository pipeline

- `.github/` moved from each app's repository to the monorepo root, and the three copies became one. Per-app values moved into `appConfig(app)`.
- CI runs only for affected apps, each in its own `app-ci.yaml` run; branch protection requires "CI result" instead of each job.
- Git release tags are `<app>/X.Y.Z` instead of `X.Y.Z` and start at `2.0.0`, CD triggers on `*/*` tags, and CD promotes the tagged commit's image instead of its parent's.
- `PRODUCTION_MIGRATION_DATABASE_URL` became the shared `PRODUCTION_MIGRATION_DATABASE_{HOST,PORT,USERNAME,PASSWORD}`, with the database name derived from the app, and `TAILSCALE_AUTHKEY` was added for the deploy jobs.
- `just migrate`, `just test` and `just lint-go` became `just <app> migrate`, `just test <app>` and `just lint-go <app>`; the image builds from the repository root.
- `/try` and `/revert` take `app=<app>`; the concurrency group, PR comment, status check and state marker are per app.
- The migration test also checks the shared tables against `shared-schema.json`, and "DB-only PR" means only files under some `apps/*/db/`, plus `shared-schema.json` when the PR changes a shared table.
