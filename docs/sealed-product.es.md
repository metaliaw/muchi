# Producto sellado

[English](sealed-product.md) · **Español**

MUCHI buscaba cartas sueltas. Una caja de sobres parecía lo mismo con otro
precio, y no lo es: se nombra distinto, se agrupa distinto, y su foto viene de
otro lado.

La API aprendió `kind=sealed`. Este documento cuenta qué cambió de este lado de
la frontera, y sobre todo **qué se rompió al probarlo** — porque casi nada de lo
que se rompió era del sellado. Estaba ahí antes, tapado por el hecho de que una
carta suelta tiene un catálogo al que preguntarle y una caja no.

La [guía de integración con la API](api/README.es.md) señala el cliente local
y las formas de respuesta de las que dependen estas funciones.

## El catálogo se elige, no se deduce

El formulario lleva un `fieldset` «Qué Buscar» con dos opciones, hermano del que
ya existía para la coincidencia:

```
Juego:  [ Magic ▾ ]
Qué Buscar:  ( • Cartas sueltas )  ( ○ Producto sellado )
```

Una búsqueda es **entera** de cartas o **entera** de cajas. Mezclarlas obligaría
a decidir línea por línea qué es cada cosa, y «Caja de Sobres» contra «Sol Ring»
no se distingue por el texto.

El `kind` viaja en la URL junto al `match` —una búsqueda de cajas retomada por su
enlace no vuelve como una de cartas— y se recuerda en `localStorage` junto al
juego.

### Sellado no fuerza `includes`

Parecía obvio que sí: ninguna tienda titula una caja igual que la otra, así que
la coincidencia ancha es la única que sirve.

Pero el `wide` de este formulario no solo ensancha: **recorta la lista a su
primera línea**, porque mirar una familia de cartas es de a una. Una lista de
cajas con cantidades es tan legítima como una de cartas, y forzarlo habría tirado
la línea 2 en adelante.

Además es innecesario. La API ya ensancha sola toda pregunta sellada, y la agrupa
por su llave sin mirar el modo. Así que en sellado el `fieldset` de coincidencia
**se esconde**: Habla de impresiones y derivados, dos cosas que una caja sin abrir
no tiene.

## El campo llega escrito

Cada combinación de juego y catálogo trae un valor por defecto, y los seis están
**medidos contra las tiendas**, no inventados:

| | Cartas | Sellado | Ofertas medidas |
| --- | --- | --- | --- |
| Magic | `Sol Ring` | `Play Booster` | 32 |
| Pokémon | `Pikachu` | `Prismatic Evolutions Booster Bundle` | 3 |
| Yu-Gi-Oh | `Dark Magician` | `Booster Box` | 6 |

La lección que dejaron las mediciones: **el nombre corto encuentra más que el
largo.** `Maze of Millennia Booster Box` se pasa del tiempo de espera; `Booster
Box` trae seis. Las tiendas chilenas escriben el set adelante y a su manera, así
que el título que viene impreso en la caja de fábrica no encuentra nada.

El ejemplo sigue al juego y al catálogo **mientras nadie haya escrito lo suyo**.
Un texto propio manda: cambiar de juego no le borra la lista a nadie.

## Los números sobreviven

El parser de listas recorta el número suelto del final, porque en una carta es su
número de colección: `1 Sol Ring (LTC) 344 *F*` pide un Sol Ring.

En una caja ese número es parte del nombre.

```
antes:  'Set de Batalla 2024'  →  Order(1, 'Set de Batalla')
```

`strip_decorations` ahora parte sus patrones en dos. Las **Marcas** —foil,
`#!Commander`, corchetes— se sacan siempre. La **Impresión** —la edición entre
paréntesis y el número— solo en cartas sueltas.

## La caja no tiene catálogo

`CardArt` le pide la imagen al catálogo del juego. Para una caja no hay a quién
preguntarle: `/cards/metadata` conoce cartas.

