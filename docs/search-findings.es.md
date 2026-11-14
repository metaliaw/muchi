# Hallazgos en los buscadores

[English](search-findings.md) · **Español**

MUCHI mostraba una lista de ofertas y coronaba la más barata. Eso funcionó
mientras cada búsqueda traía **una carta y sus impresiones**, que es lo único que
la API devolvía.

El día que la API aprendió `match=includes`, una búsqueda empezó a traer **cartas
distintas**: buscar «Kuriboh» encuentra también Winged Kuriboh, Linkuriboh y
Token: Kuriboh. Ahí se cayeron cuatro supuestos que nadie había escrito, porque
hasta ese día eran ciertos.

El quinto hallazgo no viene de ahí. Salió al pasar por al lado.

Los cinco viven en la frontera entre el navegador y el BFF, y cada uno se
guarda acá, junto al código que toca. La
[guía de integración con la API](api/README.es.md) señala el cliente y las
formas de respuesta que se mantienen de este lado.

## Dónde decide cada cosa

`bff/server/presenter.py` decide y `frontend/src/shared/search.js` es su **Gemelo** del otro lado
de la frontera. El BFF manda una página por ciclo y el front acumula, así que la
misma decisión está escrita dos veces. Cuatro de estos cinco hallazgos tocaron a
los dos gemelos.

```
La API Responde          card_key · faults · ofertas
        │
        ▼
bff/server/presenter.py  agrupa por Tipo de Carta, corona, arma el Carrito
        │  una Página por Ciclo
        ▼
frontend/src/shared/search.js   acumula las Páginas y rehace el Resumen
        │
        ▼
components/OfferList     dibuja, no decide
```

## Los hallazgos

| ID | Hallazgo | Estado |
| --- | --- | --- |
| F1 | Una sola «más barata» para toda la página | Cerrado `a1bc9d8` |
| F2 | El carrito compraba la carta equivocada | Cerrado `a1bc9d8` |
| F3 | Agrupar por texto parte una carta en varias | Cerrado `57e571e` |
| F4 | Nadie sabía que faltaba una tienda | Cerrado `b972a65` |
| F5 | La copia del contrato llevaba 130 líneas de atraso | Cerrado `03a4d92` |

### F1. Una sola «más barata» para toda la página

`order_offers` lo decía en su propia docstring: *«abre por precio, barata primero,
mezclando todas las cartas»*. Y `pick_cheapest` coronaba **una sola** oferta para
toda la respuesta.

```
 100 CLP  Linkuriboh        🐾 el mas barato
 300 CLP  Winged Kuriboh
 900 CLP  Kuriboh           ← lo que se pidió
```

Comparar el precio de un Linkuriboh con el de un Kuriboh no dice nada: son cartas
distintas. Cada tipo de carta corona la suya, y la vista los separa con
encabezado cuando hay más de uno.

**El tipo de carta depende del modo.** En `exact` el tipo es la carta pedida,
porque sus impresiones son la misma carta y compiten entre ellas. En `includes`
cada título es un tipo. Es una regla dicha en lenguaje de dominio, no dos reglas.

### F2. El carrito compraba la carta equivocada

`build_cart` agrupaba por el nombre pedido y dejaba entrar toda oferta del ítem.
Con derivados, el optimizador compraba el derivado porque salía más barato.

```
sin el arreglo   total 4700   1× Winged Kuriboh LV9   ✗
con el arreglo   total 5000   1× Kuriboh              ✓
```

Los derivados son para **Mirar**, no para comprar de a tres. En `includes` el
carrito vuelve a la carta pedida, filtrando con el gemelo de `offer.MatchesCard`
que vive en `names_same_card`.

⚠️ Ése es un tercer gemelo, y el único que cruza la frontera: repite una regla que
la API ya aplica del otro lado. Está ahí porque el carrito necesita angostar lo que
una búsqueda ancha ya trajo.

