# Tecnocable GO — Orden correcto de creación de toda la arquitectura

## Propósito y alcance

Este documento no describe el orden histórico de los commits. Describe el orden **correcto de dependencia** para construir Tecnocable GO desde cero: qué debe existir antes de poder crear la siguiente pieza y por qué.

Incluye todo el código propio que participa en la ejecución o construcción del producto:

- backend Go: dominio, aplicación, adaptadores, plataforma, comandos y migraciones;
- Admin Web: React, TypeScript, utilidades y componentes propios;
- cliente Android TV: dominio, datos locales/remotos, inyección, UI, reproductor, flavor mock y flavor remoto;
- infraestructura: Docker, Nginx, PostgreSQL, Redis, MinIO y servidor de medios.

No incluye `admin/node_modules`, `admin/dist`, `app/build`, clases Hilt/Retrofit generadas ni dependencias de terceros: existen en disco, pero no son clases diseñadas por Tecnocable. Los tests tampoco aparecen como piezas de runtime; deben crearse al lado de cada etapa y actualmente hay 56 archivos de test backend, 52 Android y 2 Admin.

## Dos órdenes diferentes

Hay que distinguir siempre estas dos cosas:

```text
Orden de creación de código:
dominio → contratos → migraciones → reglas → adaptadores → API → clientes.

Orden de arranque en una computadora:
infraestructura → API/migraciones → workers → Nginx → Admin/TV.
```

El cliente Android puede tener un prototipo mock antes del backend para validar diseño y D-pad. Pero el cliente remoto, Admin y la reproducción real deben construirse después de estabilizar el contrato HTTP.

## Mapa de dependencias final

```text
                         PostgreSQL ← migraciones
                              ↑
Admin React → /v1/admin → API Go → aplicación Go → repositorios
                              ↑              ↘
Android TV → /v1       autenticación          Redis
       │                      │                 │
       └─ Media3 ← URL autorizada ← playback ───┘
                              │
                    MinIO ← arte, VTT, sprites
                              ↑
local-media / CDN ← videos ← media-analyzer
```

Admin y Android TV son clientes hermanos. Admin nunca llama a Android, Android nunca llama a Admin, y ninguno abre PostgreSQL, Redis o MinIO directamente.

---

# A. Crear primero el núcleo del backend

## Etapa 0 — Repositorio, herramientas y contrato HTTP

Antes de crear una clase de interfaz se crea el contrato de producto y de red.

Archivos base:

- `PRODUCT.md`: qué problema resuelve el producto.
- `backend/api/openapi.yaml`: contrato HTTP que deben respetar Admin y TV.
- `backend/go.mod`: módulo Go `tecnocable-go/backend`.
- `deploy/compose.yaml`: servicios requeridos para desarrollo reproducible.

Tecnologías elegidas y motivo:

| Tecnología | Motivo |
|---|---|
| Go + `net/http` | API compilada, simple, concurrente y apta para workers. |
| PostgreSQL | Datos relacionales: serie → temporada → episodio, permisos, progreso y auditoría. |
| Redis | Estado temporal: QR, rate limit y cupos de reproducción. |
| MinIO/S3 | Objetos binarios: sprites, VTT, miniaturas y arte capturado. |
| Docker Compose | Todos los servicios se levantan con las mismas versiones. |

Comandos iniciales que se habrían usado para el módulo Go:

```bash
mkdir -p backend
cd backend
go mod init tecnocable-go/backend
go get github.com/jackc/pgx/v5 github.com/redis/go-redis/v9
go get github.com/minio/minio-go/v7 github.com/pressly/goose/v3
go mod tidy
```

No existe un comando que “cree las clases Go”; se crean como archivos fuente. `go get` instala bibliotecas y `go mod` registra dependencias.

## Etapa 1 — Vocabulario y reglas puras del backend (`internal/*/domain`)

Estas clases/tipos deben existir antes que SQL, HTTP o Docker. No saben nada de PostgreSQL, JSON, ffmpeg o React.

### Autenticación

Archivo `backend/internal/auth/domain/customer.go`:

```text
CustomerStatus, PlanSnapshot, CustomerSnapshot, ProfileType, Profile
```

Definen qué es un abonado activo, su plan y sus perfiles.

### Catálogo

| Archivo | Tipos que define |
|---|---|
| `catalog/domain/channel.go` | `Category`, `Channel` |
| `catalog/domain/movie.go` | `Movie`, `VideoPresentation` |
| `catalog/domain/series.go` | `Series`, `Season`, `SeriesDetail`, `Episode` |

Estas entidades son las que ve el abonado, no las formas de las tablas SQL.

### Reproducción

| Archivo | Tipos que define |
|---|---|
| `playback/domain/playback.go` | `ContentType`, `ProfileType`, `Profile`, `Content`, `VideoPresentation`, `PreviewThumbnails`, `SubtitleTrack`, `ResolvedURL`, `Info`, `Progress` |
| `playback/domain/progress.go` | contratos `ProgressRepository`, `ProgressService` |

`Info` es el resultado que necesita la TV para abrir Media3: URL autorizada, expiración, subtítulos, arte y marcadores seguros.

