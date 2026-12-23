# El dólar de la tienda compara una oferta con Card Kingdom

[English](store-dollar.md) · **Español**

Card Kingdom (CK) es la lista de precios de referencia de Magic. Muchas tiendas
chilenas mantienen el precio en dólares que publica CK y ganan su margen inflando
el dólar con el que convierten. MUCHI muestra ese dólar inflado junto al precio de
cada oferta de Magic que puede comparar:

```text
dólar de la tienda = precio de la oferta en CLP ÷ precio de Card Kingdom en USD
```

Una oferta de CLP 5.000 por una carta que CK vende a US$ 4,00 muestra
`≈ $1.250 / USD CK`. La tienda convierte a 1.250 pesos por dólar.

## Cómo leerlo

El dólar de la tienda es una referencia, no un precio. Dice cuánto margen pone una
tienda sobre la misma carta, y por eso permite comparar tiendas aunque vendan
impresiones o condiciones distintas a precios distintos.

Se colorea frente al **MUCHI Dólar** (`muchi_dolar` en
[`bff/config/rates.defaults.yaml`](../bff/config/rates.defaults.yaml)), que se lee
de la configuración en cada respuesta: si el MUCHI Dólar cambia, los colores lo
siguen:

| Dólar de la tienda | Nivel | Se ve |
| --- | --- | --- |
| Más que el MUCHI Dólar | `above` | rojo, ▲ |
| Menos que el MUCHI Dólar | `below` | verde, ▼ |
| Igual | `equal` | neutro, sin flecha |

La comparación se hace sobre el número redondeado que ves. La flecha y la ayuda
repiten el nivel con palabras, así que el color nunca es la única señal.

Ninguno de los dos dólares sigue al dólar del mercado. El
[MUCHI Dólar](../README.es.md#el-muchi-dólar) es lo que MUCHI cobra por traer una
carta; el dólar de la tienda es lo que una tienda cobra por venderla. Compararlos
dice si una tienda está por encima o por debajo del cambio de MUCHI, no si alguno
es "justo".

## Qué compara y qué no

- **El precio de venta de CK para una copia casi nueva y en inglés.** Las tiendas
  también venden copias jugadas y en otros idiomas a menos precio, así que un
  dólar de tienda bajo puede reflejar la condición y no la generosidad. Cuando la
  oferta no es casi nueva o no está en inglés, la etiqueta termina en un asterisco
  (*), lleva borde punteado y su nota lo dice: el dólar real de la tienda es mayor
  que el número mostrado. Una oferta que no declara su condición ni su idioma se
  compara como casi nueva en inglés.
- **La misma impresión y el mismo acabado.** Una oferta foil se compara con el
  precio foil de CK y una etched con el suyo. Una carta sin precio de CK para ese
  acabado no muestra nada.
- **Solo ofertas de Magic en CLP.** Otros juegos y otras monedas no muestran nada.

## Cuándo MUCHI no muestra nada

Un precio de CK equivocado es peor que ninguno, así que MUCHI solo muestra el
dólar de la tienda cuando:

- la impresión detrás de la oferta es segura: el título de la tienda nombra una
  edición y un número de colección que la lista de impresiones confirma, o la
  edición tiene una sola impresión de esa carta;
- CK tiene precio para esa impresión y acabado; y
- los datos tienen como máximo siete días. Los datos de los últimos días se
  muestran con su fecha en la ayuda.

Hasta la primera actualización exitosa tras un despliegue, ninguna oferta lo
muestra.

## De dónde vienen los datos

La lista de precios propia de CK responde con un desafío de Cloudflare a los
clientes automáticos, y MUCHI no lo esquiva. [MTGJSON](https://mtgjson.com)
republica los precios de venta de CK cada día (cerca de las 06:15 UTC) bajo la
licencia MIT, y une sus propios ids con los de Scryfall. MUCHI agradece ese trabajo;
los datos van hasta un día atrás de CK.

Una tarea diaria (`muchi-api ck-prices`, ejecutada por Cloud Scheduler a las 06:45
UTC) descarga dos archivos de MTGJSON, los une y guarda `id de Scryfall → USD de CK`
en 256 documentos chicos de Firestore (`ck_prices`) más uno de resumen
(`ck_prices_meta`). Las ofertas solo llevan el id de Scryfall de su impresión; el
precio se lee cuando la oferta sale de la API, así que el caché de ofertas de 24
horas nunca lo congela. Una actualización fallida conserva los datos anteriores.
Mira el [despliegue](../backend/docs/operations/deployment.es.md#precios-de-card-kingdom).

## Dónde se ve

- La vista web, junto a cada precio, con un orden por dólar de la tienda.
- El [MCP](mcp.es.md) y los resultados del BFF: `ck_usd`, `ck_date`,
  `store_dollar` y `store_dollar_level` en cada oferta, los cuatro `null` a la vez
  cuando no hay un precio de CK seguro, más `store_dollar_caveat` (`condition`,
  `language`, `both` o `null`). La API expone `ck_usd` y `ck_date` (mira
  [`openapi.yaml`](../backend/openapi.yaml)).
