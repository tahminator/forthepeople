# eml — Reading plan

Sync mail from every mailbox into eml, show it in an Inbox that can be one mailbox or **All inboxes**, and open threads with their messages and attachments. Covers read and unread, star, archive and trash. Depends on [mailboxes.md](mailboxes.md).

This plan changes these sections of earlier plans:

- init.md §1.3: brings back fin's scheduled sync goroutine (`SyncScheduler`, `SYNC_CRON`) and the manual refresh cooldown (`SYNC_COOLDOWN`, `RateLimitScope` `sync`), now syncing mailboxes instead of bank connections.
- init.md §1.5: the tab bar gains **Sent** (and **Drafts** in [compose.md](compose.md)); the toolbar gets fin's Refresh button back and a Compose button.
- metrics: sync counters and the scheduled-run gauges return as `eml_syncs_total{trigger,outcome}` and `eml_scheduled_sync_*`, and a provider call histogram `eml_mail_provider_requests_total{kind,operation,outcome}` replaces fin's Plaid one.

## 1. Decisions

| Topic               | Decision                                                                                                                                                                                                                         | Why                                                                                         |
| ------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------- |
| What eml stores     | Headers and state only: folder membership, sender, recipients, subject, snippet, dates, flags, attachment metadata. Bodies and attachments are fetched from the provider when opened and never stored                          | Keeps the database small and the blast radius of a leak smaller; the provider stays the source of truth |
| History window      | First sync takes the newest 90 days or 2,000 messages per mailbox, whichever is fewer. Older mail is reached by searching the provider (later plan)                                                                             | Fast first load on a phone; bounded storage                                                 |
| Incremental sync    | Gmail: `users.history.list` from the stored `historyId`; a 404 means the ID expired and triggers a fresh window sync. IMAP: per folder `UIDVALIDITY` and last UID for new mail, `CONDSTORE` `HIGHESTMODSEQ` for flag changes when offered, otherwise a flag re-read of the window | Both are cheap when nothing changed                                                         |
| Folders             | Normalized roles: `inbox`, `sent`, `drafts`, `archive`, `trash`, `spam`, `starred`, `other`. Gmail labels map to roles (`INBOX`, `SENT`, `DRAFT`, `TRASH`, `SPAM`, `STARRED`; archive = no `INBOX`). IMAP uses `SPECIAL-USE` attributes, then common names | One UI for both kinds                                                                       |
| Threads             | Gmail `threadId`. IMAP threads by `References`/`In-Reply-To`, falling back to normalized subject within 30 days, computed by eml at sync                                                                                         | Conversation view everywhere                                                                |
| When sync runs      | On app open and pull-to-refresh/Refresh (cooldown 30s per mailbox), and on a schedule (`SYNC_CRON`, default `*/5 * * * *`). Gmail Pub/Sub push and IMAP IDLE are a later plan                                                    | Same model as fin; no public webhook                                                         |
| Unified view        | **All inboxes** is a query over every active mailbox's `inbox` role, merged by date in SQL                                                                                                                                       | Data is already in one table; no fan-out at read time                                       |
| Pagination          | Cursor `(received_at, id)` descending, `pageSize` 50. Response `CursorPage[T]{items, nextCursor}`                                                                                                                                | Offsets skip or repeat rows when mail arrives (STYLEGUIDE.md)                               |
| Actions             | Optimistic in the UI, applied to eml's rows and the provider in the same request; a provider failure restores the row and returns the error                                                                                     | Feels instant; stays consistent                                                             |
| HTML bodies         | Sanitized server-side with `bluemonday` (no scripts, forms, event handlers or `<style>` outside the body; `cid:` images rewritten to attachment URLs; links get `target=_blank rel=noopener noreferrer`), rendered in an `iframe sandbox="allow-popups allow-popups-to-escape-sandbox"` with a strict CSP | Mail is hostile input                                                                       |
| Remote images       | Blocked by default with a **Load images** bar per message; "always for this sender" stored per user. Loaded through `GET /api/image-proxy` so the sender never sees the user's IP; the service worker's remote image cache keeps proxied images only | Defeats tracking pixels                                                                     |

## 2. Data

One DB-only PR:

- `folders`: `id`, `user_id`, `mailbox_id` (cascade), `external_id`, `name`, `role`, `uid_validity text`, `last_uid text`, `highest_modseq text`, unique `(mailbox_id, external_id)`.
- `mailbox_sync_states`: `mailbox_id` primary key (cascade), `history_id text`, `window_started_at timestamptz`, `synced_at timestamptz`.
- `messages`: `id`, `user_id`, `mailbox_id` (cascade), `external_id`, `thread_key`, `message_id_header`, `in_reply_to`, `references text[]`, `from_name`, `from_email`, `to jsonb`, `cc jsonb`, `reply_to jsonb`, `subject`, `snippet`, `sent_at`, `received_at`, `is_read`, `is_starred`, `has_attachments`, `size_bytes`; unique `(mailbox_id, external_id)`; indexes `(user_id, received_at DESC, id DESC)` and `(mailbox_id, thread_key)`.
- `message_folders`: `message_id`, `folder_id`, `uid text` (IMAP), primary key `(message_id, folder_id)`; index `(folder_id)`.
- `attachments`: `id`, `message_id` (cascade), `external_id`, `filename`, `mime_type`, `size_bytes`, `content_id`, `is_inline`.
- `image_senders`: `user_id`, `email`, primary key both.