### Administración y análisis de video

| Archivo | Tipos principales |
|---|---|
| `admin/domain/admin.go` | `Role`, `Permission`, `Admin` |
| `admin/domain/content.go` | entidades administrativas de contenido |
| `admin/domain/certification.go` | `MarkerContentType`, `VerificationOutcome`, `MarkerCertificationStatus`, `MarkerCertificationEvidence`, `MarkerCertification` |
| `admin/domain/detection_decision.go` | `DetectionKind`, `DetectionDecision`, `SegmentEvidence` |
| `admin/domain/detection_v4.go` | `DetectionScope`, `DetectionCandidate`, `CandidateDecisionPolicy` |
| `admin/domain/intro_detection.go` | `EpisodeFingerprint`, `IntroDetectionOptions`, `IntroDetection`, `SeasonDetectionResult` |
| `admin/domain/segment_candidates.go` | candidatos temporales de intro/créditos |
| `admin/domain/segment_map.go` | `AnalysisProfile`, `AnalysisWindow` |

Estas clases aparecen antes de los detectores porque fijan el significado de “intro”, “créditos”, “candidato”, “certificado” y “bloqueado”.

## Etapa 2 — Contratos de aplicación y casos de uso

Una vez definido el vocabulario se crean reglas y puertos. Estos archivos pueden declarar interfaces de repositorio, pero todavía no contienen SQL ni rutas HTTP.

### Auth

| Archivo | Clases/tipos | Consume / produce |
|---|---|---|
| `auth/application/service.go` | `Service`, `LoginCommand`, `Session`, `IssuedTokens`, puertos `CustomerProvider`, `ProfileRepository`, `TokenService`, `RefreshTokenRepository` | credenciales → sesión y tokens |
| `auth/application/device_authorization.go` | `DeviceAuthorizationService`, `DeviceAuthorization`, `DeviceAuthorizationRecord`, `DeviceAuthorizationStore` | inicio/poll/aprobación QR |

### Catálogo, perfiles y reproducción

| Archivo | Clase principal | Razón de existir |
|---|---|---|
| `catalog/application/service.go` | `Service`, `ChannelRepository` | Lista canales y categorías autorizadas. |
| `catalog/application/movies.go` | `MovieService`, `MovieRepository` | Lista y detalle de películas. |
| `catalog/application/series.go` | `SeriesService`, `SeriesRepository` | Serie, episodios, siguiente episodio y similares. |
| `profile/application/service.go` | `Service`, `Repository` | Lista perfiles del cliente. |
| `playback/application/service.go` | `Service`, `CreateCommand`, puertos de cliente/perfil/contenido/URL/lease | Autoriza playback y limita concurrencia. |
| `playback/application/progress.go` | `ProgressService`, `ProgressRepository` | Guarda posición y finalización. |

### Administración

Todos estos archivos deben ir antes del handler Admin; el handler solo traduce HTTP a estas acciones.

| Archivo | Clases/tipos principales | Función |
|---|---|---|
| `admin/application/auth.go` | `AuthService`, `AdminStore`, `PasswordVerifier`, `AdminTokenIssuer` | Login de operadores. |
| `admin/application/service.go` | `Service`, `Actor`, `Movie`, `Channel`, `Series`, `Season`, `Episode`, `PlaybackSource`, comandos Create/Update y `Repository` | Gestión de catálogo y publicación. |
| `admin/application/management.go` | `ManagementService`, `ManagementStore`, `CreateAdminCommand`, `UpdateAdminCommand` | Operadores Admin y auditoría. |
| `admin/application/processing.go` | `ProcessingKind`, `ProcessingStatus`, `ProgressUpdate`, `ProcessingItem`, `ProcessingSummary` | Lenguaje común de progreso. |
| `admin/application/processing_events.go` | `ProcessingEventType`, `ProcessingEvent`, `ProcessingEventHub` | Eventos internos de proceso. |
| `admin/application/media_processing.go` | `MediaProcessingWorker`, `MediaProcessingJob`, `MediaProcessingQueueResult`, `MediaProcessor` | Encola/genera previews. |
| `admin/application/thumbnail_worker.go` | `ThumbnailWorker`, `ThumbnailCandidate`, opciones y resultados | Captura thumbnails en segundo plano. |
| `admin/application/intro_worker.go` | `IntroDetectionWorker`, `IntroDetectionJob`, `IntroDetectionProgress`, opciones y puertos de audio/visual | Detección comparativa por temporada. |
| `admin/application/media_feature_extractor.go` | `MediaFeatureExtractor`, `MediaFeatureSet`, ventanas audio/escena/visual/texto | Extrae señales reutilizables. |
| `admin/application/legacy_marker_detector.go` | `ExistingEvidenceDetector`, `LegacyMarkerEvidenceLookup` | Reutiliza evidencia anterior sin sobreescribirla. |
| `admin/application/marker_analysis.go` | `MarkerAnalysisProgress` | Estado de análisis V5. |
| `admin/application/marker_analysis_worker.go` | `MarkerAnalysisWorker`, `MarkerAnalysisJob`, `MarkerAnalysisResult`, repositorio/detector | Analiza un elemento. |
| `admin/application/marker_certification.go` | `MarkerCertificationAudit`, `MarkerCertificationReviewCommand`, `MarkerCertificationReview` | Audita, bloquea o corrige marcadores. |

