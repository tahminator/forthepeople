# eml — Mailboxes plan

A mailbox is one email address the user reads and sends from in eml. A user has any number of them. There are two kinds:

- `google`: a personal Gmail or Google Workspace account, added through Google OAuth and used through the Gmail API.
- `imap`: any other mailbox, usually on a custom domain, added with IMAP and SMTP server settings and a password or app password.

Signing in to eml and adding a mailbox are separate. eml sign-in stays fin's Google OIDC with the allow-list ([init.md](init.md) §1.3). A user can sign in with one Google account and add a different one, or none, as a mailbox.

This plan changes these sections of earlier plans:

- init.md §1.3: `internal/encryption` gains its first user, and `RateLimitScope` gains `mailbox_test`.
- init.md §1.5: Settings gains a **Mailboxes** section.
- init.md §5: M1 and the mailbox-adding part of M3 ship together.

## 1. Decisions

| Topic                  | Decision                                                                                                                                                                                                                                       | Why                                                                                                                               |
| ---------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------- |
| Google protocol        | Gmail REST API (`google.golang.org/api/gmail/v1`), not IMAP with XOAUTH2                                                                                                                                                                        | Labels, threads, history-based incremental sync and native drafts map directly; one HTTP client, easy to fake in tests             |
| Google scopes          | `openid email profile https://www.googleapis.com/auth/gmail.modify https://www.googleapis.com/auth/gmail.send https://www.googleapis.com/auth/gmail.compose` (required), plus `https://www.googleapis.com/auth/contacts.readonly https://www.googleapis.com/auth/contacts.other.readonly https://www.googleapis.com/auth/directory.readonly` (requested on connect/reconnect for contact & Workspace directory lookup), requested with `access_type=offline`, `prompt=consent select_account` and `login_hint` | Read, label, archive, trash, send and draft without the full `https://mail.google.com/` scope, which allows permanent deletion; People API read scopes enable contact and directory autocomplete while remaining optional for existing grants |
| Personal vs Workspace  | Same flow and code. eml records the Workspace domain from the ID token's `hd` claim only to show it                                                                                                                                             | The Gmail API is identical; only admin policy differs                                                                             |
| Custom domains         | IMAP4rev1 with `UIDPLUS`, `MOVE`, `CONDSTORE` and `IDLE` used when offered, through `github.com/emersion/go-imap/v2`; SMTP submission through `github.com/emersion/go-smtp`; MIME through `github.com/emersion/go-message`                        | The common denominator for Fastmail, Migadu, Zoho, iCloud custom domains, cPanel and self-hosted servers                          |
| Custom-domain security | TLS only: implicit TLS (993 / 465) or STARTTLS (143 / 587). Plain-text connections are refused. Passwords or app passwords only; OAuth for non-Google providers is out of scope                                                                | No credential ever crosses the network in clear; app passwords cover the providers that disable basic passwords                  |
| Google Workspace on a custom domain | Discovery checks the domain's MX records and autoconfig; if either points at Google, the add screen offers **Continue with Google** instead of IMAP                                                                                               | Workspace on `you@company.com` works best through the Gmail API                                                                   |
| Microsoft 365 / Outlook | Out of scope for now                                                                                                                                                                                                                          | Needs a separate OAuth app and Graph or IMAP XOAUTH2; basic auth is off                                                           |
| Credential storage     | Google refresh tokens and IMAP/SMTP passwords encrypted with fin's `encryption.Cipher` and `SECRET_KEY`, bound to `mailboxes/<user_id>/<mailbox_id>/<refresh_token\|password>`, encrypted and decrypted in the service layer as fin did for Plaid access tokens. Stored as the cipher's base64 output in `text` columns, like fin's Plaid tokens. Mailbox IDs come from `uuid.NewV7()` in Go so the ciphertext is bound before the insert | Reuses audited code; a ciphertext copied into another row fails to decrypt                                                       |
| Secrets in memory      | Passwords and refresh tokens travel from the request DTO to the provider as `secret.String` (§3.1), never as `string`                                                                                                                           | A secret cannot reach a log line, an error message or a JSON response by accident                                                |
| Duplicates             | One mailbox per `(user_id, lower(email))`. Adding the same address again reconnects it. Adding it as the other kind answers `ErrKindMismatch` (409)                                                                                              | Re-adding is the natural way to fix a broken mailbox                                                                              |
| Limit                  | 10 mailboxes connected at once per user (`domain.MailboxLimit`), not a lifetime cap: removing one frees a slot. Checked in the service and again atomically in the `INSERT`, which answers `domain.ErrMailboxLimit`. Reconnecting an address that is already connected works at the limit | Bounds sync work for a small, self-hosted install                                                                                 |
| Default mailbox        | `users.default_mailbox_id`, set to the first mailbox added and changeable in Settings. Removing the default makes the first remaining mailbox the default                                                                                      | Picks the From address in **All inboxes** and the mailbox opened first                                                           |

