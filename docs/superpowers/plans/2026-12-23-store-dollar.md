# Store dollar Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Show, for every Magic offer in CLP, the dollar the store applies against Card Kingdom (CK), colored against the Muchi dollar, in the web view and in the MCP, plus ordering by store and by that dollar.

**Architecture:** A daily Cloud Scheduler job (`muchi-api ck-prices`) turns two MTGJSON files into `scryfall_id → CK USD` and stores it in 256 Firestore shard documents. The backend tags each offer with its Scryfall id when the print is certain, and adds `ck_usd` when serving offers. The BFF presenter computes `store_dollar` and `store_dollar_level` once, so the web view and the MCP share it. The front only draws and sorts.

**Tech Stack:** Go (backend, Firestore, Cloud Functions gen2), Python (BFF, pytest), React + Vitest (front), shell and `.cmd` deploy scripts.

**Spec:** [docs/superpowers/specs/2026-12-23-store-dollar-design.md](../specs/2026-12-23-store-dollar-design.md)

## Global Constraints

- Standard capitalization in code comments and prose, in both languages. DeLaCase is off in this project. The product is written MUCHI.
- UI text is Spanish and English, in `frontend/src/locales/es.json` and `en.json` with the same keys. Docs come in pairs: `name.md` and `name.es.md`.
- Only Magic, only CLP offers. A wrong CK price is worse than none: no print certainty, no `ck_usd`.
- CK data older than 7 days is hidden. Between 1 and 7 days it is shown with its date.
- Never read `api.cardkingdom.com`; its Cloudflare challenge is not to be bypassed. Sources: `https://mtgjson.com/api/v5/AllPricesToday.json.gz` and `https://mtgjson.com/api/v5/csv/cardIdentifiers.csv.gz`.
- The Muchi dollar is read with `load_rate_settings().muchi_dolar` on every response, never copied.
- Level rule: `store_dollar > muchi_dolar` is `above` (red, ▲); `<` is `below` (green, ▼); `==` is `equal` (neutral). Color is never the only signal.
- New `SearchOffer` fields go last with defaults: tests build it by position.
- Commits: only when the user asks. Each task ends with a staging step; commit through the user's `push-it` flow.
- Tests: `cd backend && go test ./...`; `PYTHONPATH=bff python -m pytest -q bff/tests` with `MUCHI_ENV=development`; `npm --prefix frontend run test`. `./test.sh` runs the last two.

## Review Focus

- An offer whose print is ambiguous (several prints in the edition, no number in the title) must show no CK value, never a neighbor's price. Pinned in Task 4.
- No snapshot yet, or one older than 7 days, must hide the indicator without an error in the search. Pinned in Task 2 and Task 5.
- A foil or etched offer must read the foil or etched price, and a card with no price for that finish shows nothing. Pinned in Task 1 and Task 5.
- The Muchi dollar changing (config or env) must flip levels without touching code, and equal values must be neutral. Pinned in Task 7.
- USD offers, other games, `ck_usd` of `0` or garbage, and offers without dollar in the sort must not crash or divide by zero. Pinned in Task 7 and Task 8.
- A failed refresh (download, join, or write) must leave the previous snapshot readable. Pinned in Task 2 and Task 3.

---

### Task 1: Read the MTGJSON files into a CK table

**Files:**
- Create: `backend/internal/sources/mtgjson/ck.go`, `backend/internal/sources/mtgjson/ck_test.go`
- Create: `backend/internal/model/ck.go`

**Interfaces:**
- Produces, in `model`:
  - `type CKPrices struct{ Normal, Foil, Etched int }` (USD cents, 0 means none)
  - `type CKQuote struct{ USD string; Date string }` (`USD` like `"3.99"`, `Date` like `"2026-12-23"`)
- Produces, in `mtgjson`:
  - `func BuildCKTable(prices io.Reader, identifiers io.Reader) (table map[string]model.CKPrices, date string, err error)` reads decompressed streams; keys are Scryfall ids.
  - `type Client struct{ HTTP *http.Client; PricesURL, IdentifiersURL string }` and `func (c Client) FetchCKTable(ctx context.Context) (map[string]model.CKPrices, string, error)` downloads both, gunzips in streaming, and calls `BuildCKTable`. Non-200 is an error.
  - `func FinishKey(finish string) string` returns `"foil"`, `"etched"` or `"normal"` (lowercase, `Contains` on `etched` then `foil`).

