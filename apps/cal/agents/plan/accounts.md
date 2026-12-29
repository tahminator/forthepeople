# cal — Accounts plan

An account is one Google account (personal Gmail or Google Workspace) whose calendars cal shows. A user has any number of them, up to a limit. Unlike eml's mailboxes there is one kind only: cal does not support custom domains, CalDAV or other providers.

Signing in to cal and adding an account are separate, exactly as in eml. cal sign-in is Google OIDC with the allow-list ([init.md](init.md) §1.3). A user can sign in with one Google account and add a different one, or several.

This plan is eml's `mailboxes.md` with the IMAP half removed and Gmail swapped for Google Calendar.

## 1. Decisions

| Topic                 | Decision                                                                                                                                                                                                                         | Why                                                                                                                  |
| --------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------- |
| Protocol              | Google Calendar API v3 (`google.golang.org/api/calendar/v3`)                                                                                                                                                                     | Sync tokens, instances, RSVP, Meet links and `sendUpdates` map directly                                              |
| Scopes                | Required: `openid email profile https://www.googleapis.com/auth/calendar.events https://www.googleapis.com/auth/calendar.calendarlist.readonly`. Optional, requested on connect and reconnect: `contacts.readonly`, `contacts.other.readonly`, `directory.readonly` for guest suggestions, and `calendar.freebusy` for guests' busy times while creating an event, and `tasks` for Google Tasks ([tasks.md](tasks.md)). `access_type=offline`, `prompt=consent select_account`, `login_hint` | Read and write events on every calendar and list calendars, without the full `calendar` scope that can delete calendars and change sharing |
| Personal vs Workspace | Same flow and code. The Workspace domain comes from the ID token's `hd` claim and is only shown                                                                                                                                | The Calendar API is identical                                                                                        |
| Credential storage    | Refresh token encrypted with `encryption.Cipher` and `SECRET_KEY`, bound to `accounts/<user_id>/<account_id>/refresh_token`, stored as base64 in `refresh_token_ciphertext`. Account IDs come from `uuid.NewV7()` in Go before the insert | Same as eml                                                                                                          |
| Secrets in memory     | Refresh tokens travel as `secret.String` from the OAuth exchange to the provider                                                                                                                                                 | Same as eml                                                                                                          |
| Duplicates            | One account per `(user_id, lower(email))`. Adding the same address again reconnects it                                                                                                                                          | Re-adding is the natural way to fix a broken account                                                                 |
| Limit                 | 10 accounts connected at once per user (`domain.AccountLimit`), checked in the service and again atomically in the `INSERT` (`domain.ErrAccountLimit`). Reconnecting works at the limit                                          | Bounds sync work                                                                                                     |
| Default account       | `users.default_account_id`, set to the first account added, changeable in Settings. Removing the default makes the first remaining account the default                                                                          | Picks the calendar new events go to and the scope opened first                                                       |
| Colors                | `blue`, `gray`, `indigo`, `teal`, `pink`, mapped to `--chart-1` … `--chart-5`; a new account takes the first color not in use                                                                                                    | Same palette as eml so the apps match. Calendars keep their own Google colors ([views.md](views.md) §3)             |

## 2. Data

```sql
accounts (
    id, user_id, email, display_name, color, position, status,
    google_sub, google_hosted_domain, refresh_token_ciphertext,
    notify, notified_through, last_synced_at, last_error, created_at
)
UNIQUE (user_id, lower(email))
users.default_account_id uuid REFERENCES accounts (id) ON DELETE SET NULL
```

See `db/000005_create_accounts.up.sql` and `db/000006_add_users_default_account.up.sql`. Domain types are in `internal/domain/account.go`: `Account`, `AccountStatus` (`active`, `needs_reauth`, `error`), `AccountColor`, `NewAccount`, `AccountCredentials`, `AccountUpdate`, `AccountSyncResult`.

Calendars and events hang off an account with `ON DELETE CASCADE` ([sync.md](sync.md)).

## 3. Backend

### 3.1 Packages

