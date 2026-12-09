# Tecnocable GO: guía técnica de arquitectura, funcionamiento y mantenimiento

> Documento de estudio basado en el código existente al 4 de octubre de 2026. Su objetivo es que una persona pueda entender, modificar, probar y desplegar el proyecto sin depender de quien lo construyó.

## Índice

1. [Qué es el sistema](#1-qué-es-el-sistema)
2. [Mapa general](#2-mapa-general)
3. [Arquitecturas utilizadas](#3-arquitecturas-utilizadas)
4. [Cómo leer el repositorio](#4-cómo-leer-el-repositorio)
5. [Backend en Go](#5-backend-en-go)
6. [Comunicación: REST, SSE y ausencia de WebSocket](#6-comunicación-rest-sse-y-ausencia-de-websocket)
7. [Base de datos y almacenamiento](#7-base-de-datos-y-almacenamiento)
8. [Autenticación, sesiones y perfiles](#8-autenticación-sesiones-y-perfiles)
9. [Reproductor y autorización de video](#9-reproductor-y-autorización-de-video)
10. [Límite de pantallas simultáneas](#10-límite-de-pantallas-simultáneas)
11. [Audiencia, consumo y progreso](#11-audiencia-consumo-y-progreso)
12. [Publicidad](#12-publicidad)
13. [Panel web](#13-panel-web)
14. [Aplicación Android TV](#14-aplicación-android-tv)
15. [Docker y red](#15-docker-y-red)
16. [Cambiar entre emulador y TV real](#16-cambiar-entre-emulador-y-tv-real)
17. [Qué archivo cambiar según la tarea](#17-qué-archivo-cambiar-según-la-tarea)
18. [Orden recomendado para construir o ampliar una función](#18-orden-recomendado-para-construir-o-ampliar-una-función)
19. [Pruebas y diagnóstico](#19-pruebas-y-diagnóstico)
20. [Límites actuales antes de producción](#20-límites-actuales-antes-de-producción)
21. [Ruta de estudio](#21-ruta-de-estudio)

## 1. Qué es el sistema

Tecnocable GO tiene tres aplicaciones principales y varios servicios de infraestructura:

| Parte | Tecnología | Responsabilidad |
|---|---|---|
| API | Go, `net/http` | Autenticación, catálogo, perfiles, reproducción, publicidad y audiencia |
| Panel administrativo | React, TypeScript, Vite | Administrar contenido, campañas, ventas, horarios y reportes |
| Cliente TV | Kotlin, Jetpack Compose, Media3 | Navegar con mando, elegir perfil y reproducir canales o VOD |
| PostgreSQL | SQL | Datos duraderos e historial comercial |
| Redis | Redis + Lua | Permisos temporales, control de sesiones activas y límites simultáneos |
| MinIO | API compatible con S3 | Portadas, fotogramas, banners y VOD preparado |
| Nginx | Proxy inverso | Una entrada para `/admin`, `/v1`, `/assets` y `/activate` |
| FFmpeg/Chromaprint | Procesos backend | Miniaturas, preparación de video y detección de intros/créditos |

No está dividido en microservicios independientes. Es un **monolito modular**: una sola API ejecuta varios módulos de negocio bien separados. Esta decisión reduce operaciones y mantiene límites internos útiles.

## 2. Mapa general

```mermaid
flowchart LR
    TV[Android TV\nCompose + Media3] -->|HTTPS/REST| NG[Nginx]
    TV -->|SSE catálogo| NG
    WEB[Panel React] -->|HTTPS/REST y SSE| NG
    NG --> API[API Go\nmonolito modular]
    API --> PG[(PostgreSQL)]
    API --> RD[(Redis)]
    API --> S3[(MinIO)]
    API --> MED[Archivos/HLS externos]
    WORK[Workers Go\nFFmpeg/Chromaprint] --> PG
    WORK --> S3
    PHONE[Celular] -->|abre /activate| NG
```

Un recorrido normal es:

```text
mando → Compose → ViewModel → caso de uso → interfaz Repository
      → implementación Retrofit → API HTTP → handler → application
      → domain + puerto → adapter PostgreSQL/Redis/S3
```

## 3. Arquitecturas utilizadas

### 3.1 Backend: DDD + Arquitectura Limpia + Hexagonal

Se combinan tres ideas compatibles:

- **DDD** modela conceptos del negocio: cliente, plan, perfil, campaña, reproducción, pedido y reserva.
- **Arquitectura Limpia** hace que las dependencias apunten hacia las reglas centrales.
- **Hexagonal** separa puertos, que son interfaces, de adaptadores, que hablan con PostgreSQL, Redis, HTTP o MinIO.

La regla mental es:

```text
adaptadores externos → aplicación → dominio
```

El dominio no debería importar PostgreSQL, HTTP, JSON, Redis ni Android. Un ejemplo real es `auth/domain/customer.go`: `PlanSnapshot` valida que el límite de transmisiones sea positivo sin saber dónde se guarda.

#### Capas reales

| Carpeta | Qué contiene | Ejemplo |
|---|---|---|
| `domain/` | Tipos, estados e invariantes puras | `Campaign.Matches`, niveles de madurez |
| `application/` | Casos de uso y puertos | autorizar reproducción, login, guardar progreso |
| `adapters/http/` | Traducción HTTP/JSON ↔ comandos | leer una solicitud y devolver códigos de error |
| `adapters/postgres/` | SQL y mapeo a dominio | catálogo, perfiles, progreso |
| `adapters/redis/` | Estado temporal y atómico | leases de reproducción, grants |
| `adapters/s3/` | Archivos | subir banners a MinIO |
| `cmd/api/main.go` | Composition root | construir objetos y conectarlos |

`internal` tiene además un significado en Go: paquetes fuera del árbol padre no pueden importarlo. Evita que otra aplicación dependa accidentalmente de detalles internos.

### 3.2 Android: Clean Architecture + MVVM + Repository

```text
presentation (Compose + ViewModel)
              ↓
domain (modelos, interfaces y casos de uso)
              ↑
data (Retrofit, DataStore, memoria)
```

- La pantalla dibuja `StateFlow` y envía eventos.
- El `ViewModel` mantiene el estado y coordina operaciones.
- `domain/repository` define lo que la aplicación necesita.
- `data/remote` implementa esas interfaces.
- Hilt conecta interfaz e implementación en `RemoteRepositoryModule.kt`.

### 3.3 Web: aplicación React por componentes

El panel es una SPA. Usa componentes React, estado local, funciones de API y CSS compartido. No implementa DDD completo en el navegador; las reglas comerciales definitivas viven en la API. El navegador guía y valida temprano, pero el servidor vuelve a validar.

## 4. Cómo leer el repositorio

```text
Tecnocable/
├── backend/
│   ├── cmd/api/                 arranque y conexión de dependencias
│   ├── cmd/media-analyzer/      proceso de análisis multimedia
│   ├── internal/                módulos de negocio y plataforma
│   ├── migrations/              evolución ordenada de PostgreSQL
│   └── api/openapi.yaml         contrato HTTP documentado
├── admin/
│   ├── src/                     React, API, componentes y estilos
│   ├── e2e/                     pruebas reales de navegador
│   └── Dockerfile               compilación y Nginx del panel
├── app/
│   └── src/main/java/...        app Android TV
├── deploy/
│   ├── compose.yaml             entorno local
│   ├── compose.production.yaml  restricciones de producción
│   └── nginx/                   proxy inverso
└── docs/                        operación, planes y verificaciones
```

Para aprender un flujo, no empieces leyendo archivos enormes. Sigue este orden:

1. Busca la ruta en `backend/cmd/api/main.go`.
2. Abre el método del handler.
3. Identifica el método de `application` que llama.
4. Lee el dominio y sus validaciones.
5. Recién entonces abre el adapter PostgreSQL/Redis.
6. Sigue la llamada inversa desde el ViewModel Android o el componente web.

## 5. Backend en Go

### 5.1 Módulos o contextos

| Módulo | Función |
|---|---|
| `auth` | login, refresh token, activación por código/QR |
| `profile` | perfiles, PIN de entrada, PIN adulto, plantillas y grants |
| `catalog` | canales, películas, series, episodios, Top 10 |
| `playback` | autorización, URL reproducible, lease, heartbeat y progreso |
| `advertising` | campañas, archivos, selección y entrega comercial |
| `audience` | navegación, tiempo visto, sesiones vivas y agregados |
| `admin` | catálogo editable, metadata, miniaturas, intros y procesamiento |
| `trailer` | telemetría y sesiones de tráiler |
| `platform` | configuración, salud, PostgreSQL, Redis, S3 y VOD privado |

### 5.2 `main.go` es la raíz de composición

[`backend/cmd/api/main.go`](../backend/cmd/api/main.go) debe leerse como un plano de conexiones:

1. Lee variables con `config.Load()`.
2. Ejecuta migraciones.
3. abre PostgreSQL, Redis y MinIO.
4. construye repositories/adapters.
5. inyecta esos adapters en servicios de aplicación.
6. construye handlers HTTP.
7. registra rutas y middleware.
8. inicia workers en goroutines.
9. arranca el servidor y realiza apagado ordenado.

No coloques reglas comerciales nuevas aquí. Este archivo solo debe conectar piezas.

### 5.3 Ejemplo de dependencia invertida

`playback/application/service.go` declara interfaces como `CustomerProvider`, `ContentRepository`, `URLResolver` y `LeaseManager`. El caso de uso conoce esas capacidades, pero no sabe que unas usan PostgreSQL y otras Redis. `main.go` entrega las implementaciones concretas.

Eso permite probar `Service.Create()` con objetos falsos, sin Docker ni red.

### 5.4 Workers

La API arranca tareas periódicas para:

- reconciliar oportunidades publicitarias;
- guardar snapshots de audiencia y podar tráilers;
- preparar VOD cuando está habilitado;
- generar fotogramas y previews;
- actualizar miniaturas;
- detectar intros y créditos.

Son goroutines dentro del proceso API. `media-analyzer` también puede correr como contenedor separado. No hay un broker de mensajes como Kafka o RabbitMQ; los trabajos se coordinan principalmente mediante filas PostgreSQL, estados y leases.

## 6. Comunicación: REST, SSE y ausencia de WebSocket

### 6.1 REST

La mayoría de operaciones usa JSON sobre HTTP:

- `POST /v1/playbacks` crea una autorización de reproducción.
- `PUT /v1/playbacks/{id}/heartbeat` renueva su lease.
- `DELETE /v1/playbacks/{id}` libera una pantalla.
- `POST /v1/audience/events` registra estado de consumo.
- `POST /v1/ads/opportunities` solicita un anuncio.
- rutas `/v1/admin/...` administran contenido y ventas.

### 6.2 SSE

Se usa **Server-Sent Events**, una conexión HTTP larga en la que el servidor envía eventos al cliente:

| Flujo | Ruta | Consumidor |
|---|---|---|
| Cambios del catálogo | `/v1/catalog/events` | Android TV |
| Progreso de detección de intros | rutas `.../intro-detection/events` | panel web |
| Progreso de análisis de marcadores | rutas `.../marker-analysis/events` | panel web |

El catálogo envía solo una invalidación `catalog: changed`; la TV vuelve a pedir datos autorizados. Esto evita transmitir catálogo sensible por el stream. Hay keep-alive cada 20 segundos y reconexión exponencial en Android.

### 6.3 No hay WebSocket

No se encontró implementación `ws://`, `wss://` ni upgrade WebSocket. SSE es suficiente porque estos flujos son servidor → cliente. Las acciones cliente → servidor siguen usando REST. Si en el futuro se necesita chat o control bidireccional de baja latencia, recién allí tendría sentido evaluar WebSocket.

## 7. Base de datos y almacenamiento

### PostgreSQL

Guarda información duradera: perfiles, catálogo, fuentes cifradas, progreso, audiencia agregada, campañas, pedidos, inventario, auditoría y trabajos multimedia. Las migraciones numeradas de `000001` a `000049` se ejecutan en orden al iniciar la API.

Nunca edites una migración ya aplicada. Para cambiar el esquema crea `000050_nombre.sql`, con sección `Up` y `Down` siguiendo el formato existente.

### Redis

Guarda datos rápidos y con expiración:

- transmisiones activas por cliente;
- vínculo playback ↔ perfil;
- política parental ligada al playback;
- autorización temporal de VOD;
- grants de perfil/parental;
- códigos de activación y límites de intentos.

Redis no es el historial comercial. Si se reinicia, los leases temporales vencen y los datos duraderos permanecen en PostgreSQL.

### MinIO

Guarda objetos. La API conserva el MIME real y sirve `/assets/{key}`. Los banners GIF se almacenan sin convertirlos para preservar la animación.

## 8. Autenticación, sesiones y perfiles

El acceso usa token corto y refresh token rotatorio:

1. login valida al cliente;
2. la API devuelve access token, refresh token y `session_id`;
3. Android guarda tokens mediante su `TokenStore` protegido;
4. OkHttp usa `SessionAuthenticator` para renovar tras un 401;
5. cada refresh rota el token y conserva la identidad de sesión del dispositivo.

El perfil seleccionado es una segunda frontera. Las peticiones incluyen `X-Profile-ID` y, cuando corresponde, pruebas temporales de entrada o autorización adulta. La API verifica que el perfil pertenezca al cliente autenticado.

El flujo de QR no usa WebSocket. La TV crea una autorización y consulta periódicamente `POST /v1/auth/device/token`; el celular abre `/activate` y aprueba el código.

## 9. Reproductor y autorización de video

### Flujo completo

```mermaid
sequenceDiagram
    participant UI as PlayerScreen
    participant VM as PlayerViewModel
    participant API as Playback API
    participant R as Redis
    participant M as Media3
    UI->>VM: abrir contenido
    VM->>API: POST /v1/playbacks
    API->>API: validar cuenta, perfil, madurez, PIN y fuente
    API->>R: Acquire lease
    API-->>VM: URL, protocolo, playbackId, heartbeat
    VM-->>UI: Ready
    UI->>M: MediaItem + prepare + play
    loop cada intervalo
      UI->>API: heartbeat
      API->>R: renovar lease
    end
    UI->>API: progreso y audiencia
    UI->>API: DELETE playback al salir
```

### Responsabilidades

- [`PlayerViewModel.kt`](../app/src/main/java/com/tecnocable/go/presentation/screens/player/PlayerViewModel.kt) carga contenido, solicita autorización, trata PIN/errores, guarda progreso y libera la sesión.
- [`PlayerScreen.kt`](../app/src/main/java/com/tecnocable/go/presentation/screens/player/PlayerScreen.kt) controla ciclo de vida, mando, overlays y Media3.
- [`TvPlayerConfig.kt`](../app/src/main/java/com/tecnocable/go/presentation/screens/player/TvPlayerConfig.kt) configura ExoPlayer, buffers, audio, idioma, reintentos y HLS.
- [`PlayerControlState.kt`](../app/src/main/java/com/tecnocable/go/presentation/screens/player/PlayerControlState.kt) convierte teclas en decisiones puras, fáciles de probar.
- `PlaybackInfo.toMediaItem()` arma URL, MIME y subtítulos.

Media3 reproduce HLS, DASH y MP4. El protocolo enviado por la API decide el MIME cuando la URL no tiene extensión. HLS usa buffers más cortos; VOD usa buffers mayores. Los errores transitorios de vivo pueden volver al borde en vivo. Un 401/403/404/410 no se reintenta ciegamente.

Al adelantar, la UI entra en modo `SCRUBBING`, pausa temporalmente, calcula el objetivo y confirma con OK o tras dos segundos. El spinner de buffering aparece como estado separado; el texto se retrasa 700 ms después de haber renderizado el primer fotograma.

La URL de reproducción no se lee directamente de la tabla. `playback/adapters/source/resolver.go` descifra y resuelve la fuente, aplica reglas de URL y puede sustituir el origen local por `LOCAL_MEDIA_PUBLIC_BASE_URL`.

## 10. Límite de pantallas simultáneas

El “contador de pantallas” realmente cuenta **leases de reproducción activos**, no televisores registrados.

1. El plan contiene `MaxConcurrentStreams`.
2. Al crear playback, `LeaseManager.Acquire` ejecuta un script Lua atómico en Redis.
3. El script elimina entradas vencidas del conjunto ordenado `playback:leases:{customerRef}`.
4. Cuenta las restantes con `ZCARD`.
5. Si ya alcanzó el límite, devuelve `CONCURRENT_STREAM_LIMIT`.
6. Si hay espacio, agrega `playbackId` con su fecha de vencimiento.
7. La TV manda heartbeat normalmente cada 30 s y el lease vive 90 s.
8. Al salir, `DELETE` elimina el lease. Si la TV se apaga o pierde red, vence solo.

La operación es atómica: dos televisores que pulsan reproducir al mismo tiempo no pueden ocupar el último cupo ambos.

Para cambiar esta lógica:

- regla del plan: `backend/internal/auth/domain/customer.go`;
- caso de uso: `backend/internal/playback/application/service.go`;
- atomicidad/TTL: `backend/internal/playback/adapters/redis/leases.go`;
- intervalos: `PLAYBACK_HEARTBEAT_INTERVAL` y `PLAYBACK_LEASE_TTL`;
- mensaje TV: `RemotePlaybackRepository.kt` y `strings.xml`.

No confundas `PreviewSlotManager` con este límite. Ese objeto limita previews silenciosos simultáneos dentro de una sola app para ahorrar decodificadores; no representa el plan contratado.

## 11. Audiencia, consumo y progreso

Son tres conceptos distintos:

| Concepto | Qué mide | Dónde |
|---|---|---|
| Lease | derecho temporal a ocupar una pantalla | Redis |
| Audiencia | tiempo real en primer plano y estado del player | PostgreSQL, módulo `audience` |
| Progreso | posición para “continuar viendo” | `playback_progress` |

Android envía estados como `PLAYING`, `PAUSED`, `BUFFERING`, `BROWSING` y `STOPPED`, con secuencia y reloj monotónico. El servidor rechaza duplicados y retrocesos de reloj. Solo acredita intervalos válidos en primer plano.

`audience_profile_clock` actúa como bloqueo por perfil. Si el mismo perfil reproduce en dos dispositivos, el servidor une intervalos y evita contar dos veces el mismo segundo. Luego atribuye el intervalo a contenido, hora y sección. Una presencia deja de estar “en vivo” tras 90 segundos sin señal válida.

Por eso “Inicio · 194 minutos · 3 perfiles · 31 visitas” significa: suma de permanencia acreditada en Inicio, tres perfiles distintos y 31 entradas registradas a esa sección. No significa 194 minutos por cada perfil.

## 12. Publicidad

Hay dos niveles:

1. **Campaña/material:** imagen, ubicación, destino, clasificación, calendario y duración.
2. **Pedido comercial:** anunciante, modalidad, meta, precio, reservas, estado y resultados.

La entrega durante reproducción sigue esta secuencia:

```text
tiempo válido acumulado → solicitar oportunidad → precargar imagen
→ autorizar → mostrar → señal visible → 2 s continuos con ≥50 % visible
→ confirmar de forma durable → finalizar
```

La app no confirma una vista solo por descargar la imagen. Al pausar, abrir controles o salir, se detiene la elegibilidad. Confirmaciones pendientes se guardan localmente y se reintentan para soportar cortes de red.

El inventario por hora usa transacciones PostgreSQL, bloqueo asesor y claves idempotentes. Editar el horario reemplaza las reservas de acuerdo con la operación de reprogramación; historial y auditoría permanecen. El reconciliador resuelve oportunidades abandonadas o inciertas.

Archivos principales:

- dominio de campañas: `backend/internal/advertising/domain/`;
- venta, inventario y entrega: `backend/internal/advertising/delivery/`;
- UI TV: `app/.../presentation/advertising/`;
- cola durable TV: `RemotePlaybackSignalsRepository.kt`;
- guía operativa: [`publicidad-y-audiencia-operacion.md`](publicidad-y-audiencia-operacion.md).

## 13. Panel web

El panel se compila a archivos estáticos. Nginx lo sirve en `/admin/`; sus llamadas relativas `/v1/...` llegan a la API por el proxy.

Puntos principales:

- `admin/src/main.tsx`: shell, navegación, formularios históricos y llamadas principales;
- `admin/src/components/`: módulos reutilizables de anuncios, audiencia, diálogo y preview;
- `admin/src/operationsApi.ts`: envoltura de operaciones y estados visibles;
- `admin/src/feedback/ActionFeedback.tsx`: progreso, éxito, advertencia y error;
- `admin/src/styles.css`: tokens visuales y comportamiento responsivo;
- `admin/e2e/`: pruebas de navegador contra una instalación aislada.

El estado del navegador no es autoridad comercial. La API valida versiones, capacidad, horarios e idempotencia. Esto evita que dos administradores sobrescriban cambios silenciosamente.

## 14. Aplicación Android TV

### Sabores actuales

| Variante | URL por defecto | Uso |
|---|---|---|
| `staging` | `http://10.0.2.2:8088/` | emulador |
| `lan` | propiedad `TECNOCABLE_GO_LAN_API_BASE_URL` | TV física en red local |
| `prod` | propiedad `TECNOCABLE_GO_API_BASE_URL`; si falta usa `https://go.invalid/` | distribución firmada |

Aunque quedan fuentes bajo `src/mock`, el `build.gradle.kts` actual no declara un flavor `mock`. La sección de mock del README está desactualizada y no debe usarse como referencia de compilación actual.

### Navegación y foco

`TecnocableNavHost.kt` define Splash → Login → Perfiles → Home y destinos de búsqueda, detalle, serie, tráiler, cuenta y reproductor. Compose mantiene el estado; cada pantalla debe diseñarse para D-pad, foco visible, OK y Back.

### Inyección y red

`RemoteRepositoryModule.kt` enlaza cada interfaz de dominio con su implementación remota, crea Retrofit/OkHttp, añade tokens y prueba de entrada de perfil, y renueva sesiones automáticamente.

### Imágenes y GIF

Coil carga portadas y banners. `TecnocableGoApp.kt` registra `AnimatedImageDecoder` desde API 28 y `GifDecoder` en versiones anteriores. La animación se detiene cuando el banner se oculta o sale de composición.

## 15. Docker y red

`deploy/compose.yaml` levanta:

```text
nginx :8088
├── /admin y /activate → admin
└── /v1 y /assets      → api :8080

api → postgres + redis + minio
media-analyzer → postgres + archivos
local-media :8081 → carpeta local de videos, solo lectura
```

Los volúmenes conservan PostgreSQL, Redis y MinIO. `docker compose down --volumes` eliminaría esos datos y no debe usarse como reinicio normal.

`compose.production.yaml` exige secretos, HTTPS, proveedor PHP y URLs públicas. No convierte automáticamente el entorno local en producción.

## 16. Cambiar entre emulador y TV real

### Emulador

`10.0.2.2` significa “computadora anfitriona” solo dentro del emulador:

```env
LOCAL_MEDIA_PUBLIC_BASE_URL=http://10.0.2.2:8081
```

```bash
./gradlew :app:assembleStagingDebug
adb install -r app/build/outputs/apk/staging/debug/app-staging-debug.apk
```

### TV física en la misma red

1. Obtén la IP de la laptop con `hostname -I` o `ip route get IP_DE_LA_TV`.
2. En `deploy/.env` cambia:

```env
LOCAL_MEDIA_PUBLIC_BASE_URL=http://IP_LAPTOP:8081
DEVICE_AUTH_VERIFICATION_URL=http://IP_LAPTOP:8088/activate
```

3. Reinicia el API para que lea esas variables:

```bash
cd deploy
docker compose --env-file .env up -d --force-recreate api
```

4. Compila con la URL del API y barra final:

```bash
./gradlew :app:assembleLanDebug \
  -PTECNOCABLE_GO_LAN_API_BASE_URL=http://IP_LAPTOP:8088/
```

5. Habilita depuración inalámbrica y conecta:

```bash
adb connect IP_TV:5555
adb -s IP_TV:5555 install -r app/build/outputs/apk/lan/debug/app-lan-debug.apk
adb -s IP_TV:5555 shell am start -W -n com.tecnocable.go/.MainActivity
```

6. Comprueba desde la TV `http://IP_LAPTOP:8088/health/ready` y que el puerto 8081 sea alcanzable.

La explicación ampliada está en [`guia-cambiar-entre-emulador-y-tv.md`](verification/guia-cambiar-entre-emulador-y-tv.md).

## 17. Qué archivo cambiar según la tarea

| Quiero cambiar… | Empieza aquí | Revisa también |
|---|---|---|
| una regla de negocio | módulo `domain/` | pruebas de dominio y `application/` |
| un flujo/caso de uso | módulo `application/` | puertos y handler |
| una ruta o JSON | `adapters/http/` y `main.go` | `openapi.yaml` y clientes |
| una consulta SQL | `adapters/postgres/` | migración y test SQL |
| una tabla/columna | nueva migración | adapter y contrato |
| límite simultáneo | `playback/application` | Redis leases y plan |
| URL de video local | `deploy/.env` | `source/resolver.go` |
| controles/player | `PlayerScreen.kt` | `PlayerControlState.kt`, `TvPlayerConfig.kt` |
| pantalla TV | `presentation/screens/...` | ViewModel, strings y foco |
| datos TV | `domain/repository` | `data/remote` y Hilt |
| navegación TV | `TecnocableNavHost.kt` | `AppRoute.kt` |
| color/espaciado TV | `presentation/theme/` | contraste y 720p/1080p/4K |
| panel web | componente en `admin/src/components` | API, feedback y CSS |
| campaña | `advertising/domain` | adapter, delivery y TV |
| venta/reserva | `advertising/delivery` | wizard, calendario, auditoría |
| audiencia | `audience/` | señales Android y panel |
| tiempo real | SSE backend correspondiente | consumidor web/Android y Nginx |
| variables | `platform/config/config.go` | compose local/production |

## 18. Orden recomendado para construir o ampliar una función

Tu intuición es correcta con una precisión: primero no se escribe “todo el backend”; primero se entiende la regla del negocio.

1. **Escribe el comportamiento en lenguaje humano.** Ejemplo: “un cliente con plan de dos pantallas no puede tener tres leases vivos”.
2. **Modela el dominio.** Crea tipos, estados e invariantes sin HTTP ni SQL.
3. **Define puertos.** Interfaces mínimas para datos, reloj, archivos o servicios externos.
4. **Implementa el caso de uso.** Coordina dominio y puertos en `application`.
5. **Prueba dominio y aplicación.** Son las pruebas más rápidas.
6. **Diseña persistencia.** Crea migración y adapter PostgreSQL/Redis.
7. **Expón HTTP.** DTO, handler, errores, middleware y OpenAPI.
8. **Conecta en `main.go`.** Solo inyección y rutas.
9. **Implementa el cliente.** Modelo/Repository → ViewModel → pantalla.
10. **Prueba el recorrido integrado.** API real, navegador o emulador.
11. **Prueba hardware y operación.** Red, mando, resolución, suspensión y recuperación.

Si empiezas por la pantalla, la regla suele duplicarse en React, Kotlin y Go. Si empiezas por el dominio, ambos clientes reciben una autoridad coherente.

## 19. Pruebas y diagnóstico

### Backend

```bash
cd backend
go test ./...
```

### Panel

```bash
cd admin
npm test
npx tsc --noEmit
npm run build
npm run test:e2e
```

### Android

```bash
./gradlew :app:testStagingDebugUnitTest --offline
./gradlew :app:assembleStagingDebug --offline
./gradlew :app:assembleStagingDebugAndroidTest --offline
adb shell am instrument -w com.tecnocable.go.test/androidx.test.runner.AndroidJUnitRunner
```

### Diagnóstico por capas

1. ¿Nginx responde `/health/live`?
2. ¿`/health/ready` confirma PostgreSQL, Redis y MinIO?
3. ¿la petición devuelve código/error estructurado?
4. ¿la URL de video es alcanzable desde ese dispositivo?
5. ¿Media3 reporta red, formato o decoder?
6. ¿el heartbeat sigue renovando el lease?
7. ¿el evento de audiencia es aceptado?

No corrijas UI cuando la API entrega una URL inaccesible; no corrijas Redis cuando Media3 rechaza un códec. Ubicar la capa evita parches aleatorios.

## 20. Límites actuales antes de producción

1. `CUSTOMER_PROVIDER=php` termina el arranque porque el adapter PHP todavía está marcado como no implementado en `main.go`. El compose de producción lo exige. Este es un bloqueo real de producción.
2. `prodRelease` genera un APK sin firma porque no hay `signingConfig` de distribución en `app/build.gradle.kts`.
3. Si no se pasa `TECNOCABLE_GO_API_BASE_URL`, producción usa deliberadamente `https://go.invalid/`.
4. `versionCode=1` y `versionName=1.0` deben gestionarse para actualizaciones reales.
5. HTTP privado se permite solo en desarrollo. Producción exige HTTPS y fuentes públicas compatibles.
6. SSE de catálogo vive en memoria del proceso. Con varias réplicas de API, una mutación en una réplica no avisará automáticamente a clientes conectados a otra; haría falta PostgreSQL LISTEN/NOTIFY, Redis Pub/Sub u otro bus.
7. Los workers comparten proceso y base. Antes de escalar horizontalmente hay que revisar leases y exclusión de cada worker.
8. Falta documentar una clave de firma, canal de distribución y estrategia de actualización de TVs.

## 21. Ruta de estudio

### Semana 1: fundamentos

- Go: structs, interfaces, errores, `context`, goroutines y `net/http`.
- Kotlin: data classes, sealed interfaces, coroutines y `StateFlow`.
- HTTP: métodos, códigos, headers, JSON, token bearer y SSE.
- SQL: claves, índices, transacciones, `FOR UPDATE` y migraciones.

### Semana 2: backend

- Sigue login desde ruta hasta PostgreSQL/token.
- Sigue `POST /v1/playbacks` completo.
- Dibuja los puertos del servicio de reproducción.
- Cambia una validación pequeña con prueba primero.

### Semana 3: Android TV

- Sigue una pantalla: Composable → ViewModel → Repository → Retrofit.
- Estudia ciclo de vida y liberación de ExoPlayer.
- Practica foco D-pad y Back.
- Ejecuta emulador y observa las solicitudes.

### Semana 4: operación

- Levanta Docker desde cero en un entorno desechable.
- Crea contenido, autoriza una reproducción y observa PostgreSQL/Redis.
- Cambia emulador ↔ TV física.
- Simula pérdida de red y confirma expiración del lease.

### Ejercicio final recomendado

Añade una preferencia pequeña, por ejemplo “ocultar automáticamente subtítulos forzados”, siguiendo el orden completo: regla → interfaz → adapter → API si corresponde → ViewModel → UI → pruebas. Si puedes explicar cada dependencia y por qué apunta hacia dentro, ya estás manteniendo la arquitectura en lugar de solo modificar archivos.

---

## Glosario breve

- **Entidad:** objeto con identidad estable, por ejemplo campaña o perfil.
- **Value Object:** valor definido por sus datos, por ejemplo nivel de madurez.
- **Caso de uso:** operación completa del negocio.
- **Puerto:** interfaz que expresa una capacidad necesaria.
- **Adapter:** implementación concreta de un puerto.
- **Repository:** interfaz de acceso a agregados/datos del dominio.
- **Lease:** permiso temporal renovable.
- **Heartbeat:** señal periódica que renueva presencia o lease.
- **SSE:** canal HTTP unidireccional servidor → cliente.
- **Idempotencia:** repetir la misma solicitud no duplica el efecto.
- **Composition root:** lugar donde se crean y conectan dependencias.
- **Flavor:** variante Android con configuración de entorno diferente.

Esta guía describe la arquitectura vigente, no una arquitectura ideal imaginada. Cuando el código y el documento difieran, el código y sus pruebas son la evidencia operativa; actualiza esta guía junto con cualquier cambio estructural.
