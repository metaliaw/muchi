# Entrypoints de la API

[English](entrypoints.md) · **Español**

La API declara cuatro entrypoints de Cloud Functions en [`function.go`](../function.go).
Cada uno es una puerta operativa distinta hacia la misma aplicación compuesta.

- [`ServeAPI`](entrypoints/serve-api.es.md) sirve rutas del contrato público.
  Existe para clientes que necesitan búsquedas, estado, resultados, catálogo
  y salud.
- [`ProcessSearch`](entrypoints/process-search.es.md) atiende un despertar
  privado de Cloud Tasks. Existe para sacar el trabajo lento con tiendas de la
  petición HTTP.
- [`SweepQueue`](queue/sweeper.es.md) repone despertares cuando quedan ítems listos
  después de que los turnos gastaron sus tareas. Existe para recuperar la cola
  de manera acotada.
- `ReleaseOrders` mueve pedidos internos `pending` vencidos a `released`.
  Cloud Scheduler lo invoca cada hora, con un tope por ejecución.

Los entrypoints comparten configuración y composición de aplicación, pero
tienen fronteras de confianza distintas: autenticación pública de API para
`ServeAPI`, OIDC de tareas para `ProcessSearch` y OIDC del Scheduler para
`SweepQueue` y `ReleaseOrders`. Cada página explica su contrato y razón de ser.

La CLI ofrece `serve`, `work`, `process`, `sweep` y `release`. GCP y CLI llaman
`internal/application.Operations`; `internal/gcp` compone adaptadores y
`internal/hosting` controla inicio y reutilización. Los errores de arranque se
reintentan en la siguiente invocación sin conservar una falla para siempre.