- `internal/calendar`: the `Provider` interface and its types, `ContactFinder`, `GoogleAuthorizer`, `GoogleGrant`, `Credentials`, and the errors `ErrReauthRequired`, `ErrAdminPolicy`, `ErrUnavailable`, `ErrSyncExpired`, `ErrNotFound`, `ErrForbidden`, which the service maps to `domain.ErrReauthRequired`, `domain.ErrUnavailable`, `domain.ErrNotFound` and `domain.ErrNotAllowed`.
- `internal/calendar/google`: `Provider` over the Calendar API and `ContactFinder` over the People API, both built per call from a refresh token with `golang.org/x/oauth2`, so they never store tokens; `OAuth` implements `calendar.GoogleAuthorizer`. These are eml's `gmail.OAuth` and `gmail` contacts code moved and re-scoped.
- `internal/secret` and `internal/encryption`: unchanged.

`calendar.Provider` (`internal/calendar/calendar.go`) is the whole surface every plan needs:

```go
type Provider interface {
	Verify(ctx, credentials) (Identity, error)
	Calendars(ctx, credentials) ([]domain.CalendarUpsert, error)
	SyncEvents(ctx, credentials, calendarID string, request SyncRequest) (SyncPage, error)
	Events(ctx, credentials, calendarID string, from, to time.Time) ([]domain.EventData, error)
	FindByICalUID(ctx, credentials, calendarID, icalUID string) ([]domain.EventData, error)
	Event(ctx, credentials, calendarID, eventID string) (domain.EventData, error)
	CreateEvent(ctx, credentials, calendarID string, write EventWrite) (domain.EventData, error)
	UpdateEvent(ctx, credentials, calendarID, eventID string, write EventWrite) (domain.EventData, error)
	DeleteEvent(ctx, credentials, calendarID, eventID string, sendUpdates bool) error
	Respond(ctx, credentials, calendarID, eventID string, status domain.AttendeeStatus) (domain.EventData, error)
}
```

Calendar and event IDs passed to the provider are Google's (`calendars.external_id`, `events.external_id`); the service translates from cal's UUIDs.

### 3.2 `AccountService`

eml's `MailboxService` without IMAP:

- `StartGoogle(user, accountID?, loginHint?)`: checks the limit unless reconnecting, then builds the consent URL with state, nonce and PKCE in a short-lived `cal_account_oauth` cookie (`SameSite=Lax`, path `/accounts/google/`). Redirect `<PUBLIC_URL>/accounts/google/callback`.
- `FinishGoogle(user, code)`: exchanges the code, requires a verified email, a refresh token and both required Calendar scopes, calls `Verify` (the primary calendar can be read), then creates or reconnects the account and kicks off a background first sync ([sync.md](sync.md)). Missing scopes answer `ErrNotAllowed` with "Allow cal to see and edit your calendars to add this account." If saving fails, the new grant is revoked.
- `Update(user, id, input)`: display name, color, position, `notify`, and `isDefault: true`.
- `Remove(user, id)`: revokes the refresh token (failure logged and ignored), then deletes the row; calendars, events and drafts go with it.
- `RevokeAll(user)`: used by account deletion and admin removal through the `AccountRevoker` interface, as eml's `MailboxRevoker`.

Any provider call answering `ErrReauthRequired` (Google `invalid_grant`) sets `status = needs_reauth` and `last_error`; the next successful call sets it back to `active`.

### 3.3 HTTP surface

| Method and path                      | Purpose                                                                                                         |
| ------------------------------------ | --------------------------------------------------------------------------------------------------------------- |
| `GET /api/accounts`                  | `{ items, limit }` in `position` order. Not paginated                                                           |
| `GET /accounts/google/start`         | Plain mux route; optional `account` (reconnect) and `email` (`login_hint`) query                                |
| `GET /accounts/google/callback`      | Plain mux route Google redirects to; reads no session and answers a page in the app's light or dark background that replaces itself (`location.replace`, meta refresh without script) with `/accounts/google/finish` with `code`, `state` and `error`, and shows a Continue link only after a few seconds, because the `SameSite=Strict` session is not sent on a navigation from Google |
| `GET /accounts/google/finish`        | Uses the `SameSite=Strict` session or a 10-minute `HttpOnly; Secure; SameSite=Lax` session handoff cookie scoped to this path; clears the handoff, finishes and redirects to `/settings/accounts/<id>?added=1`, or `/settings/accounts/new?error=<reason>`. The code is redeemed once per user and `state`, detached from the request's cancellation: a repeat request (Continue, a reload, a browser that loads the page twice) waits for that result and gets the same redirect for 10 minutes |
| `PATCH /api/accounts/{accountId}`    | `{ displayName?, color?, position?, notify?, isDefault? }`                                                       |
| `DELETE /api/accounts/{accountId}`   | Remove                                                                                                          |

