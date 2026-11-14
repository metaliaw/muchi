# The Traffic We Do Not Pay For

**English** · [Español](browser-traffic.es.md)

September 2026 · the pattern, not the trick

MUCHI queries other people's stores to exist. Every query costs queue time,
bandwidth, a running instance and, above all, another visit a store receives
from us. The cost is the entire chain, beyond Google's bill — Cloud Run
scales to zero.

Some queries can go directly from the buyer's browser without passing
through us. This document explains when moving them there is worthwhile,
what makes it possible and where we draw the line.

## The Three Wallets

Someone pays for every request in MUCHI:

| Who | Cost | Example |
| --- | --- | --- |
| Us | Instance, queue, our IP facing the store | Looking up prices across twenty sources |
| The Browser | Nothing on our side; an open tab and the visitor's connection | Fetching a card image |
| Nobody | The data was already there | Rereading a saved search |

The third is best, which is why the latest search is saved in `localStorage`:
reloading does not send anyone back to the stores. When data does not yet
exist, the choice is between the first two.

## Why the Architecture Allows It

The frontend and BFF travel in one image under one origin. That was done
for the token — carrying it in the frontend would publish it — and also
means the browser need not ask us for something it can fetch itself.

The other side decides what the browser can reach. A store sending
`Access-Control-Allow-Origin` declares its data public and readable from
other pages. It is a door the store opened.

Where that door is closed, we do not enter. A fetch made in `no-cors` mode
returns an opaque response: no readable body, status or headers. A web page
cannot work around that. The stock confirmation document lists the four
platforms where attempts hit that boundary.

## What Already Travels through the Browser

This pattern was already present in the repository before it had a name:

- Offer images. `offer.image` is a store CDN URL placed directly in an
  `<img>`. It never passes through us. A hundred-card search loads a hundred
  images without costing us a byte.
- Card art. The BFF requests only the Scryfall record; the browser fetches
  the image from Scryfall's CDN.
- AdSense. Google serves the script and ad to the browser. We send only an
  identifier.
- Stock confirmation. The latest addition, and the only one deliberately
  chosen for this reason: the browser reads Shopify stores'
  `/products/<handle>.js` and sends us only the answer. The full explanation
  is in [Why Stock Reverification Is Optional](optional-reverification.md).

## The Rule

Move a request to the browser when all four conditions hold:

1. The store opened access. There is CORS, an `<img>`, or a `<script>` its
   owner publishes for that purpose. No proxy or workaround.
2. Someone requested it. A tap, rather than a loop. An automatic request
   turns the buyer's tab into a robot they never switched on.
3. It has a limit. `browser_check_limit` per card, stopping at the first yes.
   Without a cap, a hundred-card list sends five hundred requests from
   someone's home.
4. It serves the person making it. The query answers that person's question
   at that moment. We do not collect data for ourselves.

The fourth condition separates this from using visitors as a scraping
fleet. Someone pressing "Confirm stock" wants to know whether the card is
available; saving us a visit is a consequence. If we ever ask the browser
to fetch something useful only to us, it has become a different pattern.

## What We Measured

A real Sol Ring search returned 201 offers from 18 hosts:

- The browser can reach one in five offers: the Shopify ones.
- Stopping at the first yes took one query and half a second to move the
  crown from a sold-out offer to a confirmed one.
- Without stopping, it would take 82. The limit matters more than the reach.

## What We Do Not Do

- Bypass bot challenges. `cartasmagicsur.cl` returns `429` to every client
  except a JavaScript-enabled browser. A real browser could pass it. We do
  not use it for that: the store's door applies to us too. Its offer stays
  `unknown`.
- Query community profiles. Sellers in scry's marketplace are platform
  users, not stores. Their offers are already excluded at the source;
  checking stock would visit a person's page when they never opened a
  storefront for us.
- Store aging data without its age. Confirmed stock returns with a
  timestamp and expires automatically. Saving a bare yes would turn a
  saving into a lie.
- Invent a no. Closed CORS, a failed network or invalid JSON returns null.
  Reporting sold out when nobody said so is worse than not knowing.

## Where Else It Could Apply

- An offer's live price. Shopify's same JSON includes the price. Confirming
  it has not changed costs the same as checking stock; an outdated price
  is another way for a purchase to fail.
- WooCommerce, if stores open access. Its store API already serves
  `is_in_stock` as JSON; only a header is missing. That covers about 2,400
  catalog offers. We must request that change from the stores.

## What Remains Open

- Measure how often confirmation changes anything. If almost none move the
  crown, the button costs attention without providing certainty.
- Decide whether the pattern needs a visible notice. Today the person
  pressing the button does not know their browser will contact five
  stores. It is little traffic and serves them, but explaining it costs
  only a line.
