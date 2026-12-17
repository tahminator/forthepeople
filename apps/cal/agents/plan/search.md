# cal — Search plan

Find events by text and operators across every stored event. Depends on [sync.md](sync.md). This is eml's `search.md` parser and tsquery builder with mail operators replaced by calendar ones. Search covers the stored window ([sync.md](sync.md) §1); events outside it are not searched.

## 1. Query syntax

`q` (at most 500 characters) is split on whitespace outside double quotes. Operator names are case-insensitive. Prefixing a word, quoted phrase or filter operator with `-` negates it.

| Token                                   | Meaning                                                                                       |
| --------------------------------------- | --------------------------------------------------------------------------------------------- |
| `word`                                  | Prefix match on title, location, guests and description; every word must match              |
| `"two words"`                           | The words next to each other, the last one as a prefix                                       |
| `-word` `-"two words"`                  | Exclude events matching the word or phrase                                                   |
| `with:ada`                              | Substring of a guest's or the organizer's address or name; repeats AND                       |
| `title:standup`                         | Substring of the title                                                                       |
| `where:office` `location:`              | Substring of the location                                                                    |
| `calendar:work` `in:`                   | Substring of the calendar name                                                               |
| `is:invite`                             | The user's answer is `needs-action`                                                          |
| `is:going` `is:maybe` `is:declined`     | The user's answer                                                                            |
| `is:recurring`                          | Part of a series                                                                             |
| `is:allday`                             | All-day events                                                                               |
| `has:meet` `has:video`                  | Has a conference link                                                                        |
| `before:YYYY-MM-DD` `after:YYYY-MM-DD`  | Starts before the start of that day, or at or after it, in the request's `tz`                |

A quoted operator, an unknown operator or value, a bad date, a negated date operator, `-` alone and an operator with no value are plain text. `with:"Ada Lovelace"` keeps the quoted value.

## 2. Execution

- `internal/service/search.go` parses `q` into `domain.EventSearch` with `ParseEventSearch` / `ParseEventSearchAt`; it never fails.
- Text goes to `events.search_vector` (a generated `simple` tsvector over title, location, attendee strings and description, GIN indexed), through eml's tsquery builder: each word reduced to letters, digits and `@ . _ - +`, quoted and suffixed `:*`, phrases joined with `<->`, negations prefixed `!`, terms joined with `&`. User input never reaches tsquery syntax.
- `with:`, `title:`, `where:` and `calendar:` use `ILIKE` with `%`, `_` and `\` escaped.
- Without `before:` or `after:`, results are upcoming events (ending after now) in ascending start order. `past=true` searches events that ended before now in descending order. Both page by the cursor `(start_at, id)` encoded as eml's opaque URL-safe base64, page size 50; a malformed cursor is a 422.
- Hidden calendars are searched too; their results show the calendar's color and name.
- Every query filters on `user_id`.

| Method and path                                  | Purpose                                       |
| ------------------------------------------------ | --------------------------------------------- |
| `GET /api/events/search?q=&account=&past=&tz=&cursor=` | `{ items, nextCursor }` of event DTOs   |

## 3. Frontend

The toolbar's Search button opens `/search` as a detail panel with eml's `search-field` focused, a **Upcoming / Past** segmented control, and results grouped by day in Schedule row style. The query is debounced 300 ms and kept in `?q=`. Empty results: "No events match".

## 4. Tests

Parser table tests (quotes, every operator, negation, dates, unknown operators), the tsquery builder, `LIKE` escaping, the cursor round trip, upcoming versus past ordering.
