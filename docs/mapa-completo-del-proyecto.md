# Tecnocable GO: mapa completo del repositorio y comunicación entre componentes

> Revisado contra el código del repositorio el 27 de octubre de 2026. Esta guía describe el código fuente actual. Los directorios de compilación y las herramientas locales pueden variar entre computadoras.

## 1. La idea en una página

Tecnocable GO tiene **una API central escrita en Go**, un panel administrativo web y **tres clientes de TV**: Android TV, Samsung Tizen y LG webOS. Samsung y LG comparten la mayor parte de la aplicación React/TypeScript en `packages/tv-client/`; Android es una aplicación Kotlin independiente. Los cuatro consumen contratos de la misma API. Una TV **no abre PostgreSQL ni Redis directamente**.

```mermaid
flowchart LR
    A[Android TV<br>Kotlin + Compose + Media3] -->|HTTP/JSON y SSE| N[Nginx]
    S[Samsung Tizen<br>React + AVPlay] -->|HTTP/JSON y SSE| N
    L[LG webOS<br>React + HTMLVideo/HLS.js] -->|HTTP/JSON y SSE| N
    W[Panel web React] -->|HTTP/JSON y SSE de trabajos| N
    M[Celular: activación] -->|HTTP| N
    N -->|proxy HTTP| G[API Go :8080]
    N -->|/admin y /activate| W
    G --> P[(PostgreSQL)]
    G --> R[(Redis)]
    G --> O[(MinIO/S3)]
    G --> X[Fuentes de video y metadatos externos]
    J[media-analyzer] --> P
    J --> X
```

La comunicación ordinaria **no es unidireccional**: el cliente solicita algo por HTTP y Go responde. No se usa WebSocket para el flujo de producto. Hay una conexión **SSE** que la TV abre con HTTP y por la que Go envía avisos de cambio de catálogo del servidor hacia la TV. El video usa solicitudes HTTP adicionales de MP4 o HLS. El panel tiene también SSE para el progreso de algunos trabajos.

## 2. Mapa de las carpetas de la raíz

| Ruta | Qué es y para qué sirve |
|---|---|
| [`backend/`](../backend/) | API Go, lógica de negocio, migraciones SQL y proceso de análisis multimedia. |
| [`admin/`](../admin/) | Panel de operación React/TypeScript: catálogo, fuentes, publicidad, reportes y tareas. |
| [`app/`](../app/) | **Cliente Android TV**, Kotlin/Compose/Media3. Esta carpeta no es la aplicación compartida de LG/Samsung. |
| [`packages/tv-client/`](../packages/tv-client/) | Pantallas, reglas de presentación, API y estilos compartidos por **LG webOS y Samsung Tizen**. |
| [`tizen/`](../tizen/) | Entrada y adaptaciones de Samsung, AVPlay, SDK/emulador y empaquetado `.wgt`. |
| [`webos/`](../webos/) | Entrada y recursos de LG, simulador y empaquetado `.ipk`. |
| [`deploy/`](../deploy/) | Docker Compose, Nginx, configuración de desarrollo y configuración prevista para producción. |
| [`docs/`](./) | Guías, planes y registros de verificación. Esta guía está aquí. |
| [`design/tv/`](../design/tv/) | Tokens de diseño y notas de paridad visual entre clientes TV. |
| [`scripts/`](../scripts/) | Generación de tokens de diseño y un entorno de pruebas extremo a extremo del reproductor. |
| [`gradle/`](../gradle/) | Wrapper, catálogo de versiones y configuración del sistema de construcción Android. |
| [`package.json`](../package.json) y `package-lock.json` | Workspaces npm: `packages/tv-client`, `tizen` y `webos`. `admin` tiene su propio `package.json`. |
| [`settings.gradle.kts`](../settings.gradle.kts), [`build.gradle.kts`](../build.gradle.kts), `gradlew` | Construcción Gradle del cliente Android. |
| [`README.md`](../README.md), [`PRODUCT.md`](../PRODUCT.md), [`DESIGN.md`](../DESIGN.md) | Introducción, visión de producto y decisiones de diseño. Algunos párrafos del README hablan del primer hito Android; para la estructura actual conviene usar esta guía. |

