# cal — CI/CD plan

cal's pipeline was carried over from eml's `agents/plan/ci-cd.md` with every name changed from eml to cal. Since cal, eml and fin moved into the forthepeople monorepo, one pipeline in the root `.github/` builds, tags and deploys every app. Its contract, §12 with the same section numbers (§12.11 for the PR slash commands), is in [the root ci-cd.md](../../../../agents/plan/ci-cd.md), and §12.12 there lists what changed from the per-repository pipeline.

For cal specifically:

- Image `tahminator/cal`, manifest `base/production/cal/kustomization.yaml` in `k8s-personal`, migrations in `apps/cal/db`, production database `cal` on the shared `PRODUCTION_MIGRATION_DATABASE_*` server.
- Release tags are `cal/X.Y.Z`, starting at `cal/2.0.0` (the standalone repository ended at `1.0.12`).
- `/try app=cal` and `/revert app=cal` deploy and roll back cal from a PR; the `/try` state lives in the PR comment keyed `cal-production-try`.
- Register `https://cal.tahmid.io/auth/google/callback` (sign-in) and `https://cal.tahmid.io/accounts/google/callback` (adding a Google account, [accounts.md](accounts.md)) with Google. Keep cal's `SECRET_KEY` (held by auth since [auth.md](../../../../agents/plan/auth.md), imported with `just auth import-key cal`) stable across deployments, or stored refresh tokens become unreadable and every embed token becomes invalid.
