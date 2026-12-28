# cal — Identity and layout plan

cal returns to the shell it shares with fin and eml and keeps the calendar interactions added since. This plan makes Week the default view, replaces [navigation.md](navigation.md) §1 (toolbar), §2 (navigation drawer), the **+** button in §3, and the close button in §5, and restores [views.md](views.md) §1 (tab bar) and §3 (large title and switcher) in the form below.

## 1. Shell

- **Toolbar**: eml's layout. One glass pill on the right with a desktop-only **Refresh**, **Today** (a calendar icon showing today's date; it clears `?date=`), **Search**, **New event** (pencil; disabled without a writable calendar), a dim divider and **Settings**. There is no menu button and no title in the toolbar. Since the monorepo the pill is the shared `ShellToolbar`, with eml's and fin's 44px `icon-lg` buttons, 20px icons and a 20px-tall divider (the date inside the **Today** icon was resized to fit).
- **Tab bar**: fin's floating glass pill with the sliding indicator, one icon-only tab per view: **Schedule** (`list`), **Day** (`calendar-1`), **3 Day** (`columns-3`), **Week** (`columns-4`), **Month** (`calendar-days`). Tabs keep `?date=` and `?account=`. It is hidden while a detail panel is open.
- **Header**: every view starts with a large title for the period (Schedule and Month: "December", Day: "Wed, Dec 16", 3 Day and Week: "Dec 13 – 19", with the year when it is not the current one) and a chevron. Tapping it opens the month picker inline as a card under the header. Beneath it, the scope as a subheadline ("All calendars", or the account's name with its color dot) opens the **Calendars** sheet. Pointer-fine devices get previous and next chevrons beside the title on every view but Schedule. The header stays still while the grid swipes.
- **Calendars sheet**: eml's bottom switcher sheet with grouped `ListSection` cards: **All calendars** (with two or more accounts), then one card per account (its initial in the account color, name and address, a check when it is the scope) holding its calendars with circular checkboxes in the calendar color (four shown, then **Show N more**), then **Drafts**, **Add account** (below the limit) and **Manage accounts**.
- The navigation drawer and the floating **+** button are removed.

## 2. Default view

**Week** is the default view at `/`; **Schedule** moves to `/schedule`. `/week` redirects to `/` and keeps its query, so old links still work. This changes the routes table in [views.md](views.md) §1.

## 3. Identity

- **Up next**: on Schedule, when no `?date=` is set, a card above the list shows the event happening now or the next timed event in the coming 36 hours, skipping declined and cancelled events. The card is tinted with the calendar color and shows "Happening now" or "Up next", the title, a relative time ("Now · 12 min left", "In 25 min", "In 4 hr 45 min", "Tomorrow", or the weekday) with the time range, the location with when to leave, and **Join** for a conference link or **Directions** for a place ([travel.md](travel.md) §4). Tapping it opens the event. It updates with `use-now`.
- Events without a known color fall back to the system accent (`--primary`) instead of Google blue.
- The event view keeps `EventDetails` but draws it as a grouped card with a strip in the calendar color, under the family's back button with the view's name, instead of a close button.

## 4. Keyboard

On a view, with no dialog open and focus outside a text field: **T** today, **←**/**→** or **K**/**J** previous and next period (not on Schedule), **S**, **D**, **X**, **W**, **M** switch views, **C** new event, **/** search. Buttons carry the matching `aria-keyshortcuts`.

## 5. Grid chips

In narrow columns (Week, or three or more overlapping events) chips drop the video icon, use tighter padding and wrap their titles instead of truncating to a letter. Chips shorter than 45 minutes have no vertical padding so the title stays visible.

## 6. Motion and loading

- The focused date is one store shared by every view and kept in sessionStorage, so moving dates in one view carries over to the others. It is no longer in the URL.
- Views render from the query cache with no skeleton and no layout change while events load. After 350ms on a range, the previous and next ranges are prefetched, and the swipe neighbors render their real events.
- The toolbar, all-day strip and tab bar are always mounted, so nothing pops in on swipe or when returning from an event. Opening an event zooms from where it was tapped and closing shrinks it back; there is no slide-in for events, the editor or quick create.

## 7. Drag to reschedule

- On Day, 3 Day and Week, a timed event on a writable calendar can be dragged (long press on touch, drag with a mouse) in 15-minute steps and across days. A time label follows the chip.
- On release the event moves at once and a dialog asks to confirm. When the event has guests, the dialog has an "Email guests about the change" switch, on by default. Recurring events move only that occurrence. Cancel puts it back.
- Confirming creates an edit draft for the instance, sets the new times and saves it. On failure the event moves back, the draft is deleted and a toast explains why.

## 8. Event editor and quick create

- New and edit event use grouped cards: title, location and Meet; all day, separate date and time fields, time zone and repeat; guests; notes; and a Discard row.
- The quick create grabber is real: drag it up or tap it to expand the sheet with every field, drag it down to dismiss ([new-event-sheet.md](new-event-sheet.md)).
- Search results are grouped by day. Route errors show a recoverable error screen, and a stale chunk after a deploy reloads once.

## 9. Instant open, optimistic edits and guest availability

- me, accounts and calendars are kept in localStorage and events in the existing IndexedDB cache. On open the app restores them before the first render (capped at 600ms) and refreshes in the background, so only the very first visit shows a loader. Each localStorage entry keeps its own fetch time, and a write keeps whichever copy is newer, so a stale tab can't overwrite fresher data or make old data look fresh. A view with no exact cached range is filled from any cached range that overlaps it.
- Moves, edits saved from the editor and quick creates update the cached lists right away and roll back with a toast if the server rejects them.
- Pull to refresh moves the page with the finger and reveals the indicator in the gap at half speed.
- The quick create sheet snaps between a peek and full height with a continuous drag and flick; dragging down from the peek dismisses it. It has a Guests field. As guests are added, `GET /api/freebusy` (Google free/busy through each connected account) returns their busy times for the visible range, drawn as striped blocks behind events with the guest's name.
