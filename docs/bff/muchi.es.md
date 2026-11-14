# MUCHI entrega la voz curada de la interfaz

[English](muchi.md) · **Español**

`GET /api/muchi` entrega frases, saludos, temas de ayuda y respuestas según
contexto desde el catálogo común. Una sola ruta permite que el cliente muestre
una voz consistente sin copiar los datos fuente al paquete de React.

La respuesta agrupa frases por uso y conserva el estado de cada una. No decide
cuándo hablar; la interfaz elige entre las líneas disponibles.

La ruta está implementada por [`read_muchi`](../../bff/server/main.py).
