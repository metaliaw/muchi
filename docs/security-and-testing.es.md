# Patrones de seguridad y prueba en MUCHI

[English](security-and-testing.md) · **Español**

MUCHI aplica defensa en profundidad en dos capas HTTP —el BFF público con servidor MCP (`bff/`) y la API interna en Go (`backend/`)—, alineadas con [OWASP API Security Top 10](https://owasp.org/API-Security/) y con verificación cruzada entre desarrollo y QA adversaria.

## Fronteras de confianza

```mermaid
flowchart LR
    browser([Navegador / SPA])
    agent([Agente MCP])
    webhook([Tienda WooCommerce])

    subgraph public["Borde público · muchi-web"]
        bff["BFF FastAPI + SPA<br/>bff/server/main.py"]
        mcp["MCP Streamable HTTP<br/>bff/server/mcp.py"]
    end

    subgraph core["API autenticada · muchi-serve-api"]
        api["API HTTP en Go<br/>backend/internal/handler"]
        worker["Worker Cloud Tasks<br/>muchi-process-search"]
        db[("Firestore<br/>búsquedas y snapshots")]
    end

    upstream["Fuentes externas<br/>Scryfall y tiendas"]

    browser -->|"JSON / HTML público"| bff
    agent -->|"Lista Host / Origin"| mcp
    bff -->|"Bearer MUCHI_API_TOKEN<br/>solo servidor"| api
    webhook -->|"HMAC X-WC-Webhook-Signature"| api
    api --> worker --> db
    api -->|"Lectura / escritura"| db
    api -->|"Consultas escapadas y<br/>abanico acotado a 45s"| upstream
```

## Matriz de controles

| Riesgo / OWASP | Borde BFF (`bff/`) | API Backend (`backend/`) | Verificado por |
| --- | --- | --- | --- |
| Autenticación y privilegios (`API1` / `API2` / `API5`) | `MUCHI_API_TOKEN` solo en servidor; `/api/config` sin secretos; lista de hosts MCP | `subtle.ConstantTimeCompare` (`401` *fail-closed*); `MUCHI_ADMIN_TOKEN` separado; webhooks HMAC | `qa.sh owasp`, `qa.sh bff` |
| Inyección y abuso de esquema (`API8`) | Pydantic `ConfigDict(extra="forbid")`; `require_resource_id`; `400` `SearchInvalid`; filtro `ca-pub-\d+` | Límite `1 MiB` + `DisallowUnknownFields()`; `readResourceID`; `readCardName`; `regexp.QuoteMeta` | Fuzzers Go, `qa.sh fuzz`, `qa.sh bff` |
| Falsificación de peticiones / SSRF (`API7`) | Sin endpoints de descarga arbitraria expuestos al cliente | `/stock` y `/checkout` operan solo sobre snapshots `offer_id` emitidos por el servidor | `qa.sh owasp` |
| Exposición de superficie y datos (`API3` / `API9`) | `/api/docs` y `/api/openapi.json` deshabilitados con `MUCHI_ENV=production`; middleware `SecurityHeaders` | `hardenHeaders`; `validRequestID`; errores `500` opacos con `incident_id`; sin CORS abierto (`405`) | `qa.sh owasp`, `qa.sh bff` |
| Disponibilidad, *spike arrest* y amplificación (`API4` / `API10`) | `SpikeArrestMiddleware` token-bucket por IP e instancia (`429` + `Retry-After`) en `/api/*` y MCP `search_cards`; Cloud Run `maxScale=4` | `SpikeArrest` en 3 niveles (general, creación/ofertas/stock y webhooks); Cloud Run `maxScale=5` (`concurrency=20`); Cloud Tasks a `1/s`; *circuit breaker* ignora `400`/`404`/`429`; abanico `45s` | `test.cmd`, `backend/build.cmd`, `qa.sh spec` |

## 1. Fronteras de confianza, autenticación y separación de privilegios

- **Comparación en tiempo constante (`authenticateToken`)**: los tokens *bearer* se comparan con `subtle.ConstantTimeCompare` y fallan cerrado (`401 unauthorized`) si están vacíos en [handler.go](../backend/internal/handler/handler.go).
- **Separación entre cliente y operación administrativa**:
  - `MUCHI_API_TOKEN` habilita las rutas de consumo para el BFF (`muchi-web`).
  - `MUCHI_ADMIN_TOKEN` protege de forma exclusiva `POST /v1/stores/{store_id}/inventory/refresh` en [inventory_api.go](../backend/internal/handler/inventory_api.go); un token normal de cliente recibe `401`.
- **Webhooks externos firmados con HMAC**: `POST /v1/webhooks/woocommerce/{domain}/orders` valida `X-WC-Webhook-Signature` contra `MUCHI_ORDER_WEBHOOK_SECRET` en [order_webhooks.go](../backend/internal/handler/order_webhooks.go) antes de decodificar el cuerpo.
- **Frontera del BFF y resguardo MCP**:
  - `MUCHI_API_TOKEN` vive únicamente en el runtime de Cloud Run de `muchi-web` y nunca se entrega al navegador (comprobado sobre `/api/config`).
  - [mcp.py](../bff/server/mcp.py) restringe `MCP_HOSTS` y `MCP_ORIGINS` mediante configuración de seguridad de transporte.
  - La API Go no habilita CORS abierto (`OPTIONS` responde `405` sin `Access-Control-Allow-Origin`).
- **Aislamiento adicional en GCP**: para endurecer la comunicación servicio a servicio en Cloud Run, la vía recomendada es IAM en Cloud Run con OIDC por cuenta de servicio (manteniendo la ruta pública de webhooks aparte), evitando filtros por cabecera `Origin` o por IP dinámica de Cloud Run.

## 2. Validación de entrada, inyección y SSRF

| Borde | Regla aplicada | Implementación |
| --- | --- | --- |
| Cuerpos JSON | Acota el tamaño (`1 MiB` en API Go y webhooks), exige un solo documento (`ensureEOF`) y rechaza campos extra | `ConfigDict(extra="forbid")` en [main.py](../bff/server/main.py); `decodeJSON` en Go |
| Identificadores de ruta (`search_id`, `order_id`) | Rechaza vacíos, `/`, `.`, `..`, `__*__` y largos excesivos (`>1500` bytes en Go; espacios o `>128` en BFF) con `400` antes de consultar Firestore | `require_resource_id` en [main.py](../bff/server/main.py); `readResourceID` en [search_api.go](../backend/internal/handler/search_api.go) |
| Nombres de carta y consultas | Exige UTF-8 válido `<= 200` bytes; recorta extremos; rechaza controles ASCII, `<`, `>`, `;`, `` ` ``, `\`, `--`, `/*`, `*/` y comillas con `=` (`400`) preservando puntuación TCG (`'`, `//`, `()`, `+`, `?`, `!`, `:`, Unicode, emoji) | `readCardName` en [validation.go](../backend/internal/search/validation.go) |
| Consultas regex externas | Escapa metacaracteres de expresión regular y `/` antes de consultar el autocompletado de Scryfall | `regexp.QuoteMeta` en [autocomplete.go](../backend/internal/sources/scryfall/autocomplete.go) |
| Inyección en HTML servido | Restringe el identificador de AdSense en `write_index` al patrón `ca-pub-\d+` | `write_index` en [main.py](../bff/server/main.py) |
| Peticiones salientes (SSRF) | Nunca descarga URLs arbitrarias del cliente; `/searches/{id}/stock` y `/checkout` operan sobre snapshots `offer_id` guardados por el servidor | Handlers de `stock` y `checkout` |

Para evitar que el BFF confunda un rechazo de validación con un recurso expirado, `SearchProvider.request_reply` en [client.py](../bff/muchi/api/client.py) lanza `SearchInvalid` ([ports.py](../bff/muchi/mtg/ports.py)) ante `400` de la API —preservando el código `400` hacia el usuario— y reserva `SearchExpired` para `404` y `410`.

## 3. Endurecimiento de respuestas y resiliencia

- **Cabeceras defensivas**: tanto el middleware ASGI `SecurityHeaders` en [main.py](../bff/server/main.py) como `hardenHeaders` en Go fijan `X-Content-Type-Options: nosniff`, `X-Frame-Options: DENY`, `Referrer-Policy: no-referrer` y `Cache-Control: no-store` en rutas `/api/` y respuestas del backend.
- **Documentación oculta en producción y borde `/api/*` del SPA**: `/api/docs` y `/api/openapi.json` responden `404` en [main.py](../bff/server/main.py) cuando `MUCHI_ENV=production`, y `resolve_spa_response` garantiza que cualquier ruta `/api/*` inexistente devuelva `404` en lugar de caer al `index.html` del SPA.
- **Sanitización de `X-Request-ID` (`validRequestID`)**: solo propaga valores entrantes que cumplan `[A-Za-z0-9_.-:]` y `<= 128` bytes; cualquier otro caso se reemplaza por `req_<timestamp>`, evitando reflejo HTML o inyección en cabeceras y logs.
- **Errores opacos (`writeErrorDescription`)**: los fallos no controlados devuelven `500 internal_error` con `request_id` e `incident_id`, sin exponer detalles de Firestore ni de red.
- **Aislamiento de *circuit breaker* (`updateSource` y `AnsweredMissing`)**: en [client.go](../backend/internal/sources/fetch/client.go) y [source_store.go](../backend/internal/repositories/source_store.go), las respuestas `400`, `404` y `429` no incrementan `ConsecutiveFailures`, evitando que errores de escritura o tráfico fuzz abran el circuito global de Scryfall o de una tienda.
- **Abanico acotado en ofertas**: `findCardOffers` en [card_api.go](../backend/internal/handler/card_api.go) aplica un plazo máximo de `45s` y `maxConcurrentSources = 4`, devolviendo ofertas parciales junto con la lista explícita de `faults`.
- ***Spike arrest* multicapa y techos de escalado**:
  - **Topes duros de infraestructura**: Cloud Run limita `muchi-web` a `max-instances=4` ([cloudbuild.yaml](../cloudbuild.yaml)) y `muchi-serve-api` / `muchi-process-search` a `MAX_INSTANCES=5` con `API_CONCURRENCY=20` ([deploy.env](../backend/config/deploy.env)), mientras la cola `muchi-searches` en Cloud Tasks despacha como máximo `1/s` (`maxConcurrentDispatches=2`).
  - **Limitador *token-bucket* en BFF y MCP**: [spike_arrest.py](../bff/server/spike_arrest.py) aplica cubetas en memoria acotada (`4096` claves LRU) por IP e instancia sobre `/api/*` y `/mcp/` (con cuota estricta para `POST /api/searches`, `/stock`, `/orders/links` y MCP `search_cards`), respondiendo `429` con `Retry-After` antes de tocar Firestore o Cloud Tasks.
  - ***Spike arrest* de 3 niveles en la API Go**: [spike_arrest.go](../backend/internal/handler/spike_arrest.go) separa presupuestos por instancia para tráfico autenticado general, operaciones pesadas (`createSearch`, `findCardOffers`, `checkStock`) y webhooks públicos (`429 rate_limited`).

## 4. Estrategia de pruebas por capas (desarrollo + QA adversaria)

| Capa | Punto de entrada | Qué verifica |
| --- | --- | --- |
| 1. Pruebas unitarias y puertas de compilación | `./test.sh` / `test.cmd`; `backend/build.sh` / `backend/build.cmd` | Suite Python del BFF (`pytest`), React Vitest, `gofmt` (tolerante a CRLF), `go vet`, validación OpenAPI y pruebas unitarias en Go |
| 2. Fuzzing nativo en Go | `go test -fuzz=...` | Corpus y fuzzing de propiedades en `FuzzValidateCreateAndCardName` ([search/fuzz_test.go](../backend/internal/search/fuzz_test.go)) y `FuzzSearchAndCardHandlers` ([handler/fuzz_test.go](../backend/internal/handler/fuzz_test.go)) |
| 3. QA de contrato en vivo (API) | `./qa.sh spec` / `qa.cmd spec` | Flujo completo sobre [openapi.yaml](../backend/openapi.yaml) con IDs encadenados (`POST /searches` → replay → `409` → worker → `results` → `GET /offers/{id}` → `stock` → `checkout` → `cancel` `409`), cartas, tiendas, salud y webhooks sin generar órdenes reales |
| 4. Fuzzing con semilla y OWASP (API) | `./qa.sh fuzz --seed 20261217`; `./qa.sh owasp` | Mutaciones reproducibles de JSON, esquemas, rutas, regex y Unicode (cero `5xx` y sobres `Error` válidos), más cobertura de `401`, aislamiento de `MUCHI_ADMIN_TOKEN`, CORS, límites `>1 MiB`, cabeceras y SSRF |
| 5. QA de caja negra del BFF y MCP | `./qa.sh bff` / `qa.cmd bff` | Cabeceras defensivas, `/api/config` sin tokens, ocultamiento de docs en `MUCHI_ENV=production`, `extra="forbid"`, rechazos `400` (`SearchInvalid`), validación de IDs de ruta, búsqueda en BFF y contratos/origen/espera en `/mcp/` vía [bff_check.py](../tools/qa/bff_check.py) |

Ejecución completa desde la raíz del repositorio vía [tools/qa/run.py](../tools/qa/run.py):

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
