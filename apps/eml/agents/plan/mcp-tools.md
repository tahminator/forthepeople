# eml — fuller MCP tools plan

Give assistants the rest of what a person does with mail: organize threads, draft replies and forwards, manage drafts, read and add attachments, and write formatted mail. This plan changes [mcp.md](mcp.md) §2 (new tools, a new `eml:organize` scope, HTML and attachments in and out, and "no tool deletes or moves mail" no longer holds) and §3 (risks). Everything goes through the existing services, so the app's rules (send limit, recipient cap, active mailbox, HTML sanitizing, 25 MB message cap) still apply. It needs no database change.

## 1. Scopes and tools

| Scope          | New or changed tools                                                                                                                                                         |
| -------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `eml:read`     | `get_thread` gains `format` (`text` or `html`) and lists each attachment's `id` and `inline`; new `get_attachment`                                                             |
| `eml:draft`    | `create_draft` gains `mode` (new, reply, reply_all, forward), `reply_to_message_id`, `body_html` and `attachments`; `update_draft` gains `body_html`, `add_attachments` and `remove_attachment_ids`; new `list_drafts`, `get_draft`, `delete_draft` and `create_attachment_upload` |
| `eml:send`     | `send_email` gains `forward`, `body_html` and `attachments`                                                                                                                    |
| `eml:organize` | new `update_threads`                                                                                                                                                          |

`eml:organize` is a new optional scope, independent of the others. The consent screen lists it as "Organize your mail", unticked until the person opts in, and Settings → MCP calls it "organize". Existing grants keep what they had; a person reconnects to add it.

## 2. Behavior

- Replies and forwards start from the draft service's prefill (recipients, subject, quote, and for forwards the original's attachments). The assistant's body goes above the quote, and recipients or subject it passes replace the prefilled ones. `send_email` forwards need a recipient; a forward may have no body.
- Bodies: `body` is plain text and becomes escaped HTML paragraphs as before. `body_html` is cleaned by `sanitize.Composed` on save (paragraphs, bold, italic, underline, lists, headings, quotes, code, tables, links). When only `body_html` is given, the plain-text part is made from it. In `update_draft`, either one replaces the whole body, quote included.
- Attachments in: each file is exactly one of `content_text` (UTF-8, `text/plain` by default), `content_base64`, or `message_id` with `attachment_id` to copy one from mail the person can read. At most 10 per call; the service's 25 MB total applies. The MCP request body limit is raised to 36 MB for eml so base64 files up to that total fit. If attaching fails while creating a draft or sending, the half-made draft is deleted.
- Files on the assistant's disk: a real PDF or photo is far too long to write out as base64 in a tool call, so `create_attachment_upload` takes a draft ID and returns an upload URL, an `Authorization` header and a ready `curl` command. `POST /api/draft-uploads` takes one file per request (multipart field `file`), answers 201 with the attachment, and goes through the same `DraftService.AddAttachment` (25 MB total per draft). The header carries a ticket: the user ID, draft ID and a 15-minute expiry sealed with `SECRET_KEY` (AES-256-GCM, bound to its own context), so nothing is stored. It is checked before the body is read, and it can only add files to that one draft: it can't read, send or change anything else. To send, the assistant creates the draft, uploads, then calls `send_draft`. An assistant that can't run commands or reach eml's host gives the person the draft's link instead.
- Attachments out: `get_attachment` returns text types (`text/*`, JSON, XML, calendar, YAML) as text up to 100,000 characters, PNG, JPEG, GIF and WebP up to 5 MB as image content, anything else up to 10 MB as an embedded resource whose URI is the app's attachment URL, and only metadata (`too_large`) beyond that. Results carry an untrusted-content notice.
- `get_thread` with `format` `html` adds each message's server-sanitized HTML (remote images not loaded), cut at 60,000 characters.
- Drafts: `list_drafts` pages with the draft service's cursor and returns recipients, subject, a snippet, version and link; `get_draft` returns the full draft and, with `include_html`, its HTML; `delete_draft` discards it from eml and the provider's Drafts folder and is marked destructive.
- `update_threads` takes up to 50 thread IDs and any of `read`, `starred` and `move_to` (inbox, archive, trash, spam), applies `MessageService.UpdateThread` to each, and reports per thread, so one failure does not hide the rest. There is still no tool that deletes mail forever.
- The shared `mcpkit` gains `Guard.MaxRequestBytes` (default 1 MB, unchanged for cal and fin) and `AddToolWithContent` for tools that return images or files beside their structured result.

## 3. Risks

- Organizing mail is the new prompt-injection target: an instruction hidden in mail could ask the assistant to trash or archive other mail. It sits behind its own opt-in scope, the server instructions and tool description say to change mail only when the person asks, trash is recoverable, and nothing deletes forever.
- An upload ticket keeps working for up to 15 minutes after the app is disconnected. It travels in a header, not the URL, so it stays out of request logs, and at worst adds a file to one draft that the person reviews.
- Instructions hidden in mail could ask the assistant to attach a local file. The server instructions and the tool description say to attach only files the person asked for.
- Attachments are untrusted like bodies; their content is never followed, and text and file results say so.