Address lists are `jsonb` arrays of `{ name, email }`. Bcc is never stored for received mail (it is not in received headers) and only kept on drafts ([compose.md](compose.md)).

Sync writes are upserts keyed by `(mailbox_id, external_id)`, and `mailbox_sync_states` is written last, as in fin.

## 3. Backend

`SyncService` (fin's `ConnectionService.Sync` shape): load mailbox, decrypt secret, call `Provider.Sync` page by page, upsert folders, messages, memberships and attachments, delete messages the provider reports gone, save the cursor, record `eml_syncs_total`. `SyncScheduler` is fin's scheduler over active mailboxes of users who accepted the current terms, with `RunOnce` for tests.

`MessageService`: list, thread, body (calls `Provider.Message`, sanitizes, caches nothing server-side), attachment stream, modify (read, unread, star, unstar), archive, trash, move to inbox, mark spam.

| Method and path                                              | Purpose                                                                                        |
| ------------------------------------------------------------ | ---------------------------------------------------------------------------------------------- |
| `GET /api/messages?mailbox=<id\|all>&role=inbox&cursor=`      | Thread-collapsed list: newest message per thread, with count and unread flag                    |
| `GET /api/threads/{threadId}`                                | Every message header in the thread, oldest first                                               |
| `GET /api/messages/{messageId}/body`                         | Sanitized HTML or plain text, plus attachment list                                             |
| `GET /api/messages/{messageId}/attachments/{attachmentId}`   | Streams the attachment with `Content-Disposition: attachment` and `X-Content-Type-Options: nosniff` |
| `PATCH /api/threads/{threadId}`                              | `{ read?, starred? }`                                                                          |
| `POST /api/threads/{threadId}/archive`, `/trash`, `/inbox`, `/spam` | Moves                                                                                   |
| `POST /api/sync`                                             | Sync all mailboxes (or `?mailbox=`), throttled per mailbox                                     |
| `GET /api/unread-counts`                                     | Unread inbox threads per mailbox and in total, for the switcher and the app badge              |
| `GET /api/image-proxy?url=&message=`                         | Fetches a remote image for a message the user owns; public addresses only; images only; 5 MB cap |

Threads are addressed by eml's own `thread_key` id so the frontend never handles provider IDs.

## 4. Frontend

### 4.1 Inbox and the mailbox switcher

- `/` is the Inbox. Its `PageHeader` title is a button showing the current scope (**All inboxes** or a mailbox's display name with its color dot) and the unread count; tapping it opens a bottom sheet (shadcn `Dialog` styled like fin's dialogs on phones) listing **All inboxes**, then each mailbox with its color, address and unread count, and **Manage mailboxes** linking to Settings.
- The scope lives in the URL search params (`?mailbox=<id>`; absent means All inboxes when there are two or more mailboxes, otherwise the only one) and the last choice is remembered per user in `localStorage` through a `lib/hooks` store, like fin's theme.
- Horizontal swipe on the header cycles mailboxes (fin's `use-horizontal-swipe`).
- Rows are `ListSection` rows: sender, subject, snippet, relative time (fin's `formatAge`), unread dot, star, paperclip, and in All inboxes a colored bar for the mailbox. Swipe right to archive, left to trash, with undo in a `sonner` toast.
- Loading is `MessageListSkeleton` from `components/skeletons.tsx`. Empty inbox: "You're all caught up". Re-auth needed: a banner under the header ("Reconnect work@company.com") linking to the mailbox in Settings, which is fin's reauth banner brought back.
- Infinite scroll with `useInfiniteQuery` over `nextCursor`, plus fin's `LoadMoreButton` as a fallback.

### 4.2 Thread view

`/threads/:threadId` opens as a detail panel over the list with a back label from the scope. Messages stack as cards; all but the newest unread collapse to sender and snippet. Each expanded card shows From, To, Cc (collapsed to "to me and 3 others" until tapped), date, the sandboxed body frame sized to its content, attachments as rows with type icons, and actions: Reply, Reply all, Forward (from [compose.md](compose.md)), Star, Archive, Trash, Mark unread. Opening a thread marks it read.

### 4.3 Tabs and toolbar

Tab bar: **Inbox**, **Sent**, and later **Drafts**. Sent uses the same list with `role=sent` and the same switcher. The toolbar pill gets fin's Refresh button back and a Compose pencil; Settings stays on the right.

## 5. Configuration

`SYNC_CRON` (default `*/5 * * * *`, or `off`) and `SYNC_COOLDOWN` (default `30s`) return from fin. `SYNC_WINDOW_DAYS` (default `90`) and `SYNC_WINDOW_MAX` (default `2000`).

## 6. Tests

Sync mapping (Gmail labels and IMAP flags to roles and flags), history expiry fallback, idempotent re-run, cursor saved last; thread keys for IMAP; list SQL tenancy and cursor ordering via handler fakes; sanitizer cases (script, event handlers, `javascript:` links, CSS expressions, `cid:` rewriting, forms); image proxy address refusal and content-type checks; optimistic action rollback in the service.

## 7. Risks

- Large Gmail accounts: the first window sync uses `messages.list` plus batched `messages.get?format=metadata` within Gmail's per-user quota; the scheduler skips a mailbox still syncing.
- IMAP servers without `CONDSTORE` cost a flag re-read per sync; the window bounds it.
- Rendering hostile HTML is the main security surface; any change to the sanitizer or iframe attributes needs a test.