### Implementation notes

- Google mailboxes (M1) and adding custom-domain mailboxes through IMAP and SMTP (M3) shipped together, at the requester's ask. Reading, sync, sending and drafts are still later milestones ([init.md](init.md) §5), so today a mailbox can be added, verified, edited, reconnected and removed, but not read.
- Credential columns are `text`, not `bytea`, because `encryption.Cipher` returns base64.
- `domain.ErrInvalid` (422) is new: bad settings and failed IMAP/SMTP verification (a rejected login or an unreachable server) answer it.
- `tools/secretguard` and new depguard rules guard secret handling (§3.5).

## 2. Data

DB-only PR, one table per migration.

```sql
CREATE TABLE IF NOT EXISTS mailboxes (
    id                        uuid        PRIMARY KEY DEFAULT uuidv7(),
    user_id                   uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    kind                      text        NOT NULL,
    email                     text        NOT NULL,
    display_name              text,
    sender_name               text,
    color                     text        NOT NULL,
    position                  integer     NOT NULL DEFAULT 0,
    status                    text        NOT NULL DEFAULT 'active',
    google_sub                text,
    google_hosted_domain      text,
    refresh_token_ciphertext  text,
    imap_host                 text,
    imap_port                 integer,
    imap_security             text,
    smtp_host                 text,
    smtp_port                 integer,
    smtp_security             text,
    username                  text,
    password_ciphertext       text,
    last_synced_at            timestamptz,
    last_error                text,
    created_at                timestamptz NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX IF NOT EXISTS mailboxes_user_email_idx ON mailboxes (user_id, lower(email));
```

A second migration adds `users.default_mailbox_id uuid REFERENCES mailboxes (id) ON DELETE SET NULL`.

Enums, as Go string types with `Valid()`: `MailboxKind` (`google`, `imap`), `MailboxStatus` (`active`, `needs_reauth`, `error`), `ConnectionSecurity` (`tls`, `starttls`), `MailboxColor` (`blue`, `gray`, `indigo`, `teal`, `pink`, mapped to `--chart-1` … `--chart-5`; new mailboxes take the first color not in use).

Sync state lives in [reading.md](reading.md)'s tables, not here.

## 3. Backend

### 3.1 Packages

- `internal/mail`: the `Provider` interface and its types (`Folder`, `MessageHeader`, `Message`, `Attachment`, `OutgoingMessage`, `Draft`, `SyncPage`), `ContactFinder` (optional provider contact & Workspace directory lookup), and `mail.ErrReauthRequired`, `mail.ErrUnavailable`, which map to fin's `domain.ErrReauthRequired` and `domain.ErrUnavailable`. It also holds `GoogleAuthorizer` (consent URL, code exchange, revoke and the required scopes) and the dialer guard `PublicAddressesOnly` (§3.4).
- `internal/mail/gmail`: `Provider` over the Gmail API and Google People API (Contacts, Other Contacts, Workspace Directory). Built per call from a refresh token with `golang.org/x/oauth2`, so it never stores tokens. `gmail.OAuth` implements `mail.GoogleAuthorizer`.
- `internal/mail/imap`: `Provider` over IMAP and SMTP, one short-lived connection per call; connection reuse is a later optimization.
- `internal/mail/discover`: settings discovery for custom domains (§3.4).
- `internal/secret`: `secret.String` wraps passwords and refresh tokens from the request DTO to the provider. It redacts itself in `fmt` (`%v`, `%s`, `%#v`) and `slog`, refuses JSON and text marshaling, and gives its plaintext only through `Reveal()`. Its huma schema is a write-only string.

