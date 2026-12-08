# Mapa de pruebas de MUCHI

[English](tests.md) · Cómo corren en el CI: [ci.es.md](ci.es.md)

MUCHI tiene unas 640 pruebas automatizadas, repartidas en los cuatro niveles
de la pirámide. Esta página dice qué prueba cada grupo y para qué está.

| Nivel | Capa | Herramienta | Pruebas | Cobertura de líneas |
| --- | --- | --- | ---: | ---: |
| Unitarias e integración | Backend (Go) | `go test` | 238 + 35 opcionales | ~60 % |
| Unitarias e integración | BFF (Python) | `pytest` | 243 + 3 opcionales | ~93 % |
| Unitarias | Frontend (React) | Vitest | 89 | ~61 % |
| End-to-end | Sitio completo | Playwright | 5 escenarios × 2 dispositivos | — |
| Rendimiento | BFF | k6 | 1 recorrido en rampa, 8 umbrales de SLA | — |

Las **opcionales** se saltan solas si falta lo que necesitan: un emulador de
Firestore, una tienda real o credenciales. Así el CI no depende de servicios
externos, y quien tenga el ambiente las puede encender.

La cobertura es la de diciembre de 2026; el CI la recalcula en cada corrida y
la publica en el resumen del job "Reporte de pruebas".

## Categorías

| Categoría | Qué busca |
| --- | --- |
| **Unitaria** | Una función o un tipo, aislado, con datos fijos. |
| **Contrato** | Que una respuesta tenga la forma pactada: campos, tipos, códigos HTTP. |
| **Integración** | Que dos piezas reales trabajen juntas: un cliente HTTP con un servidor de prueba, un repositorio con su base. |
| **Integración externa (opcional)** | Lo mismo contra un servicio real: tiendas, Firestore, Google Cloud. |
| **Regresión** | Un error que ya pasó y no debe volver; muchas pruebas lo dicen en su comentario. |
| **Seguridad** | Que no se filtren tokens, que no se acepten URLs ajenas, que las credenciales se validen. |
| **End-to-end** | El sitio en un navegador real, de punta a punta. |

## Backend (Go)

| Área | Archivos | Pruebas | Categoría | Qué cubre |
| --- | --- | ---: | --- | --- |
| API HTTP | `internal/handler` | 41 | Contrato, seguridad | Rutas de búsqueda, stock, carrito y checkout; autenticación por token; webhooks de órdenes; que la API cumpla su `openapi.yaml`. |
| Servicio de búsqueda | `internal/search` | 30 | Unitaria, regresión | Cómo se arma y avanza una búsqueda, la huella de cada pedido, el worker y la consulta de stock en paralelo. |
| Modelo de dominio | `internal/model` | 22 | Unitaria | Ofertas, claves de carta, acentos y la comparación de precios. |
| Conectores de tiendas | `internal/stores/*` | 69 | Integración, opcional | Shopify, WooCommerce, Jumpseller, PrestaShop y Moxfield: leer catálogo, stock, cotizar envío, crear órdenes. Con servidores HTTP de prueba; las `live_test` van contra la tienda real. |
| Agregadores y catálogo | `internal/aggregators`, `internal/catalog`, `internal/cardmetadata` | 31 | Integración, opcional | Fuentes de precios, juegos soportados, imágenes y nombres de cartas. Las `*_probe_test` sondean servicios reales. |
| Persistencia | `internal/db`, `internal/repositories` | 35 | Integración, opcional | Guardar y leer búsquedas, órdenes y ofertas; el ritmo de consultas por fuente. Las de Firestore necesitan su emulador. |
| Operación | `internal/sweep`, `internal/taskqueue`, `internal/orders`, `internal/application` | 15 | Unitaria | Limpieza de búsquedas vencidas, cola de tareas, liberación de órdenes. |
| Arranque y configuración | `cmd/muchi-api`, `function_test.go`, `internal/config`, `internal/gcp`, `internal/hosting`, `internal/errorhandler`, `internal/source` | 30 | Unitaria, seguridad | Que el servicio arranque con la configuración correcta, falle claro sin ella y no muestre detalles internos en los errores. |

## BFF (Python)

