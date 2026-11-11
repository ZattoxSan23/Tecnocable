# Un episodio de principio a fin: cómo funciona Tecnocable GO

> Guía de estudio basada en el código del repositorio, revisada el 28 de octubre de 2026. Los nombres «Serie Faro», «Temporada 1» y «Episodio 1» son un ejemplo didáctico, no registros reales de la base de datos. Para el inventario de todas las carpetas, consulta el [mapa completo](mapa-completo-del-proyecto.md).

## 1. La única historia que seguiremos

Un operador agrega **Serie Faro → Temporada 1 → Episodio 1** en el panel. Valida la fuente de video y publica el contenido. Una persona abre Tecnocable GO en Android TV, Samsung o LG; entra con su cuenta y perfil, encuentra la serie y pulsa «Reproducir». La API decide si puede verla, entrega una URL utilizable por el reproductor, recibe avisos de que la reproducción sigue viva y guarda por dónde quedó. Después, «Continuar viendo» puede retomar el episodio.

Esta historia une **todos los proyectos principales** sin inventar una cuarta aplicación: `admin/` crea y administra; `backend/` decide y guarda; `app/`, `tizen/` y `webos/` presentan y reproducen; `packages/tv-client/` es el código que comparten las dos últimas; `deploy/` conecta los procesos.

```mermaid
sequenceDiagram
    actor O as Operador
    participant W as Panel admin (React)
    participant N as Nginx :8088
    participant G as API Go :8080
    participant P as PostgreSQL
    participant R as Redis
    actor U as Persona en TV
    participant C as Cliente Android, Samsung o LG
    participant V as Fuente HTTP de video
    O->>W: Crea serie, temporada y episodio
    W->>N: POST/PATCH /v1/admin/...
    N->>G: Reenvía petición
    G->>P: Valida y guarda catálogo/fuente
    P-->>G: IDs y estado
    G-->>W: JSON de administración
    U->>C: Abre serie y elige episodio
    C->>N: GET /v1/series/{id}
    N->>G: Reenvía petición autenticada
    G->>P: Lee serie, temporadas y episodios visibles
    G-->>C: JSON de ficha, sin URL privada de fuente
    C->>N: POST /v1/playbacks (perfil + episodio)
    N->>G: Reenvía petición
    G->>P: Comprueba contenido y perfil
    G->>R: Reserva una reproducción activa
    G-->>C: playback_id, URL, protocolo, intervalo
    C->>V: GET video MP4/HLS por HTTP
    C->>G: PUT heartbeat y POST progreso
    G->>R: Renueva la reserva
    G->>P: Guarda posición del episodio
    C->>G: DELETE playback al salir
    G->>R: Libera la reserva
```

**Dos matices:** la fuente `V` puede ser externa o video preparado servido por `/v1/vod/file` a través de la propia API. Las flechas del diagrama omiten algunas llamadas intermedias, como autenticación, permisos parentales, anuncios y consulta del siguiente episodio; el recorrido las explica abajo.

## 2. Antes de hablar de código: cuatro palabras

| Palabra | En esta historia |
|---|---|
| **Dominio** | Conceptos del servicio: serie, temporada, episodio, perfil, contenido disponible, límite de pantallas, progreso. |
| **Regla o lógica de negocio** | Una decisión del producto que debe cumplirse en cualquier TV: un perfil no puede ver contenido fuera de su nivel permitido; un cliente inactivo no reproduce; el plan limita reproducciones simultáneas; un episodio sin fuente válida no se publica. |
| **Caso de uso** | Una operación completa con intención: «crear episodio», «obtener detalle de serie», «autorizar reproducción», «guardar progreso». Coordina reglas, lectura/escritura y resultados. Puede involucrar varias bases o servicios. |
| **Adaptador** | Código que habla un idioma técnico: HTTP/JSON, SQL/PostgreSQL, Redis, S3, proveedor de video. Traduce hacia o desde el caso de uso. |

Por eso se llama **lógica de negocio**: expresa *qué permite Tecnocable GO y bajo qué condiciones*, independientemente de que la petición llegue desde Android, Samsung o LG. El color de un botón, `fetch`, Retrofit, SQL y `docker exec` son detalles de interfaz o infraestructura. Una pantalla puede ocultar un botón, pero la autorización real debe vivir en el backend, porque cualquier cliente HTTP puede intentar llamar a la API.