**Directorios locales o generados:** `node_modules/` contiene dependencias npm; `build/`, `app/build/`, `tizen/dist/`, `webos/dist/`, `webos/artifacts/` y `deploy/admin-dist/` contienen salidas de compilación o copias. `.gradle/`, `.kotlin/`, `.idea/` son estado de herramientas. `.tools/` aloja herramientas y SDK locales, incluido el de Tizen. `.git/` guarda el historial. `.agents/`, `.codex/`, `.opencode/`, `.superpowers/` son configuración local de agentes. `.aws/`, `deploy/.env`, `deploy/tls/` y `local.properties` pueden contener configuración sensible o específica del equipo; no son arquitectura de la aplicación y no deben copiarse a una explicación pública. `deploy/api` es un binario Go generado, no una carpeta de código fuente.

## 3. Backend Go: organización y responsabilidades

### 3.1 Estructura

```text
backend/
├── cmd/
│   ├── api/                 ejecutable de la API HTTP
│   └── media-analyzer/      ejecutable de análisis de medios
├── internal/
│   ├── admin/               administración, fuentes, metadatos y procesamiento
│   ├── advertising/         campañas y entrega publicitaria
│   ├── audience/            eventos y métricas de audiencia
│   ├── auth/                login, tokens y autorización por código/QR
│   ├── catalog/             canales, películas, series y episodios
│   ├── platform/            configuración, HTTP e infraestructura común
│   ├── playback/            autorización y control de reproducción
│   ├── profile/             perfiles, PIN y control parental
│   └── trailer/             sesiones y eventos de tráiler
├── migrations/              cambios versionados de PostgreSQL
├── api/                     OpenAPI y notas de contratos
├── scripts/                 consultas SQL de auditoría y conciliación
├── Dockerfile               imagen de los ejecutables Go
├── go.mod                   módulos y dependencias Go
└── go.sum                   hashes de dependencias
```

[`cmd/api/main.go`](../backend/cmd/api/main.go) es el **punto de conexión**: lee configuración, ejecuta migraciones, abre PostgreSQL/Redis/MinIO, construye repositorios y servicios, registra las rutas, inicia trabajadores periódicos y finalmente llama a `server.ListenAndServe()`. La API usa `net/http` de Go; su dirección se configura con `HTTP_ADDR`, que en Compose es `:8080`. La lista de rutas está en ese archivo; el contrato público está en [`api/openapi.yaml`](../backend/api/openapi.yaml).

La API es un **monolito modular**: un solo servidor HTTP reúne varios módulos, con fronteras internas. No son nueve microservicios independientes. `internal/` además restringe en Go quién puede importar esos paquetes.

### 3.2 Cómo se organiza un módulo

Varios módulos siguen esta ruta:

```text
HTTP/JSON → adapters/http → application → domain
                              ↓ puertos/interfases
                       adapters/postgres, redis, s3, source…
```

| Subcarpeta | Trabajo |
|---|---|
| `domain/` | Conceptos, estados y reglas puras del negocio. |
| `application/` | Casos de uso: pasos para iniciar sesión, autorizar reproducción, guardar progreso, etc.; declara las capacidades que necesita. |
| `adapters/http/` | Lee método, ruta, cabeceras y JSON; llama al caso de uso y traduce la respuesta a JSON/códigos HTTP. |
| `adapters/postgres/` | Ejecuta SQL y convierte filas de PostgreSQL a modelos del negocio. |
| `adapters/redis/` | Maneja estado temporal, límites y operaciones atómicas. |
| `adapters/s3/`, `adapters/source/`, otros | Hablan con almacenamiento o proveedores externos. |

No todos los módulos usan exactamente las mismas carpetas. Es una organización práctica, no una obligación del compilador.

### 3.3 Cada módulo de `internal/`

