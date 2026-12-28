<a id="readme-top"></a>

<h1>
  <a href="https://fin.tahmid.io">
    <img src="js/public/logo.svg" alt="Logo" width="40" height="40" align="absmiddle">
  </a>
  <a href="https://fin.tahmid.io">
    fin
  </a>
</h1>

[![PROD VERSION](https://img.shields.io/badge/dynamic/json?label=PROD%20VERSION&query=$.version&style=flat&url=https://fin.tahmid.io/version)](https://fin.tahmid.io/version)
[![GO](https://img.shields.io/badge/Go-1.27-00add8?style=flat&logo=go&logoColor=white)](https://go.dev/)
[![REACT](https://img.shields.io/badge/React-19-61dafb?style=flat&logo=react&logoColor=black)](https://react.dev/)
[![POSTGRES 18+](https://img.shields.io/badge/Postgres-18%2B-4169e1?style=flat&logo=postgresql&logoColor=white)](https://www.postgresql.org/)

<div align="center">
  <img src="screenshots/home.png" alt="Home: net worth, cash flow and spending" width="24%">
  <img src="screenshots/investments.png" alt="Investments: portfolio chart and holdings" width="24%">
  <img src="screenshots/spending.png" alt="Spending by category" width="24%">
  <img src="screenshots/budgets.png" alt="Monthly budgets" width="24%">
</div>

<p align="center"><sub>Screenshots use demo data.</sub></p>

fin is a self-hosted personal finance tracker. It pulls your bank, card and brokerage accounts in through [Plaid](https://plaid.com/), prices your investments with [Alpaca](https://alpaca.markets/) market data, and shows it all in an installable mobile-first PWA. Each user brings their own Plaid and Alpaca keys.

fin lives in the [forthepeople](../../README.md) monorepo with [eml](../eml) and [cal](../cal), sharing their Go and frontend code and design language.

## Features

- Net worth, cash flow and spending by category on Home, with a 1D to ALL time range picker
- Transactions across every account, filterable by account and category
- Investment holdings and portfolio performance, with live prices when Alpaca keys are set
- Monthly category budgets with in-app and Web Push alerts when you go over
- Account nicknames and card art
- Background sync every 15 minutes, plus manual refresh and in-app reauth prompts
- An [MCP](https://modelcontextprotocol.io/) server at `/mcp` (OAuth protected) so AI assistants can read your finances and, with your permission, recategorize transactions, manage budgets and mark subscriptions
- Sign-in through [auth](../auth/README.md), with access to the app managed there, operator terms, and self-service account deletion

## Structure

- The backend is written in [Go](https://go.dev/) with [Huma](https://huma.rocks/) for the OpenAPI-first HTTP API, and talks to [PostgreSQL](https://www.postgresql.org/), Plaid and Alpaca. Sign-in, sessions, the OAuth server, push and the HTTP and Postgres plumbing are shared with cal and eml in the repository's [`internal/`](../../internal/).
  - [Goto `internal/`](./internal/)
- The database schema is managed with [golang-migrate](https://github.com/golang-migrate/migrate) migrations.
  - [Goto `db/`](./db/)
- The frontend is a [React 19](https://react.dev/) + [Vite](https://vite.dev/) PWA with [Tailwind](https://tailwindcss.com/), [TanStack Query](https://tanstack.com/query) and a typed client generated from the OpenAPI schema. Components, settings and account pages come from the shared [`packages/`](../../packages/).
  - [Goto `js/`](./js/)
- The container image is a multi-stage [Docker](https://www.docker.com/) build that serves the API and the built frontend from one binary.
  - [Goto `infra/`](./infra/)
- CI/CD runs on [GitHub Actions](https://github.com/features/actions) from the repository root, shared by every app. PRs that affect fin build a staging image, `main` tags a `fin-<version>` release, and tags deploy to Kubernetes through a GitOps PR. Commenting `/try app=fin` on a PR deploys its image.
  - [Goto `.github/`](../../.github/)
- Design docs for every feature live in [`agents/plan/`](./agents/plan/), and agent conventions in [`AGENTS.md`](./AGENTS.md) and [`STYLEGUIDE.md`](./STYLEGUIDE.md), on top of the repository's [`AGENTS.md`](../../AGENTS.md) and [`STYLEGUIDE.md`](../../STYLEGUIDE.md).

### Directory tree

```
apps/fin
├── main.go, serve.go, openapi.go   # CLI entrypoint: serve, openapi
├── internal
│   ├── handler                     # HTTP handlers, request/response types, error mapping
│   ├── service                     # business logic: sync, budgets, portfolio, subscriptions, credentials
│   ├── repository                  # Postgres queries
│   ├── domain                      # core types, scopes, terms date
│   ├── provider/plaid              # Plaid client
│   ├── marketdata                  # Alpaca prices
│   ├── importer, geocode, cardart  # CSV import, transaction locations, card art
│   ├── mcpserver                   # MCP finance tools
│   └── config, server, metrics     # env config, routes and OAuth resources, Prometheus metrics
├── db                              # numbered up/down migrations
│   └── seed                        # optional local sample data
├── cmd/sandbox-reset-login         # dev-only Plaid sandbox helper
├── js                              # React PWA
│   └── src
│       ├── app                     # routes, mirroring the URL structure
│       ├── components              # fin's UI: transactions, accounts, range picker, chart and map
│       ├── lib                     # queries, formatting
│       ├── app-config.tsx          # the app's AppConfig
│       ├── server-paths.ts         # paths the Go server answers
│       └── sw.ts                   # service worker
├── infra                           # Dockerfile and local Postgres compose file
├── screenshots                     # README screenshots with demo data
├── agents/plan                     # feature plans
└── Justfile                        # fin's recipes: just fin <recipe>
```

Shared code lives outside `apps/fin`: Go in [`internal/`](../../internal/) (sign-in, sessions, OAuth server, push, encryption, HTTP and Postgres plumbing), lint tools in [`tools/`](../../tools/), and frontend packages in [`packages/`](../../packages/).

## Setup

### Requirements

Go, Node, [pnpm](https://pnpm.io/), [just](https://github.com/casey/just), Docker, golangci-lint, golang-migrate and jq.

### Running locally

Run every command from the repository root. fin and eml use the same local ports (Postgres `5433`, API `8080`, web `5173`), so only one of them runs at a time.

1. Copy `apps/fin/.env.example` to `apps/fin/.env`.
2. Run [auth](../auth/README.md) next to fin: fin fetches its `SECRET_KEY` from it at startup. To keep an existing database readable, load its old key into auth once with `just auth import-key fin`.
3. Install, start Postgres and migrate:

   ```sh
   just install
   just fin db
   just fin migrate
   ```

4. Allow yourself in, optionally with sample data:

   ```sh
   just auth seed-dev you@example.com   # in auth, which fin signs in through
   just fin seed-dev you@example.com   # fictional accounts and transactions
   ```

5. Run `just fin dev` and open http://localhost:5173. After signing in, enter your Plaid and Alpaca keys on the onboarding screen.

The local database belongs to the compose project `fin`; a database volume from before the monorepo isn't reused, so migrate and seed again.

> [!TIP]
> Mobile browsers must install the PWA before signing in. To use a desktop tab during development, set `VITE_SKIP_INSTALL_GATE=true` in `apps/fin/js/.env.local`. Set `SYNC_CRON=off` to stop scheduled syncs, which the seeded sample connection can't do.

### Commands

```sh
just fin dev           # Postgres, migrations, codegen, API and web
just lint fin          # Go and frontend checks for fin and the shared code it uses
just test fin          # backend tests for fin and the shared code
just fin migration x   # new migration pair in apps/fin/db
just --list --list-submodules   # everything else
```

## Deploying

The server listens on `:8080` and also serves `/openapi.json`, `/swagger`, `/healthz`, `/readyz` and `/metrics`. Block `/metrics` at the ingress because it includes per-user data.

- Migrations never run on startup. Apply them with `just fin migrate` against the target database first.
- Production needs a public HTTPS URL, a cookie domain, secure cookies and the sign-in service (below).
- Sign-in goes through [auth](../auth/README.md): register `<PUBLIC_URL>/auth/google/callback` as fin's client there (`SSO_CLIENTS`). fin needs no secrets: it fetches its `SECRET_KEY` from auth's in-cluster listener (`SSO_INTERNAL_URL`) with its service account token, retrying until auth answers. Admins give people access at auth's People page.
- Each user registers `<PUBLIC_URL>/connections/oauth` as a redirect URI in their own Plaid dashboard.
- Web Push is off until `VAPID_PUBLIC_KEY`, `VAPID_PRIVATE_KEY` and `VAPID_SUBJECT` are set. Generate keys once with `just fin vapid-keys`.
- `SYNC_CRON` controls scheduled syncs (default `*/15 * * * *`, or `off`).
- Build the image from the repository root with `just fin docker-build` (or `docker build -f apps/fin/infra/Dockerfile .`).

See [`agents/plan/init.md`](./agents/plan/init.md) for the full CI/CD contract (§12) and configuration.
