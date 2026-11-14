# Cart separa la sugerencia de la elección

[English](cart.md) · **Español**

`GET /api/searches/{id}/cart` devuelve una distribución sugerida entre ofertas
y tiendas. `POST` suma las cantidades que eligió quien compra sin sustituir
esa elección por un nuevo plan optimizado.

Ambos caminos usan la misma conversión de moneda, entrada de envío y forma de
presentación. Así la interfaz ofrece un punto de partida y luego calcula el
costo de las selecciones propias de la persona.

Las rutas están implementadas por [`read_cart`](../../bff/server/main.py),
[`read_chosen_cart`](../../bff/server/main.py) y [`build_cart`](../../bff/server/presenter.py).
