# Guía de uso del MCP público de MUCHI

[English](mcp.md) · **Español**

MUCHI expone su catálogo y las ofertas de las tiendas por el Model Context
Protocol (MCP). Un agente compatible puede buscar cartas desde un chatbot; no
necesita abrir el sitio ni conocer el token de MUCHI API.

## Conectar un chatbot

En la configuración MCP del chatbot, agrega un servidor remoto con estos datos.
Los nombres exactos de los campos cambian según el cliente:

| Campo | Valor |
| --- | --- |
| Nombre | MUCHI |
| Transporte | Streamable HTTP |
| URL | `https://muchitcg.cl/mcp/` |
| Autenticación | Ninguna |

El endpoint es público y no pide cuenta, API key ni token. La conexión se
configura una vez; después puedes pedirle búsquedas en la conversación. El
chatbot debe admitir servidores MCP remotos por Streamable HTTP.
El BFF mantiene `MUCHI_API_TOKEN` en el servidor; nunca se lo entregues al
chatbot.

Al conectar, confirma que aparezcan las herramientas `search_cards` y
`get_search_results`.

Para desarrollo local, conecta a `http://127.0.0.1:8000/mcp/` después de
iniciar el BFF según el [README](../README.es.md).

## Probar una búsqueda pública

Usa una carta para comprobar que el servidor inicia la búsqueda y devuelve sus
ofertas. En cualquier cliente MCP, llama a `search_cards` con estos argumentos:

```json
{"decklist":"1 Sol Ring","game":"magic","match":"exact","kind":"single"}
```

Guarda el `search_id` de la respuesta. La búsqueda puede empezar con estado
`queued`; consulta `get_search_results` con ese ID, `after: 0`, `match: exact` y
`sort_by: price_asc`. Si `state.done` sigue en `false`, espera unos segundos y
vuelve a consultar. Al terminar, comprueba que `items` incluya Sol Ring y que
`state.done` sea `true`. El resumen informa cuántas ofertas y tiendas encontró.
El precio puede cambiar a medida que las tiendas actualizan sus catálogos.

## Pedir una búsqueda

Especifica MUCHI y las cartas. Si no das más opciones, se usa Magic, coincidencia
exacta y cartas sueltas.

```text
Busca en MUCHI estas cartas de Magic:
1 Sol Ring
4 Lightning Bolt
2 Counterspell
Espera a que termine la búsqueda, recoge todas las páginas y ordénalas
por precio ascendente. Devuelve tienda, precio, stock y enlace.
```

Para productos sellados, dilo expresamente:

```text
Busca en MUCHI una caja sellada de [nombre del producto].
Espera los resultados finales y ordénalos por precio ascendente.
```

No necesitas escribir la URL en cada petición. Si el chatbot tiene otros
servidores conectados, decir «en MUCHI» ayuda a elegir este.

## Cómo continúa la búsqueda

`search_cards` inicia una búsqueda en la API de MUCHI y devuelve un
`search_id`. El trabajo continúa en el servidor aunque el chatbot todavía no
consulte el resultado.

El agente llama a `get_search_results` con ese identificador. Mientras
`state.done` sea `false`, espera un momento y vuelve a consultar. Cuando
`has_more` sea `true`, pasa el `cursor` recibido como `after` para recoger la
página siguiente. Termina cuando la búsqueda acabó y ya no quedan páginas.

Puedes pedir al chatbot que espere hasta terminar. Si la conversación se
interrumpe, guarda el `search_id` y pídele que retome la búsqueda mientras la
API todavía conserve sus resultados.

## Orden de las ofertas

Pide el orden que necesitas. `get_search_results` acepta:

- `price_asc`: de menor a mayor precio CLP; es el orden inicial.
- `price_desc`: de mayor a menor precio CLP.

El orden se aplica dentro de cada tipo de carta, y las ofertas sin conversión
a CLP quedan al final. La respuesta incluye tienda, precio, moneda, stock,
enlace y señales de precio sospechoso cuando la fuente las informa.

MCP no recibe la ubicación de quien pregunta. El sitio puede ordenar por
cercanía con el permiso del navegador; esa ubicación no se envía a MUCHI. MCP
puede ordenar por precio, no por «cerca de mí».

## Herramientas

### `search_cards`

Inicia una búsqueda y devuelve su `search_id` y estado inicial. La búsqueda se
procesa en segundo plano y queda persistida por la API de MUCHI.

| Argumento | Tipo | Valor inicial | Uso |
| --- | --- | --- | --- |
| `decklist` | texto | — | Una carta por línea; acepta `4 Sol Ring` o `Sol Ring`. |
| `game` | texto | `magic` | Juego reconocido por MUCHI API. |
| `match` | `exact` o `includes` | `exact` | Cómo comparar el nombre de la carta. |
| `kind` | `single` o `sealed` | `single` | Cartas sueltas o productos sellados. |

La lista admite hasta 100 entradas, con cantidades de 1 a 99. Las líneas que
no se puedan interpretar hacen fallar la herramienta; no se descartan en
silencio.

Ejemplo de `decklist`:

```text
1 Sol Ring
4 Lightning Bolt
2 Counterspell
```

La respuesta incluye el identificador, el estado, el progreso, las entradas
encontradas y las que fallaron. Guarda `search_id` para leer las ofertas.

### `get_search_results`

Lee el estado actual, hasta 50 entradas de la lista y una lista plana de sus
ofertas. `item_position` relaciona cada oferta con su entrada.

| Argumento | Tipo | Valor inicial | Uso |
| --- | --- | --- | --- |
| `search_id` | texto | — | Identificador devuelto por `search_cards`. |
| `after` | entero | `0` | Cursor de la página anterior. |
| `match` | `exact` o `includes` | `exact` | Usa el modo que enviaste al crear la búsqueda. |
| `sort_by` | `price_asc` o `price_desc` | `price_asc` | Ordena por precio CLP dentro de cada tipo de carta. |

La página contiene hasta 50 entradas de la lista y sus ofertas. `item_position`
relaciona cada oferta con su entrada. El cursor sirve para pedir la página
siguiente.

## Límites y seguridad

- MCP solo inicia búsquedas y lee sus resultados; no crea pedidos ni compra.
- Las búsquedas usan las validaciones, la presentación y la API ya existentes.
- Cualquier agente que alcance la URL puede iniciar búsquedas. La API interna y
  su token siguen del lado servidor.
- El transporte acepta los hosts del sitio y las direcciones locales de
  desarrollo para frenar solicitudes con un host ajeno.
- Firebase Hosting reenvía el host de servicio de Cloud Run. Si cambia la URL
  del servicio, actualiza también ese host permitido en `MCP_HOSTS` de
  `bff/server/mcp.py`.

La API conserva los resultados y aplica su propio vencimiento. Un agente debe
guardar el identificador recibido mientras los resultados sigan disponibles.
