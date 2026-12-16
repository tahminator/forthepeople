# New event sheet

The quick create sheet is the only way to start a new event. The full-page new event screen (`/compose/new`) is removed. This plan changes [navigation.md](navigation.md) §3 (the new event button) and §4 (quick create), [identity.md](identity.md) §8 and §9 (the quick create grabber and snaps) and [events.md](events.md) §4 (where the editor opens from).

## 1. Opening the sheet

- The toolbar **New event** pencil and the **C** shortcut open the sheet on every view, starting at the next hour today or at 9 AM on another focused day.
- Tapping an empty half hour on the time grid opens it with that start, as before. With the sheet open, tapping another slot moves the draft there and keeps what was typed.
- The sheet lives above the views, so it stays open while switching views or swiping between periods. Opening an event, Search, Settings or Drafts hides it, and it comes back with its contents when they close.
- `/compose/new` redirects to `/`.

## 2. Peek and full

- **Peek** shares the screen with the calendar: grabber, **Discard** (X), **Save**, the title, the day and time, and **Guests**. The grid stays live behind it, so the draft block can be dragged and guests' free/busy shows.
- **Full** fills the screen and shows the rest of the fields in place, below the peek ones: **All day**, **Starts**, **Ends**, **Time zone**, **Repeat**, **Calendar** (defaulting to the default account's primary calendar), **Location**, **Google Meet**, **Optional** guests, **Guests can see guest list** and **Send updates to guests** (with guests), and **Notes**.
- Swipe up anywhere on the peek area (not on a field) or tap the grabber or the day and time row to go full. Swipe down from full to return to peek, and down from peek to dismiss. Flicks snap in their direction.
- Changing the times in full moves the draft block on the grid; dragging the block updates the fields. An all-day draft shows no block on the grid.

## 3. Saving

- The sheet keeps its fields locally; nothing is stored until **Save**. **Save** creates a draft with every field, saves it, and shows a placeholder on the grid at once, rolling back with a toast and reopening the sheet if the server rejects it. **Discard** drops it.
- The full-page editor at `/compose/:draftId` stays for editing an existing event (the event view's **Edit**) and for drafts opened from **Drafts**.