En sellado el panel **no consulta nada** y usa la foto que publicó la tienda.
Preguntar igual habría dejado el panel en «Buscando la Imagen…» para siempre.

Por la misma razón el buscador asistido se esconde: `/cards/autocomplete` tampoco
toma `kind`, y un buscador que nunca encuentra es peor que ninguno.

## La imagen se perdía en cuatro capas

Este es el hallazgo que más costó encontrar, y el que más enseña.

La API **sí** manda la foto de cada oferta. Medido: 31 de 32 en Magic, 3 de 3 en
Pokémon. Pero no llegaba al navegador, y se perdía cuatro veces seguidas:

| Capa | Qué pasaba |
| --- | --- |
| `bff/muchi/api/client.py` | `build_offer` leía veinte campos del JSON y `image` no era ninguno |
| `bff/muchi/mtg/search.py` | `SearchOffer` no tenía dónde guardarla |
| `bff/server/presenter.py` | La fila que viaja al navegador tampoco la llevaba |
| `frontend/src/components/OfferList.jsx` | Y el front la buscaba en `offer.metadata.image` — un lugar donde la API nunca la pone |

Ninguna de las cuatro se había notado, y la razón es la misma que vuelve
interesante al sellado entero: **para una carta suelta nadie necesita ese campo.**
`CardArt` le pide la imagen al catálogo por su cuenta. El hueco existía desde
siempre y solo se vio cuando apareció algo que no tiene catálogo.

`image` quedó como último campo de `SearchOffer` a propósito: hay pruebas que
arman ofertas por posición.

## Decir «No Hay» es afirmar lo que no se sabe

Una pantalla mostraba esto, junto:

```
Bloomburrow Play Booster: no se pudo consultar lacripta.cl; faltan sus Ofertas.
No hay Ofertas para mostrar.
```

La primera línea es un fallo. La segunda es una ausencia. Y una ausencia
calculada sobre fuentes que no contestaron no es una ausencia: es un hueco.

El contrato ya lo decía —una lista de `faults` no vacía significa respuesta
incompleta— y la interfaz lo mostraba al lado de su contradicción.

Hoy, cuando hay avisos de nivel `warning`, el texto cambia:

> Ninguna oferta llegó, y algunas fuentes no contestaron. Lo que falta puede
> existir igual: reintenta en un rato.

Sale de los `notices` que ya llegaban, sin tocar el contrato ni el proxy.

## El campo que desaparecía

El polling devolvía **502** en cada ciclo, con «la respuesta no cumple el contrato
de la API» y ninguna pista de cuál campo.

Eran dos campos que la API declara obligatorios y manda ausentes: `sequence`, que
lleva `omitempty` y desaparece cuando vale cero, y `offers`, que llega `null` en
vez de lista vacía cuando un item no encontró nada. Los dos son estados normales
de un item que corre o que no se halló.

`build_results` ahora los lee con tolerancia. Y `parse_reply` **Nombra el campo**:

```
La Respuesta no cumple el Contrato de la API: falta el Campo «sequence».
```

Eso era lo único que servía para arreglarlo, y el mensaje se lo callaba.

> La respuesta de la API también se corrigió para conservar estos campos
> obligatorios. El manejo local del contrato está en la
> [Integración con la API](api/README.es.md).

## Qué queda abierto

- **Ninguna búsqueda sellada real desde la interfaz.** Todo lo de acá se verificó
  consultando la API directo. Falta abrir la UI, lanzar una lista de cajas y ver
  la foto en el panel lateral.
- **Tres de seis ofertas de Yu-Gi-Oh llegan sin foto.** Esas tiendas no la
  publican, y no hay de dónde sacarla sin inventarla. El panel ya maneja el caso:
  sin `image`, no dibuja nada.
- **El carrito nunca se probó con cajas.** Debería funcionar igual —las
  cantidades son cantidades— pero es un supuesto, no una medición.
