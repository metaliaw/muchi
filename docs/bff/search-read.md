# Search Reading Joins State and a Result Page

**English** · [Español](search-read.es.md)

`GET /api/searches/{search_id}` gives the browser one polling response with
search state, a page of results, and a continuation cursor. The BFF shapes
offers, stock labels, currency ordering and visible cart recommendations so
React does not reproduce business presentation rules.

The `after` cursor bounds each read as a search grows. The `match` option tells
the presenter how to group related card names; it does not alter persisted API
results. The browser can stop polling on terminal states and retain its last
valid response when a later read fails.

If the API has expired the search, the BFF responds with `410 Gone` and the
`search_expired` code. React clears the identifier and MUCHI explains the
expiration without showing a technical rejection or retrying. State may
include `expires_at`; when the API provides it, the browser discards an
expired search before requesting its results.

Each offer row also carries the [store dollar](../store-dollar.md): `ck_usd`,
`ck_date`, `store_dollar`, `store_dollar_level` and `store_dollar_caveat`. The presenter computes them
once, against the MUCHI Dollar read from configuration on every response, so the
browser and the MCP agree. The first four are `null` together when there is no certain
Card Kingdom price; the caveat says when the copy is not near mint or not in English.

The route is implemented by [`read_search`](../../bff/server/main.py) and
[`presenter.py`](../../bff/server/presenter.py).
