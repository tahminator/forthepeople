# AGENTS.md

eml is a PWA email client for Google and custom-domain mailboxes: a Go backend (`./`), a Vite + React PWA (`./js/`), Postgres migrations (`./db/`) and the container build (`./infra/`).

## Read first

- [STYLEGUIDE.md](STYLEGUIDE.md): engineering conventions and hard rules (no comments, natural blank lines, layering, secret handling, lint, tests). Follow it for every change.
- [agents/plan/](agents/plan): build plans, the source of truth for behavior, endpoints, configuration, milestones and deployment.
  - [init.md](agents/plan/init.md): the base application, what was kept and changed from fin, what is new, milestones and manual verification.
  - [ci-cd.md](agents/plan/ci-cd.md): the CI/CD contract and PR slash commands, carried over from fin.
  - [mailboxes.md](agents/plan/mailboxes.md): adding Google (personal and Workspace) and custom-domain IMAP/SMTP mailboxes, credential encryption and re-auth.
  - [reading.md](agents/plan/reading.md): mail sync, the Inbox, the mailbox switcher and All inboxes, threads, safe message bodies, read, star, archive and trash.
  - [search.md](agents/plan/search.md): the query syntax and execution for searching and filtering lists.
  - [compose.md](agents/plan/compose.md): compose, reply, reply all and forward with To, Cc and Bcc, the From picker, sending, and drafts.
  - [notifications.md](agents/plan/notifications.md): Web Push for new mail, per mailbox.
  - [text-size.md](agents/plan/text-size.md): the Settings text size control that scales all text from the device's size.
  - [mcp.md](agents/plan/mcp.md): bringing fin's MCP server back with mail read and draft tools.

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
    "https://uploads.github.com/user-attachments/assets?name=inbox-light.png&content_type=image/png&repository_id=$(gh api repos/tahminator/eml --jq .id)" \
    -H "Authorization: Bearer $(gh auth token)" -H "Accept: application/json" \
    --data-binary @inbox-light.png
  ```

  The endpoint is undocumented and may change. If it fails, or your environment can't reach it, share the screenshots where the requester can see them, such as the chat or thread that asked for the PR, and say in the PR's Mobile screenshots section where they are.
