# cal — Views plan

> [navigation.md](navigation.md) replaces the tab bar, the switcher dialog, the large period title and the event view layout described here, and adds the 3 Day view.

How cal shows calendars: Schedule, Day, Week and Month views over one account or **All calendars**, the account switcher, the event view, and the event card that every surface (including the eml embed) uses. Depends on [sync.md](sync.md). This is eml's `reading.md` frontend with the Inbox replaced by calendar views; the look is eml's design language, and the event card is eml's calendar invite card.

## 1. Routes and tabs

| Path                  | Screen                                                                                   |
| --------------------- | ---------------------------------------------------------------------------------------- |
| `/`                   | **Schedule**: an agenda grouped by day, starting today                                   |
| `/day`                | **Day**: one day's hour grid                                                              |
| `/week`               | **Week**: seven day columns on the hour grid                                              |
| `/month`              | **Month**: a month grid with the selected day's events below                             |
| `/events/:eventId`    | Event view, a detail panel over the current view                                         |
| `/search`             | Search results ([search.md](search.md)), a detail panel                                  |
| `/compose/:draftId`, `/drafts` | The editor and drafts ([events.md](events.md))                                  |

- The tab bar is eml's glass pill with the sliding indicator and four tabs: **Schedule**, **Day**, **Week**, **Month** (lucide `list`, `calendar-days`, `calendar-range`, `calendar`).
- The focused date lives in the URL as `?date=YYYY-MM-DD` (absent means today) and the scope as `?account=<id>` (absent means **All calendars** with two or more accounts, otherwise the only one). Switching tabs keeps both. The last scope is remembered per user in `localStorage` through a `lib/hooks` store, as eml's mailbox scope.
- The toolbar pill keeps eml's layout: on the left a **Today** button (shown when the focused date is not in view), a desktop-only Refresh button, a Search button and the New event pencil; Settings on the right.
- Horizontal swipe on Day, Week and Month moves one period (eml's `use-horizontal-swipe`); the header has previous and next chevrons on desktop.

## 2. Time

- Dates and times are formatted with `Intl.DateTimeFormat` in the device's zone, through helpers in `src/lib/calendar-time.ts`. No date library.
- All-day events are dates, not instants: their `start` and `end` are UTC midnights and are formatted with `timeZone: "UTC"`, with the exclusive end turned into the last day, as eml's card does.
- A day is `[local midnight, next local midnight)`, built with `new Date(y, m, d)`, so days around DST changes are 23 or 25 hours long and the grid follows.
- An event belongs to every day it overlaps. Timed events crossing midnight show in both days' grids, clipped.
- The first day of the week comes from `Intl.Locale(...).getWeekInfo?.().firstDay` with Sunday as the fallback.
- Range queries ask for exactly the visible range: Day = the day, Week = seven days, Month = the six-week grid, Schedule = 14-day pages.

## 3. Scope and the account switcher

The `PageHeader` title of every view is a button showing the period ("December 2026", "Tue, Dec 15", "Dec 13 – 19") with the scope beneath it as a caption ("All calendars" or an account's display name with its color dot). Tapping it opens the switcher sheet (eml's mailbox switcher): **All calendars**, then each account with its color dot and address and, nested under it, its calendars with their Google color and a visibility switch, then **Drafts** with a count, then **Manage accounts** to Settings. A **Reconnect** banner under the header appears when an account needs sign-in, as in eml.

Calendar colors: each event uses its calendar's color. The event chip is a tinted surface (`color-mix(in oklab, <color> 16%, var(--card))`, 28% in dark mode) with a 3px solid bar in the color on the leading edge and text in `--foreground`, so saturated Google colors read as calm pastels. Declined events are drawn with the title struck through at 60% opacity; invitations awaiting an answer have a dashed outline in the color; cancelled events are not shown in views.

## 4. The event card

The event card is eml's calendar invite card moved to `src/components/event-card/` (`event-card.tsx`, `event-format.ts`, `event-guests.tsx`) and is the only way cal draws one event in full. It keeps eml's layout exactly: an accent strip, the date tile (month strip, day, weekday), a status pill, the title, the time range in the reader's zone, the repeat line, the **Join** button for the conference link, the location linking to a Maps search unless it is a URL, the guests block with response badges and the "5 guests" / "2 yes, 1 awaiting" summary collapsed to three, and the description preview with Google's boilerplate removed and HTML reduced to text with `DOMParser`.

What changes from eml:

- The accent strip, the date tile's month strip and the Join button use the event's calendar color instead of fixed Google blue (`--event-color`, with `#1a73e8` / `#8ab4f8` as the fallback when no color is known).
- The status pill comes from the stored event: **Cancelled** (`status = cancelled`), **Invitation** (`selfStatus = needs-action` and the user is not the organizer), **Going**, **Maybe**, **Declined** (the user's own answer), else **Event**. There is no "Updated" or "Reply" kind; those were email-only.
- A footer row shows the calendar (color dot, name, account address) and, on cal's own pages, **Open in Google Calendar** (`htmlLink`).
- An optional `actions` slot renders below the guests: the RSVP control (§5) in the event view and the embed.
- It takes the cal event DTO; `event-format.ts` keeps eml's `dateTile`, `eventWhen`, `safeHttpUrl`, `mapsHref`, `descriptionPreview`, `eventGuests`, `guestSummary`, `guestInitial` and their behavior.

`EventChip` (`src/components/event-chip.tsx`) is the compact form for grids and lists: color bar, title, time, a video icon when there is a conference link, and the invitation and declined styles from §3.

## 5. Event view

`/events/:eventId` opens as a detail panel with a back label from the view it came from. Body: the event card. Toolbar: **Edit** (pencil, when the calendar is writable and the user may modify the event) opens a draft of the event ([events.md](events.md)); **Delete** (trash) asks for confirmation, with **This event / All events** for recurring events and **Notify guests** when there are guests. When the user is a guest, the card's actions slot shows the RSVP segmented control **Going / Maybe / No**, optimistic, rolled back on failure with a toast. For a live-only event the route first calls `POST /api/events/open`.

## 6. Views

- **Schedule**: an infinite list of 14-day pages from the focused date forward (`useInfiniteQuery` over date ranges), with an **Earlier** button at the top that prepends 14-day pages. Sticky day headers ("Today", "Tomorrow", "Friday, December 18"); days without events are skipped, except Today which shows "Nothing scheduled". Rows are `ListSection` rows: the time column (start and end, or "All day"), the chip-colored bar, title, location or "Google Meet", and an **Invitation** badge. Tapping opens the event view.
- **Day**: an all-day strip on top, then a 24-hour grid (56px per hour at 100% text size, scaled by `--type-scale`) that opens scrolled to the current time, or 8 AM on other days. Overlapping timed events are laid out in columns: events are grouped into clusters of transitive overlap, each takes the first free column, and widths divide the cluster evenly. A red now-line with a dot marks the current time and moves with `use-now`. Tapping an empty slot starts a new event at that half hour.
- **Week**: the same grid with seven narrow columns, day headers with weekday and date (today highlighted with the accent fill), and multi-day all-day events spanning columns in the all-day strip.
- **Month**: a six-week grid. Each day shows up to three chips on wide screens and up to three dots on phones, plus "+N". Tapping a day selects it; the selected day's events list below the grid in Schedule row style. Days outside the month are muted.

Loading uses skeletons shaped like the view (new `ScheduleSkeleton`, `TimeGridSkeleton`, `MonthSkeleton` in `components/skeletons.tsx`), inside `LoadingRegion`. Errors use `ErrorState`. A user with no accounts sees **Add your first account**.

## 7. On-device cache

eml's `mail-cache.ts` becomes `src/lib/event-cache.ts`: IndexedDB `cal-event-cache`, namespaced by `userId`, persisting loaded `["get", "/api/events", ...]` (including infinite pages), `["get", "/api/events/{eventId}", ...]` and `["get", "/api/calendars", ...]` entries with per-kind LRU caps (60 ranges, 300 events, 1 calendar list), hydrated on authenticated mount and wiped on sign-out, deletion and 401, as eml did. Settings → Storage shows its size and clears it. The service worker still never caches API responses. Since the monorepo the IndexedDB code is the shared `createQueryCache` in `@forthepeople/platform/lib/query-cache`; `src/lib/event-cache.ts` only declares `eventCache` (same database name, store and record shape, so existing caches keep working) with `bootCacheKey` and `clearLocalData`, `use-app-sync.ts` calls `useQueryCache(eventCache, userId)`, and Storage uses the shared `OfflineCacheSection`.

## 8. Tests

There are no frontend tests yet (STYLEGUIDE.md). The layout and time helpers (`calendar-time.ts`, the overlap layout) are written as pure functions so they can be tested when frontend tests arrive.
