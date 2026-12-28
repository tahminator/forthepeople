---
name: new-app
description: How to add a new app to the forthepeople monorepo and take it to production, from its subdomain and database through the plan, the app PR, the Kubernetes manifests and secrets, to testing with /try. Use when asked to make, start, scaffold or deploy a new app next to auth, cal, eml, fin and sklcreds.
---

# New app

A new app joins auth, cal, eml, fin and sklcreds in this monorepo. It follows the same [STYLEGUIDE.md](../../../STYLEGUIDE.md) and design language, and has its own database, image, release tags and subdomain, `<app>.tahmid.io`.

The work spans three repositories:

| Repository                | What changes                                                    |
| ------------------------- | --------------------------------------------------------------- |
| `tahminator/omnis`        | DNS record for the subdomain, the database and its credentials |
| `tahminator/forthepeople` | The app, its migrations and its CI/CD entry                     |
| `tahminator/k8s-personal` | Kubernetes manifests and production secrets                     |

Below, "the user" is whoever asked for the app, and tahminator owns the infrastructure. They may be the same person. Two steps can only be done by tahminator, so stop there and hand the user a message they can forward. If you can't push to `omnis` or `k8s-personal`, ask the user for access or open the PR from a fork.

## 1. Name

Agree on the name with the user first. It becomes the directory, subdomain, database, Docker image and release tag prefix, so it is hard to change later. Use lowercase letters only, because `parseReleaseTag` accepts nothing else, and keep it short like the others. Check that the subdomain is free in `omnis`.

## 2. Subdomain and database

Open one PR in `tahminator/omnis` with three changes. Its README's Postgres section explains how they work.

1. One record in `RECORDS["tahmid.io"].A` in `src/cloudflare/dns/inputs.ts`, after `cal`:

   ```ts
   {
     name: "<app>",
     value: K8S_IP_ADDR,
   },
   ```

   Leave out `bootstrapId`, which only imports records that already exist.

2. The database in `DATABASES` in `src/postgres/databases/inputs.ts`, owned by `forthepeople-sa`, the role that owns every forthepeople database and that both migrations and the apps connect as:

   ```ts
   "<app>": { connectionLimit: -1, owner: "forthepeople-sa", bootstrap: false },
   ```

3. `<app>` in the list of apps in `forthepeople-sa`'s `manifests` in `src/postgres/roles/inputs.ts`.

Run `bun run test`, and check that the PR's Pulumi preview creates one DNS record and one database and changes nothing else.

Merging applies it. The deploy creates the empty database; migrations create the tables later. It also writes `base/production/<app>/secrets.yaml` in `k8s-personal`, an encrypted `Secret` named `<app>-production-secrets` holding `POSTGRES_{HOST,PORT,DATABASE,USERNAME,PASSWORD}` for `forthepeople-sa`, and merges that itself.

**Hand back to the user.** Give them the PR link and ask them to have tahminator approve and merge it.

You can write the plan and build the app while you wait. It must be merged before you start step 5.

## 3. Plan

Write the plan before any code, in `apps/<app>/agents/plan/init.md`, and share it with the user. Ask only about choices that change what the app does. Later features get their own plan files. Cover:

- **Base features**: what the first version does, and what it leaves out.
- **Backend**: tables and migrations, domain types, services, external providers, API endpoints, scheduled jobs, MCP tools and scopes.
- **Frontend**: routes, tabs, main screens with their loading, empty and error states, settings rows, and which `packages/ui` and `packages/platform` pieces each one uses.
- **Secrets and configuration**: every environment variable, whether it is a secret, and where its value comes from. Include OAuth callbacks to register and APIs to enable.
- **CI/CD**: the entries in step 4, plus anything the existing pipeline does not cover.
- **Milestones** and how to verify each one by hand.

## 4. Build the app

Copy the closest existing app and strip what is specific to it. Read its `AGENTS.md`, `STYLEGUIDE.md` and `agents/plan/init.md` first: cal's and eml's `init.md` list what they kept, changed and removed when they were copied. Leave no trace of the old app in names, metric prefixes, scopes, cookies, local storage keys, terms text or icons.

