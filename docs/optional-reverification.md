# Why Stock Reverification Is Optional

**English** · [Español](optional-reverification.es.md)

September 2026 · `deploy.next` branch, expanded September 20

## The Load Chain

A search for 50 cards queries sources once per card. Up to that point,
load grows with the list as expected.

Reverification (`verify_stock`) adds a second pass: for every cheap offer
found, the service visits the store again to confirm stock remains
available. The chain becomes:

```text
1 Search = N Price queries + M Stock queries
           (one per Card)    (one per candidate Offer)
```

M has no limit proportional to N: a common card available cheaply at twenty
stores generates twenty extra visits. A Commander deck — a hundred cards,
repeated lands — is exactly the case that rechecks most.

## The Effect on the System

- Searches take longer to finish. The user watches a stalled progress bar
  while the service checks stock that may no longer matter: the cart only
  takes the cheapest per store.
- Stores receive twice the traffic. We are guests in their catalogs;
  doubling visits for fleeting certainty creates a debt someone will notice.
- Certainty expires immediately. Stock confirmed at 21:00 can sell out at
  21:01. Reverification buys minutes of certainty with minutes of waiting.

## The Incident That Made It Visible

The frontend fell back to *retry submission* without results. The failure chain:

1. The BFF took too long — reverification inflates every cycle — and ended
   with a 5xx.
2. The client marked the failure as retriable and retained the submission.
3. Without `searchId`, polling never started; only the button remained.

Retrying is a symptom. Each retry resends the whole search; if load caused
the failure, it adds more load. An overloaded system that keeps retrying
gets in its own way.

## The Decision

`MUCHI_VERIFY_STOCK` defaults to off. The cart trusts the price seen on the
first pass, like any comparator. Consistently, while the flag is off, no
offer declares stock: without certainty, it shows no badge, neither
"In stock" nor "Unconfirmed".

Enable it with one environment line (`MUCHI_VERIFY_STOCK=1`), without a
deploy. It is reserved for times when certainty matters more than load,
such as a large overnight sale where stock changes every minute.

## The Pass We Do Not Pay For

Load was the argument. Nobody said stock confirmation was unnecessary;
we said we could not pay for that second pass within the search cycle.

There is another path. A Shopify store serves its catalog at
`/products/<handle>.js` with `Access-Control-Allow-Origin: *`. The buyer's
browser reads it directly: it does not use our IP, does not enter the search
cycle, and happens once when someone presses the button. Waiting, duplicate
traffic and fleeting certainty are addressed in different ways.

### How Far It Reaches

Measured against offers saved in `data/precios.db`, the browser reaches
one in five. The remainder still depend on the service:

| Platform | Offers | From the browser |
| --- | --- | --- |
| Shopify | ~1,880 | Yes — public JSON with open CORS |
| WooCommerce | ~2,440 | No — store API responds without `Allow-Origin` |
| scry.cl (marketplace) | ~2,050 | No — `consultar_stock` requires a CSRF cookie |
| Jumpseller | ~580 | No — no public product JSON |
| Custom | ~2,010 | No |

WooCommerce is the most frustrating: the data is served and complete;
only a header outside our control is missing. A known store adding it
would unlock more offers than all the Shopify coverage gained so far.

### The Boundary

The frontend investigates; the server awards the crown.

```text
Browser → /products/<handle>.js          (reachable Stores)
        → POST /api/searches/{id}/stock {"checks": [...]}
Server  → asks the Service               (only for what is missing)
        → crown_checked_offers          (the Crown, as always)
```

The browser asks about what will be bought: offers with selected copies,
initially placed where allocation recommends them. If nothing is selected,
it asks about the cheapest offers, the ones someone would buy anyway.
It proceeds cheapest first and stops at the first yes: everything further
up costs more. `browser_check_limit` — currently 5 — caps each card, so a
hundred-card list makes a hundred queries when the cheapest has stock,
and five hundred only when none respond.

`answer_stock` takes known results and starts rounds there. An offer the
browser confirmed is not checked elsewhere; an offer absent from the plan
is discarded — the browser reports on this search, not the entire catalog.
A confirmation still counts beyond `stock_check_limit`, which limits our
visits, rather than eligibility for the crown. `bff/server/presenter.py` still
decides who gets the cheapest marker under the same rules as
[The Stock Request](api/stock-order.md). That decision stays on the
server; the frontend does not recommend.

`GET` still exists and follows the same path without prior knowledge.

### Data Is Saved with Its Timestamp

Confirmation survives a reload with the time the store supplied it.
It returns only while fresh under `stock_fresh_seconds`, currently 600 in
[`bff/config/offers.defaults.yaml`](../bff/config/offers.defaults.yaml).
After that limit, nothing returns and the button reappears.

Ten minutes covers building a cart and returning within a shopping session;
nobody carries today's certainty into tomorrow. The displayed age is that
of the oldest confirmation. Showing the newest would imply freshness that
half the rows lack.

The latest search is saved to avoid visiting stores again, because
yesterday's price still informs. Stock is saved to tell us when to ask
again. Keeping it without a timestamp would preserve an "available" that
ages into a lie.

## What Remains

- `MUCHI_VERIFY_STOCK` remains off for the same reasons. This confirms
  afterward, on request; it does not reverify during the search.
- Retry retains its idempotency key, so resubmission does not duplicate
  searches. That behavior stays intact.
- The network error now explains what happened ("the request did not reach
  the service") instead of showing a silent `TypeError`.
- The frontend detects changes in each cycle (`stateChanges`), leaving a
  path toward partial deltas without requiring anything new from the network.
- Still open: measure how often cheap Shopify offers actually change stock.
  Ten minutes is a judgment, not a measurement.
- `cartasmagicsur.cl` still cannot be checked: Vercel returns `429` to
  non-browser clients and provides no `Allow-Origin`, so the buyer's browser
  cannot reach it either. Only another store's confirmation displaces it.
