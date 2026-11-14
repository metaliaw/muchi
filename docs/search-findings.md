# Search Findings

**English** · [Español](search-findings.es.md)

MUCHI displayed a list of offers and crowned the cheapest. That worked
while every search returned one card and its printings, the only thing
the API provided.

When the API learned `match=includes`, a search began returning different
cards: "Kuriboh" also finds Winged Kuriboh, Linkuriboh and Token: Kuriboh.
Four unwritten assumptions fell apart; until then, they had been true.

The fifth finding was discovered along the way.

All five live at the boundary between the browser and the BFF, and each is
kept here, beside the code it affects. The
[API integration guide](api/README.md) points to the client code and response
shapes maintained on this side.

## Where Each Decision Lives

`bff/server/presenter.py` decides, and `frontend/src/shared/search.js` is its twin across
the boundary. The BFF sends one page per cycle and the frontend accumulates
them, so the same decision is written twice. Four of these five findings
touched both twins.

```text
API response            card_key · faults · offers
        │
        ▼
bff/server/presenter.py  groups by Card type, crowns, builds the Cart
        │  one Page per Cycle
        ▼
frontend/src/shared/search.js   accumulates Pages and rebuilds the Summary
        │
        ▼
components/OfferList     renders, does not decide
```

## The Findings

| ID | Finding | Status |
| --- | --- | --- |
| F1 | One "cheapest" for the entire page | Closed `a1bc9d8` |
| F2 | The cart bought the wrong card | Closed `a1bc9d8` |
| F3 | Grouping by text splits one card into several | Closed `57e571e` |
| F4 | Nobody knew a store was missing | Closed `b972a65` |
| F5 | The copied contract was 130 lines behind | Closed `03a4d92` |

### F1. One "Cheapest" for the Entire Page

`order_offers` said it in its docstring: "opens by price, cheapest first,
mixing all cards." And `pick_cheapest` crowned one offer for the whole response.

```text
 100 CLP  Linkuriboh        🐾 cheapest
 300 CLP  Winged Kuriboh
 900 CLP  Kuriboh           ← what was requested
```

Comparing Linkuriboh's price with Kuriboh's says nothing: they are different
cards. Each card type crowns its own offer, and the view separates types
with headings when more than one appears.

Card type depends on mode. In `exact`, the type is the requested card:
its printings are the same card and compete. In `includes`, each title is
a type. This is one rule expressed in domain language.

### F2. The Cart Bought the Wrong Card

`build_cart` grouped by the requested name and admitted every offer for the
item. With derivatives present, the optimizer bought the cheaper derivative.

```text
before the fix  total 4700   1× Winged Kuriboh LV9   ✗
after the fix   total 5000   1× Kuriboh              ✓
```

Derivatives are for browsing, not buying three copies of. In `includes`,
the cart returns to the requested card by filtering with `names_same_card`,
the twin of `offer.MatchesCard`.

That is a third twin and the only one crossing the API boundary: it repeats
a rule the API already applies. It exists because the cart must narrow
what a broad search returned.

### F3. Grouping by Text Splits One Card into Several

`read_card_type` lowercased the title and used it as the card identity.
The frontend used text to answer a question only the API could answer,
because the API knows the matching rules.

```text
Winged Kuriboh                                     ┐
LDS3-EN100 “Winged Kuriboh” Common Effect Monster  ├→ three Groups
Winged Kuriboh (PUR)                               ┘
```

Each source writes titles differently. Grouping by that text split a card
into as many groups as spellings, each with its own "cheapest" — effectively none.

The API now sends `card_key` and answers once. The frontend reads it and
falls back to the title when empty, which is what an older API version
returns: both sides cannot always be deployed together.

### F4. Nobody Knew a Store Was Missing

The API already reported failed sources, but the frontend ignored them.
A search missing a store arrived as `found` with its offers and looked complete.

```text
⚠ Kuriboh: could not query v3.netdecker.cl; its offers are missing.
```

The view did not change. `notices` already existed and rendered with its
notice styling; only its contents were missing. That is the best possible
outcome for a change like this.

The frontend keeps the source name and discards the reason. The reason
includes the response body; a store under maintenance returns an HTML page.
That belongs in the log. Searchers only need to know this price was compared
against one fewer store. The test requires that `<!doctype` never appear
in visible text.

### F5. The Copied Contract Was 130 Lines Behind

`docs/api/openapi.yaml` stated on its first line that it was a synchronized
copy of the API contract. It lacked `/supported-games`, results pagination, `match`,
`card_key`, `faults` and `SourceFault`, and still required `stores_only`
after that field had disappeared.

A copy aging silently misleads its reader into believing it is the contract.
The full source was once copied, then that copy and the Bruno collection were
removed. The local API client and its consumed shapes are now documented in
[API Integration](api/README.md).

## What Remains Open

1. The frontend has no JS test runner. `frontend/src/shared/search.js` is the twin of
   `bff/server/presenter.py`, but only Python is tested. Nothing prevents the
   twins from drifting; three copies of the matching rule drifted that
   way in the API without a test noticing.
2. `deploy.sh` runs neither `pytest` nor the frontend build. Both must be
   invoked manually before deployment.
3. No view was inspected in a browser. The mode selector, group headings
   and failed-source notice were verified through API requests against
   both deployed services and through tests, without viewing the page.
4. The cart repeats an API rule (`names_same_card`). If matching changes
   there but not here, the cart silently starts buying differently.

## What This Round Taught Us about Method

- Change the twins together or separate them. Every finding touching
  `presenter.py` also touched `search.js` in the same round.
- Test through mutation. Every fix has a case that fails if reverted:
  without the cheapest offer per type, Linkuriboh wins; without the cart
  filter, Linkuriboh is purchased.
- Deploy the consumer before the contract. When removing `stores_only`,
  the frontend stopped sending it and was deployed first. The API uses
  `DisallowUnknownFields`; reversing the order would return `400` for
  every search.
