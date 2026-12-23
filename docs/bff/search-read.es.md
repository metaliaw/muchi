# Search reading une estado y una página de resultados

[English](search-read.md) · **Español**

`GET /api/searches/{search_id}` entrega al navegador estado, una página de
resultados y un cursor para continuar en una sola respuesta de sondeo. El BFF
prepara ofertas, etiquetas de stock, orden por moneda y recomendaciones del
carrito para que React no duplique reglas de presentación.

El cursor `after` limita cada lectura a medida que crece una búsqueda. La
opción `match` indica cómo agrupar nombres relacionados; no cambia los
resultados persistidos en la API. El navegador puede dejar de sondear al llegar
a un estado terminal y conservar la última respuesta válida ante un fallo
posterior.

Si la búsqueda ya venció en la API, el BFF responde `410 Gone` con el código
`search_expired`. React limpia el identificador y MUCHI avisa sin mostrar el
rechazo técnico ni volver a consultar. El estado puede incluir `expires_at`;
cuando la API lo informa, el navegador descarta una búsqueda vencida antes de
pedir sus resultados.

Cada fila de oferta trae además el [dólar de la tienda](../store-dollar.es.md): `ck_usd`,
`ck_date`, `store_dollar`, `store_dollar_level` y `store_dollar_caveat`. El presentador los calcula una sola
vez, contra el MUCHI Dólar leído de la configuración en cada respuesta, así que el
navegador y el MCP coinciden. Los cuatro primeros son `null` a la vez cuando no hay un precio
de Card Kingdom seguro; la salvedad avisa cuando la copia no es casi nueva o no está en inglés.

La ruta está implementada por [`read_search`](../../bff/server/main.py) y
[`presenter.py`](../../bff/server/presenter.py).