| Módulo y subcarpetas reales | Qué hace |
|---|---|
| [`auth/`](../backend/internal/auth/) `domain`, `application`, `adapters/customer`, `http`, `postgres`, `redis`, `token` | Identidad del cliente, login/renovación, autorización del dispositivo por código, tokens y límites de intentos. El proveedor de cliente simulado está en `customer/`. |
| [`profile/`](../backend/internal/profile/) `domain`, `application`, `adapters/http`, `notifier`, `password`, `postgres`, `redis` | Selección y administración de perfiles, PIN de perfil, PIN adulto, permisos temporales y reglas de madurez. |
| [`catalog/`](../backend/internal/catalog/) `domain`, `application`, `adapters/http`, `postgres` | Lectura de canales, categorías, películas, series, episodios, búsqueda y eventos SSE de catálogo. |
| [`playback/`](../backend/internal/playback/) `domain`, `application`, `adapters/http`, `parental`, `postgres`, `redis`, `source` | Decide si un perfil puede reproducir, resuelve la URL y protocolo, crea un lease temporal, recibe heartbeat, guarda/libera reproducción y progreso. |
| [`admin/`](../backend/internal/admin/) `domain`, `application`, `adapters/http`, `intro`, `metadata`, `password`, `postgres`, `search`, `source`, `thumbnail` | Edición de catálogo, validación de fuentes, búsqueda administrativa, TMDB/OMDb, imágenes, preparación y análisis de medios, intros/créditos. |
| [`advertising/`](../backend/internal/advertising/) `domain`, `application`, `delivery`, `adapters/http`, `postgres`, `s3` | Materiales, campañas, ventas, programación y selección/registro de anuncios. |
| [`audience/`](../backend/internal/audience/) `http`, `postgres` y lógica en la raíz | Recibe eventos de navegación y reproducción y produce datos de audiencia e informes. |
| [`trailer/`](../backend/internal/trailer/) | Eventos y sesiones de tráiler. |
| [`platform/`](../backend/internal/platform/) `config`, `httpapi`, `postgres`, `redisstore`, `s3store`, `vodstore` | Configuración, router/CORS/salud, migración SQL, comprobaciones de servicios, entrega de imágenes y VOD privado. |

[`migrations/`](../backend/migrations/) contiene archivos SQL numerados. No se modifica la base «a mano» para introducir una función nueva: una migración describe el cambio reproducible. [`backend/scripts/`](../backend/scripts/) tiene SQL operativo para revisar publicidad y audiencia; no es el camino principal de una petición de la TV.

### 3.4 Qué guarda cada servicio

| Servicio | Ejemplos de uso | Carpeta que lo conecta |
|---|---|---|
| PostgreSQL | Catálogo, perfiles, progreso, administración, campañas e historial. | `backend/internal/*/adapters/postgres/`, `audience/postgres/`, `platform/postgres/` |
| Redis | Autorizaciones y permisos temporales, límites de intentos, leases de reproducciones activas. | `auth/adapters/redis/`, `profile/adapters/redis/`, `playback/adapters/redis/` |
| MinIO, compatible con S3 | Imágenes, banners, previews y VOD preparado cuando está configurado. | `advertising/adapters/s3/`, `platform/s3store/`, `platform/vodstore/`, partes de `admin/` |
| Fuentes multimedia | MP4/HLS externo o video preparado; la API valida/resuelve la fuente y entrega la URL autorizada. | `playback/adapters/source/`, `admin/adapters/source/`, `platform/vodstore/` |

El proceso [`cmd/media-analyzer/`](../backend/cmd/media-analyzer/) es distinto del servidor HTTP: analiza medios en segundo plano. Otras tareas periódicas también se inician dentro del proceso API. El cliente TV nunca llama directamente a este proceso.

## 4. Cliente compartido para LG y Samsung

```text
packages/tv-client/
├── src/
│   ├── app/          App.tsx: entrada funcional, secciones, ficha y navegación
│   ├── api/          cliente fetch, DTO/tipos, SSE
│   ├── auth/         flujo de emparejamiento por código
│   ├── audience/     señales de consumo/reproducción
│   ├── advertising/  anuncios en interfaz y reproducción
│   ├── features/     account, favorites, home, preview, profiles, search, trailer
│   ├── focus/        navegación con D-pad, mouse y foco TV
│   ├── media/        reproductor web, HLS.js, progreso, subtítulos, marcadores
│   ├── platform/     configuración de plataforma y almacenamiento local
│   ├── theme/        tokens CSS
│   └── styles.css    estilos generales
├── package.json      workspace @tecnocable/tv-client
└── tsconfig.json     tipos TypeScript
```

