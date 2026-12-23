# How MUCHI's Public MCP Works and How to Use It

**English** · [Español](mcp.es.md)

MUCHI exposes its card and sealed-product search engine through the **Model Context Protocol (MCP)** over **Streamable HTTP**. Any compatible chatbot, IDE, or script can start searches and read store offers without opening the web UI or holding `MUCHI_API_TOKEN`.

---

## 1. How It Works Internally

The MCP server runs inside the FastAPI BFF ([main.py](../bff/server/main.py), mounted at `/mcp`) and is defined in [mcp.py](../bff/server/mcp.py). It shares the exact same domain rules, decklist parser, and CLP presentation logic used by the React frontend ([presenter.py](../bff/server/presenter.py)).

### Transport: Stateless Streamable HTTP + SSE

`mcp_app` is configured with two deliberate Cloud Run settings:

- **`stateless_http=True`**: every `POST /mcp/` call is self-contained and holds no in-memory session affinity. Cloud Run can scale to zero or route consecutive tool calls across different instances safely.
- **`json_response=False` (SSE)**: responses stream as `text/event-stream`, enabling live `notifications/progress` messages while the server waits for search progress.

### Search Lifecycle and Cooperative Waiting (`wait_seconds`)

MUCHI searches run asynchronously: the Go API enqueues work in Cloud Tasks while background workers query stores. To keep agents from burning LLM turns on rapid polling loops—without risking HTTP timeouts on large decklists—[mcp.py](../bff/server/mcp.py) implements **bounded cooperative waiting** (`wait_until_done`):

```mermaid
sequenceDiagram
    actor Agent as Agent / MCP Client
    participant MCP as BFF MCP (/mcp/)
    participant API as Go API (muchi-serve-api)
    participant Worker as Worker + Stores

    Agent->>MCP: POST /mcp/ · tools/call search_cards (decklist)
    MCP->>API: POST /v1/searches (Bearer MUCHI_API_TOKEN)
    API-->>Worker: Enqueue async search task
    API-->>MCP: SearchState (queued / running)
    MCP-->>Agent: { search_id, state }

    Agent->>MCP: POST /mcp/ · tools/call get_search_results<br/>(search_id, wait_seconds=15, progressToken)
    loop Every 1.5 s until done=true or wait_seconds (0–30 s) elapses
        MCP->>API: GET /v1/searches/{id} (asyncio.to_thread)
        API-->>MCP: SearchState (processed / total, current_card)
        MCP-->>Agent: SSE notifications/progress (when progressToken set)
    end
    MCP->>API: GET /v1/searches/{id}/results?after=0
    API-->>MCP: Items and offer snapshots
    MCP-->>Agent: SSE final result (state, items, CLP offers, cursor, has_more)
```

- **Small searches (1–5 cards)**: a single `get_search_results` call (default `15` s wait, configurable up to `30` s) typically returns `state.done: true` with final offers in one round-trip.
- **Large decklists (up to 100 cards)**: if `wait_seconds` expires first, the tool cleanly returns partial progress (`done: false`, `processed`, `current_card`) well below MCP client timeouts (~60 s) and Cloud Run's `120 s` request timeout. The agent simply calls `get_search_results` again with the same `search_id`.
- **Non-blocking event loop**: synchronous HTTP calls to the Go API execute inside `asyncio.to_thread(...)`, and polling intervals use `await asyncio.sleep(...)`.

---

## 2. How to Connect and Use It

### A. From a Chatbot or IDE (Claude, ChatGPT, Cursor, VS Code)

Add a remote MCP server in your client's settings:

| Field | Value |
| --- | --- |
| Name | `MUCHI` |
| Transport | `Streamable HTTP` |
| Public URL | `https://muchitcg.cl/mcp` (or `https://muchi-507614.web.app/mcp`) |
| Local URL | `http://127.0.0.1:8000/mcp` (after starting the BFF per [README.md](../README.md)) |
| Authentication | None (`MUCHI_API_TOKEN` stays server-side only) |

Once connected, confirm that `search_cards` and `get_search_results` appear.

The URL works with or without the trailing slash: `/mcp` and `/mcp/` serve the same server. The BFF rewrites the path instead of redirecting, because many MCP clients do not follow a `307` on a `POST`.

**Prompt example for single cards:**

```text
Search MUCHI for these Magic cards:
1 Sol Ring
4 Lightning Bolt
2 Counterspell
Wait until the search finishes, collect every page, and sort by ascending
price. Return store, CLP price, stock, and link.
```