## Etapa 3 — Diseñar y versionar la base de datos

Después del dominio y de las necesidades de aplicación se escriben las migraciones, en este orden:

| Migración | Añade |
|---|---|
| `000001_core.sql` | perfiles, catálogo inicial, fuentes, progreso, usuarios Admin y auditoría. |
| `000002_admin_catalog.sql` | soporte administrativo inicial. |
| `000003_source_validation.sql` | estado de validación de fuente. |
| `000004_metadata_provider.sql` | proveedor de metadata. |
| `000005_artwork_url.sql` | arte externo/capturado. |
| `000006_content_archive.sql` | archivado. |
| `000007_channel_thumbnail_schedule.sql` | calendario de thumbnails de canal. |
| `000008_playback_progress_completed.sql` | estado completado. |
| `000009_content_preview_thumbnails.sql` | VTT y sprites. |
| `000010_episode_intro_detection.sql` | intro por episodio. |
| `000011_media_processing_jobs.sql` | cola de procesos de media. |
| `000012_content_presentation_metadata.sql` | calidad/presentación. |
| `000013_content_subtitle_tracks.sql` | pistas de subtítulos. |
| `000014_intro_detection_progress.sql` | progreso visible en Admin. |
| `000015_backfill_intro_detection_progress.sql` | corrección de datos existentes. |
| `000016_correct_legacy_intro_result.sql` | reparación de resultado legado. |
| `000017_intro_credits_v3_evidence.sql` | evidencia de intro/créditos. |
| `000018_detection_v4_candidates.sql` | candidatos V4. |
| `000019_marker_certification_v5.sql` | certificación, revisión y bloqueo V5. |
| `000020_marker_analysis_jobs_v5.sql` | trabajos de análisis V5. |

La clase que las ejecuta es `postgres.Migrate` en `platform/postgres/migrate.go`. Se invoca antes de abrir HTTP.

Para crear una nueva migración:

```bash
cd backend
go run github.com/pressly/goose/v3/cmd/goose@v3.27.3 create add_subtitle_language sql
```

## Etapa 4 — Adaptadores: conectar la aplicación a tecnología real

Estos archivos implementan los puertos de la etapa 2. Es aquí, y no antes, donde aparece SQL, Redis, MinIO, JWT, ffmpeg o HTTP externo.

### Auth adapters

| Archivo | Clases/tipos | Conecta con |
|---|---|---|
| `auth/adapters/customer/simulated.go` | `SimulatedProvider` | Cliente simulado de desarrollo. |
| `auth/adapters/postgres/repository.go` | `Repository` | clientes/perfiles/tokens en PostgreSQL. |
| `auth/adapters/redis/device_authorization.go` | `DeviceAuthorizationStore` | códigos QR temporales. |
| `auth/adapters/redis/rate_limiter.go` | `RateLimiter` | defensa de abuso. |
| `auth/adapters/token/service.go` | `Service`, `AccessIdentity` | JWT y refresh token. |
| `auth/adapters/http/handler.go` | `Handler` | login HTTP. |
| `auth/adapters/http/device_handler.go` | `DeviceHandler` | QR HTTP. |
| `auth/adapters/http/middleware.go` | `AccessTokenVerifier` | protege rutas de clientes. |
| `auth/adapters/http/rate_limit.go` | `AttemptLimiter` | envuelve login/QR. |

### Catálogo adapters

| Archivo | Clases/tipos | Conecta con |
|---|---|---|
| `catalog/adapters/postgres/repository.go` | `Repository` | catálogo base. |
| `catalog/adapters/postgres/movie_repository.go` | consultas de películas | PostgreSQL. |
| `catalog/adapters/postgres/series_repository.go` | consultas de series/episodios | PostgreSQL. |
| `catalog/adapters/http/handler.go` | `Handler` | canales/categorías HTTP. |
| `catalog/adapters/http/movie_handler.go` | `MovieHandler` | películas HTTP. |
| `catalog/adapters/http/series_handler.go` | `SeriesHandler` | series HTTP. |
| `catalog/adapters/http/events.go` | `EventBroker`, `statusRecorder` | eventos SSE de catálogo. |
| `catalog/adapters/http/presentation.go` | DTO/presentación HTTP | convierte dominio a JSON. |

### Playback and profile adapters

