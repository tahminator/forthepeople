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

DB-only PR: `mailboxes.notify boolean NOT NULL DEFAULT true`, `mailboxes.notified_through timestamptz` (nullable) and `users.push_previews boolean NOT NULL DEFAULT true`.

`notified_through` is the watermark of the newest `messages.created_at` of the mailbox that has been considered for a notification. `NotificationService` implements `service.MailSyncListener` (`MailboxSynced(ctx, userID, mailboxID)`), which `SyncService` calls after a successful sync; `NoopMailSyncListener` stands in until then. Nothing happens when push is not configured. One repository transaction claims the candidates:

1. Lock the mailbox row (`FOR UPDATE`).
2. When `notified_through` is NULL, set it to the newest `created_at` of the mailbox's messages (or `now()` when it has none) and notify nothing: the first sync of a mailbox never notifies.
3. Otherwise select the messages in the `inbox`-role folder with `created_at > notified_through`, then move the watermark to the newest `created_at` of all the mailbox's messages past the old watermark, inbox or not, so other folders never re-trigger.

The service then drops read messages, messages received more than an hour ago and muted mailboxes, groups by thread (newest message per thread), and sends through `PushService.SendToUser`. The badge is the user's count of distinct inbox threads with an unread message, queried separately and sent on every notification (omitted if that query fails).

## 2.1 API

All under `/api` with cookie auth.

| Method and path                           | Body                      | Response                                                                       |
| ----------------------------------------- | ------------------------- | ------------------------------------------------------------------------------ |
| `GET /notifications/settings`             |                           | `200 {"showPreviews": bool, "mailboxes": [{"mailboxId": uuid, "notify": bool}]}` in mailbox order |
| `PATCH /notifications/settings`           | `{"showPreviews": bool}`  | `200`, same shape as GET                                                       |
| `PUT /notifications/mailboxes/{mailboxId}`| `{"notify": bool}`        | `204`; `404` when the mailbox is not the user's                                |

Push payload: `{"title", "body", "tag", "url", "badge"?}`. A single thread uses the thread id as `tag` and `/threads/<threadId>` as `url`. The summary uses title `eml`, body `N new messages in <mailbox address>` (N counts messages), `tag` `mailbox-<mailboxId>` and `url` `/?mailbox=<mailboxId>`. With previews off a thread notification reads "New message" with the mailbox address as its body. Payloads never carry message body text or snippets.

## 3. Frontend

Settings → **Notifications**: fin's push switch and **Send test notification** button (cooldown hook kept), **Show previews**, and a switch per mailbox. Tapping a notification opens `/threads/:threadId`. A tap opens the payload's `url` in the app that is already running, or in a new window. The worker both messages the open window and keeps the link in Cache Storage for a minute, because iOS drops messages to a suspended home screen app and can refuse to focus it; `followNotificationLinks(router)` (`@forthepeople/platform/lib/pwa/follow-notification-links`) opens it once when the app shows again. When the browser's push service refuses the subscription (`AbortError`, "Registration failed - push service error"), the switch's error toast explains why instead of showing the raw error: Brave needs "Use Google services for push messaging" turned on, and Helium needs Helium services plus "Allow receiving push notifications" (its own autopush-compatible push server).

## 4. Tests

Selection rules (first sync, old mail, read mail, muted mailbox), grouping and summary threshold, preview off payload, and that payloads never include body text.
