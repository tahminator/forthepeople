<a id="readme-top"></a>

<h1>
  <a href="https://spot.tahmid.io">
    <img src="js/public/logo.svg" alt="Logo" width="40" height="40" align="absmiddle">
  </a>
  <a href="https://spot.tahmid.io">
    spot
  </a>
</h1>

[![PROD VERSION](https://img.shields.io/badge/dynamic/json?label=PROD%20VERSION&query=$.version&style=flat&url=https://spot.tahmid.io/version)](https://spot.tahmid.io/version)
[![GO](https://img.shields.io/badge/Go-1.27-00add8?style=flat&logo=go&logoColor=white)](https://go.dev/)
[![REACT](https://img.shields.io/badge/React-19-61dafb?style=flat&logo=react&logoColor=black)](https://react.dev/)
[![POSTGRES 18+](https://img.shields.io/badge/Postgres-18%2B-4169e1?style=flat&logo=postgresql&logoColor=white)](https://www.postgresql.org/)

A Spotify client that looks and works like the other apps here. spot is a self-hosted, installable mobile-first PWA, and the same app also runs in its own window on a Mac. It plays music itself through Spotify's [Web Playback SDK](https://developer.spotify.com/documentation/web-playback-sdk) or controls whatever device Spotify is already playing on.

spot lives in the [forthepeople](../../README.md) monorepo with [cal](../cal), [eml](../eml), [fin](../fin) and [sklcreds](../sklcreds). [`agents/plan/init.md`](./agents/plan/init.md) covers how it works and what it leaves out.

## Features

- Home with recently played albums, your playlists, top songs and top artists
- Search for songs, artists, albums and playlists
- Library with Liked Songs, playlists, saved albums and followed artists, kept on the device so it opens without waiting
- Playback with seek, volume, shuffle, repeat, the queue, and a device picker that moves the music between devices
- Lyrics that follow the song, from [LRCLIB](https://lrclib.net)
- Like songs, albums, playlists and artists, and add songs to a playlist or the queue
- Keyboard shortcuts: Space plays and pauses, Shift with the arrow keys skips, and / opens search
- A Mac and Windows app with the same Google sign-in and allow-list as the web app
- An [MCP](https://modelcontextprotocol.io/) server at `/mcp` (OAuth protected) with tools to see and, when allowed, control what is playing

Playing music needs Spotify Premium. A Spotify app in development mode allows five users, and each one has to be added in the developer dashboard.

## Structure

- The backend is written in [Go](https://go.dev/) with [Huma](https://huma.rocks/) for the OpenAPI-first HTTP API, and talks to [PostgreSQL](https://www.postgresql.org/). The browser talks to Spotify directly with short-lived access tokens; the server only keeps the refresh token. Sign-in, sessions, the OAuth server, encryption and the HTTP and Postgres plumbing are shared with the other apps in the repository's [`internal/`](../../internal/).
  - [Goto `internal/`](./internal/)
- The database schema is managed with [golang-migrate](https://github.com/golang-migrate/migrate) migrations.
  - [Goto `db/`](./db/)
- The frontend is a [React 19](https://react.dev/) + [Vite](https://vite.dev/) PWA with [Tailwind](https://tailwindcss.com/), [TanStack Query](https://tanstack.com/query) and a typed client generated from the OpenAPI schema. Components, settings and account pages come from the shared [`packages/`](../../packages/).
  - [Goto `js/`](./js/)
- The container image is a multi-stage [Docker](https://www.docker.com/) build that serves the API and the built frontend from one binary.
  - [Goto `infra/`](./infra/)
- The Mac and Windows app is a [Wails](https://v3.wails.io/) window around the same frontend, with a small Go backend of its own.
  - [Goto `cmd/desktop/`](./cmd/desktop/)
- CI/CD runs on [GitHub Actions](https://github.com/features/actions) from the repository root, shared by every app. PRs that affect spot build a staging image, `main` tags a `spot/<version>` release, and tags deploy to Kubernetes through a GitOps PR. Each release also gets the Mac and Windows apps, built next to the deployment. Commenting `/try app=spot` on a PR deploys its image.
  - [Goto `.github/`](../../.github/)
- Design docs live in [`agents/plan/`](./agents/plan/), and agent conventions in [`AGENTS.md`](./AGENTS.md) and [`STYLEGUIDE.md`](./STYLEGUIDE.md), on top of the repository's [`AGENTS.md`](../../AGENTS.md) and [`STYLEGUIDE.md`](../../STYLEGUIDE.md).

### Directory tree

```
apps/spot
├── main.go, serve.go, openapi.go   # CLI entrypoint: serve, openapi
├── internal
│   ├── handler                     # HTTP handlers, request/response types, error mapping
│   ├── service                     # the Spotify connection: connect, disconnect, access tokens
│   ├── spotify                     # Spotify's OAuth and the calls the server makes
│   ├── repository                  # Postgres queries
│   ├── domain                      # core types, scope, terms date
│   ├── mcpserver                   # the MCP tools: what is playing, search, playback control
│   └── config, server, metrics     # env config, routes and OAuth resources, Prometheus metrics
├── cmd/desktop                     # the Mac and Windows app: window, sign-in, Keychain, proxy to the server
├── db                              # numbered up/down migrations
│   └── seed                        # optional local sample data
├── js                              # React PWA
│   └── src
│       ├── app                     # routes, mirroring the URL structure
│       ├── lib                     # player, Spotify client, queries
│       ├── app-config.tsx          # the app's AppConfig
│       ├── server-paths.ts         # paths the Go server answers
│       └── sw.ts                   # service worker
├── infra                           # Dockerfile and local Postgres compose file
├── agents/plan                     # feature plans
└── Justfile                        # spot's recipes: just spot <recipe>
```

Shared code lives outside `apps/spot`: Go in [`internal/`](../../internal/), the seed command in [`cmd/seed`](../../cmd/seed/), lint tools in [`tools/`](../../tools/), and frontend packages in [`packages/`](../../packages/).

## Setup

### Requirements

Go, Node, [pnpm](https://pnpm.io/), [just](https://github.com/casey/just), Docker, golangci-lint, golang-migrate and jq.

### Running locally

spot's local ports (Postgres `5436`, API `8083`, web `5176`) differ from the other apps' so they all run side by side.

Run every command from the repository root.

1. In [Spotify's developer dashboard](https://developer.spotify.com/dashboard), add the redirect URI `http://127.0.0.1:5176/spotify/callback` to your app. Spotify refuses `localhost`, so open spot at `127.0.0.1` too.
2. Copy `apps/spot/.env.example` to `apps/spot/.env`, fill in your Google OAuth client and the Spotify app's client ID and secret, and generate a `SECRET_KEY` with the command in the file. Register `http://127.0.0.1:5176/auth/google/callback` with the Google OAuth client.
3. Install, start Postgres and migrate:

   ```sh
   just install
   just spot db
   just spot migrate
   ```

4. Allow yourself in:

   ```sh
   just spot seed-admin you@example.com
   ```

5. Run `just spot dev` and open http://127.0.0.1:5176.

> [!TIP]
> Mobile browsers must install the PWA before signing in. To use a desktop tab during development, set `VITE_SKIP_INSTALL_GATE=true` in `apps/spot/js/.env.local`.

### The Mac and Windows apps

Every [`spot/<version>` release](https://github.com/tahminator/forthepeople/releases) has both attached, for Macs with Apple silicon and for 64-bit Windows. They aren't signed by Apple or Microsoft, so both systems warn you the first time. The release says how to open them.

To build the Mac app yourself, you need a Mac with Xcode's command line tools, and a running spot server to sign in to. It uses `https://spot.tahmid.io` unless you set `SPOT_SERVER_URL` in `apps/spot/.env`.

1. Run `just install`, then `just spot desktop`.
2. Click **Sign in with Google** and finish in your browser. Only people allowed in **Settings → Admin** get in, and removing someone there signs their app out within about a minute.
3. Connect Spotify if you haven't on the web app.

`just spot desktop-install` builds it and copies it to `/Applications`. `just spot desktop-build-windows` builds `apps/spot/bin/spot.exe` from any computer. A build without a version calls itself 0.0.0, and only released builds can update themselves.

### Commands

```sh
just spot dev           # Postgres, migrations, codegen, API and web
just lint spot          # Go and frontend checks for spot and the shared code it uses
just test spot          # backend tests for spot and the shared code
just spot migration x   # new migration pair in apps/spot/db
just --list --list-submodules   # everything else
```

## Deploying

The server listens on `:8080` and also serves `/openapi.json`, `/swagger`, `/healthz`, `/readyz` and `/metrics`. Block `/metrics` at the ingress because it includes per-user data.

- Migrations never run on startup. Apply them with `just spot migrate` against the target database first.
- Production needs a public HTTPS URL, a cookie domain, secure cookies, Google OAuth credentials with `<PUBLIC_URL>/auth/google/callback` registered, a Spotify app with `<PUBLIC_URL>/spotify/callback`, and a `SECRET_KEY` that never changes.
- Bootstrap the first admin once with `just spot seed-admin <email>`. Admins manage everyone else from the Admin page.
- Build the image from the repository root with `just spot docker-build` (or `docker build -f apps/spot/infra/Dockerfile .`).

See [`agents/plan/ci-cd.md`](./agents/plan/ci-cd.md) for the CI/CD contract and [`agents/plan/init.md`](./agents/plan/init.md) for configuration.
