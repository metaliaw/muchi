# El front y su frontera

[English](web-migration.md) · **Español**

MUCHI tenía una sola interfaz posible: el front dibujaba, decidía y guardaba
el estado en la misma corrida. Cambiar un detalle visual obligaba a repintar
la página completa, y cualquier otra interfaz —una app, un widget, un bot—
habría tenido que reimplementar las reglas.

Ahora hay dos piezas y una frontera clara:

```
Navegador ──► frontend/  (React 19 + Vite)  dibuja, no decide
                │  fetch /api/...
                ▼
           bff/server/  (FastAPI, el BFF)   decide y guarda el Token
                │  Bearer + /v1
                ▼
        API de MUCHI (Cloud Run)        busca y persiste las Búsquedas
```

## Por qué un BFF y no llamar la API desde el navegador

El código de seguridad de la API es un Bearer. Un front que lo llevara en el
navegador lo estaría publicando: cualquiera abre las herramientas de
desarrollo y lo copia. El BFF lo conserva del lado del servidor y expone solo
lo que el front necesita.

De paso, las reglas del dominio quedan en un solo lugar. El tratamiento, el
MUCHI Dólar, el orden por moneda, la oferta más barata y el reparto del
carrito viven en `bff/server/presenter.py` y reusan `bff/muchi/mtg/`, los mismos
módulos que usaba `app.py`. El front recibe JSON ya presentado: pastillas con
su texto, precios con su moneda y la oferta marcada como la más barata.

## Qué expone el BFF

| Ruta | Para qué |
| --- | --- |
| `GET /api/config` | MUCHI Dólar, intervalo de consulta y límites. Nunca el token. |
| `GET /api/muchi` | Las frases del gato: saludos, caricias, ayuda y luz. |
| `POST /api/decklist` | Lee la lista sin gastar una búsqueda. |
| `POST /api/searches` | Crea la búsqueda. Recibe el texto y la clave de idempotencia. |
| `GET /api/searches/{id}` | Estado y ofertas presentadas, en una sola consulta. |
| `POST /api/searches/{id}/cancel` | Cancela la búsqueda en curso. |
| `GET /api/searches/{id}/cart?shipping=` | El carrito en CLP con el reparto por tienda. |
| `GET /api/sources` | Estado de las fuentes. |

Los errores conservan la distinción que ya existía en el dominio: un `502`
trae `retriable: true` y el front reintenta conservando lo recibido; un `409`
trae `retriable: false` y detiene la consulta automática, porque esa búsqueda
ya no existe.

El BFF no guarda estado. Cada consulta pregunta a la API, así una instancia
nueva de Cloud Run atiende igual que la anterior y el enlace `?search=<id>`
sigue funcionando entre sesiones y entre máquinas.

## Qué hace el front

`frontend/src/App.jsx` orquesta: pide la configuración, arranca la consulta cada
`poll_seconds` mientras la búsqueda está pendiente y la detiene al recibir un
estado terminal. El historial de búsquedas y la elección de tema viven en
`localStorage`; antes vivían en la sesión del servidor y se perdían al cerrar.

La paleta es la misma de `muchi/mtg/style.py`, ahora en `frontend/src/shared/styles.css`.
El Modo Oscuro no reescribe reglas: cambia el valor de las variables CSS.

## Desarrollo

```bash
cp bff/.env.example bff/.env # completa MUCHI_API_URL y MUCHI_API_TOKEN
./start-web.sh            # BFF en :8000, Front en http://127.0.0.1:5173
```

Vite reenvía `/api` al BFF, así el navegador ve un solo origen y no hay CORS
que configurar, ni en desarrollo ni en producción.

## Despliegue en GCP

Un solo servicio en Cloud Run sirve el front compilado y el BFF. El
`Dockerfile` compila `frontend` con node y copia el `dist` a la imagen de Python.

```bash
gcloud builds submit --config cloudbuild.yaml \
  --substitutions=_SERVICE=muchi-web,_REGION=southamerica-east1
```

El token se monta desde Secret Manager al desplegar; no queda escrito en la
imagen ni en el repositorio:

```bash
gcloud run services add-iam-policy-binding muchi-web --region=southamerica-east1 \
  --member=allUsers --role=roles/run.invoker
```

Un bucket con CDN habría servido el front más barato, pero entonces el token
necesitaría un segundo servicio de todos modos. Un solo Cloud Run con
`min-instances=0` cuesta prácticamente nada mientras nadie lo visite, y evita
tanto el CORS como un segundo despliegue que mantener sincronizado.

## El front anterior

Hubo dos antes de este, y esta sección deja constancia de ambas migraciones.

El primero ya no está. `app.py`, su configuración, su dependencia y las piezas
que armaban HTML para él se fueron cuando Vue lo reemplazó. Su historia vive
en los commits; el código, en ninguna parte.

Después llegó un front en Vue 3, y React 19 lo reemplazó a su vez. La decisión
no fue técnica: casi todos usan React, y el mercado no deja mucha más opción
que aprenderlo de alguna forma. Desde entonces todo el front es React. Los
commits «Port the frontend to React as an experiment» y «Replace the Vue
frontend with React» guardan el paso.

La frontera no se movió: los dos hablaban con el mismo BFF, y la lógica sin
framework —la búsqueda, el stock, los nombres— pasó entera a
`frontend/src/shared/`.
