# ServeAPI expone el contrato de búsqueda

[English](serve-api.md) · **Español**

`ServeAPI` es el entrypoint público de Cloud Functions. Construye el handler
HTTP una vez por instancia y sirve el contrato OpenAPI: autenticación, salud,
creación y lectura de búsquedas, cancelación, comprobaciones de stock y
consultas de catálogo.

Existe como frontera de red estable para el front y las integraciones. Las
rutas de negocio requieren el Bearer token configurado; la ruta básica de salud
permanece pública para comprobaciones del servicio. El handler valida las
peticiones de transporte y delega reglas de negocio al servicio de aplicación.

El entrypoint se registra en [`function.go`](../../function.go) y delega al
handler construido por `application.BuildOperations`, también usado por la CLI. Las formas HTTP y sus
conversiones viven en ese límite del handler.
