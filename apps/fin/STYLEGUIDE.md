# fin Style Guide

Follow the repository [STYLEGUIDE.md](../../STYLEGUIDE.md) for everything shared by the three apps: general rules, Go structure, API, persistence, security, quality and tests, the frontend stack, data and components, the shared design language, database changes and CI/CD. This guide adds only fin's own rules, collected from the plans under [agents/plan](agents/plan) ([init.md](agents/plan/init.md) for the base app, [mcp.md](agents/plan/mcp.md) for the MCP server). Paths are relative to `apps/fin` unless they start with `internal/` at the repository root, `packages/` or `tools/`.

## Go backend

- Keep provider-specific details behind `provider.Provider` (Plaid in `internal/provider/plaid`) and market data in `internal/marketdata`. The provider accepts plaintext access tokens; encryption belongs to the service layer.
- Store money as `numeric(19,4)` in Postgres and decimal strings in Go and JSON; do not use floating-point arithmetic for stored amounts. Outflows are negative. Select numeric values as text, cast input to numeric, and perform sums in SQL. Map Plaid's positive outflows to negative values at the provider boundary.
- Do not use database transactions; sync writes are idempotent and the cursor is saved last.
- Verify complex cross-system flows manually as described in [init.md](agents/plan/init.md) §5.13.

## Security and operations

- Encrypt Plaid access tokens at rest; changing `SECRET_KEY` requires re-linking connections. Per-user Plaid and Alpaca client IDs and secrets are encrypted the same way by `postgres.CredentialRepository`, with additional data binding each value to its user, provider and column; secrets never appear in a DTO.
- `tools/secretguard` allows `Reveal()` in fin only in `apps/fin/internal/service`, and `*Ciphertext` fields also in the dev-only `cmd/sandbox-reset-login`.
- depguard (`fin-mcpserver` in the root `.golangci.yml`): `internal/mcpserver` never imports `internal/provider`, `internal/encryption`, `internal/service` or `plaid-go`, so the MCP server cannot link, re-auth or remove a bank.
- Record sync failures in metrics. Scheduled sync runs on `SYNC_CRON`; `SYNC_CRON=off` disables it. No webhooks are planned.

## Frontend

- Prefer icon-only buttons when the icon is self-describing, such as `+` to add or a filter icon to filter.
- Custom UI beyond the shared pieces is reserved for list rows. fin vendors two components into `src/components/ui` (`chart.tsx` and mapcn's `map.tsx`), configured by fin's `js/components.json`.
- fin keeps no offline copy of data. Its service worker adds one extra route, a cache-first map-tile cache, through `registerAppServiceWorker({ extraRoutes })`; the server serves `map-fonts/` as a static directory (`internal/server/spa.go`). fin has no app server paths.
- Finance-shaped skeletons live in `src/components/skeletons.tsx` (`TransactionListSkeleton`, `RangePickerSkeleton`, `SummaryCardSkeleton`).