- [ ] **Step 1: Write the failing tests** in `ck_test.go` with small inline fixtures (a prices JSON with `meta.date` and two uuids, an identifiers CSV with the header `uuid,scryfallId,...`):
  - `TestBuildCKTableJoinsUUIDToScryfallID`: `"3.99"` normal and `18.99` foil become `{Normal: 399, Foil: 1899}` under the scryfall id; `date == "2026-12-23"`.
  - `TestBuildCKTableMergesUUIDsOfOnePrint`: two uuids with the same scryfall id, one carrying only foil, merge into one entry with both non-zero.
  - `TestBuildCKTableSkipsUUIDWithoutCKOrWithoutScryfallID`.
  - `TestBuildCKTableUsesLatestDateOfEachFinish`: takes the lexicographically largest date key per finish.
  - `TestFetchCKTableRejectsNon200` and `TestFetchCKTableGunzipsBothFiles` with `httptest.Server` and gzip bodies.
  - `TestFinishKey`: `"Foil"`, `"foil"`, `"Etched Foil"`, `"nonfoil"`, `""` give `foil`, `foil`, `etched`, `normal`, `normal`. Note `nonfoil` must map to `normal`.

- [ ] **Step 2: Run** `cd backend && go test ./internal/sources/mtgjson/ -v`. Expected: FAIL, undefined.

- [ ] **Step 3: Implement** the interfaces above. `BuildCKTable` decodes the prices file with `json.Decoder` tokens (never loading it whole) and reads the CSV with `encoding/csv`, locating `uuid` and `scryfallId` by header name. Price path: `data[uuid].paper.cardkingdom.retail.{normal|foil|etched}.{date}`. Convert to cents with `math.Round(value*100)`.

- [ ] **Step 4: Run** the same command. Expected: PASS.

- [ ] **Step 5: Real-data check, once, by hand** (not a committed test): run `FetchCKTable` from a scratch `go run` file and confirm more than 90,000 entries and the date equal to today or yesterday. Resolve the open question of how MTGJSON assigns foil and etched to uuids; if foil prices sit under separate uuids, `TestBuildCKTableMergesUUIDsOfOnePrint` already covers the merge. Record the finding in a comment on `BuildCKTable`.

- [ ] **Step 6: Stage** `git add backend/internal/sources/mtgjson backend/internal/model/ck.go`.

---

### Task 2: Store and read the snapshot

**Files:**
- Modify: `backend/internal/repositories/collections.go`, `backend/internal/db/collection.go`, `backend/internal/db/storage.go`
- Create: `backend/internal/repositories/ck_store.go`, `backend/internal/repositories/ck_store_test.go`
- Create (in `model/ck.go`): `type CKShard struct{ Date string; Prices map[string]CKPrices }`, `type CKMeta struct{ Date string; Count int; RefreshedAt time.Time }`

**Interfaces:**
- Consumes: `model.CKPrices`, `model.CKQuote` (Task 1).
- Produces:
  - `Collections` gains `CKShards Repository[model.CKShard]` (collection `ck_prices`, id is the two-hex-character prefix) and `CKMeta Repository[model.CKMeta]` (collection `ck_prices_meta`, id `latest`).
  - `func NewCKStore(database Database) *CKStore`
  - `func (s *CKStore) Replace(ctx context.Context, table map[string]model.CKPrices, date string) error`
  - `func (s *CKStore) Quote(ctx context.Context, scryfallID, finishKey string) (model.CKQuote, bool, error)`
  - `const CKMaxAge = 7 * 24 * time.Hour`

- [ ] **Step 1: Write the failing tests** in `ck_store_test.go` against an in-memory `Database` (reuse or add the fake the other store tests in this package use):
  - `TestReplaceSplitsIntoShardsByPrefix`: ids `ab...` and `cd...` land in shards `ab` and `cd`; the meta is written last.
  - `TestQuoteReturnsFormattedUSD`: `Foil: 1899` gives `USD: "18.99"`, `Date` from the shard.
  - `TestQuoteMissingFinishOrIDIsNotFound`: price `0` and unknown id both return `ok == false`, no error.
  - `TestQuoteHidesSnapshotOlderThanSevenDays` and `TestQuoteShowsSnapshotOfYesterday` (inject a `now func() time.Time` field).
  - `TestQuoteWithoutSnapshotIsNotFound`: no meta returns `ok == false`, no error.
  - `TestQuoteCachesShardInMemory`: two quotes of ids in one shard read the collection once; the cache entry expires after one hour.
  - `TestReplaceFailureKeepsPreviousSnapshot`: a shard write error returns the error, leaves the old meta in place.

