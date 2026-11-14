# Search creation convierte una lista en trabajo idempotente

[English](search-create.md) · **Español**

`POST /api/searches` interpreta y valida la lista completa, aplica los límites
públicos de cartas y cantidades y crea la búsqueda mediante el dominio común
de MUCHI. La clave de idempotencia hace que un reintento tras una respuesta
incierta represente la misma intención.

El BFF devuelve de inmediato el estado visible inicial y las filas en cola. Las
consultas lentas a tiendas siguen detrás de la frontera de la API, así que el
navegador puede empezar a sondear sin dejar una petición HTTP abierta. Las
líneas rechazadas y listas inválidas se informan antes de crear la búsqueda.
Si el estado de la API incluye `expires_at`, el BFF lo conserva para que el
navegador pueda omitir la lectura de una búsqueda que ya venció.

La ruta está implementada por [`create_search`](../../bff/server/main.py); la cola
y los workers se describen en la
[guía de arquitectura local](../architecture.es.md).
