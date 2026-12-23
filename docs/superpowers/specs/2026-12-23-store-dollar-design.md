# El dólar de la tienda: precio frente a Card Kingdom

Estado: aprobado con ajustes (2026-12-23). Fecha: 2026-12-23.

## Intención

Card Kingdom (CK) es la fuente de verdad de precios de Magic. Muchas tiendas
chilenas mantienen el precio en dólares de CK y ganan su margen inflando el
dólar con el que convierten. Ese dólar implícito es un indicador importante de
qué tan cara está una oferta, y hoy nadie lo ve.

Para cada oferta de Magic en pesos, MUCHI muestra junto al precio el
**dólar de la tienda**: precio en CLP dividido por el precio de CK en USD. Es
la contraparte del Muchi dólar (`bff/config/rates.defaults.yaml`): ese es el
cambio que MUCHI cobra al comprar, este es el cambio que la tienda aplica al
vender. Ninguno sigue al dólar de mercado, y la documentación lo dice.

Además, las ofertas se pueden ordenar por tienda y por dólar de la tienda.

## Metas

- Mostrar el dólar de la tienda y, en su ayuda, el precio de CK en USD, en cada
  oferta de Magic en CLP cuya impresión se conoce.
- Guardar los precios de CK de forma barata y sin mantenimiento manual.
- Documentar el concepto junto al Muchi dólar.
- Colorear el indicador contra el Muchi dólar vigente: rojo si la tienda
  cobra más por dólar, verde si cobra menos.
- Selector "Ordenar por": precio, tienda, dólar de la tienda, cerca mío.
- Mostrar los mismos valores en el MCP.

## No metas

- No es el dólar de mercado ni lo reemplaza. No se compara contra él.
- No hay otros umbrales que el Muchi dólar: el color solo compara contra él.
- Solo Magic. Solo ofertas en CLP. Sin precios de compra (buylist) de CK.
- No se toca el criterio de reparto "Concentrar en una tienda".

## Antimetas

- Mostrar un precio de CK de otra impresión. Si la impresión no se conoce con
  certeza, no se muestra nada.
- Congelar un precio de CK viejo dentro del caché de ofertas (24 horas más el
  TTL de resultados).
- Guardar un precio por oferta o por búsqueda.
- Esquivar el bloqueo de Cloudflare de la API de CK.

## Restricciones y hallazgos

- `api.cardkingdom.com/api/v2/pricelist` responde un desafío de Cloudflare a
  cualquier cliente automático. Fuera de alcance.
- MTGJSON republica los precios de CK cada día (~06:15 UTC), sin bloqueo:
  - `https://mtgjson.com/api/v5/AllPricesToday.json.gz`, 5,6 MB, 115.193
    uuids, 101.153 con precio CK. Forma: `data[uuid].paper.cardkingdom.retail.{normal|foil|etched}.{fecha}: USD`.
  - `https://mtgjson.com/api/v5/csv/cardIdentifiers.csv.gz`, 15 MB, une `uuid`
    con `scryfallId`.
  - Un día de retraso respecto de CK; fuente de terceros.
- Las ofertas no saben su impresión. El backend la deduce del título de la
  tienda (edición y número) en `internal/search/prints.go`, y `CardPrint` hoy no
  guarda el id de Scryfall.
- Las ofertas de Moxfield ya traen `ck_usd` y `clp_per_ck_usd` en `Metadata`
  (`internal/stores/moxfield/inventory.go`).
- Los trabajos programados siguen el patrón de `deploy-sweeper.sh`: función
  HTTP más Cloud Scheduler.

## Enfoques considerados

1. **Instantánea diaria por id de Scryfall, repartida en 256 documentos de
   Firestore (elegido).** Un trabajo diario cruza los dos archivos y guarda
   `scryfall_id → USD`. Cada consulta lee un documento chico, con memoria
   local. Barato, sin piezas sueltas; agrega un trabajo y ~20 MB de descarga.
2. **Cargar todo en memoria al arrancar cada instancia.** Sin almacenamiento,
   pero 20 MB por arranque en Cloud Run: lento y caro.
3. **Solo las listas de Moxfield.** Gratis, pero cubre pocas tiendas y su
   cambio es el configurado por nosotros, no uno medido. No sirve como
   referencia común.

## Diseño

### Datos: trabajo `ck-prices`

- Nuevo comando `muchi-api ck-prices` junto a `sweep` y `release`.
- Dónde corre: en Google Cloud, en el mismo proyecto que el resto. Una función
  HTTP gen2 (Cloud Run por debajo, sin instancias mínimas, como el barredor),
  llamada una vez al día por Cloud Scheduler después de las 06:30 UTC. Escribe
  en el mismo Firestore que lee la API. El mismo comando se puede correr a mano
  desde una máquina con credenciales, y tras el primer despliegue se dispara una
  vez a mano para no esperar al día siguiente. Mientras no hay instantánea, el
  indicador simplemente no aparece.
- Descarga ambos archivos en streaming, sin cargarlos enteros. Cruza
  `uuid → scryfallId` y toma el último precio `retail` de CK por acabado
  (`normal`, `foil`, `etched`).
- Escribe la colección `ck_prices`: 256 documentos, uno por los dos primeros
  caracteres hexadecimales del id de Scryfall. Cada uno guarda
  `{ id: [normal, foil, etched] }` con precios en centavos enteros (0 cuando no
  hay), más la fecha de los datos. Cada documento queda en decenas de KB, lejos
  del límite de 1 MB.
