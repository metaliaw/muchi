# Security and Testing Patterns in MUCHI

This document summarizes the security controls and verification strategy applied across the MUCHI API (`backend/`), aligned with the [OWASP API Security Top 10](https://owasp.org/API-Security/) and opposing dev/QA verification.

## 1. Authentication and Privilege Separation

- **Constant-time token checks (`authenticateToken`)**: bearer tokens are compared with `subtle.ConstantTimeCompare` and fail closed (`401 unauthorized`) when empty in [handler.go](../backend/internal/handler/handler.go).
- **Caller vs. admin token isolation**:
  - `MUCHI_API_TOKEN` authorizes BFF (`muchi-web`) traffic across search, card, store, and order routes.
  - `MUCHI_ADMIN_TOKEN` exclusively guards `POST /v1/stores/{store_id}/inventory/refresh` in [inventory_api.go](../backend/internal/handler/inventory_api.go); an ordinary caller token receives `401`.
- **HMAC-verified external webhooks**: `POST /v1/webhooks/woocommerce/{domain}/orders` verifies `X-WC-Webhook-Signature` against `MUCHI_ORDER_WEBHOOK_SECRET` in [order_webhooks.go](../backend/internal/handler/order_webhooks.go) before decoding payloads.
- **BFF trust boundary**: `MUCHI_API_TOKEN` lives only in the `muchi-web` server runtime and is never exposed to browsers. Permissive CORS is disabled (`OPTIONS` returns `405` without `Access-Control-Allow-Origin`). For stronger service-to-service isolation in GCP, Cloud Run IAM + OIDC service-account authentication (with external webhooks kept on a separate HMAC-protected endpoint) is preferred over spoofable `Origin` headers or dynamic Cloud Run egress IPs.

## 2. Input Validation, Injection Defense, and SSRF

- **Strict JSON decoding**: `decodeJSON` bounds payloads to `1 MiB` (`io.LimitReader`), enables `DisallowUnknownFields()`, and enforces a single JSON document (`ensureEOF`). Webhook reads are likewise capped at `1 MiB`.
- **Path ID edge validation (`readResourceID`)**: in [search_api.go](../backend/internal/handler/search_api.go), `search_id` and `order_id` are validated before hitting Firestore (rejecting blank values, `/`, `.`, `..`, `__*__`, and IDs over 1500 bytes with `400 invalid_request`).
- **Card name sanitization (`readCardName`)**: in [validation.go](../backend/internal/search/validation.go), shared across metadata, autocomplete, canonical resolution, live offer search, and search creation:
  - Trims outer whitespace and requires valid UTF-8 up to 200 bytes.
  - Rejects ASCII control characters, `<`, `>`, `;`, `` ` ``, `\`, SQL comments (`--`, `/*`, `*/`), and quote + `=` patterns with `400` before querying external catalogs or store sources.
  - Preserves legitimate TCG punctuation (`'`, `//`, `()`, `+`, `?`, `!`, `:`, Unicode, and emoji).
  - External regex queries (`autocomplete.go`) also escape metacharacters via `regexp.QuoteMeta` plus `/` escaping.
- **SSRF prevention**: `/searches/{id}/stock` and `/searches/{id}/checkout` never fetch caller-supplied URLs; they look up server-issued `offer_id` snapshots stored in Firestore.

## 3. Response Hardening and Resilience

- **Defensive response headers (`hardenHeaders`)**: every API response sets `X-Content-Type-Options: nosniff`, `X-Frame-Options: DENY`, `Cache-Control: no-store`, and `Referrer-Policy: no-referrer`.
- **`X-Request-ID` sanitization (`validRequestID`)**: inbound `X-Request-ID` values are accepted only when matching `[A-Za-z0-9_.-:]` up to 128 bytes; invalid or injection-like values are replaced with a generated `req_<timestamp>`.
- **Opaque internal errors (`writeErrorDescription`)**: unexpected failures return `500 internal_error` with `request_id` and `incident_id`, keeping internal storage and upstream errors out of HTTP bodies.
- **Circuit breaker isolation (`updateSource` & `AnsweredMissing`)**: in [client.go](../backend/internal/sources/fetch/client.go) and [source_store.go](../backend/internal/repositories/source_store.go), HTTP `400`, `404`, and `429` upstream answers never increment `ConsecutiveFailures`, preventing caller typos or fuzz inputs from tripping Scryfall or store circuit breakers.
- **Bounded offer fan-out**: `findCardOffers` in [card_api.go](../backend/internal/handler/card_api.go) enforces a `45s` context deadline over `maxConcurrentSources = 4`, returning available offers alongside explicit `faults` instead of hanging indefinitely.

## 4. Testing Strategy (Builder + Adversarial QA)

Verification spans four complementary layers:

1. **Unit checks, native Go fuzzing, and build gates (`backend/build.sh` / `backend/build.cmd`)**: CRLF-safe formatting check (`gofmt`), static analysis (`go vet ./...`), OpenAPI YAML validation, Go unit suites (`go test ./...`), and native Go fuzzers (`FuzzValidateCreateAndCardName` in [fuzz_test.go](../backend/internal/search/fuzz_test.go) and `FuzzSearchAndCardHandlers` in [fuzz_test.go](../backend/internal/handler/fuzz_test.go), runnable via `go test -fuzz=...`).
2. **Live contract QA (`qa.sh spec` / `qa.cmd spec` in [tools/qa/](../tools/qa/run.py))**: validates [openapi.yaml](../backend/openapi.yaml) end-to-end with chained IDs (`POST /searches` → idempotent replay → `409` conflict → Cloud Tasks worker → `results` → `GET /offers/{id}` including partial-failure offers → `stock` → `checkout` → `cancel` `409`) plus card, store, health, and webhook endpoints without triggering real store orders or payments.
3. **Seeded contract fuzzing (`qa.sh fuzz --seed ...`)**: exercises malformed JSON, strict schema bounds, invalid parameters, tricky path segments, regex metacharacters, Unicode, long strings, and random mutations while asserting zero `5xx` responses and consistent `Error` envelopes.
4. **Non-destructive OWASP API probes (`qa.sh owasp`)**: checks `401` enforcement across all protected routes, `MUCHI_ADMIN_TOKEN` isolation, bearer scheme edge cases, security headers, CORS preflight behavior, `>1 MiB` request rejection, `X-Request-ID` reflection safety, SSRF URL rejection, and absence of exposed config paths.

Run all suites against a local or deployed environment:

```sh
MUCHI_API_URL=http://127.0.0.1:8080/v1 ./qa.sh all
```