- [ ] **Step 2: Run** `cd backend && go test ./internal/repositories/ -run CK -v`. Expected: FAIL.

- [ ] **Step 3: Implement** the store and wire both collections in `db/collection.go` with `pack`/`unpack` functions in `db/storage.go` following `packSourceHealth`. A shard record stores prices as a map of id to three integers. Shard documents stay well under 1 MB (about 400 ids each); the store should log, not fail, if one exceeds 800 KB.

- [ ] **Step 4: Run** the tests, then `go test ./internal/db/ ./internal/repositories/`. Expected: PASS (integration tests skip without the emulator).

- [ ] **Step 5: Stage** the changed and new files.

---

### Task 3: The `ck-prices` command and its Cloud Function

**Files:**
- Modify: `backend/internal/application/operations.go`, `backend/internal/application/application.go`, `backend/internal/hosting/http.go`, `backend/function.go`, `backend/cmd/muchi-api/main.go`, and the runtime composition in `backend/internal/gcp/runtime.go`
- Test: `backend/internal/hosting/loader_test.go`, `backend/function_test.go`, `backend/cmd/muchi-api/main_test.go`

**Interfaces:**
- Consumes: `mtgjson.Client.FetchCKTable`, `repositories.CKStore.Replace`.
- Produces: `func (o Operations) RefreshCKPrices(ctx context.Context) (int, error)` returns the number of prices stored; `func (l *Loader) ServeCKPrices(w http.ResponseWriter, r *http.Request)` answers JSON `{"prices":N}` or 500 `"Refresh failed"`; exported `RefreshCKPrices(w, r)` in `function.go`, registered as `functions.HTTP("RefreshCKPrices", ...)`; CLI command `ck-prices`, and the usage string lists it.

- [ ] **Step 1: Write the failing tests** following the neighboring sweep and release tests: `TestServeCKPricesReportsCount`, `TestServeCKPricesFailureIs500AndKeepsSnapshot`, `TestRunCommandAcceptsCKPrices`, and a function test that `RefreshCKPrices` is registered.

- [ ] **Step 2: Run** `cd backend && go test ./... -run CKPrices`. Expected: FAIL.

- [ ] **Step 3: Implement** by mirroring `SweepQueue` and `ReleaseOrders`. `gcp.BuildLoader(logger, false)` for the new host (no queue needed). The Operations field takes an interface (`CKRefresher`) so tests inject a fake. The HTTP client for MTGJSON has a 60 s per-request timeout and a descriptive `User-Agent: muchi-api`.

- [ ] **Step 4: Run** `cd backend && go test ./...`. Expected: PASS.

- [ ] **Step 5: Stage** the changed files.

---

### Task 4: Know the print behind an offer

**Files:**
- Modify: `backend/internal/model/card.go`, `backend/internal/sources/scryfall/prints.go`, `backend/internal/search/prints.go`, `backend/internal/search/offer_shaping.go`
- Test: `backend/internal/search/prints_test.go`, `backend/internal/search/service_test.go`, `backend/internal/sources/scryfall/client_test.go`

**Interfaces:**
- `model.CardPrint` gains `ScryfallID string`. Scryfall's card `id` fills it in `CardPrints`.
- Produces: `func (p PrintIndex) ScryfallIDFor(title, name string) string` returns `""` unless the title names edition and number that exist, or an edition that has exactly one print of the card.
- `applyPrintImages` becomes `applyPrints`: it runs when an image or a `scryfall_id` is missing, still never for sealed queries, and writes `Metadata["scryfall_id"]` for Magic offers only (`model.GameMagic`). It never overwrites an existing `scryfall_id` or image, and creates the map when `Metadata` is nil.

