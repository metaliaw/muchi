# Continuous integration and JUnit reports

[Español](ci.es.md)

MUCHI runs its tests on GitHub Actions on every push and pull request. The
workflow lives in [`.github/workflows/ci.yml`](../.github/workflows/ci.yml).

## What runs

| Job | Layer | Tool | Report |
| --- | --- | --- | --- |
| Backend (Go) | API, workers, store connectors | `go vet` + `go test -race` via `gotestsum` | `junit-go.xml`, coverage |
| BFF (Python) | Web server, search, copy | `pytest --junitxml` | `junit-python.xml` |
| Frontend (React) | Site components and logic | `vitest` with the `junit` reporter, plus `vite build` | `junit-js.xml` |
| Test report | All three | `publish-unit-test-result-action` | Check and PR comment |

The three jobs run in parallel. The fourth waits for them (`needs`) and runs
even if one fails (`if: always()`), so the report always shows what broke.

## Why JUnit XML

JUnit started in Java, but its XML result format became the industry
standard: Jenkins, GitLab, GitHub, Azure DevOps and SonarQube all read it.
Go needs `gotestsum` to emit it; pytest and Vitest emit it natively. One
format puts three languages on one dashboard.

## Details

- The BFF requires `MUCHI_ENV`, `MUCHI_API_URL` and `MUCHI_API_TOKEN` at
  startup. CI gives them fake values: no test calls the real API, and no
  secret enters the repository.
- `-race` looks for data races in Go's concurrent code.
- Reports are kept as downloadable artifacts on every run.
- Deployment (CD) stays on Cloud Build (`cloudbuild.yaml`, `deploy.sh`); this
  workflow is the quality gate before it.

## Run it locally

```bash
./test.sh
```
