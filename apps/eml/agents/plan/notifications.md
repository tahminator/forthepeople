# eml — New mail notifications plan

Notify a device through Web Push when new mail arrives in an inbox, using fin's push stack unchanged: VAPID keys, `push_subscriptions`, `PushService`, the service worker's `push` and `notificationclick` handlers, and the permission and resync hooks. Depends on [reading.md](reading.md), because sync is what finds new mail.

This plan changes these sections of earlier plans:

- init.md §1.5: Settings gains a **Notifications** section (fin had its push switch on the Budgets page).
- reading.md §3: `SyncService` reports new inbox messages to `NotificationService` after saving the cursor.

## 1. Decisions

| Topic           | Decision                                                                                                                                                                         | Why                                                         |
| --------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------- |
| What notifies   | A message that is new to the `inbox` role, unread, received within the last hour, in a mailbox with notifications on. The first window sync of a mailbox never notifies          | No storm after adding a mailbox or after downtime           |
| Grouping        | One notification per thread, `tag` = thread id, so a busy thread updates in place. More than 5 new threads in one sync become one summary ("7 new messages in work@company.com") | Keeps the lock screen usable                                |
| Content         | Title: sender name; body: subject. A per-user **Show previews** switch (default on) replaces both with "New message" and the mailbox address                                    | Lock screens are visible to others                          |
| Per mailbox     | `mailboxes.notify boolean NOT NULL DEFAULT true`                                                                                                                                 | Mute a noisy mailbox without muting the device              |
| Badge           | `navigator.setAppBadge` with the total unread inbox count after each sync the app sees, and in the push payload                                                                  | Installed PWA icon shows unread like a native mail app      |
| Delivery        | fin's `PushService.SendToUser`, `ErrPushGone` cleanup and `eml_push_deliveries_total` unchanged                                                                                  | Already tested in production in fin                         |

Sync runs every 5 minutes by default, so notifications can lag by up to that. Real-time delivery through Gmail Pub/Sub and IMAP IDLE is a later plan.

## 2. Data

DB-only PR: `mailboxes.notify` and `users.push_previews boolean NOT NULL DEFAULT true`.

## 3. Frontend

Settings → **Notifications**: fin's push switch and **Send test notification** button (cooldown hook kept), **Show previews**, and a switch per mailbox. Tapping a notification opens `/threads/:threadId`.

## 4. Tests

Selection rules (first sync, old mail, read mail, muted mailbox), grouping and summary threshold, preview off payload, and that payloads never include body text.
