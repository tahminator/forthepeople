# cal — Navigation and layout plan

> [identity.md](identity.md) replaces §1, §2, the **+** button in §3 and the close button in §5.

cal's calendar screens follow Google Calendar's mobile layout, drawn in Apple's design language (Liquid Glass controls, the iOS palette and type scale, grouped rows, tinted event chips). This plan changes [views.md](views.md) §1 (routes and tabs), §3 (scope and the account switcher), §5 (event view) and §6 (views), and [events.md](events.md) where it describes starting a new event from the grid.

## 1. Toolbar

- Left: a **Menu** button (glass circle) that opens the navigation drawer, then the focused month as the title ("December", with the year when it is not the current one) and a chevron. Tapping the title toggles a month picker under the toolbar; picking a day sets `?date=` and closes it.
- Right: a single glass pill with a desktop-only **Refresh** button, **Search**, **Today** (a calendar icon showing today's date; it clears `?date=`), a dim vertical divider, and **Settings** (cog icon).
- On pointer-fine devices, previous and next chevrons sit before the pill on Day, 3 Day, Week and Month.

## 2. Navigation drawer

A frosted left sheet replaces the tab bar and the switcher dialog:

- The cal logo and title, then the views: **Schedule**, **Day**, **3 Day**, **Week**, **Month** (lucide `rows-3`, `square`, `columns-3`, `columns-4`, `grid-3x3`). The current view is an inset rounded pill tinted with the accent color. Links keep `?date=` and `?account=`.
- **All calendars** (with two or more accounts), then each account: its initial in the account color and its address (tapping it scopes the views to that account, with a check), and its calendars with circular checkboxes in the calendar's color that toggle visibility. Three calendars show; **Show more** reveals the rest.
- **Drafts**, **Add account** (below the account limit) and **Settings**.

## 3. Views

- `/three-day` is a new **3 Day** view: the focused day and the next two on the hour grid; swiping moves three days.
- Day, 3 Day, Week and Month swipe horizontally with fluid finger-tracking transitions, updating the visible grid immediately and populating newly loaded events as they arrive.
- Day, 3 Day and Week are full-width. Day headers (weekday and date, today in a filled accent circle) and the all-day row stick under the toolbar with a translucent backdrop; the page scrolls, and opens centered on the current time when today is in view, otherwise 8 AM. Hour labels sit beside the hour lines. Tapping a day header opens that day in the Day view.
- Event chips in the grid wrap their titles. The time range is shown only in views of three days or fewer, and only for unshared columns of at least 45 minutes.
- A **+** button (circular accent-filled button, bottom right) on every view starts a new event at the next hour today, or at 9 AM on another focused day.

## 4. Quick create

Tapping an empty half hour on the grid places a one-hour outlined block there with drag handles on its top and bottom corners. Pressing on an empty spot and dragging draws the block in one motion, from the 15-minute step under the pointer to wherever it is let go (with a mouse the drag starts once the pointer moves; on touch, after a short hold, so a plain swipe still scrolls). Dragging a handle moves the start or end in 15-minute steps; dragging the block moves it in 15-minute steps and across days to any column in view. A frosted sheet slides up from the bottom with **Discard** (X), **Save**, a title field, and grouped rows for the day/time and **Add guests**. **Save** creates a draft, sets its title and saves it ([events.md](events.md)). Swiping up or tapping the grabber or the time expands the sheet to show every field in place ([new-event-sheet.md](new-event-sheet.md)).

## 5. Event view

The event view opens with a close button (X) on the left and a glass pill with **Edit** and a **More** menu holding **Delete** on the right. The body uses `EventDetails` (`src/components/event-card/event-details.tsx`), a borderless layout with the same data as the event card: a square in the calendar color beside the title, the time, the repeat line and the status; then rows with leading icons for Join, location, guests, the RSVP control, the full description, the calendar and account, and **Open in Google Calendar**. The event card is still used for search results and the eml embed.