| Archivo | Clases/tipos | Función |
|---|---|---|
| `playback/adapters/postgres/repository.go` | `Repository` | contenido visible y progreso. |
| `playback/adapters/redis/leases.go` | `LeaseManager` | límite de pantallas concurrentes. |
| `playback/adapters/source/cipher.go` | `Cipher` | cifra URLs en base de datos. |
| `playback/adapters/source/resolver.go` | `FixedURLResolver`, `URLPolicy` | resuelve URL autorizada. |
| `playback/adapters/source/demo_seed.go` | `DemoChannel` | datos demo controlados. |
| `playback/adapters/parental/deny.go` | `DenyAll` | política parental temporal. |
| `playback/adapters/http/handler.go` | `Handler` | crear/heartbeat/liberar playback. |
| `playback/adapters/http/progress_handler.go` | `ProgressHandler` | guardar/listar progreso. |
| `playback/adapters/http/utils.go` | utilidades HTTP | respuestas de playback. |
| `profile/adapters/postgres/repository.go` | `Repository` | perfiles propios. |
| `profile/adapters/http/handler.go` | `Handler` | endpoint de perfiles. |

### Admin adapters

| Archivo | Clases/tipos | Función |
|---|---|---|
| `admin/adapters/postgres/repository.go` | `Repository` | persistencia completa Admin y trabajos. |
| `admin/adapters/password/argon2id.go` | `Hasher`, `Verifier` | contraseñas Admin. |
| `admin/adapters/source/validator.go` | `Validator` | prueba URL, rango y accesibilidad. |
| `admin/adapters/thumbnail/capture.go` | `Capture` | ffmpeg + MinIO: portada. |
| `admin/adapters/thumbnail/preview.go` | capturador preview | sprites/VTT. |
| `admin/adapters/metadata/provider.go` | `UnavailableProvider`, `IMDbProvider`, `MockProvider` | metadata. |
| `admin/adapters/metadata/omdb_provider.go` | `OMDbProvider`, `FallbackProvider` | metadata secundaria. |
| `admin/adapters/intro/chromaprint.go` | `ChromaprintExtractor` | fingerprints de audio. |
| `admin/adapters/intro/features.go` | `FeatureExtractor` | audio/escenas/texto/visión. |
| `admin/adapters/intro/visual.go` | `FrameVerifier` | contraste de frames. |
| `admin/adapters/http/handler.go` | `Handler` | toda ruta `/v1/admin`. |
| `admin/adapters/http/middleware.go` | `AdminTokenVerifier` | autorización Admin. |

### Plataforma compartida

| Archivo | Clase/tipo | Función |
|---|---|---|
| `platform/config/config.go` | `Config`, `Load` | variables de entorno y reglas de producción. |
| `platform/postgres/migrate.go` | `Migrate` | ejecuta Goose. |
| `platform/httpapi/router.go` | `NewRouter`, `RouteRegistrar` | router global. |
| `platform/httpapi/health.go` | `HealthHandler`, `ReadinessChecker` | liveness/readiness. |
| `platform/httpapi/readiness.go` | `CompositeReadiness`, `DependencyProbe` | revisa dependencias. |
| `platform/httpapi/request_id.go` | middleware Request ID | trazabilidad. |
| `platform/redisstore/probe.go` | `Probe` | salud Redis. |
| `platform/s3store/probe.go` | `Probe` | salud MinIO. |
| `platform/s3store/handler.go` | `AssetHandler` | entrega `/assets/...`. |

## Etapa 5 — Composición y procesos ejecutables

Solo ahora se crean los dos programas Go.

| Archivo | Construye | Por qué es último |
|---|---|---|
| `cmd/api/main.go` | Config, migraciones, PostgreSQL, Redis, MinIO, repositorios, servicios, handlers, router, workers de thumbnails/procesamiento e HTTP `:8080` | Depende de todas las capas anteriores. |
| `cmd/media-analyzer/main.go` | `IntroDetectionWorker` y `MarkerAnalysisWorker` | Depende de base de datos, fuentes y analizadores. |

Compilar los binarios:

```bash
cd backend
go build -o tecnocable-go-api ./cmd/api
go build -o tecnocable-go-media-analyzer ./cmd/media-analyzer
go test ./...
```

---

# B. Empaquetar infraestructura y ejecutar backend

## Etapa 6 — Docker, Nginx y medios locales

Archivos de infraestructura, en orden de necesidad:

| Archivo | Responsabilidad |
|---|---|
| `backend/Dockerfile` | compila API/analyzer e instala `ffmpeg` y `chromaprint`. |
| `admin/Dockerfile` | compila React/Vite y lo sirve con Nginx. |
| `deploy/compose.yaml` | levanta todos los servicios de desarrollo. |
| `deploy/compose.production.yaml` | sobrescribe secretos, HTTPS y reglas de producción. |
| `deploy/nginx/nginx.conf` | gateway local: `/admin`, `/activate`, `/v1`, SSE. |
| `deploy/nginx/nginx.production.conf` | gateway productivo TLS. |
| `deploy/nginx/local-media.conf` | Nginx de solo lectura para MP4/HLS locales en `:8081`. |
| `admin/nginx.conf` | fallback SPA del Admin. |

El orden de arranque real es:

```text
postgres, redis, minio
→ minio-init crea bucket
→ local-media expone los videos
→ api aplica migraciones y sirve HTTP
→ media-analyzer toma trabajos
→ admin sirve archivos estáticos
→ nginx publica todo en :8088
```

Ejecutar todo:

