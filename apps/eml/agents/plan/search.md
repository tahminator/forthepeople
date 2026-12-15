# eml — Search and filtering plan

Find mail in the list views by text and operators, and narrow any folder with unread, starred, important and attachment filters. Depends on [reading.md](reading.md). Bodies are not stored, so search covers synced headers, attachments and snippets only; searching older mail on the provider is a later plan.

This plan changes these sections of earlier plans:

- reading.md §3: `GET /api/threads` takes `q`, `unread`, `starred`, `important` and `attachments` next to `mailbox`, `folder` and `cursor`.

## 1. Query syntax

`q` (at most 500 characters) is split on whitespace outside double quotes. Operator names are case-insensitive. Prefixing a word, quoted phrase or supported filter operator with `-` negates it.

| Token                                       | Meaning                                                                                               |
| ------------------------------------------- | ----------------------------------------------------------------------------------------------------- |
| `word`                                      | Prefix match on subject, sender, To, Cc and snippet; every word must match                            |
| `"two words"`                               | The words next to each other, the last one as a prefix                                                |
| `-word` `-"two words"`                      | Exclude messages matching the word or phrase                                                          |
| `from:ada` `to:bob` `cc:carol`              | Substring of the address or display name (`to:` covers To and Cc; `cc:` covers Cc); repeats AND       |
| `subject:invoice`                           | Substring of the subject                                                                              |
| `filename:report.pdf` `file:` `attachment:` | Substring of an attachment filename                                                                   |
| `contains:image` `has:image` (`images`)     | Message has an image attachment (`image/*` MIME type or image filename extension)                     |
| `contains:pdf` `has:pdf`                    | Message has a PDF attachment (`application/pdf` or `.pdf`)                                            |
| `contains:video` `has:video`                | Message has a video attachment (`video/*` MIME type or video filename extension)                      |
| `contains:audio` `has:audio`                | Message has an audio attachment (`audio/*` MIME type or audio filename extension)                      |
| `contains:document` `has:document` (`doc`)  | Message has a document attachment (PDF/Word/text/ODT/RTF MIME type or `.pdf`, `.doc`, `.docx`, `.txt`, `.rtf`, `.odt`) |
| `contains:<text>`                           | Substring match across subject, snippet, sender name/email and attachment filenames                    |
| `is:unread` `is:read`                       | Only unread (or only read) mail                                                                       |
| `is:starred` `is:important`                 | Only starred or important mail                                                                        |
| `has:attachment` `contains:attachment`      | Only mail with a non-inline attachment (`attachments` plural also accepted)                           |
| `in:<folder>`                               | Search that folder instead of the one selected: `inbox`, `sent`, `drafts`, `archive`, `trash`, `spam`, `starred` |
| `before:YYYY-MM-DD`                         | Received before 00:00 UTC of that day                                                                 |
| `after:YYYY-MM-DD`                          | Received at or after 00:00 UTC of that day                                                            |
| `newer_than:<n><unit>` `older_than:<n><unit>` | Relative received window (`h`, `d`, `w`, `m`, `y` relative to UTC now)                             |
| `larger:<size>` `smaller:<size>`            | Message size greater than or less than `<size>` (`b`, `k`/`kb`, `m`/`mb`, `g`/`gb`, binary units)     |

A quoted operator (`"from:ada"`), an unknown operator (`color:red`, `-color:red`), an unknown value (`is:archived`, `in:other`), a bad date/duration/size, a negated folder/date/size operator, `-` alone, `--`, and an operator with no value are all plain text. `from:"Ada Lovelace"`, `-from:"Ada Lovelace"` and `contains:"net 30"` keep the quoted value. The `unread`, `starred`, `important` and `attachments` query parameters are ANDed with the operators.

## 2. Execution

- `internal/service/search.go` parses `q` via `ParseSearch` / `ParseSearchAt` into `domain.Search`; it never fails.
- Text goes to `messages.search_vector` (a generated `simple` tsvector over subject, sender, To, Cc and snippet, GIN indexed). The repository builds the `tsquery` string itself and passes it as a bound parameter: each word is reduced to letters, digits and `@ . _ - +`, wrapped in single quotes and suffixed `:*`, so user input can never produce a tsquery syntax error. Words in a phrase are joined with `<->`, negated terms/phrases are prefixed with `!`, and separate terms are joined with `&`.
- `from:`, `to:`, `cc:`, `subject:`, `filename:` and `contains:<text>` (and their `-` negations) use `ILIKE` with `%`, `_` and `\` escaped, so `100%` matches a literal percent sign.
- `is:important` / `important=true` (and `-is:important`) evaluate a deterministic SQL predicate on each message: starred messages, messages with high-signal security/verification/payment/urgent subjects, and non-automated messages (excluding `noreply`/`newsletter`/`marketing`/unsubscribe patterns) that are addressed directly to the mailbox among at most 4 `To` recipients, are replies (`in_reply_to` or `Re:` subject), or carry actionable subject/snippet keywords.
- Filters apply to messages. Each thread appears once, represented by its newest matching message in the folder, with the thread's message count, unread count, starred and attachment flags and distinct senders. `folder=starred` lists starred messages outside trash and spam.
- Results page by the cursor in [reading.md](reading.md), newest first. There is no relevance ranking.
- Every query filters on `user_id`; a mailbox ID that is not the user's is a 404.

## 3. Tests

Table tests for the parser (quotes, every operator, negation, relative dates, sizes, unknown operators, invalid dates/durations/sizes), `domain.Search.Empty()`, the tsquery builder (syntax characters, punctuation-only words, phrases, exclusions), `LIKE` escaping, the cursor round trip and the merge of `q` with the boolean parameters.
