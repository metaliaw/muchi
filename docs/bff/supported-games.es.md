# Supported games refleja las tiendas configuradas

[English](supported-games.md) · **Español**

`GET /api/supported-games` devuelve los juegos disponibles en las tiendas configuradas, con un filtro `kind` opcional para cartas sueltas o productos sellados. La interfaz ofrece capacidades que la composición activa puede atender.

Los juegos que declaran idiomas los traen en `languages`, con `code`, `label` y `example` por idioma. Los declara [`bff/config/stores.yaml`](../../bff/config/stores.yaml); la API valida el idioma de cada consulta y elige el proveedor que lee los nombres. La interfaz solo anuncia lo que llega: un juego sin `languages` no muestra nota.

La ruta está implementada por [`read_supported_games`](../../bff/server/main.py).