```bash
cd /home/zattoxsan/Documentos/Tecnocable/deploy
docker compose --env-file .env up -d --build
docker compose --env-file .env ps
```

Comprobar backend:

```bash
curl -fsS http://localhost:8080/health/ready
docker compose --env-file .env logs -f api media-analyzer
```

---

# C. Crear el Admin Web después de estabilizar `/v1/admin`

## Etapa 7 — Base React/Vite y transporte HTTP

El Admin se crea después del backend porque su verdad es el API, no su estado local.

Comandos típicos de creación de esta parte:

```bash
npm create vite@latest admin -- --template react-ts
cd admin
npm install
npm install hls.js
npm install -D vitest
```

Archivos de base:

| Archivo | Función |
|---|---|
| `admin/package.json` | React, React DOM, Vite, TypeScript, HLS.js y Vitest. |
| `admin/vite.config.ts` | puerto 5174 y proxy `/v1` hacia API local. |
| `admin/src/main.tsx` | raíz React, sesión, páginas y solicitudes HTTP. |
| `admin/src/styles.css` | diseño global. |
| `admin/src/logo.css` | marca. |
| `admin/src/vite-env.d.ts` | tipos de Vite. |
| `admin/src/processing/types.ts` | tipos de estado de procesamiento. |

`main.tsx` contiene funciones React, no clases orientadas a objetos. Debieron crearse en este orden interno:

1. `request<T>` y `Session`: transporte autenticado a `/v1/admin`.
2. `App`, `Login`, `DeviceActivation`: shell, token local y activación de TV.
3. `Nav`, `Dashboard`, `Metric`, `Status`, `EmptyState`, `Field`: estructura reutilizable.
4. Tipos de red: `AdminMovie`, `AdminChannel`, `AdminSeries`, `AdminSeason`, `AdminEpisode`, `Category`, `ProcessingJob`, `IntroDetectionProgress`, `MarkerAnalysisProgress`, `MarkerCertificationAudit`, `SourceValidationResult`, `PreparationResult`, `FeaturedItem`, `AdminUser`.
5. Estados en vivo: `ProcessingStatus`, `IntroDetectionStatus`, `MarkerAnalysisStatus` y sus lectores SSE.
6. Recursos: `Movies`, `MovieForm`, `MovieEditDialog`, `Categories`, `CategoryEditDialog`, `Channels`, `ChannelEditDialog`, `SeriesAdmin`, `SeriesEditDialog`, `SeasonEditDialog`, `EpisodeEditDialog`, `Featured`, `Administrators`, `Placeholder`.

Componentes extra, creados después de tener el contrato de video y marcadores:

| Archivo | Componente/tipo | Depende de |
|---|---|---|
| `components/Dialogs.tsx` | `ConfirmDialog`, `PreviewDialog`, `PreviewSource`, `formatTime` | rutas Admin y fuentes válidas. |
| `components/SourceVideo.tsx` | reproductor de fuente Admin | HLS.js y URL validada. |
| `components/sourceVideoURL.ts` | normaliza URL de fuente | video local/emulador. |
| `components/MarkerTimelineEditorDialog.tsx` | editor visual y `DraggingHandle` | certificaciones y preview. |
| `components/markerTimeline.ts` | `formatMarkerClock` y matemática de timeline | segundos de marcador. |

Tipos y utilidades que no son pantallas, pero también forman parte del Admin:

```text
processing/types.ts:
ProcessingKind, ProcessingStatus, ProcessingStage, ProcessingItem,
ProcessingSummary, ProcessingEventType y ProcessingEvent.

components/SourceVideo.tsx:
PreviewSource, SourceVideoProps y SourceVideo.

components/sourceVideoURL.ts:
browserPreviewURL.

components/markerTimeline.ts:
EditableMarkerKind, MarkerDraft, MIN_RANGE_MILLIS, formatMarkerClock,
parseMarkerClock, clampMarkerDraft, pointerMillis y shouldStartMouseDrag.

components/Dialogs.tsx:
PreviewDialog y ConfirmDialog.
```

Los archivos `markerTimeline.test.ts` y `sourceVideoURL.test.ts` validan utilidades, no forman parte del runtime.

Ejecutar Admin en desarrollo:

```bash
cd admin
npm ci
npm run dev
```

Abrir `http://localhost:5174`. Para producción local Docker, abrir `http://localhost:8088/admin/`.

---

# D. Crear Android TV después del contrato HTTP

## Etapa 8 — Núcleo independiente de Android

Android puede definir sus modelos propios, pero no reutiliza structs Go ni DTOs HTTP directamente. Eso evita que un cambio de JSON rompa pantallas.

Tecnologías:

```text
Kotlin, Jetpack Compose TV, Hilt, Retrofit, OkHttp, Kotlin Serialization,
Media3, Coil y DataStore.
```

El esqueleto Android normalmente se genera desde Android Studio. Gradle compila; no es el creador confiable de un proyecto Android TV desde consola.

Archivos iniciales que debieron existir primero:

