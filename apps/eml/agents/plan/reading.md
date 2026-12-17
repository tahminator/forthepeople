# eml — Reading plan

Sync mail from every mailbox into eml, show it in an Inbox that can be one mailbox or **All inboxes**, and open threads with their messages and attachments. Covers read and unread, star, archive and trash. Depends on [mailboxes.md](mailboxes.md).

This plan changes these sections of earlier plans:

- init.md §1.3: brings back fin's scheduled sync goroutine (`SyncScheduler`, `SYNC_CRON`) and the manual refresh cooldown (`SYNC_COOLDOWN`, `RateLimitScope` `sync`), now syncing mailboxes instead of bank connections.
- init.md §1.5: the toolbar gets fin's Refresh button back (shown on desktop only; mobile uses pull-to-refresh) and a Compose button. The bottom tab bar is not extended: folder navigation (Inbox, Starred, Sent, Drafts, Archive, Spam, Trash) lives in the mailbox switcher sheet.
- Search and filtering are specified in [search.md](search.md).
- metrics: sync counters and the scheduled-run gauges return as `eml_syncs_total{trigger,outcome}` and `eml_scheduled_sync_*`, and a provider call histogram `eml_mail_provider_requests_total{kind,operation,outcome}` replaces fin's Plaid one.

## 1. Decisions

| Topic               | Decision                                                                                                                                                                                                                         | Why                                                                                         |
| ------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------- |
| What eml stores     | Headers and state only: folder membership, sender, recipients, subject, snippet, dates, flags, attachment metadata. Bodies and attachments are fetched from the provider when opened and never stored                          | Keeps the database small and the blast radius of a leak smaller; the provider stays the source of truth |
| History window      | First sync takes the newest 90 days or 2,000 messages per mailbox, whichever is fewer. Older mail is reached by searching the provider (later plan)                                                                             | Fast first load on a phone; bounded storage                                                 |
| Incremental sync    | Gmail: `users.history.list` from the stored `historyId`; a 404 means the ID expired and triggers a fresh window sync. IMAP: per folder `UIDVALIDITY` and last UID for new mail, `CONDSTORE` `HIGHESTMODSEQ` for flag changes when offered, otherwise a flag re-read of the window | Both are cheap when nothing changed                                                         |
| Folders             | Normalized roles: `inbox`, `sent`, `drafts`, `archive`, `trash`, `spam`, `starred`, `other`. Gmail labels map to roles (`INBOX`, `SENT`, `DRAFT`, `TRASH`, `SPAM`, `STARRED`; archive = no `INBOX`). IMAP uses `SPECIAL-USE` attributes, then common names | One UI for both kinds                                                                       |
| Threads             | Own `threads` table (`id` uuid, `external_key` unique per mailbox); the API addresses threads by that uuid. Gmail key is `threadId`. IMAP keys come from `References`/`In-Reply-To` matches against stored `Message-ID`s, then the normalized subject (`Re`, `Fwd`, `Fw`, `AW`, `SV` stripped) within 30 days, else the message's own `Message-ID` (or `ext:<external id>`), computed by eml at sync | Conversation view everywhere                                                                |
| When sync runs      | On app open and pull-to-refresh/Refresh (cooldown 30s per mailbox), and on a schedule (`SYNC_CRON`, default `*/5 * * * *`). Gmail Pub/Sub push and IMAP IDLE are a later plan                                                    | Same model as fin; no public webhook                                                         |
| Unified view        | **All inboxes** is a query over every one of the user's mailboxes (active, `needs_reauth` or `error`; mail already synced stays readable) and their `inbox` role, merged by date in SQL                                          | Data is already in one table; no fan-out at read time                                       |
| Pagination          | Cursor `(received_at, id)` descending of the newest message of each thread, page size 50 (the repository fetches 51 to know whether another page exists). The cursor is opaque URL-safe base64 of `<unix microseconds>:<message id>`; a malformed one is a 422. Response `CursorPage[T]{items, nextCursor}` | Offsets skip or repeat rows when mail arrives (STYLEGUIDE.md)                               |
| Actions             | Optimistic in the UI. Read and star change eml's rows first, then call `Provider.Modify`; a provider failure restores each message's previous flags and returns the error. Moves (archive, trash, spam, inbox) update folder memberships only after the provider succeeded; sent and drafts memberships stay put | Feels instant; stays consistent                                                             |
| HTML bodies         | Sanitized server-side with `bluemonday` (no scripts, forms, event handlers or `<style>` outside the body; `cid:` images rewritten to `/api/messages/{id}/attachments/{attachmentId}`; links get `target=_blank rel=noopener noreferrer`; only a small set of inline style properties survives, never `url()`), rendered in an `iframe sandbox="allow-popups allow-popups-to-escape-sandbox"` with a strict CSP | Mail is hostile input                                                                       |
| Remote images       | Blocked by default with a **Load images** bar per message (`GET /api/messages/{id}/body?images=true`); "always for this sender" stored per user in `image_senders`. Allowed images are rewritten to `/api/image-proxy?url=&message=`, which fetches through the public-addresses-only dialer (10 s, 5 MB, http and https only, no cookies or referrer, images identified by sniffing, never SVG) and answers with `Cache-Control: private`. The service worker's remote image cache keeps proxied images only | Defeats tracking pixels                                                                     |
| On-device cache     | Explicit IndexedDB store (`eml-mail-cache`) keyed by `userId` and React Query key for loaded thread lists (including infinite pages), thread details and message bodies, with per-kind `updatedAt` LRU caps (40 lists, 150 threads, 300 bodies). The service worker never caches API responses                                                                                       | Instant offline/reopen reads; user-isolated and bounded                                     |

