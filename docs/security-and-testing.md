# Security and Testing Patterns in MUCHI

**English** · [Español](security-and-testing.es.md)

MUCHI applies defense in depth across two HTTP service layers—the public BFF + MCP server (`bff/`) and the backend Go API (`backend/`)—aligned with the [OWASP API Security Top 10](https://owasp.org/API-Security/) and opposing builder/QA verification.

## Trust Boundaries

```mermaid
flowchart LR
    browser([Browser / SPA])
    agent([MCP Agent])
    webhook([WooCommerce Store])

    subgraph public["Public Edge · muchi-web"]
        bff["FastAPI BFF + SPA<br/>bff/server/main.py"]
        mcp["MCP Streamable HTTP<br/>bff/server/mcp.py"]
    end

    subgraph core["Authenticated API · muchi-serve-api"]
        api["Go HTTP API<br/>backend/internal/handler"]
        worker["Cloud Tasks Worker<br/>muchi-process-search"]
        db[("Firestore<br/>searches & snapshots")]
    end

    upstream["External Sources<br/>Scryfall & Stores"]

    browser -->|"Public JSON / HTML"| bff
    agent -->|"Host / Origin allowlist"| mcp
    bff -->|"Bearer MUCHI_API_TOKEN<br/>server-side only"| api
    webhook -->|"HMAC X-WC-Webhook-Signature"| api
    api --> worker --> db
    api -->|"Read/write state"| db
    api -->|"Escaped queries &<br/>bounded 45s fan-out"| upstream
```

## Control Matrix

| Risk / OWASP Area | BFF Edge (`bff/`) | Backend API (`backend/`) | Verified By |
| --- | --- | --- | --- |
| Broken Auth & Privilege Split (`API1` / `API2` / `API5`) | Keeps `MUCHI_API_TOKEN` in server memory; `/api/config` omits secrets; MCP host/origin allowlist | `subtle.ConstantTimeCompare` (`401` fail-closed); separate `MUCHI_ADMIN_TOKEN`; HMAC webhooks | `qa.sh owasp`, `qa.sh bff` |
| Injection & Schema Abuse (`API8`) | Pydantic `ConfigDict(extra="forbid")`; `require_resource_id`; `SearchInvalid` `400` passthrough; AdSense `ca-pub-\d+` check | `1 MiB` limit + `DisallowUnknownFields()`; `readResourceID`; `readCardName` sanitization; `regexp.QuoteMeta` | Go fuzzers, `qa.sh fuzz`, `qa.sh bff` |
| Server-Side Request Forgery (`API7`) | No arbitrary fetch endpoints exposed to callers | `/stock` and `/checkout` resolve server-stored `offer_id` snapshots only | `qa.sh owasp` |
| Surface & Data Exposure (`API3` / `API9`) | `/api/docs` & `/api/openapi.json` disabled when `MUCHI_ENV=production`; `SecurityHeaders` middleware | `hardenHeaders`; `validRequestID`; opaque `500` with `incident_id`; CORS disabled (`405`) | `qa.sh owasp`, `qa.sh bff` |
| Availability, Spike Arrest & Upstream Amplification (`API4` / `API10`) | `SpikeArrestMiddleware` per-IP & instance token buckets (`429` + `Retry-After`) across `/api/*` and MCP `search_cards`; Cloud Run `maxScale=4` | Three-tier `SpikeArrest` (general, heavy search/offers/stock, webhook); Cloud Run `maxScale=5` (`concurrency=20`); Cloud Tasks `1/s` dispatch cap; circuit breaker ignores `400`/`404`/`429`; `45s` fan-out cap | `test.cmd`, `backend/build.cmd`, `qa.sh spec` |

## 1. Trust Boundaries, Authentication, and Privilege Separation

- **Constant-time token checks (`authenticateToken`)**: bearer tokens use `subtle.ConstantTimeCompare` and fail closed (`401 unauthorized`) when empty in [handler.go](../backend/internal/handler/handler.go).
- **Caller vs. admin token isolation**:
  - `MUCHI_API_TOKEN` authorizes BFF (`muchi-web`) calls across search, card, store, and order routes.
  - `MUCHI_ADMIN_TOKEN` exclusively guards `POST /v1/stores/{store_id}/inventory/refresh` in [inventory_api.go](../backend/internal/handler/inventory_api.go); an ordinary caller token returns `401`.
- **HMAC-verified external webhooks**: `POST /v1/webhooks/woocommerce/{domain}/orders` verifies `X-WC-Webhook-Signature` against `MUCHI_ORDER_WEBHOOK_SECRET` in [order_webhooks.go](../backend/internal/handler/order_webhooks.go) before decoding payloads.
- **BFF trust boundary & MCP guardrails**:
  - `MUCHI_API_TOKEN` lives only in the `muchi-web` server runtime and is never sent to browsers (checked on `/api/config`).
  - [mcp.py](../bff/server/mcp.py) enforces `MCP_HOSTS` and `MCP_ORIGINS` allowlists via transport security settings.
  - Permissive CORS is disabled on the backend API (`OPTIONS` returns `405` without `Access-Control-Allow-Origin`).
- **GCP isolation path**: for stricter service-to-service enforcement in Cloud Run, prefer Cloud Run IAM + OIDC service-account authentication (keeping external HMAC webhooks on a separate public ingress) rather than spoofable `Origin` headers or dynamic Cloud Run egress IPs.

## 2. Edge Input Validation, Injection Defense, and SSRF

| Boundary | Rule | Implementation |
| --- | --- | --- |
| Request payloads | Reject oversized bodies (`1 MiB` on Go API & webhooks), trailing tokens (`ensureEOF`), and unknown fields | `ConfigDict(extra="forbid")` in [main.py](../bff/server/main.py); `decodeJSON` in Go |
| Path IDs (`search_id`, `order_id`) | Reject empty IDs, `/`, `.`, `..`, `__*__`, and values over 1500 bytes (plus whitespace/lengths >128 in BFF) with `400` before Firestore lookup | `require_resource_id` in [main.py](../bff/server/main.py); `readResourceID` in [search_api.go](../backend/internal/handler/search_api.go) |
| Card names & search queries | Require valid UTF-8 `<= 200` bytes; trim outer whitespace; reject ASCII controls, `<`, `>`, `;`, `` ` ``, `\`, `--`, `/*`, `*/`, and quote + `=` with `400` while preserving TCG punctuation (`'`, `//`, `()`, `+`, `?`, `!`, `:`, Unicode, emoji) | `readCardName` in [validation.go](../backend/internal/search/validation.go) |
| Upstream regex queries | Escape regex metacharacters and `/` before querying Scryfall autocomplete | `regexp.QuoteMeta` in [autocomplete.go](../backend/internal/sources/scryfall/autocomplete.go) |
| Server-rendered HTML tokens | Restrict runtime AdSense client injection in `write_index` to `ca-pub-\d+` | `write_index` in [main.py](../bff/server/main.py) |
| Outbound store lookups (SSRF) | Never fetch caller-supplied URLs; `/searches/{id}/stock` and `/checkout` resolve server-issued `offer_id` snapshots stored in Firestore | `stock` / `checkout` handlers |

To prevent the BFF from swallowing validation errors as missing resources, `SearchProvider.request_reply` in [client.py](../bff/muchi/api/client.py) raises `SearchInvalid` ([ports.py](../bff/muchi/mtg/ports.py)) on upstream HTTP `400`—preserving `400` to the caller—and reserves `SearchExpired` for `404` and `410`.

## 3. Response Hardening and Resilience

- **Defensive response headers**: both `SecurityHeaders` ASGI middleware in [main.py](../bff/server/main.py) and `hardenHeaders` in the Go API set `X-Content-Type-Options: nosniff`, `X-Frame-Options: DENY`, `Referrer-Policy: no-referrer`, and `Cache-Control: no-store` on `/api/` and backend responses.
- **Production docs & SPA API isolation**: `/api/docs` and `/api/openapi.json` return `404` in [main.py](../bff/server/main.py) whenever `MUCHI_ENV=production`, and `resolve_spa_response` ensures unknown `/api/*` routes return `404` instead of falling back to SPA `index.html`.
- **`X-Request-ID` sanitization (`validRequestID`)**: inbound values must match `[A-Za-z0-9_.-:]` up to 128 bytes; invalid values are replaced with a generated `req_<timestamp>` so logs and responses never reflect raw HTML or header injections.
- **Opaque internal errors (`writeErrorDescription`)**: unexpected faults return `500 internal_error` with `request_id` and `incident_id`, omitting stack traces or Firestore/upstream details.
- **Circuit breaker isolation (`updateSource` & `AnsweredMissing`)**: in [client.go](../backend/internal/sources/fetch/client.go) and [source_store.go](../backend/internal/repositories/source_store.go), upstream `400`, `404`, and `429` responses never increment `ConsecutiveFailures`, keeping malformed user inputs or fuzz traffic from tripping Scryfall or store circuit breakers.
- **Bounded offer fan-out**: `findCardOffers` in [card_api.go](../backend/internal/handler/card_api.go) applies a `45s` context deadline with `maxConcurrentSources = 4`, returning partial offers alongside explicit `faults`.
- **Multi-layer spike arrest & scaling ceilings**:
  - **Hard infrastructure caps**: Cloud Run caps `muchi-web` at `max-instances=4` ([cloudbuild.yaml](../cloudbuild.yaml)) and `muchi-serve-api` / `muchi-process-search` at `MAX_INSTANCES=5` with `API_CONCURRENCY=20` ([deploy.env](../backend/config/deploy.env)), while Cloud Tasks queue `muchi-searches` caps worker dispatches at `1/s` (`maxConcurrentDispatches=2`).
  - **BFF + MCP token-bucket limiter**: [spike_arrest.py](../bff/server/spike_arrest.py) enforces bounded-LRU (`4096` keys) per-IP and per-instance token buckets on `/api/*` and `/mcp/` (stricter quota on `POST /api/searches`, `/stock`, `/orders/links`, and MCP `search_cards`), returning `429` with `Retry-After` before traffic reaches Firestore or Cloud Tasks.
  - **Go API 3-tier spike arrest**: [spike_arrest.go](../backend/internal/handler/spike_arrest.go) enforces separate per-instance buckets for authenticated traffic, heavy queue/fan-out operations (`createSearch`, `findCardOffers`, `checkStock`), and public WooCommerce webhooks (`429 rate_limited`).

## 4. Layered Verification Strategy (Builder + Adversarial QA)

| Layer | Entrypoint | What It Verifies |
| --- | --- | --- |
| 1. Local unit & build gates | `./test.sh` / `test.cmd`; `backend/build.sh` / `backend/build.cmd` | Python BFF unit/contract tests (`pytest`), React Vitest suite, `gofmt` (CRLF-safe), `go vet`, OpenAPI validation, and Go unit tests |
| 2. Native Go fuzzing | `go test -fuzz=...` | Corpus & property fuzzing via `FuzzValidateCreateAndCardName` ([search/fuzz_test.go](../backend/internal/search/fuzz_test.go)) and `FuzzSearchAndCardHandlers` ([handler/fuzz_test.go](../backend/internal/handler/fuzz_test.go)) |
| 3. Live API contract QA | `./qa.sh spec` / `qa.cmd spec` | End-to-end [openapi.yaml](../backend/openapi.yaml) flow with real chained IDs (`POST /searches` → replay → `409` → worker → `results` → `GET /offers/{id}` → `stock` → `checkout` → `cancel` `409`), cards, stores, health, and webhooks without creating real orders |
| 4. Seeded API fuzz & OWASP | `./qa.sh fuzz --seed 20261217`; `./qa.sh owasp` | Reproducible JSON/schema/path/regex/Unicode mutations (asserting zero `5xx` and valid `Error` envelopes) plus `401` enforcement, admin token isolation, CORS, `>1 MiB` limits, header injection, and SSRF checks |
| 5. Live BFF & MCP black-box QA | `./qa.sh bff` / `qa.cmd bff` | Security headers, `/api/config` secret non-exposure, production doc suppression (`MUCHI_ENV=production`), `extra="forbid"`, `SearchInvalid` `400` injection rejections, path ID validation, BFF search flow, and `/mcp/` Streamable HTTP + origin/wait checks via [bff_check.py](../tools/qa/bff_check.py) |

Run all suites from the repository root via [tools/qa/run.py](../tools/qa/run.py):

```sh
MUCHI_API_URL=https://muchi-serve-api-c2ce6c7oga-rj.a.run.app/v1 \
MUCHI_BFF_URL=https://muchi-web-c2ce6c7oga-rj.a.run.app \
./qa.sh all
```

```powershell
$env:MUCHI_API_URL="https://muchi-serve-api-c2ce6c7oga-rj.a.run.app/v1"
$env:MUCHI_BFF_URL="https://muchi-web-c2ce6c7oga-rj.a.run.app"
.\qa.cmd all
```