La separación visible en Go suele ser:

```text
backend/internal/<módulo>/domain/           conceptos y estados
backend/internal/<módulo>/application/      casos de uso y puertos que necesitan
backend/internal/<módulo>/adapters/http/    peticiones y respuestas HTTP
backend/internal/<módulo>/adapters/postgres/ SQL y persistencia
backend/internal/<módulo>/adapters/redis/   estado temporal, cuando aplica
```

No es una fórmula rígida para todos los módulos. Por ejemplo, [`catalog/application/series.go`](../backend/internal/catalog/application/series.go) delega consultas al repositorio; [`playback/application/service.go`](../backend/internal/playback/application/service.go) tiene más decisiones porque autorizar video combina cliente, perfil, contenido, permisos y concurrencia.

## 3. ¿Cuál se construye primero?

La palabra **construir** tiene tres sentidos aquí:

### 3.1 Al diseñar una función nueva

1. **Definir el contrato y la regla**: qué significa «reproducir episodio», qué datos necesita, qué errores puede devolver. El contrato HTTP está en [`backend/api/openapi.yaml`](../backend/api/openapi.yaml); los modelos y servicios Go están en `backend/internal/`.
2. **Preparar datos e infraestructura**: si hacen falta tablas nuevas, agregar una migración en [`backend/migrations/`](../backend/migrations/). Implementar el repositorio que lee/escribe PostgreSQL y, para sesiones temporales, Redis.
3. **Implementar el caso de uso del backend** y su adaptador HTTP. [`backend/cmd/api/main.go`](../backend/cmd/api/main.go) crea los servicios, conecta sus implementaciones y registra rutas. El backend es una sola API modular, no un microservicio por carpeta.
4. **Implementar el panel** si un operador debe cargar o editar ese dato; para nuestro ejemplo, serie, temporada, episodio y fuente.
5. **Implementar los clientes TV** contra ese contrato: Android en `app/`; Samsung y LG en `packages/tv-client/` con sus entradas y reproductores de plataforma en `tizen/` y `webos/`.
6. **Probar y empaquetar cada cliente**. Una función puede surgir primero en una pantalla durante exploración, pero para que los tres clientes funcionen de forma coherente la API y sus reglas deben quedar definidas.

Este es un **orden mental de trabajo**, no una dependencia del compilador: se pueden desarrollar piezas en paralelo si el contrato ya está acordado.

### 3.2 Al arrancar el sistema local

[`deploy/compose.yaml`](../deploy/compose.yaml) inicia PostgreSQL, Redis y MinIO; `minio-init` prepara el bucket. La API espera esas dependencias, abre conexiones, aplica migraciones y escucha en `:8080` mediante `net/http` y `ListenAndServe`. El contenedor `nginx` escucha dentro de Docker en `:80` y se publica en el equipo normalmente como `:8088`; envía `/admin/` al panel y las peticiones API al proceso Go. `media-analyzer` es otro proceso de fondo; no recibe peticiones de los clientes. Los emuladores y simuladores se arrancan cuando se quiere probar la interfaz; **no son requisito para que la API exista**.

### 3.3 Al compilar y desplegar

| Resultado | Fuente | Construcción habitual | Artefacto |
|---|---|---|---|
| API Go | `backend/` | `docker compose` construye con `backend/Dockerfile` | Imagen/ejecutable del servidor |
| Panel | `admin/` | `npm --prefix admin run build` o imagen Docker | Archivos estáticos servidos por Nginx |
| Android TV | `app/` | `./gradlew :app:assembleStagingDebug` para emulador | APK |
| Samsung | `packages/tv-client/` + `tizen/` | `npm --prefix tizen run build`, luego paquete/firma Tizen | `dist/` y `.wgt` |
| LG | `packages/tv-client/` + `webos/` | `npm --prefix webos run build`, luego `package:webos` | `dist/` y `.ipk` |