- Documento `ck_prices/_meta`: fecha de los datos, cantidad de precios, hora de
  la corrida.
- Todo o nada: si cualquier descarga o cruce falla, no se escribe nada y queda la
  instantánea anterior. El fallo se registra.

### Identificar la impresión

- `model.CardPrint` gana `ScryfallID`, llenado por el cliente de Scryfall.
- En `offer_shaping.go`, cuando la oferta resuelve su impresión por edición y
  número exactos, o cuando la edición tiene una sola impresión de esa carta, se
  guarda `Metadata["scryfall_id"]`. Una edición con varias impresiones y sin
  número no resuelve: no hay precio de CK.
- El id es estable, así que puede vivir dentro del caché de ofertas.

### Consulta al leer

- Al servir ofertas, el backend lee el documento del prefijo, con caché en
  memoria de una hora, y agrega al DTO `ck_usd` (decimal como texto).
- Acabado de la oferta: `foil` → foil, `etched` → etched, el resto → normal.
- Las ofertas de Moxfield usan su `ck_usd` de `Metadata` y no consultan.
- Si la instantánea tiene más de 7 días, no se agrega nada (hipótesis mía; ver
  más abajo). Entre 1 y 7 días se muestra, y la fecha va en la ayuda.

### BFF

- `build_offer` (`bff/server/presenter.py`) agrega `ck_usd` y `store_dollar`
  (entero: `price_clp / ck_usd`, redondeado) cuando la moneda es CLP, hay
  `ck_usd` y el juego es Magic. En cualquier otro caso, `None`.
- Agrega también `store_dollar_level`: `"above"` si `store_dollar` supera el
  Muchi dólar, `"below"` si está por debajo, `"equal"` si coinciden. El Muchi
  dólar se lee con `load_rate_settings()` en cada respuesta, nunca se copia a
  otro lugar: si evoluciona (otro valor, un valor por tienda), el color lo sigue
  sin tocar el front.
- Un solo cálculo en el presentador: el front dibuja, no decide.
- Se actualizan los contratos documentados en `docs/bff/`.
- El MCP muestra los mismos campos (`ck_usd`, `ck_date`, `store_dollar`,
  `store_dollar_level`): arma sus ofertas con `presenter.build_results`, así que
  basta una prueba y su documentación en `docs/mcp.md`. No se agrega orden por
  dólar de la tienda al MCP en esta versión.

### Vista

- Junto a `.mu-precio` en `OfferList.jsx`: `≈ $1.180 / USD CK`, pequeño.
- Color: rojo para `above`, verde para `below`, neutro para `equal` y para lo
  que no tiene dato. El color no va solo: `above` lleva ▲ y `below` ▼, y la
  ayuda lo dice con palabras, para quien no distingue colores. Los colores usan
  los tokens de `frontend/src/styles` y mantienen contraste en los temas.
- Ayuda al pasar el cursor: "Card Kingdom: US$ 3,99 (precios de ayer). La
  tienda cobra $1.180 por cada dólar de CK."
- Textos en `frontend/src/locales/es.json` y `en.json`.
- Selector "Ordenar por" (precio, tienda, dólar de la tienda, cerca mío) reemplaza el botón
  "Cerca mío". El valor por defecto no cambia: cerca mío si el navegador da la
  ubicación, precio si no. Orden por tienda: alfabético por nombre de tienda,
  desempate por precio. Orden por dólar de la tienda: menor primero, y las ofertas
  sin dato van al final. Se retiran las claves de texto que quedan sin uso.

### Documentación

- Nuevo `docs/store-dollar.md` y `docs/store-dollar.es.md`: qué es, cómo se
  calcula, qué compara (precio de CK en estado casi nuevo; las tiendas venden
  otras condiciones), de dónde vienen los datos y su retraso, y su relación con
  el Muchi dólar y el dólar de mercado. Atribución a MTGJSON.
- Enlaces desde el comentario de `rates.defaults.yaml`, `docs/bff/config.md`,
  `backend/README.md` (Sources and Prices) y `docs/architecture.md`.
- Pasos del trabajo diario en `docs/operations/deployment.md` y nuevos
  `deploy-ck-prices.sh` y `.cmd`, modelados sobre `deploy-sweeper`.

### Pruebas

- Backend: cruce con archivos pequeños de ejemplo, escritura todo o nada,
  reparto en 256 documentos, resolución de impresión (exacta, única, ambigua),
  caducidad de 7 días, finish → clave.
- Prueba en vivo opcional con variable de entorno, como la de Moxfield.
- BFF: `store_dollar` con y sin `ck_usd`, otras monedas, otros juegos.
- Frontend: el indicador aparece y desaparece, el color sigue al nivel que manda
  el BFF, el selector ordena por tienda y por dólar de la tienda.
- BFF: `store_dollar_level` cambia cuando cambia el Muchi dólar de configuración.

## Decisiones mías, aceptadas

Aceptadas por el dueño del proyecto el 2026-12-23, salvo lo cambiado arriba
(color contra el Muchi dólar, orden por dólar de la tienda).

- Umbral de 7 días para ocultar el indicador.
- Solo se muestra con impresión exacta o única en su edición.
- Hora del trabajo diario: después de las 06:30 UTC.
- Moxfield usa su propio `ck_usd`.

## Queda al implementador

- Nombres exactos de colección y campos, memoria de la función y paso a paso del
  streaming.
- Confirmar contra los datos reales cómo MTGJSON reparte foil y etched entre
  uuids y claves de acabado.
- Confirmar la licencia y la atribución de MTGJSON.