### F3. Agrupar por texto parte una carta en varias

`read_card_type` bajaba el título a minúsculas y lo usaba como carta. El front
estaba resolviendo con texto una pregunta que sólo la API puede responder, porque
es la que conoce las reglas de calce.

```
Winged Kuriboh                                     ┐
LDS3-EN100 “Winged Kuriboh” Common Effect Monster  ├→ tres Grupos
Winged Kuriboh (PUR)                               ┘
```

Cada fuente escribe el título a su manera, y agrupar por ese texto partía una
carta en tantos grupos como formas de escribirla hubiera. Cada grupo con su propia
«más barata», que es como decir ninguna.

La API ahora manda `card_key` y responde la pregunta una vez. El front la lee y
**Cae al título cuando viene vacía**, que es lo que responde una versión anterior
de la API: desplegar las dos puntas al mismo tiempo no siempre se puede.

### F4. Nadie sabía que faltaba una tienda

La API ya decía qué fuente se había caído y el front no lo leía. Una búsqueda con
una tienda menos llegaba `found` con sus ofertas y se veía completa.

```
⚠ Kuriboh: no se pudo consultar v3.netdecker.cl; faltan sus Ofertas.
```

**La vista no cambió.** `notices` ya existía y ya se dibujaba con su estilo de
aviso; lo que faltaba era llenarlo. Ése es el mejor resultado posible de un
cambio así.

El front se queda con el **Nombre** de la fuente y tira la **Razón**. La razón
trae el cuerpo de la respuesta, y una tienda en mantención contesta una página de
HTML. Eso es para el log; quien busca sólo necesita saber que este precio se
comparó con una tienda menos. La prueba exige que `<!doctype` no aparezca nunca en
el texto visible.

### F5. La copia del contrato llevaba 130 líneas de atraso

`docs/api/openapi.yaml` declaraba en su primera línea que era una copia
sincronizada del contrato de la API. Le faltaban `/supported-games`, la paginación de
resultados, `match`, `card_key`, `faults` y `SourceFault`, y seguía declarando
`stores_only` como requerida cuando ya no existía.

Una copia que envejece en silencio es peor que no tenerla: quien la lee cree que
está mirando el contrato. Primero se copió entera desde la fuente; después se
borró junto con la colección de Bruno. El cliente local y las formas que consume
se documentan ahora en la [Integración con la API](api/README.es.md).

## Lo que queda abierto

1. **El front no tiene runner de JS.** `frontend/src/shared/search.js` es el gemelo de
   `bff/server/presenter.py` y sólo el lado Python está probado. Nada impide que los
   gemelos deriven — en la API, tres copias de la misma regla de calce derivaron
   exactamente así, y ninguna prueba lo notó.
2. **`deploy.sh` no Corre las Pruebas.** Ni `pytest` ni el Build del front. Hay
   que llamarlos a mano antes de desplegar.
3. **Ninguna vista se miró en un navegador.** El selector de modo, los
   encabezados de grupo y el aviso de fuente caída se verificaron por API contra
   los dos servicios desplegados y por pruebas, no mirando la página.
4. **El carrito repite una regla de la API** (`names_same_card`). Si la regla de
   calce cambia allá y no acá, el carrito empieza a comprar distinto sin que nada
   lo diga.

## Qué dejó esta ronda como método

- **Los gemelos se cambian juntos o se separan.** Cada hallazgo que tocó
  `presenter.py` tocó también `search.js`, en la misma vuelta.
- **Probar por mutación.** Cada arreglo tiene un caso que falla si se revierte:
  sin la barata por tipo gana el Linkuriboh, y sin el filtro del carrito se
  compra el Linkuriboh.
- **Desplegar el consumidor antes que el contrato.** Al retirar `stores_only`, el
  front dejó de mandarla y se desplegó **primero**: la API usa
  `DisallowUnknownFields` y el orden inverso habría devuelto `400` a cada
  búsqueda.
