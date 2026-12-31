# spot — CI/CD plan

spot joined the forthepeople monorepo as a new app, so it never had a pipeline of its own. The one pipeline in the root `.github/` builds, tags and deploys it like the others. Its contract, §12 with the same section numbers (§12.11 for the PR slash commands), is in [the root ci-cd.md](../../../../agents/plan/ci-cd.md).

For spot specifically:

- `spot` is in `APPS` in `.github/scripts/src/lib/consts.ts`, from which CI, CD, `/try` and `/revert` derive the rest.
- Image `tahminator/spot`, manifest `base/production/spot/kustomization.yaml` in `k8s-personal`, migrations in `apps/spot/db`, production database `spot` owned by `forthepeople-sa` on the shared `PRODUCTION_MIGRATION_DATABASE_*` server. GitHub Actions needs one extra secret, `SPOT_UPDATE_KEY`, the private key that signs desktop updates, which omnis publishes.
- Release tags are `spot/X.Y.Z`, starting at `spot/2.0.0` like every app in the monorepo.
- `/try app=spot` and `/revert app=spot` deploy and roll back spot from a PR; the `/try` state lives in the PR comment keyed `spot-production-try`.
- The bootstrap PR carries every migration with the app, which the migration check allows only because main has no spot migrations yet. Every later migration is a DB-only PR.
- Production runs from `spot-production-secrets`: the `POSTGRES_*` keys omnis writes (the deployment builds `DATABASE_URL` from them), plus `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET`, `SPOTIFY_CLIENT_ID`, `SPOTIFY_CLIENT_SECRET` and `SECRET_KEY`. There are no `VAPID_*` keys, because spot sends no push notifications.
- Register `https://spot.tahmid.io/auth/google/callback` with Google and `https://spot.tahmid.io/spotify/callback` in the Spotify app. Keep `SECRET_KEY` stable across deployments, or every Spotify connection becomes unreadable.
- Every `spot/X.Y.Z` tag gets a GitHub release with the Mac and Windows apps and the signed `spot-update.json` attached, and a changelog of the commits that affect spot in its description (`releaseDesktop` in §12.7). `just spot desktop` builds the Mac app by hand and `just spot desktop-build-windows` the Windows one. CI on pull requests compiles only its Linux stub and runs its tests; `just spot check-desktop` typechecks the macOS and Windows files from any computer.
