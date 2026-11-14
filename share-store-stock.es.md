# Cómo compartir el stock de tu tienda con MUCHI

[English](share-store-stock.md) · **Español**

Si tienes una tienda de cartas y quieres que sus ofertas aparezcan en MUCHI,
puedes compartir tu inventario mediante listas de Moxfield o desde tu sitio web.
Esta guía explica qué información preparar para evaluar la integración.

Las fuentes se incorporan en la **API de MUCHI**. El front muestra sus resultados;
no tiene un formulario de alta de tiendas ni importa inventarios directamente.
La disponibilidad de cada integración debe confirmarse con quienes mantienen
el servicio.

## Opción 1: listas de Moxfield

Prepara los enlaces de las listas que representan el inventario que deseas
publicar. Deben poder consultarse sin iniciar sesión con tu cuenta.

Incluye esta información:

- Nombre de la tienda y enlaces de las listas.
- Cantidad disponible de cada carta y, cuando corresponda, edición, idioma,
  condición y acabado.
- Moneda y criterio de precio: indica si utilizas un precio de referencia,
  una tasa de conversión u otra regla. Si hay reglas distintas para cartas
  normales y foil, descríbelas por separado.
- Enlace de la tienda o canal donde una persona puede consultar y comprar.
- Frecuencia con la que actualizas las listas y cómo registras los productos
  agotados.

Aclara si las cantidades representan stock disponible o sólo el contenido de
una lista de referencia. Una lista por sí sola no establece el precio de venta
ni garantiza que sus cartas estén disponibles.

Comparte esa información al solicitar la integración. El equipo deberá confirmar
cómo la API leerá las listas y representará los precios y enlaces de compra.

## Opción 2: tu sitio web

Comparte la dirección de tu tienda y algunos enlaces de productos que permitan
identificar sus variantes. Si tienes un catálogo o una API de stock, incluye
su documentación y un ejemplo de respuesta sin credenciales.

La información útil para cada oferta es:

| Dato | Qué debe representar |
| --- | --- |
| Carta | Nombre y, si está disponible, un identificador estable. |
| Variante | Edición, acabado, condición e idioma. |
| Precio | Importe de venta y moneda. |
| Stock | Cantidad disponible o estado de disponibilidad de esa variante. |
| Enlace | Página donde se puede consultar o comprar la oferta. |

Si tu sitio expone una API, indica cómo buscar una carta, recorrer las páginas
del catálogo y reconocer un producto agotado. Incluye los límites de consulta
y cualquier requisito de autenticación.

Si sólo dispones de páginas de productos, comparte ejemplos con y sin stock.
El equipo evaluará si el sitio permite una consulta fiable y qué adaptador
necesita la API. No se presupone compatibilidad con todas las plataformas.

## Solicitar la integración

Abre una solicitud en los [Issues del proyecto](https://github.com/metaliaw/muchi/issues)
con el nombre de tu tienda, la opción elegida y la información anterior.
Si no tienes acceso al repositorio, utiliza el canal de contacto por el que
te compartieron MUCHI para coordinar la incorporación.

No incluyas contraseñas ni tokens en la solicitud. Si la integración requiere
una credencial, coordina su entrega por un canal privado y limita sus permisos
a la lectura del inventario que deseas compartir.

Antes de dar la integración por lista, comprueba con el equipo que los precios,
las variantes, la disponibilidad y los enlaces correspondan a lo que muestra
tu tienda. Acuerda también cómo comunicar cambios en tus listas o en tu sitio.

## Qué verá quien busque tus cartas

MUCHI muestra las ofertas recibidas de la API, con su tienda, precio, moneda,
estado de stock y enlace. La compra se completa fuera de MUCHI, mediante el
enlace de la oferta. Mantener el inventario actualizado ayuda a evitar que
aparezcan cartas agotadas o precios desactualizados.

[Volver al README](README.es.md).
