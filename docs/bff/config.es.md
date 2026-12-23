# Config describe el entorno público

[English](config.md) · **Español**

`GET /api/config` permite que React conozca los límites públicos, el intervalo
de sondeo, el tipo de cambio, las funciones activas, los enlaces y las redes
sociales de la misma versión que la sirve.

La respuesta excluye deliberadamente el token Bearer del backend. El navegador
necesita configuración del producto para dibujar la experiencia; solo el BFF
necesita la credencial para cruzar la frontera entre servicios. El servidor
entrega los límites para orientar la entrada, pero conserva su autoridad.

El `muchi_dolar` que devuelve es también el valor contra el que se colorea el
[dólar de la tienda](../store-dollar.es.md) de cada oferta.

La ruta está implementada por [`read_config`](../../bff/server/main.py).
