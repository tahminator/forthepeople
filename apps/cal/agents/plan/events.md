# cal — Events plan

Create, edit and delete events in any writable calendar, invite guests and optional guests, hide the guest list, add Google Meet, repeat, answer invitations, and keep drafts of events that are not saved yet. Depends on [accounts.md](accounts.md) and [sync.md](sync.md). This is eml's `compose.md` reshaped: the composer became the event editor, mail drafts became event drafts, To/Cc/Bcc became guests, optional guests and a hidden guest list, and the From picker became the calendar picker.

## 1. Decisions

| Topic               | Decision                                                                                                                                                                                                                         | Why                                                                                                   |
| ------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------- |
| Drafts first        | Every open of the editor creates or resumes an `event_drafts` row, as eml's composer did. **Save** writes the event to Google, upserts the answer, and deletes the draft. Closing never loses input                            | Same safety as eml; Google Calendar has no drafts, so they live only in cal                           |
| Autosave            | 1.5 seconds after the last change and when the editor closes; each save sends the `version` it started from; a stale version answers `409` and the editor offers to keep this copy or load the newer one                       | eml's draft conflict handling, unchanged                                                              |
| Guests              | One guest list of `{ name?, email, optional }`. The editor shows **Guests** and, behind an **Optional guests** toggle (eml's Cc/Bcc toggle), a second chip field for optional guests. Addresses validated with `net/mail.ParseAddress`; at most 100 guests | Google's model is one attendee list with an `optional` flag                                           |
| Hidden guest list   | **Hide guest list** switch sets `guestsCanSeeOtherGuests = false`, so guests see only the organizer and themselves                                                                                                              | The calendar equivalent of Bcc                                                                        |
| Calendar picker     | Lists writable calendars (`owner`, `writer`) of active accounts with color dots, grouped by account. New events default to the scope's account's primary calendar, or the default account's primary calendar in **All calendars** | eml's From picker                                                                                     |
| Times               | Start and end with date and time pickers, an **All day** switch, and a time zone that defaults to the device's zone (`Intl.DateTimeFormat().resolvedOptions().timeZone`). Changing start moves end by the same duration. End must be after start | Predictable editing on a phone                                                                        |
| Repeat              | **Does not repeat**, **Daily**, **Weekdays**, **Weekly on <weekday>**, **Monthly on day <n>**, **Yearly on <date>**, stored as an `RRULE:` line in `recurrence_rule`. An event whose rule is none of these shows **Custom** and keeps its rule unchanged | Covers almost every event without a rule builder                                                      |
| Google Meet         | **Add Google Meet** switch; on save, `conferenceData.createRequest` with `hangoutsMeet` and `conferenceDataVersion=1`                                                                                                          | One tap to a meeting link                                                                             |
| Notify guests       | **Send updates to guests** switch (default on), passed as `sendUpdates=all` or `none` on create, update and delete                                                                                                               | Mirrors Google Calendar's prompt without a dialog                                                     |
| Editing             | Editing an event creates a draft prefilled from the stored event (`mode = edit`, `event_id`). For a recurring instance the editor asks **This event** or **All events** first (`scope`); `series` updates the master (`recurringEventId`). Attendee response statuses are preserved by email when the guest list is written back | Matches Google's choices without the "following events" split                                        |
| Delete              | `DELETE /api/events/{eventId}?scope=&notify=`; deleting a series deletes the master                                                                                                                                             | Same choices                                                                                          |
| RSVP                | `POST /api/events/{eventId}/rsvp { status }` patches only the self attendee's `responseStatus`; `sendUpdates=all` so the organizer hears it                                                                                     | What Google Calendar does                                                                             |
| Rate limit          | `RateLimitScope` `event_write`: 200 creates, updates, deletes and RSVPs per hour per user                                                                                                                                       | Bounds runaway clients and MCP                                                                        |
| Logging             | Never log titles, descriptions, locations or guest addresses                                                                                                                                                                    | Same rule as eml for mail content                                                                     |

## 2. Data

`event_drafts` (`db/000009_create_event_drafts.up.sql`): `calendar_id` and `event_id` are nullable with `ON DELETE SET NULL`, so a draft survives its event or calendar disappearing and asks for a new calendar on save. `attendees` holds the guests as `[{ "name", "email", "optional" }]`. Domain types: `EventDraft`, `EventFields`, `Guest`, `EventDraftMode`, `EditScope` in `internal/domain/event.go`.

## 3. Backend

`DraftService` (eml's, reshaped):

- `Create(user, input)`: `input` is either `{ calendarId?, start?, end?, allDay?, timeZone }` for a new event (defaults: the default calendar from §1, the next half hour, one hour long), or `{ eventId, scope }` to edit (prefilled from the stored event; `series` takes the master's start, end and rule through `Provider.Event`).
- `Update(user, id, fields, version)`: `WHERE id AND user_id AND version`; stale is `409`; validation errors are `422` with the field.
- `Delete(user, id)` and `List(user, cursor)` (cursor on `updated_at, id`, page size 50).
- `Save(user, id)`: validates (a writable calendar of an active account, end after start, guests valid and at most 100, a known time zone), calls `Provider.CreateEvent` or `UpdateEvent` with `calendar.EventWrite`, upserts the returned event, deletes the draft, syncs the account in the background, and returns the event.

`EventService` write side: `Delete(user, id, scope, notify)`, `Respond(user, id, status)`; both refuse with `ErrNotAllowed` on read-only calendars, update the stored row from the provider's answer (or delete it), and sync in the background.

`ContactService.Suggest(user, query)`: eml's contact suggestions, from the user's stored attendees and organizers (tokenized name and email matching, exact and prefix first) merged with `calendar.ContactFinder` results from each active account, up to 15.

| Method and path                      | Purpose                                                                     |
| ------------------------------------ | --------------------------------------------------------------------------- |
| `GET /api/drafts?cursor=`            | Drafts, newest first: `{ items, nextCursor }`                              |
| `POST /api/drafts`                   | New draft, or a draft of an existing event                                  |
| `GET /api/drafts/{draftId}`          | One draft                                                                   |
| `PUT /api/drafts/{draftId}`          | Autosave with `version`                                                     |
| `DELETE /api/drafts/{draftId}`       | Discard                                                                     |
| `POST /api/drafts/{draftId}/save`    | Write to Google; returns the event                                          |
| `DELETE /api/events/{eventId}?scope=instance\|series&notify=` | Delete                                     |
| `POST /api/events/{eventId}/rsvp`    | `{ status: accepted \| tentative \| declined }`; returns the event          |
| `GET /api/contacts?q=`               | Guest suggestions                                                           |

The draft DTO: `{ id, mode, scope, eventId?, calendarId?, summary, description, location, start, end, allDay, timeZone, recurrenceRule, guests: [{ name, email, optional }], guestsCanSeeOtherGuests, addConference, sendUpdates, version, updatedAt }`.

Metrics: `cal_event_writes_total{operation,outcome}` (`create`, `update`, `delete`, `respond`).

## 4. Frontend

- The editor is a full-screen detail panel at `/compose/:draftId`, opened from the toolbar pencil (`/compose/new` creates a draft and replaces itself), a tap on an empty grid slot (with that start), the event view's Edit, and Drafts.
- Fields from the top: **Title** (large), **All day**, **Starts**, **Ends** (native `date` and `time` inputs styled as eml's text fields), **Time zone** (shown when it differs from the device's, editable through a `select-field` of `Intl.supportedValuesOf("timeZone")`), **Repeat**, **Calendar** (picker with color dots), **Guests** with the **Optional guests** toggle, **Hide guest list**, **Add Google Meet**, **Location**, **Description** (plain `textarea`), **Send updates to guests** (shown when there are guests).
- Guest fields are eml's recipient chip input renamed `guest-field.tsx`: valid typed addresses become chips on comma, space or Enter, invalid ones turn red, suggestions come from `/api/contacts`. A chip in one field can be moved to the other from its menu.
- The header has **Cancel** (asks to keep or delete the draft when it has content), the save state ("Saved", "Saving…", "Not saved, retrying") and **Save** (disabled until the draft has a title or a guest and valid times; spinner while saving). Saving closes the editor and opens the saved event.
- **Drafts** (`/drafts`, reached from the switcher sheet): Schedule-style rows with the draft's time, title and "Draft" badge; tapping opens the editor.
- Skeletons: `FormCardSkeleton` for a loading draft. Errors use `FormError`.

## 5. Tests

Draft defaults (next half hour, default calendar), version conflicts, validation (end before start, too many guests, read-only calendar, unknown zone), save create versus update versus series update, response statuses preserved on guest edits, `guestsCanSeeOtherGuests` and optional flags reaching the provider, Meet create request, `sendUpdates` mapping, RSVP on a read-only calendar, rate limit, contact ranking.

## 6. Risks

- Editing a series from an instance replaces the master's rule and times; the editor states "Changes apply to all events in the series".
- Guests on other providers receive Google's invitation email; cal does not send mail itself.
