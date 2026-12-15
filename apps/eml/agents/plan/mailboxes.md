# eml — Mailboxes plan

A mailbox is one email address the user reads and sends from in eml. A user has any number of them. There are two kinds:

- `google`: a personal Gmail or Google Workspace account, added through Google OAuth and used through the Gmail API.
- `imap`: any other mailbox, usually on a custom domain, added with IMAP and SMTP server settings and a password or app password.

Signing in to eml and adding a mailbox are separate. eml sign-in stays fin's Google OIDC with the allow-list ([init.md](init.md) §1.3). A user can sign in with one Google account and add a different one, or none, as a mailbox.

This plan changes these sections of earlier plans:

- init.md §1.3: `internal/encryption` gains its first user, and `RateLimitScope` gains `mailbox_test`.
- init.md §1.5: Settings gains a **Mailboxes** section.

## 1. Decisions

| Topic                  | Decision                                                                                                                                                                                                                                       | Why                                                                                                                               |
| ---------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------- |
| Google protocol        | Gmail REST API (`google.golang.org/api/gmail/v1`), not IMAP with XOAUTH2                                                                                                                                                                        | Labels, threads, history-based incremental sync and native drafts map directly; one HTTP client, easy to fake in tests             |
| Google scopes          | `openid email profile https://www.googleapis.com/auth/gmail.modify https://www.googleapis.com/auth/gmail.send https://www.googleapis.com/auth/gmail.compose`, requested with `access_type=offline`, `prompt=consent` and `login_hint`         | Read, label, archive, trash, send and draft without the full `https://mail.google.com/` scope, which allows permanent deletion     |
| Personal vs Workspace  | Same flow and code. eml records the Workspace domain from the ID token's `hd` claim only to show it                                                                                                                                             | The Gmail API is identical; only admin policy differs                                                                             |
| Custom domains         | IMAP4rev1 with `UIDPLUS`, `MOVE`, `CONDSTORE` and `IDLE` used when offered, through `github.com/emersion/go-imap/v2`; SMTP submission through `github.com/emersion/go-smtp`; MIME through `github.com/emersion/go-message`                        | The common denominator for Fastmail, Migadu, Zoho, iCloud custom domains, cPanel and self-hosted servers                          |
| Custom-domain security | TLS only: implicit TLS (993 / 465) or STARTTLS (143 / 587). Plain-text connections are refused. Passwords or app passwords only; OAuth for non-Google providers is out of scope                                                                | No credential ever crosses the network in clear; app passwords cover the providers that disable basic passwords                  |
| Google Workspace on a custom domain | Discovery checks the domain's MX records; if they point at Google, the add screen offers **Continue with Google** instead of IMAP                                                                                               | Workspace on `you@company.com` works best through the Gmail API                                                                   |
| Microsoft 365 / Outlook | Out of scope for now                                                                                                                                                                                                                          | Needs a separate OAuth app and Graph or IMAP XOAUTH2; basic auth is off                                                           |
| Credential storage     | Google refresh tokens and IMAP/SMTP passwords encrypted with fin's `encryption.Cipher` and `SECRET_KEY`, bound to `mailboxes/<user_id>/<mailbox_id>/<column>`, encrypted and decrypted in the service layer as fin did for Plaid access tokens | Reuses audited code; a ciphertext copied into another row fails to decrypt                                                       |
| Duplicates             | One mailbox per `(user_id, lower(email))`. Adding the same address again reconnects it                                                                                                                                                         | Re-adding is the natural way to fix a broken mailbox                                                                              |
| Limit                  | 10 mailboxes per user                                                                                                                                                                                                                           | Bounds sync work for a small, self-hosted install                                                                                 |
| Default mailbox        | `users.default_mailbox_id`, set to the first mailbox added and changeable in Settings                                                                                                                                                          | Picks the From address in **All inboxes** and the mailbox opened first                                                           |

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
    refresh_token_ciphertext  bytea,
    imap_host                 text,
    imap_port                 integer,
    imap_security             text,
    smtp_host                 text,
    smtp_port                 integer,
    smtp_security             text,
    username                  text,
    password_ciphertext       bytea,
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

- `internal/mail`: the `Provider` interface and its types (`Folder`, `MessageHeader`, `Message`, `Attachment`, `OutgoingMessage`, `Draft`, `SyncPage`), and `mail.ErrReauthRequired`, `mail.ErrUnavailable`, which map to fin's `domain.ErrReauthRequired` and `domain.ErrUnavailable`.
- `internal/mail/gmail`: `Provider` over the Gmail API. Built per call from a refresh token with `golang.org/x/oauth2`, so it never stores tokens.
- `internal/mail/imap`: `Provider` over IMAP and SMTP, one short-lived connection per call; connection reuse is a later optimization.
- `internal/mail/discover`: settings discovery for custom domains (§3.4).

`mail.Provider` covers what all plans need, so later plans add methods, not interfaces:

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

`Account` carries the decrypted secret and server settings; services build it right before a call and drop it after.

### 3.2 Services

`MailboxService`:

