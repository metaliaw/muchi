# Card autocomplete consulta el catálogo del juego

[English](card-autocomplete.md) · **Español**

`GET /api/card/autocomplete` recibe juego, nombre parcial e idioma opcional y devuelve candidatos mientras la persona escribe. Mantiene fuera de React las reglas del catálogo y no inicia una búsqueda en tiendas.

La ruta está implementada por [`autocomplete_cards`](../../bff/server/main.py).