**Prompt example for sealed product:**

```text
Search MUCHI for sealed product matching "Foundations Play Booster".
Wait for final results and sort by ascending price.
```

### B. From Python Using the Official `mcp` SDK

The BFF environment ([requirements-web.txt](../bff/requirements-web.txt)) includes the official `Streamable HTTP` client:

```python
import asyncio
import json
from mcp import ClientSession
from mcp.client.streamable_http import streamable_http_client

MCP_URL = "https://muchitcg.cl/mcp"


async def main():
    async with streamable_http_client(MCP_URL) as (read, write):
        async with ClientSession(read, write) as session:
            await session.initialize()

            started = await session.call_tool(
                "search_cards",
                {"decklist": "1 Sol Ring", "game": "magic", "match": "exact", "kind": "single"},
            )
            search_id = json.loads(started.content[0].text)["search_id"]

            while True:
                reply = await session.call_tool(
                    "get_search_results",
                    {"search_id": search_id, "wait_seconds": 20, "sort_by": "price_asc"},
                )
                page = json.loads(reply.content[0].text)
                if page["state"]["done"]:
                    print(f"Offers found: {len(page['offers'])}")
                    break


asyncio.run(main())
```

### C. Direct HTTP JSON-RPC 2.0 (`curl`)

Over SSE `Streamable HTTP`, every `POST /mcp` request must include `Accept: application/json, text/event-stream`:

```sh
# 1. Initialize and verify server info
curl -sS -N https://muchitcg.cl/mcp \
  -H "Content-Type: application/json" \
  -H "Accept: application/json, text/event-stream" \
  -d '{
    "jsonrpc": "2.0",
    "id": 1,
    "method": "initialize",
    "params": {
      "protocolVersion": "2025-03-26",
      "capabilities": {},
      "clientInfo": {"name": "curl-test", "version": "1.0"}
    }
  }'

# 2. Start a search
curl -sS -N https://muchitcg.cl/mcp \
  -H "Content-Type: application/json" \
  -H "Accept: application/json, text/event-stream" \
  -d '{
    "jsonrpc": "2.0",
    "id": 2,
    "method": "tools/call",
    "params": {
      "name": "search_cards",
      "arguments": {"decklist": "1 Sol Ring", "game": "magic"}
    }
  }'

# 3. Wait for results with live SSE progress (replace SEARCH_ID)
curl -sS -N https://muchitcg.cl/mcp \
  -H "Content-Type: application/json" \
  -H "Accept: application/json, text/event-stream" \
  -d '{
    "jsonrpc": "2.0",
    "id": 3,
    "method": "tools/call",
    "params": {
      "name": "get_search_results",
      "arguments": {"search_id": "SEARCH_ID", "wait_seconds": 20, "sort_by": "price_asc"},
      "_meta": {"progressToken": "p-1"}
    }
  }'
```

---

## 3. Tool Reference

### `search_cards`

Validates the decklist, creates a persisted search in the MUCHI API, and returns `{ "search_id": "...", "state": { ... } }`.

| Argument | Type | Default | Description |
| --- | --- | --- | --- |
| `decklist` | text | — | One entry per line (`4 Sol Ring` or `Sol Ring`), `1` to `20,000` characters. |
| `game` | text | `"magic"` | Game key supported by the MUCHI API (`1–50` characters). |
| `match` | `"exact"` \| `"includes"` | `"exact"` | Exact name match or inclusive match across name variants. |
| `kind` | `"single"` \| `"sealed"` | `"single"` | Single cards or sealed products. |
| `wait_seconds` | integer | `0` | Optional server-side wait (`0–30` s) before returning initial state. |

**Decklist rules**: accepts `1–100` entries with quantities `1–99`. Unparseable lines return a tool error (`isError: true`) naming the offending lines rather than silently dropping them.

### `get_search_results`

Waits cooperatively while a search is active and returns the current state, up to 50 list entries, and a flat list of CLP-converted offers.

