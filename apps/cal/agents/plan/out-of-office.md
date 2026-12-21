# Out of office

Set out of office from cal the way Google Calendar does: a time range on your own primary calendar that shows you as away and, if you want, declines meetings that land on it with a message. Changes [new-event-sheet.md](new-event-sheet.md) §2 (the type switch and the fields it swaps), [events.md](events.md) §1 to §4 (drafts carry an event type and decline settings) and [views.md](views.md) (out of office chips and the event view row).

## 1. Google's model

| Topic           | What Google does                                                                                                                                                                                |
| --------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Type            | `eventType = outOfOffice`, set on insert and never changed after                                                                                                                                |
| Properties      | `outOfOfficeProperties { autoDeclineMode, declineMessage }`; `autoDeclineMode` is `declineNone`, `declineAllConflictingInvitations` or `declineOnlyNewConflictingInvitations`                  |
| Required fields | `transparency = opaque`, timed `start` and `end`: out of office cannot be an all-day (`date`) event                                                                                             |
| Where           | Only primary calendars, and only Google Workspace accounts; consumer Gmail and secondary calendars are refused                                                                                 |
| Guests          | None; Google declines the conflicting meetings itself                                                                                                                                           |

## 2. Behavior in cal

| Area         | Decision                                                                                                                                                                                                                       |
| ------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| Eligibility  | A calendar can hold out of office when it is primary, its access role is `owner` and its account has a `hostedDomain` (Workspace). The new event sheet shows the switch only when one such calendar exists                     |
| Sheet        | An **Event** / **Out of office** switch under the header. Out of office keeps the slot's times, moves to an eligible calendar (the current one if eligible), shows **Starts**, **Ends** and **Decline meetings** in the peek in place of the time summary and Guests (**All day** is in full), and in full shows the decline message instead of location, Meet and guests |
| Defaults     | Title "Out of office" when left empty, **Decline meetings: All meetings** (`declineAllConflictingInvitations`) and the message "Declined because I am out of office", as Google Calendar does                                   |
| All day      | cal writes an all-day out of office as timed, from local midnight of the first day to local midnight after the last day in the draft's time zone, and reads any out of office that starts and ends on local midnights back as all day |
| Editor       | Editing keeps the type; the editor shows the decline select and message and hides location, Meet and guests. Its title reads "Out of office"                                                                                    |
| All-day ends | The editor's **Ends** date is now the last day (inclusive) for every all-day event; the API still stores the exclusive end                                                                                                     |
| Save         | `Save` refuses out of office on any other calendar (`422`), clears guests, Meet and location, and sends `eventType`, `transparency` and `outOfOfficeProperties` on insert, and `outOfOfficeProperties` on patch                 |
| Display      | Chips get a plane icon and soft stripes; the event view shows an "Out of office" badge and a row with what is declined and the message, and hides guests and RSVP                                                              |

## 3. Data and API

- `events.out_of_office_decline_mode`, `events.out_of_office_decline_message` (sync fills them from `outOfOfficeProperties`); `event_drafts.event_type`, `event_drafts.out_of_office_decline_mode`, `event_drafts.out_of_office_decline_message` (`db/000016`, `db/000017`).
- `Event.outOfOffice { declineMode, declineMessage }` when `eventType = outOfOffice`.
- `POST /api/drafts { eventType? }`; drafts return `eventType`, `declineMode`, `declineMessage`; `PUT /api/drafts/{id}` takes `declineMode?`, `declineMessage?` (at most 1000 characters).
- Events stored before the migration have an empty decline mode; opening one in the editor reads the live event first so a save never resets it.

## 4. Not yet

- MCP `create_event` cannot make out of office yet.
- Working location and focus time are still read only.
