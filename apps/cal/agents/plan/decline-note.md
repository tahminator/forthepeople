# Decline note

Answering an invitation with **No** can carry a short note for the organizer, as Google Calendar's own "Add note" does. Changes [events.md](events.md) (RSVP row and `POST /api/events/{eventId}/rsvp`), [embed.md](embed.md) (RSVP row and `POST /api/embed/event/rsvp`) and [mcp.md](mcp.md) (`respond_to_event`).

## Behavior

| Area           | Decision                                                                                                                                                       |
| -------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| API            | Both RSVP endpoints take `{ status, comment? }`; `comment` is at most 1000 characters                                                                          |
| Provider       | `Respond` sets the self attendee's `comment` (trimmed) next to `responseStatus` in the same patch, `sendUpdates=all`. An empty comment clears an earlier note |
| Stored events  | Each attendee keeps its `comment`, so guest notes show without a live read; no migration, attendees are already JSON                                         |
| Control        | Tapping **No** opens an inline note field under the Going / Maybe / No control with **Cancel** and **Decline**; nothing is sent until **Decline**              |
| Editing        | When already declined, a note row under the control shows the note with **Edit** (or **Add a note**); it, or tapping **No** again, opens the field prefilled with **Update**                                             |
| Going or Maybe | Sends no note, which clears a decline note                                                                                                                     |
| Guests         | A guest's note shows under their row in the guest list                                                                                                         |
| Embed          | The eml frame uses the same control, inline, so the frame only grows                                                                                          |
| MCP            | `respond_to_event` takes an optional `comment`                                                                                                                 |
