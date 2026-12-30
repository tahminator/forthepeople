# eml Style Guide

Follow the repository [STYLEGUIDE.md](../../STYLEGUIDE.md) for everything shared by the apps: general rules, Go structure, API, persistence, security, quality and tests, the frontend stack, data and components, the shared design language, database changes and CI/CD. This guide adds only eml's own rules, collected from the plans under [agents/plan](agents/plan) ([init.md](agents/plan/init.md) for the base app and what came from fin, [mailboxes.md](agents/plan/mailboxes.md) for mail providers). Paths are relative to `apps/eml` unless they start with `internal/` at the repository root, `packages/` or `tools/`.

## Go backend

- Keep mail-provider details behind `mail.Provider` (Gmail API and IMAP/SMTP implementations under `internal/mail/`). Providers accept decrypted tokens and passwords as `secret.String`. Handlers and the frontend never see which protocol a mailbox uses beyond its `kind`.
- Store provider identifiers (Gmail message, thread and history IDs, IMAP UIDs and UIDVALIDITY) as opaque `text` and compare them only for equality; never parse them as numbers in Go or JSON. Store message timestamps as `timestamptz` in UTC.
- Treat everything that arrives in a message (subject, sender names, headers, bodies, attachment names) as untrusted. Sanitize HTML bodies on the server (`internal/sanitize`) before they reach the client, render them only in a sandboxed iframe, and never fetch remote content in a body unless the user asks.
- Mail lists page by cursor instead of by offset (see [reading.md](agents/plan/reading.md)), because offsets shift as new mail arrives.
- Do not use database transactions; mail sync writes are idempotent and each mailbox's sync cursor is saved last.

## Security and operations

- Encrypt mailbox credentials (Google refresh tokens, IMAP/SMTP passwords) at rest with the additional data binding each value to its user, mailbox and column. Generate the mailbox ID in Go (`uuid.NewV7()`) before the insert so the ciphertext can be bound to it. Changing `SECRET_KEY` requires re-adding mailboxes.
- Carry passwords and tokens as `secret.String` from the request DTO to the provider. `tools/secretguard` allows `Reveal()` in eml only in `apps/eml/internal/service`, `apps/eml/internal/mail`, `apps/eml/internal/cal` and `apps/eml/internal/parcel`.
- `tools/bccguard` runs on `./apps/eml` in `just lint-go` and CI and fails when a string literal equal to `bcc` (any case) is passed to a call, such as `h.Set("Bcc", …)`, `textproto.Header.Add` or `SetAddressList("Bcc", …)`, or a literal starts a `Bcc:` header line, outside `internal/mail/mime`. Only `mime.Build` decides whether a Bcc header is written (Gmail's raw message needs it and Gmail strips it from delivered copies; SMTP submission never writes it); everywhere else Bcc travels as envelope recipients.
- depguard (`eml-*` rules in the root `.golangci.yml`): `internal/handler` and `internal/server` never import `internal/encryption`, `internal/pgkit`, pgx, `internal/mail`, `internal/repository/postgres`, `internal/sanitize` or `internal/cal` (their tests may); only `internal/sanitize` imports bluemonday; repositories never import encryption or mail; providers under `internal/mail` and the cal client under `internal/cal` and the carriers under `internal/parcel` never import encryption, repository or service; domain never imports encryption; `internal/mcpserver` never imports mail, encryption or service.
- Dial user-supplied hosts (discovery HTTP, IMAP, SMTP) only through `mail.NewDialer` with `mail.PublicAddressesOnly`, which checks every resolved address. Only `APP_ENV=development` may allow any address.
- Record sync and send failures in metrics. Scheduled mail sync runs on `SYNC_CRON`; `SYNC_CRON=off` disables it. Gmail push (Pub/Sub) and IMAP IDLE are later optimizations, not the baseline.

## Frontend

- Prefer icon-only buttons when the icon is self-describing, such as a pencil to compose, a trash can to delete or an archive box to archive.
- Custom UI beyond the shared pieces is reserved for message and thread rows, the message body frame, the recipient field and the compose editor.
- The `ftp` lint plugin allows a sandboxed iframe only in `src/components/message-frame.tsx` and `contenteditable` only in `src/components/compose-editor.tsx` (`js/.oxlintrc.json`). cal's event widget (`src/app/threads/_components/cal-event-embed.tsx`) is the one cross-origin frame ([cal's embed.md](../cal/agents/plan/embed.md)).
- The offline copy of mail is the platform query cache declared as `mailCache` in `src/lib/mail-cache.ts`.
- eml's server paths are `/mailboxes/*` and `/cal/connect/*` (`src/server-paths.ts`).
- Mail-shaped skeletons live in `src/components/skeletons.tsx` (`MessageListSkeleton`, `ThreadDetailSkeleton`).
