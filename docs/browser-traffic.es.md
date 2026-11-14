# El tráfico que no pagamos

[English](browser-traffic.md) · **Español**

Septiembre 2026 · el patrón, no el truco

MUCHI consulta tiendas ajenas para existir. Cada consulta cuesta: tiempo de
cola, ancho de banda, una instancia encendida, y sobre todo una visita más que
una tienda recibe de nosotros. El costo no es la factura de Google —Cloud Run
escala a cero—, es la cadena entera.

Pero no todas las consultas las tenemos que hacer nosotros. Algunas las puede
hacer el navegador de quien compra, directo, sin pasar por acá. Este documento
cuenta cuándo vale la pena moverlas ahí, qué lo hace posible, y dónde está la
raya que no cruzamos.

## Las tres billeteras

Cada petición que existe en MUCHI la paga alguien:

| Quién | Qué cuesta | Ejemplo |
| --- | --- | --- |
| **Nosotros** | Instancia, cola, nuestra IP frente a la tienda | Buscar precios en veinte fuentes |
| **El navegador** | Nada nuestro; una pestaña abierta y la conexión de quien ya estaba ahí | Pedir la foto de una carta |
| **Nadie** | El dato ya estaba | Releer una búsqueda guardada |

La tercera es la mejor y por eso la última búsqueda se guarda en
`localStorage`: recargar la página no manda a nadie a las tiendas otra vez.
Cuando el dato no existe todavía, la pregunta es entre la primera y la segunda.

## Por qué la arquitectura lo permite

El front y el BFF viajan en una sola imagen y un solo origen. Eso se hizo por
el token —un front que lo llevara lo estaría publicando— y trajo de regalo que
el navegador no tenga que preguntarnos a nosotros por lo que puede pedir solo.

Lo que el navegador alcanza lo decide el otro lado, no nosotros: una tienda que
manda `Access-Control-Allow-Origin` está diciendo que su dato es público y que
cualquiera lo puede leer desde cualquier página. No es un agujero que
encontramos; es una puerta que la tienda abrió.

Donde no la abrió, no entramos. Un `fetch` sin CORS vuelve opaco: sin cuerpo,
sin estado, sin cabeceras. Eso no se puede rodear desde una página web, y el
documento de la confirmación de stock lista las cuatro plataformas donde se
intentó y se chocó.

## Lo que ya viaja por el navegador

No es una idea nueva en este repositorio; ya estaba pasando sin nombre:

- **Las fotos de las ofertas.** `offer.image` es una URL del CDN de la tienda y
  entra derecho a un `<img>`. Nunca pasa por nosotros. Una búsqueda de cien
  cartas carga cien imágenes que no nos cuestan un byte.
- **El arte de las cartas.** El BFF pregunta a Scryfall solo la ficha; la
  imagen la trae el navegador del CDN de Scryfall.
- **AdSense.** El script y el anuncio los sirve Google al navegador. Nosotros
  mandamos un identificador, nada más.
- **La confirmación de stock.** La más reciente y la única que elegimos a
  propósito: el navegador lee `/products/<handle>.js` de las tiendas Shopify y
  nos manda solo la respuesta. Está contada entera en
  [Por qué la re-verificación de stock es opcional](optional-reverification.es.md).

## La regla

Una petición se mueve al navegador cuando las cuatro se cumplen:

1. **La tienda la abrió.** Hay CORS, o es un `<img>`, o un `<script>` que el
   dueño publica para eso. No hay proxy, no hay rodeo.
2. **Alguien la pidió.** Un toque, no un ciclo. Una petición que sale sola
   convierte la pestaña de quien compra en un robot que no encendió.
3. **Tiene techo.** `browser_check_limit` por carta, y corta en el primer sí.
   Sin techo, una lista de cien cartas manda quinientas peticiones desde la
   casa de alguien.
4. **Sirve a quien la hace.** La consulta contesta la pregunta de esa misma
   persona, en ese mismo momento. No recolectamos para nosotros.

La cuarta es la que separa esto de usar visitantes como flota de scraping.
Quien aprieta "Confirmar Stock" quiere saber si la carta está; que de paso no
nos cueste una visita es la consecuencia, no el motivo. Si algún día el motivo
se da vuelta —pedirle al navegador algo que solo nos sirve a nosotros— esto
dejó de ser este patrón y pasó a ser otra cosa.

## Lo medido

Una búsqueda real de Sol Ring, 201 ofertas de 18 hosts:

- El navegador alcanza **una de cada cinco** ofertas (las Shopify).
- Con corte en el primer sí: **una sola consulta**, medio segundo, para mover
  la corona de una oferta agotada a una confirmada.
- Sin corte serían 82. El techo importa más que el alcance.

## Lo que no hacemos

- **No rodeamos un desafío de bot.** `cartasmagicsur.cl` contesta `429` a todo
  cliente que no sea un navegador con JavaScript. Un navegador de verdad lo
  pasaría. No lo usamos para eso: esa tienda puso una puerta y la puerta vale
  también para nosotros. Su oferta se queda en `unknown` para siempre.
- **No consultamos fichas de la comunidad.** Los que venden en el Marketplace
  de scry son usuarios de su plataforma, no tiendas. Sus ofertas ya se excluyen
  desde la fuente, y comprobarles el stock sería visitar la página de una
  persona que no puso una vitrina.
- **No guardamos lo que envejece.** Un stock confirmado vuelve con su hora y
  caduca solo. Guardar el sí a secas sería convertir un ahorro en una mentira.
- **No inventamos un no.** CORS cerrado, red caída o JSON que no lo era vuelven
  nulos. Un agotado que nadie dijo es peor que no saber.

## Dónde más podría aplicarse

- **Precio en vivo de una oferta.** El mismo JSON de Shopify trae el precio.
  Confirmar que no cambió cuesta lo mismo que confirmar el stock, y entrar al
  carrito con un precio viejo es el otro modo de que una compra falle.
- **WooCommerce, si abren la puerta.** Su Store API ya sirve `is_in_stock` en
  JSON; lo único que falta es una cabecera. Son ~2.400 ofertas del catálogo.
  Eso no se programa: se pide.

## Lo que queda abierto

- Medir qué fracción de las confirmaciones cambia algo. Si casi ninguna mueve
  la corona, el botón cuesta atención sin devolver certeza.
- Decidir si el patrón merece un aviso visible. Hoy quien aprieta el botón no
  sabe que su navegador va a hablarle a cinco tiendas. Es poco tráfico y es
  para él, pero decirlo cuesta una línea.
