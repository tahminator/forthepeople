# eml — Feel and polish plan

eml catches up with cal's bar for speed and touch: no loader after the first open, actions that answer at once, and iOS-like gestures. This plan changes [reading.md](reading.md) §4 (list rows, trash confirmation, thread view and its toolbar) and [compose.md](compose.md) (the composer is a sheet, not a full-screen panel).

## 1. Instant open

- me, mailboxes and unread counts are kept in localStorage (`eml:boot`), and the mail cache (lists, threads, bodies) in IndexedDB. On open the app restores them before the first render (capped at 600ms) and refreshes in the background, so only the very first visit shows a skeleton. Clearing local data removes both. Each localStorage entry keeps its own fetch time, and a write keeps whichever copy is newer, so a stale tab can't overwrite fresher data.
- Removing a mailbox is optimistic: the mailbox, its threads in every cached list, its unread count and its cached threads leave the query cache (and so the offline caches) before the request returns, and come back with an error toast if it fails. Whenever the mailbox list loads, cached threads and counts of a mailbox that is no longer in it are purged too (`lib/queries/mailbox-data.ts`).
- Route errors show the family's error screen with **Try again** instead of the router's default page. A stale chunk after a deploy reloads once.

## 2. Moves answer at once

- Archive, Trash and Move to Inbox show their toast with **Undo** as soon as they are tapped; a failure replaces it with an error toast. Trash no longer asks for confirmation, from a swipe, a menu or the thread view.
- Undo returns a conversation to the folder it was moved from (the thread view knows the list it was opened from).

## 3. Inbox

- Rows: the mailbox color is a dot on the sender's avatar in All inboxes instead of a bar on the card's edge. Letter avatars use ten system hues spread by an FNV-1a hash of the address.
- The search placeholder is "Search mail" (the operators stay in the filter menu), and the Important, Unread and Starred chips are compact pills that scroll sideways.
- Multi-select: tap an avatar, or choose **Select** in a row's menu. While selecting, tapping a row toggles it and swipes are off; a floating glass bar shows the count with Cancel, Select all, Mark read or unread, Archive and Trash. Bulk moves show one toast with one Undo.

## 4. Thread view

- Opening a conversation zooms from where it was tapped and closing shrinks it back, like cal's events.
- Each message shows the sender's avatar, name, a short time ("9:07 AM", "Yesterday, 6:19 PM", "Dec 3, 2:10 PM", with the year only for other years) and "to Sam, Priya". Tapping that line shows From, To, Cc, Reply-To and the full date.
- The top right holds only Star. A floating glass bar at the bottom holds Archive, Trash, Mark unread, Reply, Reply all and Forward (for the newest message), replacing the buttons inside the last card.

## 5. Compose sheet

- The composer is a sheet that slides up over the current screen, with a grabber. Dragging the header down past 120px, or flicking it, closes it: a blank draft is deleted, any other draft is kept (the same as **Cancel** then **Keep**).

## 6. Keyboard

With no dialog open and focus outside a text field:

- Inbox: **J**/**K** move between rows, **Enter** opens, **E** archive, **#** trash, **X** select, **Esc** clear the selection, **C** compose, **/** search.
- Thread: **R** reply, **A** reply all, **F** forward, **E** archive, **#** trash, **S** star, **U** mark unread, **←**/**→** previous and next conversation ([thread-paging.md](thread-paging.md)), **Esc** back.

## 7. Fixes after launch (Dec 2026)

- Moves of one conversation run in order: a move waits for the previous move of that thread to finish, and the lists refresh only after the last one. Undo can no longer reach the server before the move it reverses. Moves from the thread view carry the cached summary, so Undo puts the row back.
- Archive, Trash and Spam lists offer **Move to Inbox** instead of Archive: the left swipe, the thread action bar and the selection bar.
- **Delete forever** replaces Trash in the Trash and Spam lists, in the thread view opened from them, in the menu and in the selection bar. It asks for confirmation because it can't be undone, then calls `DELETE /api/threads/{id}`. Gmail needs the full `https://mail.google.com/` scope for this; mailboxes connected before it get "Reconnect this mailbox to allow Delete forever" until they reconnect. IMAP marks the messages `\Deleted` and expunges them (UID EXPUNGE when the server has UIDPLUS).
- Touch: a long press no longer opens the menu. Swipes work like iOS Mail. Swiping a row right reveals blue **Read** (or **Unread**); a full swipe toggles it and the row springs back. Swiping left reveals gray **More**, red **Trash** (or **Delete** in Trash and Spam) and green **Archive** (or **Inbox** in Archive, Trash and Spam), flush, 74px each and growing with the drag. Past 60% of the row (and at least 15% of the row beyond the buttons), Archive fills the whole reveal and letting go archives; dragging further rubber-bands. More opens the same menu. Mouse right-click is unchanged.
- Swipe feel: the row follows the finger from where the swipe locks in (no jump), the list can't scroll while a row is being dragged, and a flick opens or closes a row by its speed as well as its distance, with the settle time matched to that speed. Touching anywhere else closes an open row without opening what was touched. A row that Archive, Trash or Inbox removes slides out and then collapses before the list closes the gap.
- Drafts shows the same header as the inbox (mailbox switcher, "Drafts" subtitle); picking a folder there goes back to the inbox.
- A draft opened from the list always refetches before the editor shows, unless it was saved in the last 10 seconds, so a stale cached copy can't overwrite newer text.
- Thread keyboard shortcuts are off while the compose sheet is open above the thread.
