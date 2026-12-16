# cal — CI/CD plan

Carried over from eml's `agents/plan/ci-cd.md` (which eml took from fin's `agents/plan/init.md` §12) with every name changed to cal. The pipeline, scripts and slash commands are the same; only the repository, image and manifest names differ. Section numbers keep the `12.x` prefix so links from earlier docs and the PR slash-command skill still line up.

## 12. CI/CD

### 12.1 Approach

Copy the reference repositories; do not invent mechanisms they do not use. When this section is silent, do what the reference does. Deliberate deviations are listed in §12.9 and nowhere else.

| Reference (local checkout)                                | What to take from it                                                                                                                                                                                             |
| --------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `~/github/Patina-Network/members-admin-dashboard/.github` | **Primary template.** Backend + frontend app with one image: `ci.yml`/`cd.yml` job graph, composite actions, `src/consts.ts`, `build-image`, `create-tag`, `promote-image`, `deploy`, `pretest`, `test` scripts. |
| `~/github/Patina-Network/members-grpc-service/.github`    | Migration testing (`src/test/run-migration-tests.ts` with `LocalPostgresClient`), production migration step inside the deploy job (`composite/migrate`).                                                         |
| `~/github/Patina-Network/codebloom/.github`               | Separate backend pre-test vs test, frontend pre-test (lint, typecheck, build; no tests).                                                                                                                         |
| `~/github/tahminator/abclang/.github`                     | Personal-account variant: hardcoded Docker Hub username, `k8s-personal` deploy target.                                                                                                                           |
| `~/github/tahminator/pipeline`                            | `DockerClient`, `GitHubClient`, `VersioningClient`, `LocalPostgresClient`, and the setup action. Use these APIs only: no Octokit, no `gh api`, no hand-rolled HTTP.                                              |

```mermaid
flowchart LR
  subgraph CI[ci.yaml]
    BT[backendTest] --> BI[buildImage]
    FT[frontendTest] --> BI
    TM[testMigrations] --> BI
    BI -->|main only| CT[createTag]
  end
  BI -->|PR| PRC[PR comment with staging tags]
  CT -->|tag push X.Y.Z| PI
  subgraph CD[cd.yaml]
    PI[promoteImage] --> DP[deployProduction: migrate, then GitOps PR]
  end
```

- **PR:** checks → build image tagged `staging-<short-sha>` and `sha-<full-sha>` → PR comment listing the tags. Nothing is deployed; there is no staging infrastructure.
- **main:** checks → build image tagged `<short-sha>` and `sha-<full-sha>` → `createTag` creates the next semver Git tag via `GitHubClient.createTag`, which pushes a tag event that starts CD.
- **CD:** promote the image of the tag's parent commit to `<version>` and `latest` → apply production migrations → open and merge the image-tag PR in `tahminator/k8s-personal`. Flux reconciles; CI never touches the cluster.

### 12.2 Layout