Inside `apps/<app>/`, match the layout in [AGENTS.md](../../../AGENTS.md#layout). In particular:

- **Shared tables**: copy the migrations for the tables in [Shared tables](../../../AGENTS.md#shared-tables). They must match `shared-schema.json`, so don't regenerate it for a new app. Renumber from `000001` without gaps.
- **Local ports**: choose Postgres, API and web ports no other app uses, in `infra/compose.yaml`, `.env.example` and `js/vite.config.ts`.
- **Dockerfile**: rename every path and the binary.
- **Icons**: the wordmark `<app>.` in Inter Display ExtraBold on the same rounded square as the others, black on white and white on black, generated with `@vite-pwa/assets-generator` plus the Apple touch icons.
- **Design**: build from the [shared design language](../../../STYLEGUIDE.md#shared-design-language). `src/index.css` imports the shared theme and adds only the app's own tokens.
- **Docs**: `README.md`, `AGENTS.md`, `STYLEGUIDE.md` and `agents/plan/ci-cd.md`.

Then add the app everywhere the repository lists its apps:

| File                                                           | Change                                                                                       |
| -------------------------------------------------------------- | -------------------------------------------------------------------------------------------- |
| `.github/scripts/src/lib/consts.ts`                            | `APPS`. CI, CD, `/try` and `/revert` derive the rest from it                                 |
| `Justfile`                                                     | `apps` and a `mod` entry                                                                     |
| `.golangci.yml`                                                | The app's depguard rules, and the gosec exclusions if it has the same kind of files         |
| `tools/secretguard/main.go`                                    | `revealAllowed` and `ciphertextAllowed`, only for packages that need them                    |
| `packages/platform/typecheck.ts`, `tsconfig.json`              | The app list and a reference to a new `tsconfig.<app>.json`                                  |
| `packages/config/oxfmtrc.json`                                 | An override like cal's, only if the app's `index.css` adds its own tokens                    |
| `pnpm-lock.yaml`                                               | Run `pnpm install`                                                                           |
| `README.md`, `AGENTS.md`, `STYLEGUIDE.md`, `agents/plan/ci-cd.md`, `pr-slash-commands` | Every list of the apps, and "three apps"                             |

This list can go stale, so also run `git grep -nw fin -- ':!apps'` and check every hit.

GitHub Actions needs no new secrets: `forthepeople-sa` owns every app's database, omnis publishes its credentials as the shared `PRODUCTION_MIGRATION_DATABASE_*` secrets, and the database name comes from the app name.

Open one PR with the app and its first migrations. The DB-only rule starts once main has migrations for the app. Run `just lint <app>`, `just test <app>` and `just <app> docker-build`, include the mobile screenshots, and wait for CI to push the staging image. It touches shared files, so CI runs for every app.

Don't merge this PR yet. Merging starts CD, which fails while `k8s-personal` has no manifests for the app.

## 5. Manifests and secrets

Once the app PR is ready to test, open a PR in `tahminator/k8s-personal`, even if no secret values exist yet. Branch from a `main` that already has the `base/production/<app>/secrets.yaml` omnis wrote in step 2. Copy an existing app and rename it:

- `base/production/<app>/`: `certificate.yaml`, `deployment.yaml`, `ingress.yaml`, `kustomization.yaml`, `monitor.yaml` and `service.yaml`. Keep `secrets.yaml` in `kustomization.yaml`'s resources, but don't copy or rewrite the file. In `deployment.yaml`, drop the other app's own variables, such as `EMBED_ALLOWED_ORIGINS` or `CAL_URL`, and add the new app's non-secret ones. Keep the `DATABASE_URL` entry, which builds the connection string from the secret's `POSTGRES_*` keys:

  ```yaml
  - name: DATABASE_URL
    value: postgres://$(POSTGRES_USERNAME):$(POSTGRES_PASSWORD)@$(POSTGRES_HOST):$(POSTGRES_PORT)/$(POSTGRES_DATABASE)?sslmode=require
  ```
- `environments/production/<app>/`: `kustomization.yaml` and `sync.yaml`.
- `environments/production/kustomization.yaml`: add `./<app>`.

In `kustomization.yaml`, set `newTag` to `sha-<full commit SHA>` of the app PR's latest built commit. CI pushes the same image as `staging-<short SHA>`, but `/try` refuses to deploy a tag production already runs, so starting from the `staging-` tag blocks the first `/try` of that commit.

`secrets.yaml` is already encrypted, so the other secrets can only be added by someone who can decrypt it. List every key the app still needs: the ones below plus the app's own secrets from the plan, checked against its `config.go` and `internal/envconfig/base.go`. Never add or edit the `POSTGRES_*` keys, because omnis overwrites them on every deploy.

Check that `kubectl kustomize base/production/<app>` and `kubectl kustomize environments/production` both render.

**Hand back to the user.** Give them the PR link and ask them to pass it to tahminator, who needs to:

1. Add `<app>=https://<app>.tahmid.io` to auth's `SSO_CLIENTS` (and to `SSO_GOOGLE_CLIENTS` if it links Google accounts), and give the deployment a `ServiceAccount` named `<app>` in `production` with a projected token of audience `auth` at `/var/run/secrets/tokens/auth`; auth generates the app's `SECRET_KEY` on its first start; the app signs in through auth ([agents/plan/auth.md](../../../agents/plan/auth.md)). Register any other Google callbacks in the plan, such as for linking accounts.
2. Add the listed keys with `just edit base/production/<app>/secrets.yaml`, which decrypts and re-encrypts the file, and push to the PR branch.

Say where each value comes from:

| Key                              | Value                                                                                                     |
| -------------------------------- | --------------------------------------------------------------------------------------------------------- |
| `VAPID_PUBLIC_KEY`, `_PRIVATE_KEY` | `just <app> vapid-keys`                                                                                 |
| `VAPID_SUBJECT`                  | A `mailto:` or `https://` address                                                                         |

## 6. Merge the manifests

Before merging, check that:

- the omnis PR is merged and `<app>.tahmid.io` resolves, because the TLS certificate depends on it;
- `secrets.yaml` on the PR branch still has its `sops:` block and now holds every listed key. The app refuses to start without them.

Then merge the PR, or let tahminator merge it. Flux applies it within a few minutes. The app should start and answer on `/version`, but sign-in fails until the first `/try` creates the tables.

## 7. Test

1. Comment `/try app=<app>` on the app PR. It runs the migrations and deploys the PR's image. Always name the app, because this PR affects all of them. See [pr-slash-commands](../pr-slash-commands/SKILL.md).
2. After the first `/try`, ask tahminator to give the testers access to the app at `auth.tahmid.io/admin` (or `just auth seed <email> <app>` against auth's database). Nobody can sign in until then.
3. Ask the user to test. Fix what they find, push, wait for the image and `/try` again.

Once a `/try` has applied a migration, don't edit it, because it won't run again. Add a new one. Don't count on `/revert` to undo the first `/try`: it can't roll the database back to no migrations at all, so it fails and leaves production as it was. Fix forward and `/try` again.

When the user is happy, merge the app PR. It releases `<app>/2.0.0`, along with a new patch version of every other app. From then on the app follows the normal rules in [AGENTS.md](../../../AGENTS.md#pull-requests), including DB-only PRs for migrations.
