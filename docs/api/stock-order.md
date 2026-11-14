# Check Stock before Awarding the Crown

**English** · [Español](stock-order.es.md)

September 2026 · the conversation between the BFF and the API

## Why We Ask

The frontend crowns the cheapest offer for each card. A low price for a
sold-out card sends someone on a wasted visit to the store. Before awarding
the crown, MUCHI asks again — from cheapest to most expensive — until a
store confirms that it has the card.

Store requests belong on the API side: the worker already knows how to talk
to each provider, with its adapter and timeout. Repeating that logic in the
BFF would publish it twice and duplicate the traffic stores receive from us.
The BFF therefore visits nothing: it decides whom to ask and in what order.

## The Contract

```text
POST /v1/searches/{search_id}/stock
{"offers": ["offer-1", "offer-2"]}
```

```text
200
{"offers": [
  {"id": "offer-1", "stock_status": "unavailable", "stock_quantity": 0},
  {"id": "offer-2", "stock_status": "available",   "stock_quantity": 3}
]}
```

- `id` is the same `id` the offer carries in `/searches/{id}/results`. A
  caller-selected URL is rejected with 404: this is not a proxy.
- `stock_quantity` is optional. Missing means the store does not disclose it;
  zero means we asked and none remain. MUCHI displays these states
  differently. Shopify says whether a variant is sold, not how many remain;
  Jumpseller does count.
- A store that does not respond returns `unknown`, rather than an error: the
  caller moves to the next offer instead of losing the entire search.

## The Three Answers and the Crown

| The store says | MUCHI understands | The crown |
| --- | --- | --- |
| `available` | It has the card | Keeps it, and the round ends |
| `unavailable` or zero units | It does not have the card | Goes to the next offer |
| `unknown` | It does not disclose availability | Remains a fallback; asking continues |

Uncertainty does not close the round. Between a cheap unknown and an
expensive yes, the yes wins: the recommendation exists so someone can buy.
A card that never arrives is not a cheap purchase. An unknown wins only
when nobody confirms; a card whose stores all said no receives no crown.

## The Limit

`/api/searches/{id}/stock` asks in rounds: the first candidate for each card
type travels in one request, and only types without confirmation proceed to
the next round. Cost grows with uncertainty, rather than list length.
`stock_check_limit` — currently 3, in
[`bff/config/offers.defaults.yaml`](../../bff/config/offers.defaults.yaml) — caps it.

We do not ask about an already sold-out offer, one without conversion to
pesos — it cannot compete for the crown — or one the API did not give an
`id`. Nor do we ask about one the browser already confirmed: `POST` on the
same route accepts `{"checks": [{"offer_id": "...", "available": true}]}`
and starts the rounds there. A store that answered the buyer need not answer
us too. `GET` follows the same path with no prior knowledge.

A tap checks one offer only. Selecting an offer in the list confirms that
store alone. When the browser can reach it — Shopify, with open CORS — the
question never reaches us: it travels as `checks` with `ask=false`. When it
cannot — a store read from Moxfield lists, a catalog that serves no JSON —
the same `POST` accepts `{"checks": [], "asking": ["<offer_id>"]}` and we
ask, with `plan` narrowed to that offer. Without that restriction, the tap
received no answer or cost an entire round.

The limit governs the question, not the crown. There are two lists:
`ranking` — all viable offers for each card, cheapest first — decides who
competes, and `plan` — its first `stock_check_limit` entries — decides whom
we visit. A browser-confirmed offer competes even in ninth place, because
confirming it cost us no visit. Confusing those lists awards the crown to
the cheapest unknown despite a confirmed yes further down, exactly what
happened with `cartasmagicsur.cl`.

## What Remains beyond Reach

A store behind a bot challenge cannot be checked. `cartasmagicsur.cl`
returns `429` with `x-vercel-mitigated: challenge` to any client other than
a JavaScript-enabled browser, and scry.cl — which indexes it — publishes no
stock. That offer remains `unknown`, which is why the rule above exists:
otherwise the cheapest unknown would keep the crown without confirmation.

This differs from [`verify_stock`](../optional-reverification.md), which
rechecks every candidate offer during a search and defaults to off because
of its load. Here we ask at the end, one at a time, only while no offer has
confirmed. That document also explains which offers the browser can reach
itself and how long its confirmations last.
