# AGENTS.md

sklcreds is a PWA that keeps one school login per user (school email, password and authenticator key) and hands it to the user's AI assistant through an MCP server. It is one of the apps in the forthepeople monorepo, started from a copy of [cal](../cal): a Go `package main` (`./`, app code in `./internal/`), a Vite + React PWA (`./js/`), Postgres migrations (`./db/`) and the container build (`./infra/`). Shared Go lives in the root `internal/`, shared frontend code in `packages/`.

## Read first

- The repository [AGENTS.md](../../AGENTS.md): layout, where shared and app code go, commands, pull request rules and the shared-table rule.
- The repository [STYLEGUIDE.md](../../STYLEGUIDE.md): the conventions and hard rules every app shares (no comments, natural blank lines, layering, secret handling, design language, lint, tests, database changes). Follow it for every change.
- [STYLEGUIDE.md](STYLEGUIDE.md): sklcreds' own rules on top of it (the credential set, authenticator codes, where secrets are revealed).
- [agents/plan/](agents/plan): build plans, the source of truth for behavior, endpoints, configuration, milestones and deployment.
  - [init.md](agents/plan/init.md): the base application, what was kept from cal, changed or removed (including push), configuration, migrations, milestones and manual verification.
  - [credentials.md](agents/plan/credentials.md): the credential set, authenticator parsing and RFC 6238 codes, encryption, the API endpoints and the main page.
  - [mcp.md](agents/plan/mcp.md): the `get_credentials` tool, the `sklcreds:read` scope and the consent text (now shown by auth).
  - [ci-cd.md](agents/plan/ci-cd.md): this app's CI/CD details; the shared contract is the root [agents/plan/ci-cd.md](../../agents/plan/ci-cd.md).

## Working with the plans

- Check the relevant plan before changing behavior, and update the plan in the same change when behavior deliberately differs from it.
- New features get their own file in `agents/plan/` instead of growing `init.md`. A new plan lists the sections of earlier plans it changes.
- Plans describe intended design; not everything in them is implemented yet.

## Commands and pull requests

Run commands from the repository root: `just sklcreds <recipe>` for sklcreds' recipes (`dev`, `db`, `migrate`, `migration`, `gen`, `build`, ...), and `just lint sklcreds` and `just test sklcreds` for sklcreds plus the shared code it uses. Pull requests follow the repository [AGENTS.md](../../AGENTS.md#pull-requests): DB-only PRs for `db/`, one open DB PR per app, mobile screenshots for UI changes, and `/try app=sklcreds` and `/revert app=sklcreds` to deploy and roll back.