[`src/app/App.tsx`](../packages/tv-client/src/app/App.tsx) decide qué pantalla mostrar: login, perfiles, Inicio, Películas, Series, Canales, Mi lista, Buscar, detalle y reproducción. Pide datos a [`src/api/http.ts`](../packages/tv-client/src/api/http.ts), que forma la URL, agrega el token `Authorization: Bearer …` y, cuando corresponde, `X-Profile-ID` y permisos parentales. [`src/api/types.ts`](../packages/tv-client/src/api/types.ts) define la forma que espera de los JSON. [`src/api/events.ts`](../packages/tv-client/src/api/events.ts) interpreta los avisos SSE de cambios del catálogo.

`features/` separa pantallas y funciones; `focus/` trata las teclas y el foco de una TV; `media/` contiene el reproductor HTML y la lógica compartida de controles y progreso. [`platform/runtime.ts`](../packages/tv-client/src/platform/runtime.ts) permite sustituir los componentes multimedia por los de Samsung sin duplicar toda la aplicación. `theme/tokens.css` puede regenerarse desde `design/tv/tokens.json` con `scripts/generate-tv-tokens.mjs`.

## 5. Samsung Tizen

```text
tizen/
├── src/
│   ├── main.tsx               configura TIZEN_TV y monta la App compartida
│   ├── media/                 AVPlay, superficie, player, tráilers y previews
│   ├── platform/              API Samsung, teclas, rueda y ciclo de vida
│   └── tizenCompatibility.css ajustes de estilo del navegador Samsung
├── public/                    config.xml, iconos y recursos del paquete
├── scripts/                   verificación, empaquetado y instalación
├── emulator/                  Dockerfile y script para ejecutar el SDK/emulador
├── index.html                 documento de entrada
├── vite.config.ts             compilación Vite
├── package.json               comandos npm
└── dist/                      resultado generado; después, WGT firmado
```

[`tizen/src/main.tsx`](../tizen/src/main.tsx) importa `App` de `packages/tv-client`, declara la plataforma `TIZEN_TV` y reemplaza los componentes de video por [`TizenPlayer.tsx`](../tizen/src/media/TizenPlayer.tsx), preview y tráiler. [`AvPlayEngine.ts`](../tizen/src/media/AvPlayEngine.ts) envuelve el motor nativo **Samsung AVPlay**. [`session.ts`](../tizen/src/media/session.ts) coordina su uso. [`platform/tizen.ts`](../tizen/src/platform/tizen.ts) inicializa la integración de Tizen y el control remoto; `public/config.xml` declara la app y permisos.

`npm --prefix tizen run build` produce archivos web en `tizen/dist/`; el SDK los firma/empaqueta como `.wgt` y SDB instala el paquete en emulador o TV. Docker en `tizen/emulator/` aloja **el SDK y la VM de desarrollo**; no es parte del tráfico entre la app instalada y la API. `docker exec` sirve para operar herramientas dentro de ese contenedor. La app Samsung ya instalada habla por HTTP con la URL compilada en `VITE_API_BASE_URL`. Consulta [`tizen/README.md`](../tizen/README.md) para los comandos y la firma.

## 6. LG webOS

```text
webos/
├── src/main.tsx       configura WEBOS_TV y monta la App compartida
├── public/            appinfo.json, iconos y biblioteca webOSTV.js
├── scripts/           revisión del bundle final
├── .simulator/         simulador LG local y run.sh; herramienta de desarrollo
├── index.html          documento de entrada
├── vite.config.ts      compilación Vite
├── package.json        comandos npm
├── dist/               salida web generada
└── artifacts/          posible salida .ipk generada
```

[`webos/src/main.tsx`](../webos/src/main.tsx) monta la **misma** `App` compartida y define `WEBOS_TV`. LG utiliza el reproductor de [`packages/tv-client/src/media/Player.tsx`](../packages/tv-client/src/media/Player.tsx): elemento HTML `<video>` y HLS.js o HLS nativo cuando procede. `public/appinfo.json` identifica el paquete LG. `npm --prefix webos run build` crea `dist/`, y `package:webos` puede producir un `.ipk` mediante la CLI LG. El simulador lee esos archivos web. Como Samsung, LG consume la API configurada con `VITE_API_BASE_URL`; no consulta la base de datos directamente. Consulta [`webos/README.md`](../webos/README.md).

