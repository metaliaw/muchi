# Decklist anticipa la lectura antes de buscar

[English](decklist.md) · **Español**

`POST /api/decklist` interpreta el texto pegado y devuelve las cantidades
reconocidas y las líneas ignoradas. La interfaz puede mostrar qué incluiría
la búsqueda antes de iniciar trabajo en el backend.

Esta vista previa usa el mismo analizador de producción, incluso para
productos sellados. No crea una búsqueda, no reserva trabajo ni consulta
tiendas. Las líneas inválidas quedan visibles para la persona en vez de
convertirse silenciosamente en otra lista.

La ruta está implementada por [`read_decklist`](../../bff/server/main.py).
