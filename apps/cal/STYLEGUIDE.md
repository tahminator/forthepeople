# cal Style Guide

Follow the repository [STYLEGUIDE.md](../../STYLEGUIDE.md) for everything shared by the apps: general rules, Go structure, API, persistence, security, quality and tests, the frontend stack, data and components, the shared design language, database changes and CI/CD. This guide adds only cal's own rules, collected from the plans under [agents/plan](agents/plan) ([init.md](agents/plan/init.md) for the base app and what came from eml, [accounts.md](agents/plan/accounts.md) for Google accounts, [embed.md](agents/plan/embed.md) for the eml widget). Paths are relative to `apps/cal` unless they start with `internal/` at the repository root, `packages/` or `tools/`.

## Go backend

- Keep Google Calendar details behind `calendar.Provider` (implemented in `internal/calendar/google/`). Providers accept decrypted refresh tokens as `secret.String` in `calendar.Credentials`. Handlers and the frontend see cal's UUIDs, never Google's calendar or event IDs as addresses for API calls. Google Tasks is the exception: cal stores only their times, so their routes take the account's UUID with Google's list and task IDs.
- Store provider identifiers (Google calendar, event, iCal UID, recurring event IDs, sync and page tokens) as opaque `text` and compare them only for equality. Store event times as `timestamptz` in UTC; all-day events are UTC midnights with an exclusive end and are formatted with `timeZone: "UTC"`.
- Treat everything in an event that someone else may have written (title, description, location, guest names) as untrusted. Render it as text only: descriptions are reduced to text with `DOMParser` and never inserted as HTML; links are shown only when they parse as `http(s)` URLs; conference links are validated on the server.
- Event ranges are bounded by dates, and search and drafts page by cursor (see [search.md](agents/plan/search.md)), because offsets shift as events change.
- Do not use database transactions, except the row-locking claims in [notifications.md](agents/plan/notifications.md); sync writes are idempotent and each calendar's sync token is saved last.

## Security and operations

- Encrypt Google refresh tokens at rest with the additional data binding each value to its user, account and column. Generate the account ID in Go (`uuid.NewV7()`) before the insert so the ciphertext can be bound to it. Changing `SECRET_KEY` requires re-adding accounts and makes every embed token invalid.
- Carry tokens as `secret.String` from the OAuth exchange to the provider. `tools/secretguard` allows `Reveal()` in cal only in `apps/cal/internal/service`, `apps/cal/internal/calendar` and `apps/cal/internal/travel` (the Routes API key).
- depguard (`cal-*` rules in the root `.golangci.yml`): `internal/handler` and `internal/server` never import `internal/encryption`, `internal/pgkit`, pgx, `internal/calendar` or `internal/repository/postgres` (their tests may); repositories never import encryption or calendar; providers under `internal/calendar` and `internal/travel` never import encryption, repository or service; domain never imports encryption; `internal/mcpserver` never imports calendar, encryption or service.
- Only `/embed/event` may be framed, and only by `EMBED_ALLOWED_ORIGINS` (`internal/server/spa.go`, which also hides `embed.html`); every other HTML response sends `frame-ancestors 'none'`. Embed tokens are stateless HMACs bound to one user, one event and one parent origin, compared with `hmac.Equal`, carried in the URL fragment and the `Authorization` header, never in a query string or a cookie. The embed OAuth resource and its `cal:embed` scope are declared in `internal/server/oauth.go`, and `metrics.RouteGroupEmbed` in cal's metrics.
- Record sync and event write failures in metrics. Scheduled sync, the reminder sweep and the trip sweep run on cron schedules; `SYNC_CRON=off`, `REMINDER_CRON=off` and `TRAVEL_CRON=off` disable them. Google push channels (`events.watch`) are a later optimization, not the baseline.

## Frontend

- Prefer icon-only buttons when the icon is self-describing, such as a pencil for a new event, a trash can to delete or a magnifying glass to search.
- Custom UI beyond the shared pieces is reserved for event rows, the event card and event chips, the time grid and month grid, and the guest field.
- Format dates and times only through `src/lib/calendar-time.ts`, with an explicit zone decision: the device zone for timed events, `UTC` for all-day events. Do not add a date library.
- The offline copy of events ([views.md](agents/plan/views.md) §7) is the platform query cache declared as `eventCache` in `src/lib/event-cache.ts`, which also holds cal's `clearLocalData`. The embed entry (`embed.html`, `src/embed.tsx`) never registers the service worker.
- cal's server paths are `/accounts/*` and `/embed/*` (`src/server-paths.ts`).
- Calendar-shaped skeletons live in `src/components/skeletons.tsx` (`ScheduleSkeleton`, `TimeGridSkeleton`, `MonthSkeleton`, `SummaryCardSkeleton`, `CalendarDetailSkeleton`).
- On top of the shared design language, cal has the large title header with `CalendarHeader`, the bottom sheets and the Calendars sheet ([identity.md](agents/plan/identity.md)). Every full event is drawn with the shared event card (`src/components/event-card`), or `EventDetails` in the event view.
- cal's `src/index.css` adds the event color tokens and utilities (`event-tint`, `busy-stripes`); `packages/config/oxfmtrc.json` sorts cal's Tailwind classes against it.