## 7. Android TV

```text
app/
├── build.gradle.kts              variantes, dependencias y API_BASE_URL
├── proguard-rules.pro             reglas de optimización de Android
└── src/
    ├── main/
    │   ├── AndroidManifest.xml    app, permisos y actividad inicial
    │   ├── java/com/tecnocable/go/
    │   │   ├── core/result/       representación común de resultados
    │   │   ├── domain/model/      modelos de películas, perfiles, etc.
    │   │   ├── domain/repository/  interfaces que necesita la app
    │   │   ├── domain/usecase/     operaciones de negocio del cliente
    │   │   ├── data/local/        sesión y favoritos locales
    │   │   ├── data/remote/auth/   login, tokens, QR y Retrofit de auth
    │   │   ├── data/remote/tv/     Retrofit/DTO y repositorios TV
    │   │   ├── di/                 módulos de inyección de dependencias
    │   │   └── presentation/       pantallas Compose, navegación y tema
    │   └── res/                   textos e imágenes Android
    ├── remote/java/.../di/         implementaciones de red para variantes reales
    ├── mock/java/.../             datos y repositorios de prueba local
    ├── staging/ y lan/            configuración HTTP de desarrollo
    ├── test/ y testMock/          pruebas locales
    └── androidTest/               pruebas en dispositivo/emulador
```

Dentro de `presentation/screens/` hay carpetas `splash`, `login`, `profiles`, `home`, `search`, `series`, `player`, `trailer` y `account`; `player/components/` y `home/components/` guardan piezas de esas pantallas. `presentation/navigation/` define rutas y cambios de pantalla; `presentation/theme/` define el aspecto; `presentation/advertising/` muestra anuncios. La pantalla Compose habla con un ViewModel/caso de uso; éste usa una interfaz en `domain/repository/`, y la implementación real está en `data/remote/`. [`RemoteRepositoryModule.kt`](../app/src/remote/java/com/tecnocable/go/di/RemoteRepositoryModule.kt) conecta esas interfaces con **Retrofit/OkHttp**. [`TecnocableGoTvApi.kt`](../app/src/main/java/com/tecnocable/go/data/remote/tv/TecnocableGoTvApi.kt) declara rutas y cabeceras; [`RemoteCatalogUpdatesRepository.kt`](../app/src/main/java/com/tecnocable/go/data/remote/tv/RemoteCatalogUpdatesRepository.kt) escucha SSE. El reproductor Android usa **Media3** y no reutiliza el código React.

[`app/build.gradle.kts`](../app/build.gradle.kts) define `staging`, `lan` y `prod`: el emulador usa normalmente `http://10.0.2.2:8088/`; una TV física necesita la dirección de red accesible de la máquina; producción recibe una URL HTTPS configurada al compilar. `10.0.2.2` es especial del emulador Android y no sirve como dirección para LG/Samsung.

## 8. Panel web administrativo

```text
admin/
├── src/
│   ├── main.tsx          interfaz y flujos de administración
│   ├── operationsApi.ts   cliente HTTP del panel
│   ├── components/        formularios, editores, publicidad y reportes
│   ├── feedback/          mensajes de acciones
│   ├── processing/        tipos del procesamiento multimedia
│   └── *.css, *.test.*    estilos y pruebas
├── e2e/                 pruebas de navegador
├── public/              recursos estáticos
├── index.html           punto de entrada web
├── Dockerfile           construcción/servidor del panel
├── nginx.conf           configuración del servidor estático del panel
└── package.json         comandos y dependencias React/Vite
```

[`operationsApi.ts`](../admin/src/operationsApi.ts) llama a rutas `/v1/admin/...` de Go, normalmente a través de Nginx; el panel no habla SQL con PostgreSQL. Las mutaciones del catálogo se hacen mediante la API, que las valida, guarda y puede avisar por SSE a las TVs. [`main.tsx`](../admin/src/main.tsx) también usa SSE para mostrar el avance de ciertos trabajos de análisis multimedia. `admin/e2e/` puede usar el WebSocket de Chrome DevTools para **automatizar pruebas de navegador**; eso no implica que los clientes TV usen WebSocket con Go.

