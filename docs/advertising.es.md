# La publicidad, de punta a punta

[English](advertising.md) · **Español**

MUCHI muestra anuncios de Google AdSense entre las ofertas. Este documento
dice qué hace falta, en qué orden llega, qué parte se automatiza y qué parte
la decide Google mirando el sitio.

## Los tres identificadores, y cuál es cuál

Se confunden seguido, y confundirlos cuesta días.

| Qué | Ejemplo | Para qué sirve |
| --- | --- | --- |
| **ID de editor** (Publisher, cliente) | `ca-pub-6368656861543000` | Identifica la cuenta. Uno solo, para siempre. |
| **ID de bloque** (slot) | `1234567890` | Identifica un espacio. Uno por cada lugar que quieras llenar. |
| **ID de cliente** (Customer) | `3286538783` | Facturación y soporte. **No entra en MUCHI.** |

Ninguno es un secreto. El de editor viaja en cada página y el `ads.txt` lo
declara a Internet entero: esconderlo sería contraproducente. Por eso viajan
como variables de entorno y no por Secret Manager, donde vive una sola cosa:
`MUCHI_API_TOKEN`.

## El flujo

Cuatro pasos, y sólo el último es tuyo del todo.

```
1. La Cuenta         creas la Cuenta y registras el Dominio    -> interfaz
2. La Revisión       Google visita el Sitio y lo aprueba       -> esperar
3. El Bloque         creas el Bloque y Google asigna el Slot   -> interfaz
4. El Despliegue     MUCHI_ADSENSE_SLOT=<slot> ./deploy.sh     -> tuyo
```

La API de AdSense sólo lee. `sites` y `adunits` tienen `list` y `get`, nada
más, y `adunits.create` existe pero está reservado a los Publishers de
*AdSense for Platforms*: a una cuenta normal le responde que no. No hay guion
que salte los pasos 1 y 3, y fingir lo contrario sólo esconde la espera.

Lo que sí se automatiza es la otra mitad, la que decide el paso 2.

## Lo que la revisión mira

Google visita el dominio registrado —no el `.web.app` de Hosting, el dominio—
y comprueba cuatro cosas. Cada una falla en silencio, y cada falla cuesta otra
ronda de revisión.

- **La portada responde 200 por https.** Si la revisión no entra, no aprueba.
- **El `ads.txt` en la Raíz del Dominio** declara al editor. Lo sirve el BFF en
  [`bff/server/main.py`](../bff/server/main.py); el dominio tiene que derivar ahí.
- **La Etiqueta `google-adsense-account`** en el `<head>`, en
  [`frontend/index.html`](../frontend/index.html).
- **El Cargador `adsbygoogle.js`** apuntando al mismo editor, en el mismo
  archivo.

El identificador aparece en **tres lugares que no se leen entre sí**: el
`<head>` compilado, el `/ads.txt` del BFF y el `/api/config` que mira el
front. Si se separan, MUCHI pide publicidad a un editor y la declara a otro.
Eso no da error: simplemente no se aprueba, y te enteras días después.

## Los guiones

```bash
./setup-ads.sh    # el Onboarding entero: prepara, comprueba y dice qué falta
./check-ads.sh    # sólo el Estado, para repetir mientras esperas
```

`setup-ads.sh` habilita `adsense.googleapis.com`, consigue el Scope del ADC
—preguntando antes, porque reescribe las credenciales por defecto de la
máquina—, le pregunta a AdSense **qué dominio registraste** y verifica ese, no
uno escrito a mano. Después comprueba las cuatro cosas de arriba, contrasta
los tres identificadores, lee las alertas de la cuenta y cierra diciendo qué
falta y de quién es. Es idempotente: repetirlo no cambia nada que ya esté bien.

En Windows, `setup-ads.cmd` y `check-ads.cmd` hacen lo mismo.

### Dos fricciones de la API

Ninguna se diagnostica sola, y las dos ya están resueltas en los guiones.

**El Scope.** El ADC por defecto no lleva el de AdSense. Sin él, un `403` que
habla de Scopes y no de cómo arreglarlo:

```bash
gcloud auth application-default login \
  --scopes=https://www.googleapis.com/auth/adsense,https://www.googleapis.com/auth/cloud-platform
```

**El proyecto de cuota.** AdSense no es Cloud, pero su API se factura a un
proyecto de Cloud igual que cualquier otra. Sin la cabecera, la consulta se
cobra al proyecto genérico de gcloud y el `403` culpa a un proyecto que no es
el tuyo:

