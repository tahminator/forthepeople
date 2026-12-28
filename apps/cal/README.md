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

<div align="center">
  <img src="screenshots/week.png" alt="Week, the default view" width="24%">
  <img src="screenshots/schedule.png" alt="Schedule with the Up next card" width="24%">
  <img src="screenshots/month.png" alt="Month view with the day's events" width="24%">
  <img src="screenshots/event.png" alt="An event with guests, responses and a Join button" width="24%">
</div>

<p align="center"><sub>Screenshots use demo data.</sub></p>

Calendar for the people. cal is a self-hosted, installable mobile-first PWA calendar client. Sign in with Google, add your Gmail and Google Workspace accounts, and see one account's calendars or all of them at once.

cal started as a copy of [eml](../eml) and keeps its stack, tooling, CI/CD and design language. It now lives in the [forthepeople](../../README.md) monorepo with eml and [fin](../fin), sharing their Go and frontend code. [`agents/plan/init.md`](./agents/plan/init.md) lists what came from eml, what was repurposed and what is new. cal also serves the live event card eml shows for calendar invites.

## Features

- Sign-in through [auth](../auth/README.md), with access to the app managed there,, operator terms, and self-service account deletion
- Google accounts, personal and Workspace, with an **All calendars** view and per-calendar visibility
- Schedule, Day, Week and Month views, and a rich event card with guests, responses and a Join button
- Create, edit and delete events with guests, optional guests, a hidden guest list, Google Meet and repeats
- Event drafts saved as you type, and answering invitations
- Event search
- Push notifications for new invitations and reminders before events
- A live event widget that [eml](../eml) embeds for calendar invites
- An [MCP](https://modelcontextprotocol.io/) server for reading calendars and preparing events
- Installable PWA with an install guide and update prompt

## Structure

- The backend is written in [Go](https://go.dev/) with [Huma](https://huma.rocks/) for the OpenAPI-first HTTP API, and talks to [PostgreSQL](https://www.postgresql.org/) and the Google Calendar API. Sign-in, sessions, the OAuth server, push and the HTTP and Postgres plumbing are shared with eml and fin in the repository's [`internal/`](../../internal/).
  - [Goto `internal/`](./internal/)
- The database schema is managed with [golang-migrate](https://github.com/golang-migrate/migrate) migrations.
  - [Goto `db/`](./db/)
- The frontend is a [React 19](https://react.dev/) + [Vite](https://vite.dev/) PWA with [Tailwind](https://tailwindcss.com/), [TanStack Query](https://tanstack.com/query) and a typed client generated from the OpenAPI schema. Components, settings and account pages come from the shared [`packages/`](../../packages/).
  - [Goto `js/`](./js/)
- The container image is a multi-stage [Docker](https://www.docker.com/) build that serves the API and the built frontend from one binary.
  - [Goto `infra/`](./infra/)
- CI/CD runs on [GitHub Actions](https://github.com/features/actions) from the repository root, shared by every app. PRs that affect cal build a staging image, `main` tags a `cal-<version>` release, and tags deploy to Kubernetes through a GitOps PR. Commenting `/try app=cal` on a PR deploys its image.
  - [Goto `.github/`](../../.github/)
- Design docs live in [`agents/plan/`](./agents/plan/), and agent conventions in [`AGENTS.md`](./AGENTS.md) and [`STYLEGUIDE.md`](./STYLEGUIDE.md), on top of the repository's [`AGENTS.md`](../../AGENTS.md) and [`STYLEGUIDE.md`](../../STYLEGUIDE.md).

### Directory tree

```
apps/cal
├── main.go, serve.go, openapi.go   # CLI entrypoint: serve, openapi
├── mcp_adapters.go                 # services adapted to the MCP server's interfaces
├── internal
│   ├── handler                     # HTTP handlers, request/response types, error mapping
│   ├── service                     # business logic: accounts, sync, events, drafts, embed, reminders
│   ├── repository                  # Postgres queries
│   ├── domain                      # core types, scopes, terms date
│   ├── calendar                    # provider interface; google/ implements it over the Calendar API
│   ├── mcpserver                   # MCP calendar tools
│   └── config, server, metrics     # env config, routes and OAuth resources, Prometheus metrics
├── db                              # numbered up/down migrations
│   └── seed                        # optional local sample data
├── js                              # React PWA
│   ├── embed.html                  # the framed event widget for eml
│   └── src
│       ├── app                     # routes, mirroring the URL structure
│       ├── components              # cal's UI, including the event card
│       ├── lib                     # queries, event cache, time formatting
│       ├── app-config.tsx          # the app's AppConfig
│       ├── server-paths.ts         # paths the Go server answers
│       └── sw.ts                   # service worker
├── infra                           # Dockerfile and local Postgres compose file
├── screenshots                     # README screenshots with demo data
├── agents/plan                     # feature plans
└── Justfile                        # cal's recipes: just cal <recipe>
```

Shared code lives outside `apps/cal`: Go in [`internal/`](../../internal/) (sign-in, sessions, OAuth server, push, encryption, HTTP and Postgres plumbing), lint tools in [`tools/`](../../tools/), and frontend packages in [`packages/`](../../packages/).

## Setup

### Requirements

Go, Node, [pnpm](https://pnpm.io/), [just](https://github.com/casey/just), Docker, golangci-lint, golang-migrate and jq.

### Running locally

cal's local ports (Postgres `5434`, API `8081`, web `5174`) differ from eml's so both run side by side.

Run every command from the repository root.

1. Copy `apps/cal/.env.example` to `apps/cal/.env`. cal has no secrets of its own: its `SECRET_KEY` and the Google OAuth client come from [auth](../auth/README.md) at startup, so run auth first (with `cal` in `SSO_GOOGLE_CLIENTS`). To keep an existing database readable, load its old key into auth once with `just auth import-key cal`.
2. Enable the Google Calendar API and People API on the client's project, and register `http://localhost:5174/auth/google/callback` and `http://localhost:5174/accounts/google/callback`.
3. Install, start Postgres and migrate:

   ```sh
   just install
   just cal db
   just cal migrate
   ```

4. Allow yourself in:

   ```sh
   just auth seed-dev you@example.com   # in auth, which cal signs in through
   ```

5. Run `just cal dev` and open http://localhost:5174.

To try the eml widget locally, set `EMBED_ALLOWED_ORIGINS=http://localhost:5173` here and `CAL_URL=http://localhost:5174` in eml.

> [!TIP]
> Mobile browsers must install the PWA before signing in. To use a desktop tab during development, set `VITE_SKIP_INSTALL_GATE=true` in `apps/cal/js/.env.local`.

### Commands

```sh
just cal dev           # Postgres, migrations, codegen, API and web
just lint cal          # Go and frontend checks for cal and the shared code it uses
just test cal          # backend tests for cal and the shared code
just cal migration x   # new migration pair in apps/cal/db
just --list --list-submodules   # everything else
```

## Deploying

The server listens on `:8080` and also serves `/openapi.json`, `/swagger`, `/healthz`, `/readyz` and `/metrics`. Block `/metrics` at the ingress because it includes per-user data.

- Migrations never run on startup. Apply them with `just cal migrate` against the target database first.
- Production needs a public HTTPS URL, a cookie domain, secure cookies and Google OAuth credentials with `<PUBLIC_URL>/auth/google/callback` and `<PUBLIC_URL>/accounts/google/callback` registered.
- Sign-in goes through [auth](../auth/README.md): register `<PUBLIC_URL>/auth/google/callback` as cal's client there (`SSO_CLIENTS`). cal needs no secrets: it fetches its `SECRET_KEY` and Google client from auth's in-cluster listener (`SSO_INTERNAL_URL`) with its service account token, retrying until auth answers. Admins give people access at auth's People page.
- Web Push is off until `VAPID_PUBLIC_KEY`, `VAPID_PRIVATE_KEY` and `VAPID_SUBJECT` are set. Generate keys once with `just cal vapid-keys`.
- The eml widget is off until `EMBED_ALLOWED_ORIGINS` lists eml's origin.
- Build the image from the repository root with `just cal docker-build` (or `docker build -f apps/cal/infra/Dockerfile .`).

See [`agents/plan/ci-cd.md`](./agents/plan/ci-cd.md) for the CI/CD contract and [`agents/plan/init.md`](./agents/plan/init.md) for configuration.