| Archivo | Clase | Función |
|---|---|---|
| `MainActivity.kt` | `MainActivity` | inicia Compose. |
| `TecnocableGoApp.kt` | `TecnocableGoApp` | inicia Hilt y Coil. |
| `core/result/AppError.kt` | `AppError` | errores independientes de Retrofit. |
| `core/result/AppResult.kt` | `AppResult` | éxito/fallo de operaciones. |

## Etapa 9 — Dominio Android, contratos y casos de uso

Estos archivos se crean antes de Retrofit y antes de las pantallas.

### Modelos

| Archivo | Clase/tipo |
|---|---|
| `Category.kt` | `Category` |
| `Channel.kt` | `Channel` |
| `ContentAdvisory.kt` | `ContentAdvisory` |
| `DeviceAuthorization.kt` | `DeviceAuthorization`, `DeviceAuthorizationStatus` |
| `Episode.kt` | `Episode` |
| `HomeItem.kt` | `HomeItem` |
| `HomeSection.kt` | `HomeSection` |
| `Movie.kt` | `Movie` |
| `NextEpisode.kt` | `NextEpisode` |
| `ParentalGrant.kt` | `ParentalGrant` |
| `Plan.kt` | `Plan` |
| `PlayableContent.kt` | `PlayableContent` |
| `PlaybackInfo.kt` | `PlaybackInfo`, `PreviewThumbnailCue`, `StreamType` |
| `PlaybackProgress.kt` | `PlaybackProgress`, `ContentType` |
| `PlayerMetadata.kt` | `PlayerMetadata` |
| `Profile.kt` | `Profile`, `ProfileType` |
| `Program.kt` | `Program` |
| `Season.kt` | `Season` |
| `Series.kt` | `Series` |
| `SeriesDetail.kt` | `SeasonEpisodes`, `SeriesDetail` |
| `Session.kt` | `Session` |
| `SubtitleTrack.kt` | `SubtitleTrack` |
| `User.kt` | `User` |
| `VideoPresentation.kt` | `VideoPresentation` |

### Contratos de repositorio

```text
AuthRepository, CatalogUpdatesRepository, ChannelRepository,
DeviceAuthorizationRepository, FavoritesRepository, MovieRepository,
ParentalRepository, PlaybackProgressRepository, PlaybackRepository,
PreviewThumbnailRepository, ProfileRepository y SeriesRepository.
```

Cada nombre corresponde a su archivo dentro de `domain/repository/`.

### Casos de uso

| Archivo | Clase |
|---|---|
| `LoginUseCase.kt` | `LoginUseCase` |
| `ObserveSessionUseCase.kt` | `ObserveSessionUseCase` |
| `RestoreSessionUseCase.kt` | `RestoreSessionUseCase` |
| `RequestPlaybackUseCase.kt` | `RequestPlaybackUseCase` |
| `ValidateParentalPinUseCase.kt` | `ValidateParentalPinUseCase` |

No todos los ViewModels usan un caso de uso: el proyecto actual deja que algunos, como `HomeViewModel`, consuman contratos de repositorio directamente. Es válido si se mantiene la regla de no conocer Retrofit ni SQL.

## Etapa 10 — Persistencia local, API y mapeo remoto

Ahora se implementan los contratos del dominio.

### Almacenamiento local y seguridad

| Archivo | Clase/tipo |
|---|---|
| `data/local/FavoritesStore.kt` | `FavoritesStore` |
| `data/local/PreferencesFavoritesStore.kt` | `PreferencesFavoritesStore` |
| `data/local/SessionStore.kt` | `SessionStore` |
| `data/local/PreferencesSessionStore.kt` | `PreferencesSessionStore` |
| `data/remote/auth/TokenStore.kt` | `TokenStore` |
| `data/remote/auth/AndroidKeystoreTokenStore.kt` | `AndroidKeystoreTokenStore` |

### Auth remoto

| Archivo | Clase/tipo |
|---|---|
| `AuthDtos.kt` | `LoginRequestDto`, `DeviceAuthorizationRequestDto`, `DeviceAuthorizationDto`, `DeviceTokenRequestDto`, `AuthSessionDto`, `CustomerDto`, `PlanDto`, `ProfileDto`, `ApiErrorEnvelope`, `ApiErrorDto` |
| `TecnocableGoAuthApi.kt` | interfaz Retrofit `TecnocableGoAuthApi` |
| `AuthRemoteDataSource.kt` | `AuthRemoteDataSource`, `AuthRemoteException` |
| `TecnocableGoAuthApi.kt` | `RetrofitAuthRemoteDataSource` |
| `RemoteAuthRepository.kt` | `RemoteAuthRepository` |
| `RemoteDeviceAuthorizationRepository.kt` | `RemoteDeviceAuthorizationRepository` |

### TV remoto

