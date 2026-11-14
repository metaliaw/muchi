# La ubicación que no sale del navegador

[English](location-privacy.md) · **Español**

Octubre 2026 · cómo MUCHI ordena por cercanía sin saber dónde estás

MUCHI ordena las ofertas de la más cercana a la más lejana, y para eso
necesita un punto: dónde está quien compra. **MUCHI no usa tu ubicación en
sus servidores**: el punto no viaja hacia ellos. Se pide al navegador, se usa
en la pantalla y se pierde al cerrar la pestaña.

Este documento cuenta el mecanismo, qué garantiza y qué no.

## La ubicación se pide, no se toma

Quien decide es el navegador. MUCHI llama a `navigator.geolocation` y el
navegador le pregunta a la persona; sin su permiso no hay punto. Negado,
indisponible o lento dicen lo mismo: no hay origen.

La pregunta ocurre al cargar las ofertas, porque «Cerca mío» es el orden por
defecto. Si la respuesta es no, el orden queda por precio y un aviso lo dice:
«No pude saber dónde estás». Nada se rompe y nada se insiste.

Tres opciones piden lo mínimo, en [`nearby.js`](../frontend/src/shared/nearby.js):

| Opción | Valor | Por qué |
| --- | --- | --- |
| `enableHighAccuracy` | `false` | Una ciudad alcanza para saber qué tienda queda cerca; la precisión fina cuesta batería y no cambia el orden. |
| `timeout` | 8 segundos | Una respuesta lenta es una respuesta no. |
| `maximumAge` | 10 minutos | El navegador reutiliza su última lectura en vez de medir otra vez. |

## El recorrido de un punto

```mermaid
sequenceDiagram
    participant P as Persona
    participant N as Navegador
    participant F as Front (OfferList)
    participant B as BFF

    B-->>F: ofertas, cada una con la location de su Tienda
    F->>N: askLocation()
    N->>P: ¿Compartir tu ubicación?
    P-->>N: Permitir
    N-->>F: lat, lng
    F->>F: sortByDistance(ofertas, origin)
    Note over F: el Punto vive en una variable<br/>de OfferList.jsx y no sale de ahí
```

1. **El BFF manda lugares de tiendas, no de personas.** Cada oferta trae el
   `location` de su tienda, leído de [`bff/config/stores.yaml`](../bff/config/stores.yaml)
   por [`places.py`](../bff/server/places.py). Es un archivo público, escrito a
   mano, igual para todos los visitantes.
2. **El front pide el origen.** `askLocation()` devuelve `{ lat, lng }` o
   `null`, y se guarda en `origin`, una referencia de React dentro de
   [`OfferList.jsx`](../frontend/src/components/OfferList.jsx).
3. **El front calcula.** `sortByDistance` mide cada tienda contra el origen
   por Haversine y reordena las filas. Lo que cambia es el orden que se ve;
   el reparto de cantidades sigue leyendo las ofertas por precio.
4. **La pantalla dice el resultado.** «A 52 km de ti» es la distancia
   redondeada, dibujada y olvidada.

## Por qué el servidor no puede enterarse

La garantía no descansa en una promesa; descansa en la forma del flujo.

- **La petición no lleva el punto.** Las peticiones salen por
  [`api.js`](../frontend/src/shared/api.js) con el cuerpo que cada pantalla le entrega, y
  ninguna le entrega `origin`. La respuesta de ofertas es la misma para
  cualquier visitante.
- **Solo `OfferList.jsx` y `nearby.js` tocan el origen.** Ningún otro archivo
  de `frontend/src` ni del BFF llama a `navigator.geolocation` ni lee la variable.
- **Nada se persiste.** El origen no va a `localStorage` ni a
  `sessionStorage`. Recargar la página es volver a preguntar; el historial de
  búsquedas guarda un `id` y una etiqueta, no lugares.
- **El BFF no tiene dónde ponerlo.** `places.py` solo lee tiendas. Ninguna
  ruta recibe un punto, así que ninguna podría registrarlo.

Así MUCHI calcula una cosa íntima con un dato público: los lugares de las
tiendas viajan hacia la persona, y el lugar de la persona se queda donde
estaba.

## Lo que esta garantía no cubre

- **La dirección IP.** Cada petición web la muestra, como en cualquier sitio.
  MUCHI no la usa para ubicar a nadie, pero este documento no puede decir que
  el servidor no la vea.
- **Los scripts de terceros.** Cuando hay una cuenta, la etiqueta de
  [AdSense](advertising.es.md) corre en la misma página. La garantía cubre el
  código de MUCHI, que no le entrega el punto a nadie; no cubre lo que un
  script ajeno pudiera pedirle por su cuenta al navegador.
- **El permiso recordado.** Una persona que marcó «Permitir siempre» no ve
  la pregunta de nuevo. Se revoca en la configuración del navegador, no en
  MUCHI.
- **La precisión de las tiendas.** Una coordenada con `source: comuna` es
  el centro de la comuna, no la puerta. Los kilómetros alcanzan para ordenar
  y no para caminar.
- **Una prueba automática de «nunca sale».** Los tests cubren el orden, el
  permiso negado y los lugares de las tiendas
  ([`nearby.test.js`](../frontend/tests/nearby.test.js),
  [`test_web_api.py`](../bff/tests/test_web_api.py)). Ninguno afirma que el punto
  no viaje; hoy eso se verifica leyendo, con `grep` por `origin` en `frontend/src`.

## Si alguien quiere mandarlo

La respuesta corta es no. Una función que necesite el punto en el servidor,
por ejemplo filtrar por radio antes de responder, cambia la promesa que esta
página hace, y cambiarla pide tres cosas juntas:

- Decirlo en la interfaz, antes de la pregunta del navegador.
- Reescribir este documento en los dos idiomas.
- Un test que falle si el punto aparece en una petición.

Hasta entonces, el orden por cercanía ocurre en el navegador de quien compra,
y el servidor solo entrega las tiendas.
