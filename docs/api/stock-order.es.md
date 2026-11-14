# Comprobar el stock antes de coronar

[English](stock-order.md) · **Español**

Septiembre 2026 · la conversación entre el BFF y la API

## Por qué se pregunta

El front corona la oferta más barata de cada carta. Un precio barato sobre una
carta agotada no es una recomendación: es una visita perdida a la tienda. Antes
de coronar, MUCHI vuelve a preguntar —de la barata a la cara— hasta que una
tienda confirme que sí la tiene.

La consulta a la tienda vive del lado de la API: el worker ya sabe hablarle a cada
proveedor, con su adaptador y su tope de tiempo. Repetir esa lógica en el BFF la
publicaría dos veces y duplicaría el tráfico que las tiendas reciben de nosotros.
Por eso el BFF no visita nada: decide a quién preguntar y en qué orden.

## El contrato

```
POST /v1/searches/{search_id}/stock
{"offers": ["offer-1", "offer-2"]}
```

```
200
{"offers": [
  {"id": "offer-1", "stock_status": "unavailable", "stock_quantity": 0},
  {"id": "offer-2", "stock_status": "available",   "stock_quantity": 3}
]}
```

- `id` es el mismo `id` que la oferta ya trae en `/searches/{id}/results`. Una
  URL elegida por quien llama se rechaza con 404: esto no es un proxy.
- `stock_quantity` es opcional. **Ausente** significa "la Tienda no lo Declara",
  y **cero** significa "se Preguntó y no hay". Son estados distintos y MUCHI los
  muestra distinto. Shopify dice si una variante se vende, no cuántas quedan;
  Jumpseller sí cuenta.
- Una tienda que no contesta responde `unknown`, no un error: quien pregunta
  pasa a la siguiente oferta en vez de perder la búsqueda entera.

## Las tres respuestas y la corona

| La tienda dice | MUCHI entiende | La corona |
| --- | --- | --- |
| `available` | Sí la tiene | Se la queda, y la ronda termina |
| `unavailable` o cero unidades | No la tiene | Pasa a la siguiente |
| `unknown` | No lo declara | Queda de reserva; se sigue preguntando |

Una duda no cierra la ronda. Entre una duda barata y un sí caro, la corona es
del sí: la recomendación existe para que alguien compre, y una carta que no
llega no es una compra barata. La duda solo corona cuando nadie confirmó, y una
carta donde todas negaron se queda **sin** corona.

## El tope

`/api/searches/{id}/stock` pregunta **por rondas**: la primera candidata de
cada tipo de carta viaja en una sola consulta, y solo los tipos que no
confirmaron pasan a la siguiente ronda. El costo crece con la duda, no con el
largo de la lista, y `stock_check_limit` —hoy 3, en
[`bff/config/offers.defaults.yaml`](../../bff/config/offers.defaults.yaml)— le pone
techo.

No se pregunta por una oferta ya agotada, ni por una sin cambio a pesos —no
compite por la corona—, ni por una que la API no nombró con un `id`. Ni por una
que el navegador ya confirmó: el `POST` de la misma ruta recibe
`{"checks": [{"offer_id": "...", "available": true}]}` y arranca las rondas
desde ahí. Una tienda que le contestó al comprador no necesita contestarnos
también a nosotros. El `GET` es ese mismo camino sin nada sabido.

**Un toque pregunta por una oferta sola.** Elegir una oferta en la lista
confirma esa tienda y nada más. Cuando el navegador la alcanza —Shopify, con
CORS abierto— la pregunta ni siquiera llega acá: viaja como `checks` con
`ask=false`. Cuando no la alcanza —una tienda leída de listas de Moxfield, un
catálogo que no sirve JSON— el mismo `POST` recibe
`{"checks": [], "asking": ["<offer_id>"]}` y preguntamos nosotros, con el `plan`
recortado a esa oferta. Sin ese recorte el toque quedaba sin respuesta, o
costaba la ronda entera.

**El tope es de la pregunta, no de la corona.** Son dos listas: `ranking` —todas
las ofertas en pie de cada carta, de la barata a la cara— decide quién compite,
y `plan` —sus primeras `stock_check_limit`— decide a quién visitamos nosotros.
Una oferta que el navegador confirmó compite aunque esté en el puesto nueve,
porque confirmarla no nos costó una visita. Confundir las dos listas deja la
corona en la duda más barata teniendo un sí más arriba, que es exactamente lo
que pasaba con `cartasmagicsur.cl`.

## Lo que queda fuera de alcance

Una tienda detrás de un desafío de bot no se puede comprobar. `cartasmagicsur.cl`
responde `429` con `x-vercel-mitigated: challenge` a cualquier cliente que no sea
un navegador con JavaScript, y scry.cl —que la indexa— no publica su stock. Esa
oferta queda en `unknown` para siempre, y por eso la regla de arriba existe: sin
ella, la duda más barata se quedaría la corona sin que nadie la haya confirmado.

Esto es distinto de [`verify_stock`](../optional-reverification.es.md), que
re-verifica toda oferta candidata durante la búsqueda y nace apagada por su
carga. Acá se pregunta al final, de a una, y solo mientras ninguna confirme.
Ese mismo documento cuenta qué ofertas alcanza el navegador por su cuenta y
cuánto dura lo que confirmó.
