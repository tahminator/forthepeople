# eml — CI/CD plan

eml's pipeline was carried over from fin's `agents/plan/init.md` §12 with every name changed from fin to eml. Since cal, eml and fin moved into the forthepeople monorepo, one pipeline in the root `.github/` builds, tags and deploys every app. Its contract, §12 with the same section numbers (§12.11 for the PR slash commands), is in [the root ci-cd.md](../../../../agents/plan/ci-cd.md), and §12.12 there lists what changed from the per-repository pipeline.

For eml specifically:

- Image `tahminator/eml`, manifest `base/production/eml/kustomization.yaml` in `k8s-personal`, migrations in `apps/eml/db`, production database `eml` on the shared `PRODUCTION_MIGRATION_DATABASE_*` server.
- Release tags are `eml/X.Y.Z`, starting at `eml/2.0.0` (the standalone repository ended at `1.0.28`).
- `/try app=eml` and `/revert app=eml` deploy and roll back eml from a PR.
- Register `https://eml.tahmid.io/auth/google/callback` (sign-in) and `https://eml.tahmid.io/mailboxes/google/callback` (adding a Gmail mailbox, [mailboxes.md](mailboxes.md)) with Google. Keep eml's `SECRET_KEY` (held by auth since [auth.md](../../../../agents/plan/auth.md), imported with `just auth import-key eml`) stable across deployments, or stored mailbox tokens and passwords become unreadable.