| Argument | Type | Default | Description |
| --- | --- | --- | --- |
| `search_id` | text | — | Identifier returned by `search_cards` (validated with `is_valid_resource_id`). |
| `after` | integer | `0` | Pagination cursor (`>= 0`); `0` for the first page. |
| `match` | `"exact"` \| `"includes"` | `"exact"` | Must match the mode used when creating the search. |
| `sort_by` | `"price_asc"` \| `"price_desc"` \| `"dollar_asc"` \| `"dollar_desc"` | `"price_asc"` | Sort within each `card_type` by `price_clp` or by `store_dollar` (`dollar_asc` puts the offer closest to Card Kingdom's price first). Offers without the value appear last. |
| `comparable_only` | boolean | `false` | Keep only offers with a store dollar that compare the same copy as Card Kingdom (no `store_dollar_caveat`). |
| `max_store_dollar` | integer | — | Keep only offers whose `store_dollar` is at most this value (`> 0`). Offers without a store dollar are dropped. |
| `in_stock` | boolean | `false` | Keep only offers with stock available. |
| `compact` | boolean | `true` | Rows carry only what decides a purchase (see below). With `false`, rows are the complete ones the web view draws. |
| `limit` | integer | `20` | Most offers per `card_type` (`1–200`), after filtering and sorting. `summary.truncated` says whether more matched. |
| `wait_seconds` | integer | `15` | Maximum seconds (`0–30` s) the server waits while `state.done` is `false`. |

**Pagination and mapping**:
- Each offer includes `item_position` linking it back to its entry in `items`, along with store, original currency/price, `price_clp`, stock label, URL, and suspicious-price flags.
- Magic offers priced in CLP can also carry the [store dollar](store-dollar.md): `ck_usd` (Card Kingdom's price for the same print and finish), `ck_date` (the day of that data), `store_dollar` (pesos per Card Kingdom dollar the store applies) and `store_dollar_level` (`"above"`, `"below"` or `"equal"` against the current MUCHI Dollar). The first four are `null` together when MUCHI has no certain Card Kingdom price. `store_dollar_caveat` adds `"condition"`, `"language"` or `"both"` when the copy is not near mint or not in English (Card Kingdom's price is for a near-mint English copy), so the real store dollar is higher than `store_dollar`; it is `null` when the copy compares like for like.
- Filters apply first, then the sort, then `limit`. A compact row keeps `offer_id`, `card_label`, `card_type`, `item_position`, `best`, `store`, `amount`, `currency`, `price_clp`, `url`, `treatment`, `language`, `edition`, `finish`, `stock_status`, `stock_quantity` and the five Card Kingdom fields; `image`, `pills`, `metadata`, `locations` and the rest are left to the web view.
- `summary` follows the filters and answers the store dollar question without reading every row: `offers` and `stores` (what matched), `lowest_clp`, `returned` and `truncated` (what `limit` kept), `comparable_offers` (matches with a store dollar and no caveat), `store_dollar_median` and `best_store_dollar` (the lowest comparable one: `offer_id`, `store`, `card_label`, `store_dollar`, `amount`, `currency`, `url`; both `null` when nothing compares) and `offers_without_ck` (matches with no Card Kingdom price).
- When `has_more` is `true`, pass the returned `cursor` as `after` (with `wait_seconds: 0` once `done` is `true`) to read subsequent pages.
- MCP never receives user geolocation: it sorts by price or store dollar, not proximity.

---

## 4. Security, Limits, and Verification

- **Search and read only**: MCP does not expose cart links, order reporting, or webhooks.
- **Server-side secret isolation**: `MUCHI_API_TOKEN` never leaves `muchi-web`.
- **Host and Origin protection (`TransportSecuritySettings`)**: [mcp.py](../bff/server/mcp.py) enables DNS-rebinding protection and restricts traffic to `MCP_HOSTS` (`muchitcg.cl`, `muchi-507614.web.app`, the Cloud Run service host, and `localhost`/`127.0.0.1`) and `MCP_ORIGINS`. Unknown `Host` headers receive `421` and foreign `Origin` headers receive `403`.
- **Input validation**: `is_valid_resource_id` in [search.py](../bff/muchi/mtg/search.py) blocks reserved or malformed `search_id` values at the edge, and the Go API enforces `readCardName` against XSS/SQLi payloads (`400`, surfaced as `isError: true` in MCP without `5xx`).
- **Per-IP and per-instance spike arrest**: [spike_arrest.py](../bff/server/spike_arrest.py) enforces bounded token-bucket limits on `/mcp/` traffic (`429` with `Retry-After`) and a stricter search-creation quota on `search_cards` to prevent queue flooding.
- **Running MCP tests**:
  - Fast unit contract suite (handshake, `Host`/`Origin` enforcement, SSE progress events, partial timeout, invalid inputs): [test_mcp.py](../bff/tests/test_mcp.py) via `./test.sh` or `test.cmd`.
  - Live black-box QA suite: MCP section of [bff_check.py](../tools/qa/bff_check.py) via `./qa.sh bff` or `qa.cmd bff`.
