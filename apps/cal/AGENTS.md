# AGENTS.md

cal is a PWA calendar client for Google accounts, forked from eml and now one of the apps in the forthepeople monorepo: a Go `package main` (`./`, app code in `./internal/`), a Vite + React PWA (`./js/`), Postgres migrations (`./db/`) and the container build (`./infra/`). It also serves the live event widget [eml](../eml) embeds. Shared Go lives in the root `internal/`, shared frontend code in `packages/`.

## Read first

- The repository [AGENTS.md](../../AGENTS.md): layout, where shared and app code go, commands, pull request rules and the shared-table rule.
- The repository [STYLEGUIDE.md](../../STYLEGUIDE.md): the conventions and hard rules every app shares (no comments, natural blank lines, layering, secret handling, design language, lint, tests, database changes). Follow it for every change.
- [STYLEGUIDE.md](STYLEGUIDE.md): cal's own rules on top of it (Google Calendar provider, event content, calendar time, the embed).
- [agents/plan/](agents/plan): build plans, the source of truth for behavior, endpoints, configuration, milestones and deployment.
  - [init.md](agents/plan/init.md): the base application, what was kept from eml, what was repurposed or removed, what is new, milestones, configuration and manual verification.
  - [ci-cd.md](agents/plan/ci-cd.md): this app's CI/CD details; the shared contract is the root [agents/plan/ci-cd.md](../../agents/plan/ci-cd.md).
  - [accounts.md](agents/plan/accounts.md): adding Google accounts (personal and Workspace), credential encryption and re-auth.
  - [sync.md](agents/plan/sync.md): calendar list and event sync, the stored window, live reads outside it, and the read API.
  - [views.md](agents/plan/views.md): Schedule, Day, Week and Month views, the account switcher and All calendars, the event view and the shared event card.
  - [navigation.md](agents/plan/navigation.md): the 3 Day view, swiping, quick create and event view (its toolbar and drawer are replaced by identity.md).
  - [grid-zoom.md](agents/plan/grid-zoom.md): pinching the Day, 3 Day and Week hour grid taller or shorter.
  - [identity.md](agents/plan/identity.md): the shell shared with fin and eml (toolbar pill, tab bar, large title, Calendars sheet), the Up next card, keyboard shortcuts and grid chips. The shell pieces now live in `packages/ui` ([STYLEGUIDE.md](../../STYLEGUIDE.md#shared-design-language)).
  - [events.md](agents/plan/events.md): creating, editing, deleting and answering events, guests, optional guests, hidden guest lists, Meet, repeats, and event drafts.
  - [search.md](agents/plan/search.md): the event search syntax and execution.
  - [notifications.md](agents/plan/notifications.md): Web Push for new invitations and event reminders.
  - [travel.md](agents/plan/travel.md): leave alerts, travel time from home with the Routes API and the per-event travel mode.
  - [embed.md](agents/plan/embed.md): the live event widget eml embeds, on both the cal and the eml side.
  - [new-event-sheet.md](agents/plan/new-event-sheet.md): the quick create sheet as the only new event screen, its peek and full states and every field in place.
  - [text-size.md](agents/plan/text-size.md): the Settings text size control that scales all text from the device's size.
  - [mcp.md](agents/plan/mcp.md): MCP calendar tools and the OAuth scopes, including eml's `cal:embed`.
  - [decline-note.md](agents/plan/decline-note.md): the optional note sent with an RSVP, the inline note field under No, and guest notes.
  - [out-of-office.md](agents/plan/out-of-office.md): setting out of office on a Workspace primary calendar, auto-declining meetings and how it shows.
  - [tasks.md](agents/plan/tasks.md): Google Tasks read live: the Tasks tab, tasks in the calendar views and in the new event sheet.
  - [context-menu.md](agents/plan/context-menu.md): the right-click menu on events, shared with eml through `packages/ui`.

## Working with the plans

- Check the relevant plan before changing behavior, and update the plan in the same change when behavior deliberately differs from it.
- New features get their own file in `agents/plan/` instead of growing `init.md`. A new plan lists the sections of earlier plans it changes.
- Plans describe intended design; not everything in them is implemented yet.

## Commands and pull requests

Run commands from the repository root: `just cal <recipe>` for cal's recipes (`dev`, `db`, `migrate`, `migration`, `seed-admin`, `gen`, `build`, ...), and `just lint cal` and `just test cal` for cal plus the shared code it uses. Pull requests follow the repository [AGENTS.md](../../AGENTS.md#pull-requests): DB-only PRs for `db/`, one open DB PR per app, mobile screenshots for UI changes, and `/try app=cal` and `/revert app=cal` to deploy and roll back.
