# Sources Reports the Active Search Composition

**English** · [Español](sources.es.md)

`GET /api/sources` exposes the offer sources assembled by the current MUCHI
search configuration. The interface can explain where results may come from
without maintaining a second, drifting list of stores.

The list is derived from the configured search service, so disabled or
unsupported sources are not asserted by the browser as available.

The route is implemented by [`read_sources`](../../bff/server/main.py).
