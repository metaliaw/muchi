# Entrypoints del BFF

[English](README.md) · **Español**

El BFF tiene dos tareas: conservar la credencial de la API en el servidor y
traducir su contrato a las formas públicas que necesita el front. Cada puerta
tiene una razón de ser. La frontera y la cola de la API se describen en la
[guía de arquitectura local](../architecture.es.md).

## Servir la aplicación

- [`GET /{path}` y `/assets/*`](spa.es.md) sirve los archivos compilados y las
  rutas de React desde el mismo origen del BFF.
- [`GET /api/health`](health.es.md) da a Cloud Run y a operaciones una señal de
  salud barata, sin llamar a la API.
- [`GET /ads.txt`](ads.es.md) publica el vendedor autorizado de AdSense solo
  cuando hay una cuenta publicitaria configurada.

## Describir la aplicación

- [`GET /api/config`](config.es.md) entrega configuración pública, límites,
  enlaces y funciones activas sin revelar credenciales.
- [`GET /api/muchi`](muchi.es.md) entrega las frases y la ayuda curadas que
  muestra la interfaz.
- [`GET /api/sources`](sources.es.md) informa qué fuentes de ofertas puede
  usar la composición de búsqueda actual.
- [`GET /api/supported-games`](supported-games.es.md) expone juegos ofrecidos
  por tiendas configuradas.

## Resolver la entrada de cartas

- [`POST /api/decklist`](decklist.es.md) anticipa cómo se interpreta el texto
  pegado antes de crear una búsqueda costosa o lenta.
- [`GET /api/card`](card-names.es.md) traduce el nombre ingresado.
- [`GET /api/card/autocomplete`](card-autocomplete.es.md) entrega coincidencias
  del catálogo del juego.
- [`GET /api/card/metadata`](card-metadata.es.md) resuelve metadata de edición.

## Ejecutar y presentar búsquedas

- [`POST /api/searches`](search-create.es.md) valida la lista completa y crea
  una búsqueda idempotente.
- [`GET /api/searches/{id}`](search-read.es.md) combina estado y una página de
  resultados presentados para cada ciclo de sondeo.
- [`GET /api/searches/{id}/stock`](stock.es.md) comprueba candidatos mediante
  los servicios configurados.
- [`POST /api/searches/{id}/stock`](stock-browser.es.md) combina observaciones
  del navegador con comprobaciones opcionales del servicio.
- [`POST /api/searches/{id}/cancel`](search-cancel.es.md) cancela la búsqueda
  usando su clave de idempotencia.
- [`GET /api/searches/{id}/cart`](cart.es.md) devuelve una distribución
  sugerida.
- [`POST /api/searches/{id}/cart`](cart-choice.es.md) suma las cantidades
  elegidas sin reemplazarlas por una nueva recomendación.