```text
.github/
├── workflows/
│   ├── ci.yaml
│   └── cd.yaml
├── composite/
│   ├── pretest/action.yaml
│   ├── frontend-pretest/action.yaml
│   ├── test/action.yaml
│   ├── build-image/action.yaml
│   ├── create-tag/action.yaml
│   ├── promote-image/action.yaml
│   ├── migrate/action.yaml
│   └── deploy/action.yaml
└── scripts/
    ├── .gitignore
    ├── package.json
    ├── bun.lock
    ├── tsconfig.json
    ├── oxlint.config.ts
    ├── oxfmt.config.ts
    └── src/
        ├── lib/
        │   ├── consts.ts
        │   └── env.ts
        ├── pretest/
        │   ├── backend/index.ts
        │   └── frontend/index.ts
        ├── test/
        │   ├── backend/index.ts
        │   └── migrations/index.ts
        ├── build-image/index.ts
        ├── create-tag/index.ts
        ├── promote-image/index.ts
        └── deploy/index.ts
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
  Scripts without arguments do not import yargs.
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
- `main` starts with `parseCiEnv([...])` from `src/lib/env.ts` for every environment variable it reads (the helper returns a typed record and throws listing all missing names). It replaces the references' inline `requiredEnv` calls.
- `src/lib/consts.ts`: `GITHUB_OWNER = "tahminator"`, `GITHUB_REPOSITORY = "cal"`, `K8S_MANIFESTS_REPOSITORY = "k8s-personal"`, `DOCKER_HUB_USERNAME = "tahminator"`, `DOCKER_REPOSITORY = "cal"`, `KUSTOMIZATION_FILE_PATH = "base/production/cal/kustomization.yaml"`, and `shortSha(sha)` exactly as in members-admin-dashboard (throws unless 40 lowercase hex characters; returns the first 7).
- `package.json`: scripts `typecheck`, `test`, `fix`, `lint`, `lint:fix`, `fmt`, `fmt:fix` as in the references. Dependencies are `@tahminator/pipeline` (pinned `1.0.105`) and `yargs` only. Dev dependencies are `@types/bun`, `@types/yargs`, `oxfmt`, `oxlint` and `typescript`. Keep the existing `tsconfig.json`, `oxlint.config.ts` and `oxfmt.config.ts`, rather than the Patina-only `@Patina-Network/cicd-config`.
- Repository style applies: no comments anywhere in `.github` (this also drops the references' `# vX` pin comments and `yaml-language-server` line), natural blank lines between logical blocks, and no extra validation beyond what the references do.

### 12.4 Scripts

| Script             | Args                                                                                                                  | Env                                                                                              | Behavior                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            |
| ------------------ | --------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------ | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `pretest/backend`  | —                                                                                                                     | —                                                                                                | `just lint-go` (golangci-lint, no-comments check), then `golangci-lint fmt --diff ./...`.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           |
| `pretest/frontend` | —                                                                                                                     | —                                                                                                | `pnpm --dir js install --frozen-lockfile`, `just gen`, `pnpm --dir js check`, `pnpm --dir js build`. No frontend tests.                                                                                                                                                                                                                                                                                                                                                                                                                                                             |
| `test/backend`     | —                                                                                                                     | —                                                                                                | `just test`.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        |
| `test/migrations`  | —                                                                                                                     | —                                                                                                | Copy grpc `run-migration-tests.ts`: `await using pgClient = await LocalPostgresClient.create({ database: "cal" })`, build `DATABASE_URL` from `pgClient.state` (`sslmode=disable`), then via `$.env({...process.env, DATABASE_URL})` run `just migrate && just migrate && just migrate-down 1 && just migrate && just migrate-down -all && just migrate`.                                                                                                                                                                                                                           |
| `build-image`      | `--environment staging\|production` (choices, `satisfies Environment[]`), `--sha` (required), `--prId` (default `""`) | `DOCKER_HUB_PAT`, `_GITHUB_APP_APP_ID`, `_GITHUB_APP_INSTALLATION_ID`, `_GITHUB_APP_PEM_CONTENT` | Copy members-admin-dashboard `build-image` with a single `linux/amd64` platform. Tags: staging `[staging-<short>, sha-<sha>]`, production `[<short>, sha-<sha>]`. `dockerFileLocation: "infra/Dockerfile"`, `dockerRepository: DOCKER_REPOSITORY`. Pass `buildArgs` `GO_VERSION` (from the `go` directive in `go.mod`), `NODE_VERSION` (`js/package.json` `devEngines.runtime.version`) and `PNPM_VERSION` (`packageManager` without the `pnpm@` prefix and `+hash` suffix), matching `just docker-build`. If `prId` is set, send the reference PR comment listing the pushed tags. |
| `create-tag`       | —                                                                                                                     | GitHub App vars                                                                                  | Verbatim members-admin-dashboard `create-tag`: `VersioningClient(ghClient, VersionUpdatingStrategy.NONE)`, `ghClient.createTag({ nextTag: await versioningClient.next(), onPreTagCreate })`. Versions are plain `X.Y.Z`; the first is `1.0.0`.                                                                                                                                                                                                                                                                                                                                      |
| `promote-image`    | `--releaseTag`, `--sha` (both required)                                                                               | `DOCKER_HUB_PAT`                                                                                 | `promoteDockerImage({ originalTag: shortSha(sha), newGithubTags: [releaseTag, "latest"], repository: DOCKER_REPOSITORY })`.                                                                                                                                                                                                                                                                                                                                                                                                                                                         |
| `deploy`           | `--releaseTag` (required)                                                                                             | GitHub App vars                                                                                  | `updateK8sTagWithPR({ manifestRepo: [GITHUB_OWNER, K8S_MANIFESTS_REPOSITORY], originRepo: [GITHUB_OWNER, GITHUB_REPOSITORY], kustomizationFilePath: KUSTOMIZATION_FILE_PATH, imageName: \`${DOCKER_HUB_USERNAME}/${DOCKER_REPOSITORY}\`, newTag: releaseTag, environment: "production" })`. Production only, so there is no `--sha`or`--environment`.                                                                                                                                                                                                                               |

