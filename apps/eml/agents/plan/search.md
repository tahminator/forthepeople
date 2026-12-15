# eml — Search and filtering plan

Find mail in the list views by text and operators, and narrow any folder with unread, starred and attachment filters. Depends on [reading.md](reading.md). Bodies are not stored, so search covers synced headers and snippets only; searching older mail on the provider is a later plan.

This plan changes these sections of earlier plans:

- reading.md §3: `GET /api/threads` takes `q`, `unread`, `starred` and `attachments` next to `mailbox`, `folder` and `cursor`.

## 1. Query syntax

`q` (at most 500 characters) is split on whitespace outside double quotes. Operator names are case-insensitive.

| Token                     | Meaning                                                                       |
| ------------------------- | ----------------------------------------------------------------------------- |
| `word`                    | Prefix match on subject, sender, To, Cc and snippet; every word must match    |
| `"two words"`             | The words next to each other, the last one as a prefix                        |
| `from:ada` `to:bob`       | Substring of the address or display name (`to:` covers To and Cc); repeats AND |
| `subject:invoice`         | Substring of the subject                                                      |
| `is:unread` `is:read`     | Only unread (or only read) mail                                               |
| `is:starred`              | Only starred mail                                                             |
| `has:attachment`          | Only mail with a non-inline attachment                                        |
| `in:<folder>`             | Search that folder instead of the one selected: `inbox`, `sent`, `drafts`, `archive`, `trash`, `spam`, `starred` |
| `before:YYYY-MM-DD`       | Received before 00:00 UTC of that day                                         |
| `after:YYYY-MM-DD`        | Received at or after 00:00 UTC of that day                                    |

A quoted operator (`"from:ada"`), an unknown operator (`color:red`), an unknown value (`is:archived`, `in:other`), a bad date and an operator with no value are all plain text. `from:"Ada Lovelace"` keeps the quoted value. The `unread`, `starred` and `attachments` query parameters are ANDed with the operators.

## 2. Execution

- `internal/service/search.go` parses `q` into `domain.Search`; it never fails.
- Text goes to `messages.search_vector` (a generated `simple` tsvector over subject, sender, To, Cc and snippet, GIN indexed). The repository builds the `tsquery` string itself and passes it as a bound parameter: each word is reduced to letters, digits and `@ . _ - +`, wrapped in single quotes and suffixed `:*`, so user input can never produce a tsquery syntax error. Words in a phrase are joined with `<->`, separate terms with `&`.
- `from:`, `to:` and `subject:` use `ILIKE` with `%`, `_` and `\` escaped, so `100%` matches a literal percent sign.
- Filters apply to messages. Each thread appears once, represented by its newest matching message in the folder, with the thread's message count, unread count, starred and attachment flags and distinct senders. `folder=starred` lists starred messages outside trash and spam.
- Results page by the cursor in [reading.md](reading.md), newest first. There is no relevance ranking.
- Every query filters on `user_id`; a mailbox ID that is not the user's is a 404.

## 3. Tests

Table tests for the parser (quotes, every operator, unknown operators, invalid dates), the tsquery builder (syntax characters, punctuation-only words, phrases), `LIKE` escaping, the cursor round trip and the merge of `q` with the boolean parameters.
