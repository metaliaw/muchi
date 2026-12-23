# The Store Dollar Compares an Offer with Card Kingdom

**English** · [Español](store-dollar.es.md)

Card Kingdom (CK) is the reference price list for Magic. Many Chilean stores keep
the dollar price CK publishes and earn their margin by inflating the dollar they
convert with. MUCHI shows that inflated dollar next to the price of every Magic
offer it can compare:

```text
store dollar = offer price in CLP ÷ Card Kingdom price in USD
```

An offer of CLP 5,000 for a card CK sells at US$ 4.00 shows `≈ $1,250 / USD CK`.
The store converts at 1,250 pesos per dollar.

## How to read it

The store dollar is a reference, not a price. It tells you how much margin a store
puts on the same card, which makes stores comparable even when they sell different
prints or conditions at different prices.

It is colored against the **MUCHI Dollar** (`muchi_dolar` in
[`bff/config/rates.defaults.yaml`](../bff/config/rates.defaults.yaml)), read from
configuration on every response, so if the MUCHI Dollar changes the colors follow:

| Store dollar | Level | Shown as |
| --- | --- | --- |
| More than the MUCHI Dollar | `above` | red, ▲ |
| Less than the MUCHI Dollar | `below` | green, ▼ |
| The same | `equal` | neutral, no arrow |

The comparison is made on the rounded number you see. The arrow and the tooltip
repeat the level in words, so color is never the only signal.

Neither dollar follows the market dollar. The
[MUCHI Dollar](../README.md#the-muchi-dollar) is what MUCHI charges to bring a card
in; the store dollar is what a store charges to sell it. Comparing the two says
whether a store is above or below MUCHI's own rate, not whether either is "fair".

## What it compares, and what it does not

- **CK's retail price for a near-mint copy in English.** Stores also sell played
  copies and other languages at lower prices, so a low store dollar can reflect
  condition, not generosity. When the offer is not near mint or not in English, the
  badge ends in an asterisk (*), has a dashed border, and its note says so: the
  real store dollar is higher than the number shown. An offer that does not state
  its condition or language is compared as near mint in English.
- **The same print and finish.** A foil offer is compared with CK's foil price and
  an etched offer with its etched price. A card with no CK price for that finish
  shows nothing.
- **Magic offers in CLP only.** Other games and offers in other currencies show
  nothing.

## When MUCHI shows nothing

A wrong CK price is worse than none, so MUCHI shows the store dollar only when:

- the print behind the offer is certain: the store's title names an edition and a
  collector number the print list confirms, or the edition holds a single print of
  that card;
- CK data exists for that print and finish; and
- the data is at most seven days old. Data of the last days is shown with its date
  in the tooltip.

Until the first successful refresh after a deployment, no offer shows it.

## Where the data comes from

CK's own price list answers automated clients with a Cloudflare challenge, which
MUCHI does not bypass. [MTGJSON](https://mtgjson.com) republishes CK's retail prices
every day (about 06:15 UTC) under the MIT License, and joins its own ids to
Scryfall ids. MUCHI is grateful for that work, and the data is up to a day behind CK.

A daily job (`muchi-api ck-prices`, run by Cloud Scheduler at 06:45 UTC) downloads
two MTGJSON files, joins them, and stores `Scryfall id → CK USD` in 256 small
Firestore documents (`ck_prices`) plus one meta document (`ck_prices_meta`). Offers
carry only the Scryfall id of their print; the price is read when the offer leaves
the API, so the 24-hour offer cache never freezes it. A failed refresh keeps the
previous data. See [deployment](../backend/docs/operations/deployment.md#card-kingdom-prices).

## Where you can see it

- The web view, beside each price, with a sort by store dollar.
- The [MCP](mcp.md) and the BFF results: `ck_usd`, `ck_date`, `store_dollar` and
  `store_dollar_level` on each offer, all `null` together when there is no certain
  CK price, plus `store_dollar_caveat` (`condition`, `language`, `both` or `null`). The API exposes `ck_usd` and `ck_date` (see
  [`openapi.yaml`](../backend/openapi.yaml)).