Production migrations in CD have no script. As in grpc, the `migrate` composite runs the Justfile recipe: `just migrate` (which already reads `DATABASE_URL`). The `/try` slash command (§12.11) runs the same recipe from its script.

### 12.5 Composite actions

Same shape as members-admin-dashboard: `name`, `description`, UPPER_SNAKE `inputs` with descriptions, `runs.using: composite`, and one named step with `shell: bash` and `run: bun run .github/scripts/src/<dir> --flag "${{ inputs.X }}"`.

| Composite          | Inputs                                       | Runs                                                              |
| ------------------ | -------------------------------------------- | ----------------------------------------------------------------- |
| `pretest`          | —                                            | `src/pretest/backend`                                             |
| `frontend-pretest` | —                                            | `src/pretest/frontend`                                            |
| `test`             | —                                            | `src/test/backend`                                                |
| `build-image`      | `ENVIRONMENT`, `SHA`, `PR_ID` (default `""`) | `src/build-image`                                                 |
| `create-tag`       | —                                            | `src/create-tag`                                                  |
| `promote-image`    | `RELEASE_TAG`, `SHA`                         | `src/promote-image`                                               |
| `migrate`          | —                                            | `just migrate`; caller supplies `DATABASE_URL` through step `env` |
| `deploy`           | `RELEASE_TAG`                                | `src/deploy`                                                      |

As in grpc, the workflow step runs `test/migrations` directly; it has no composite.

### 12.6 `ci.yaml`

Header as in members-admin-dashboard: `name: CI`, `run-name: Running continuous integration on ${{ github.actor }}'s commits`, top-level `permissions: contents: read`, `on: push: branches: [main]` and `pull_request`, `concurrency: group: ci-${{ github.ref }}`, `cancel-in-progress: ${{ github.event_name == 'pull_request' }}`.

Every job: camelCase id with a `name`, `runs-on: ubuntu-26.04`, step `Checkout Repository` using `actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1`, then step `Setup Pipeline` calling `tahminator/pipeline/actions/setup@3fe33a6496cc37947213e96e6f03445afa2e2a9c` (1.0.105) directly with `SECRETS: ${{ toJSON(secrets) }}` and `LINT_CI: true`, plus the job's install inputs. There is no local setup wrapper.

| Job                                                                                                  | Needs / condition                                                                   | Extra setup inputs                                                                                                                                                   | Steps                                                                                                                                                                                                                                                                           |
| ---------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `backendTest` "Backend tests"                                                                        | —                                                                                   | `INSTALL_GO: true`, `GO_VERSION_FILE: go.mod`, `INSTALL_JUST: true`, `INSTALL_GOLANGCI_LINT: true`                                                                   | `pretest`, then `test` composites                                                                                                                                                                                                                                               |
| `frontendTest` "Frontend tests"                                                                      | —                                                                                   | `INSTALL_GO: true`, `GO_VERSION_FILE: go.mod`, `INSTALL_JUST: true`, `INSTALL_NPM: true`, `NODE_VERSION: "26.13.1"`, `INSTALL_PNPM: true`, `PNPM_VERSION: "12.21.0"` | `frontend-pretest` composite                                                                                                                                                                                                                                                    |
| `testMigrations` "Test database migrations"                                                          | `timeout-minutes: 10`                                                               | `INSTALL_JUST: true`, `INSTALL_MIGRATE: "true"`                                                                                                                      | `run: bun run .github/scripts/src/test/migrations`                                                                                                                                                                                                                              |
| `buildImage` "Build ${{ github.event_name == 'pull_request' && 'staging' \|\| 'production' }} image" | needs all three checks; no `if` (PR and main)                                       | —                                                                                                                                                                    | Checkout with `ref: ${{ github.event.pull_request.head.sha \|\| github.sha }}`; `build-image` composite with `ENVIRONMENT` (staging on PR, else production), `SHA: ${{ github.event.pull_request.head.sha \|\| github.sha }}`, `PR_ID: ${{ github.event.pull_request.number }}` |
| `createTag` "Create new tag"                                                                         | needs `buildImage`; `if: github.ref_name == 'main'`; `permissions: contents: write` | —                                                                                                                                                                    | `create-tag` composite                                                                                                                                                                                                                                                          |

