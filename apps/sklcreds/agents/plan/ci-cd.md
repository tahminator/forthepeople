# sklcreds — CI/CD plan

sklcreds joined the forthepeople monorepo as a new app, so it never had a pipeline of its own. The one pipeline in the root `.github/` builds, tags and deploys it like cal, eml and fin. Its contract, §12 with the same section numbers (§12.11 for the PR slash commands), is in [the root ci-cd.md](../../../../agents/plan/ci-cd.md).

For sklcreds specifically:

- `sklcreds` is in `APPS` in `.github/scripts/src/lib/consts.ts`, from which CI, CD, `/try` and `/revert` derive the rest.
- Image `tahminator/sklcreds`, manifest `base/production/sklcreds/kustomization.yaml` in `k8s-personal`, migrations in `apps/sklcreds/db`, production database `sklcreds` owned by `forthepeople-sa` on the shared `PRODUCTION_MIGRATION_DATABASE_*` server. GitHub Actions needs no new secrets.
- Release tags are `sklcreds/X.Y.Z`, starting at `sklcreds/2.0.0` like every app in the monorepo.
- `/try app=sklcreds` and `/revert app=sklcreds` deploy and roll back sklcreds from a PR; the `/try` state lives in the PR comment keyed `sklcreds-production-try`.
- The bootstrap PR carries every migration with the app, which the migration check allows only because main has no sklcreds migrations yet. Every later migration is a DB-only PR.
- Production runs from `sklcreds-production-secrets`: the `POSTGRES_*` keys omnis writes (the deployment builds `DATABASE_URL` from them), and nothing else since [auth.md](../../../../agents/plan/auth.md): the `SECRET_KEY` lives in auth. There are no `VAPID_*` keys ([init.md](init.md) §4).
- Register `https://sklcreds.tahmid.io/auth/google/callback` with Google. Keep sklcreds' key in auth stable (import it with `just auth import-key sklcreds` before the switch), or every saved password and authenticator key becomes unreadable.
