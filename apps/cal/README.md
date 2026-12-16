<a id="readme-top"></a>

<h1>
  <a href="https://cal.tahmid.io">
    <img src="js/public/logo.svg" alt="Logo" width="40" height="40" align="absmiddle">
  </a>
  <a href="https://cal.tahmid.io">
    cal
  </a>
</h1>

[![PROD VERSION](https://img.shields.io/badge/dynamic/json?label=PROD%20VERSION&query=$.version&style=flat&url=https://cal.tahmid.io/version)](https://cal.tahmid.io/version)
[![GO](https://img.shields.io/badge/Go-1.27-00add8?style=flat&logo=go&logoColor=white)](https://go.dev/)
[![REACT](https://img.shields.io/badge/React-19-61dafb?style=flat&logo=react&logoColor=black)](https://react.dev/)
[![POSTGRES 18+](https://img.shields.io/badge/Postgres-18%2B-4169e1?style=flat&logo=postgresql&logoColor=white)](https://www.postgresql.org/)

Calendar for the people. cal is a self-hosted, installable mobile-first PWA calendar client. Sign in with Google, add your Gmail and Google Workspace accounts, and see one account's calendars or all of them at once.

cal started as a copy of [eml](https://github.com/tahminator/eml) and keeps its stack, tooling, CI/CD and design language. [`agents/plan/init.md`](./agents/plan/init.md) lists what came from eml, what was repurposed and what is new. cal also serves the live event card eml shows for calendar invites.

## Features

- Google sign-in for an admin-managed allow-list, operator terms, and self-service account deletion
- Google accounts, personal and Workspace, with an **All calendars** view and per-calendar visibility
- Schedule, Day, Week and Month views, and a rich event card with guests, responses and a Join button
- Create, edit and delete events with guests, optional guests, a hidden guest list, Google Meet and repeats
- Event drafts saved as you type, and answering invitations
- Event search
- Push notifications for new invitations and reminders before events
- A live event widget that [eml](https://github.com/tahminator/eml) embeds for calendar invites
- An [MCP](https://modelcontextprotocol.io/) server for reading calendars and preparing events
- Installable PWA with an install guide and update prompt

## Structure

- The backend is written in [Go](https://go.dev/) with [Huma](https://huma.rocks/) for the OpenAPI-first HTTP API, and talks to [PostgreSQL](https://www.postgresql.org/) and the Google Calendar API.
  - [Goto `internal/`](./internal/)
- The database schema is managed with [golang-migrate](https://github.com/golang-migrate/migrate) migrations.
  - [Goto `db/`](./db/)
- The frontend is a [React 19](https://react.dev/) + [Vite](https://vite.dev/) PWA with [Tailwind](https://tailwindcss.com/), [TanStack Query](https://tanstack.com/query) and a typed client generated from the OpenAPI schema.
  - [Goto `js/`](./js/)
- The container image is a multi-stage [Docker](https://www.docker.com/) build that serves the API and the built frontend from one binary.
  - [Goto `infra/`](./infra/)
- CI/CD runs on [GitHub Actions](https://github.com/features/actions). PRs build a staging image, `main` tags a release, and tags deploy to Kubernetes through a GitOps PR. Commenting `/try` on a PR deploys its image.
  - [Goto `.github/`](./.github/)
- Design docs live in [`agents/plan/`](./agents/plan/), and agent conventions in [`AGENTS.md`](./AGENTS.md) and [`STYLEGUIDE.md`](./STYLEGUIDE.md).

### Directory tree

```
cal
├── main.go, serve.go, openapi.go   # CLI entrypoint: serve, openapi
├── mcp_adapters.go                 # services adapted to the MCP server's interfaces
├── internal
│   ├── handler                     # HTTP handlers and request/response types
│   ├── service                     # business logic: accounts, sync, events, drafts, embed, push
│   ├── repository                  # Postgres queries
│   ├── domain                      # core types
│   ├── calendar                    # provider interface; google/ implements it over the Calendar API
│   ├── identity                    # Google sign-in
│   ├── oauth, mcpserver            # OAuth authorization server and MCP server
│   ├── push                        # Web Push notifications
│   ├── encryption, secret          # AES-GCM for stored refresh tokens, secret strings
│   └── config, server, metrics     # env config, router, Prometheus metrics
├── db                              # numbered up/down migrations
│   └── seed                        # optional local sample data
├── cmd                             # seed command
├── js                              # React PWA
│   ├── embed.html                  # the framed event widget for eml
│   └── src
│       ├── app                     # routes, mirroring the URL structure
│       ├── components              # shared UI, including the event card
│       ├── lib                     # API client, queries, time formatting
│       └── sw.ts                   # service worker
├── infra                           # Dockerfile and local Postgres compose file
├── agents/plan                     # feature plans
├── tools                           # lint rules: no code comments, secret handling
├── .github                         # workflows, composite actions, scripts
└── Justfile                        # every dev command
```

## Setup

### Requirements

Go, Node, [pnpm](https://pnpm.io/), [just](https://github.com/casey/just), Docker, golangci-lint, golang-migrate and jq.

### Running locally

cal's local ports (Postgres `5434`, API `8081`, web `5174`) differ from eml's so both run side by side.

1. Copy `.env.example` to `.env`, fill in your Google OAuth client, and generate a `SECRET_KEY` with the command in the file. Keep that key: stored refresh tokens can't be decrypted without it.
2. Enable the Google Calendar API and People API on the client's project, and register `http://localhost:5174/auth/google/callback` and `http://localhost:5174/accounts/google/callback`.
3. Install, start Postgres and migrate:

   ```sh
   just install
   just db
   just migrate
   ```

4. Allow yourself in:

   ```sh
   just seed-admin you@example.com
   ```

5. Run `just dev` and open http://localhost:5174.

To try the eml widget locally, set `EMBED_ALLOWED_ORIGINS=http://localhost:5173` here and `CAL_URL=http://localhost:5174` in eml.

> [!TIP]
> Mobile browsers must install the PWA before signing in. To use a desktop tab during development, set `VITE_SKIP_INSTALL_GATE=true` in `js/.env.local`.

### Commands

```sh
just dev          # Postgres, migrations, codegen, API and web
just lint         # Go and frontend checks
just test         # backend tests
just migration x  # new migration pair
just --list       # everything else
```

## Deploying

The server listens on `:8080` and also serves `/openapi.json`, `/swagger`, `/healthz`, `/readyz` and `/metrics`. Block `/metrics` at the ingress because it includes per-user data.

- Migrations never run on startup. Apply them with `just migrate` against the target database first.
- Production needs a public HTTPS URL, a cookie domain, secure cookies and Google OAuth credentials with `<PUBLIC_URL>/auth/google/callback` and `<PUBLIC_URL>/accounts/google/callback` registered.
- Bootstrap the first admin once with `just seed-admin <email>`. Admins manage everyone else from the Admin page.
- Web Push is off until `VAPID_PUBLIC_KEY`, `VAPID_PRIVATE_KEY` and `VAPID_SUBJECT` are set. Generate keys once with `just vapid-keys`.
- The eml widget is off until `EMBED_ALLOWED_ORIGINS` lists eml's origin.

See [`agents/plan/ci-cd.md`](./agents/plan/ci-cd.md) for the CI/CD contract and [`agents/plan/init.md`](./agents/plan/init.md) for configuration.
