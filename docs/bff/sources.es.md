# Sources informa las fuentes activas de búsqueda

[English](sources.md) · **Español**

`GET /api/sources` expone las fuentes de ofertas que arma la configuración
actual de MUCHI. La interfaz puede explicar de dónde llegan resultados sin
mantener otra lista de tiendas que se desactualice.

La lista sale del servicio de búsqueda configurado, así que el navegador no
declara disponibles fuentes desactivadas o no admitidas.

La ruta está implementada por [`read_sources`](../../bff/server/main.py).