## 9. Despliegue y puertos

[`deploy/compose.yaml`](../deploy/compose.yaml) declara:

| Servicio Docker | Función |
|---|---|
| `postgres` | Datos permanentes. |
| `redis` | Estado temporal y operaciones rápidas/atómicas. |
| `minio` y `minio-init` | Almacenamiento S3 y creación inicial del bucket. |
| `api` | Servidor Go HTTP, `HTTP_ADDR=:8080`. |
| `media-analyzer` | Proceso separado de análisis multimedia. |
| `local-media` | Nginx que sirve archivos de medios locales de desarrollo, por defecto en el puerto `8081`. |
| `admin` | Archivos compilados del panel. |
| `nginx` | Proxy inverso: en desarrollo publica por defecto el puerto `8088`. |

En [`deploy/nginx/nginx.conf`](../deploy/nginx/nginx.conf), `/admin/` y `/activate` van al panel y las demás rutas, incluidas `/v1/...` y `/assets/...`, van a Go. `/v1/catalog/events` desactiva buffering para SSE. También se protege el tratamiento de logs de los tickets de `/v1/vod/file`. La API `api:8080` es una **dirección interna entre contenedores**; Compose de desarrollo también mapea `8080:8080` al host. Las TVs deben usar una dirección alcanzable desde su propia red, no `api:8080` ni `localhost` de la TV.

[`compose.production.yaml`](../deploy/compose.production.yaml) configura Nginx en `80/443`, certificado TLS y variables obligatorias. [`nginx.production.conf`](../deploy/nginx/nginx.production.conf) redirige HTTP público a HTTPS. El overlay productivo elimina el puerto `8080` del host para permitir réplicas API detrás de Nginx y ejecuta migraciones mediante un servicio independiente antes de arrancarlas. **Estado real a tener presente:** esa configuración exige `CUSTOMER_PROVIDER=php`, pero [`backend/cmd/api/main.go`](../backend/cmd/api/main.go) todavía termina con error cuando se selecciona el proveedor PHP; hoy sólo construye el proveedor simulado. Por tanto, la configuración de producción no demuestra un despliegue funcional completo hasta implementar/conectar ese proveedor.

## 10. Cómo hablan clientes y servidor, paso a paso

### 10.1 Petición HTTP normal: ida y vuelta

Go **abre un servidor HTTP** en `:8080` y espera conexiones. El cliente conoce una URL base. Cuando necesita datos, envía una petición como:

```http
GET /v1/movies HTTP/1.1
Authorization: Bearer <token_de_sesion>
X-Profile-ID: <id_del_perfil>
```

La respuesta vuelve al mismo cliente, por ejemplo:

```http
HTTP/1.1 200 OK
Content-Type: application/json

{"items":[{"id":"…","title":"…"}]}
```

`GET` consulta; `POST` crea o envía datos; `PUT`/`PATCH` actualiza; `DELETE` libera o elimina según la ruta. El navegador TV usa `fetch` en [`http.ts`](../packages/tv-client/src/api/http.ts); Android usa Retrofit en [`TecnocableGoTvApi.kt`](../app/src/main/java/com/tecnocable/go/data/remote/tv/TecnocableGoTvApi.kt); el panel usa su propio cliente HTTP en [`operationsApi.ts`](../admin/src/operationsApi.ts). Todos reciben respuestas: **la comunicación HTTP es bidireccional** en cada petición.

### 10.2 Un recorrido concreto: ver una película o episodio

