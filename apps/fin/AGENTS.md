# AGENTS.md

fin is a personal finance tracker, one of the apps in the forthepeople monorepo: a Go `package main` (`./`, app code in `./internal/`, the dev-only `./cmd/sandbox-reset-login`), a Vite + React PWA (`./js/`), Postgres migrations (`./db/`) and the container build (`./infra/`). Shared Go lives in the root `internal/`, shared frontend code in `packages/`.

## Read first

- The repository [AGENTS.md](../../AGENTS.md): layout, where shared and app code go, commands, pull request rules and the shared-table rule.
- The repository [STYLEGUIDE.md](../../STYLEGUIDE.md): the conventions and hard rules every app shares (no comments, natural blank lines, layering, secret handling, design language, lint, tests, database changes). Follow it for every change.
- [STYLEGUIDE.md](STYLEGUIDE.md): fin's own rules on top of it (money, Plaid and Alpaca, provider credentials).
- [agents/plan/](agents/plan): build plans, the source of truth for behavior, endpoints, configuration, milestones and deployment.
  - [init.md](agents/plan/init.md): the base application, CI/CD included (§12, now the pipeline shared by every app).
  - [mcp.md](agents/plan/mcp.md): the MCP server at `/mcp`; since [auth.md](../../agents/plan/auth.md), auth is its OAuth authorization server.
  - [investments.md](agents/plan/investments.md): investment sync, Alpaca market data and the Investments tab.
  - [onboarding.md](agents/plan/onboarding.md): per-user Plaid and Alpaca keys entered during onboarding, and the admin-managed allow-list.
  - [budgets.md](agents/plan/budgets.md): category budgets, over-budget alerts in the app, and Web Push notifications.
  - [categories.md](agents/plan/categories.md): spending by category on Home and the per-category transactions page.
  - [account-edit.md](agents/plan/account-edit.md): account nicknames, the Edit account page and the one rule for an account's logo.
  - [method-metrics.md](agents/plan/method-metrics.md): per-route and per-repository-method call counts and latency in Prometheus.
  - [home-range.md](agents/plan/home-range.md): the time range picker on Home for cash flow and spending by category.
  - [terms.md](agents/plan/terms.md): the operator terms every user accepts before using fin, enforced by the API, MCP server and scheduled sync.
  - [credential-encryption.md](agents/plan/credential-encryption.md): Plaid and Alpaca client IDs and secrets encrypted at rest.
  - [account-deletion.md](agents/plan/account-deletion.md): self-service hard deletion of an account, including Plaid item removal.
  - [budget-transactions.md](agents/plan/budget-transactions.md): the per-budget page listing the transactions counted toward it in the current period.
  - [budget-history.md](agents/plan/budget-history.md): past weeks and months of a budget, with a history chart and each period's transactions.
  - [transaction-category.md](agents/plan/transaction-category.md): changing a transaction's category, kept across syncs.
  - [settings.md](agents/plan/settings.md): the Settings page behind the toolbar cog, now the searchable settings layout shared with cal and eml: provider keys, notifications, appearance and text size, MCP, admin and account.
  - [subscriptions.md](agents/plan/subscriptions.md): recurring charges from Plaid, the Subscriptions row on Home, adding and removing subscriptions, and the MCP `find_recurring` tool.
  - [transaction-map.md](agents/plan/transaction-map.md): transaction locations from Plaid and the map view on Transactions.
  - [transaction-search.md](agents/plan/transaction-search.md): searching transactions by text, amount and date, and collapsing a day of transactions.
  - [mcp-write.md](agents/plan/mcp-write.md): MCP write tools behind the `fin:write` scope: set a transaction's category, create and edit budgets, mark subscriptions.
  - [net-worth-history.md](agents/plan/net-worth-history.md): daily account balance snapshots and the net worth chart on Home.
  - [transaction-import.md](agents/plan/transaction-import.md): importing older transactions from a bank's CSV export (TD Bank first), never replacing synced data.
  - [custom-categories.md](agents/plan/custom-categories.md): your own categories inside a bank category, filled by merchant keyword rules or by hand, with their own budgets.
  - [paid-back.md](agents/plan/paid-back.md): marking a transaction paid back so it stays listed but leaves spending and budgets, and notes on transactions.

## Working with the plans

- Check the relevant plan before changing behavior, and update the plan in the same change when behavior deliberately differs from it.
- New features get their own file in `agents/plan/` instead of growing `init.md`. A new plan lists the sections of earlier plans it changes.
- Plans describe intended design; not everything in them is implemented yet.

## Commands and pull requests

Run commands from the repository root: `just fin <recipe>` for fin's recipes (`dev`, `db`, `migrate`, `migration`, `seed-dev`, `sandbox-reset-login`, `gen`, `build`, ...), and `just lint fin` and `just test fin` for fin plus the shared code it uses. Pull requests follow the repository [AGENTS.md](../../AGENTS.md#pull-requests): DB-only PRs for `db/`, one open DB PR per app, mobile screenshots for UI changes (README screenshots with demo data live in `screenshots/`), and `/try app=fin` and `/revert app=fin` to deploy and roll back.