| Archivo | Clase/tipo |
|---|---|
| `TvDtos.kt` | `ContentReferenceDto`, `CreatePlaybackDto`, `PlaybackDto`, `SubtitleTrackDto`, `VideoPresentationDto`, `PreviewThumbnailsDto`, `CategoryDto`, `CategoryListDto`, `ChannelDto`, `ChannelListDto`, `MovieDto`, `MovieListDto`, `SeriesDto`, `SeriesListDto`, `SeasonDto`, `EpisodeDto`, `NextEpisodeDto`, `ProfileListDto`. |
| `TecnocableGoTvApi.kt` | interfaz Retrofit `TecnocableGoTvApi`, `RetrofitTvRemoteDataSource` |
| `TvRemoteDataSource.kt` | contrato de transporte remoto. |
| `RemoteChannelRepository.kt` | `RemoteChannelRepository` |
| `RemoteMovieRepository.kt` | `RemoteMovieRepository` |
| `RemoteSeriesRepository.kt` | `RemoteSeriesRepository` |
| `RemoteProfileRepository.kt` | `RemoteProfileRepository` |
| `RemotePlaybackRepository.kt` | `RemotePlaybackRepository` |
| `RemotePlaybackProgressRepository.kt` | `ProgressDto`, `SaveProgressDto`, `RemotePlaybackProgressRepository` |
| `RemotePreviewThumbnailRepository.kt` | `RemotePreviewThumbnailRepository` |
| `PreviewManifestLoader.kt` | `PreviewManifestLoader`, `HttpPreviewManifestLoader` |
| `RemoteCatalogUpdatesRepository.kt` | `RemoteCatalogUpdatesRepository` para SSE. |
| `LocalFavoritesRepository.kt` | `LocalFavoritesRepository` |
| `UnavailableParentalRepository.kt` | `UnavailableParentalRepository` |
| `RemoteApiException.kt` | `RemoteApiException` |

## Etapa 11 — Inyección de dependencias y flavors

| Archivo | Clase/módulo | Cuándo debe existir |
|---|---|---|
| `di/StorageModule.kt` | `StorageModule` | después de stores locales. |
| `di/UseCaseModule.kt` | `UseCaseModule` | después de contratos/casos de uso. |
| `src/remote/.../RemoteRepositoryModule.kt` | `RemoteRepositoryModule` | después de Retrofit y repositorios remotos. |
| `src/mock/.../MockRepositoryModule.kt` | `MockRepositoryModule` | solo para probar UI aislada. |
| `MockData.kt` | `MockData` | datos de desarrollo. |
| `MockAuthRepository`, `MockChannelRepository`, `MockFavoritesRepository`, `MockParentalRepository`, `MockPlaybackRepository`, `MockProfileRepository` | implementaciones mock | opcionales; nunca sustituyen la integración real. |

Los flavors definidos en `app/build.gradle.kts` son:

```text
mock     → no necesita backend.
staging  → emulador usa http://10.0.2.2:8088/.
lan      → TV física usa IP LAN indicada al compilar.
prod     → exige una URL HTTPS real; el valor por defecto go.invalid falla deliberadamente.
```

## Etapa 12 — Tema, navegación y pantallas TV

Primero se crean tokens visuales, luego navegación y por último pantallas.

| Grupo | Archivos y clases/funciones |
|---|---|
| Tema | `Color.kt` → `TecnocableColors`; `Dimensions.kt` → `TvDimensions`; `Spacing.kt` → `TecnocableSpacing`; `Theme.kt` → `TecnocableTheme`. |
| Navegación | `AppRoute.kt` → `AppRoute`; `TecnocableNavHost.kt` → `TecnocableNavHost`. |
| Splash | `SplashScreen.kt` → `SplashRoute`, `SplashScreen`; `SplashViewModel.kt` → `SplashDestination`, `SplashViewModel`. |
| Login | `LoginScreen.kt` → `LoginRoute`, `LoginScreen`; `LoginViewModel.kt` → `LoginUiState`, `DeviceLoginUiState`, `LoginViewModel`. |
| Perfiles | `ProfilesScreen.kt` → `ProfilesRoute`, `ProfilesScreen`, `ProfileAvatar`; `ProfilesViewModel.kt` → `ProfilesUiState`, `ProfilesViewModel`. |
| Cuenta | `AccountScreen.kt` → `AccountRoute`, `AccountScreen`; `AccountViewModel.kt` → `AccountServiceStatus`, `AccountDestination`, `AccountUiState`, `AccountViewModel`. |
| Inicio | `HomeScreen.kt` → `HomeRoute`, `HomeScreen`; `HomeViewModel.kt` → `HomeContentItem`, `HomeUiState`, `TopNavTab`, `HomeContentSection`, `HomeViewModel`; `ContentDetailScreen.kt` → detalle VOD. |
| Serie | `SeriesScreen.kt` → `SeriesRoute`, `SeriesScreen`; `SeriesViewModel.kt` → `SeriesUiState`, `SeriesViewModel`. |

### Componentes de Inicio

```text
CenteredHorizontalPager, ChannelArtGenerator, ChannelPosterCard,
ChannelRail, ContinueWatchingRail, FocusExpandedOverlay,
HeroPreviewPlayer, HeroSection, PosterPreviewPlayer,
PreviewPlaybackPolicy y TvTopNavigation.
```

Estos van después de `HomeViewModel`, porque renderizan su estado. No crean ni autorizan playback por sí mismos.

### Reproductor