1. La app inicia sesión o recupera sesión; elige perfil. El servidor entrega/valida tokens.
2. La app pide `/v1/movies`, `/v1/series` o `/v1/channels`; Go lee el catálogo autorizado desde PostgreSQL y devuelve JSON.
3. Al pulsar reproducir, la app envía `POST /v1/playbacks` con perfil y contenido. [`playback/application/service.go`](../backend/internal/playback/application/service.go) comprueba permisos y concurrencia, resuelve la fuente y crea un lease temporal en Redis.
4. Go responde con `playback_id`, URL de video, protocolo `HLS`/`MP4` e intervalo de heartbeat; se ve en [`playback/adapters/http/handler.go`](../backend/internal/playback/adapters/http/handler.go).
5. El motor de cada TV pide **el video** a la URL resultante. Esa URL puede apuntar a una fuente externa o al VOD privado `/v1/vod/file` cuando esté configurado; no todo el video pasa siempre por la misma ruta de la API.
6. Durante la reproducción, el cliente envía `PUT /v1/playbacks/{id}/heartbeat`, `POST /v1/progress` y, cuando corresponde, eventos de audiencia. Al salir, envía `DELETE /v1/playbacks/{id}`. Por eso «Continuar viendo» y el límite de pantallas pueden funcionar entre dispositivos.

### 10.3 SSE: avisos del servidor hacia las TVs

La TV hace `GET /v1/catalog/events` con `Accept: text/event-stream` y deja esa respuesta HTTP abierta. [`catalog/adapters/http/events.go`](../backend/internal/catalog/adapters/http/events.go) escribe un evento `catalog` cuando una modificación administrativa debe invalidar el catálogo. El mensaje es un **aviso**, no una copia de películas o datos del cliente. La TV entonces vuelve a consultar las rutas normales `/v1/...` con sus permisos. El canal SSE va servidor → cliente una vez abierto; una nueva acción de la TV se envía en otra petición HTTP. No es WebSocket.

### 10.4 Activación por celular

La TV pide un código en `/v1/auth/device/authorizations`; el usuario abre `/activate` en el celular y aprueba el código. Mientras tanto, la TV consulta periódicamente `/v1/auth/device/token`. Es **polling HTTP**: la TV pregunta varias veces hasta recibir autorización, no mantiene un WebSocket de chat. En desarrollo el intervalo configurado por defecto es de tres segundos.

### 10.5 ¿Dónde modificar cada extremo?

| Quiero cambiar… | Cliente | Servidor |
|---|---|---|
| Listado de películas y géneros | `packages/tv-client/src/app/` para LG/Samsung; Android `presentation/screens/home/` | `catalog/adapters/http/`, `catalog/application/`, `catalog/adapters/postgres/` |
| Login o QR | `packages/tv-client/src/auth/` y `app/.../data/remote/auth/` | `auth/adapters/http/`, `auth/application/`, `auth/adapters/redis/` |
| Perfiles y PIN | `features/profiles/` y Android `presentation/screens/profiles/` | `profile/` |
| Reproductor | `packages/tv-client/src/media/`, `tizen/src/media/`, Android `presentation/screens/player/` | `playback/` y `platform/vodstore/` |
| Anuncios y audiencia | `advertising/`, `audience/`, Android `presentation/advertising/` | `advertising/`, `audience/` |
| Panel y operación | `admin/src/` | `admin/` y rutas `/v1/admin/...` |
| URL/puertos/TLS | `.env.local` del cliente o variante Android | `deploy/`, `platform/config/` |

Para seguir una función de extremo a extremo: busca la ruta en `backend/cmd/api/main.go`, abre el handler, sigue el servicio de `application`, luego el adapter PostgreSQL/Redis; después busca esa ruta en `packages/tv-client/src/api/`, `app/.../data/remote/` o `admin/src/operationsApi.ts` y termina en la pantalla que la llama.

## 11. Resumen que se puede explicar a dirección

> «Construimos una API central en Go que expone rutas HTTP. Android TV, Samsung Tizen, LG webOS y el panel web consumen esas rutas con peticiones y respuestas JSON. Samsung y LG comparten la interfaz React, pero cada uno usa su propio motor de video; Android es nativo. PostgreSQL guarda la información, Redis controla estados temporales como reproducciones activas, y MinIO guarda archivos. Para cambios del catálogo usamos avisos SSE y la TV vuelve a pedir los datos autorizados. Nginx publica el panel y la API bajo una dirección común. El entorno de desarrollo funciona con Docker; la integración del proveedor PHP exigida por la configuración de producción sigue pendiente en el código actual». 

