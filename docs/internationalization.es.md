# Dos idiomas, las palabras por fuera

[English](internationalization.md) · **Español**

Noviembre 2026 · el sitio habla español e inglés, y el código no sabe cuál

MUCHI tenía cada frase escrita donde se usaba: en los componentes, en el
presentador del BFF, en los errores del cliente de la API. Sumar un idioma
habría sido duplicar cada una de esas líneas. Ahora el código nombra una clave
y las palabras viven en catálogos, un archivo por idioma.

## Dónde vive cada palabra

| Quién habla | Catálogo | Quién lo lee |
| --- | --- | --- |
| La interfaz | [`frontend/src/locales/es.json`](../frontend/src/locales/es.json) y `en.json` | [`shared/words.js`](../frontend/src/shared/words.js) |
| El servidor: pastillas, avisos, errores | [`bff/constants/words.es.yaml`](../bff/constants/words.es.yaml) y `words.en.yaml` | [`muchi/words.py`](../bff/muchi/words.py) |
| MUCHI, la gata | [`bff/constants/phrases.yaml`](../bff/constants/phrases.yaml) y `phrases.en.yaml` | [`muchi/mtg/phrases.py`](../bff/muchi/mtg/phrases.py) |

Son tres catálogos porque son tres voces. La interfaz y el servidor dicen cosas
funcionales; la gata tiene carácter, y sus frases las escribe una persona.

## Cómo se pide una palabra

En un componente:

```jsx
const { t } = useWords()
<p>{t('offers.count', { count: 3 })}</p>   // «3 ofertas» o «3 offers»
```

En el servidor:

```python
say("notice.not_found", card=item.name)
```

Las dos funciones siguen las mismas tres reglas:

- **Ranuras.** `{nombre}` deja entrar un valor.
- **Cantidad.** Con una ranura `count`, la clave `x` lee `x.one` o `x.other`.
- **Respaldo.** Una clave que falta en inglés se lee del español. En la
  interfaz, una clave que no existe en ninguna parte se muestra tal cual: una
  palabra perdida tiene que verse, no quedar en blanco.

## Cómo viaja el idioma

```mermaid
sequenceDiagram
    participant P as Persona
    participant F as Front
    participant B as BFF
    P->>F: pulsa ES o EN
    F->>F: guarda muchi_idioma y cambia <html lang>
    F->>B: cada pedido lleva Accept-Language
    B->>B: SpeakLocale fija el idioma del pedido
    B-->>F: pastillas, avisos y frases en ese idioma
```

El idioma se elige así: lo guardado en `localStorage`, si no el primero que el
navegador prefiera y MUCHI hable, si no español.

Del lado del servidor el idioma vive en una variable de contexto. La fija un
middleware ASGI al entrar el pedido, y `say` la lee donde haga falta. Así el
presentador y el cliente de la API no cargan un parámetro más.

## Qué pasa al cambiar

Lo que ya llegó del servidor vino en el idioma anterior. Al cambiar, el front
vuelve a pedir el catálogo de la gata y la búsqueda a la vista, y las ofertas
se dibujan de nuevo. Las copias elegidas en esa búsqueda se reparten otra vez.

## Qué no se traduce

- **Los datos.** Nombres de cartas, tiendas, ediciones y juegos llegan como
  la fuente los publica.
- **Los precios.** Siguen escritos a la chilena, `1.791`, en ambos idiomas: son
  pesos y se leen como pesos.
- **Las etiquetas de idioma de las cartas.** Las declara la API de MUCHI y hoy
  llegan en español.
- **El MCP.** Responde en español; un agente no manda `Accept-Language`.

## Sumar un idioma

1. Copia `es.json`, `words.es.yaml` y `phrases.yaml` con el código nuevo y
   traduce los valores, nunca las claves.
2. Agrega el catálogo a `CATALOGS` en `shared/words.js` y el código a `LOCALES`
   en `muchi/words.py`.
3. Agrega `locale.<código>` a cada catálogo de la interfaz.
4. Corre `./test.sh`.

Los tests comparan los catálogos entre sí: mismas claves, mismas ranuras. Otro
dibuja cada componente en cada idioma y falla si una clave queda a la vista.

## Lo que queda abierto

- Las frases de la gata en inglés son un borrador traducido, no su voz. Falta
  que alguien las escriba como se escribieron las originales.
- El inglés distingue uno de muchos. Un idioma con más formas de plural
  necesitaría más que `.one` y `.other`.