- [ ] **Step 1: Write the failing tests**:
  - `TestScryfallIDForExactEditionAndNumber`: `"Sol Ring [C21] #263"` resolves to the id of C21 263.
  - `TestScryfallIDForSoleEditionPrint`: an edition with one print and no number resolves.
  - `TestScryfallIDForAmbiguousEditionIsEmpty`: an edition with two prints and no number returns `""`. This is the Review Focus case.
  - `TestScryfallIDForUnknownEditionIsEmpty`.
  - `TestApplyPrintsTagsOffersThatAlreadyHaveAnImage`: an offer with an image and no id still gets its id.
  - `TestApplyPrintsLeavesNonMagicAndSealedUntouched`.
  - Scryfall client test: `CardPrints` returns `ScryfallID` from a fixture.

- [ ] **Step 2: Run** `cd backend && go test ./internal/search/ ./internal/sources/scryfall/ -v`. Expected: FAIL.

- [ ] **Step 3: Implement.** `IndexPrints` also keeps `ids` (by `edition:number`) and counts prints per edition; the id is exposed only for counts of exactly one. Prints without an image are still skipped as today.

- [ ] **Step 4: Run** `cd backend && go test ./...`. Expected: PASS.

- [ ] **Step 5: Stage** the changed files.

---

### Task 5: Serve `ck_usd` when offers leave the API

**Files:**
- Modify: `backend/internal/handler/wire_models.go`, `backend/internal/handler/handler.go`, `backend/internal/handler/card_api.go`, `backend/internal/handler/search_api.go`, `backend/internal/handler/model_dto.go`, `backend/internal/application/operations.go`, `backend/openapi.yaml`
- Test: `backend/internal/handler/handler_test.go`, `backend/internal/handler/openapi_test.go`

**Interfaces:**
- Consumes: `CKStore.Quote`, `mtgjson.FinishKey`.
- Produces: `offerDTO` gains `CKUSD string json:"ck_usd,omitempty"` and `CKDate string json:"ck_date,omitempty"`. `Handler` gains `CKPrices CKReader` with `type CKReader interface{ Quote(ctx context.Context, scryfallID, finishKey string) (model.CKQuote, bool, error) }`; nil means no enrichment.

- [ ] **Step 1: Write the failing tests** with a fake `CKReader`:
  - `TestOffersCarryCKUSDFromScryfallID` for each route that emits offers: card offers, a single offer by id, and a search's items. Find them by searching the handler for `offerDTO`, `renderOffer`, `renderOfferList` and `renderItemList` callers; every emitting path is covered.
  - `TestOfferFinishPicksFinishKey`: a `Foil` offer asks for `foil`.
  - `TestMoxfieldOfferUsesItsMetadataCKUSD`: no `CKReader` call is made; `ck_usd` equals `metadata.ck_usd`.
  - `TestOfferWithoutScryfallIDHasNoCKUSD`.
  - `TestCKReaderErrorDoesNotFailTheResponse`: the offer is served without `ck_usd` and the error is logged.
  - OpenAPI test: the schema documents `ck_usd` and `ck_date`.

- [ ] **Step 2: Run** `cd backend && go test ./internal/handler/ -v`. Expected: FAIL.

- [ ] **Step 3: Implement** a single method on `Handler` that dresses already-rendered DTOs (so `renderOffer` stays pure and the cached offer is untouched), applied at every emitting path. Only offers with `PriceCurrency == "CLP"` are dressed. Wire `CKStore` into `BuildOperations`. Update `openapi.yaml` next to `suspicious_reason`.

- [ ] **Step 4: Run** `cd backend && go test ./...`. Expected: PASS.

- [ ] **Step 5: Stage** the changed files.

---

### Task 6: Schedule the daily job

**Files:**
- Create: `backend/deploy-ck-prices.sh`, `backend/deploy-ck-prices.cmd`
- Modify: `backend/config/deploy.env`, `backend/deploy.sh`, `docs/operations/deployment.md`, `docs/operations/deployment.es.md`

**Interfaces:**
- `deploy.env` gains `CK_PRICES_NAME=muchi-ck-prices`, `CK_PRICES_JOB=muchi-ck-prices`, `CK_PRICES_SCHEDULE="45 6 * * *"` with a comment that MTGJSON publishes around 06:15 UTC.

- [ ] **Step 1: Copy** `deploy-sweeper.sh` and its `.cmd` into the new names. Entry point `RefreshCKPrices`, memory `1Gi`, timeout `540s`, `--max-instances=1`, and the scheduler job gets `--time-zone="Etc/UTC"` and `--attempt-deadline=540s`. Success message in the style of the others.

- [ ] **Step 2: Add** `./deploy-ck-prices.sh "$@"` to `deploy.sh` before the API deploy, and to its `--help` text.

