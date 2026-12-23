# Cómo funciona y cómo usar el MCP público de MUCHI

[English](mcp.md) · **Español**

MUCHI expone su buscador de cartas y productos sellados mediante el **Model Context Protocol (MCP)** sobre **Streamable HTTP**. Cualquier chatbot, IDE o script compatible puede iniciar búsquedas y consultar ofertas de tiendas sin abrir la interfaz web ni conocer `MUCHI_API_TOKEN`.

---

## 1. Cómo funciona internamente

El servidor MCP vive dentro del mismo BFF FastAPI ([main.py](../bff/server/main.py), montado en `/mcp`) y está implementado en [mcp.py](../bff/server/mcp.py). Reutiliza exactamente las mismas reglas de dominio, validación de listas y presentación CLP que usa la interfaz React ([presenter.py](../bff/server/presenter.py)).

### Transporte: Streamable HTTP sin estado + SSE

`mcp_app` se construye con dos decisiones explícitas para Cloud Run:

- **`stateless_http=True`**: cada llamada `POST /mcp/` es independiente y no exige afinidad de sesión en memoria. Cloud Run puede escalar a cero o repartir peticiones entre varias instancias sin romper al agente.
- **`json_response=False` (SSE)**: las respuestas viajan como `text/event-stream`, lo que permite emitir notificaciones `notifications/progress` en tiempo real mientras el servidor espera avance de la búsqueda.

### Flujo de búsqueda y espera cooperativa (`wait_seconds`)

Las búsquedas en MUCHI son asíncronas: la API en Go encola el trabajo en Cloud Tasks y un worker consulta las tiendas. Para evitar que el agente queme decenas de turnos haciendo *polling* inmediato —y a la vez evitar timeouts HTTP en mazos grandes—, [mcp.py](../bff/server/mcp.py) implementa **espera cooperativa acotada** (`wait_until_done`):

```mermaid
sequenceDiagram
    actor Agent as Agente / Cliente MCP
    participant MCP as BFF MCP (/mcp/)
    participant API as API Go (muchi-serve-api)
    participant Worker as Worker + Tiendas

    Agent->>MCP: POST /mcp/ · tools/call search_cards (decklist)
    MCP->>API: POST /v1/searches (Bearer MUCHI_API_TOKEN)
    API-->>Worker: Encola búsqueda asíncrona
    API-->>MCP: SearchState (queued / running)
    MCP-->>Agent: { search_id, state }

    Agent->>MCP: POST /mcp/ · tools/call get_search_results<br/>(search_id, wait_seconds=15, progressToken)
    loop Cada 1.5 s hasta done=true o vencer wait_seconds (0–30 s)
        MCP->>API: GET /v1/searches/{id} (asyncio.to_thread)
        API-->>MCP: SearchState (processed / total, current_card)
        MCP-->>Agent: SSE notifications/progress (si envió progressToken)
    end
    MCP->>API: GET /v1/searches/{id}/results?after=0
    API-->>MCP: Ítems y snapshots de ofertas
    MCP-->>Agent: SSE resultado final (state, items, offers en CLP, cursor, has_more)
```

- **Búsquedas cortas (1–5 cartas)**: una sola llamada a `get_search_results` (espera por defecto de `15` s, configurable hasta `30` s) suele devolver `state.done: true` con todas las ofertas listas.
- **Listas largas (hasta 100 cartas)**: si el plazo `wait_seconds` vence antes de terminar, la herramienta devuelve el avance parcial (`done: false`, `processed`, `current_card`) sin caer en timeout de cliente (~60 s) ni de Cloud Run (`120 s`). El agente simplemente vuelve a invocar `get_search_results` con el mismo `search_id`.
- **No bloqueo del event loop**: las llamadas HTTP síncronas hacia la API interna corren en `asyncio.to_thread(...)`, y la pausa entre sondeos usa `await asyncio.sleep(...)`.

---

## 2. Cómo conectarlo y usarlo

### A. Desde un chatbot o IDE (Claude, ChatGPT, Cursor, VS Code)

Agrega un servidor MCP remoto en la configuración del cliente:

| Campo | Valor |
| --- | --- |
| Nombre | `MUCHI` |
| Transporte | `Streamable HTTP` |
| URL pública | `https://muchitcg.cl/mcp` (o `https://muchi-507614.web.app/mcp`) |
| URL local | `http://127.0.0.1:8000/mcp` (tras levantar el BFF según [README.es.md](../README.es.md)) |
| Autenticación | Ninguna (`MUCHI_API_TOKEN` permanece solo en el servidor) |

Al conectar, verifica que aparezcan las herramientas `search_cards` y `get_search_results`.

La URL funciona con o sin la barra final: `/mcp` y `/mcp/` atienden el mismo servidor. El BFF reescribe la ruta en lugar de redirigir, porque muchos clientes MCP no siguen un `307` en un `POST`.

**Ejemplo de pedido para cartas sueltas:**

```text
Busca en MUCHI estas cartas de Magic:
1 Sol Ring
4 Lightning Bolt
2 Counterspell
Espera a que termine la búsqueda, recoge todas las páginas y ordénalas
por precio ascendente. Devuelve tienda, precio en CLP, stock y enlace.
```

