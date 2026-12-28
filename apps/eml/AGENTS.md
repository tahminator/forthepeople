# AGENTS.md

eml is a PWA email client for Google and custom-domain mailboxes, one of the apps in the forthepeople monorepo: a Go `package main` (`./`, app code in `./internal/`), a Vite + React PWA (`./js/`), Postgres migrations (`./db/`) and the container build (`./infra/`). Shared Go lives in the root `internal/`, shared frontend code in `packages/`.

## Read first

- The repository [AGENTS.md](../../AGENTS.md): layout, where shared and app code go, commands, pull request rules and the shared-table rule.
- The repository [STYLEGUIDE.md](../../STYLEGUIDE.md): the conventions and hard rules every app shares (no comments, natural blank lines, layering, secret handling, design language, lint, tests, database changes). Follow it for every change.
- [STYLEGUIDE.md](STYLEGUIDE.md): eml's own rules on top of it (mail providers, untrusted message content, Bcc handling, dialing user-supplied hosts).
- [agents/plan/](agents/plan): build plans, the source of truth for behavior, endpoints, configuration, milestones and deployment.
  - [init.md](agents/plan/init.md): the base application, what was kept and changed from fin, what is new, milestones and manual verification.
  - [ci-cd.md](agents/plan/ci-cd.md): this app's CI/CD details; the shared contract is the root [agents/plan/ci-cd.md](../../agents/plan/ci-cd.md).
  - [mailboxes.md](agents/plan/mailboxes.md): adding Google (personal and Workspace) and custom-domain IMAP/SMTP mailboxes, credential encryption and re-auth.
  - [reading.md](agents/plan/reading.md): mail sync, the Inbox, the mailbox switcher and All inboxes, threads, safe message bodies, read, star, archive and trash.
  - [search.md](agents/plan/search.md): the query syntax and execution for searching and filtering lists.
  - [compose.md](agents/plan/compose.md): compose, reply, reply all and forward with To, Cc and Bcc, the From picker, sending, and drafts.
  - [notifications.md](agents/plan/notifications.md): Web Push for new mail, per mailbox.
  - [text-size.md](agents/plan/text-size.md): the Settings text size control that scales all text from the device's size.
  - [mcp.md](agents/plan/mcp.md): bringing fin's MCP server back with mail read and draft tools.
  - [feel.md](agents/plan/feel.md): instant open, immediate moves with undo, multi-select, the thread action bar, the compose sheet and keyboard shortcuts.
  - [mcp-tools.md](agents/plan/mcp-tools.md): the fuller MCP toolset: organizing threads under `eml:organize`, reply and forward drafts, listing and deleting drafts, reading and adding attachments, and HTML bodies.
  - [unsubscribe.md](agents/plan/unsubscribe.md): one-tap unsubscribe from List-Unsubscribe headers (one-click, email or the sender's page), in the thread view and over MCP.
  - [copy-codes.md](agents/plan/copy-codes.md): a bar with a Copy button for verification codes and temporary passwords found in a message.
  - [packages.md](agents/plan/packages.md): the package card for shipping numbers found in a message, and the plan for live status and notifications.
  - [thread-paging.md](agents/plan/thread-paging.md): swipe, the arrow buttons or the arrow keys to move to the next or previous conversation in the list.

## Working with the plans

- Check the relevant plan before changing behavior, and update the plan in the same change when behavior deliberately differs from it.
- New features get their own file in `agents/plan/` instead of growing `init.md`. A new plan lists the sections of earlier plans it changes.
- Plans describe intended design; not everything in them is implemented yet.

## Commands and pull requests

Run commands from the repository root: `just eml <recipe>` for eml's recipes (`dev`, `db`, `migrate`, `migration`, `seed-admin`, `gen`, `build`, ...), and `just lint eml` and `just test eml` for eml plus the shared code it uses. Pull requests follow the repository [AGENTS.md](../../AGENTS.md#pull-requests): DB-only PRs for `db/`, one open DB PR per app, mobile screenshots for UI changes, and `/try app=eml` and `/revert app=eml` to deploy and roll back.
