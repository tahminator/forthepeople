# AGENTS.md

auth is the single sign-on service for the forthepeople apps (`auth.tahmid.io`): the only place that talks to Google for sign-in and the one allow-list with per-app access and admins. It is an app in the monorepo like the others: a Go `package main` (`./`, app code in `./internal/`, the `./cmd/seed` and `./cmd/import` commands), a Vite + React web app (`./js/`), Postgres migrations (`./db/`) and the container build (`./infra/`). Shared Go lives in the root `internal/`, shared frontend code in `packages/`.

## Read first

- The repository [AGENTS.md](../../AGENTS.md): layout, where shared and app code go, commands, pull request rules and the shared-table rule.
- The repository [STYLEGUIDE.md](../../STYLEGUIDE.md): the conventions and hard rules every app shares. Follow it for every change.
- [STYLEGUIDE.md](STYLEGUIDE.md): auth's own rules on top of it (clients, access rules, events, secrets, no PWA).
- The root [agents/plan/auth.md](../../agents/plan/auth.md): the design across every app, the migration and rollout.
- [agents/plan/](agents/plan): auth's own plans, the source of truth for its behavior, endpoints, configuration and verification.
  - [init.md](agents/plan/init.md): the base service, what was kept from sklcreds, what is new, configuration, migrations and manual verification.
  - [mcp.md](agents/plan/mcp.md): auth as the only MCP authorization server: resources, signed access tokens, the consent and connected apps pages. Changes init.md §5.5, §5.6 and §6.
  - [ci-cd.md](agents/plan/ci-cd.md): this app's CI/CD details; the shared contract is the root [agents/plan/ci-cd.md](../../agents/plan/ci-cd.md).

## Working with the plans

- Check the relevant plan before changing behavior, and update the plan in the same change when behavior deliberately differs from it.
- New features get their own file in `agents/plan/` instead of growing `init.md`. A new plan lists the sections of earlier plans it changes.

## Commands and pull requests

Run commands from the repository root: `just auth <recipe>` for auth's recipes (`dev`, `db`, `migrate`, `migration`, `seed`, `seed-admin`, `seed-dev`, `import`, `gen`, `build`, ...), and `just lint auth` and `just test auth` for auth plus the shared code it uses. Pull requests follow the repository [AGENTS.md](../../AGENTS.md#pull-requests): DB-only PRs for `db/`, one open DB PR per app, mobile screenshots for UI changes, and `/try app=auth` and `/revert app=auth` to deploy and roll back.