### 12.7 `cd.yaml`

Header as in members-admin-dashboard: `name: CD`, `run-name: Running continuous deployment on ${{ github.actor }}'s commits`, `permissions: contents: read`, `on: push: tags: ["*"]`, `concurrency: group: cd`, `cancel-in-progress: false`.

| Job                                                      | Details                                                                                                                                                                                                                                                                                                                                                                                                       |
| -------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `promoteImage` "Promote image to ${{ github.ref_name }}" | Checkout with `fetch-depth: 2`; setup; step `Get parent SHA` (`id: parent`) runs `echo "sha=$(git rev-parse ${{ github.sha }}^1)" >> "$GITHUB_OUTPUT"`; `promote-image` composite with `RELEASE_TAG: ${{ github.ref_name }}`, `SHA: ${{ steps.parent.outputs.sha }}`.                                                                                                                                         |
| `deployProduction` "Deploy to production"                | `needs: promoteImage`; job concurrency `deploy-production`, `cancel-in-progress: false`; `timeout-minutes: 20`; setup adds `INSTALL_JUST: true`, `INSTALL_MIGRATE: "true"`; step `Migrate production database` uses the `migrate` composite with `env: DATABASE_URL: ${{ secrets.PRODUCTION_MIGRATION_DATABASE_URL }}`; step `Deploy` uses the `deploy` composite with `RELEASE_TAG: ${{ github.ref_name }}`. |

`GitHubClient.createTag` creates a release commit whose parent is the `main` head at tag time. With `VersionUpdatingStrategy.NONE`, its tree equals the parent's tree. That is why CD promotes the parent SHA's image, and why migrations from the tag checkout match that image. The first deploy replaces the `newTag: changeme` placeholder in `k8s-personal`.

### 12.8 Secrets and prerequisites

Repository-level Actions secrets only; no GitHub environments. `tahminator/omnis` fans out its shared secrets to every personal repository. `gh secret list --repo tahminator/cal` returned `[]` during planning, so confirm the names once IaC has been applied.

| Secret                                                                                  | Use                                                                          |
| --------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------- |
| `DOCKER_HUB_PAT` (shared)                                                               | `DockerClient` as `tahminator`: build, push, promote.                        |
| `_GITHUB_APP_APP_ID`, `_GITHUB_APP_INSTALLATION_ID`, `_GITHUB_APP_PEM_CONTENT` (shared) | `GitHubClient.createWithGithubAppToken`: PR comment, release tag, GitOps PR. |
| `PRODUCTION_MIGRATION_DATABASE_URL` (cal-specific)                                      | `DATABASE_URL` for `just migrate` in CD and `/try`; TLS, migration role.     |

`SONAR_TOKEN` is also shared, but unused because cal has no Sonar project.

Pipeline 1.0.105 provides the two capabilities cal needs beyond the references: the setup input `INSTALL_GOLANGCI_LINT` (used by `backendTest`), and `LocalPostgresClient.create({ database, version })`. `test/migrations` passes `version: 19` because cal's migrations use `uuidv7()`, which needs Postgres 18 or newer.

Other prerequisites:

