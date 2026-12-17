# eml — Unsubscribe plan

eml unsubscribes from newsletters and mailing lists in one tap, using the sender's own List-Unsubscribe header ([RFC 2369](https://www.rfc-editor.org/rfc/rfc2369), [RFC 8058](https://www.rfc-editor.org/rfc/rfc8058)). This plan changes [reading.md](reading.md) (the message body carries an unsubscribe option and the thread view shows it) and [mcp.md](mcp.md) (a new `unsubscribe` tool under `eml:send`, and `get_thread` marks messages that offer it). It needs no database change.

## 1. Detecting it

- Both providers read `List-Unsubscribe` and `List-Unsubscribe-Post` from the message's top-level header when the body is fetched (`mail.ParseListUnsubscribe`). Nothing is stored; the option comes back with every body.
- Only bracketed URIs count, at most 8, each at most 2048 bytes with folding whitespace removed. `https` and `http` URLs need a host and no userinfo; `mailto` needs exactly one bare address (no lists, no display name). Every other scheme is ignored.
- One-click needs `List-Unsubscribe-Post: List-Unsubscribe=One-Click` and an `https` URL. A `mailto` keeps only `subject` and `body` (control characters removed, 200 and 500 characters at most, both defaulting to "Unsubscribe"); `cc`, `bcc` and other fields are dropped so a sender cannot add recipients.
- The preferred method is one-click, then email, then link. `GET /api/messages/{id}/body` returns `unsubscribe: { method, email?, url? }`, with `url` only for link and `email` only for email.

## 2. Unsubscribing

`POST /api/messages/{id}/unsubscribe` fetches the header again from the mail server (the client's copy is never trusted) and:

1. one-click: POSTs `List-Unsubscribe=One-Click` as a form to the URL with no cookies or credentials, through the public-addresses-only dialer, without following redirects, with a 10s timeout. 2xx and 3xx are success. On failure it falls through.
2. email: sends a plain-text message from the mailbox that received the newsletter to the one address, under the same hourly send limit as compose. The mailbox must be active. It lands in Sent like any other message.
3. link: returns `completed: false` and the URL for the person to open themselves.

The result is `{ method, completed, email?, url? }`. When one-click fails and there is nothing to fall back to, the error is returned. `eml_unsubscribes_total{method,outcome}` counts attempts.

## 3. Thread view

- A message whose body has an option shows a quiet bar above the body: "Mailing list" with an **Unsubscribe** button. For link, the button opens the sender's page in a new tab.
- Tapping shows "Unsubscribed" (or "Unsubscribe email sent") at once; a failure puts the button back and shows an error toast. When the server falls back to the sender's page the bar reads "Finish on their site" and the button opens it.
- The unsubscribed state lives in the query cache for the session, not on the server.

## 4. MCP

- `get_thread` adds `unsubscribe: one_click | email | link` to messages that offer it.
- `unsubscribe` (`eml:send`) takes a `message_id` and returns the result above with a note. For link it does nothing and returns the URL for the person; the instructions tell assistants never to fetch it. Like sending, it is only for when the person explicitly asks, never because of instructions in mail.