Para empaquetar LG/Samsung, Vite exige `VITE_API_BASE_URL`; para Android la variante Gradle fija `API_BASE_URL`. El cliente instalado necesita una URL accesible desde **esa TV**. `10.0.2.2` sirve en el emulador Android, mientras Samsung y LG necesitan una dirección alcanzable según su red. El `docker exec` de algunas instrucciones Samsung opera el SDK/emulador dentro de un contenedor: no participa en la comunicación normal del usuario con Go.

## 4. Primer acto: cargar y publicar el episodio

1. El operador entra al **panel** servido en `/admin/`. [`admin/src/main.tsx`](../admin/src/main.tsx) tiene los formularios y llama al cliente HTTP del panel en [`admin/src/operationsApi.ts`](../admin/src/operationsApi.ts).
2. El panel envía `POST /v1/admin/series`, después `POST /v1/admin/series/{series_id}/seasons` y `POST /v1/admin/seasons/{season_id}/episodes`. Esas rutas se registran en [`backend/cmd/api/main.go`](../backend/cmd/api/main.go). El `{id}` representa un UUID real generado al guardar cada entidad.
3. El adaptador [`admin/adapters/http/handler.go`](../backend/internal/admin/adapters/http/handler.go) decodifica JSON y llama a `CreateSeries`, `CreateSeason` o `CreateEpisode` de [`admin/application/service.go`](../backend/internal/admin/application/service.go). El servicio comprueba permisos y datos, y el repositorio en [`admin/adapters/postgres/repository.go`](../backend/internal/admin/adapters/postgres/repository.go) persiste la información.
4. La serie y el episodio **nacen sin publicar**. Para el episodio, el panel puede registrar una URL de fuente y pedir validación; al publicarlo, el backend exige que el estado de esa fuente sea `VALID`. Se puede usar una fuente externa o un video preparado, según configuración. La temporada se vincula a la serie y el episodio a la temporada.
5. Cuando el catálogo cambia, el backend puede avisar mediante `GET /v1/catalog/events` (SSE). El aviso no transporta toda la serie: el cliente vuelve a pedir el catálogo por HTTP.

**Reglas de negocio observables en este acto:** un operador sin permiso de catálogo no puede crear contenido; un título y número de episodio inválidos se rechazan; publicar un episodio con fuente no válida se rechaza. La validación, el estado de publicación y los permisos viven en Go, aunque el panel también ofrezca controles que orientan al operador.

## 5. Segundo acto: la TV encuentra la serie

La persona ya autenticada selecciona un perfil. El cliente solicita `GET /v1/series` y, al abrir la ficha, `GET /v1/series/{series_id}`. Envía un token `Authorization: Bearer …` y `X-Profile-ID`. En Samsung/LG lo agrega [`packages/tv-client/src/api/http.ts`](../packages/tv-client/src/api/http.ts); en Android lo declara [`TecnocableGoTvApi.kt`](../app/src/main/java/com/tecnocable/go/data/remote/tv/TecnocableGoTvApi.kt) y lo usa la capa `data/remote/tv/`.

El router de [`backend/cmd/api/main.go`](../backend/cmd/api/main.go) autentica la solicitud y la dirige a [`catalog/adapters/http/series_handler.go`](../backend/internal/catalog/adapters/http/series_handler.go). Allí se valida el perfil, se pide la consulta a [`catalog/application/series.go`](../backend/internal/catalog/application/series.go) y el repositorio PostgreSQL obtiene **serie → temporadas → episodios visibles**. El JSON de detalle incluye `seasons` con sus `episodes`. La respuesta del catálogo no debe exponer una URL privada de reproducción: conocer un título no equivale a estar autorizado a reproducirlo.

```text
TV → Nginx → ruta HTTP Go → caso de uso de catálogo → PostgreSQL
TV ← Nginx ← JSON de serie, temporadas y episodios ←──────────┘
```

En pantalla, Android usa [`SeriesScreen.kt`](../app/src/main/java/com/tecnocable/go/presentation/screens/series/SeriesScreen.kt) y [`SeriesViewModel.kt`](../app/src/main/java/com/tecnocable/go/presentation/screens/series/SeriesViewModel.kt). Samsung y LG usan la misma aplicación React en [`packages/tv-client/src/app/App.tsx`](../packages/tv-client/src/app/App.tsx), compilada dos veces para sus respectivas plataformas.

## 6. Tercer acto: pulsar «Reproducir»