- [ ] **Step 3: Verify** with the dry-run option the scripts already accept: `cd backend && ./deploy-ck-prices.sh --dry-run` (check the exact flag in `deploy-common.sh`). Expected: prints the function and scheduler commands, changes nothing.

- [ ] **Step 4: Document** in `deployment.md` and `.es.md`: what the job does, the first manual run after deploy (`gcloud scheduler jobs run muchi-ck-prices --location=southamerica-east1`), and that the indicator stays hidden until that run succeeds.

- [ ] **Step 5: Stage** the changed files. The real deploy and the first run are the user's call.

---

### Task 7: The store dollar in the BFF, web and MCP

**Files:**
- Modify: `bff/muchi/mtg/search.py`, `bff/muchi/api/client.py`, `bff/server/presenter.py`
- Test: `bff/tests/test_store_dollar.py` (new), `bff/tests/test_mcp.py`

**Interfaces:**
- `SearchOffer` gains, last, `ck_usd: str = ""` and `ck_date: str = ""`; `client.py` fills them from `row.get("ck_usd")` and `row.get("ck_date")`.
- Produces in `presenter.py`: `def read_store_dollar(offer: SearchOffer, muchi_dolar: int) -> tuple[int | None, str | None]` returns `(rounded pesos per USD, level)` or `(None, None)`. `build_offer` rows gain `ck_usd` (`str | None`), `ck_date` (`str | None`), `store_dollar` (`int | None`), `store_dollar_level` (`"above"`, `"below"`, `"equal"` or `None`).

- [ ] **Step 1: Write the failing tests** in `test_store_dollar.py`, building offers by position (`SearchOffer("Sol Ring", "Tienda", Decimal("4000"), "CLP", "https://x", "available", False, "scry", ck_usd="4.00")`):
  - 4000 CLP over 4.00 USD with Muchi dollar 1000 gives `(1000, "equal")`; 5000 gives `(1250, "above")`; 3600 gives `(900, "below")`.
  - `test_level_follows_the_muchi_dollar`: the same offer flips level between Muchi dollar 800 and 1300.
  - Rounding is half up: 4001 over 4.00 gives `1000`, 4002 gives `1001`.
  - `(None, None)` for: USD offer, empty `ck_usd`, `"0"`, `"abc"`, negative.
  - `build_offer` row carries all four fields, and `None` for each when there is no data.
  - In `test_mcp.py`: `get_search_results` returns `store_dollar` and `store_dollar_level` on offers that carry `ck_usd`, and null on the rest, with the patched `RateSettings(muchi_dolar=1000)`.

- [ ] **Step 2: Run** `MUCHI_ENV=development PYTHONPATH=bff python -m pytest -q bff/tests/test_store_dollar.py bff/tests/test_mcp.py`. Expected: FAIL.

- [ ] **Step 3: Implement.** Use `Decimal` and `ROUND_HALF_UP`. Compare the rounded integer to `muchi_dolar`. The MCP needs no code: it builds offers through `presenter.build_results`; the test pins that.

- [ ] **Step 4: Run** the full `./test.sh` Python section. Expected: PASS.

- [ ] **Step 5: Document** the new fields in `docs/mcp.md` and `docs/mcp.es.md` (the offers bullet under `get_search_results`) and in the BFF search-read docs `docs/bff/search-read.md` and `.es.md`. Say that all four are null when MUCHI has no certain CK price.

- [ ] **Step 6: Stage** the changed files.

---

### Task 8: The web view: badge, colors, and ordering

**Files:**
- Modify: `frontend/src/shared/search.js`, `frontend/src/components/OfferList.jsx`, `frontend/src/styles/OfferList.css`, `frontend/src/shared/styles.css`, `frontend/src/locales/es.json`, `frontend/src/locales/en.json`
- Test: `frontend/tests/search.test.js`, `frontend/tests/words.test.js` if it checks key parity

**Interfaces:**
- Produces in `search.js`: constants `SORT_PRICE = 'precio'`, `SORT_STORE = 'tienda'`, `SORT_DOLLAR = 'dolar'`, `SORT_NEARBY = 'cerca'`; `export function sortRows(rows, mode, origin = null)` returns a new array: `SORT_PRICE` keeps the BFF order; `SORT_STORE` sorts by `store` with `localeCompare('es')`, ties keep the incoming (price) order; `SORT_DOLLAR` sorts `store_dollar` ascending with `null` last, ties keep order; `SORT_NEARBY` delegates to `sortByDistance`.

