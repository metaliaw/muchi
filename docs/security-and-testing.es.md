# Patrones de seguridad y prueba en MUCHI

Este documento resume los controles de seguridad y la estrategia de verificación aplicados en la API de MUCHI (`backend/`), alineados con [OWASP API Security Top 10](https://owasp.org/API-Security/) y con el flujo de verificación cruzada entre construcción y QA.

## 1. Autenticación y separación de privilegios

- **Comparación en tiempo constante (`authenticateToken`)**: los tokens *bearer* se comparan con `subtle.ConstantTimeCompare` y rechazan configuraciones vacías (*fail-closed*) con `401 unauthorized` en [handler.go](../backend/internal/handler/handler.go).
- **Separación entre cliente y operación administrativa**:
  - `MUCHI_API_TOKEN` habilita las rutas de consumo para el BFF (`muchi-web`).
  - `MUCHI_ADMIN_TOKEN` protege de forma exclusiva `POST /v1/stores/{store_id}/inventory/refresh` en [inventory_api.go](../backend/internal/handler/inventory_api.go); un token normal de cliente recibe `401`.
- **Webhooks externos firmados con HMAC**: `POST /v1/webhooks/woocommerce/{domain}/orders` valida la firma `X-WC-Webhook-Signature` contra `MUCHI_ORDER_WEBHOOK_SECRET` en [order_webhooks.go](../backend/internal/handler/order_webhooks.go) antes de procesar el cuerpo.
- **Frontera BFF**: el secreto `MUCHI_API_TOKEN` vive únicamente en Cloud Run del BFF (`muchi-web`), nunca en el navegador. La API no habilita CORS abierto (`OPTIONS` responde `405` sin `Access-Control-Allow-Origin`). Si en el futuro se requiere aislamiento adicional entre servicios en GCP, la vía recomendada es IAM en Cloud Run con OIDC por cuenta de servicio (dejando aparte la ruta pública de webhooks), evitando filtros por cabecera `Origin` o por IP dinámica de Cloud Run.

## 2. Validación de entrada, inyección y SSRF

- **Decodificación estricta en JSON**: `decodeJSON` limita el cuerpo a `1 MiB` (`io.LimitReader`), activa `DisallowUnknownFields()` y exige un único valor JSON (`ensureEOF`). El webhook acota igualmente el cuerpo a `1 MiB`.
- **Validación de identificadores de ruta (`readResourceID`)**: en [search_api.go](../backend/internal/handler/search_api.go), `search_id` y `order_id` se validan en el borde antes de consultar Firestore (rechaza vacío, `/`, `.`, `..`, `__*__` y longitudes mayores a 1500 bytes con `400 invalid_request`).
- **Validación de nombres de carta (`readCardName`)**: en [validation.go](../backend/internal/search/validation.go), compartido por metadata, autocompletado, nombre canónico, búsqueda de ofertas y creación de búsquedas:
  - Recorta espacios extremos y exige UTF-8 válido de hasta 200 bytes.
  - Rechaza con `400` caracteres de control ASCII, `<`, `>`, `;`, `` ` ``, `\`, comentarios SQL (`--`, `/*`, `*/`) y combinaciones de comillas con `=`, bloqueando payloads XSS/SQL antes de consultar catálogos externos o abrir abanicos a tiendas.
  - Preserva puntuación legítima de cartas (`'`, `//`, `()`, `+`, `?`, `!`, `:`, Unicode y emojis).
  - En consultas a Scryfall con regex (`autocomplete.go`), el texto se escapa además con `regexp.QuoteMeta` y escape de `/`.
- **Prevención de SSRF**: ni `/searches/{id}/stock` ni `/searches/{id}/checkout` aceptan URLs arbitrarias del cliente; operan sobre `offer_id` ya emitidos y almacenados por el servidor.

## 3. Endurecimiento de respuestas y resiliencia

- **Cabeceras defensivas (`hardenHeaders`)**: todas las respuestas incluyen `X-Content-Type-Options: nosniff`, `X-Frame-Options: DENY`, `Cache-Control: no-store` y `Referrer-Policy: no-referrer`.
- **Sanitización de `X-Request-ID` (`validRequestID`)**: solo se propaga un `X-Request-ID` entrante si cumple `[A-Za-z0-9_.-:]` y `<= 128` bytes; de lo contrario se genera uno interno (`req_<timestamp>`), evitando reflejo de HTML o inyección en cabeceras y logs.
- **Errores opacos (`writeErrorDescription`)**: cualquier fallo no controlado responde `500 internal_error` con `request_id` e `incident_id`, sin exponer mensajes internos de base de datos o red.
- **Aislamiento de *circuit breaker* (`updateSource` y `AnsweredMissing`)**: en [client.go](../backend/internal/sources/fetch/client.go) y [source_store.go](../backend/internal/repositories/source_store.go), las respuestas HTTP `400`, `404` y `429` no incrementan fallos consecutivos, evitando que una consulta inválida o carta inexistente abra el circuito global de Scryfall o de una tienda.
- **Acotación de latencia**: `findCardOffers` en [card_api.go](../backend/internal/handler/card_api.go) fija un límite de `45s` sobre una concurrencia máxima de `maxConcurrentSources = 4`, devolviendo ofertas parciales junto con la lista explícita de `faults` si alguna fuente agota el plazo.

## 4. Estrategia de pruebas (construcción + QA adversaria)

La verificación combina cuatro capas complementarias:

1. **Pruebas unitarias, fuzzing nativo en Go y puertas de compilación (`backend/build.sh` y `backend/build.cmd`)**: formato (`gofmt` tolerante a checkouts CRLF en Windows), análisis estático (`go vet ./...`), validación OpenAPI, suite Go por paquete (`go test ./...`) y fuzzers nativos (`FuzzValidateCreateAndCardName` en [fuzz_test.go](../backend/internal/search/fuzz_test.go) y `FuzzSearchAndCardHandlers` en [fuzz_test.go](../backend/internal/handler/fuzz_test.go), ejecutables con `go test -fuzz=...`).
2. **QA de contrato en vivo (`qa.sh spec` / `qa.cmd spec` en [tools/qa/](../tools/qa/run.py))**: recorre [openapi.yaml](../backend/openapi.yaml) de extremo a extremo con IDs reales encadenados (`POST /searches` → replay idempotente → conflicto `409` → worker en Cloud Tasks → `results` → `GET /offers/{id}` incluyendo casos parciales → `stock` → `checkout` → `cancel` `409`), además de endpoints de cartas, tiendas, salud y webhooks sin realizar compras ni mutar tiendas reales.
3. ***Fuzzy testing* reproducible con semilla (`qa.sh fuzz --seed ...`)**: muta cuerpos JSON (vacíos, truncados, tipos inválidos, `additionalProperties: false`), límites numéricos, cabeceras, segmentos de ruta y cadenas adversarias verificando que ninguna entrada produzca `5xx` ni rompa el esquema `Error`.
4. **Sondeo OWASP no destructivo (`qa.sh owasp`)**: verifica cobertura de `401` en todas las rutas protegidas, separación de `MUCHI_ADMIN_TOKEN`, rechazo de esquemas *bearer* inválidos, cabeceras de seguridad, CORS, límites >1 MiB, reflejo en `X-Request-ID`, ausencia de SSRF y bloqueo de rutas sensibles.

Ejecución completa contra local o producción:

```sh
MUCHI_API_URL=http://127.0.0.1:8080/v1 ./qa.sh all
```
