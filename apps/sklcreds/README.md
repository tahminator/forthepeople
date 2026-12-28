<a id="readme-top"></a>

<h1>
  <a href="https://sklcreds.tahmid.io">
    <img src="js/public/logo.svg" alt="Logo" width="40" height="40" align="absmiddle">
  </a>
  <a href="https://sklcreds.tahmid.io">
    sklcreds
  </a>
</h1>

[![PROD VERSION](https://img.shields.io/badge/dynamic/json?label=PROD%20VERSION&query=$.version&style=flat&url=https://sklcreds.tahmid.io/version)](https://sklcreds.tahmid.io/version)
[![GO](https://img.shields.io/badge/Go-1.27-00add8?style=flat&logo=go&logoColor=white)](https://go.dev/)
[![REACT](https://img.shields.io/badge/React-19-61dafb?style=flat&logo=react&logoColor=black)](https://react.dev/)
[![POSTGRES 18+](https://img.shields.io/badge/Postgres-18%2B-4169e1?style=flat&logo=postgresql&logoColor=white)](https://www.postgresql.org/)

School logins for your AI assistant. sklcreds is a self-hosted, installable mobile-first PWA where each person saves their school email, password and the authenticator key behind their school's two-step sign-in. An AI assistant connected to sklcreds' MCP server can then ask for that login, with a fresh authenticator code, and sign in to school sites for them.

sklcreds lives in the [forthepeople](../../README.md) monorepo with [cal](../cal), [eml](../eml) and [fin](../fin), and started as a copy of cal. [`agents/plan/init.md`](./agents/plan/init.md) lists what came from cal, what changed and what is new.

## Features

- Sign-in through [auth](../auth/README.md), with access to the app managed there,, operator terms, and self-service account deletion
- One school login per person: email, password and an authenticator key, given as the setup key or the `otpauth://` link from its QR code (SHA1, SHA256 or SHA512, 6 or 8 digits, any period up to 5 minutes)
- The password and authenticator key are encrypted at rest and never shown back, except in the Test result when you tap the password
- A Test button that shows exactly what your assistant receives
- An [MCP](https://modelcontextprotocol.io/) server at `/mcp` (OAuth protected) with one tool, `get_credentials`, that returns the email, the password and the current authenticator code with the milliseconds until it expires
- Installable PWA with an install guide and update prompt

## Structure

- The backend is written in [Go](https://go.dev/) with [Huma](https://huma.rocks/) for the OpenAPI-first HTTP API, and talks to [PostgreSQL](https://www.postgresql.org/). Authenticator codes are generated with the Go standard library. Sign-in, sessions, the OAuth server, encryption and the HTTP and Postgres plumbing are shared with the other apps in the repository's [`internal/`](../../internal/).
  - [Goto `internal/`](./internal/)
- The database schema is managed with [golang-migrate](https://github.com/golang-migrate/migrate) migrations.
  - [Goto `db/`](./db/)
- The frontend is a [React 19](https://react.dev/) + [Vite](https://vite.dev/) PWA with [Tailwind](https://tailwindcss.com/), [TanStack Query](https://tanstack.com/query) and a typed client generated from the OpenAPI schema. Components, settings and account pages come from the shared [`packages/`](../../packages/).
  - [Goto `js/`](./js/)
- The container image is a multi-stage [Docker](https://www.docker.com/) build that serves the API and the built frontend from one binary.
  - [Goto `infra/`](./infra/)
- CI/CD runs on [GitHub Actions](https://github.com/features/actions) from the repository root, shared by every app. PRs that affect sklcreds build a staging image, `main` tags a `sklcreds/<version>` release, and tags deploy to Kubernetes through a GitOps PR. Commenting `/try app=sklcreds` on a PR deploys its image.
  - [Goto `.github/`](../../.github/)
- Design docs live in [`agents/plan/`](./agents/plan/), and agent conventions in [`AGENTS.md`](./AGENTS.md) and [`STYLEGUIDE.md`](./STYLEGUIDE.md), on top of the repository's [`AGENTS.md`](../../AGENTS.md) and [`STYLEGUIDE.md`](../../STYLEGUIDE.md).

### Directory tree

```
apps/sklcreds
├── main.go, serve.go, openapi.go   # CLI entrypoint: serve, openapi
├── internal
│   ├── handler                     # HTTP handlers, request/response types, error mapping
│   ├── service                     # the credential set: save, replace, delete, login
│   ├── totp                        # authenticator key parsing and RFC 6238 codes
│   ├── repository                  # Postgres queries
│   ├── domain                      # core types, scope, terms date
│   ├── mcpserver                   # the get_credentials MCP tool
│   └── config, server, metrics     # env config, routes and OAuth resources, Prometheus metrics
├── db                              # numbered up/down migrations
│   └── seed                        # optional local sample data
├── js                              # React PWA
│   └── src
│       ├── app                     # routes, mirroring the URL structure
│       ├── lib                     # queries and API types
│       ├── app-config.tsx          # the app's AppConfig
│       ├── server-paths.ts         # paths the Go server answers
│       └── sw.ts                   # service worker
├── infra                           # Dockerfile and local Postgres compose file
├── agents/plan                     # feature plans
└── Justfile                        # sklcreds' recipes: just sklcreds <recipe>
```

Shared code lives outside `apps/sklcreds`: Go in [`internal/`](../../internal/), lint tools in [`tools/`](../../tools/), and frontend packages in [`packages/`](../../packages/).

## Setup

### Requirements

Go, Node, [pnpm](https://pnpm.io/), [just](https://github.com/casey/just), Docker, golangci-lint, golang-migrate and jq.

### Running locally

sklcreds' local ports (Postgres `5435`, API `8082`, web `5175`) differ from the other apps' so they all run side by side.

Run every command from the repository root.

1. Copy `apps/sklcreds/.env.example` to `apps/sklcreds/.env`.
2. Run [auth](../auth/README.md) next to sklcreds: sklcreds fetches its `SECRET_KEY` from it at startup. To keep an existing database readable, load its old key into auth once with `just auth import-key sklcreds`; without it, saved passwords and authenticator keys can't be decrypted.
3. Install, start Postgres and migrate:

   ```sh
   just install
   just sklcreds db
   just sklcreds migrate
   ```

4. Allow yourself in:

   ```sh
   just auth seed-dev you@example.com   # in auth, which sklcreds signs in through
   ```

5. Run `just sklcreds dev` and open http://localhost:5175.

> [!TIP]
> Mobile browsers must install the PWA before signing in. To use a desktop tab during development, set `VITE_SKIP_INSTALL_GATE=true` in `apps/sklcreds/js/.env.local`.

### Commands

```sh
just sklcreds dev           # Postgres, migrations, codegen, API and web
just lint sklcreds          # Go and frontend checks for sklcreds and the shared code it uses
just test sklcreds          # backend tests for sklcreds and the shared code
just sklcreds migration x   # new migration pair in apps/sklcreds/db
just --list --list-submodules   # everything else
```

## Deploying

The server listens on `:8080` and also serves `/openapi.json`, `/swagger`, `/healthz`, `/readyz` and `/metrics`. Block `/metrics` at the ingress because it includes per-user data.

- Migrations never run on startup. Apply them with `just sklcreds migrate` against the target database first.
- Production needs a public HTTPS URL, a cookie domain, secure cookies, the sign-in service (below), and its `SECRET_KEY` in auth, which must never change.
- Sign-in goes through [auth](../auth/README.md): register `<PUBLIC_URL>/auth/google/callback` as sklcreds's client there (`SSO_CLIENTS`). sklcreds needs no secrets: it fetches its `SECRET_KEY` from auth's in-cluster listener (`SSO_INTERNAL_URL`) with its service account token, retrying until auth answers. Admins give people access at auth's People page.
- Build the image from the repository root with `just sklcreds docker-build` (or `docker build -f apps/sklcreds/infra/Dockerfile .`).

See [`agents/plan/ci-cd.md`](./agents/plan/ci-cd.md) for the CI/CD contract and [`agents/plan/init.md`](./agents/plan/init.md) for configuration.
