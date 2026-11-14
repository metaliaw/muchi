# Cómo habla MUCHI

[English](how-muchi-speaks.md) · **Español**

MUCHI es un gato que comenta lo que está pasando. Dice «ya salí a buscar»,
se queja cuando una tienda no tiene stock, se despierta si la acaricias y
cambia de cara mientras lo dice. Este documento cuenta las tres piezas que
hacen eso y por qué están separadas.

| Pieza | Responde | Dónde vive |
| --- | --- | --- |
| El Catálogo | Qué puede decir MUCHI | [`bff/constants/phrases.yaml`](../bff/constants/phrases.yaml) en el servidor |
| La Burbuja | Qué dice ahora, y quién le ganó el turno | [`MuchiPanel.jsx`](../frontend/src/components/MuchiPanel.jsx) |
| La Hoja | Cómo se ve mientras lo dice | [`MuchiSprite.jsx`](../frontend/src/components/MuchiSprite.jsx) |

Las tres se hablan con un solo vocabulario: cinco estados. Un texto no dice
«ponte contenta», dice `happy`, y la hoja ya sabe qué fila es esa.

## Los cinco estados

El estado es el protocolo visual. Lo declara el servidor en
[`bff/muchi/mtg/phrases.py`](../bff/muchi/mtg/phrases.py) como
`STATES = frozenset({"idle", "talk", "happy", "alert", "angry"})`, y lo dibuja
la hoja de sprites con una fila por cada uno.

| Estado | Cuándo aparece | Fila | Cuadros | Ritmo | Vuelve sola |
| --- | --- | --- | --- | --- | --- |
| `idle` | Reposo, y MUCHI cancelando una búsqueda | 0 | 16 | 130 ms | Cicla |
| `talk` | Saludos y sugerencias de nombre | 1 | 6 | 90 ms | Cicla |
| `happy` | Búsqueda enviada, caricia, Modo Oscuro | 2 | 8 | 80 ms | Termina y avisa |
| `alert` | Nervios del catálogo, modo claro | 3 | 6 | 100 ms | Termina y avisa |
| `angry` | Cualquier fallo que MUCHI cuenta | 4 | 6 | 90 ms | Termina y avisa |

Los números viven en [`frontend/src/shared/assets/muchi-sheets.json`](../frontend/src/shared/assets/muchi-sheets.json),
no en el código. Cambiar el ritmo de `talk` es editar un `ms`, y
[`docs/muchi-sprite-lab.es.html`](muchi-sprite-lab.es.html) permite mirarlos cuadro a
cuadro antes de tocar la hoja.

Un estado que la hoja no dibuja cae en `idle` antes de pedir una fila que no
existe. Sin ese resguardo el Film se iría fuera de la hoja y MUCHI quedaría en
blanco: un texto mal escrito apagaría al gato en vez de sonar raro.

## El catálogo vive en el servidor

Todo lo que MUCHI puede decir está en un solo archivo, y el front no trae ni
una frase compilada adentro:

```yaml
every: 10
phrases:
  - state: angry
    phrases:
      - ¿Otra vez sin Stock? Grrr, las Tiendas se portan mal
greetings:
  - text: Miau, ¿en qué te ayudo?
    state: talk
```

`GET /api/muchi` lo entrega entero: `every`, `phrases`, `greetings`, `dark`,
`light`, `nerd`, `libre` y `help`. El front lo pide una vez al montar, junto con
`/api/config`, y lo guarda en el `book`.

La separación tiene un motivo concreto: una frase nueva no debería exigir un
Build del front ni un despliegue de Hosting. El texto es contenido, no código.

El servidor no es tolerante con ese contenido. `build_phrase_book` exige las
ocho claves exactas, rechaza un grupo vacío, un `every` que no sea entero
positivo y —sobre todo— un estado fuera de los cinco. La validación ocurre al
leer, no al dibujar: un `state: contenta` revienta en el servidor con un error
claro, en vez de llegar al navegador y dejar a MUCHI en blanco.

Un archivo ausente no es un fallo: devuelve un catálogo vacío y MUCHI
simplemente se queda callada. Los mensajes son un adorno del producto, no su
función.

Hay un grupo con doble uso. La frase `rayozz no la encontré` la dice MUCHI al
acariciarla, y también la usa el servidor como detalle del `404` cuando una
carta no existe: [`bff/server/main.py`](../bff/server/main.py) la busca por su texto
para que el fracaso tenga la voz del gato y no la del framework.

## Quién habla y cuándo

La burbuja tiene tres fuentes y una precedencia estricta:

