# auth — CI/CD plan

auth joined the forthepeople monorepo as a new app, so it never had a pipeline of its own. The one pipeline in the root `.github/` builds, tags and deploys it like the other apps. Its contract, §12 with the same section numbers (§12.11 for the PR slash commands), is in [the root ci-cd.md](../../../../agents/plan/ci-cd.md).

For auth specifically:

- `auth` is in `APPS` in `.github/scripts/src/lib/consts.ts`, from which CI, CD, `/try` and `/revert` derive the rest.
- Image `tahminator/auth`, manifest `base/production/auth/kustomization.yaml` in `k8s-personal`, migrations in `apps/auth/db`, production database `auth` owned by `forthepeople-sa` on the shared `PRODUCTION_MIGRATION_DATABASE_*` server. GitHub Actions needs no new secrets.
- Release tags are `auth/X.Y.Z`, starting at `auth/2.0.0` like every app in the monorepo.
- `/try app=auth` and `/revert app=auth` deploy and roll back auth from a PR; the `/try` state lives in the PR comment keyed `auth-production-try`.
- The bootstrap PR carries every migration with the app, which the migration check allows only because main has no auth migrations yet. Every later migration is a DB-only PR.
- Production runs from `auth-production-secrets`: the `POSTGRES_*` keys omnis writes (the deployment builds `DATABASE_URL` from them), plus `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET` and `SECRET_KEY`, nothing else. `SSO_CLIENTS` and `SSO_GOOGLE_CLIENTS` are plain variables in the deployment, which also exposes port `8081` on the in-cluster Service only.
- Register `https://auth.tahmid.io/auth/google/callback` with Google.
