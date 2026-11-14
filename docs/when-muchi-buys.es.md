# Cuando MUCHI compre

[English](when-muchi-buys.md) · **Español**

Septiembre 2026 · un plan en voz alta, no una fecha

Hoy MUCHI no vende nada. Compara ofertas, arma un carrito en pesos y te deja en
la puerta de cada tienda; la compra la haces tú, una vez por tienda, con tus
datos y tu tarjeta. Eso funciona y no está roto.

Pero es raro que una búsqueda buena termine así. MUCHI acaba de leer doce
tiendas por ti y el premio es una lista de doce pestañas. **Queremos que MUCHI
compre**: que elijas el carrito una vez, pagues una vez, y las cartas lleguen
juntas. Estamos trabajando en eso, y este documento cuenta hasta dónde llegamos
—que es menos de lo que suena— y qué falta por resolver.

## El MUCHI Dólar ya lo decía

El [MUCHI Dólar](../README.es.md#el-muchi-dólar) no es el dólar del mercado. Es un
cambio comercial, y lo que trae adentro está escrito desde el principio en
[`bff/config/rates.defaults.yaml`](../bff/config/rates.defaults.yaml):

> el costo de traer la carta, y el margen para los intermediarios que harán la
> compra **cuando MUCHI compre**.

Ese "cuando" no era un adorno. El número está dimensionado para un MUCHI que
compra, no para el MUCHI que sólo compara. Por eso no se mueve con el dólar del
día: lo que paga no es una conversión, es una operación.

Hoy esos intermediarios son **Personas**. Alguien entra a la tienda, llena el
formulario, paga, espera y reenvía. Es lo que hace que el número sea el que es.

## El plan: agentes

La idea es automatizar esa parte con **Agentes**: Programas que hacen el
checkout de cada tienda —recorren el formulario, confirman la variante, pagan y
recuperan el comprobante— en vez de una persona haciéndolo doce veces.

No es una idea exótica; es el mismo trabajo, hecho por algo que no se cansa a la
quinta tienda. Y es la parte del costo que más se podría mover, porque es la
única que hoy crece con el número de tiendas.

**Todavía estamos viendo la implementación y los costos.** Eso no es una fórmula
de cortesía: es literalmente el estado. No hay agente corriendo, no hay una
tienda comprada así, y no sabemos aún cuánto sale.

## Lo que falta resolver

- **Cuánto cuesta un agente por compra.** Un agente que navega un checkout no es
  gratis, y si cuesta más que la persona a la que reemplaza, no hay nada que
  automatizar. Ese número decide el proyecto entero.
- **Qué pasa con una compra a medias.** Doce tiendas, once pagan y una falla. Un
  comparador que se equivoca te hace perder una visita; un comprador que se
  equivoca te deja con plata afuera y media lista. La respuesta a esto pesa más
  que la velocidad.
- **Los pagos y las credenciales.** Comprar exige medios de pago y datos de
  envío. Dónde viven, quién los ve y qué se guarda es una decisión de seguridad,
  no de producto, y no se toma con apuro.
- **Las tiendas.** Comprar por ti no es lo mismo que enlazarte. Una tienda puede
  querer lo primero y no lo segundo, o al revés, y corresponde preguntarles.
- **Dónde entra el costo.** Si el agente resulta más barato que la persona,
  ¿baja el MUCHI Dólar, o el ahorro paga otra cosa? Y si va aparte, ¿es un cobro
  por servicio visible en el carrito, separado del cambio?

Esa última es la que nos importa contar bien, y por eso este documento existe.

## El costeo, hoy y después

Hoy el total del carrito se arma con tres cosas, todas visibles:

| Parte | De dónde sale |
| --- | --- |
| Precio de la carta | Lo que publica la tienda, en su moneda. |
| Envío | Uno por tienda, no uno por carta. |
| Cambio | El MUCHI Dólar, cuando la oferta viene en dólares sin cambio propio. |

Un MUCHI que compra agrega una parte más: **lo que cuesta hacer la compra**. La
pregunta abierta no es si existe —existe, y hoy está escondida dentro del
cambio— sino si se queda ahí o sale a la superficie con su propio nombre.

Nos inclinamos por lo segundo. Un número que cubre dos cosas distintas es un
número que no se puede discutir: si el MUCHI Dólar sube, nadie sabe si subió el
costo de traer la carta o el de comprarla. Separarlos hace el precio más largo
de leer y mucho más fácil de defender.

Pero eso es una inclinación, no una decisión. Cuando esté tomada, se escribe
acá y se cambia el README.

## Lo que no prometemos

No hay fecha. No hay lista de espera. Ninguna parte de esto está a medio
construir esperando un botón — si mañana decidimos que los costos no dan, el
plan se cae y este documento cuenta por qué se cayó, que es la otra mitad de
para qué sirve escribirlo.

Mientras tanto, MUCHI compara, y la compra la sigues haciendo tú. Lo que ves en
el carrito es lo que pagas en las tiendas.

[Volver al README](../README.es.md).
