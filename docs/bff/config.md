# Config Describes the Public Runtime

**English** · [Español](config.es.md)

`GET /api/config` lets the React application learn the current public limits,
polling interval, exchange rate, feature switches, links and social networks
from the same deployment that serves it.

The response deliberately excludes the backend bearer token. The browser needs
product configuration to render consistently, while the BFF alone needs the
credential to cross the service boundary. Limits are returned by the server so
the interface can guide input without becoming their authority.

The `muchi_dolar` it returns is also the value each offer's
[store dollar](../store-dollar.md) is colored against.

The route is implemented by [`read_config`](../../bff/server/main.py).