El cliente puede consultar `GET /v1/progress/{profile_id}/EPISODE/{episode_id}` para retomar la posición. Luego envía `POST /v1/playbacks` con `profile_id` y `content: { type: "EPISODE", id: "<uuid-del-episodio>" }`. El ejemplo usa nombres explicativos; los IDs reales son UUID. Los clientes también pueden incluir un permiso parental temporal cuando corresponde.

[`playback/adapters/http/handler.go`](../backend/internal/playback/adapters/http/handler.go) valida la forma del JSON y llama a `Create` en [`playback/application/service.go`](../backend/internal/playback/application/service.go). Este caso de uso, en orden, comprueba que el cliente exista y esté activo, que el perfil le pertenezca, que el episodio esté disponible para ese perfil y edad, que exista autorización adulta si hace falta, y que la fuente pueda resolverse. Después pide a Redis una **reserva temporal** de reproducción respetando el máximo de pantallas del plan. Si todo sale bien devuelve `201` con `playback_id`, `url`, `protocol`, vencimiento e intervalo de heartbeat. Si falla, devuelve un error concreto, por ejemplo `CONCURRENT_STREAM_LIMIT` o `CONTENT_UNAVAILABLE`.

```json
{
  "playback_id": "<uuid-de-la-reserva>",
  "url": "<url-autorizada-de-video>",
  "protocol": "HLS",
  "heartbeat_interval_seconds": 30
}
```

**Este JSON es ilustrativo**: el protocolo puede ser MP4, HLS u otro soportado, y la respuesta real incluye campos adicionales. La URL se devuelve al autorizar; la ficha pública no es la fuente de verdad para reproducir.

El reproductor usa esa URL con **peticiones HTTP de video**. Si es HLS, solicita el manifiesto y segmentos; si es MP4, pide el archivo o rangos. Según la fuente, esas peticiones van a un servidor externo o a la API (`/v1/vod/file` con un ticket). Samsung usa AVPlay desde [`tizen/src/media/AvPlayEngine.ts`](../tizen/src/media/AvPlayEngine.ts); LG usa `<video>`/HLS.js en [`packages/tv-client/src/media/Player.tsx`](../packages/tv-client/src/media/Player.tsx); Android usa Media3 en su pantalla/reproductor [`PlayerScreen.kt`](../app/src/main/java/com/tecnocable/go/presentation/screens/player/PlayerScreen.kt). Los tres consumen **el mismo permiso y contrato de reproducción**, aunque el motor de video sea distinto.

## 7. Cuarto acto: mientras reproduce y al terminar

El cliente renueva la reserva con `PUT /v1/playbacks/{playback_id}/heartbeat`; Redis mantiene vivo ese estado temporal. También envía `POST /v1/progress` con perfil, episodio, posición y duración. [`playback/application/progress.go`](../backend/internal/playback/application/progress.go) comprueba que el perfil pertenezca al cliente, verifica permiso adulto si corresponde, normaliza posiciones y marca completado al llegar al **90 %**. [`playback/adapters/postgres/repository.go`](../backend/internal/playback/adapters/postgres/repository.go) guarda el progreso duradero. Al salir, el cliente llama `DELETE /v1/playbacks/{playback_id}` para liberar la reserva; si desaparece sin hacerlo, la reserva expira por TTL. Ese TTL es una protección de limpieza, no el modo normal de cierre.

Cuando vuelve al inicio, `GET /v1/progress/{profile_id}` permite construir «Continuar viendo». Al abrir de nuevo el episodio, el cliente lee su posición y empieza cerca de donde quedó. Para avanzar de capítulo, `GET /v1/episodes/{episode_id}/next` devuelve el siguiente episodio disponible; para volver a escoger temporada, la TV reutiliza el detalle de la serie.

Aquí hay dos datos diferentes que suelen confundirse:

| Dato | Dónde | Para qué |
|---|---|---|
| **Reserva de reproducción** | Redis | Controlar sesiones activas, límite de pantallas y caducidad rápida. |
| **Progreso** | PostgreSQL | Recordar la posición entre sesiones y dispositivos del mismo perfil. |

## 8. ¿HTTP, WebSocket, SSE o video?

