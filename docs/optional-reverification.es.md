# Por qué la re-verificación de stock es opcional

[English](optional-reverification.md) · **Español**

Septiembre 2026 · rama `deploy.next`, ampliado el 20 de septiembre

## La cadena de carga

Una búsqueda de 50 cartas consulta las fuentes una vez por carta. Hasta ahí,
la carga crece con la lista y nadie se sorprende.

La re-verificación (`verify_stock`) agrega una **segunda vuelta**: por cada
oferta barata encontrada, el servicio visita la tienda de nuevo para confirmar
que el stock sigue en pie. La cadena queda así:

```
1 Búsqueda = N Consultas de Precio + M Consultas de Stock
             (una por Carta)      (una por Oferta candidata)
```

M no tiene tope proporcional a N: una carta común con veinte tiendas baratas
genera veinte visitas extra. El mazo de Commander —cien cartas, tierras
repetidas— es exactamente el caso que más re-verifica.

## El efecto en el sistema

- **La búsqueda tarda más en cerrar.** El usuario mira una barra de progreso
  que no avanza mientras el servicio consulta stocks que tal vez ya no
  importan: el carrito solo toma la más barata por tienda.
- **Las tiendas reciben el doble de tráfico.** Somos invitados en sus
  catálogos; duplicar visitas por cortesía de una certeza efímera es una
  deuda que alguien notará.
- **La certeza caduca al instante.** El stock confirmado a las 21:00 puede
  agotarse a las 21:01. La re-verificación compra minutos de certeza a precio
  de minutos de espera.

## El incidente que lo hizo visible

El front caía en *reintentar envío* sin resultados. La cadena del fallo:

1. El BFF tardaba de más (la re-verificación infla cada ciclo) y cortaba en 5xx.
2. El cliente marcaba el fallo como reintentable y conservaba el envío.
3. Sin `searchId`, el polling nunca arrancaba: solo quedaba el botón.

El reintento en sí no es el villano — es el termómetro. Cada reintento reenvía
la búsqueda entera, y si la carga era la causa, la carga crece. Un sistema
sobrecargado que reintenta es un sistema que se pisa solo.

## La decisión

`MUCHI_VERIFY_STOCK` nace **apagada**. El carrito confía en el precio visto en
la primera pasada, como lo hace cualquier comparador. Y coherente con eso:
cuando la flag está apagada, ninguna oferta declara stock — sin certeza no se
muestra badge, ni "En Stock", ni "No confirmado".

Encenderla es una línea en el entorno (`MUCHI_VERIFY_STOCK=1`), sin deploy.
Se reserva para el día en que la certeza pese más que la carga — por ejemplo,
una venta nocturna masiva donde el stock se mueve por minuto.

## La vuelta que no pagamos nosotros

La carga era el argumento, no la certeza. Nadie dijo que confirmar el stock
estuviera de más: se dijo que **nosotros** no podíamos pagar esa segunda vuelta
dentro del ciclo de la búsqueda.

Hay un camino donde no la pagamos. Una tienda Shopify sirve su catálogo en
`/products/<handle>.js` con `Access-Control-Allow-Origin: *`. El navegador de
quien compra lo lee directo: no sale de nuestra IP, no entra en el ciclo de la
búsqueda, y ocurre una sola vez, cuando alguien aprieta el botón. Las tres
objeciones de arriba —la espera, el tráfico duplicado, la certeza efímera—
caen por caminos distintos, y ninguna por decreto.

### Hasta dónde llega

Medido contra las ofertas guardadas en `data/precios.db`, el navegador alcanza
**una de cada cinco**. El resto sigue dependiendo del servicio:

| Plataforma | Ofertas | Desde el navegador |
| --- | --- | --- |
| Shopify | ~1.880 | Sí — JSON público con CORS abierto |
| WooCommerce | ~2.440 | No — la Store API contesta, pero sin `Allow-Origin` |
| scry.cl (Marketplace) | ~2.050 | No — `consultar_stock` pide cookie CSRF |
| Jumpseller | ~580 | No — no publica JSON de producto |
| Propias | ~2.010 | No |

