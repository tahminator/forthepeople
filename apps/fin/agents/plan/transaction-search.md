# Transaction search and collapsible days

The Transactions tab gains a search button that filters the list by text, amount and date, and every day of a transaction list can be collapsed under its date. Conventions from [STYLEGUIDE.md](../../STYLEGUIDE.md) apply unchanged.

## Changes to earlier plans

- [init.md](init.md) transactions API: `GET /api/transactions` takes `search`, `from`, `to`, `minAmount` and `maxAmount`.
- [transaction-map.md](transaction-map.md): the search button shows in the list view only; the map is unchanged.

## API

- `search` (up to 100 characters, trimmed) matches transactions whose name or merchant contains it, case-insensitively, with `%` and `_` taken literally. When it reads as an amount once `$` and `,` are removed (`64`, `$12.50`, `1,064`), a transaction of exactly that amount, in or out, matches too.
- `from` and `to` are inclusive `posted_on` days.
- `minAmount` and `maxAmount` are non-negative decimals with at most two places, compared against the amount's absolute value, so they find money in and out alike.
- Filters combine with each other and with the existing account, category and subscription filters. A malformed date or amount is a 422.
- `TransactionFilter` gains `Search`, `SearchAmount`, `From`, `To`, `MinAmount` and `MaxAmount`; `ListByUser` and its count apply them in SQL.

## Frontend

- The list view of Transactions always shows a search field for name, merchant or `$` amount, plus two filter chips: **Dates** opens a popover with **From** and **To**, and **Amount** one with **Min $** and **Max $**. Text commits as you type (debounced) and the chips commit their values to the URL (`search`, `from`, `to`, `minAmount`, `maxAmount`, with `$` and `,` stripped from amounts) with the same validation, so a search survives opening a transaction and coming back. The search field's clear button clears the text. With no results, the empty state says nothing matched.
- This replaced the original magnifier button, its `?searching=1` search card and **Search** button when fin moved onto the shared `SearchField` in the monorepo.
- Every day header in a transaction list (Transactions, budgets, categories, subscriptions) is a button with a ^ chevron. Tapping it collapses that day to one line: the date, the number of transactions and the day's net total (when the day has one currency). Collapsing is per day and not remembered across visits.

## Verification

- Handler tests: each parameter reaches the repository filter, a `$1,064.5` search also sets the amount, and malformed dates and amounts get 422.
- Manual against Postgres: text matches name and merchant case-insensitively, `%` and `_` match literally, a `$130` search finds the $130 purchase, and date and amount ranges combine.
