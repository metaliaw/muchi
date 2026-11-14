# 🐱 MUCHI.cl

[English](README.md) · **Español**

MUCHI te ayuda a buscar cartas de Magic y comparar ofertas de tiendas.
Puedes consultar una carta o pegar una lista completa y calcular una propuesta
de compra en CLP que considere también el costo de los envíos.

La API de MUCHI realiza las búsquedas y conserva sus resultados. Este front,
construido con React 19, muestra el avance, las ofertas y el carrito.

Quienes quieran mirar detrás de la pantalla pueden recorrer la
[Arquitectura de MUCHI](docs/architecture.es.md), sus decisiones públicas y las
formas de colaborar.

> 📚 **Este repositorio se lee, no sólo se ejecuta.** Cada decisión de MUCHI
> tiene un documento que la cuenta con sus motivos, incluidas las que salieron
> mal. Si llegaste a aprender, parte por los
> [Diarios de desarrollo](#diarios-de-desarrollo) y vuelve después al código.

## Buscar cartas

1. Escribe el nombre de una carta o pega una lista con cantidades.
2. Pulsa **Buscar**. Las ofertas aparecen mientras avanza la búsqueda.
3. Revisa los resultados y abre el **Carrito en CLP** para comparar la compra.

El carrito todavía no compra: reparte tu lista entre tiendas y te deja los
enlaces. Por eso avisa arriba que la compra sigue en obra y enlaza el
repositorio para que nos cuentes qué viste. `MUCHI_CART_READY=1` retira ese
aviso el día que la compra esté, que es una línea en el entorno y no un deploy
de la interfaz.

Cada búsqueda admite entre 1 y 100 entradas, con 1 a 99 copias por entrada.
Son los topes de un mazo de Commander, no una preferencia configurable:

```text
1 Sol Ring
4 Lightning Bolt
2 Counterspell
```

Puedes cancelar una búsqueda en curso o retomarla con su enlace o identificador.
**Búsquedas Recientes** abre las búsquedas visitadas en la sesión sin volver a
enviarlas, y guarda sus enlaces para recuperarlas en otra sesión mientras la
API conserve esos resultados.

Los agentes también pueden iniciar búsquedas y leer ofertas por MCP. Consulta
[MCP para agentes](docs/mcp.es.md) para conectar un cliente compatible.

### Leer la tabla

La tabla abre ordenada por precio, de la más barata a la más cara, mezclando
todas las cartas de la lista. Cada moneda se ordena en su propio bloque. Desde
ahí puedes reordenar por cualquier columna con un clic en su encabezado. El
precio se escribe a la chilena, `1.791`, y solo muestra decimales si alguna
oferta los trae.

La columna **Tratamiento** resume el acabado, el idioma y el estado de cada
oferta. La API entrega esos campos casi siempre nulos, así que se leen también
del texto de la variante y del título de la tienda. Una oferta sin ninguna
pista queda con la columna vacía; ninguna etiqueta se inventa.

La columna **Stock** dice `No confirmado` cuando la fuente no publica
inventario: los agregadores indexan precios, no stock. No significa agotado, y
esas ofertas siguen entrando al carrito.

La columna **Sospechoso** dice por qué MUCHI desconfía de un precio, en
palabras y no en el código que entrega la API. Queda vacía cuando no hay
alerta. El carrito descarta esas ofertas.

El carrito también deja fuera las ofertas agotadas y convierte a pesos cuando
hace falta. Un stock desconocido no equivale a disponibilidad confirmada;
revisa la oferta en la tienda antes de comprar.

### Mientras la búsqueda avanza

El estado y las ofertas se consultan cada **3 segundos** mientras la búsqueda
está pendiente, y cada consulta espera a lo más **10 segundos** antes de darse
por perdida. Los dos números viven en
[`bff/config/api.defaults.yaml`](bff/config/api.defaults.yaml) y se ajustan con
`MUCHI_API_POLL_SECONDS` y `MUCHI_API_TIMEOUT_SECONDS`. El front no los adivina:
los lee de `/api/config` al arrancar, así que el intervalo que escribe en
pantalla es el mismo que usa el reloj.

Al recibir los resultados finales, las consultas automáticas se detienen. Si
falla la consulta de resultados, se conserva el estado recibido y se
reintenta. Una búsqueda vencida o rechazada detiene los reintentos y permite
crear otra.

El intervalo de consulta no limita la duración de la búsqueda. La API local
consulta las tiendas en secuencia y guarda las ofertas al terminar cada carta;
la paginación de una tienda puede mantener el avance en `0 de 1` varios
minutos. La hora del último estado recibido permite comprobar que la conexión
sigue activa.

Si falla el envío, **Reintentar Envío** conserva el pedido y su clave de
idempotencia para evitar crear otra búsqueda por el mismo intento.

## Aparecer en MUCHI

MUCHI no tiene formulario de alta. Todo lo que aparece acá entró porque alguien
lo pidió y alguien del otro lado lo conectó, así que el camino siempre empieza
con una conversación:

- 🐙 [Issues del proyecto](https://github.com/metaliaw/muchi/issues), que es el
  canal preferido: queda escrito y cualquiera puede leer el hilo después.
- 📸 [Instagram](https://www.instagram.com/muchi_tgc) o
  🎵 [TikTok](https://www.tiktok.com/@muchi_tgc), si prefieres escribir por ahí.

Nunca mandes contraseñas ni tokens en la solicitud. Si la integración necesita
una credencial, se coordina por un canal privado y con permisos de sólo
lectura sobre el inventario que quieras compartir.

### Si tienes una tienda

Puedes proponer la incorporación de tu inventario mediante:

- **Listas de Moxfield:** comparte los enlaces de las listas, las cantidades
  disponibles y el criterio que utilizas para determinar los precios.
- **Tu sitio web:** comparte la dirección del catálogo o de una API de stock,
  con los precios, la disponibilidad y los enlaces de compra.

Consulta [Cómo compartir el stock de tu tienda](share-store-stock.es.md) para saber
qué información preparar y cómo solicitar la integración. La conexión se
realiza en la API de MUCHI; publicar un enlace no incorpora automáticamente
la tienda.

### Si eres una persona que vende

No hace falta tener tienda. Si vendes tus repetidas y las mantienes en una
lista pública de Moxfield, esa es la misma **Opción 1** de la guía de arriba, y
sirve igual: lo que MUCHI necesita no es un rol comercial, sino una lista que
se pueda leer sin tu sesión, con cantidades, precios y una forma de contactarte
para comprar.

Lo que sí se te va a pedir es lo mismo que a una tienda, porque quien busca no
distingue: decir si las cantidades son stock real o sólo una lista de
referencia, mantenerla al día y marcar lo agotado. Una oferta que ya no existe
le cuesta a quien viajó hasta ella. Si vender es algo que haces de vez en
cuando y no vas a poder actualizar, mejor decirlo antes que aparecer y
desaparecer.

### Si quieres que MUCHI soporte otro juego

MUCHI hoy busca cartas de Magic, pero el front nunca tuvo esa lista escrita: la
pide con `GET /api/supported-games` y dibuja lo que le respondan. Sumar un
juego es trabajo de la API —las fuentes que lo conocen, los nombres, las
ediciones—, y la API también vive en este repositorio.

Abre un issue contando **qué juego** y, sobre todo, **dónde se compra en Chile**:
las tiendas o listas que ya venden esas cartas. Un juego sin fuentes que
consultar da una búsqueda vacía, así que esa parte pesa más que la petición
misma. Si además vendes ese juego, dilo en el mismo issue: un juego nuevo que
llega con su primera fuente adentro parte con algo que mostrar.

## Publicidad y apoyo

El panel de la búsqueda conserva un solo espacio publicitario mientras consulta
y después de terminar. Una de cada cuatro búsquedas muestra la tienda
promocionada; las otras tres muestran una unidad adaptable de Google AdSense.
La elección depende del identificador de la búsqueda y no cambia durante las
consultas automáticas.

Configura `MUCHI_ADSENSE_CLIENT` y `MUCHI_ADSENSE_SLOT` con los identificadores
públicos entregados por AdSense. Si faltan, MUCHI muestra una promoción interna
en vez de solicitar un anuncio externo. La tienda promocionada utiliza
`MUCHI_SPONSOR_NAME`, `MUCHI_SPONSOR_TEXT` y `MUCHI_SPONSOR_URL`.

## El MUCHI Dólar

Algunas tiendas publican su propio cambio y la API convierte con él antes de
entregar la oferta. Cuando una oferta llega en dólares sin esa referencia,
MUCHI usa el **MUCHI Dólar**, un valor único, público y a la vista:

```yaml
# config/rates.defaults.yaml
muchi_dolar: 1000
```

**No es el dólar del mercado ni intenta seguirlo.** Es el cambio que MUCHI
cobra: cubre el costo de traer la carta y el margen de los intermediarios que
harán la compra cuando MUCHI compre. Por eso se mueve cuando cambian esos
costos, no cuando se mueve el dólar, y por eso está a la vista: quien compra
merece saber con qué número se le convirtió el precio.

Ya no aparece en la interfaz del carrito: se mostraba junto al envío y al
total, y ahí se leía como parte del envío en vez de una conversión de
moneda, así que la vista salió hasta que pueda ir junto a un precio en
dólares en vez de junto al envío. El cambio se sigue aplicando igual. Se
ajusta editando ese archivo o con `MUCHI_RATES_MUCHI_DOLAR`, y la respuesta
del carrito en la API sigue informando el valor usado, aunque la interfaz
no diga nada de él. Las ofertas en otras monedas se muestran con su valor
original y quedan fuera del carrito: sin cambio declarado, MUCHI no
inventa uno.

> 🚧 **Todavía estamos fijando cómo se usa.** Lo que está cerrado es *qué es*:
> un cambio comercial, con costo y margen dentro, publicado a la vista. Lo que
> sigue abierto es *cómo se opera*: cada cuánto se revisa el número, quién lo
> mueve y con qué señal, si un solo valor alcanza para todas las tiendas o si
> cada una termina pidiendo el suyo, y qué pasa con una búsqueda guardada
> cuando el número cambia después. Hoy es **un valor, fijo, editado a mano**:
> la opción más simple que funciona mientras decidimos, no la decisión tomada.
> Si lees esto para aprender del patrón, ese es el estado real, y el valor
> usado es siempre el que informa la respuesta de ese carrito.
> Parte de esa duda depende de otra cosa que aún no pasa:
> [Cuando MUCHI compre](docs/when-muchi-buys.es.md).

## Estamos trabajando en poder comprar

Hoy MUCHI te deja en la puerta de la tienda: comparas, armas el carrito y la
compra la haces tú, una vez por tienda. **Queremos que MUCHI compre por ti** —
elegir el carrito una vez, pagar una vez, recibir las cartas juntas.

El plan es automatizar esa compra con **Agentes** que hagan el checkout de cada
tienda en vez de una persona repitiéndolo doce veces. Todavía estamos viendo la
implementación y los costos, y eso no es una frase de cortesía: no hay agente
corriendo ni fecha que prometer.

Tiene que ver directo con el [MUCHI Dólar](#el-muchi-dólar). Ese cambio ya
incluye el margen de los intermediarios que harán la compra *cuando MUCHI
compre*; hoy esos intermediarios son personas, y son la parte del costo que un
agente podría mover. Si se mueve, falta decidir si el MUCHI Dólar baja o si el
costo de comprar sale a la superficie con su propio nombre, separado del cambio.

📄 [Cuando MUCHI compre](docs/when-muchi-buys.es.md) lo cuenta entero: qué falta
resolver —el costo por compra, la compra a medias, los pagos, las tiendas—, cómo
se arma el total hoy y qué parte se le agregaría.

## Ejecutar el proyecto

Necesitas Python con `venv` y acceso a una instancia de MUCHI API. Copia
[.env.example](bff/.env.example) a `bff/.env` y configura estas variables:

```dotenv
MUCHI_ENV=development
MUCHI_API_URL=http://127.0.0.1:8081
MUCHI_API_TOKEN=tu-codigo-de-seguridad
```

`MUCHI_API_URL` acepta la URL base con o sin `/v1`. El código de seguridad es
obligatorio y se envía como `Authorization: Bearer <MUCHI_API_TOKEN>`. Se
configura en el servidor del front; no debe publicarse en el repositorio ni en
enlaces. El cliente local y las formas de respuesta se documentan en la
[guía de integración con la API](docs/api/README.es.md).

En Linux o macOS:

```bash
./start-web.sh   # BFF en :8000, Front en http://127.0.0.1:5174
```

La API usa dos procesos en un entorno local: `serve` recibe los pedidos y
`work` los procesa. Ambos son parte de este repositorio. El token del front
debe coincidir con el de la API. Una búsqueda que permanece en `queued`
necesita un worker disponible. La
[nota sobre la evolución de los repositorios](docs/repository-evolution.es.md)
cuenta la historia de este código.

Para producción, selecciona `MUCHI_ENV=production` y configura la URL y el token
en el entorno de despliegue.

### El token

`./get-secret.sh` baja el token vigente de Secret Manager y lo escribe en tu
`.env`. Es para el desarrollo local: en la nube, Cloud Run lo monta solo.

El despliegue de la API es dueño de la creación y el versionado de este
secreto. La rotación alcanza al worker, la API y este front; un segundo
rotador aquí podría quedar desactualizado. La integración local se describe
en la [guía de la API](docs/api/README.es.md).

## El front React

El front es React 19 y lo sirve un BFF en FastAPI que conserva el código de
seguridad y decide por él.

En producción, Cloud Run sirve el BFF y conserva una copia del front. Firebase
Hosting publica los archivos estáticos y deriva las rutas dinámicas al mismo
servicio. Un solo script despliega ambos en ese orden:

```bash
./deploy.sh
```

La [Nota de migración](docs/web-migration.es.md) explica la frontera entre
`frontend` y `bff/server` y las rutas del BFF. También deja constancia del
paso de Vue a React y de por qué se hizo.

## Configuración y arquitectura

El front carga su configuración en este orden:

1. [Defaults de conexión](bff/config/api.defaults.yaml).
2. `bff/config/api.development.yaml` o `bff/config/api.production.yaml`, según `MUCHI_ENV`.
3. `MUCHI_API_TIMEOUT_SECONDS` y `MUCHI_API_POLL_SECONDS`, si están definidas.

Los tiempos deben ser positivos y finitos; hoy son 3 segundos de intervalo y
10 de espera. Los topes de una búsqueda —cien entradas, noventa y nueve
copias— no se configuran: salen del formato, un mazo de Commander de cien
cartas. El front los lee de `/api/config` y los escribe junto al formulario,
así que el número vive en un solo lugar. Los archivos de configuración usan
YAML; las credenciales se inyectan por separado.

Las frases de MUCHI, incluidos los saludos y la ayuda, están en
[constants/phrases.yaml](bff/constants/phrases.yaml). `bff/muchi/mtg/phrases.py`
carga ese contenido y genera las burbujas y los corazones; `messaging.py` sólo
decide la prioridad de los mensajes.

La API recibe la lista mediante `POST /v1/searches`. El front consulta su
estado y resultados, y conserva en la sesión la búsqueda visible y las ofertas
ya recibidas. La persistencia de las búsquedas corresponde a la API.

El front ya no utiliza SQLite ni indexa tiendas directamente. La especificación
actual no incluye historial de precios, indexación manual, búsqueda de cartas
por texto de habilidades ni recomendaciones de comandante. Los adaptadores y
defaults heredados que permanecen en el repositorio no se conectan al flujo
actual. Los archivos de SQLite existentes no se eliminan ni se importan.

## Pruebas

Con el entorno virtual activo:

```bash
pip install -r bff/requirements-dev.txt
PYTHONPATH=bff python -m pytest -q bff/tests
```

La suite habitual prueba el cliente HTTP y la interfaz con servicios simulados,
sin conectarse a la API. Para comprobar la integración real, inicia la API,
configura `bff/.env` y ejecuta:

```bash
MUCHI_API_INTEGRATION=1 PYTHONPATH=bff python -m pytest bff/tests/test_muchi_api_integration.py
```

Para probar **Sol Ring desde el front hasta las ofertas reales**, con el worker
levantado (puede tardar varios minutos):

```bash
MUCHI_API_INTEGRATION=1 MUCHI_API_SEARCH_INTEGRATION=1 PYTHONPATH=bff python -m pytest -q bff/tests/test_muchi_api_integration.py
```

Puedes añadir `MUCHI_API_SEARCH_ID` para verificar una búsqueda existente.

## Diarios de desarrollo

MUCHI se escribe para que alguien más lo lea. Cada documento cuenta una
decisión con sus motivos y, cuando corresponde, con el supuesto que se cayó.

Este índice enlaza todos los documentos de `docs/` en español, en el orden
sugerido para quien llega a aprender. El índice en inglés está en
[Development Diaries](README.md#development-diaries).

### Empieza por acá

| Documento | Qué aprendes |
| --- | --- |
| 🏛️ [Arquitectura del BFF de MUCHI](docs/architecture.es.md) | Frontera del front, recorrido de peticiones, seguridad, reglas de presentación y despliegue. |
| 🧭 [Evolución de los repositorios](docs/repository-evolution.es.md) | De dos repositorios, uno privado, a una sola fuente de trabajo. |
| 🤖 [MCP para agentes](docs/mcp.es.md) | Cómo conectar un agente para iniciar búsquedas y leer ofertas. |
| 🚪 [Entrypoints del BFF](docs/bff/README.es.md) | Una explicación y razón de ser para cada ruta pública del BFF. |
| 🪟 [El front y su frontera](docs/web-migration.es.md) | Qué dibuja el front y cómo se despliega junto al BFF. |
| 🐱 [Cómo habla MUCHI](docs/how-muchi-speaks.es.md) | El catálogo de frases, quién le gana el turno a la burbuja, los tres canales de aviso, la hoja de sprites y qué queda con movimiento reducido. |
| 🧩 [Laboratorio de sprites](docs/muchi-sprite-lab.es.html) | Vista interactiva de los estados, las hojas y los ejemplos de animación. Abre el HTML en un navegador. |
| 📦 [Producto sellado](docs/sealed-product.es.md) | Cómo se elige el catálogo, los valores por defecto medidos contra las tiendas, por qué la caja no tiene a quién pedirle su foto y por qué decir «No hay Ofertas» puede ser mentira. |
| 📜 [Integración con la API](docs/api/README.es.md) | Cliente, formas de respuesta, configuración de ejecución y frontera de la API. |

### Decisiones aún abiertas

- 💵 [El MUCHI Dólar](#el-muchi-dólar): qué es ya está cerrado —un cambio
  comercial, publicado— pero cómo se opera no. Se explica ahí mismo, con las
  preguntas que siguen sin respuesta, porque un número que convierte precios
  ajenos merece contarse incluso a medio decidir.
- 🛒 [Cuando MUCHI compre](docs/when-muchi-buys.es.md): el plan de automatizar la compra
  con agentes, la implementación y los costos que seguimos mirando, y cómo eso
  toca el MUCHI Dólar y el costeo del carrito. Un plan en voz alta, sin fecha.
- 🧾 [Compras informadas](docs/reported-purchases.es.md): lo que hace el carrito hoy —
  te lleva al carrito de cada tienda y anota el número de pedido que traes de vuelta.

### Decisiones contadas en detalle

- 📦 [El pedido de stock](docs/api/stock-order.es.md): cómo se pregunta por rondas
  —la candidata más barata de cada tipo en una sola consulta— para que el costo
  crezca con la duda y no con el largo de la lista. El BFF conserva la ruta y el
  tope `stock_check_limit` (hoy **3**). El front la llama al final, con lo que
  su navegador ya pudo confirmar por su cuenta.
- ⚖️ [Por qué la re-verificación de stock es opcional](docs/optional-reverification.es.md):
  la cadena de carga que aparece cuando cada oferta barata pide una segunda
  visita a la tienda, por qué esa vuelta no puede ser obligatoria, y cómo el
  navegador de quien compra paga una de cada cinco sin que nadie la note.
- 🌐 [El tráfico que no pagamos](docs/browser-traffic.es.md): quién paga cada
  petición que MUCHI hace, cuándo una se mueve al navegador de quien compra, y
  la raya entre aprovechar una puerta abierta y usar visitantes de flota.
- 🔍 [Hallazgos en los buscadores](docs/search-findings.es.md): los supuestos
  que se cayeron cuando una búsqueda empezó a traer cartas distintas y no
  variantes de una, qué los cerró y qué queda abierto a ambos lados del BFF.
- 📣 [La publicidad, de punta a punta](docs/advertising.es.md): los identificadores,
  el flujo hasta el primer anuncio, lo que la revisión de Google mira y qué
  hacer cuando algo no anda.
- 🌍 [Dos idiomas, las palabras por fuera](docs/internationalization.es.md): cómo el
  sitio habla español e inglés con las frases en catálogos fuera del código,
  cómo viaja el idioma hasta el servidor y qué no se traduce.
- 📍 [La ubicación que no sale del navegador](docs/location-privacy.es.md): cómo
  «Cerca mío» ordena las ofertas con un punto que solo el navegador tiene, qué
  garantiza eso y qué no cubre.

### Para quien quiera aparecer en MUCHI

- 🏪 [Compartir el stock de una tienda](share-store-stock.es.md): qué información
  preparar y cómo pedir la integración. Sirve igual si vendes sin tienda.
- 🙋 [Aparecer en MUCHI](#aparecer-en-muchi): los tres caminos —tienda, persona
  o un juego nuevo— y por dónde se piden.

## Licencia

MUCHI es software libre bajo la **[GNU Affero General Public License v3.0 o
posterior](LICENSE)**.

Puedes usarlo, leerlo, modificarlo y redistribuirlo. La Affero agrega una sola
condición más que la GPL, y es la que importa acá: **quien opere MUCHI —o una
versión modificada— como servicio en una red debe ofrecer su código fuente a
las personas que lo usan.** Un fork mejor es bienvenido; un fork cerrado y
alojado en otra parte, no.

Por eso MUCHI muestra **Ver el código** en su propia pantalla: es la oferta de
fuente que pide la sección 13, y apunta a este repositorio.

```text
Copyright (C) 2026 MUCHI

Este Programa es Software Libre: puedes redistribuirlo y/o modificarlo bajo
los términos de la GNU Affero General Public License publicada por la Free
Software Foundation, en su versión 3 o cualquier versión posterior.

Este Programa se distribuye con la esperanza de que sea útil, pero SIN
GARANTÍA ALGUNA; ni siquiera la garantía implícita de COMERCIALIZACIÓN o
ADECUACIÓN A UN PROPÓSITO PARTICULAR. Lee la GNU Affero General Public
License para más detalles.

Deberías haber recibido una copia de la GNU Affero General Public License
junto a este Programa. Si no, mira <https://www.gnu.org/licenses/>.
```

## El harness y el manifiesto

Este repositorio se escribe con
[Dove Canon](https://github.com/cangrejometralleta/dove-canon), mi harness
compartido de desarrollo y su manifiesto. Su
[Presentación](https://github.com/cangrejometralleta/dove-canon/blob/main/docs/presentation.es.md)
cuenta de dónde vienen esas ideas.
