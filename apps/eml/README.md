<a id="readme-top"></a>

<h1>
  <a href="https://eml.tahmid.io">
    <img src="js/public/logo.svg" alt="Logo" width="40" height="40" align="absmiddle">
  </a>
  <a href="https://eml.tahmid.io">
    eml
  </a>
</h1>

[![PROD VERSION](https://img.shields.io/badge/dynamic/json?label=PROD%20VERSION&query=$.version&style=flat&url=https://eml.tahmid.io/version)](https://eml.tahmid.io/version)
[![GO](https://img.shields.io/badge/Go-1.27-00add8?style=flat&logo=go&logoColor=white)](https://go.dev/)
[![REACT](https://img.shields.io/badge/React-19-61dafb?style=flat&logo=react&logoColor=black)](https://react.dev/)
[![POSTGRES 18+](https://img.shields.io/badge/Postgres-18%2B-4169e1?style=flat&logo=postgresql&logoColor=white)](https://www.postgresql.org/)

<div align="center">
  <img src="screenshots/inbox.png" alt="All inboxes: mail from every mailbox in one list" width="24%">
  <img src="screenshots/thread.png" alt="A conversation in the thread view" width="24%">
  <img src="screenshots/mailboxes.png" alt="The mailbox and folder switcher" width="24%">
  <img src="screenshots/compose.png" alt="Writing a new email in the compose sheet" width="24%">
</div>

<p align="center"><sub>Screenshots use demo data.</sub></p>

Email for the people. eml is a self-hosted, installable mobile-first PWA email client. Sign in with Google, add your Gmail, Google Workspace and custom-domain mailboxes, and read and send from one of them or from all of them at once.

eml started as a copy of [fin](../fin) and keeps its stack, tooling, CI/CD and design language. It now lives in the [forthepeople](../../README.md) monorepo with fin and [cal](../cal), sharing their Go and frontend code. [`agents/plan/init.md`](./agents/plan/init.md) lists what came from fin and what is new.

## Features

Available now:

- Sign-in through [auth](../auth/README.md), with access to the app managed there,, operator terms, and self-service account deletion
- Settings with light, dark and system themes
- Web Push plumbing with a test notification
- Installable PWA with an install guide and update prompt

Planned, in order (see [`agents/plan/`](./agents/plan/)):

- Mailboxes: Google (personal Gmail and Workspace) through OAuth, and custom domains through IMAP and SMTP
- Inbox with a mailbox switcher and an **All inboxes** view, threads, safe HTML bodies, read, star, archive and trash
- Compose, reply, reply all and forward, with To, Cc and Bcc and a From picker
- Drafts saved as you type, in eml and in the provider's Drafts folder
- New mail notifications
- An [MCP](https://modelcontextprotocol.io/) server for reading mail and preparing drafts

## Structure

- The backend is written in [Go](https://go.dev/) with [Huma](https://huma.rocks/) for the OpenAPI-first HTTP API, and talks to [PostgreSQL](https://www.postgresql.org/). Sign-in, sessions, the OAuth server, push and the HTTP and Postgres plumbing are shared with cal and fin in the repository's [`internal/`](../../internal/).
  - [Goto `internal/`](./internal/)
- The database schema is managed with [golang-migrate](https://github.com/golang-migrate/migrate) migrations.
  - [Goto `db/`](./db/)
- The frontend is a [React 19](https://react.dev/) + [Vite](https://vite.dev/) PWA with [Tailwind](https://tailwindcss.com/), [TanStack Query](https://tanstack.com/query) and a typed client generated from the OpenAPI schema. Components, settings and account pages come from the shared [`packages/`](../../packages/).
  - [Goto `js/`](./js/)
- The container image is a multi-stage [Docker](https://www.docker.com/) build that serves the API and the built frontend from one binary.
  - [Goto `infra/`](./infra/)
- CI/CD runs on [GitHub Actions](https://github.com/features/actions) from the repository root, shared by every app. PRs that affect eml build a staging image, `main` tags an `eml-<version>` release, and tags deploy to Kubernetes through a GitOps PR. Commenting `/try app=eml` on a PR deploys its image.
  - [Goto `.github/`](../../.github/)
- Design docs live in [`agents/plan/`](./agents/plan/), and agent conventions in [`AGENTS.md`](./AGENTS.md) and [`STYLEGUIDE.md`](./STYLEGUIDE.md), on top of the repository's [`AGENTS.md`](../../AGENTS.md) and [`STYLEGUIDE.md`](../../STYLEGUIDE.md).

### Directory tree

```
apps/eml
├── main.go, serve.go, openapi.go   # CLI entrypoint: serve, openapi
├── mcp_adapters.go                 # services adapted to the MCP server's interfaces
├── internal
│   ├── handler                     # HTTP handlers, request/response types, error mapping
│   ├── service                     # business logic: mailboxes, sync, messages, drafts, notifications
│   ├── repository                  # Postgres queries
│   ├── domain                      # core types, scopes, terms date
│   ├── mail                        # provider interface; gmail/ and imap/ implement it, mime/ builds messages
│   ├── sanitize                    # HTML body sanitizer
│   ├── cal                         # client for cal's event widget
│   ├── mcpserver                   # MCP mail tools
│   └── config, server, metrics     # env config, routes and OAuth resources, Prometheus metrics
├── db                              # numbered up/down migrations
│   └── seed                        # optional local sample data
├── js                              # React PWA
│   └── src
│       ├── app                     # routes, mirroring the URL structure
│       ├── components              # eml's UI: message frame, compose editor, recipient field
│       ├── lib                     # queries, mail cache, formatting
│       ├── app-config.tsx          # the app's AppConfig
│       ├── server-paths.ts         # paths the Go server answers
│       └── sw.ts                   # service worker
├── infra                           # Dockerfile and local Postgres compose file
├── screenshots                     # README screenshots with demo data
├── agents/plan                     # feature plans
└── Justfile                        # eml's recipes: just eml <recipe>
```

Shared code lives outside `apps/eml`: Go in [`internal/`](../../internal/) (sign-in, sessions, OAuth server, push, encryption, HTTP and Postgres plumbing), lint tools in [`tools/`](../../tools/) (including `bccguard`, which checks eml), and frontend packages in [`packages/`](../../packages/).

## Setup

### Requirements

Go, Node, [pnpm](https://pnpm.io/), [just](https://github.com/casey/just), Docker, golangci-lint, golang-migrate and jq.

### Running locally

Run every command from the repository root. eml and fin use the same local ports (Postgres `5433`, API `8080`, web `5173`), so only one of them runs at a time.

1. Copy `apps/eml/.env.example` to `apps/eml/.env`.
2. Run [auth](../auth/README.md) next to eml, with `eml` in `SSO_GOOGLE_CLIENTS`: eml fetches its `SECRET_KEY` and the Google OAuth client from it at startup. To keep an existing database readable, load its old key into auth once with `just auth import-key eml`.
3. Install, start Postgres and migrate:

   ```sh
   just install
   just eml db
   just eml migrate
   ```

4. Allow yourself in:

   ```sh
   just auth seed-dev you@example.com   # in auth, which eml signs in through
   ```

5. Run `just eml dev` and open http://localhost:5173.

The local database belongs to the compose project `eml`; a database volume from before the monorepo isn't reused, so migrate and seed again.

> [!TIP]
> Mobile browsers must install the PWA before signing in. To use a desktop tab during development, set `VITE_SKIP_INSTALL_GATE=true` in `apps/eml/js/.env.local`.

### Commands

```sh
just eml dev           # Postgres, migrations, codegen, API and web
just lint eml          # Go and frontend checks for eml and the shared code it uses
just test eml          # backend tests for eml and the shared code
just eml migration x   # new migration pair in apps/eml/db
just --list --list-submodules   # everything else
```

## Deploying

The server listens on `:8080` and also serves `/openapi.json`, `/swagger`, `/healthz`, `/readyz` and `/metrics`. Block `/metrics` at the ingress because it includes per-user data.

- Migrations never run on startup. Apply them with `just eml migrate` against the target database first.
- Production needs a public HTTPS URL, a cookie domain, secure cookies and Google OAuth credentials (for linking accounts).
- Sign-in goes through [auth](../auth/README.md): register `<PUBLIC_URL>/auth/google/callback` as eml's client there (`SSO_CLIENTS`). eml needs no secrets: it fetches its `SECRET_KEY` and Google client from auth's in-cluster listener (`SSO_INTERNAL_URL`) with its service account token, retrying until auth answers. Admins give people access at auth's People page.
- Web Push is off until `VAPID_PUBLIC_KEY`, `VAPID_PRIVATE_KEY` and `VAPID_SUBJECT` are set. Generate keys once with `just eml vapid-keys`.
- Build the image from the repository root with `just eml docker-build` (or `docker build -f apps/eml/infra/Dockerfile .`).

See [`agents/plan/ci-cd.md`](./agents/plan/ci-cd.md) for the CI/CD contract and [`agents/plan/init.md`](./agents/plan/init.md) for configuration.
