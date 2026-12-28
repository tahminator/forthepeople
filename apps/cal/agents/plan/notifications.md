# cal — Notifications plan

Notify a device through Web Push when a new invitation arrives and shortly before an event starts, on eml's push stack unchanged: VAPID keys, `push_subscriptions`, `PushService`, the service worker's `push` and `notificationclick` handlers, and the permission and resync hooks. Depends on [sync.md](sync.md). eml's new-mail notifications become new-invitation notifications; reminders are new.

## 1. Decisions

| Topic            | Decision                                                                                                                                                                                                          | Why                                                         |
| ---------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------- |
| Invitations      | An event new to cal (`events.created_at > accounts.notified_through`) where the user's answer is `needs-action`, the user is not the organizer, the event is not cancelled and ends in the future, in an account with notifications on. The first sync of an account never notifies | No storm after adding an account                            |
| Grouping         | One notification per series or event (`tag` = `invite-<recurring_event_id or event id>`); more than 5 new invitations in one sync become one summary ("7 new invitations in work@company.com")                    | A recurring invite is one invite                            |
| Reminders        | Every event starting within the user's reminder lead (`users.reminder_minutes`, default 10, NULL is off; allowed 0, 5, 10, 15, 30, 60) that is timed (not all-day), not cancelled, not declined, in a visible calendar of an account with notifications on, and not reminded yet (`events.reminded_at IS NULL`) | The notification a calendar is for                          |
| Reminder sweep   | `ReminderScheduler` on `REMINDER_CRON` (default `* * * * *`, or `off`) claims due events with one `UPDATE … SET reminded_at = now() … RETURNING`, so a reminder is sent at most once even with several replicas. Events whose start already passed by more than 5 minutes are claimed without notifying | At-most-once, no stale reminders after downtime             |
| Rescheduling     | Sync clears `reminded_at` when an event's start changes                                                                                                                                                          | A moved meeting reminds again                               |
| Content          | Invitation: title = event title, body = time range and organizer ("Fri, Dec 18, 10:00 – 11:00 · Ada Lovelace"). Reminder: title = "In 10 min: <title>" (or "Now: <title>" at 0), body = time and location. With **Show previews** off, titles become "New invitation" / "Upcoming event" and bodies the account address | Lock screens are visible to others                          |
| Per account      | `accounts.notify` mutes both kinds for that account                                                                                                                                                              | Same as eml's per-mailbox switch                            |
| Badge            | The count of upcoming invitations awaiting an answer, sent in every payload and set with `navigator.setAppBadge` after each sync the app sees                                                                    | The installed icon shows pending invitations                |
| Delivery         | eml's `PushService.SendToUser`, `ErrPushGone` cleanup and `cal_push_deliveries_total`                                                                                                                           | Already proven                                              |

## 2. Data

No new tables: `accounts.notify`, `accounts.notified_through`, `users.push_previews`, `users.reminder_minutes` and `events.reminded_at` are in the bootstrap migrations ([init.md](init.md) §7).

`NotificationService` implements `service.CalendarSyncListener` (`AccountSynced(ctx, userID, accountID)`), called by `SyncService` after a successful sync. The claim works like eml's: lock the account row, set the baseline on first sync, otherwise select candidate events past the watermark and move the watermark to the newest `created_at` of the account's events.

## 3. API

| Method and path                            | Body                                          | Response                                                                                       |
| ------------------------------------------ | --------------------------------------------- | ---------------------------------------------------------------------------------------------- |
| `GET /api/notifications/settings`          |                                               | `{ showPreviews, reminderMinutes, accounts: [{ accountId, notify }] }`; `reminderMinutes` is `null` when off |
| `PATCH /api/notifications/settings`        | `{ showPreviews?, reminderMinutes? }` (send `-1` to turn reminders off) | Same shape                                                                         |
| `PUT /api/notifications/accounts/{accountId}` | `{ notify }`                               | `204`; `404` when the account is not the user's                                               |

Push payload: `{ title, body, tag, url, badge? }`. Invitations open `/events/<eventId>`; the summary opens `/schedule?account=<accountId>`, where unanswered invitations are labelled; reminders use `tag` `reminder-<eventId>` and open the event. Payloads never carry descriptions. A tap opens the payload's `url` in the app that is already running, or in a new window. The worker both messages the open window and keeps the link in Cache Storage for a minute, because iOS drops messages to a suspended home screen app and can refuse to focus it; `followNotificationLinks(router)` (`@forthepeople/platform/lib/pwa/follow-notification-links`) opens it once when the app shows again.

## 4. Frontend

Settings → **Notifications**: eml's push switch and **Send test notification**, **Show previews**, **Reminders** (`select-field`: Off, At start, 5, 10, 15, 30, 60 minutes before), and a switch per account. eml's push-service error explanations (Brave, Helium) are kept. The **Leave alerts** section is in [travel.md](travel.md) §4.

## 5. Tests

Invitation selection (first sync, organizer is self, already answered, cancelled, past, muted account), grouping by series and the summary threshold, previews off, the reminder claim window (due, too early, too late, all-day, declined, hidden calendar, muted, reminders off), `reminded_at` reset on reschedule, and payloads never including descriptions.
