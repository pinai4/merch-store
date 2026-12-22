# 0020. Page numbers for lists that people browse

Status: accepted.

## Context

`ListProducts` returned an opaque token for the next page, a keyset cursor over the product id. Such a token leads only forward: a page built on it has no way back, cannot say "page 2 of 8", and its link is an unreadable string.

Moving a list from tokens to page numbers also removes fields from a published contract. In protobuf a deleted field leaves its number and name free. If a later field takes the number, old and new code read each other's data wrongly without an error; if it takes the name with another meaning, JSON clients do.

## Decision

- **Lists that people browse use page numbers.** The request has `page`, starting at 1, and `page_size`; the response has `total_size`, the number of items on all pages. The client computes the number of pages.
- **Edge cases.** A missing or zero `page` is the first page, a negative one is `INVALID_ARGUMENT`. A page after the last one is a successful response with no items and the total.
- **Query.** The service selects a page with `ORDER BY` on a unique key, `LIMIT` and `OFFSET`, and counts the items in a separate query with the same filter.
- **Field removal.** A field of a proto message is deleted only together with reserving its number and its name.

## Alternatives

- **Keyset tokens.** A page costs the same at any depth, and items added or removed meanwhile do not shift it. But the pages have no numbers and cannot be opened directly. It stays the right choice for lists that programs read to the end and for large or fast-growing ones.
- **Keyset tokens in both directions.** They give a previous page, but still no page number, total or readable link.
- **The total from a window function** (`count(*) OVER ()`) in the page query. One query, but it returns no rows, and so no total, for a page after the last one.
- **A new version of the API** (`v2`) instead of deleting fields. The web apps in this repository are the only clients and move first, so a second version would only add code.

## Consequences

- The database reads and skips all items before the page, and counts all items on every request. This is acceptable for a catalog of this size; a list that outgrows it needs another decision.
- Items added or removed while someone browses shift the pages, so an item can appear twice or be missed. The count and the page are separate queries and can differ in the same way.