**Ejemplo para producto sellado:**

```text
Busca en MUCHI producto sellado para "Foundations Play Booster".
Espera los resultados finales y ordénalos por precio ascendente.
```

### B. Desde Python con el SDK oficial `mcp`

El entorno del BFF ([requirements-web.txt](../bff/requirements-web.txt)) ya incluye el cliente oficial `Streamable HTTP`:

```python
import asyncio
import json
from mcp import ClientSession
from mcp.client.streamable_http import streamable_http_client

MCP_URL = "https://muchitcg.cl/mcp"


async def main():
    async with streamable_http_client(MCP_URL) as (read, write):
        async with ClientSession(read, write) as session:
            await session.initialize()

            started = await session.call_tool(
                "search_cards",
                {"decklist": "1 Sol Ring", "game": "magic", "match": "exact", "kind": "single"},
            )
            search_id = json.loads(started.content[0].text)["search_id"]

            while True:
                reply = await session.call_tool(
                    "get_search_results",
                    {"search_id": search_id, "wait_seconds": 20, "sort_by": "price_asc"},
                )
                page = json.loads(reply.content[0].text)
                if page["state"]["done"]:
                    print(f"Ofertas encontradas: {len(page['offers'])}")
                    break


asyncio.run(main())
```

### C. Directo por HTTP JSON-RPC 2.0 (`curl`)

En modo `Streamable HTTP` con SSE, toda petición `POST /mcp` debe enviar `Accept: application/json, text/event-stream`:

```sh
# 1. Inicializar y verificar el servidor
curl -sS -N https://muchitcg.cl/mcp \
  -H "Content-Type: application/json" \
  -H "Accept: application/json, text/event-stream" \
  -d '{
    "jsonrpc": "2.0",
    "id": 1,
    "method": "initialize",
    "params": {
      "protocolVersion": "2025-03-26",
      "capabilities": {},
      "clientInfo": {"name": "curl-test", "version": "1.0"}
    }
  }'

# 2. Crear una búsqueda
curl -sS -N https://muchitcg.cl/mcp \
  -H "Content-Type: application/json" \
  -H "Accept: application/json, text/event-stream" \
  -d '{
    "jsonrpc": "2.0",
    "id": 2,
    "method": "tools/call",
    "params": {
      "name": "search_cards",
      "arguments": {"decklist": "1 Sol Ring", "game": "magic"}
    }
  }'

# 3. Esperar resultados con progreso SSE (reemplaza SEARCH_ID)
curl -sS -N https://muchitcg.cl/mcp \
  -H "Content-Type: application/json" \
  -H "Accept: application/json, text/event-stream" \
  -d '{
    "jsonrpc": "2.0",
    "id": 3,
    "method": "tools/call",
    "params": {
      "name": "get_search_results",
      "arguments": {"search_id": "SEARCH_ID", "wait_seconds": 20, "sort_by": "price_asc"},
      "_meta": {"progressToken": "p-1"}
    }
  }'
```

---

## 3. Referencia de herramientas

### `search_cards`

Valida la lista, crea una búsqueda persistida en la API de MUCHI y devuelve `{ "search_id": "...", "state": { ... } }`.

| Argumento | Tipo | Valor inicial | Descripción |
| --- | --- | --- | --- |
| `decklist` | texto | — | Una entrada por línea (`4 Sol Ring` o `Sol Ring`), entre `1` y `20 000` caracteres. |
| `game` | texto | `"magic"` | Clave de juego reconocida por la API (`1–50` caracteres). |
| `match` | `"exact"` \| `"includes"` | `"exact"` | Coincidencia exacta o inclusiva sobre derivados del nombre. |
| `kind` | `"single"` \| `"sealed"` | `"single"` | Cartas sueltas o producto sellado. |
| `wait_seconds` | entero | `0` | Espera opcional en servidor (`0–30` s) antes de devolver el estado inicial. |

**Reglas de lista**: admite `1–100` entradas y `1–99` copias por entrada. Si una línea no puede interpretarse, la herramienta devuelve error (`isError: true`) indicando qué línea revisar en vez de ignorarla en silencio.

### `get_search_results`

Espera de forma acotada si la búsqueda sigue activa y devuelve el estado actual, hasta 50 entradas de la lista y una lista plana de ofertas presentadas en CLP.

