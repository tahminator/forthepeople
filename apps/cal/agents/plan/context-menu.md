# Event context menu

Right-clicking an event with a mouse opens the same context menu eml uses for emails (`ContextMenu` from `packages/ui`, opened with `ContextMenuTrigger mouseOnly` so touch long-press stays free for dragging events). It is on every event chip that opens an event (Day, 3 Day and Week, timed and all-day, and Search) and on Schedule rows.

Changes [views.md](views.md) (event chips and Schedule rows) and [identity.md](identity.md) (grid chips).

## Items

- Open: the same as a click.
- Edit: on writable, not cancelled events. Recurring events show a submenu, This event and All events; both open the editor like the event view does.
- Join call: when the event has a conference link. On the iOS Home Screen app it opens in Safari.
- Going, Maybe, Not going: when you are a guest and not the organizer. The current answer carries a check. Picking it again does nothing.
- Copy details: title, when, location and call link, one per line.
- Copy link: the cal link to the event, or Google's link for an event outside the stored window.
- Delete: on writable events. Opens the event view's delete dialog (scope for recurring events, Notify guests when it has guests).

Edit, RSVP and Delete are hidden for live-only events (no stored id) and for events still being created.