- `StartGoogle(user)`: builds the consent URL with state, nonce and PKCE in a short-lived `eml_mailbox_oauth` cookie (`SameSite=Lax`, like fin's `eml_oauth`). Uses the same Google client as sign-in with the redirect `<PUBLIC_URL>/mailboxes/google/callback`.
- `FinishGoogle(user, code)`: exchanges the code, requires a refresh token and all three Gmail scopes in the granted scope list, calls `Verify`, then creates or reconnects the mailbox. Missing scopes (the user unticked a box) answer `ErrNotAllowed` with "Allow eml to read, send and draft mail to add this mailbox."
- `Discover(email)`: §3.4.
- `AddIMAP(user, settings)`: rate-limited by `RateLimitScope` `mailbox_test` (5 per 10 minutes per user), logs in to IMAP and SMTP (SMTP `AUTH` only, no send), then saves.
- `Update(user, id, input)`: display name, sender name, color, position, default.
- `Reconnect`: Google repeats `StartGoogle` with `login_hint`; IMAP takes a new password and re-verifies.
- `Remove(user, id)`: revokes the Google refresh token (`https://oauth2.googleapis.com/revoke`, failure logged and ignored), then deletes the row; messages and drafts go with it by `ON DELETE CASCADE`.

Any provider call that answers `ErrReauthRequired` (Google `invalid_grant`, IMAP `AUTHENTICATIONFAILED`) sets `status = needs_reauth` and `last_error`, exactly like fin's connections. The next successful call sets it back to `active`.

`UserService.DeleteAccount` and admin removal revoke every Google mailbox first, the way fin revoked Plaid items, and log, but do not fail on, tokens Google would not revoke.

### 3.3 HTTP surface

| Method and path                               | Purpose                                                                                          |
| --------------------------------------------- | ------------------------------------------------------------------------------------------------ |
| `GET /api/mailboxes`                          | The user's mailboxes in `position` order, with status, color and the default flag. Not paginated |
| `GET /mailboxes/google/start`                 | Plain mux route, redirects to Google. Optional `mailbox` query to reconnect                       |
| `GET /mailboxes/google/callback`              | Plain mux route, finishes and redirects to `/settings/mailboxes?added=<id>` or `?error=<reason>`  |
| `POST /api/mailboxes/discover`                | `{ email }` → suggested settings, or `{ provider: "google" }`                                     |
| `POST /api/mailboxes/imap`                    | Verify and add a custom-domain mailbox                                                           |
| `PATCH /api/mailboxes/{mailboxId}`            | Name, sender name, color, position, default                                                      |
| `PUT /api/mailboxes/{mailboxId}/password`     | Reconnect an IMAP mailbox                                                                        |
| `DELETE /api/mailboxes/{mailboxId}`           | Remove                                                                                           |

The two Google routes sit next to `/auth/google/*` outside `/api`, behind the session cookie, and are counted under `RouteGroupAuth`.

### 3.4 Discovery

For `user@domain`, in order, stopping at the first answer:

1. MX lookup. Google MX (`*.google.com`, `*.googlemail.com`) → `{ provider: "google" }`.
2. `https://autoconfig.<domain>/mail/config-v1.1.xml` and `https://<domain>/.well-known/autoconfig/mail/config-v1.1.xml`.
3. Thunderbird ISPDB `https://autoconfig.thunderbird.net/v1.1/<domain>`.
4. RFC 6186 SRV records `_imaps._tcp`, `_submissions._tcp`, `_submission._tcp`.
5. Nothing found: the form opens with `imap.<domain>:993 tls` and `smtp.<domain>:465 tls` filled in for editing.

Discovery fetches only public HTTPS URLs and DNS, with fin's `oauth.PublicAddressesOnly` dialer idea (refuse private, loopback and link-local addresses) so a user cannot make eml probe the cluster. The same guard applies when connecting to a user-supplied IMAP or SMTP host.

## 4. Frontend

Settings gains a **Mailboxes** section above Appearance: one row per mailbox (color dot, address, display name, a **Reconnect** badge when `needs_reauth`), then **Add mailbox**. Rows push `/settings/mailboxes/:mailboxId`; the add row pushes `/settings/mailboxes/new`. Both are detail panels with a **Settings** back button and swipe-back, like fin's Admin page.

- **Add mailbox** asks for the email address first and calls discover. Google answers show one **Continue with Google** button that navigates to `/mailboxes/google/start`. Everything else shows the server form prefilled, with an **Advanced** disclosure for hosts, ports and security, and an app-password hint naming the provider when discovery knew it.
- **Mailbox detail**: display name, sender name, color picker (five swatches), **Use as default**, **Reconnect**, and a destructive **Remove mailbox** with an `AlertDialog` that says mail stays on the server.
- The Inbox empty state from M0 becomes **Add your first mailbox** with a button to `/settings/mailboxes/new`.
- `/settings/mailboxes` becomes an addressable path in `router.ts` so the Google callback lands there.

Queries live in `lib/queries/mailboxes.ts`. Adding, updating and removing invalidate `mailboxes` and, from [reading.md](reading.md) on, the message lists.

## 5. Configuration

No new variables. The Google OAuth client used for sign-in gains the Gmail API, the three Gmail scopes on its consent screen, and the redirect URI `<PUBLIC_URL>/mailboxes/google/callback`.

## 6. Tests

- `MailboxService`: Google finish with missing refresh token, missing scopes, existing address (reconnect), limit reached; IMAP add with verify failures and throttling; remove revokes then deletes; re-auth status transitions.
- `discover`: each source with fake DNS and HTTP, private address refusal, MX detection.
- Handlers with `humatest`: tenancy (another user's mailbox is 404), secrets never in a response.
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
