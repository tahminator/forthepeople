# Tasks

Google Tasks in cal: a Tasks tab, tasks on their day in every calendar view, and tasks in the new event sheet. Changes [accounts.md](accounts.md) §1 (one more optional scope), [views.md](views.md) (a sixth tab, and tasks in the all-day strip, month and schedule) and [new-event-sheet.md](new-event-sheet.md) §2 (the type switch gains **Task**).

## 1. Decisions

| Topic      | Decision                                                                                                                                                                                       |
| ---------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Source | Google Tasks owns everything except the time of day. `GET /api/tasks` reads it live, and cal stores only times, in `task_times`. The client keeps the last answer in its IndexedDB event cache, so views open at once |
| Times | The Tasks API returns a due date and drops any time, so cal keeps the time itself: minutes after midnight for one task in one account (`db/000018`), as wall-clock time with no zone. A time needs a date, follows the task when its date changes in Google, and goes away with the date or the task. It never reaches Google's apps, and a question mark next to the time field says so |
| Scope      | `https://www.googleapis.com/auth/tasks`, optional. An account without it keeps working and shows **Allow tasks** on the Tasks tab, which reconnects that account                              |
| Range      | Every open task, plus those completed in the last 30 days                                                                                                                                      |
| Addresses  | Lists and tasks have no cal UUID because cal does not store them. API paths use the account's UUID with Google's list and task IDs, and ownership is checked on the account                    |

## 2. API

| Route                                                            | Notes                                                                                                                        |
| ---------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------- |
| `GET /api/tasks`                                                 | `accounts` with `access` (`granted`, `needs_consent`, `unavailable`), `lists` and `items`. `503` only when every account fails |
| `POST /api/accounts/{accountId}/task-lists/{listId}/tasks`       | `title`, `notes?`, `due?` as `YYYY-MM-DD`, `time?` as `HH:MM`. If the time cannot be saved, the new task is deleted again                                                                                    |
| `PATCH /api/accounts/{accountId}/task-lists/{listId}/tasks/{id}` | Any of `title`, `notes`, `due`, `time`, `completed`. An empty `due` clears the date and time, an empty `time` only the time                                                  |
| `DELETE /api/accounts/{accountId}/task-lists/{listId}/tasks/{id}` | A task that is already gone counts as deleted                                                                                |

Swapping has no endpoint of its own: the client creates one item and deletes the other, so a failed delete leaves both and says so. It is not offered for repeating events, events with guests, out of office, or tasks with subtasks, because deleting those would lose or cancel more than the one item.

Writes share the event write rate limit. A missing scope is `ErrTasksConsent` and never marks the account `needs_reauth`.

## 3. Screens

| Area            | Behavior                                                                                                                                                       |
| --------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Tasks tab       | An inline add row, then Overdue, Today, Tomorrow, Upcoming, No date and a collapsed Completed group, following the account scope of the calendar views          |
| Completing      | Optimistic, with an **Undo** toast                                                                                                                             |
| Task            | Title, date, notes, its list, a link to Google Tasks, and delete                                                                                               |
| Day to week     | Tasks with a time are 30-minute blocks in the hour grid. The rest are chips in the all-day strip, at most three a day, then a count                                                                                                  |
| Month, Schedule | Ring dots and chips in the month, rows in the lists: tasks with a time in order with the events, the rest after them                                                                                     |
| New event sheet | **Event**, **Task** and, where allowed, **Out of office**. Task shows Date, Time and List. A time picked on the grid or in the event fields carries over when switching type; the compose button alone sets none. The compose button on the Tasks tab opens it on Task                      |
| Swapping        | Editing an event, or opening a task, shows an **Event** / **Task** switch. Picking the other type opens the new event sheet with the title, notes, day and time filled in; **Save** creates the new item and then deletes the old one, and **Discard** leaves the old one alone |
| Calendars sheet | **Tasks** shows or hides tasks in the calendar views on this device                                                                                            |

## 4. Setup

Enable the Google Tasks API in the Google Cloud project and add the `tasks` scope to the consent screen. Accounts connected before this reconnect once from the Tasks tab.

## 5. Not yet

- Dragging a task on the grid, and a length other than 30 minutes.
- Times on repeating tasks: Google gives each repeat a new ID, so the next one starts without a time.
- MCP tools for tasks.
- Moving a task to another list, reordering, subtasks as a tree, and task notifications.