The account DTO is `{ id, email, displayName, color, position, status, hostedDomain, isDefault, notify, lastSyncedAt, lastError, createdAt }`. It never carries a token.

Error reasons on `/settings/accounts/new?error=`: `denied`, `admin_policy`, `scopes`, `limit`, `unverified`, `not_found` (the account to reconnect is gone) and `failed`.

### 3.4 Guardrails

eml's guardrails, re-pointed:

- `tools/secretguard`: `Reveal()` only in `internal/service`, `internal/calendar` and `internal/secret`; `*Ciphertext` only in `internal/domain`, `internal/repository` and `internal/service`; no secrets in log calls.
- depguard: handlers and server never import `internal/encryption`, `internal/calendar` or `internal/repository/postgres`; repositories never import encryption or calendar; `internal/calendar/**` never imports encryption, repository or service; domain never imports encryption; `internal/mcpserver` never imports calendar, encryption or service.

## 4. Frontend

Settings gains an **Accounts** section at the top: one row per account (color dot, address, display name, a **Reconnect** badge when `needs_reauth`), then **Add Google account**, and a footer "N of 10".

- **Add Google account** (`/settings/accounts/new`) explains the unverified-app screen in one line and has one **Continue with Google** button to `/accounts/google/start`. An `?error=` shows the reason. There is no email step: Google's account chooser is the picker.
- **Account detail** (`/settings/accounts/:accountId`): display name, color picker (five swatches), **Use as default**, **Notifications** switch, the account's calendars with visibility switches ([sync.md](sync.md) §4), **Reconnect**, and a destructive **Remove account** with an `AlertDialog` that says events stay in Google Calendar.
- The first-run empty state of every view is **Add your first account** with a button to `/settings/accounts/new`.

Queries live in `lib/queries/accounts.ts`. Adding, updating and removing invalidate `accounts`, `calendars` and every event query. Removing is optimistic: the account, its calendars, its events in every cached range and search, and its cached event pages leave the query cache (and so the offline caches) before the request returns, and come back with an error toast if it fails. Whenever the accounts list loads, any cached calendar or event of an account that is no longer in it is purged too (`lib/queries/account-data.ts`), so removing an account on another device or in another tab can't leave it behind.

## 5. Configuration

No new variables. The Google OAuth client gains the Calendar API, the People API and the Tasks API, the Calendar scopes on its consent screen, and `<PUBLIC_URL>/accounts/google/callback`.

## 6. Tests

`AccountService`: finish with a missing refresh token, missing scopes, an existing address (reconnect), the limit; remove revokes then deletes; re-auth status transitions. Handlers with `humatest`: tenancy (another user's account is 404) and no secrets in responses. `secret.String` and `secretguard` keep eml's tests with paths renamed.

## 7. Google OAuth app status

Calendar scopes are **sensitive**. A public app needs verification but no yearly security assessment. An External app in **Testing** issues refresh tokens that expire after 7 days. An unverified app **In production** works for up to 100 users who see the unverified-app screen once; an **Internal** app skips it inside one Workspace. cal publishes **In production** unverified, as eml does.

## 8. Risks

- A Workspace admin can block unverified apps; `admin_policy_enforced` reads "Your Workspace admin blocks cal. Ask them to allow it."
- Users who sign in to eml and cal with the same Google client see one consent screen per app; cal and eml should use separate OAuth clients so revoking one does not revoke the other.
