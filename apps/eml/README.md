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

Email for the people. eml is a self-hosted, installable mobile-first PWA email client. Sign in with Google, add your Gmail, Google Workspace and custom-domain mailboxes, and read and send from one of them or from all of them at once.

eml started as a copy of [fin](https://github.com/tahminator/fin) and keeps its stack, tooling, CI/CD and design language. [`agents/plan/init.md`](./agents/plan/init.md) lists what came from fin and what is new.

## Features

Available now:

- Google sign-in for an admin-managed allow-list, operator terms, and self-service account deletion
- Settings with light, dark and system themes, and an Admin page for the allow-list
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

- The backend is written in [Go](https://go.dev/) with [Huma](https://huma.rocks/) for the OpenAPI-first HTTP API, and talks to [PostgreSQL](https://www.postgresql.org/).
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
eml
├── main.go, serve.go, openapi.go   # CLI entrypoint: serve, openapi
├── internal
│   ├── handler                     # HTTP handlers and request/response types
│   ├── service                     # business logic: auth, users, push, rate limits
│   ├── repository                  # Postgres queries
│   ├── domain                      # core types
│   ├── identity                    # Google sign-in
│   ├── push                        # Web Push notifications
│   ├── encryption                  # AES-GCM for stored mailbox credentials
│   └── config, server, metrics     # env config, router, Prometheus metrics
├── db                              # numbered up/down migrations
│   └── seed                        # optional local sample data
├── cmd                             # seed command
├── js                              # React PWA
│   └── src
│       ├── app                     # routes, mirroring the URL structure
│       ├── components              # shared UI
│       ├── lib                     # API client, queries, formatting
│       └── sw.ts                   # service worker
├── infra                           # Dockerfile and local Postgres compose file
├── agents/plan                     # feature plans
├── tools/nocomments                # lint rule: no code comments
├── .github                         # workflows, composite actions, scripts
└── Justfile                        # every dev command
```

## Setup

### Requirements

Go, Node, [pnpm](https://pnpm.io/), [just](https://github.com/casey/just), Docker, golangci-lint, golang-migrate and jq.

### Running locally

1. Copy `.env.example` to `.env`, fill in your Google OAuth client, and generate a `SECRET_KEY` with the command in the file. Keep that key: stored mailbox credentials can't be decrypted without it.
2. Register `http://localhost:5173/auth/google/callback` on the Google OAuth client.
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

5. Run `just dev` and open http://localhost:5173.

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
- Production needs a public HTTPS URL, a cookie domain, secure cookies and Google OAuth credentials with `<PUBLIC_URL>/auth/google/callback` registered.
- Bootstrap the first admin once with `just seed-admin <email>`. Admins manage everyone else from the Admin page.
- Web Push is off until `VAPID_PUBLIC_KEY`, `VAPID_PRIVATE_KEY` and `VAPID_SUBJECT` are set. Generate keys once with `just vapid-keys`.

See [`agents/plan/ci-cd.md`](./agents/plan/ci-cd.md) for the CI/CD contract and [`agents/plan/init.md`](./agents/plan/init.md) for configuration.
