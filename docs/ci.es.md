# CI/CD: cómo se prueba y se publica MUCHI

[English](ci.md) · Qué prueba cada grupo: [tests.es.md](tests.es.md)

MUCHI pasa por dos tramos. La **integración continua (CI)** corre en GitHub
Actions con cada push y pull request, y decide si un cambio está sano. El
**despliegue continuo (CD)** corre en Google Cloud cuando alguien lanza
`./deploy.sh`, y publica la versión que ya pasó el CI.

```text
push / PR ──► GitHub Actions (CI) ──► check en el PR ──► merge a main ──► ./deploy.sh (CD)
              Go · Python · React · E2E · k6    JUnit XML                       Cloud Build ─► Cloud Run
```

## CI: la pirámide de pruebas

El workflow vive en [`.github/workflows/ci.yml`](../.github/workflows/ci.yml).
Cada capa de la pirámide es un job, y todos corren en paralelo:

| Job | Nivel | Qué prueba | Herramienta | Reporte |
| --- | --- | --- | --- | --- |
| Backend (Go) | Unitarias e integración | API, workers y conectores a tiendas | `go vet` + `go test -race` vía `gotestsum` | `junit-go.xml`, cobertura |
| BFF (Python) | Unitarias e integración | Servidor web, búsqueda, textos | `pytest` | `junit-python.xml` |
| Frontend (React) | Unitarias de componentes | Lógica y componentes del sitio, más el build | `vitest` + `vite build` | `junit-js.xml` |
| End-to-end (Playwright) | E2E | El sitio en un navegador real, de punta a punta | Playwright en Chromium, escritorio y celular | `junit-e2e.xml`, reporte HTML |
| Carga (k6) | Rendimiento | El BFF bajo una rampa de usuarios, contra su SLA | k6 | `junit-k6.xml`, resumen JSON |
| Reporte de pruebas | | Junta todo | `publish-unit-test-result-action` | Check y comentario en el PR |

El job de reporte espera a los demás (`needs`) y corre aunque alguno falle
(`if: always()`), así el PR siempre muestra qué se rompió.

## Las pruebas E2E

Las pruebas viven en [`frontend/e2e/`](../frontend/e2e/). Playwright levanta
dos servidores antes de empezar (`webServer` en
[`frontend/playwright.config.js`](../frontend/playwright.config.js)):

1. **El BFF real con una API falsa detrás**
   ([`e2e/fake_bff.py`](../frontend/e2e/fake_bff.py)). Las rutas, la
   validación y el presenter son los de producción; solo el servicio de
   búsquedas responde datos fijos. Así se prueba el contrato verdadero entre el
   front y el servidor, sin depender de tiendas reales ni de la red.
2. **El front de Vite**, que reenvía `/api` al BFF igual que en desarrollo.

Qué cubren, en escritorio y en celular (Pixel 7):

| Prueba | Qué asegura |
| --- | --- |
| La portada carga los juegos | El front pinta lo que la API nombra, no una lista fija |
| Una búsqueda muestra las ofertas | El flujo completo: escribir, buscar, ver resultados, la más barata marcada y la carta sin ofertas avisada |
| Una cantidad fuera del límite se rechaza | El BFF valida y el front muestra el motivo, sin buscar |
| El idioma cambia con ES / EN | Los textos cambian en vivo |
| El modo oscuro se recuerda | La preferencia sobrevive a una recarga (solo escritorio, donde vive el interruptor) |

Si una prueba falla, el CI guarda la captura de pantalla y la traza de
Playwright como artefacto `playwright-report`, para ver el paso exacto que
falló.

## Las pruebas de carga

El script vive en [`load/muchi.k6.js`](../load/muchi.k6.js) y golpea el mismo
BFF con API falsa que usan las E2E. Así mide lo que agrega el servidor
—validación, presenter, JSON— con números estables entre corridas, sin cargar
tiendas reales.

Cada usuario virtual hace el recorrido de una persona: abre el sitio (config y
juegos), busca una lista y consulta los resultados, con chequeos de contenido
en cada respuesta. La carga sube en **rampa incremental**: 10 usuarios, luego
25 sostenidos y bajada, en un minuto.

Los **umbrales son el SLA**. Si uno se rompe, k6 termina con error y el CI
falla:

| Umbral | Valor |
| --- | --- |
| Errores HTTP | menos de 1 % |
| Chequeos de contenido | más de 99 % |
| p95 de config y juegos | menos de 300 ms |
| p95 de crear y leer búsqueda | menos de 500 ms |
| p95 y p99 globales | menos de 500 ms y 1 s |

Cada umbral sale como un caso en `junit-k6.xml`, así un SLA roto aparece en el
mismo reporte que una prueba unitaria rota. La tabla de latencia por endpoint
queda en el resumen del job.

Para medir otro ambiente sin tocar el script:

```bash
BASE_URL=https://otro-bff.test k6 run load/muchi.k6.js
```

## Por qué JUnit XML

JUnit nació en Java, pero su formato de resultados es el estándar que leen
Jenkins, GitLab, GitHub, Azure DevOps y SonarQube. Cada herramienta de MUCHI lo
emite: Go con `gotestsum`, pytest con `--junitxml`, Vitest y Playwright con su
reporter `junit`, y k6 con un resumen propio que convierte cada umbral en un
caso. Un solo formato junta cinco runners en un mismo tablero.

## CD: el despliegue

El despliegue no corre solo: lo lanza una persona con `./deploy.sh` desde
`main`, con su cuenta de Google Cloud. El script:

1. Comprueba la cuenta, el proyecto, el secreto del token y los permisos.
2. Manda a **Cloud Build** ([`cloudbuild.yaml`](../cloudbuild.yaml)) a
   construir una sola imagen con el front y el BFF.
3. Publica esa imagen en **Cloud Run**, con el token de la API montado desde
   **Secret Manager**: nunca queda escrito en la imagen ni en el repositorio.

La regla es simple: a `main` solo llega lo que pasó el CI, y solo se despliega
`main`.

## Detalles

- El BFF exige `MUCHI_ENV`, `MUCHI_API_URL` y `MUCHI_API_TOKEN` al arrancar.
  El CI y las pruebas E2E le dan valores falsos: ninguna prueba toca la API
  real y ningún secreto entra al repositorio.
- `-race` busca condiciones de carrera en el código concurrente de Go.
- `@playwright/test` va fijo en una versión exacta, para que el navegador del
  CI y el de cada máquina coincidan.

## Correrlo local

Unitarias e integración de todas las capas:

```bash
./test.sh
```

E2E, desde `frontend/` (la primera vez, instala el navegador con
`npx playwright install chromium`):

```bash
npm run e2e
```

El reporte HTML queda en `reports/playwright-report/`.

Carga, desde la raíz, con el BFF de prueba levantado en otra terminal
(`PYTHONPATH=bff python frontend/e2e/fake_bff.py`, con las mismas variables
falsas del CI):

```bash
k6 run load/muchi.k6.js
```