`mail.Provider` covers what all plans need, so later plans add methods, not interfaces. Today it has only `Verify`; reading, sending and drafts add the other methods below when they ship:

```go
type Provider interface {
	Verify(ctx context.Context, account Account) (Identity, error)
	Folders(ctx context.Context, account Account) ([]Folder, error)
	Sync(ctx context.Context, account Account, cursor Cursor) (SyncPage, error)
	Message(ctx context.Context, account Account, ref MessageRef) (Message, error)
	Attachment(ctx context.Context, account Account, ref AttachmentRef) (io.ReadCloser, error)
	Modify(ctx context.Context, account Account, refs []MessageRef, change Change) error
	Send(ctx context.Context, account Account, message OutgoingMessage) (MessageRef, error)
	SaveDraft(ctx context.Context, account Account, draft Draft) (DraftRef, error)
	DeleteDraft(ctx context.Context, account Account, ref DraftRef) error
}
```

`Account` carries the decrypted secret as a `secret.String` and the server settings; services build it right before a call and drop it after.

### 3.2 Services

`MailboxService`:

- `StartGoogle(user)`: checks the limit unless the address is already connected, then builds the consent URL with state, nonce and PKCE in a short-lived `eml_mailbox_oauth` cookie (`SameSite=Lax`, like fin's `eml_oauth`, scoped to the path `/mailboxes/google/`). Uses the same Google client as sign-in with the redirect `<PUBLIC_URL>/mailboxes/google/callback`.
- `FinishGoogle(user, code)`: exchanges the code, requires a verified email, a refresh token and all three Gmail scopes in the granted scope list, calls `Verify`, then creates or reconnects the mailbox. Missing scopes (the user unticked a box) answer `ErrNotAllowed` with "Allow eml to read, send and draft mail to add this mailbox." If saving fails, the new grant is revoked.
- `Discover(email)`: §3.4.
- `AddIMAP(user, settings)`: rate-limited by `RateLimitScope` `mailbox_test` (5 per 10 minutes per user), logs in to IMAP and SMTP (SMTP `AUTH` only, no send), then saves. A rejected login or an unreachable server answers `ErrInvalid` (422) with the server's reason.
- `Update(user, id, input)`: display name, sender name, color, position, and `isDefault: true` to make the mailbox the default.
- `Reconnect`: Google repeats `StartGoogle` with `login_hint`; IMAP takes a new password and re-verifies.
- `Remove(user, id)`: revokes the Google refresh token (`https://oauth2.googleapis.com/revoke`, failure logged and ignored), then deletes the row; messages and drafts go with it by `ON DELETE CASCADE`. Removing the default mailbox makes the first remaining one the default.

Any provider call that answers `ErrReauthRequired` (Google `invalid_grant`, IMAP `AUTHENTICATIONFAILED`) sets `status = needs_reauth` and `last_error`, exactly like fin's connections. The next successful call sets it back to `active`. Reconnecting already sets it back; the transition to `needs_reauth` arrives with sync in [reading.md](reading.md), the first background provider calls.

`UserService.DeleteAccount` and admin removal revoke every Google mailbox first through a `MailboxRevoker` interface (`MailboxService.RevokeAll`), the way fin revoked Plaid items, and log, but do not fail on, tokens Google would not revoke.

### 3.3 HTTP surface

| Method and path                               | Purpose                                                                                          |
| --------------------------------------------- | ------------------------------------------------------------------------------------------------ |
| `GET /api/mailboxes`                          | `{ items, limit }`: the user's mailboxes in `position` order, with status, color and the default flag, and the limit so the UI can show "N of 10". Not paginated |
| `GET /mailboxes/google/start`                 | Plain mux route, checks the limit and redirects to Google. Optional `mailbox` query to reconnect and `email` query for `login_hint` |
| `GET /mailboxes/google/callback`              | Plain mux route Google redirects to. Reads no session: the `SameSite=Strict` session cookie is not sent on a navigation from Google's consent page, so it answers a page that navigates to `/mailboxes/google/finish` with `code`, `state` and `error` |
| `GET /mailboxes/google/finish`                | Plain mux route, needs the session, finishes and redirects to `/settings/mailboxes/<id>?added=1`, or to `/settings/mailboxes/new?error=<reason>` |
| `POST /api/mailboxes/discover`                | `{ email }` → suggested settings, or `{ provider: "google" }`                                     |
| `POST /api/mailboxes/imap`                    | Verify and add a custom-domain mailbox                                                           |
| `PATCH /api/mailboxes/{mailboxId}`            | Name, sender name, color, position; `isDefault: true` makes it the default                       |
| `PUT /api/mailboxes/{mailboxId}/password`     | Reconnect an IMAP mailbox                                                                        |
| `DELETE /api/mailboxes/{mailboxId}`           | Remove                                                                                           |

The two Google routes sit next to `/auth/google/*` outside `/api`, behind the session cookie, and are counted under `RouteGroupAuth`. They need a signed-in user who accepted the terms: signed-out users go to `/login`, and users who have not accepted the terms go to `/`. The error reasons are `denied`, `admin_policy`, `scopes`, `limit`, `unverified`, `exists` (the address is connected as a custom domain), `not_found` (the mailbox to reconnect is gone) and `failed`.

Errors: `ErrInvalid` (422) for bad settings and failed IMAP/SMTP verification, `ErrKindMismatch` (409) when the address is already connected as the other kind, and `ErrMailboxLimit` (409) at the limit.

### 3.4 Discovery

`Discover` returns a `domain.MailboxDiscovery`. For `user@domain`, in order, stopping at the first answer:

1. MX lookup. Google MX (`*.google.com`, `*.googlemail.com`) → `{ provider: "google" }`.
2. `https://autoconfig.<domain>/mail/config-v1.1.xml` and `https://<domain>/.well-known/autoconfig/mail/config-v1.1.xml`.
3. Thunderbird ISPDB `https://autoconfig.thunderbird.net/v1.1/<domain>`.
4. RFC 6186 SRV records `_imaps._tcp`, `_submissions._tcp`, `_submission._tcp`.
5. Nothing found: the form opens with `imap.<domain>:993 tls` and `smtp.<domain>:465 tls` filled in for editing.

When steps 2–4 answer with Gmail's IMAP host (`imap.gmail.com`, `imap.googlemail.com`), the answer is `{ provider: "google" }` too. This catches Workspace domains whose MX points at a filtering gateway such as Proofpoint or Mimecast, like `nyu.edu`.

Autoconfig and ISPDB servers that only offer plain-text connections are skipped; implicit TLS is preferred over STARTTLS.

Discovery fetches only public HTTPS URLs and DNS so a user cannot make eml probe the cluster. The guard is fin's `oauth.PublicAddressesOnly` idea as `mail.PublicAddressesOnly`: a dialer `ControlContext` check that refuses private, loopback, link-local and other non-public addresses on every resolved address, so DNS rebinding and redirects cannot get past it. The same dialer is used for discovery HTTP and for IMAP and SMTP connections to user-supplied hosts. With `APP_ENV=development` any address is allowed, so local test servers work.

### 3.5 Guardrails

Requested by Tahmid, so mistakes with secrets fail lint instead of review. `tools/secretguard` runs in `just lint-go`, and therefore in CI, and fails when:

- `Reveal()` is called outside `internal/service`, `internal/mail` and `internal/secret`.
- Any `*Ciphertext` field is touched outside `internal/domain`, `internal/repository` and `internal/service`.
- A log call (`slog`, a logger, `log.Print*`) is passed a `Password`, `RefreshToken`, `AccessToken`, `SecretKey` or `Token` field, a `*Ciphertext` field, a variable named `password`, `token`, `refreshToken` or `secretKey` (any case), or a revealed secret.

depguard rules in `.golangci.yml` keep the layers apart: handlers and server can't import `internal/encryption`, `internal/mail` or `internal/repository/postgres` (their tests can); repositories can't import encryption or mail; providers under `internal/mail` can't import encryption, repository or service; domain can't import encryption. STYLEGUIDE.md lists these as rules.

## 4. Frontend

Settings gains a **Mailboxes** section above Appearance: one row per mailbox (color dot, address, display name, a **Reconnect** badge when `needs_reauth`), then **Add mailbox**. Rows push `/settings/mailboxes/:mailboxId`; the add row pushes `/settings/mailboxes/new`. Both are detail panels with a **Settings** back button and swipe-back, like fin's Admin page.

- Below the rows, a footer shows "N of 10" from the list's `limit`. There is no separate `/settings/mailboxes` landing route.
- **Add mailbox** asks for the email address first and calls discover. Google answers show one **Continue with Google** button that navigates to `/mailboxes/google/start`. Everything else shows the server form prefilled, with an **Advanced** disclosure for hosts, ports and security, and an app-password hint naming the provider when discovery knew it.
- **Mailbox detail**: display name, sender name, color picker (five swatches), **Use as default**, **Reconnect**, and a destructive **Remove mailbox** with an `AlertDialog` that says mail stays on the server.
- The Inbox empty state from M0 becomes **Add your first mailbox** with a button to `/settings/mailboxes/new`.
- `/settings/mailboxes/new` and `/settings/mailboxes/:mailboxId` are addressable paths in `router.ts` so the Google callback lands on them: `?added=1` on the new mailbox's detail, `?error=<reason>` on the add screen.

Queries live in `lib/queries/mailboxes.ts`. Adding, updating and removing invalidate `mailboxes` and, from [reading.md](reading.md) on, the message lists.

## 5. Configuration

No new variables. The Google OAuth client used for sign-in gains the Gmail API, the three Gmail scopes on its consent screen, and the redirect URI `<PUBLIC_URL>/mailboxes/google/callback`.

## 6. Tests

- `MailboxService`: Google finish with missing refresh token, missing scopes, existing address (reconnect), limit reached; IMAP add with verify failures and throttling; remove revokes then deletes; re-auth status transitions.
- `discover`: each source with fake DNS and HTTP, private address refusal, MX detection.
- Handlers with `humatest`: tenancy (another user's mailbox is 404), secrets never in a response.
- `secret.String`: redacted in `fmt` and `slog`, refuses marshaling. `secretguard`: each rule with a passing and a failing source.
- `gmail` and `imap` providers are thin wrappers and are verified by hand ([init.md](init.md) §7); their mapping functions (labels to folders, IMAP flags) are unit-tested.

## 7. Google OAuth app status

From Google's documentation, checked while writing this plan:

- Gmail's read and modify scopes are **restricted**. A public app using them needs verification and a yearly third-party security assessment ([restricted scope verification](https://developers.google.com/identity/protocols/oauth2/production-readiness/restricted-scope-verification), [Gmail scopes](https://developers.google.com/workspace/gmail/api/auth/scopes)).
- An External app in **Testing** issues refresh tokens that expire after 7 days, which would sign every mailbox out weekly ([manage app audience](https://support.google.com/cloud/answer/15549945)).
- An unverified app **In production** works for up to 100 users, who see an "unverified app" screen once ([unverified apps](https://support.google.com/cloud/answer/7454865)). An **Internal** app skips this for users inside one Workspace.

So the operator publishes eml's OAuth app as **In production** and stays unverified, which fits an allow-list well under 100 people. The add-mailbox screen explains the unverified-app screen before redirecting. Verification is only needed if eml ever opens up, and is out of scope.

## 8. Risks

- Workspace admins can block unverified apps; Google's `admin_policy_enforced` error is shown as "Your Workspace admin blocks eml. Ask them to allow it, or add this mailbox as a custom domain if IMAP is allowed."
- Some hosts rate-limit or lock accounts after repeated failed logins; the `mailbox_test` limit keeps eml from causing that.
