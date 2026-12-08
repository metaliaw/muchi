# MUCHI test map

[Español](tests.es.md) · How they run in CI: [ci.md](ci.md)

MUCHI has about 640 automated tests across the four levels of the pyramid.

| Level | Layer | Tool | Tests | Line coverage |
| --- | --- | --- | ---: | ---: |
| Unit and integration | Backend (Go) | `go test` | 238 + 35 optional | ~60% |
| Unit and integration | BFF (Python) | `pytest` | 243 + 3 optional | ~93% |
| Unit | Frontend (React) | Vitest | 89 | ~61% |
| End-to-end | Whole site | Playwright | 5 scenarios × 2 devices | — |
| Performance | BFF | k6 | 1 ramped journey, 8 SLA thresholds | — |

**Optional** tests skip themselves when what they need is missing: a Firestore
emulator, a real store or credentials. CI never depends on outside services.
Coverage is from December 2026; CI recomputes it on every run and posts it in
the "Test report" job summary.

## Categories

| Category | What it looks for |
| --- | --- |
| **Unit** | One function or type, isolated, with fixed data. |
| **Contract** | That a response has the agreed shape: fields, types, HTTP codes. |
| **Integration** | Two real pieces working together: an HTTP client and a test server, a repository and its store. |
| **External integration (optional)** | The same against a real service: stores, Firestore, Google Cloud. |
| **Regression** | A bug that already happened and must not return. |
| **Security** | No leaked tokens, no foreign URLs accepted, credentials validated. |
| **End-to-end** | The site in a real browser, end to end. |

## Backend (Go)

| Area | Files | Tests | Category | Covers |
| --- | --- | ---: | --- | --- |
| HTTP API | `internal/handler` | 41 | Contract, security | Search, stock, cart and checkout routes; token auth; order webhooks; the API matching `openapi.yaml`. |
| Search service | `internal/search` | 30 | Unit, regression | Building and advancing a search, request fingerprints, the worker and parallel stock checks. |
| Domain model | `internal/model` | 22 | Unit | Offers, card keys, accents, price comparison. |
| Store connectors | `internal/stores/*` | 69 | Integration, optional | Shopify, WooCommerce, Jumpseller, PrestaShop, Moxfield: catalog, stock, shipping quotes, orders. `live_test` hits the real store. |
| Aggregators and catalog | `internal/aggregators`, `internal/catalog`, `internal/cardmetadata` | 31 | Integration, optional | Price sources, supported games, card images and names. `*_probe_test` probes real services. |
| Persistence | `internal/db`, `internal/repositories` | 35 | Integration, optional | Storing searches, orders and offers; per-source pacing. Firestore tests need its emulator. |
| Operations | `internal/sweep`, `internal/taskqueue`, `internal/orders`, `internal/application` | 15 | Unit | Expired search cleanup, task queue, order release. |
| Startup and config | `cmd/muchi-api`, `function_test.go`, `internal/config`, `internal/gcp`, `internal/hosting`, `internal/errorhandler`, `internal/source` | 30 | Unit, security | Starting with the right config, failing clearly without it, hiding internals in errors. |

## BFF (Python)

Counts are test functions; several run with multiple inputs (`parametrize`), which is why a run reports 246.

| File | Tests | Category | Covers |
| --- | ---: | --- | --- |
| `test_web_api.py` | 88 | Contract, security | The `/api/*` routes the front uses: searches, sorted offers with the cheapest marked, cart with converted dollars, limits, errors, and the token never reaching the browser. |
| `test_search_api.py` | 32 | Integration | The client that talks to the Go API: retries, cursors, expired or rejected searches. |
| `test_muchi.py` | 27 | Unit | Reading decklists, quantities and names. |
| `test_phrases.py`, `test_words.py`, `test_accents.py`, `test_treatment.py` | 25 | Unit | What Muchi says in Spanish and English, complete copy catalogs, accent handling. |
| `test_settings.py` | 5 | Unit, security | The server requires environment, URL and token, and rejects URLs with credentials. |
| `test_muchi_api_integration.py` | 3 | External integration (optional) | Against a running Go API; skipped without it. |

## Frontend (React, Vitest)

| File | Tests | Category | Covers |
| --- | ---: | --- | --- |
| `search.test.js` | 25 | Unit | A search's browser cycle: polling, progress, resume, cancel. |
| `stock.test.js` | 18 | Unit | In-browser stock checks and which offers get asked again. |
| `words.test.js`, `names.test.js`, `lines.test.js` | 27 | Unit | Copy per language, card names, reading list lines. |
| `nearby.test.js`, `purchase.test.js`, `sleep.test.js` | 14 | Unit | Nearby stores, purchase flow, when Muchi falls asleep. |
| `speaks.test.jsx`, `adsense.test.js` | 5 | Component unit | Muchi speaking in the mounted component; no ad without config. |

## End-to-end (Playwright)

Desktop Chromium and a Pixel 7, against the real BFF with a fake API behind it
(see [ci.md](ci.md)).

| Scenario | Category | Ensures |
| --- | --- | --- |
| Home page loads the games | E2E, contract | The front shows the games the API names. |
| A search shows the offers | E2E | Type, search, see results, cheapest marked, card without offers flagged. |
| An out-of-range quantity is rejected | E2E, regression | The BFF validates and the front explains why without searching. |
| Language switches with ES / EN | E2E | Copy changes live. |
| Dark mode is remembered | E2E | The choice survives a reload (desktop only). |

## Performance (k6)

One ramped user journey (10 then 25 virtual users, one minute) against the BFF
with the fake API. Details in [ci.md](ci.md).

| Threshold | Category | Ensures |
| --- | --- | --- |
| HTTP errors < 1% | Performance | The BFF does not fail under load. |
| Checks > 99% | Performance, contract | Under load, answers stay correct, not just fast. |
| p95 per endpoint (300 and 500 ms) | Performance | Each route meets its own SLA. |
| Global p95 and p99 | Performance | The latency tail does not blow up. |

## Where to grow

- **Front:** React components have the lowest coverage; the cart flow has no
  E2E yet.
- **Backend:** store connectors lean on optional tests; a test server per store
  would raise coverage without touching real stores.
- **Load:** k6 measures the BFF with the fake API; a run against an
  environment with the real Go API would cover the whole system.
