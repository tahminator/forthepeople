# forthepeople

Self-hosted, installable, mobile-first PWAs for a small allow-list of people. Four apps and their sign-in service live here, in one Go module and one pnpm workspace:

| App                    | What it is                                                                                                  | Production                                 |
| ---------------------- | ----------------------------------------------------------------------------------------------------------- | ------------------------------------------ |
| [cal](apps/cal/README.md) | Calendar for the people: Google calendars from several accounts in one place, plus the event widget eml embeds | [cal.tahmid.io](https://cal.tahmid.io) |
| [eml](apps/eml/README.md) | Email for the people: Gmail, Google Workspace and custom-domain mailboxes in one inbox                    | [eml.tahmid.io](https://eml.tahmid.io)     |
| [fin](apps/fin/README.md) | A personal finance tracker over Plaid and Alpaca                                                           | [fin.tahmid.io](https://fin.tahmid.io)     |
| [sklcreds](apps/sklcreds/README.md) | School logins for your AI assistant: a school email, password and authenticator codes over MCP | [sklcreds.tahmid.io](https://sklcreds.tahmid.io) |
| [auth](apps/auth/README.md) | One sign-in for every app above, and the allow-list of who can use which | [auth.tahmid.io](https://auth.tahmid.io) |

They sign in through [auth](apps/auth/README.md), which holds the one allow-list with per-app access, and share their operator terms, account deletion, push notifications, MCP OAuth server, settings pages and design language. Each app keeps its own database, migrations, image and release.

## Screenshots

<table>
  <tr>
    <th>fin</th>
    <th>eml</th>
    <th>cal</th>
  </tr>
  <tr>
    <td><img src="apps/fin/screenshots/home.png" alt="fin: net worth, cash flow and spending on Home"></td>
    <td><img src="apps/eml/screenshots/inbox.png" alt="eml: All inboxes"></td>
    <td><img src="apps/cal/screenshots/week.png" alt="cal: Week, the default view"></td>
  </tr>
  <tr>
    <td><img src="apps/fin/screenshots/investments.png" alt="fin: portfolio chart and holdings"></td>
    <td><img src="apps/eml/screenshots/thread.png" alt="eml: a conversation in the thread view"></td>
    <td><img src="apps/cal/screenshots/event.png" alt="cal: an event with guests and responses"></td>
  </tr>
</table>

<p align="center"><sub>Screenshots use demo data. Each app's README has more.</sub></p>

## Layout

```
.
├── apps/<app>/          one app: Go package main, internal/, db/, js/, infra/, Justfile, agents/plan/
├── internal/            Go shared by the apps (sign-in, sessions, OAuth server, push, HTTP and Postgres plumbing)
├── tools/               Go lint tools: nocomments, secretguard, bccguard
├── packages/ui          @forthepeople/ui: API-agnostic components, hooks and theme.css
├── packages/platform    @forthepeople/platform: shared API features and pages
├── packages/config      tsconfig, oxlint (with the ftp plugin), oxfmt and Vite config
├── .github/             one CI/CD for every app
└── Justfile             repo-wide recipes; `just <app> <recipe>` for one app
```

## Getting started

Requirements: Go, Node, [pnpm](https://pnpm.io/), [just](https://github.com/casey/just), Docker, golangci-lint, golang-migrate and jq.

```sh
just install     # Go modules and JS dependencies
just cal dev     # Postgres, migrations, codegen, API and web for one app
just lint        # every Go and JS check
just test        # Go tests
just --list --list-submodules
```

Each app's README covers its `.env`, OAuth setup and local ports.

## CI/CD

`.github/workflows/ci.yaml` works out which apps a change affects (through Go and JS dependencies) and runs `app-ci.yaml` for each: backend lint and tests, frontend checks, the migration rules and migration test, and the image build. Pushes to `main` tag each affected app `<app>/<semver>` (every app started at `2.0.0` in the monorepo), and `cd.yaml` deploys that tag. Comment `/try app=<app>` on a PR to deploy its image to production, and `/revert app=<app>` to roll it back. See [`agents/plan/ci-cd.md`](agents/plan/ci-cd.md) for the full contract.

Contributors start at [AGENTS.md](AGENTS.md) and [STYLEGUIDE.md](STYLEGUIDE.md).
