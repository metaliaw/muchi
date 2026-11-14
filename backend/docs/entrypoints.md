# API Entry Points

**English** · [Español](entrypoints.es.md)

The API declares four Cloud Functions entry points in [`function.go`](../function.go).
Each is a separate operational door into the same composed application.

- [`ServeAPI`](entrypoints/serve-api.md) serves public contract routes. It
  exists for clients that need searches, status, results, catalog and health.
- [`ProcessSearch`](entrypoints/process-search.md) handles one private Cloud
  Task wake-up. It exists to move slow source work out of the HTTP request.
- [`SweepQueue`](queue/sweeper.md) restores wake-ups when ready work remains after
  worker turns have spent their tasks. It exists for bounded queue recovery.
- `ReleaseOrders` moves expired internal `pending` orders to `released`.
  Cloud Scheduler invokes it hourly, with a cap per run.

The entry points share configuration and application composition, but have
different trust boundaries: public API authentication for `ServeAPI`, task
OIDC for `ProcessSearch`, and scheduler OIDC for `SweepQueue` and
`ReleaseOrders`. Read each page for its contract and reason to exist.

The CLI offers `serve`, `work`, `process`, `sweep` and `release`. GCP and CLI call
`internal/application.Operations`; `internal/gcp` composes adapters and
`internal/hosting` controls startup and reuse. Startup failures retry on the
next invocation rather than remaining cached forever.