## 2. Data

One DB-only PR:

- `folders`: `id`, `user_id`, `mailbox_id` (cascade), `external_id`, `name`, `role`, `uid_validity text`, `last_uid text`, `highest_modseq text`, unique `(mailbox_id, external_id)`.
- `mailbox_sync_states`: `mailbox_id` primary key (cascade), `history_id text`, `window_started_at timestamptz`, `synced_at timestamptz`.
- `threads`: `id`, `user_id`, `mailbox_id` (cascade), `external_key`, unique `(mailbox_id, external_key)`.
- `messages`: `id`, `user_id`, `mailbox_id` (cascade), `thread_id` (cascade to `threads`), `external_id`, `message_id_header`, `in_reply_to`, `references text[]`, `from_name`, `from_email`, `to jsonb`, `cc jsonb`, `reply_to jsonb`, `subject`, `snippet`, `sent_at`, `received_at`, `is_read`, `is_starred`, `has_attachments`, `size_bytes`; unique `(mailbox_id, external_id)`; a generated `search_vector` (see [search.md](search.md)); indexes `(user_id, received_at DESC, id DESC)`, `(thread_id)` and a GIN on `search_vector`.
- `message_folders`: `message_id`, `folder_id`, `uid text` (IMAP), primary key `(message_id, folder_id)`; index `(folder_id)`.
- `attachments`: `id`, `message_id` (cascade), `external_id`, `filename`, `mime_type`, `size_bytes`, `content_id`, `is_inline`.
- `image_senders`: `user_id`, `email`, primary key both.

Address lists are `jsonb` arrays of `{ name, email }`. Bcc is never stored for received mail (it is not in received headers) and only kept on drafts ([compose.md](compose.md)).

Sync writes are upserts keyed by `(mailbox_id, external_id)`, and `mailbox_sync_states` is written last, as in fin.

## 3. Backend

`SyncService`: `SyncNow` throttles each mailbox through `RateLimiter` (scope `sync`, one run per `SYNC_COOLDOWN`), skips mailboxes in `needs_reauth` and reports `synced`, `throttled`, `needs_reauth` or `failed` per mailbox. `SyncMailbox` loads the stored cursors and calls `Provider.Sync` with a sink that upserts folders, maps each `RemoteMessage` to a thread (Gmail `ThreadKey`, else the IMAP rules above), applies flag changes and deletes. `ErrHistoryExpired` retries once as a full window sync, and a full sync deletes every stored message the provider no longer lists. Folder cursors and then the mailbox sync state are saved last, so an interrupted run repeats harmlessly. Success sets the mailbox `active` with `last_synced_at`; `ErrReauthRequired` sets `needs_reauth`; any other failure sets `error` with a short generic `last_error` (the cause is logged). A mailbox already syncing is skipped (an in-process map). `SyncScheduler` runs every `SYNC_CRON` over mailboxes of users who accepted the current terms, with `RunOnce` for tests.

