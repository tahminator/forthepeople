# AGENTS.md

cal is a PWA calendar client for Google accounts, forked from eml: a Go backend (`./`), a Vite + React PWA (`./js/`), Postgres migrations (`./db/`) and the container build (`./infra/`). It also serves the live event widget eml embeds.

## Read first

- [STYLEGUIDE.md](STYLEGUIDE.md): engineering conventions and hard rules (no comments, natural blank lines, layering, secret handling, lint, tests). Follow it for every change.
- [agents/plan/](agents/plan): build plans, the source of truth for behavior, endpoints, configuration, milestones and deployment.
  - [init.md](agents/plan/init.md): the base application, what was kept from eml, what was repurposed or removed, what is new, milestones, configuration and manual verification.
  - [ci-cd.md](agents/plan/ci-cd.md): the CI/CD contract and PR slash commands, carried over from eml.
  - [accounts.md](agents/plan/accounts.md): adding Google accounts (personal and Workspace), credential encryption and re-auth.
  - [sync.md](agents/plan/sync.md): calendar list and event sync, the stored window, live reads outside it, and the read API.
  - [views.md](agents/plan/views.md): Schedule, Day, Week and Month views, the account switcher and All calendars, the event view and the shared event card.
  - [navigation.md](agents/plan/navigation.md): the 3 Day view, swiping, quick create and event view (its toolbar and drawer are replaced by identity.md).
  - [identity.md](agents/plan/identity.md): the shell shared with fin and eml (toolbar pill, tab bar, large title, Calendars sheet), the Up next card, keyboard shortcuts and grid chips.
  - [events.md](agents/plan/events.md): creating, editing, deleting and answering events, guests, optional guests, hidden guest lists, Meet, repeats, and event drafts.
  - [search.md](agents/plan/search.md): the event search syntax and execution.
  - [notifications.md](agents/plan/notifications.md): Web Push for new invitations and event reminders.
  - [embed.md](agents/plan/embed.md): the live event widget eml embeds, on both the cal and the eml side.
  - [new-event-sheet.md](agents/plan/new-event-sheet.md): the quick create sheet as the only new event screen, its peek and full states and every field in place.
  - [text-size.md](agents/plan/text-size.md): the Settings text size control that scales all text from the device's size.
  - [mcp.md](agents/plan/mcp.md): MCP calendar tools and the OAuth scopes, including eml's `cal:embed`.

## Working with the plans

- Check the relevant plan before changing behavior, and update the plan in the same change when behavior deliberately differs from it.
- New features get their own file in `agents/plan/` instead of growing `init.md`. A new plan lists the sections of earlier plans it changes.
- Plans describe intended design; not everything in them is implemented yet.

## Pull requests

- Database migrations go in DB-only PRs (any number of migrations, nothing else), merged before the app PR that uses them. Follow [Database changes](STYLEGUIDE.md#database-changes) in STYLEGUIDE.md, including the one-open-DB-PR merge queue; CI fails a PR that mixes migrations with other files or collides on a migration number.

- Fill in [.github/pull_request_template.md](.github/pull_request_template.md): summary, testing, and mobile screenshots.
- A PR that adds or changes UI must embed mobile screenshots of every new or changed screen, dialog, and state (loading, empty, and error included when they changed). A PR without them is not ready for review. Write "No UI changes" when nothing visible changed.
- Capture them in a real browser (such as Playwright) at a 390x844 viewport with `deviceScaleFactor: 2`, once with `colorScheme: "light"` and once with `colorScheme: "dark"`. Mock the API when there is no backend with data.
- Never commit PR screenshots, not even temporarily: they stay in git history. The only committed screenshots are the README's, in `screenshots/`, taken with demo data. Upload each PNG the way the web editor does and embed the returned `https://github.com/user-attachments/assets/...` URL:

  ```sh
  curl -sS -X POST \
    "https://uploads.github.com/user-attachments/assets?name=inbox-light.png&content_type=image/png&repository_id=$(gh api repos/tahminator/cal --jq .id)" \
    -H "Authorization: Bearer $(gh auth token)" -H "Accept: application/json" \
    --data-binary @inbox-light.png
  ```

  The endpoint is undocumented and may change. If it fails, or your environment can't reach it, share the screenshots where the requester can see them, such as the chat or thread that asked for the PR, and say in the PR's Mobile screenshots section where they are.
