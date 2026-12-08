# CI/CD: how MUCHI is tested and shipped

[Español](ci.es.md) · What each group tests: [tests.md](tests.md)

MUCHI goes through two stages. **Continuous integration (CI)** runs on GitHub
Actions on every push and pull request, and decides whether a change is
healthy. **Continuous deployment (CD)** runs on Google Cloud when someone runs
`./deploy.sh`, and ships the version that already passed CI.

```text
push / PR ──► GitHub Actions (CI) ──► check on the PR ──► merge to main ──► ./deploy.sh (CD)
              Go · Python · React · E2E · k6    JUnit XML                         Cloud Build ─► Cloud Run
```

## CI: the test pyramid

The workflow lives in [`.github/workflows/ci.yml`](../.github/workflows/ci.yml).
Each level of the pyramid is a job, and they all run in parallel:

| Job | Level | What it tests | Tool | Report |
| --- | --- | --- | --- | --- |
| Backend (Go) | Unit and integration | API, workers, store connectors | `go vet` + `go test -race` via `gotestsum` | `junit-go.xml`, coverage |
| BFF (Python) | Unit and integration | Web server, search, copy | `pytest` | `junit-python.xml` |
| Frontend (React) | Component unit tests | Site logic and components, plus the build | `vitest` + `vite build` | `junit-js.xml` |
| End-to-end (Playwright) | E2E | The site in a real browser, end to end | Playwright on Chromium, desktop and phone | `junit-e2e.xml`, HTML report |
| Load (k6) | Performance | The BFF under a ramp of users, against its SLA | k6 | `junit-k6.xml`, JSON summary |
| Test report | | Gathers everything | `publish-unit-test-result-action` | Check and PR comment |

The report job waits for the others (`needs`) and runs even if one fails
(`if: always()`), so the PR always shows what broke.

## The E2E tests

The tests live in [`frontend/e2e/`](../frontend/e2e/). Playwright starts two
servers first (`webServer` in
[`frontend/playwright.config.js`](../frontend/playwright.config.js)):

1. **The real BFF with a fake API behind it**
   ([`e2e/fake_bff.py`](../frontend/e2e/fake_bff.py)). Routes, validation and
   presenter are production code; only the search service returns fixed data.
   This tests the true contract between front and server, without real stores
   or the network.
2. **The Vite front**, which forwards `/api` to the BFF as in development.

What they cover, on desktop and on a phone (Pixel 7):

| Test | What it ensures |
| --- | --- |
| The home page loads the games | The front shows what the API names, not a fixed list |
| A search shows the offers | The full flow: type, search, see results, cheapest marked, card with no offers flagged |
| An out-of-range quantity is rejected | The BFF validates and the front shows why, without searching |
| Language switches with ES / EN | Copy changes live |
| Dark mode is remembered | The choice survives a reload (desktop only, where the switch lives) |

When a test fails, CI keeps the screenshot and the Playwright trace as the
`playwright-report` artifact, to see the exact step that failed.

## The load tests

The script lives in [`load/muchi.k6.js`](../load/muchi.k6.js) and hits the
same BFF with a fake API that the E2E tests use. It measures what the server
adds —validation, presenter, JSON— with stable numbers between runs, without
loading real stores.

Each virtual user walks a person's path: open the site (config and games),
search a list and read the results, with content checks on every response.
Load rises in an **incremental ramp**: 10 users, then 25 sustained, then down,
in one minute.

**Thresholds are the SLA.** If one breaks, k6 exits with an error and CI
fails:

| Threshold | Value |
| --- | --- |
| HTTP errors | under 1% |
| Content checks | over 99% |
| p95 for config and games | under 300 ms |
| p95 for create and read search | under 500 ms |
| Global p95 and p99 | under 500 ms and 1 s |

Each threshold becomes a case in `junit-k6.xml`, so a broken SLA shows up in
the same report as a broken unit test. The per-endpoint latency table lands in
the job summary.

To measure another environment without touching the script:

```bash
BASE_URL=https://other-bff.test k6 run load/muchi.k6.js
```

## Why JUnit XML

JUnit started in Java, but its result format is the standard that Jenkins,
GitLab, GitHub, Azure DevOps and SonarQube read. Every MUCHI tool emits it: Go
through `gotestsum`, pytest with `--junitxml`, Vitest and Playwright with their
`junit` reporter, and k6 through a custom summary that turns each threshold
into a case. One format puts five runners on one dashboard.

## CD: deployment

Deployment does not run on its own: a person runs `./deploy.sh` from `main`
with their Google Cloud account. The script:

1. Checks the account, project, token secret and permissions.
2. Sends **Cloud Build** ([`cloudbuild.yaml`](../cloudbuild.yaml)) to build a
   single image with the front and the BFF.
3. Ships that image to **Cloud Run**, with the API token mounted from
   **Secret Manager**: it is never written into the image or the repository.

The rule is simple: only what passed CI reaches `main`, and only `main` is
deployed.

## Details

- The BFF requires `MUCHI_ENV`, `MUCHI_API_URL` and `MUCHI_API_TOKEN` at
  startup. CI and the E2E tests give them fake values: no test touches the
  real API and no secret enters the repository.
- `-race` looks for data races in Go's concurrent code.
- `@playwright/test` is pinned to an exact version, so the browser in CI and on
  each machine match.

## Run it locally

Unit and integration tests for every layer:

```bash
./test.sh
```

E2E, from `frontend/` (the first time, install the browser with
`npx playwright install chromium`):

```bash
npm run e2e
```

The HTML report lands in `reports/playwright-report/`.

Load, from the root, with the test BFF running in another terminal
(`PYTHONPATH=bff python frontend/e2e/fake_bff.py`, with the same fake
variables as CI):

```bash
k6 run load/muchi.k6.js
```