`MessageService`: list (see [search.md](search.md)), thread, body (calls `Provider.Body`, sanitizes with `internal/sanitize`, caches nothing, stores attachment metadata the provider reveals), attachment, image proxy, `UpdateThread` (read, star, archive, trash, spam, inbox) and unread counts.

| Method and path                                              | Purpose                                                                                        |
| ------------------------------------------------------------ | ---------------------------------------------------------------------------------------------- |
| `GET /api/threads?mailbox=<id\|all>&folder=inbox&q=&unread=&starred=&attachments=&cursor=` | Thread-collapsed list: newest message per thread in the folder, with count, unread count and participants |
| `GET /api/threads/{threadId}`                                | Every message header in the thread, oldest first, with attachments                              |
| `GET /api/messages/{messageId}/body?images=`                 | Sanitized HTML or plain text, plus attachment list and the parsed calendar invite (see 4.5) when the message carries one |
| `GET /api/messages/{messageId}/attachments/{attachmentId}`   | Streams the attachment with `Content-Disposition: attachment`, a sanitized filename, `X-Content-Type-Options: nosniff` and the CSP `default-src 'none'; sandbox`; `?inline=1` classifies the bytes, never the declared type, and serves raster images, PDFs (`%PDF-`), and mp4, webm, ogg, mp3 and wav media inline as their sniffed type, and valid UTF-8 without NUL bytes (HTML, SVG and XML included) inline as `text/plain; charset=utf-8`; anything else still downloads |
| `PATCH /api/threads/{threadId}`                              | `{ read?, starred? }`                                                                          |
| `POST /api/threads/{threadId}/move`                          | `{ to: inbox\|archive\|trash\|spam }`                                                           |
| `POST /api/image-senders`                                    | Always load remote images from a sender                                                        |
| `POST /api/sync?mailbox=`                                    | Sync all mailboxes (or one), throttled per mailbox                                             |
| `GET /api/unread-counts`                                     | Unread inbox threads per mailbox and in total, for the switcher and the app badge              |
| `GET /api/image-proxy?url=&message=`                         | Fetches a remote image for a message the user owns; public addresses only; images only; 5 MB cap |

A mailbox that needs sign-in answers actions with 409. Inline `cid:` images and proxied images are sub-requests from the sandboxed frame: the frame must be able to send the session cookie for them to load (a `Strict` cookie is not sent from a sandboxed opaque origin, so the frame setup has to account for it).

Threads are addressed by eml's own thread id so the frontend never handles provider IDs.

## 4. Frontend

### 4.1 Inbox and the mailbox switcher

