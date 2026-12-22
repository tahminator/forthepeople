# Next and previous conversation

From an open conversation, move to the next or previous one in the list it was opened from without going back to the inbox.

Changes: [feel.md](feel.md) §6 (thread keyboard shortcuts gain **←** and **→**) and [reading.md](reading.md) (the thread view gains paging).

## Behavior

| Area      | Decision                                                                                                                                                                                                                                                       |
| --------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Queue     | The list that opened the thread: inbox rows and their **Open** menu item pass the visible list's thread IDs in the router state, next to `backLabel` and `folder`. Moving keeps that state and replaces the history entry, so Back still returns to the list |
| Order     | Next is the row below (older), previous the row above. Only the pages already loaded count; at either end the gesture rubber-bands and the button is disabled. A thread opened another way (a link or a notification) has no queue and no paging            |
| Touch     | Swipe left for next and right for previous, anywhere on the conversation, including over the message frame, whose touches are forwarded to the pager. A swipe from the left edge (32px) is still swipe-back. The neighbour shows as a skeleton while dragging |
| Mouse     | ← and → buttons next to the star, shown only for a fine pointer (`pointer-coarse:hidden`). Trackpad horizontal swipes page too, through the shared pager's wheel support                                                                                        |
| Keyboard  | **←** previous, **→** next, alongside the existing thread shortcuts. J/K stay inbox-only, because the inbox's shortcuts also see keys while a thread is open over it                                                                                             |
| Layout    | Only the subject and messages slide; the thread action bar stays fixed                                                                                                                                                                                       |

## Shared code

`packages/ui`: `SwipePager` takes optional `onNext`/`onPrev` (missing means that end can't be paged) and provides `SwipeTouchContext`, a stable set of touch handlers that content such as an iframe can forward native touches to. The pager hook accepts any touch with `touches` and `target`, so native and React events both work.
