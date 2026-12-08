# Integración continua y reportes JUnit

[English](ci.md)

MUCHI corre sus pruebas en GitHub Actions con cada push y pull request. El
workflow vive en [`.github/workflows/ci.yml`](../.github/workflows/ci.yml).

## Qué corre

| Job | Capa | Herramienta | Reporte |
| --- | --- | --- | --- |
| Backend (Go) | API, workers, conectores de tiendas | `go vet` + `go test -race` vía `gotestsum` | `junit-go.xml`, cobertura |
| BFF (Python) | Servidor web, búsqueda, textos | `pytest --junitxml` | `junit-python.xml` |
| Frontend (React) | Componentes y lógica del sitio | `vitest` con reporter `junit`, más `vite build` | `junit-js.xml` |
| Reporte de pruebas | Las tres | `publish-unit-test-result-action` | Check y comentario en el PR |

Los tres jobs corren en paralelo. El cuarto espera a los tres (`needs`) y corre
aunque alguno falle (`if: always()`), así el reporte siempre muestra qué falló.

## Por qué JUnit XML

JUnit nació en Java, pero su formato XML de resultados se volvió el estándar
de la industria: Jenkins, GitLab, GitHub, Azure DevOps y SonarQube lo leen.
Cada herramienta de MUCHI lo emite:

- Go no lo trae, por eso se usa `gotestsum`, que envuelve `go test`.
- pytest lo trae con `--junitxml`.
- Vitest lo trae con `--reporter=junit`.

Un solo formato permite juntar tres lenguajes en un mismo tablero.

## Detalles

- El BFF exige `MUCHI_ENV`, `MUCHI_API_URL` y `MUCHI_API_TOKEN` al arrancar.
  El CI les da valores falsos: ninguna prueba llama a la API real, y ningún
  secreto entra al repositorio.
- `-race` busca condiciones de carrera en el código concurrente de Go.
- Los reportes quedan como artefactos descargables en cada ejecución.
- El despliegue (CD) sigue en Cloud Build (`cloudbuild.yaml`, `deploy.sh`);
  este workflow es la puerta de calidad previa.

## Correrlo local

```bash
./test.sh
```