- `/` is the Inbox. Its `PageHeader` title is a button showing the current scope (**All inboxes** or a mailbox's display name with its color dot) and the unread count; tapping it opens a bottom sheet (shadcn `Dialog` styled like fin's dialogs on phones) listing **All inboxes**, then each mailbox with its color, address and unread count, and **Manage mailboxes** linking to Settings.
- The scope lives in the URL search params (`?mailbox=<id>`; absent means All inboxes when there are two or more mailboxes, otherwise the only one) and the last choice is remembered per user in `localStorage` through a `lib/hooks` store, like fin's theme.
- Horizontal swipe on the header cycles mailboxes (fin's `use-horizontal-swipe`).
- Rows are `ListSection` rows: sender avatar ([sender-logos.md](sender-logos.md)), sender, subject, snippet, relative time (fin's `formatAge`), unread dot, star, paperclip, and in All inboxes a dot in the mailbox color on the avatar ([feel.md](feel.md) §3). Every row is the same height (snippet always takes two lines) with a dim hairline between rows. Type steps down so each line reads at a glance: sender in callout (semibold when unread, medium when read), subject in footnote (semibold when unread, slightly dimmed when read), snippet in muted footnote, and time in muted footnote with tabular figures. A short swipe right or left stays open on the Archive or Trash action, which runs when tapped; tapping the row closes it, and only one row stays open. A long swipe (past 60% of the width) runs the action directly. Moves show undo in a `sonner` toast at once and Trash does not ask for confirmation ([feel.md](feel.md) §2).
- The snippet is a cleaned preview of the body, at most 200 characters, built by `internal/snippet` when mail syncs and again when rows are read, so mail synced before a rule change is cleaned too. It drops invisible preheader padding, links (bare, `(…)`, `[…]`, `<…>` and `mailto:`), `[image: …]` placeholders, leaked CSS, "view in browser" and "trouble viewing" boilerplate, "Sent from my iPhone" style lines, separator runs, quoted replies (`>` lines, "On … wrote:", Outlook's "From: … Sent:" block, "Original Message") unless nothing precedes them or only a forward marker does, everything after a `-- ` signature line, and a leading "Hi Name," greeting. When a message is only links or quoted text the preview is that text as is (so a link sent on its own shows the link); when only boilerplate is left the preview is empty. IMAP takes the preview from the plain-text part, then the HTML part when the plain one has nothing readable, then a 128 KB window of the HTML part when its first 16 KB has nothing readable (large `<head>` styles).
- Loading is `MessageListSkeleton` from `components/skeletons.tsx`. Empty inbox: "You're all caught up". Re-auth needed: a banner under the header ("Reconnect work@company.com") linking to the mailbox in Settings, which is fin's reauth banner brought back.
- Infinite scroll with `useInfiniteQuery` over `nextCursor`, plus fin's `LoadMoreButton` as a fallback.

### 4.2 Thread view

`/threads/:threadId` opens as a detail panel over the list with a back label from the scope. Messages stack as cards; all but the newest unread collapse to sender and snippet. Each expanded card shows the sender's name with their address beside it, the To recipients right below (no "From:"/"To:" labels), Cc when present, the date, the sandboxed body frame sized to its content and scaled down to the card width when the mail is wider (wide newsletters shrink to fit instead of scrolling sideways), attachments as rows with type icons (a thumbnail for images up to 2 MB) and a download button, and actions: Reply, Reply all, Forward (from [compose.md](compose.md)), Star, Archive, Trash, Mark unread. Opening a thread marks it read.

Tapping an attachment row opens a preview sheet with the filename, type and size, and a Download button. The client picks the preview from the declared type and extension; the server's sniffing above is the safety boundary. Images show inline, PDFs in an `<object>` (Chromium renders them despite the sandbox CSP), audio and video with native controls, and text in a scrollable monospace block limited to the first 256 KB. Anything else, or a preview that fails to load, shows a file card; tapping the image or the card downloads the file.

### 4.3 Tabs and toolbar

Folders (Inbox, Starred, Sent, Drafts, Archive, Spam, Trash) are chosen in the mailbox switcher sheet and use the same list with `folder=`. Pull to refresh (on mobile) and the desktop-only Refresh button run `POST /api/sync` and then refetch. The toolbar pill gets fin's Refresh button on desktop and a Compose pencil; Settings stays on the right.

### 4.4 On-device mail cache

`src/lib/mail-cache.ts` persists loaded React Query entries (`["get", "/api/threads", ...]`, `["get", "/api/threads/{threadId}", ...]`, `["get", "/api/messages/{messageId}/body", ...]`) in IndexedDB (`eml-mail-cache`) instead of caching API traffic in the service worker. Records are namespaced by `userId` so users sharing a device stay isolated, and bounded per kind by `updatedAt` LRU eviction (40 list queries, 150 thread details, 300 message bodies).

On authenticated app mount (`AppShell` via `useMailCache`), `hydrateMailCache` restores persisted entries with `setQueryData(key, data, { updatedAt })` so stale data renders immediately and revalidates in the background when online, and `subscribeMailCache` listens to query cache additions, updates (including optimistic read, star, and move updates and newly fetched infinite pages), and removals. `clearMailCache(userId)`, `clearAllMailCaches()`, and `getMailCacheStats(userId)` allow inspection and wiping; logout, account deletion, and 401 unauthorized resets wipe the on-device cache alongside `queryClient.clear()`.

Since the monorepo the IndexedDB code is the shared `createQueryCache` in `@forthepeople/platform/lib/query-cache` (same database name, store and record shape, so existing caches keep working). `src/lib/mail-cache.ts` only declares `mailCache` with its three kinds and limits; the shell calls `useQueryCache(mailCache, userId)`, which hydrates and subscribes, the cache's `clear`, `clearAll` and `stats` replace the functions above, and Settings → Storage uses the shared `OfflineCacheSection`.

### 4.5 Calendar invites

When a message carries a `text/calendar` or `application/ics` part, or an attachment named `*.ics` (the first one, up to 512 KiB), the provider returns its text with the body and `MessageService.Body` parses it (RFC 5545: line unfolding, text unescaping, quoted parameters) into `calendarEvent` on the body response. Only the first `VEVENT` is read, ignoring nested components such as `VALARM`; an invite without a `DTSTART` yields no event. The event carries the iTIP `METHOD`, `STATUS`, summary, description, location, start and end (`TZID` resolved to an IANA zone, Windows zone names mapped; all-day events are UTC midnights with an exclusive end; a missing end comes from `DURATION` or defaults to one day or zero length), a readable repeat rule from `RRULE`, the organizer, and attendees with `accepted`, `declined`, `tentative` or `needs-action` and whether they are optional. `conferenceUrl` is `X-GOOGLE-CONFERENCE` or `CONFERENCE`, else the first Google Meet, Zoom or Teams link in the location, description or `URL`, and only ever an `http(s)` URL. Nothing is stored; the invite stays an ordinary attachment too.

The thread view renders it above the message body as a Google Calendar–style card: a Google-blue accent and date tile (month strip, day, weekday), a status pill (Cancelled when `STATUS:CANCELLED` or `METHOD:CANCEL`, Updated when the subject starts with "Updated invitation" or "Updated event", Reply for `METHOD:REPLY`, otherwise Invitation or Event), the time range in the reader's time zone (all-day ranges end the day before the exclusive end), the repeat rule, a "Join with Google Meet" button for `meet.google.com` links ("Join meeting" otherwise, hidden once cancelled), the location linking to a Google Maps search unless it is itself an `http(s)` URL, the organizer and guests with response icons and a "5 guests" / "2 yes, 1 awaiting" summary (collapsed past three), and a line-clamped description with Google's join-info block cut off. Description and location are untrusted: they render as text (HTML in a description is reduced to its text through an inert `DOMParser` document) and links open in a new tab with `rel="noopener noreferrer"`. RSVP buttons are out of scope.

## 5. Configuration

`SYNC_CRON` (default `*/5 * * * *`, or `off`) and `SYNC_COOLDOWN` (default `5s`) return from fin. `SYNC_WINDOW_DAYS` (default `90`) and `SYNC_WINDOW_MAX` (default `2000`). All four are in `.env.example`; an invalid cron expression fails startup.

Metrics: `eml_syncs_total{trigger,outcome}` (trigger `manual` or `scheduled`; outcome `success`, `needs_reauth`, `error`, `throttled`, `skipped`), `eml_scheduled_sync_last_run_*` gauges (timestamp, mailboxes, failures, duration) and `eml_mail_provider_requests_total{kind,operation,outcome}` (operation `sync`, `body`, `attachment`, `modify`, `delete`).

## 6. Tests

Sync mapping (Gmail labels and IMAP flags to roles and flags), history expiry fallback, idempotent re-run, cursor saved last; thread keys for IMAP; list SQL tenancy and cursor ordering via handler fakes; sanitizer cases (script, event handlers, `javascript:` links, CSS expressions, `cid:` rewriting, forms); image proxy address refusal and content-type checks; optimistic action rollback in the service; calendar invite extraction in both providers and the ICS parser (folding, escaping, `VALARM` isolation, time zones, all-day and `DURATION` ends, attendee status, conference link fallback and `javascript:` rejection).

## 7. Risks

- Large Gmail accounts: the first window sync uses `messages.list` plus batched `messages.get?format=metadata` within Gmail's per-user quota; the scheduler skips a mailbox still syncing.
- IMAP servers without `CONDSTORE` cost a flag re-read per sync; the window bounds it.
- Rendering hostile HTML is the main security surface; any change to the sanitizer or iframe attributes needs a test.