El reproductor se construye después de `PlaybackInfo`, `RequestPlaybackUseCase` y `RemotePlaybackRepository`.

| Archivo | Clase/tipo o componente |
|---|---|
| `PlayerViewModel.kt` | `PlayerContent`, `PlayerUiMessage`, `PlayerUiState`, `PlayerViewModel` |
| `PlayerScreen.kt` | `PlayerRoute`, `PlayerScreen` y Media3 Compose |
| `PlayerControlState.kt` | `PlayerInteractionMode`, `PlayerInteractionState`, `PlayerKeyDecision`, `PlayerControlCapabilities`, `PlayerControlHeader`, `PlayerOverlayState`, `PlayerOverlayCommand`, `PlayerScrubState` |
| `PlayerChromeCapabilities.kt` | `PlayerContentKind`, `PlayerChromeCapabilities`, `PlayerSecondaryAction` |
| `PlaybackMarkerPolicy.kt` | política que deja pasar solo marcadores seguros |
| `PlayerPlaybackOptions.kt` | `PlayerOptionsSection`, `PlayerSpeedOption` |
| `PlayerTrackState.kt` | función `playerTrackLabel`, que transforma una pista Media3 en texto legible. |
| `PlayerMetadataOverlayState.kt` | metadata temporal de reproducción |
| `PlayerExitDetailsState.kt` | `EpisodeExitItem`, `PlayerExitDetailsState` |
| `TvPlayerConfig.kt` | `PlayerBufferProfile`, `PlayerAudioRole`, `PlayerAudioPolicy`, `PreviewSlotManager`, `PlayerRecoveryAction`, `TvPlayerConfig`, `TvLoadErrorPolicy`: buffering, audio, recuperación y límite de previews. |
| `components/EpisodeExitRail.kt` | rail de episodio/temporada al salir |
| `components/NextEpisodeCard.kt` | siguiente episodio |
| `components/PlayerControlsOverlay.kt` | pausa, seek, velocidad, audio y más |
| `components/PlayerExitDetails.kt` | detalle al presionar Back |
| `components/PlayerMetadataOverlay.kt` | título, clasificación y metadata superior |
| `components/PlayerOptionsSheet.kt` | velocidad, audio/subtítulos y otras opciones |
| `components/ScrubbingPreview.kt` | `SpriteTransform` y preview de scrub |
| `components/SimilarTitlesRail.kt` | similares |
| `components/TrackSelectionPanel.kt` | selección de pista/subtítulo |

Compilar Android contra backend local del emulador:

```bash
./gradlew :app:assembleStagingDebug
adb install -r app/build/outputs/apk/staging/debug/app-staging-debug.apk
```

Para TV física:

```bash
./gradlew :app:assembleLanDebug \
  -PTECNOCABLE_GO_LAN_API_BASE_URL=http://IP-DE-TU-PC:8088/
```

---

# E. Orden de pruebas correcto

Cada etapa debió traer sus pruebas en paralelo, no esperar al final:

```text
domain                 → tests unitarios puros
application            → tests con repositorios fake
adapter PostgreSQL     → integración de repositorio
handler HTTP           → tests de request/response
worker de media        → tests de cola, estados y evidencia
Admin                  → Vitest de funciones de tiempo/URL
Android ViewModel      → JUnit
Android D-pad/UI       → Compose instrumentado
integración completa   → Docker + emulador/TV física
```

Comandos actuales:

```bash
cd backend && go test ./...

cd admin && npm test && npm run build

./gradlew :app:testStagingDebugUnitTest :app:assembleStagingDebug
./gradlew :app:connectedStagingDebugAndroidTest
```

# F. Secuencia práctica si se reconstruyera Tecnocable desde cero

```text
1. Producto + OpenAPI.
2. Dominio Go y contrato de seguridad.
3. Migración core PostgreSQL.
4. Servicios Auth, Perfil, Catálogo, Playback.
5. Repositorios PostgreSQL/Redis/MinIO y tests.
6. Handlers HTTP + router + health.
7. Docker Compose; probar API con curl.
8. Admin mínimo: login, crear contenido, validar fuente, publicar.
9. Worker de thumbnails/previews.
10. Worker de intros/créditos y SSE Admin.
11. Cliente Android remoto: login, perfiles, catálogo.
12. Media3: playback, progreso, audio, subtítulos, marcadores.
13. Diseño cinematográfico, focus graph, optimización TV.
14. TV física, seguridad producción y proveedor PHP real.
```

La consecuencia principal es simple: el backend es dueño de los datos, permisos, fuentes, procesos y marcadores; Admin es dueño de operar esos datos; Android TV es dueño de presentarlos y reproducirlos con fluidez.

## Estado que no debe confundirse con arquitectura terminada

La configuración de producción exige `CUSTOMER_PROVIDER=php`, pero `cmd/api/main.go` todavía detiene el proceso porque el proveedor PHP real no está implementado. Por eso la arquitectura de desarrollo funciona con `SimulatedProvider`, pero antes de una salida real falta construir ese adaptador de clientes PHP y probarlo contra el sistema externo.