- Install the GitHub App on `tahminator/cal` (Contents: write, Pull requests: write) and `tahminator/k8s-personal` (Contents: write, Pull requests: write).
- Make GitHub-hosted runners able to reach the production database.
- Keep the Docker Hub image publicly readable, or provision a pull secret.
- Production nodes must support linux/amd64.
- In `k8s-personal/base/production/cal/secrets.yaml`, fill `DATABASE_URL`, `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET` and `SECRET_KEY`, then SOPS-encrypt the file. Keep the 32-byte `SECRET_KEY` stable across deployments, or stored mailbox tokens and passwords become unreadable.
- Register `https://cal.tahmid.io/auth/google/callback` (sign-in) and `https://cal.tahmid.io/mailboxes/google/callback` (adding a Gmail mailbox, [mailboxes.md](mailboxes.md)) with Google; configure DNS. The server never migrates on startup.

### 12.9 Deviations from the references

- One `linux/amd64` image and Docker repository: no arch matrix and no `-arm` repository.
- No Sonar or coverage upload and no staging deploy jobs. The `/try` and `/revert` slash commands (§12.11) are cal-specific.
- No same-repository `if` guard on `buildImage`; it runs on every PR.
- Docker Hub username is a constant (`abclang` style); there is no `DOCKER_HUB_USERNAME` secret.
- `build-image` passes `GO_VERSION`, `NODE_VERSION` and `PNPM_VERSION` build args, which `infra/Dockerfile` requires.
- Production migrations use one `DATABASE_URL` secret and the existing `just migrate` recipe, not grpc's `DATABASE_*` parts and `migrate-prod` recipe.
- `parseCiEnv` in `src/lib/env.ts` replaces inline `requiredEnv`; constants live in `src/lib/consts.ts` instead of `src/consts.ts`; scripts have a second grouping level (`pretest/backend`, `test/migrations`, …).
- Repository no-comments rule: no pin version comments.

### 12.10 Acceptance

1. `bun run --cwd .github/scripts test` passes (typecheck, oxfmt, oxlint), which is what `LINT_CI` runs.
2. `actionlint .github/workflows/ci.yaml .github/workflows/cd.yaml` passes.
3. Locally, `pretest/backend`, `pretest/frontend` and `test/backend` succeed.
4. `test/migrations` passes against `LocalPostgresClient` Postgres 19.
5. Scripts reject unknown arguments (strict yargs) and report missing environment variables.
6. `just docker-build` still builds the image with the same build arguments `build-image` passes.
7. Remote delivery is proven only by real runs once secrets exist:
   - a PR run pushes `staging-<short>` and `sha-<sha>` and comments on the PR;
   - a main run pushes `<short>` and `sha-<sha>` and creates the next tag;
   - CD promotes that image, migrates and merges the `k8s-personal` PR.

   Flux reconciliation and app health are checked separately.

### 12.11 PR slash commands

`slash.yaml` uses `tahminator/pipeline/actions/commands`, which checks that the commenter has write access and dispatches `try-command.yml` or `revert-command.yml` on the PR head ref. Both share the `deploy-production` concurrency group with CD and report through a PR comment and a status check on the PR head.

- `/try` (`src/try`): waits for the PR's `staging-<short>` image, reads the production tag from `k8s-personal`, then applies pending migrations from the PR branch to production with `just migrate` (up only, never down), then deploys the staging image with the `deploy` mechanism. The workflow installs just and golang-migrate in setup (`INSTALL_JUST: true`, `INSTALL_MIGRATE: "true"`) and passes `DATABASE_URL: ${{ secrets.PRODUCTION_MIGRATION_DATABASE_URL }}` to the script step. Migrations run only once the image exists, so a missing image never migrates production. The script reads `migrate version` before and after and reports, for example, `Migrated production from version 8 to version 13` or `No pending migrations (version 8)`. A dirty database or a failed migration fails `/try` without deploying; the PR comment and status check point to the run logs and never include raw migrate output.
- `/revert` (`src/revert`): restores the image and database state from before the PR's `/try`, as long as production still runs the tried image and the production database is still at the schema version recorded after `/try`. It first checks that the database is clean and has not advanced, rolls migrations down to the recorded pre-`/try` version, verifies the resulting version, then deploys the restored image. A dirty or changed database or a failed rollback fails without deploying.