```mermaid
flowchart TD
    message["message · lo que pasó en la App"]
    said["said · lo que MUCHI dijo sola"]
    greeting["greeting · el Saludo de la Sesión"]
    bubble["La Burbuja"]

    message -->|"gana siempre"| bubble
    said -->|"si no hay message"| bubble
    greeting -->|"si no hay ninguno"| bubble
    message -.->|"lo borra al llegar"| said
```

`message` baja desde [`App.jsx`](../frontend/src/App.jsx), que lo escribe con
`say(text, mood)`. `said` nace dentro del panel, de una caricia o del
interruptor de la luz. El saludo se elige una sola vez por sesión y se
memoriza: si se sorteara en cada pintado, MUCHI cambiaría de saludo cada vez
que React vuelve a dibujar el panel.

Cuando llega un `message`, un `watch` limpia `said`. Sin esa limpieza, un
comentario viejo sobre la luz volvería a aparecer al terminar la búsqueda,
como si MUCHI retomara una conversación que nadie estaba teniendo.

Estos son todos los disparadores:

| Qué pasó | Qué dice | Estado |
| --- | --- | --- |
| La búsqueda se creó | «¡Miau! Ya salí a buscar» | `happy` |
| La búsqueda se canceló | «Ya paré de buscar» | `idle` |
| El envío falló | El mensaje del fallo, tal cual | `angry` |
| El buscador no encontró la carta | El mensaje del fallo | `angry` |
| El buscador vio nombres parecidos | «¿Buscabas «…»?» | `talk` |
| Alguien abrió las estadísticas | Una frase del grupo `nerd` | `happy` |
| Alguien tocó o rozó el aviso del código abierto | Una frase del grupo `libre` | La del grupo |
| Caricia número `every` (10) | Una frase al azar de `phrases` | La del grupo |
| Se encendió el Modo Oscuro | Una de `dark` | `happy` |
| Se apagó el Modo Oscuro | Una de `light` | `alert` |

Las caricias no hablan de a una. MUCHI salta en cada toque, pero solo dice algo
cada diez, y el contador se muestra desde el tercero. Un gato que comenta cada
clic deja de ser gracioso al cuarto.

## Tres canales, no uno

Es fácil confundir «MUCHI dijo» con «la Página avisó». Son cosas distintas y
se dibujan en lugares distintos, a propósito:

| Canal | Qué lleva | Dónde aparece |
| --- | --- | --- |
| La Burbuja | La voz de MUCHI: opinión, saludo, comentario | Dentro del panel del gato |
| El Aviso | El fallo de la operación, textual y accionable | `.mu-aviso.error`, bajo el formulario |
| Las Notas | Lo que la API reporta de la búsqueda | Sobre la lista de ofertas |

Un fallo de envío recorre dos de ellos a la vez: `error.value` recibe el texto
crudo para quien necesita el detalle, y `say(..., 'angry')` lo repite con cara
de gato. Quien busca la causa la lee donde siempre está; quien solo mira la
pantalla igual se entera.

Las notas de la API llegan con un `level`, y solo `warning` se dibuja como
aviso; el resto baja a nota al pie. Eso mantiene el amarillo escaso, que es lo
único que lo hace significar algo.

## La alerta que abre el muelle

En móvil, MUCHI vive en un muelle: un botón redondo en la esquina que se
despliega al tocarlo. Nace cerrado, porque quien busca quiere ver ofertas.

Hay una sola excepción escrita:

```js
watch(message, (said) => { if (said?.state === 'angry') dockOpen.value = true })
```

Solo un `angry` abre el muelle solo. Mirar una carta no lo abre —MUCHI taparía
justo lo que pediste ver— y un `happy` tampoco: cabe entero en la barra. Algo
que salió mal es lo único que justifica robarle la pantalla a alguien.

Lo demás se anuncia sin desplegarse. Cerrado y con algo dicho, el botón lleva
un punto en la esquina (`.mu-muelle:not(.abierto).dijo`): MUCHI avisa que habló
sin decidir por ti que lo leas ahora.

## Cómo se anima

### El Film y la ventana

La hoja `muchi-sofi-sheet.png` tiene ocho columnas por cinco filas,
inspiradas en el gato naranja de la referencia de Sofi. Cada estado tiene
ocho cuadros. El componente conserva una ventana lógica de 24×24 a escala 4
y desliza la hoja entera por debajo.

- La **Fila** se elige moviendo el Film en Y.
- Los **Cuadros** se recorren animándolo en X con `steps()`, para que el
  navegador salte de cuadro en cuadro en vez de interpolar. Sin `steps()` no
  hay animación de sprites: hay un dibujo arrastrándose.
- Se mueve con `transform`, **no** con `background-position`. Mover el fondo
  re-muestrea la hoja en cada cuadro, y en pantallas con DPI fraccional deja
  ver una línea de la fila de arriba. El `transform` desliza la capa ya
  rasterizada y la ventana la recorta limpia.