Los números son funciones de prueba; varias se repiten con distintos datos (`parametrize`), por eso al correr suman 246.

| Archivo | Pruebas | Categoría | Qué cubre |
| --- | ---: | --- | --- |
| `test_web_api.py` | 88 | Contrato, seguridad | Las rutas `/api/*` que usa el front: búsquedas, ofertas ordenadas y la más barata marcada, carrito con dólares convertidos, límites, errores, y que el token nunca llegue al navegador. |
| `test_search_api.py` | 32 | Integración | El cliente que habla con la API de Go: reintentos, cursores, búsquedas vencidas o rechazadas. |
| `test_muchi.py` | 27 | Unitaria | Lectura de listas de cartas (decklists), cantidades y nombres. |
| `test_phrases.py`, `test_words.py`, `test_accents.py`, `test_treatment.py` | 25 | Unitaria | Lo que dice Muchi en español e inglés, catálogos de textos completos y el trato de acentos. |
| `test_settings.py` | 5 | Unitaria, seguridad | Que el servidor exija ambiente, URL y token, y rechace URLs con credenciales. |
| `test_muchi_api_integration.py` | 3 | Integración externa (opcional) | Contra la API de Go levantada; se salta sin ella. |

## Frontend (React, Vitest)

| Archivo | Pruebas | Categoría | Qué cubre |
| --- | ---: | --- | --- |
| `search.test.js` | 25 | Unitaria | El ciclo de una búsqueda en el navegador: sondeo, avance, reanudar y cancelar. |
| `stock.test.js` | 18 | Unitaria | La verificación de stock desde el navegador y qué ofertas se vuelven a preguntar. |
| `words.test.js`, `names.test.js`, `lines.test.js` | 27 | Unitaria | Textos por idioma, nombres de cartas y lectura de líneas de la lista. |
| `nearby.test.js`, `purchase.test.js`, `sleep.test.js` | 14 | Unitaria | Tiendas cercanas, flujo de compra y cuándo Muchi se duerme. |
| `speaks.test.jsx`, `adsense.test.js` | 5 | Unitaria de componente | Que Muchi hable con el componente montado y que el anuncio no aparezca sin configuración. |

## End-to-end (Playwright)

Corren en Chromium de escritorio y en un Pixel 7, contra el BFF real con una
API falsa detrás (detalle en [ci.es.md](ci.es.md)).

| Escenario | Categoría | Qué asegura |
| --- | --- | --- |
| La portada carga los juegos | E2E, contrato | El front muestra los juegos que nombra la API. |
| Una búsqueda muestra las ofertas | E2E | Escribir, buscar, ver resultados, la más barata marcada y la carta sin ofertas avisada. |
| Una cantidad fuera del límite se rechaza | E2E, regresión | El BFF valida y el front explica el motivo sin buscar. |
| El idioma cambia con ES / EN | E2E | Los textos cambian en vivo. |
| El modo oscuro se recuerda | E2E | La preferencia sobrevive a una recarga (solo escritorio). |

## Rendimiento (k6)

Un recorrido de usuario en rampa (10 y luego 25 usuarios virtuales, un minuto)
contra el BFF con la API falsa. Detalle en [ci.es.md](ci.es.md).

| Umbral | Categoría | Qué asegura |
| --- | --- | --- |
| Errores HTTP < 1 % | Rendimiento | El BFF no falla bajo carga. |
| Chequeos > 99 % | Rendimiento, contrato | Bajo carga, las respuestas siguen siendo correctas, no solo rápidas. |
| p95 por endpoint (300 y 500 ms) | Rendimiento | Cada ruta cumple su SLA por separado. |
| p95 y p99 globales | Rendimiento | La cola de latencia no se dispara. |

## Dónde crecer

- **Front:** la cobertura más baja está en los componentes de React; el flujo
  del carrito no tiene E2E todavía.
- **Backend:** los conectores de tiendas dependen de pruebas opcionales; un
  servidor de prueba por tienda subiría la cobertura sin tocar tiendas reales.
- **Carga:** k6 mide el BFF con la API falsa; falta una corrida contra un
  ambiente con la API de Go real para ver el sistema completo.