- [ ] **Step 1: Write the failing tests** in `search.test.js`:
  - `sortRows` by store: `['Zeta','Alfa','Alfa']` with prices 1, 3, 2 comes out Alfa(3), Alfa(2)... keeping incoming order for equal stores; accents and case do not break it.
  - `sortRows` by dollar: `[1300, null, 900]` gives `900, 1300, null`; rows without the field do not throw.
  - `SORT_PRICE` returns an equal but distinct array; `SORT_NEARBY` without origin returns the order unchanged.
  - Locale parity test: every key in `es.json` exists in `en.json` and the other way.

- [ ] **Step 2: Run** `npm --prefix frontend run test`. Expected: FAIL.

- [ ] **Step 3: Implement `sortRows`**, then in `OfferList.jsx` replace `nearby`, `toggleNearby` and the 📍 button with one `sortMode` state and a `Ordenar por` select. Options: price, store, dollar (only when some offer has `store_dollar`), nearby. Choosing nearby without an origin asks for location; on denial it falls back to price and shows the existing `offers.nearby.denied` notice. Default stays: when the first location succeeds and the user has not picked a mode, switch to nearby. `spreadNow` receives the origin only in nearby mode, as `sortedNearby` does now.

- [ ] **Step 4: Draw the badge** beside `.mu-precio` when `offer.store_dollar` is not null: `▲`, `▼` or nothing, then `≈ $1.180 / USD CK` (`toLocaleString('es-CL')`). The `title` says in words which side of the Muchi dollar it is, the CK price (`US$ 3,99`) and, when `ck_date` exists, its date. New keys: `offers.sort`, `offers.sort.price`, `offers.sort.store`, `offers.sort.dollar`, `offers.dollar`, `offers.dollar.hint.above`, `.below`, `.equal`, `offers.dollar.date`. Remove the unused `offers.sort_price`.

- [ ] **Step 5: Add colors.** Tokens `--mu-dolar-alto` and `--mu-dolar-bajo` in the light and dark blocks of `styles.css` (suggested: light `#B3261E` and `#1B7A43`; dark `#FF8A80` and `#7DDB9F`; check contrast of at least 4.5:1 against `--mu-papel` and `--mu-blanco` in both themes). Classes `.mu-dolar.above`, `.below`, `.equal` in `OfferList.css`.

- [ ] **Step 6: Run** `npm --prefix frontend run test`. Expected: PASS.

- [ ] **Step 7: See it work.** Use the `run` skill to start the web app with a search that has CK data (or temporarily stub `ck_usd` in the BFF response), and check in a browser: badge in red, green and neutral, tooltip text, each sort mode, the nearby denial fallback, light and dark themes, and an offer without data shows no badge. Report what was checked and what was not.

- [ ] **Step 8: Stage** the changed files.

---

### Task 9: Document the store dollar

**Files:**
- Create: `docs/store-dollar.md`, `docs/store-dollar.es.md`
- Modify: `bff/config/rates.defaults.yaml` (comment only), `docs/bff/config.md`, `docs/bff/config.es.md`, `backend/README.md`, `backend/README.es.md`, `docs/architecture.md`, `docs/architecture.es.md`

- [ ] **Step 1: Write the pair**: what the store dollar is (CLP price divided by CK USD, the dollar the store applies), why stores inflate it for margin, how it relates to the Muchi dollar (what MUCHI charges to buy) and to the market dollar (neither follows it), how the color reads, what it compares (CK's price for a near-mint copy, while stores sell other conditions), where the data comes from (MTGJSON republishing CK daily; one day behind; credit MTGJSON and verify its license text), when it is hidden (print not certain, data older than 7 days, not Magic, not CLP), and how the MCP exposes it.

- [ ] **Step 2: Link it** from the `rates.defaults.yaml` header comment, `docs/bff/config`, the backend README "Sources and Prices" section (add the daily job and the `ck_prices` collections), and the architecture pages.

- [ ] **Step 3: Check** every link and that each `.md` has its `.es.md` twin with the same headings: `grep -rn "store-dollar" docs backend/README*.md bff/config` and open each target.

- [ ] **Step 4: Stage** the changed files.
