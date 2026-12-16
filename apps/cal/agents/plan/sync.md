# cal — Sync plan

Sync every account's calendar list and events into cal, so views read one table and **All calendars** is a single query. Depends on [accounts.md](accounts.md). This is eml's `reading.md` backend (sync service, scheduler, cooldown, window, expiry fallback) with mail replaced by calendars.

## 1. Decisions

| Topic                | Decision                                                                                                                                                                                                                                       | Why                                                                                     |
| -------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------- |
| What cal stores      | Every calendar in the account's calendar list, and every event instance inside the window, with everything the views need: times, text, conference link, organizer, attendees and statuses, recurrence rule, visibility flags                  | Calendar data is small; views, search, reminders and the embed read one table            |
| Window               | From `SYNC_PAST_DAYS` (90) days ago to `SYNC_FUTURE_DAYS` (365) days ahead, recorded per calendar in `window_start` / `window_end`                                                                                                             | Bounded storage; recurring events expand inside a finite range                          |
| Instances            | `events.list` with `singleEvents=true`, so recurring events arrive as instances (`recurringEventId` set). Each instance carries its series' raw `RRULE` lines in `recurrence_rule`, read from the series master once per sync page (`events.get` on the master, cached for the page) | Views and reminders work on instances; the editor needs the rule                         |
| Incremental sync     | A full window sync (`timeMin`, `timeMax`, `showDeleted=false`) returns a `nextSyncToken`; later syncs pass only `syncToken` (`showDeleted` is implied) and apply changed and cancelled instances. `410 Gone` is `calendar.ErrSyncExpired` and triggers one full window sync | Cheap when nothing changed                                                              |
| Window roll          | When `window_start` is more than one day behind `now - SYNC_PAST_DAYS`, the next sync is a full window sync, which deletes stored events of that calendar the provider no longer lists in the new window                                          | The window moves forward daily; instances that newly fall inside it arrive              |
| Outside the window   | `GET /api/events` for a range that extends past a calendar's window reads that part live from `Provider.Events` and merges it, without storing it                                                                                             | Browsing years ahead or behind still works                                               |
| Calendar list        | `calendarList.list` on every sync; new calendars are inserted with `visible` = Google's `selected`; removed calendars are deleted (their events cascade); name, color, time zone and access role are refreshed; `visible` is cal's own and never overwritten after insert | Visibility is a cal preference, like eml's per-mailbox settings                         |
| Calendar color       | Google's `backgroundColor` hex, stored as given                                                                                                                                                                                                 | Matches what the user picked in Google Calendar                                         |
| When sync runs       | On app open and pull-to-refresh / Refresh (`SYNC_COOLDOWN` per account, `RateLimitScope` `sync`), on `SYNC_CRON`, and in the background after an account is added or an event is written                                                      | Same model as eml                                                                       |
| Unified view         | **All calendars** is a query over the user's visible calendars of every account (active, `needs_reauth` or `error`; synced data stays readable)                                                                                               | No fan-out at read time                                                                 |
| Write-through        | Event writes ([events.md](events.md)) upsert the provider's answer immediately, so the UI does not wait for the next sync                                                                                                                       | Instant feedback                                                                        |

## 2. Data

`calendars` (`db/000007_create_calendars.up.sql`) and `events` (`db/000008_create_events.up.sql`). Domain types in `internal/domain/calendar.go` and `internal/domain/event.go`.

- `events.start_at` / `end_at` are `timestamptz`. All-day events store UTC midnights with an exclusive end, exactly like eml's parsed invites (`all_day = true`). Timed events store the instant; `time_zone` keeps the IANA zone Google reported, or the calendar's zone when the event has none.
- `organizer` is `jsonb` `{ "name", "email" }`; `attendees` is a `jsonb` array of `{ "name", "email", "status", "optional", "organizer", "self" }`. Google's `responseStatus` `needsAction` maps to `needs-action`.
- `self_status` is the `self` attendee's status, or NULL when the user is not on the guest list (their own events without guests).
- `external_id`, `ical_uid` and `recurring_event_id` are opaque `text` compared only for equality.
- Writes are upserts keyed by `(calendar_id, external_id)`; a calendar's `sync_token`, `window_start`, `window_end` and `synced_at` are written last, after its events, so an interrupted run repeats harmlessly. No transactions, as in eml.