WooCommerce es el que más duele: el dato está, servido y completo, y lo único
que falta es una cabecera que no controlamos. Una tienda conocida que la agregue
mueve más ofertas que todo lo que ganamos con Shopify.

### La costura

El front **Averigua**; el servidor **Corona**.

```
Navegador → /products/<handle>.js        (las que Alcanza)
          → POST /api/searches/{id}/stock {"checks": [...]}
Servidor  → pregunta al Servicio          (solo por lo que Falta)
          → crown_checked_offers          (la Corona, como siempre)
```

El navegador pregunta por **lo que se va a comprar**: las ofertas con copias
elegidas, que nacen puestas donde el reparto las recomienda. Sin nada elegido
todavía, pregunta por las más baratas, que es lo que alguien compraría igual.
Va de la barata a la cara y **Corta en el primer sí**: más arriba solo hay
ofertas más caras. `browser_check_limit` —hoy **5**— es su techo por carta, así
que una lista de cien cartas hace cien consultas cuando la barata tiene, y
quinientas solo si ninguna contesta.

`answer_stock` toma lo sabido y arranca las rondas desde ahí: una oferta que el
navegador confirmó no se le pregunta a nadie más, y una que el plan no nombra se
descarta —el navegador informa sobre esta búsqueda, no sobre el catálogo
entero—, pero vale aunque esté fuera del tope de `stock_check_limit`: ese tope
acota las visitas que hacemos nosotros, no quién compite por la corona.
Quién lleva la marca de más barata se sigue decidiendo en `bff/server/presenter.py`,
con las mismas reglas de [El pedido de stock](api/stock-order.es.md). Esa decisión
no cruzó la frontera, y no debe: el front no recomienda.

`GET` sigue existiendo, y es el mismo camino sin nada sabido.

### El dato se guarda con su hora

Lo confirmado sobrevive a la recarga, pero no como un sí a secas: se guarda con
la hora en que la tienda lo dijo, y vuelve solo mientras esa hora aguante
—`stock_fresh_seconds`, hoy **600** en
[`bff/config/offers.defaults.yaml`](../bff/config/offers.defaults.yaml)—. Pasado el
tope no vuelve nada y el botón reaparece.

Diez minutos es lo que dura armar un carrito y volver, y cabe entero en una
sesión de compra: nadie se lleva a mañana una certeza de hoy. La edad que la
página muestra es la de la confirmación más vieja, no la de la más nueva:
decir la más nueva sería presumir una frescura que la mitad de las filas no
tiene.

Es el revés de lo que se hizo con la última búsqueda. Esa se guarda para **no**
volver a salir a las tiendas, porque un precio de ayer todavía informa. El stock
se guarda para lo contrario: para saber cuándo hay que preguntar de nuevo.
Guardarlo sin su hora sería conservar un "sí hay" que envejece hasta volverse
mentira.

## Lo que queda

- `MUCHI_VERIFY_STOCK` sigue **apagada**, y por las mismas razones: lo de arriba
  no re-verifica durante la búsqueda, confirma después y solo si se lo piden.
- El reintento conserva su clave de idempotencia: reenviar no duplica
  búsquedas. Eso no se toca.
- El error de red ahora dice lo que es ("La Consulta no llegó al Servicio")
  en vez de un `TypeError` mudo.
- El front siente qué cambió en cada ciclo (`stateChanges`): el camino a
  deltas parciales queda abierto sin haberle pedido nada nuevo a la red.
- Sigue abierto: medir cada cuánto cambia de verdad el stock de una Shopify
  barata. Los diez minutos son un juicio, no una medición.
- `cartasmagicsur.cl` sigue sin poder comprobarse por nadie: Vercel le contesta
  `429` a todo cliente que no sea un navegador, y tampoco manda `Allow-Origin`,
  así que el del comprador tampoco la alcanza. Lo único que la destrona es que
  otra tienda confirme.
