# Card metadata resuelve una impresión para mostrarla

[English](card-metadata.md) · **Español**

`GET /api/card/metadata` devuelve metadata según juego, idioma, edición y acabado foil para una identidad elegida. La interfaz puede mostrar una impresión usando las mismas reglas de catálogo que la búsqueda.

La ruta está implementada por [`read_card_metadata`](../../bff/server/main.py).