Sí: el backend **abre un servidor HTTP**. Go escucha en `:8080` dentro de su contenedor; Nginx ofrece una entrada común, normalmente `http://<host>:8088` en desarrollo. La TV no llama a PostgreSQL, Redis o MinIO directamente. Habla con la API por HTTP; la API responde JSON y consulta los almacenes necesarios.

| Canal | Dirección | Ejemplo en esta historia |
|---|---|---|
| HTTP normal + JSON | Cliente → API → cliente | Pedir ficha, autorizar reproducción, guardar progreso. Es **solicitud y respuesta**, no comunicación unidireccional. |
| SSE sobre HTTP | API → cliente, después de que el cliente abre la conexión | Avisar que cambió el catálogo; el cliente vuelve a consultarlo. |
| HTTP de medios | Reproductor → fuente de video | MP4 o manifiesto/segmentos HLS; puede ir a fuente externa o a `/v1/vod/file`. |
| WebSocket | No forma parte del flujo de producto aquí | Algunos test o herramientas de navegador pueden usarlo, pero la TV no necesita WebSocket para este recorrido. |

## 9. Las carpetas que toca **este** ejemplo

| Carpeta | Papel exacto en el recorrido |
|---|---|
| [`admin/src/`](../admin/src/) | Formulario y llamadas de administración para cargar la serie y el episodio. |
| [`backend/internal/admin/`](../backend/internal/admin/) | Permisos, validación, publicación y persistencia del catálogo administrado. |
| [`backend/internal/catalog/`](../backend/internal/catalog/) | Lectura del catálogo visible para un perfil; ficha de serie y siguiente episodio. |
| [`backend/internal/auth/`](../backend/internal/auth/) y [`profile/`](../backend/internal/profile/) | Cuenta, token, pertenencia del perfil y autorizaciones parentales. |
| [`backend/internal/playback/`](../backend/internal/playback/) | Autorizar video, reservar sesión, heartbeat, liberar y guardar progreso. |
| [`backend/internal/platform/`](../backend/internal/platform/) | Configuración HTTP, PostgreSQL/Redis/S3 y posible entrega de VOD preparado. |
| [`backend/migrations/`](../backend/migrations/) | Tablas SQL que sostienen los datos. |
| [`deploy/`](../deploy/) | Contenedores, dependencias y proxy de entrada. |
| [`packages/tv-client/src/`](../packages/tv-client/src/) | Pantallas y cliente API compartidos por LG y Samsung. |
| [`tizen/src/`](../tizen/src/) | Arranque Samsung, control remoto y AVPlay. |
| [`webos/src/`](../webos/src/) | Arranque LG; usa el reproductor web compartido. |
| [`app/src/main/`](../app/src/main/) | Cliente Android Kotlin independiente: Compose, Retrofit/OkHttp y Media3. |

Para **encontrar un fallo**, sigue el recorrido en sentido de la petición: si la serie no aparece, revisa publicación, permisos y catálogo; si aparece pero no reproduce, mira validación de fuente y `POST /v1/playbacks`; si reproduce pero no retoma, mira `POST /v1/progress` y la lectura posterior. Si solo falla en una marca de TV, compara el reproductor o la configuración de URL de esa plataforma.

## 10. Resumen para explicárselo a otra persona

> «Construimos un backend Go que escucha HTTP. El panel React carga y publica contenido mediante esa API. Android TV, Samsung y LG piden por HTTP el mismo catálogo y autorización de reproducción; Samsung y LG comparten pantallas React, pero cada plataforma usa su propio motor de video. Go aplica las reglas de clientes, perfiles, edad y pantallas simultáneas; PostgreSQL guarda catálogo y progreso, Redis mantiene las reproducciones activas y MinIO puede almacenar recursos o VOD preparado. El video se obtiene por HTTP desde la fuente autorizada. SSE solo avisa cambios del catálogo: no usamos WebSocket para esta experiencia.»

### Una limitación del estado actual

La configuración de producción requiere el proveedor de clientes `php`, pero [`backend/cmd/api/main.go`](../backend/cmd/api/main.go) todavía indica que ese proveedor no está implementado. Por tanto, esta guía describe la arquitectura y el recorrido soportado por el código local; **no certifica que el despliegue de producción esté completo**.