Repository interfaces in `internal/repository`:

- `AccountRepository`: eml's `MailboxRepository` minus IMAP (`List`, `Find`, `FindByEmail`, `Create`, `Update`, `Reorder`, `Reconnect`, `SetDefault`, `Delete`, `SetSyncResult`, `ListSyncable`).
- `CalendarRepository`: `List(user)`, `ListForAccount(user, account)`, `Find(user, id)`, `Upsert(user, account, []CalendarUpsert) ([]Calendar, error)` (deletes calendars of the account not in the list), `Update(user, id, CalendarUpdate)`, `SaveSyncState(user, id, CalendarSyncState)`, `ClearSyncToken(user, id)`.
- `EventRepository`: `Range(user, EventQuery) ([]Event, error)` (overlap `start_at < to AND end_at > from`, ordered by `start_at, end_at DESC, id`), `Find(user, id)`, `FindByICalUID(user, icalUID, accountEmail?)`, `Upsert(user, account, calendar, []EventData) ([]Event, error)`, `DeleteExternal(user, calendar, []externalID)`, `DeleteOutside(user, calendar, keep []externalID, windowStart, windowEnd)`, `Delete(user, id)`, `Search(...)` ([search.md](search.md)), `Attendees(user, query, limit)` for guest suggestions, and the notification queries ([notifications.md](notifications.md)).

Every method takes the user ID and filters on it; `pgx.ErrNoRows` becomes `domain.ErrNotFound`.

## 3. Backend