```
-H "x-goog-user-project: TU-PROYECTO"
```

## Los estados, y qué significan

`setup-ads.sh` y `check-ads.sh` muestran el `state` de la cuenta, el cliente y
el sitio. La espera avanza de a uno:

- **`GETTING_READY`** — Google está revisando. No hay nada que hacer salvo
  esperar, y suele tardar días.
- **`READY`** — habilita el paso siguiente. Con el cliente y el sitio en
  `READY`, la interfaz deja crear el bloque.
- **`Bloques: ninguno`** — todavía no hay slot que desplegar.

Un bloqueo de política no aparece en ningún `state`: vive en las alertas, que
los guiones leen aparte. Sin mirarlas, la espera parece trámite cuando en
realidad hay algo que arreglar.

## Cómo crear el bloque

Cuando el sitio esté en `READY`:

**Anuncios → por bloque de anuncios → Display → adaptable.**

El código que Google muestra trae `data-ad-slot="1234567890"`. Esos diez
dígitos son el valor. No copies el `<script>` ni el `<ins>`: los arma
[`GoogleAd.jsx`](../frontend/src/components/GoogleAd.jsx).

El mismo número se puede leer por API, y es el `reportingDimensionId` del
bloque. `check-ads.sh` lo imprime y cierra con la línea lista para copiar.

## Cómo decide el front qué dibujar

Tres condiciones, en [`App.jsx`](../frontend/src/App.jsx) y
[`AdSpot.jsx`](../frontend/src/components/AdSpot.jsx):

1. **`environment === 'production'`.** Fuera de producción el algoritmo decide
   igual, pero se dibuja un placeholder: así se prueba la elección sin
   ensuciar las métricas de Google.
2. **Cliente y slot presentes.** Si falta alguno, MUCHI cae a la promoción
   interna en vez de pedir un anuncio que no puede pedir.
3. **El reparto.** Con patrocinador configurado, una de cada cuatro búsquedas
   lo muestra a él y tres muestran AdSense. La elección depende del hash del
   identificador de la búsqueda, así que no cambia entre las consultas
   automáticas de una misma búsqueda.

Si el script de Google no carga —un bloqueador, una red caída— `GoogleAd.jsx`
no deja un hueco: dice que MUCHI sigue buscando ofertas.

## Las variables

Todas viajan como variables de entorno, vacías por defecto. Lo que no
exportes, el front lo omite.

| Variable | Qué hace si falta |
| --- | --- |
| `MUCHI_ADSENSE_CLIENT` | Cae al editor fijo de `bff/server/main.py`. |
| `MUCHI_ADSENSE_SLOT` | La publicidad queda apagada; se muestra la promoción interna. |
| `MUCHI_SPONSOR_NAME` / `_TEXT` / `_URL` | No hay patrocinador: AdSense se queda con las cuatro de cada cuatro. |

```bash
MUCHI_ADSENSE_SLOT=1234567890 ./deploy.sh
```

Un `.env` entero se exporta con `set -a; . ./.env; set +a` antes de llamar.

`deploy.sh` lo avisa antes de subir nada, y nunca detiene el despliegue:

```text
~nya?~ Este Deploy va sin Anuncios: MUCHI_ADSENSE_SLOT esta vacio
       ./check-ads.sh dice si Google ya Asigno un Bloque
```

Es un aviso y no un error a propósito: mientras Google Revisa la cuenta no hay
slot que poner, y bloquear el despliegue por esa espera dejaría a MUCHI sin
publicar por algo que no depende de nadie acá.

## Cuando algo no anda

| Síntoma | Causa probable |
| --- | --- |
| `403` con `ACCESS_TOKEN_SCOPE_INSUFFICIENT` | Falta el Scope en el ADC. |
| `403` nombrando un proyecto que no es el tuyo | Falta `x-goog-user-project`. |
| `403 The caller does not have permission` | El ID de editor no es el tuyo. |
| `404` en el `ads.txt` | El BFF sólo lo sirve si hay un cliente `ca-pub-`. |
| El sitio lleva semanas en `GETTING_READY` | Revisa las alertas y las cuatro cosas de la revisión. |
| Hay slot, pero no aparece el anuncio | El servicio no dice `production`, o el slot no llegó al despliegue: mira `/api/config`. |
| Hay slot y `production`, y el espacio sale vacío | Normal las primeras horas de un bloque nuevo, y con un bloqueador puesto. |
