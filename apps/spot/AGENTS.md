# AGENTS.md

spot is a Spotify client in the forthepeople monorepo. The same frontend (`./js/`) runs in two places: as a PWA behind a Go server (`package main` in `./`, app code in `./internal/`, migrations in `./db/`, container build in `./infra/`), and as a Mac and Windows app in a Wails window (`./cmd/desktop/`), which has its own small backend and needs no server. Shared Go lives in the root `internal/`, shared frontend code in `packages/`.

## Read first

- The repository [AGENTS.md](../../AGENTS.md): layout, where shared and app code go, commands, pull request rules and the shared-table rule.
- The repository [STYLEGUIDE.md](../../STYLEGUIDE.md): the conventions and hard rules every app shares. Follow it for every change.
- [STYLEGUIDE.md](STYLEGUIDE.md): spot's own rules on top of it.
- [agents/plan/](agents/plan): the source of truth for behavior, endpoints, configuration and deployment.
  - [init.md](agents/plan/init.md): how spot works, the player, the Spotify connection, the desktop app, configuration, and what is left out.
  - [lyrics.md](agents/plan/lyrics.md): where lyrics come from, how a song is matched and what the Lyrics sheet does.
  - [mcp.md](agents/plan/mcp.md): the playback tools, the `spot:read` and `spot:control` scopes and the consent text.
  - [ci-cd.md](agents/plan/ci-cd.md): this app's CI/CD details; the shared contract is the root [agents/plan/ci-cd.md](../../agents/plan/ci-cd.md).

## Working with the plans

- Check the relevant plan before changing behavior, and update it in the same change when behavior deliberately differs.
- New features get their own file in `agents/plan/` instead of growing `init.md`.

## Commands and pull requests

Run commands from the repository root: `just spot <recipe>` for spot's recipes (`dev`, `db`, `migrate`, `gen`, `build`, `desktop`, `check-desktop`, ...), and `just lint spot` and `just test spot` for spot plus the shared code it uses. Run `just spot check-desktop` after changing `cmd/desktop`, because CI only compiles its Linux stub. Pull requests follow the repository [AGENTS.md](../../AGENTS.md#pull-requests).
