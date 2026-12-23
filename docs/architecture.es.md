# Arquitectura del BFF de MUCHI

[English](architecture.md) · **Español**

La experiencia React de MUCHI, el backend-for-frontend (BFF) en FastAPI y la
implementación de la API viven en este repositorio. La API puede correr como
un servicio separado para recibir búsquedas, procesar la cola con workers,
persistir resultados, aplicar caducidad y recuperarse de fallos. Esta página
describe la frontera con el navegador y el recorrido entre servicios.

## El recorrido público

```mermaid
flowchart LR
    person([Persona])
    agent([Agente])
    dns["muchitcg.cl<br/>NIC Chile y Cloud DNS"]

    subgraph front["metaliaw/muchi · este repositorio"]
        hosting["Firebase Hosting<br/>archivos estáticos de React"]
        bff["Cloud Run<br/>BFF FastAPI y SPA"]
        mcp["MCP<br/>Streamable HTTP"]
        presenter["Reglas de presentación<br/>server/presenter.py"]
        hosting -->|"/api/* y reescrituras"| bff
        mcp --> bff
        bff --> presenter
    end

    api["API de MUCHI<br/>búsquedas y resultados"]
    contract["Contrato OpenAPI"]
    secret["Secret Manager<br/>token Bearer de API"]

    person --> dns --> hosting
    agent --> dns --> mcp
    presenter -->|"petición autenticada de servidor"| api
    contract -.-> bff
    contract -.-> api
    secret -.-> bff
```

Cloud DNS resuelve el nombre público. Firebase Hosting sirve la interfaz
compilada y envía las peticiones `/api/*` al BFF. El BFF valida entradas
públicas, llama al dominio MUCHI y usa la credencial de API del lado servidor
para cruzar la frontera entre repositorios. React nunca recibe esa credencial.

El mismo servicio expone MCP en `/mcp` para agentes. Sus herramientas crean
búsquedas y leen sus resultados a través del dominio MUCHI; usan el mismo
token y la misma API que el sitio.

## Para qué existe el BFF

El BFF mantiene la autenticación de API fuera del navegador y da a React
respuestas adaptadas a la interfaz. También posee los límites públicos y las
decisiones de presentación sobre orden de ofertas, etiquetas de stock y
contenido del carrito. Estas reglas se pueden leer en
[`bff/server/main.py`](../bff/server/main.py) y
[`bff/server/presenter.py`](../bff/server/presenter.py); no quedan ocultas en el
paquete compilado del cliente.

El BFF no es el buscador. Delega las operaciones de búsqueda, stock y
resultados al dominio MUCHI, que llama al servicio de API. La cola, los
workers, la persistencia, el TTL y la recuperación quedan detrás de esa
frontera de servicio en este código. La
[guía de integración con la API](api/README.es.md) documenta el cliente, los
roles de servicio y las formas de respuesta.

## Una búsqueda a través del BFF

```mermaid
sequenceDiagram
    actor Person as Persona
    participant Web as React
    participant BFF as BFF FastAPI
    participant Domain as Dominio MUCHI
    participant API as API de MUCHI

    Person->>Web: Envía una lista
    Web->>BFF: POST /api/searches + clave de idempotencia
    BFF->>Domain: Interpreta, valida y crea
    Domain->>API: Petición autenticada de creación
    API-->>Domain: Estado de búsqueda
    Domain-->>BFF: Estado inicial
    BFF-->>Web: Estado visible y filas en cola

    loop Hasta un estado terminal
        Web->>BFF: GET /api/searches/{id}
        BFF->>Domain: Lee estado y página de resultados
        Domain->>API: Lecturas autenticadas
        BFF-->>Web: Estado y resultados presentados
    end
```

La API persiste el trabajo lento antes de responder. El BFF devuelve un estado
inicial y luego combina estado y páginas de resultados durante el sondeo. La
clave de idempotencia permite reintentar una creación incierta; la API posee
la idempotencia de los workers y el comportamiento de la cola.

Cada oferta también puede llevar una referencia a Card Kingdom. La API agrega el
precio cuando la oferta sale de ella, y el presentador lo convierte una sola vez
en el [dólar de la tienda](store-dollar.es.md), así que la vista web y el MCP
coinciden.

## Entrypoints del BFF

Cada ruta pública tiene su propia explicación de propósito, entrada y frontera
en la [guía de entrypoints del BFF](bff/README.es.md). El índice se organiza
por las tareas que habilita cada ruta, desde servir React hasta crear y presentar
búsquedas.

## Seguridad y operación

El navegador llama al BFF desde el mismo origen público que la aplicación. El
BFF valida las formas de entrada y conserva el token Bearer en su entorno de
servidor. La API autentica las llamadas protegidas. Las identidades de workers
y del Scheduler están fuera de esta frontera y se explican en la arquitectura
de la API.

Cloud Run puede escalar el BFF a cero, a cambio de un arranque frío en la
primera petición. Se monitorean latencia, errores, fallos de la API, acceso al
secreto y salud del BFF. Las métricas de cola, workers y fuentes externas
pertenecen a la operación de la API.

## Frontera de despliegue

El script compila y despliega el BFF antes de publicar el front estático nuevo.
Ese orden permite que la nueva interfaz llame rutas que el BFF activo ya
conoce. El servicio de API puede desplegarse por separado; la
[guía de integración con la API](api/README.es.md) describe su compatibilidad
con el cliente local.

Consulta [`deploy.sh`](../deploy.sh), [`cloudbuild.yaml`](../cloudbuild.yaml)
y [El front y su frontera](web-migration.es.md) para los detalles de despliegue
de este repositorio. La [guía MCP](mcp.es.md) describe las herramientas y su
forma de conexión.