`CalendarAccess` (eml's `MailAccess`): `Open(user, accountID)` and `For(account)` decrypt the refresh token and return `{ Account, Credentials, Provider }`.

`SyncService`:

- `SyncNow(user, accountID?)`: throttles each account (`sync` scope, one run per `SYNC_COOLDOWN`), skips `needs_reauth`, and reports `synced`, `throttled`, `needs_reauth` or `failed` per account.
- `SyncAccount(account)`: refreshes the calendar list, then syncs each calendar: full window sync when it has no token or the window has rolled, otherwise incremental; `ErrSyncExpired` clears the token and retries once as a full sync. Pages are applied as they arrive (upsert changed, delete cancelled). Success sets the account `active` with `last_synced_at`; `ErrReauthRequired` sets `needs_reauth`; other errors set `error` with the message. After a successful sync it calls the `CalendarSyncListener` ([notifications.md](notifications.md)).
- `SyncInBackground(user, accountID)`: used after adding an account and after event writes, detached from the request context, never failing the request.

`SyncScheduler`: eml's, on `SYNC_CRON`, over `AccountRepository.ListSyncable`, skipping an account still syncing, with `RunOnce` for tests.

`EventService` (read side; the write side is in [events.md](events.md)):

- `Range(user, from, to, accountID?, calendarID?)`: validates `to > from` and a span of at most 92 days; reads stored events; for calendars whose window does not cover the range, merges live `Provider.Events` results for the uncovered part. Live-only events are not stored, so they carry an empty `id`; opening one goes through `Open`. Hidden calendars are skipped unless `calendarID` names one.
- `Find(user, id)`: one event with its calendar and account.
- `Open(user, calendarID, externalID)`: fetches one event live and upserts it, so a live-only event can be opened and edited.

Calendars:

- `CalendarService.Update(user, id, { visible })`.

### 3.1 HTTP surface

| Method and path                         | Purpose                                                                                                                                       |
| --------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------- |
| `GET /api/calendars`                    | `{ items }`: every calendar, ordered by account position, primary first, then position                                                         |
| `PATCH /api/calendars/{calendarId}`     | `{ visible }`                                                                                                                                 |
| `GET /api/events?from=&to=&account=&calendar=` | `{ items, from, to }`. `from` and `to` are RFC 3339 instants; `account` is a UUID or `all` (default); at most 92 days                    |
| `GET /api/events/{eventId}`             | One event                                                                                                                                     |
| `POST /api/events/open`                 | `{ calendarId, externalId }` → the stored event, fetched live first; for live-only events from a range read                                  |
| `POST /api/sync?account=`               | Sync every account or one, throttled per account; returns per-account outcomes                                                               |

The calendar DTO: `{ id, accountId, name, description, timeZone, color, accessRole, isPrimary, visible, writable }`.

The event DTO, a superset of eml's `CalendarEvent` so the card code ports over unchanged:

```json
{
  "id": "uuid, or empty for a live-only event",
  "accountId": "uuid",
  "calendarId": "uuid",
  "externalId": "Google event ID",
  "icalUid": "string",
  "status": "confirmed | tentative | cancelled",
  "summary": "string",
  "description": "untrusted text, may contain Google's HTML",
  "location": "untrusted text",
  "start": "RFC 3339; midnight UTC of the first day when allDay",
  "end": "RFC 3339, exclusive; midnight UTC of the day after the last when allDay",
  "allDay": false,
  "timezone": "IANA zone",
  "isRecurring": false,
  "recurrence": "human readable, such as Weekly on Tuesday; empty when not recurring",
  "recurrenceRule": "raw RRULE lines joined by newlines",
  "htmlLink": "Google Calendar link",
  "conferenceUrl": "validated http(s) meeting link or empty",
  "organizer": { "name": "", "email": "" },
  "attendees": [{ "name": "", "email": "", "status": "accepted | declined | tentative | needs-action", "optional": false, "organizer": false, "self": false }],
  "selfStatus": "attendee status, omitted when the user is not a guest",
  "guestsCanSeeOtherGuests": true,
  "transparency": "opaque | transparent",
  "eventType": "default | outOfOffice | focusTime | workingLocation | birthday | fromGmail"
}
```

`recurrence` comes from `recurrence_rule` through the RRULE formatter that was eml's ICS parser code (`FREQ`, `INTERVAL`, `BYDAY`, `COUNT`, `UNTIL`). `conferenceUrl` picks, in order, the Meet `hangoutLink`, a `video` entry point of `conferenceData`, then the first Meet, Zoom or Teams URL in the location or description, rejecting anything that is not `http(s)`, as eml did.

### 3.2 Metrics

`cal_syncs_total{trigger,outcome}`, `cal_scheduled_sync_last_run_*` (timestamp, accounts, failures, duration) and `cal_calendar_provider_requests_total{operation,outcome}` (operation `calendars`, `sync`, `events`, `event`, `create`, `update`, `delete`, `respond`, `find`), replacing eml's mail provider series. The DB snapshot gauges count accounts and events instead of mailboxes and messages.

## 4. Frontend

Sync is triggered by `use-sync-on-open` and pull to refresh, as in eml; both invalidate `calendars` and event queries when anything synced. Calendar visibility is toggled from the account switcher ([views.md](views.md) §3) and the account detail page; toggling invalidates event queries.

## 5. Configuration

`SYNC_CRON` (default `*/5 * * * *`, or `off`), `SYNC_COOLDOWN` (`5s`), `SYNC_PAST_DAYS` (`90`), `SYNC_FUTURE_DAYS` (`365`). An invalid cron expression or a non-positive window fails startup.

## 6. Tests

Provider mapping (Google event to `EventData`: all-day dates, `dateTime` with and without `timeZone`, `needsAction` mapping, self attendee, organizer-only events, cancelled instances, conference picking, RRULE text), full versus incremental sync, `ErrSyncExpired` fallback, window roll deleting outside events, idempotent re-run, sync state saved last, calendar list insert keeping `visible`, range validation and live merge outside the window, and tenancy through handler fakes.

## 7. Risks

- Accounts subscribed to many busy calendars: the full window sync pages through `maxResults=2500`; the scheduler skips an account still syncing.
- Huge recurring series: `singleEvents=true` within a one-year window bounds the instance count.