| Argumento | Tipo | Valor inicial | Descripción |
| --- | --- | --- | --- |
| `search_id` | texto | — | Identificador devuelto por `search_cards` (validado con `is_valid_resource_id`). |
| `after` | entero | `0` | Cursor de paginación (`>= 0`); `0` para la primera página. |
| `match` | `"exact"` \| `"includes"` | `"exact"` | Debe coincidir con el modo usado al crear la búsqueda. |
| `sort_by` | `"price_asc"` \| `"price_desc"` \| `"dollar_asc"` \| `"dollar_desc"` | `"price_asc"` | Orden dentro de cada tipo de carta (`card_type`) por `price_clp` o por `store_dollar` (`dollar_asc` pone primero la oferta más cercana al precio de Card Kingdom). Las ofertas sin ese valor quedan al final. |
| `comparable_only` | booleano | `false` | Deja solo ofertas con dólar de tienda que comparan la misma copia que Card Kingdom (sin `store_dollar_caveat`). |
| `max_store_dollar` | entero | — | Deja solo ofertas con `store_dollar` igual o menor a este valor (`> 0`). Las que no tienen dólar de tienda se descartan. |
| `in_stock` | booleano | `false` | Deja solo ofertas con stock disponible. |
| `compact` | booleano | `true` | Las filas traen solo lo que decide una compra (ver abajo). Con `false`, las filas son las completas que dibuja la web. |
| `limit` | entero | `20` | Máximo de ofertas por `card_type` (`1–200`), después de filtrar y ordenar. `summary.truncated` dice si calzaron más. |
| `wait_seconds` | entero | `15` | Segundos máximos (`0–30` s) que el servidor espera si `state.done` es `false`. |

**Paginación y cruce**:
- Cada oferta incluye `item_position` para relacionarla con su entrada en `items`, además de tienda, precio original, `price_clp`, stock, URL y alertas de precio sospechoso.
- Las ofertas de Magic en CLP también pueden traer el [dólar de la tienda](store-dollar.es.md): `ck_usd` (precio de Card Kingdom para la misma impresión y acabado), `ck_date` (el día de ese dato), `store_dollar` (pesos por dólar de Card Kingdom que aplica la tienda) y `store_dollar_level` (`"above"`, `"below"` o `"equal"` frente al MUCHI Dólar vigente). Los cuatro primeros son `null` a la vez cuando MUCHI no tiene un precio de Card Kingdom seguro. `store_dollar_caveat` agrega `"condition"`, `"language"` o `"both"` cuando la copia no es casi nueva o no está en inglés (el precio de Card Kingdom es de una copia casi nueva en inglés), así que el dólar real de la tienda es mayor que `store_dollar`; es `null` cuando la copia compara lo mismo.
- Primero se filtra, después se ordena y al final se aplica `limit`. Una fila compacta conserva `offer_id`, `card_label`, `card_type`, `item_position`, `best`, `store`, `amount`, `currency`, `price_clp`, `url`, `treatment`, `language`, `edition`, `finish`, `stock_status`, `stock_quantity` y los cinco campos de Card Kingdom; `image`, `pills`, `metadata`, `locations` y el resto son de la vista web.
- `summary` sigue los filtros y responde la pregunta del dólar de tienda sin leer cada fila: `offers` y `stores` (lo que calzó), `lowest_clp`, `returned` y `truncated` (lo que dejó `limit`), `comparable_offers` (las que tienen dólar de tienda y ninguna salvedad), `store_dollar_median` y `best_store_dollar` (la comparable más baja: `offer_id`, `store`, `card_label`, `store_dollar`, `amount`, `currency`, `url`; ambos `null` si nada compara) y `offers_without_ck` (las que no tienen precio de Card Kingdom).
- Si `has_more` es `true`, pide la página siguiente pasando el `cursor` devuelto en `after` (con `wait_seconds: 0`, ya que la búsqueda terminó).
- MCP nunca recibe ubicación geográfica del usuario: ordena por precio o por dólar de tienda, no por cercanía.

---

## 4. Seguridad, límites y verificación

- **Solo lectura y búsqueda**: MCP no expone endpoints de carrito de compra, creación de órdenes ni webhooks.
- **Secreto aislado**: `MUCHI_API_TOKEN` nunca sale de `muchi-web`.
- **Protección de Host y Origin (`TransportSecuritySettings`)**: [mcp.py](../bff/server/mcp.py) activa protección contra *DNS rebinding* y solo acepta los hosts declarados en `MCP_HOSTS` (`muchitcg.cl`, `muchi-507614.web.app`, el host de servicio de Cloud Run y `localhost`/`127.0.0.1`) y orígenes en `MCP_ORIGINS`. Peticiones con `Host` desconocido responden `421` y con `Origin` ajeno responden `403`.
- **Validación de entrada**: `is_valid_resource_id` en [search.py](../bff/muchi/mtg/search.py) bloquea `search_id` reservados o malformados antes de tocar la API, y la API aplica `readCardName` contra payloads XSS/SQLi (`400`, reportado como `isError: true` en MCP sin `5xx`).
- ***Spike arrest* por IP e instancia**: [spike_arrest.py](../bff/server/spike_arrest.py) limita tanto el ritmo general de llamadas a `/mcp/` (`429` con `Retry-After`) como la cuota de creación de búsquedas en `search_cards` para evitar inundar la cola asíncrona.
- **Cómo ejecutar las pruebas del MCP**:
  - Suite unitaria rápida (handshake, `Host`/`Origin`, progreso SSE, timeout parcial y rechazos): [test_mcp.py](../bff/tests/test_mcp.py) mediante `./test.sh` o `test.cmd`.
  - Suite de caja negra contra entorno real: sección MCP de [bff_check.py](../tools/qa/bff_check.py) mediante `./qa.sh bff` o `qa.cmd bff`.
