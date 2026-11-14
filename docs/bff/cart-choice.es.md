# Cart choice suma el plan elegido por la persona

[English](cart-choice.md) · **Español**

`POST /api/searches/{id}/cart` recibe cantidades elegidas por quien compra y devuelve totales con la misma conversión y el mismo cálculo de envío que el carrito sugerido. Informa el plan de la persona sin optimizar por encima de su decisión.

La ruta está implementada por [`read_chosen_cart`](../../bff/server/main.py) y [`build_cart`](../../bff/server/presenter.py).
