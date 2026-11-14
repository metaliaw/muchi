# 🐱 MUCHI.cl

**English** · [Español](README.es.md)

MUCHI helps you find Magic cards and compare store offers. Search for one
card or paste a complete list to calculate a proposed purchase in CLP,
including shipping costs.

The MUCHI API performs searches and retains their results. This React 19
frontend displays progress, offers and the cart.

To look behind the screen, explore
[MUCHI's Architecture](docs/architecture.md), its public decisions and
ways to contribute.

> 📚 **This repository is meant to be read as well as run.** Every MUCHI
> decision has a document explaining its reasons, including decisions that
> went wrong. If you came to learn, start with the
> [Development Diaries](#development-diaries) and return to the code afterward.

## Search for Cards

1. Enter a card name or paste a list with quantities.
2. Press **Buscar** (search). Offers appear as the search progresses.
3. Review results and open **Carrito en CLP** (cart in CLP) to compare the purchase.

The cart does not buy yet: it allocates your list across stores and gives
you their links. A notice at the top says purchasing is still under
construction and links to the repository so you can tell us what you saw.
`MUCHI_CART_READY=1` removes that notice when purchasing is ready: one
environment line, without an interface deployment.

Each search accepts 1–100 entries, with 1–99 copies per entry. These are
the limits of a Commander deck rather than a configurable preference:

```text
1 Sol Ring
4 Lightning Bolt
2 Counterspell
```

You can cancel an active search or resume it through its link or identifier.
**Búsquedas Recientes** (recent searches) reopens searches visited during
the session without submitting them again, and saves their links so you can
recover them in another session while the API still retains those results.

Agents can also start searches and read offers through MCP. See
[MCP for Agents](docs/mcp.md) to connect a compatible client.

### Read the Table

The table opens sorted from cheapest to most expensive, mixing all cards
in the list. Each currency has its own sorted block. Click any column
heading to reorder. Prices use Chilean formatting, `1.791`, with decimal
places only if an offer includes them.

The **Tratamiento** (treatment) column summarizes each offer's finish,
language and condition. The API usually returns null for those fields,
so they are also read from the variant text and store title. With no clue,
the column stays empty; no label is invented.

The **Stock** column says `No confirmado` (unconfirmed) when the source
publishes no inventory: aggregators index prices, not stock. It does not
mean sold out, and those offers still enter the cart.

The **Sospechoso** (suspicious) column explains why MUCHI distrusts a price,
using words instead of the API's code. It stays empty without an alert.
The cart excludes those offers.

The cart also leaves out sold-out offers and converts to pesos when needed.
Unknown stock is not confirmed availability; check the store's offer before
buying.

### While the Search Runs

While a search is pending, state and offers are polled every 3 seconds.
Each request waits at most 10 seconds before timing out. Both numbers live in
[`bff/config/api.defaults.yaml`](bff/config/api.defaults.yaml), adjustable through
`MUCHI_API_POLL_SECONDS` and `MUCHI_API_TIMEOUT_SECONDS`. The frontend reads
them from `/api/config` at startup, so the interval displayed matches the
one used by its timer.

Automatic polling stops after final results. If fetching results fails,
the received state is retained and the request retried. An expired or
rejected search stops retries and lets you create another.

The polling interval does not limit search duration. The local API queries
stores sequentially and saves offers after each card; store pagination
can leave progress at `0 of 1` for several minutes. The last received state's
time lets you check that the connection remains active.

If submission fails, **Reintentar Envío** (retry submission) retains the
request and its idempotency key to avoid creating another search for the
same attempt.

## Getting Listed on MUCHI

MUCHI has no registration form. Everything shown here arrived because
someone requested it and someone connected it. The path begins with a
conversation:

- 🐙 [Project Issues](https://github.com/metaliaw/muchi/issues) are preferred:
  the discussion stays written and anyone can read it later.
- 📸 [Instagram](https://www.instagram.com/muchi_tgc) or
  🎵 [TikTok](https://www.tiktok.com/@muchi_tgc), if you prefer those channels.

Never send passwords or tokens in a request. If integration requires a
credential, coordinate through a private channel with read-only access
to the inventory you want to share.

### If You Have a Store

You can propose adding inventory through:

- Moxfield lists: share list links, available quantities and your pricing method.
- Your website: share a catalog or stock API address, including prices,
  availability and purchase links.

See [How to Share Your Store's Stock](share-store-stock.md) for what to
prepare and how to request integration. Connection happens in the MUCHI
API; publishing a link does not automatically add a store.

### If You Sell Cards Individually

You do not need a store. If you sell spare cards and keep them in a public
Moxfield list, option 1 of the guide works for you too. MUCHI needs a list
readable without your session, with quantities, prices and a way to contact
you to buy.

The same expectations apply: say whether quantities are actual stock or
reference-list contents, keep them current and mark sold-out cards. An
offer that no longer exists costs the person who follows it. If you sell
only occasionally and cannot update regularly, say so beforehand.

### If You Want MUCHI to Support Another Game

MUCHI currently searches Magic cards, but the frontend never hardcoded
that game list: it requests `GET /api/supported-games` and renders the
response. Adding a game is API work — sources, names and editions — and
the API also lives in this repository.

Open an issue describing the game and, especially, where people buy it
in Chile: stores or lists already selling those cards. A game without
sources returns empty searches, so that information matters more than
the request itself. If you also sell that game, mention it: a new game
arriving with its first source already has something to show.

## Advertising and Support

The search panel keeps one advertising space during and after a search.
One in four searches shows the promoted store; the other three show a
responsive Google AdSense unit. Selection depends on the search ID and
stays stable across polls.

Set `MUCHI_ADSENSE_CLIENT` and `MUCHI_ADSENSE_SLOT` to AdSense's public
identifiers. If missing, MUCHI shows an internal promotion. The promoted
store uses `MUCHI_SPONSOR_NAME`, `MUCHI_SPONSOR_TEXT` and `MUCHI_SPONSOR_URL`.

## The MUCHI Dollar

Some stores publish their own exchange rate, and the API converts with it
before returning the offer. When an offer arrives in dollars without that
reference, MUCHI uses the MUCHI Dollar: one public, visible value.

```yaml
# config/rates.defaults.yaml
muchi_dolar: 1000
```

**It is a commercial exchange rate, not the market dollar rate.** It covers
the cost of bringing in the card and the margin of the intermediaries who
will make the purchase when MUCHI buys. It moves when those costs change,
and is visible because buyers deserve to know the number used to convert
the price.

It no longer appears in the cart's interface: shown beside shipping and
the total, it read like part of shipping instead of a currency conversion,
so the display came out until it can sit next to a dollar price instead.
The conversion still applies the same. It can be changed in that file or
with `MUCHI_RATES_MUCHI_DOLAR`, and the cart's API response still reports
the value it used, even while the interface stays quiet about it. Offers
in other currencies keep their original value and are excluded from the
cart: without a declared rate, MUCHI invents none.

> 🚧 We are still deciding how to operate it. What it is has been settled:
> a visible commercial rate including cost and margin. What remains open
> is how often to review it, who changes it and on what signal, whether
> one value covers all stores, and what happens to a saved search when
> the number changes later. Today it is one fixed value, edited manually:
> the simplest working option while we decide. If you are learning from
> this pattern, that is its actual state. The value used is always the
> one the cart's response reports for that cart.
> Part of this uncertainty depends on something that has yet to happen:
> [When MUCHI Buys](docs/when-muchi-buys.md).

## We Are Working toward Purchasing

Today MUCHI leaves you at the store's door: you compare, build a cart and
make the purchase yourself, once per store. We want MUCHI to buy for you:
choose once, pay once and receive the cards together.

The plan is to automate purchasing with agents that complete each store's
checkout instead of a person repeating it twelve times. We are still
examining implementation and costs. No agent is running and there is no
date to promise.

This directly relates to the [MUCHI Dollar](#the-muchi-dollar), which
already includes the margin of intermediaries who will buy when MUCHI does.
Today they are people, and their part of the cost could change with an
agent. If it changes, we must decide whether the MUCHI Dollar falls or
the purchasing cost becomes its own visible charge, separate from the rate.

📄 [When MUCHI Buys](docs/when-muchi-buys.md) explains the unresolved cost per
purchase, partial purchases, payments and store relationships, how today's
total is built and which component would be added.

## Run the Project

You need Python with `venv` and access to a MUCHI API instance. Copy
[.env.example](bff/.env.example) to `bff/.env` and configure:

```dotenv
MUCHI_ENV=development
MUCHI_API_URL=http://127.0.0.1:8081
MUCHI_API_TOKEN=your-security-token
```

`MUCHI_API_URL` accepts the base URL with or without `/v1`. The security
token is required and sent as `Authorization: Bearer <MUCHI_API_TOKEN>`.
Configure it on the frontend server; never publish it in the repository or
links. The local client and its response shapes are documented in the
[API integration guide](docs/api/README.md).

On Linux or macOS:

```bash
./start-web.sh   # BFF on :8000, Frontend at http://127.0.0.1:5174
```

The API uses two processes in a local environment: `serve` receives requests
and `work` processes them. Both are part of this repository. The frontend
token must match the API token. A search stuck in `queued` needs an available
worker. See the [repository evolution note](docs/repository-evolution.md) for
the history of this codebase.

For production, choose `MUCHI_ENV=production` and configure the URL and
token in the deployment environment.

### The Token

`./get-secret.sh` downloads the current token from Secret Manager and
writes it to `.env`. It is for local development; Cloud Run mounts it
automatically in the Cloud.

The API deployment owns creation and versioning of this secret. Rotation
reaches the worker, API and this frontend; a second rotator here could become
stale. The local integration is described in the
[API guide](docs/api/README.md).

## The React Frontend

The frontend is React 19, served by a FastAPI BFF that keeps the security
token and makes decisions on its behalf.

In production, Cloud Run serves the BFF and retains a frontend copy.
Firebase Hosting publishes static files and forwards dynamic routes to
the same service. One script deploys both in that order:

```bash
./deploy.sh
```

The [Migration note](docs/web-migration.md) explains the boundary
between `frontend` and `bff/server` and the BFF routes. It also records the
move from Vue to React and why it was made.

## Configuration and Architecture

The frontend loads configuration in this order:

1. [Connection defaults](bff/config/api.defaults.yaml).
2. `bff/config/api.development.yaml` or `bff/config/api.production.yaml`, according
   to `MUCHI_ENV`.
3. `MUCHI_API_TIMEOUT_SECONDS` and `MUCHI_API_POLL_SECONDS`, if defined.

Times must be positive and finite; defaults are a 3-second interval and
10-second timeout. Search limits — a hundred entries, ninety-nine copies —
come from the Commander format rather than configuration. The frontend
reads them from `/api/config` and displays them beside the form, keeping
the number in one place. Configuration files use YAML; credentials are
injected separately.

MUCHI's phrases, including greetings and help, live in
[constants/phrases.yaml](bff/constants/phrases.yaml). `bff/muchi/mtg/phrases.py`
loads that content and generates bubbles and hearts; `messaging.py`
only decides message priority.

The API receives the list through `POST /v1/searches`. The frontend polls
state and results, retaining the visible search and received offers in
the session. Search persistence belongs to the API.

The frontend no longer uses SQLite or indexes stores directly. The current
specification does not include price history, manual indexing, card
search by rules text or Commander recommendations. Legacy adapters and
defaults remaining in this repository are not connected to the current
Flow. Existing SQLite files are neither deleted nor imported.

## Tests

With your virtual environment active:

```bash
pip install -r bff/requirements-dev.txt
PYTHONPATH=bff python -m pytest -q bff/tests
```

The regular suite tests the HTTP client and interface with mocked services,
without connecting to the API. For real integration, start the API,
configure `bff/.env` and run:

```bash
MUCHI_API_INTEGRATION=1 PYTHONPATH=bff python -m pytest bff/tests/test_muchi_api_integration.py
```

To test Sol Ring from the frontend through real offers, with the worker
running — this may take several minutes:

```bash
MUCHI_API_INTEGRATION=1 MUCHI_API_SEARCH_INTEGRATION=1 PYTHONPATH=bff python -m pytest -q bff/tests/test_muchi_api_integration.py
```

Add `MUCHI_API_SEARCH_ID` to verify an existing search.

## Development Diaries

MUCHI is written for others to read. Every document explains a decision,
its reasons and, where relevant, the assumption that failed.

This index links every document in `docs/` in English, in the order suggested
for someone who came to learn. The Spanish index is at
[Diarios de desarrollo](README.es.md#diarios-de-desarrollo).

### Start Here

| Document | What you learn |
| --- | --- |
| 🏛️ [MUCHI BFF Architecture](docs/architecture.md) | The frontend/BFF boundary, request flow, security, presentation rules and deployment. |
| 🧭 [Repository Evolution](docs/repository-evolution.md) | From two repositories, one of them private, to a single source of work. |
| 🤖 [MCP for Agents](docs/mcp.md) | Connect an agent to start searches and read offers. |
| 🚪 [BFF Entry Points](docs/bff/README.md) | One explanation and reason for every public BFF route. |
| 🪟 [The Frontend and Its Boundary](docs/web-migration.md) | What the frontend renders and how it is deployed with the BFF. |
| 🐱 [How MUCHI Speaks](docs/how-muchi-speaks.md) | Phrase catalog, bubble precedence, three notice channels, sprite sheet and reduced motion. |
| 🧩 [Sprite Lab](docs/muchi-sprite-lab.html) | Interactive sprite previews, states, sheets and animation examples. Open the HTML in a browser. |
| 📦 [Sealed Products](docs/sealed-product.md) | Catalog selection, measured defaults, box photos and misleading empty results. |
| 📜 [API Integration](docs/api/README.md) | Client code, response shapes, runtime settings and the API boundary. |

### Decisions Still Open

- 💵 [The MUCHI Dollar](#the-muchi-dollar): a public commercial rate whose
  definition is settled but whose operation remains open. A number
  converting other people's prices deserves an explanation even while
  decisions are unfinished.
- 🛒 [When MUCHI Buys](docs/when-muchi-buys.md): the plan for automated agent
  purchases, implementation and costs under consideration, and their
  relationship to the MUCHI Dollar and cart costing. A plan without a date.
- 🧾 [Reported Purchases](docs/reported-purchases.md): what the cart does today —
  it takes you to each store's cart and writes down the order number you bring back.

### Decisions in Detail

- 📦 [The Stock Request](docs/api/stock-order.md): rounds containing each
  card type's cheapest candidate in one request, so cost grows with
  uncertainty rather than list length. The BFF retains the route and
  `stock_check_limit` (currently 3). The frontend calls it at the end,
  including what the browser has already confirmed.
- ⚖️ [Why Stock Reverification Is Optional](docs/optional-reverification.md):
  the load of revisiting stores for every cheap offer, why that pass
  cannot be mandatory, and how the buyer's browser covers one in five.
- 🌐 [The Traffic We Do Not Pay For](docs/browser-traffic.md): who
  pays for each request, when it moves to the browser, and the boundary
  between using open access and treating visitors as a scraping fleet.
- 🔍 [Search Findings](docs/search-findings.md): assumptions broken
  when searches returned different cards rather than printings, their
  fixes and remaining questions across the API and BFF boundary.
- 📣 [Advertising, End to End](docs/advertising.md): identifiers, the path
  to the first ad, Google's review requirements and troubleshooting.
- 🌍 [Two Languages, the Words Kept Outside](docs/internationalization.md): how the
  site speaks Spanish and English with its sentences in catalogs outside the
  code, how the language reaches the server and what is not translated.
- 📍 [The Location That Never Leaves the Browser](docs/location-privacy.md): how
  "Near me" sorts offers with a point only the browser holds, what that
  guarantees and what it does not cover.

### Getting Your Offers onto MUCHI

- 🏪 [Share a Store's Stock](share-store-stock.md): what to prepare and how
  to request integration, including sellers without a store.
- 🙋 [Getting Listed on MUCHI](#getting-listed-on-muchi): stores, individual
  sellers and new games, and where to request each.

## License

MUCHI is free software under the
[GNU Affero General Public License v3.0 or later](LICENSE).

You may use, read, modify and redistribute it. Affero adds the condition
relevant here: anyone operating MUCHI — or a modified version — as a
network service must offer its source code to the people using it.
Improved forks are welcome; closed hosted forks are not.

That is why MUCHI displays **Ver el código** (view the code) on its own
screen: the source offer required by section 13 points to this repository.

```text
Copyright (C) 2026 MUCHI

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as published
by the Free Software Foundation, either version 3 of the License, or
(at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
GNU Affero General Public License for more details.

You should have received a copy of the GNU Affero General Public License
along with this program. If not, see <https://www.gnu.org/licenses/>.
```

## The Harness and Manifesto

This repository is written with
[Dove Canon](https://github.com/cangrejometralleta/dove-canon), my shared
development harness and its manifesto. Its
[Presentation](https://github.com/cangrejometralleta/dove-canon/blob/main/docs/presentation.en.md)
tells where those ideas come from.