- La hoja se ajusta a la grilla lógica con `background-size: 100% 100%`;
  `image-rendering: pixelated` conserva los bordes al cambiar de escala.

### Las que terminan

Tres estados no ciclan: `happy`, `alert` y `angry` tienen principio y final.
Eso trae dos detalles que se ven feos si faltan:

Una animación con final corre **un cuadro menos**. En bucle, el salto del
último al primero se lee como un corte; recortando el último, el ciclo cierra
donde empezó.

Y una animación que terminó se queda congelada para siempre, así que avisa:

```mermaid
sequenceDiagram
    participant Panel as MuchiPanel
    participant Sprite as MuchiSprite
    Panel->>Sprite: state = happy
    Sprite->>Sprite: corre 7 Cuadros
    Sprite-->>Panel: @animationend → rested
    Panel->>Panel: petted = false
    Panel->>Sprite: state vuelve a lo que diga la Burbuja
```

Repetir el mismo estado también debe volver a animarlo. React reusa el elemento
si su clave no cambia, y una animación ya terminada no se reinicia sola: por
eso un `tick` sube en cada cambio de estado y fuerza un elemento nuevo. Sin él,
la segunda caricia seguida no haría nada.

### Las otras cuatro animaciones

| Animación | Qué la dispara | Cómo funciona |
| --- | --- | --- |
| El salto (`mu-salta`) | Cada Caricia | 400 ms de `translateY`, soltado por un `setTimeout` |
| Los corazones (`mu-sube`) | «Muchi, ayudame!» | Seis emojis con desvío, giro y demora al azar |
| La barra de avance | Cada Sondeo | `transition: width .3s` sobre el porcentaje |
| Los Botones | Hover | `translateY(-1px)` en 150 ms |

Los corazones salen de a seis, cada uno con su `--desvio`, su `--giro` y su
`animationDelay`, para que no suban en fila como una lista. Viven en una capa
con `pointer-events: none`, así nunca tapan el botón del que salieron, y cada
uno se borra de la lista al terminar: sin eso el arreglo crece sin fin mientras
alguien insista con el botón.

## Quien pidió menos movimiento

`prefers-reduced-motion: reduce` no apaga la información, apaga el movimiento.
Cada animación tiene una respuesta pensada, no un `animation: none` global:

| Animación | Con movimiento reducido |
| --- | --- |
| La hoja de MUCHI | Se queda en el primer cuadro, que ya es una pose de reposo completa |
| Los Corazones | No aparecen; el botón igual cambia a «Gracias Muchi 💝» |
| Los Botones | Sin `transition`; el estado se ve igual |

MUCHI sigue diciendo lo mismo, sigue cambiando de cara según el estado, y
sigue abriendo el muelle cuando algo falla. Lo único que se pierde es el
movimiento, que es exactamente lo que se pidió.

Que la hoja no necesite un dibujo aparte para el reposo es una decisión de la
hoja, no del CSS: el cuadro 0 de cada fila se dibujó para poder quedarse
quieto.

## Decisiones y límites

- **Los textos no son traducibles todavía.** El catálogo tiene un solo idioma.
  Una segunda lengua necesita otra clave en el YAML y una elección en
  `/api/muchi`, no un archivo paralelo.
- **La burbuja no tiene historial.** Muestra una cosa a la vez y la reemplaza.
  Un registro de lo que MUCHI dijo sería otro componente y otra decisión.
- **El mensaje no caduca.** Se queda hasta que otro lo reemplace. Un temporizador
  haría desaparecer un fallo que alguien todavía estaba leyendo.
- **El catálogo se lee una vez por proceso** (`lru_cache`). Editar
  `phrases.yaml` en producción exige reiniciar el servicio; a cambio, ninguna
  petición paga la lectura del disco.
- **Cinco estados son pocos a propósito.** Cada estado nuevo es una fila nueva
  que alguien tiene que dibujar, en cinco poses coherentes. El límite no es
  técnico: es de ilustración.

## Dónde mirar

1. [`bff/constants/phrases.yaml`](../bff/constants/phrases.yaml) — todo lo que MUCHI
   puede decir.
2. [`bff/muchi/mtg/phrases.py`](../bff/muchi/mtg/phrases.py) — la validación, y qué
   pasa si el catálogo está mal.
3. [`frontend/src/components/MuchiPanel.jsx`](../frontend/src/components/MuchiPanel.jsx) —
   la precedencia de la burbuja, las caricias y los corazones.
4. [`frontend/src/components/MuchiSprite.jsx`](../frontend/src/components/MuchiSprite.jsx) —
   el Film, los `steps()` y el aviso de reposo.
5. [`frontend/src/App.jsx`](../frontend/src/App.jsx) — quién llama a `say`, y la única
   línea que abre el muelle.
