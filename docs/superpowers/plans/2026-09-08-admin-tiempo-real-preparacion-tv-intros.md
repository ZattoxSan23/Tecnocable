# Admin Real-Time TV Preparation and Intro Analysis Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Convertir “Preparar para TV” y la detección de intros/créditos en un proceso observable, persistente, reanudable y eficiente, con una interfaz Admin en tiempo real que informe exactamente qué está ocurriendo aunque un episodio tarde una hora o más.

**Architecture:** PostgreSQL seguirá siendo la fuente de verdad de cada operación, su progreso, lease, checkpoint y resultado. El backend expondrá un resumen unificado y un stream SSE corto con reconexión; el Admin mantendrá un único estado global que no se desmonta al cambiar de película, serie o temporada. La preparación multimedia y el análisis de intros conservarán workers separados, pero compartirán el mismo contrato de progreso, notificación, reintento e idempotencia.

**Tech Stack:** Go, `net/http`, PostgreSQL/pgx, Goose, FFmpeg, ffprobe, Chromaprint/fpcalc, MinIO, React + TypeScript + Vite, `fetch` con `ReadableStream`, Vitest y Testing Library.

## Global Constraints

- No modificar el diseño visual aprobado del reproductor TV ni sus controles, colores, tamaños o navegación.
- El alcance de interfaz es el Admin web; no cambiar Android/TV en esta fase salvo que se requiera documentar un contrato de datos futuro.
- No mostrar URLs desencriptadas, tokens, rutas internas, nombres de archivos temporales ni stderr de FFmpeg en el navegador o en logs de producción.
- El porcentaje debe representar trabajo real. Si no existe un total confiable, mostrar estado indeterminado y la etapa actual; no inventar un porcentaje.
- Un trabajo `RUNNING` no se puede reclamar solo porque lleva mucho tiempo. Solo se recupera cuando expira su lease y no ha recibido heartbeat.
- Todas las actualizaciones de progreso deben ser monotónicas por operación y estar protegidas por `claim_token` para que un worker antiguo no pueda sobrescribir al worker nuevo.
- Reintentar una operación debe conservar checkpoints compatibles con la misma fuente y versión del algoritmo. Cambiar la fuente o forzar una recaptura debe invalidar el checkpoint correspondiente.
- Una detección de baja confianza nunca debe sobrescribir una marca manual.
- Un solo episodio no tiene evidencia de repetición entre episodios: puede generar una sugerencia para revisión, pero no debe confirmarse automáticamente solo por audio.
- Los créditos se deben analizar desde una ventana ubicada en el final real del episodio, no desde el final de los primeros 600 segundos.
- El Admin debe continuar funcionando si SSE falla: debe degradar a un único polling global con backoff, no volver al polling independiente por cada fila.
- Los cambios de selección de serie/temporada deben cancelar o ignorar respuestas HTTP anteriores para evitar que una respuesta tardía contamine la pantalla actual.

---

## Diagnóstico confirmado

### Interfaz Admin actual

- `admin/src/main.tsx:529` (`ProcessingStatus`) hace un `GET /admin/{entity}/{id}/processing` por entidad y consulta cada segundo mientras hay trabajos pendientes. Al cambiar de pantalla o desmontar la fila se pierde la observación.
- `admin/src/main.tsx:591` oculta silenciosamente los errores de carga con `catch {}`. El usuario puede interpretar “sin cambios” como “la cola está detenida”.
- `admin/src/main.tsx:1957` consulta episodios cada cinco segundos si alguno tiene `intro_detection_status === "PENDING"`, pero no existe progreso por episodio, etapa actual, posición en cola, error detallado ni estado de la temporada.
- `admin/src/main.tsx:2290` (`detectSeasonIntros`) solo muestra un mensaje después de encolar; `admin/src/main.tsx:2270` (`captureEpisode`) tampoco recibe un identificador de operación para seguir el trabajo globalmente.
- `admin/src/main.tsx:55` (`request`) devuelve el body completo y no soporta abortar, leer SSE ni distinguir respuestas fuera de orden.
- `admin/src/main.tsx` monta `ProcessingStatus` dentro de cada episodio/película; no hay un panel persistente en el shell de `App` que sobreviva a la navegación.
- `admin/src/styles.css` define `.processing-status` y `.processing-job` en dos bloques distintos, aproximadamente en las zonas de las líneas 323 y 1090. Las reglas posteriores cambian padding, colores y ancho de la primera definición sin una intención única.

### Cola y worker de media actuales

- `backend/internal/admin/application/media_processing.go:90` actualiza únicamente `progress_percent` y `stage`; no guarda unidades completadas, total, duración, timestamp de heartbeat, ETA ni checkpoint.
- `backend/internal/admin/application/media_processing.go:99` ignora el error de `UpdateMediaProcessingProgress`. El worker puede seguir procesando mientras el Admin deja de recibir progreso sin avisar.
- `backend/internal/admin/adapters/postgres/repository.go:814` vuelve a reclamar un trabajo `RUNNING` cuando `started_at < now() - interval '45 minutes'`. Esto duplica o interrumpe trabajos legítimos que tardan más de 45 minutos.
- `backend/internal/admin/adapters/postgres/repository.go:846` usa `updated_at` como una marca secundaria, pero no existe un token de ejecución que impida que el proceso anterior siga escribiendo después de ser reclamado.
- `backend/internal/admin/adapters/thumbnail/preview.go:148` (`fillMissingPreviewFrames`) lanza un proceso FFmpeg separado por cada frame de 10 segundos. Un episodio de una hora puede producir aproximadamente 360 invocaciones, además de repetir conexión, demux y búsqueda en la fuente.
- `backend/internal/admin/adapters/thumbnail/preview.go:236` ya agrega `-progress pipe:1`, pero el flujo principal usa `command.Run()` y no consume esa salida; por tanto, el progreso real de FFmpeg no llega al job.
- `backend/internal/platform/config/config.go:150` tiene `PREVIEW_CAPTURE_TIMEOUT` en 30 minutos. Es menor que la duración de episodios que el sistema debe soportar.
- `backend/cmd/api/main.go:285` inicia el worker de media por ticker de dos segundos y con batch configurable. Un trabajo largo puede retener más de una reclamación si el batch es mayor que uno; no existe un wake-up inmediato al pulsar “Preparar para TV”.

### Detección de intros y créditos actual

- `backend/internal/admin/application/intro_worker.go:70` extrae todos los episodios secuencialmente y falla la temporada completa si una sola extracción falla.
- `backend/internal/admin/domain/intro_detection.go:39` (`DetectSeasonIntros`) retorna `nil` si hay menos de dos episodios válidos; el caso de un episodio queda sin intro sugerida.
- `backend/internal/admin/adapters/intro/chromaprint.go:22` extrae solo desde el inicio con `ffmpeg -t limit`. Con el límite actual de 600 segundos, la huella nunca contiene el final real de un episodio largo.
- `backend/internal/admin/domain/intro_detection.go:116` (`DetectSeasonCredits`) toma los últimos segundos de la huella recibida. Como esa huella corresponde al principio del archivo, el cálculo de créditos apunta al final de los primeros 600 segundos, no a los créditos.
- `backend/internal/admin/adapters/postgres/repository.go:500` guarda una sola fila por temporada en `intro_detection_jobs`; no existe una fila de análisis por episodio que permita reusar resultados, informar cuál episodio está siendo analizado o continuar parcialmente.
- `backend/internal/admin/adapters/postgres/repository.go:549` actualiza resultados al final de toda la temporada. Durante la extracción no hay progreso persistido ni endpoint de consulta.
- `backend/migrations/000010_episode_intro_detection.sql` solo tiene estado/confianza para intro. `episodes` tiene `credits_start_seconds`, pero no tiene estado, método, confianza ni sugerencia separada para créditos.
- `backend/cmd/api/main.go:316` ejecuta el worker de intros con ticker de un minuto. Después de pulsar el botón, una temporada puede permanecer hasta un minuto sin iniciar y el usuario no recibe una explicación de ese tiempo.

---

## Plan de implementación

### Task 1: Definir el contrato unificado de operaciones y progreso

Archivos:

- Nuevo `backend/internal/admin/application/processing.go`.
- Nuevo `backend/internal/admin/application/processing_events.go`.
- `backend/internal/admin/application/media_processing.go`.
- `backend/internal/admin/application/intro_worker.go`.
- Nuevo `admin/src/processing/types.ts`.

Cambios:

- [ ] Crear los valores de dominio `ProcessingKind` (`MEDIA`, `INTRO_ANALYSIS`), `ProcessingStatus` (`PENDING`, `RUNNING`, `COMPLETED`, `FAILED`) y las etapas explícitas:
  - Media: `QUEUED`, `PROBING_SOURCE`, `CAPTURING_ARTWORK`, `GENERATING_PREVIEWS`, `COMPOSING_SPRITES`, `UPLOADING_SPRITES`, `UPLOADING_MANIFEST`, `SAVING`, `COMPLETED`, `FAILED`.
  - Intro: `QUEUED`, `LOADING_EPISODES`, `EXTRACTING_HEAD_AUDIO`, `EXTRACTING_TAIL_AUDIO`, `ANALYZING_EPISODE`, `COMPARING_EPISODES`, `APPLYING_RESULTS`, `COMPLETED`, `PARTIAL`, `FAILED`.
- [ ] Reemplazar `ProcessingProgress func(percent int, stage string)` por un payload estructurado:

  ```go
  type ProgressUpdate struct {
      Percent              int
      Stage                string
      Message              string
      UnitsCompleted       int64
      UnitsTotal            *int64
      CurrentItem          string
      CurrentIndex         int
      TotalItems           int
      ProcessedSeconds     int64
      TotalSeconds         *int64
      EstimatedRemaining   *int64
  }
  type ProcessingProgress func(ProgressUpdate) error
  ```

- [ ] Mantener en el backend una única función para normalizar el progreso: limitar `Percent` entre 0 y 99 durante la ejecución, impedir retrocesos, exigir `UnitsCompleted <= UnitsTotal` cuando ambos existan y convertir valores desconocidos en `nil`.
- [ ] Ampliar `MediaProcessingJob` con `Kind`, `ClaimToken`, `UnitsCompleted`, `UnitsTotal`, `CurrentItem`, `CurrentIndex`, `TotalItems`, `ProcessedSeconds`, `TotalSeconds`, `EstimatedRemaining`, `UpdatedAt`, `HeartbeatAt`, `LeaseExpiresAt`, `SourceRevision` y `Checkpoint`.
- [ ] Crear `ProcessingItem` para la respuesta del Admin. Debe contener `id`, `kind`, `job_type`, `status`, `stage`, `message`, `entity_type`, `entity_id`, `season_id`, `episode_id`, `title`, `progress_percent`, unidades, índice actual, ETA, posición en cola, timestamps, `retryable` y `safe_error`.
- [ ] Crear `ProcessingSummary` con `active`, `recent`, `queued_count`, `running_count`, `failed_count`, `last_worker_heartbeat` y `worker_available`.
- [ ] No incluir en `ProcessingItem` `PlaybackSource.URL`, `source_url_encrypted`, `claim_token`, rutas de MinIO privadas ni detalles crudos de FFmpeg.
- [ ] Crear `ProcessingEventHub` con suscripción por contexto y publicación después de cada cambio persistido. El hub sirve para respuesta inmediata dentro del proceso; cada stream también debe reconciliar contra PostgreSQL para recuperarse de eventos perdidos o reinicios.
- [ ] Mantener `ProcessingProgress` compatible durante la migración solo en adaptadores de prueba; actualizar todas las implementaciones reales y stubs para que el compilador obligue a completar el contrato.

### Task 2: Persistir leases, checkpoints y heartbeat de workers

Archivos:

- Nuevo `backend/migrations/000014_admin_processing_realtime.sql`.
- `backend/internal/admin/adapters/postgres/repository.go`.
- `backend/internal/admin/application/media_processing.go`.
- `backend/internal/admin/application/intro_worker.go`.
- `backend/internal/platform/config/config.go`.
- `backend/cmd/api/main.go`.

Migración:

- [ ] En `media_processing_jobs` agregar:
  - `source_revision TEXT`.
  - `units_completed BIGINT NOT NULL DEFAULT 0`.
  - `units_total BIGINT`.
  - `current_item TEXT`.
  - `current_index INTEGER`.
  - `total_items INTEGER`.
  - `processed_seconds BIGINT NOT NULL DEFAULT 0`.
  - `total_seconds BIGINT`.
  - `heartbeat_at TIMESTAMPTZ`.
  - `lease_expires_at TIMESTAMPTZ`.
  - `claim_token UUID`.
  - `checkpoint JSONB NOT NULL DEFAULT '{}'::jsonb`.
  - `updated_at` conservado como timestamp de última mutación persistida.
- [ ] En `intro_detection_jobs` agregar `mode` (`SINGLE_EPISODE` o `SEASON`), `progress_percent`, `stage`, `message`, `episodes_total`, `episodes_completed`, `current_episode_id`, `heartbeat_at`, `lease_expires_at`, `claim_token`, `updated_at` y `safe_error`. Mantener `last_error` solo como compatibilidad de lectura durante la migración.
- [ ] Crear `processing_worker_heartbeats` con `worker_name` como clave, `last_seen_at`, `active_job_id`, `active_stage` y `updated_at`. Crear un índice por `last_seen_at`.
- [ ] Crear índices para trabajos pendientes por `(status, next_attempt_at, requested_at)` y para intros por `(status, next_attempt_at, requested_at)` sin incluir trabajos ya completados.
- [ ] Crear una función de repositorio que calcule `lease_expires_at = now() + lease_ttl` al reclamar y devuelva un `claim_token` nuevo.

Lease y reanudación:

- [ ] Cambiar `ClaimMediaProcessing` para reclamar solo `PENDING`, `FAILED` reintentable o `RUNNING` cuyo `lease_expires_at < now()`. Eliminar la condición fija de 45 minutos basada en `started_at`.
- [ ] Cambiar la firma a `ClaimMediaProcessing(ctx, limit) ([]MediaProcessingClaim, error)` donde cada claim contiene el job y su token privado de ejecución.
- [ ] Cambiar `UpdateMediaProcessingProgress`, `CompleteMediaProcessing` y `FailMediaProcessing` para exigir `id + claim_token`. Si se actualizan cero filas, devolver `ErrProcessingLeaseLost` y detener ese worker sin marcar como fallido un trabajo que otro worker ya tomó.
- [ ] Añadir `RefreshMediaProcessingLease(ctx, id, claimToken)` y su equivalente de intro. El worker debe enviar heartbeat cada 15 segundos mientras el proceso FFmpeg siga vivo; usar lease de dos minutos por defecto.
- [ ] Al iniciar `RunBatch`, registrar heartbeat del worker aunque no haya trabajos. Al detenerse por contexto, limpiar `active_job_id` y mantener `last_seen_at` como último contacto conocido.
- [ ] Usar `MEDIA_PROCESSING_LEASE_TTL` por defecto `2m`, `MEDIA_PROCESSING_HEARTBEAT_INTERVAL` por defecto `15s`, `INTRO_DETECTION_LEASE_TTL` por defecto `2m` e `INTRO_DETECTION_HEARTBEAT_INTERVAL` por defecto `15s`.
- [ ] Cambiar el batch de media por defecto a `1` para no reservar simultáneamente dos episodios largos en un único worker. Dejar la concurrencia como configuración explícita y limitarla a la capacidad de CPU/red disponible.
- [ ] Agregar un canal de wake-up para que el enqueue despierte inmediatamente al worker. El ticker se conserva como reconciliación y recuperación después de reinicio; no debe ser la única forma de empezar un trabajo.
- [ ] En `QueueMediaProcessing`, no reiniciar un trabajo `COMPLETED` si la `source_revision` no cambió. El botón normal de reintento conserva checkpoint; una acción de recaptura forzada limpia checkpoint y genera una nueva revisión.

### Task 3: Optimizar preparación para TV de episodios largos

Archivos:

- `backend/internal/admin/adapters/thumbnail/preview.go`.
- Nuevo `backend/internal/admin/adapters/thumbnail/progress.go` si se separa el lector de progreso FFmpeg.
- `backend/internal/admin/application/media_processing.go`.
- `backend/internal/platform/config/config.go`.
- `backend/internal/admin/adapters/postgres/repository.go`.

Captura eficiente:

- [ ] Sustituir `fillMissingPreviewFrames` por `capturePreviewFramesInChunks`, con bloques de 300 segundos. Para una hora deben existir aproximadamente 12 bloques, no una invocación FFmpeg por cada frame de 10 segundos.
- [ ] Cada bloque debe usar un único FFmpeg con `-ss`, `-t`, `fps=1/10`, la escala actual de `320x180`, `-threads 1` y salida de frames temporales. Mantener la lógica de reemplazo de frames negros, pero hacerla dentro del bloque sin relanzar FFmpeg para cada frame válido.
- [ ] Para MP4 con duración conocida, usar búsqueda por bloque y solicitar solo el rango necesario. Para HLS o fuentes sin seek confiable, usar lectura secuencial por bloques y documentar que el bloque puede tardar más, manteniendo el mismo contador de unidades.
- [ ] Consumir `-progress pipe:1` con un lector dedicado de stdout. Parsear `out_time_ms`, `frame`, `speed` y `progress`; no acumular stdout completo en memoria.
- [ ] Reportar `UnitsTotal = ceil(duration / 10s)`, `UnitsCompleted = frames válidos`, `ProcessedSeconds` según `out_time_ms` y `CurrentItem = "Bloque 4 de 12"`. Emitir como máximo una actualización persistida por segundo o cuando cambie la etapa.
- [ ] Componer y subir cada sprite de bloque cuando el bloque finalice, en lugar de conservar todos los JPEG del episodio durante todo el proceso. Guardar en MinIO keys determinísticas `thumbnails/previews/{folder}/{entityID}/{sourceRevision}/chunk-0001.jpg`.
- [ ] Crear el manifiesto VTT al final usando la lista de chunks conocida. Guardarlo bajo la misma `sourceRevision`; nunca reutilizar el key de una fuente anterior.
- [ ] Guardar en `checkpoint` `source_revision`, `duration_seconds`, `expected_frames`, `next_chunk`, `completed_chunks`, `uploaded_sprite_keys` y `manifest_version`. En un reintento compatible, verificar por checkpoint y `HEAD` de MinIO qué chunks están completos antes de volver a procesarlos.
- [ ] Si un bloque falla, conservar los chunks anteriores, marcar el job con el bloque fallido y permitir reanudar desde ese bloque. Si cambia la fuente o la versión de captura, crear un namespace nuevo y no mezclar sprites.
- [ ] Para una fuente sin duración, usar un solo proceso FFmpeg con progreso indeterminado y establecer `UnitsTotal = nil`; no mostrar una barra falsa.
- [ ] Mantener la validación mínima de cobertura del 92%, pero reportar el número real de frames faltantes en `safe_error` y en el detalle del Admin.

Timeout y prioridad:

- [ ] Separar el contexto de `ffprobe` del contexto de captura. `ffprobe` debe tener timeout corto de 30 segundos; la captura debe calcular un timeout según duración: `max(PREVIEW_CAPTURE_TIMEOUT, duration*2 + 10m)` con un máximo configurable de 6 horas.
- [ ] Cambiar el valor base de `PREVIEW_CAPTURE_TIMEOUT` a `2h` y agregar `PREVIEW_CAPTURE_MAX_TIMEOUT=6h`. Un episodio de 70 minutos no debe fallar a los 30 minutos por configuración.
- [ ] Priorizar `ARTWORK_CAPTURE` antes de `SCRUB_PREVIEW` cuando pertenecen a la misma entidad, para que la ficha tenga portada aunque los sprites continúen en segundo plano.
- [ ] No ejecutar más de una captura pesada por worker por defecto. Si se habilita concurrencia, limitarla por configuración y exponerla en el resumen como capacidad del worker.

### Task 4: Rediseñar la detección de intros y créditos con modo individual e incremental

Archivos:

- Nuevo `backend/migrations/000015_intro_analysis_windows.sql`.
- `backend/internal/admin/application/intro_worker.go`.
- `backend/internal/admin/domain/intro_detection.go`.
- `backend/internal/admin/adapters/intro/chromaprint.go`.
- `backend/internal/admin/adapters/postgres/repository.go`.
- `backend/internal/platform/config/config.go`.

Persistencia por episodio:

- [ ] Crear `intro_episode_analyses` con `id`, `season_id`, `episode_id`, `source_revision`, `algorithm_version`, `status`, `stage`, `progress_percent`, `duration_seconds`, `head_offset_seconds`, `head_fingerprint JSONB`, `tail_offset_seconds`, `tail_fingerprint JSONB`, `attempts`, `safe_error`, `requested_at`, `started_at`, `completed_at`, `heartbeat_at`, `lease_expires_at`, `claim_token` y `updated_at`.
- [ ] Crear una restricción única por `(episode_id, source_revision, algorithm_version)` y un índice por `(season_id, status)`. No guardar audio; solo huellas compactas y metadatos necesarios para correlación.
- [ ] En `episodes` agregar `credits_detection_method` (`NONE`, `AUTOMATIC`, `MANUAL`), `credits_detection_status` (`NOT_ANALYZED`, `PENDING`, `DETECTED`, `REVIEW`, `NOT_FOUND`, `FAILED`, `CONFIRMED`), `credits_detection_confidence`, `credits_suggested_start_seconds` y `credits_detected_at`.
- [ ] La migración debe inicializar créditos existentes con `CONFIRMED` solo cuando exista una marca manual inequívoca previamente registrada; el resto debe quedar en `NOT_ANALYZED` sin inventar confianza.

Extractor de audio:

- [ ] Cambiar `AudioFingerprintExtractor` para aceptar una ventana (`startSeconds`, `lengthSeconds`) y devolver una huella con `EpisodeID`, `OffsetSeconds`, `WindowSeconds`, `SecondsPerFingerprint` y `Values`.
- [ ] Mantener dos extracciones acotadas por episodio: cabecera `0..min(600,duration)` para intro y cola `max(0,duration-180)..duration` para créditos. La cola debe usar `-ss`/`-t` y no asumir que fpcalc recibió el archivo completo.
- [ ] En `ChromaprintExtractor`, separar el timeout de la extracción de cabecera y cola, informar la ventana en los errores seguros y no imprimir la URL.
- [ ] Si el servidor no permite seek al final, ejecutar una lectura secuencial hasta la cola dentro del timeout calculado, informar la etapa `EXTRACTING_TAIL_AUDIO` y guardar el offset real encontrado.

Modo de un solo episodio:

- [ ] Cuando la temporada tenga exactamente un episodio válido, crear una operación `SINGLE_EPISODE` y una fila de análisis para ese episodio, sin esperar otro episodio para iniciar.
- [ ] Analizar la cabecera buscando transiciones de apertura mediante ventanas de audio normalizadas, energía/silencio y continuidad musical. El resultado debe ser una sugerencia de intro, no una confirmación automática; limitar su confianza máxima a `0.65` y usar estado `REVIEW` cuando exista candidato.
- [ ] Analizar la ventana de cola real buscando una transición sostenida a música/ambiente de créditos y un cambio de actividad. Si no existe señal suficiente, proponer como fallback los últimos 20 segundos con confianza `0.45` y estado `REVIEW`, nunca `DETECTED` automático.
- [ ] Mostrar en el Admin el texto “Episodio único: sugerencia para revisar; todavía no hay comparación con otros episodios”. Esto evita presentar una heurística individual como certeza.
- [ ] Si el episodio tiene marcas manuales, conservarlas y registrar el análisis como completado sin modificarlas.

Modo de temporada con varios episodios:

- [ ] Reutilizar cualquier `intro_episode_analyses` `COMPLETED` cuya `source_revision` y `algorithm_version` coincidan. Solo extraer episodios nuevos, modificados o fallidos.
- [ ] Correlacionar intros usando únicamente huellas de cabecera y créditos usando únicamente huellas de cola con offset absoluto. No comparar el final de la cabecera con el final del episodio.
- [ ] Crear buckets de candidatos por hash de ventanas normalizadas de 20 segundos antes de ejecutar la comparación exacta. Comparar con `longestFingerprintMatch` solo dentro de buckets compatibles para evitar el crecimiento cuadrático con temporadas grandes.
- [ ] Mantener las reglas actuales como base: mínimo 20 segundos, máximo 180 segundos, cobertura mínima del 66% y diferencia máxima de bits configurable. Agregar una regla de consistencia de offset para rechazar coincidencias accidentales.
- [ ] Elegir una referencia por cluster, calcular el offset específico de cada episodio y generar una detección por UUID. No copiar un único `intro_start_seconds` a todos si los episodios tienen offsets distintos.
- [ ] Aplicar automáticamente solo si la confianza alcanza la configuración actual de 90% y hay al menos dos episodios concordantes. Entre 66% y 89% guardar `REVIEW` con sugerencia; por debajo guardar `NOT_FOUND` o `REVIEW` según exista candidato.
- [ ] Si un episodio falla extracción, marcar solo su análisis como `FAILED`, continuar con los demás y completar la temporada como `PARTIAL` si hay suficientes episodios. La temporada completa solo será `FAILED` si no hay datos utilizables o falla la persistencia.
- [ ] Cuando se agregue el segundo episodio a una temporada individual, conservar el análisis del primero, extraer solo el segundo y ejecutar correlación incremental. No reprocesar la temporada completa salvo que cambie `algorithm_version` o se solicite “Reanalizar todo”.
- [ ] Separar la aplicación de intro y créditos en una transacción que respete valores manuales. El análisis automático no puede reemplazar `MANUAL`/`CONFIRMED`.

Worker y progreso de intros:

- [ ] Cambiar `ClaimIntroDetectionJob` para devolver el season job y las tareas de episodios pendientes, ordenadas por episodio, con sus claims individuales.
- [ ] Reportar `episodes_completed`, `episodes_total`, `current_episode_id`, título seguro, `stage` y ETA calculada con el promedio de episodios terminados. Durante la primera extracción mostrar “calculando tiempo restante”.
- [ ] Persistir el resultado de cada episodio en cuanto finalice su extracción para que un reinicio no pierda el trabajo anterior.
- [ ] Activar el worker inmediatamente mediante wake-up después de `POST /detect-intros`; conservar el ticker de un minuto solo como reconciliación.
- [ ] Exponer `algorithm_version` en el resumen para que una reejecución sea auditable y para invalidar correctamente huellas antiguas.

### Task 5: Exponer resumen y tiempo real en el backend

Archivos:

- Nuevo `backend/internal/admin/application/processing_service.go`.
- Nuevo `backend/internal/admin/adapters/http/processing_handler.go`.
- `backend/internal/admin/adapters/http/handler.go`.
- `backend/cmd/api/main.go`.
- `backend/internal/admin/adapters/postgres/repository.go`.

Endpoints:

- [ ] Agregar `GET /v1/admin/processing/summary` protegido por `RequireAdmin`. Aceptar filtros opcionales `series_id`, `season_id`, `status` y `limit` con límite máximo de 100. Devolver `ProcessingSummary` con media e intros unificados.
- [ ] Agregar `GET /v1/admin/processing/stream` protegido por `RequireAdmin`. Usar SSE con snapshot inicial y eventos `processing.updated`, `processing.completed`, `processing.failed` y `worker.heartbeat`.
- [ ] Como el servidor actual tiene `WriteTimeout: 30s` en `backend/cmd/api/main.go`, cerrar cada stream a los 25 segundos con `retry: 1000`; el Admin debe reconectarlo automáticamente. Enviar heartbeat SSE cada 10 segundos para que el proxy no lo considere inactivo.
- [ ] El stream debe aceptar el token Bearer en el header. El cliente usará `fetch`/`ReadableStream`, no `EventSource`, porque `EventSource` no permite agregar el header `Authorization` de la sesión actual.
- [ ] Agregar `GET /v1/admin/seasons/{season_id}/intro-processing` para una vista detallada de temporada y `GET /v1/admin/episodes/{entity_id}/processing` con el mismo modelo enriquecido que el resumen.
- [ ] Cambiar `POST /v1/admin/seasons/{season_id}/detect-intros` para devolver `202` con `operation_id`, `mode`, `episodes_total` y estado inicial. No esperar a que termine el análisis.
- [ ] Cambiar las respuestas de preparación/reintento de media para incluir `operation_ids`, `source_revision` y `queued_at`, conservando `queued_job_types` y `artwork_preserved` para compatibilidad.
- [ ] Mantener errores seguros con código estable: `WORKER_UNAVAILABLE`, `SOURCE_TIMEOUT`, `SOURCE_UNREADABLE`, `LEASE_LOST`, `INCOMPLETE_PREVIEW`, `INTRO_ANALYSIS_PARTIAL`, `NO_ANALYSIS_SIGNAL` y `UNKNOWN_PROCESSING_ERROR`.
- [ ] Calcular `queue_position` en SQL solo para trabajos pendientes compatibles con el mismo tipo/prioridad. Mostrar cero para `RUNNING` y `COMPLETED`.
- [ ] El resumen debe diferenciar `PENDING` real de “worker no contacta”: si no hay heartbeat reciente y existe trabajo pendiente, devolver `worker_available=false` y la hora del último contacto.
- [ ] Publicar el evento solo después de confirmar la escritura en PostgreSQL. El stream debe hacer una reconciliación completa cada cinco segundos para sobrevivir a pérdida del hub o reinicio del proceso.
- [ ] Agregar límite de frecuencia en el stream: no más de un evento de la misma operación por 500 ms salvo cambio de etapa, finalización o error.

### Task 6: Construir el centro de procesamiento global del Admin

Archivos nuevos:

- `admin/src/processing/types.ts`.
- `admin/src/processing/processingStream.ts`.
- `admin/src/processing/processingReducer.ts`.
- `admin/src/processing/useProcessingCenter.ts`.
- `admin/src/components/ProcessingDock.tsx`.
- `admin/src/components/ProcessingDetails.tsx`.

Archivos existentes:

- `admin/src/main.tsx`.
- `admin/src/styles.css`.
- `admin/package.json`.

Estado y transporte:

- [ ] Implementar `fetchProcessingSummary(session, signal)` con `AbortController` y `fetchProcessingStream(session, onEvent, signal)` con parser SSE basado en `TextDecoderStream` o buffer de líneas, incluyendo `event`, `id`, `retry` y `data`.
- [ ] Cargar snapshot al iniciar sesión, abrir un único stream desde `App` y cerrar el stream al cerrar sesión o cambiar token.
- [ ] Reconectar con backoff de 1, 2, 4, 8 y máximo 15 segundos. Si falla tres veces, activar polling global cada dos segundos mientras existan procesos activos y cada 15 segundos cuando no haya actividad.
- [ ] Mostrar en el estado la diferencia entre `stream_connected`, `polling_fallback`, `worker_unavailable` y `last_update_at`.
- [ ] Implementar `processingReducer` con merge por `operation_id`, eliminación de trabajos completados antiguos según límite de recientes, orden por estado/prioridad y protección contra eventos con `id` anterior.
- [ ] No guardar el progreso como única fuente en `localStorage`. Solo persistir `dock_collapsed` y filtros; al recargar, rehidratar siempre desde `GET /summary`.
- [ ] Asociar el mismo `ProcessingItem` por UUID de episodio/temporada, nunca por título, índice o número de episodio.

Centro visual:

- [ ] Montar `<ProcessingDock />` dentro de `App`, fuera de `Movies`, `SeriesAdmin` y demás páginas, para que el seguimiento continúe al cambiar de sección.
- [ ] En estado colapsado mostrar una cápsula discreta con icono de actividad, cantidad activa y el porcentaje del trabajo prioritario. En estado expandido mostrar máximo tres trabajos activos y un enlace “Ver todos”.
- [ ] Cada trabajo debe mostrar:
  - nombre de la serie/película y episodio o temporada;
  - tipo: “Portada”, “Fotogramas para adelantar” o “Intro y créditos”;
  - etapa actual en español;
  - barra determinate con `progress_percent` cuando exista total;
  - barra indeterminada cuando el total sea desconocido;
  - `X de Y episodios`, `X de Y fotogramas` o `Bloque X de Y` cuando corresponda;
  - tiempo transcurrido y ETA (“calculando…”, “aprox. 18 min”, “más de 1 h”);
  - posición en cola si está `PENDING`;
  - último cambio y estado de conexión si no hay actualización reciente.
- [ ] Mostrar estados explícitos, no mensajes genéricos:
  - `En cola · 2 trabajos delante`;
  - `Preparando fuente`;
  - `Generando fotogramas · bloque 3 de 12`;
  - `Comparando episodio 4 de 8`;
  - `Listo`;
  - `Completado con 1 episodio pendiente de revisión`;
  - `Falló · Reintentar este episodio`;
  - `Worker no disponible · último contacto hace 42 s`.
- [ ] Añadir `aria-live="polite"` solo al resumen de cambio de etapa, no a cada porcentaje, para evitar ruido a lectores de pantalla. Los botones de abrir detalle, reintentar y navegar al contenido deben tener nombre accesible.
- [ ] Aplicar animación solo a `transform` y `opacity`; la barra no debe producir layout thrashing. Respetar `prefers-reduced-motion` desactivando shimmer y transiciones no esenciales.
- [ ] Usar la paleta actual del Admin: fondo `var(--surface)`/`var(--surface-2)`, borde `var(--line)`, azul `var(--accent)` para activo, verde `var(--success)` para completado y rojo `var(--danger)` para error. El dock debe tener `z-index` suficiente, ancho máximo de 420px, padding 16px, radio 12px y no tapar el contenido principal en viewport pequeño.
- [ ] Consolidar las dos definiciones de `.processing-status` y `.processing-job` en `admin/src/styles.css`; eliminar estilos duplicados y conservar la estética oscura existente sin modificar el reproductor.
- [ ] En “Ver todos” abrir un panel/drawer de procesamiento con filtros por `Media`, `Intros`, `En cola`, `En curso`, `Fallidos` y `Completados`. El drawer debe reutilizar el mismo estado, no iniciar otra consulta por fila.

Integración con acciones actuales:

- [ ] Reemplazar `ProcessingStatus` por un componente pequeño `EntityProcessingBadge` que lea del contexto global y solo muestre el estado del episodio/película visible.
- [ ] `captureEpisode` debe mostrar el dock inmediatamente con estado optimista `QUEUED`, luego reconciliar por `operation_ids`; no esperar el procesamiento para terminar la acción.
- [ ] `detectSeasonIntros` debe seleccionar la temporada en el dock y mostrar `mode`, número de episodios válidos y si trabaja en modo individual o comparativo.
- [ ] El botón de reintento debe reintentar solo la operación fallida o el episodio fallido. La acción “Reanalizar temporada completa” debe ser separada y pedir confirmación.
- [ ] Al terminar una operación, invalidar únicamente las consultas necesarias de episodios/temporada; no recargar toda la aplicación ni perder la selección actual.
- [ ] Mostrar errores de stream y HTTP en el dock sin reemplazar el contenido de la página. `feedback` queda para confirmar acciones, no para representar progreso de larga duración.
- [ ] Añadir `useEffect` de carga de series, temporadas y episodios con `AbortController` y un identificador de selección. Solo aplicar `setState` si el identificador corresponde al `seriesId`/`seasonId` vigente.

### Task 7: Pruebas automatizadas antes de activar el flujo

Backend media:

- [ ] En `backend/internal/admin/application/media_processing_worker_test.go`, verificar que un job de 61 minutos no se reclama de nuevo mientras el lease recibe heartbeat.
- [ ] Verificar que, después de expirar el lease, un nuevo claim obtiene token distinto y que el token viejo recibe `ErrProcessingLeaseLost` al intentar escribir progreso o completar.
- [ ] Verificar progreso monotónico, actualización de unidades, cálculo de ETA después de la primera muestra y no emisión de eventos más frecuente que el throttle.
- [ ] Verificar que `QueueMediaProcessing` conserva un `COMPLETED` con la misma revisión y que un cambio de revisión limpia checkpoint.
- [ ] En `backend/internal/admin/adapters/thumbnail/preview_test.go`, comprobar que una hora genera 12 bloques de 300 segundos, que el comando consume `-progress pipe:1` y que los keys contienen `sourceRevision`.
- [ ] Verificar reanudación desde `next_chunk`, omisión de chunks ya confirmados en MinIO y manifiesto que no mezcla revisiones.
- [ ] Verificar timeout calculado para 70 minutos, timeout máximo de seis horas y fallback indeterminado cuando no hay duración.

Backend intro:

- [ ] En `backend/internal/admin/domain/intro_detection_test.go`, añadir caso de huella de cola con `OffsetSeconds` cercano a 3.420 segundos y verificar que créditos se guardan allí, no en los últimos segundos de la cabecera.
- [ ] Añadir caso de temporada de un episodio: devuelve sugerencia `REVIEW`, confianza limitada y no autoaplica.
- [ ] Añadir caso de dos episodios con intro común y offsets distintos; verificar detección por UUID y no por número de episodio.
- [ ] Añadir caso con un tercer episodio que falla: los dos análisis válidos se aplican y la temporada queda `PARTIAL`, no `FAILED` global.
- [ ] Añadir caso incremental: un episodio previamente completado no vuelve a invocar el extractor cuando la revisión y algoritmo no cambiaron.
- [ ] En `backend/internal/admin/adapters/intro/chromaprint_test.go`, verificar argumentos de cabecera y cola (`-ss`, `-t`) y offsets absolutos.
- [ ] En `backend/internal/admin/application/intro_worker_test.go`, verificar progreso `1/8`, `2/8`, etapa actual, reanudación por fila y preservación de detecciones manuales.

Backend HTTP:

- [ ] Añadir tests del summary con media e intros mezclados, posición en cola, ETA nula al inicio y `worker_available=false` cuando el heartbeat está vencido.
- [ ] Añadir tests de autorización para summary, stream, detalle de temporada y detalle de episodio.
- [ ] Añadir test del formato SSE: snapshot inicial, `id`, `event`, `data`, heartbeat y cierre antes de 30 segundos.
- [ ] Añadir test de `202` para encolar intros y media con `operation_id`, sin esperar al worker.
- [ ] Verificar que los errores seguros no contienen URL plana, token ni salida completa de FFmpeg.

Admin web:

- [ ] Agregar Vitest, `jsdom` y Testing Library en `admin/package.json`, además del script `"test": "vitest run"`.
- [ ] Probar `processingReducer`: snapshot inicial, evento posterior, evento viejo, finalización, error, reconexión y eliminación de recientes excedentes.
- [ ] Probar el parser SSE con frames separados, heartbeat, líneas `data` múltiples y cierre/reconexión.
- [ ] Probar que el dock sigue mostrando un trabajo al cambiar de `seriesId` y que no inicia un stream por cada episodio.
- [ ] Probar fallback a polling cuando SSE falla y que el polling es global, no uno por fila.
- [ ] Probar que una respuesta tardía de temporadas/episodios no reemplaza la selección vigente.
- [ ] Probar render de modo `SINGLE_EPISODE`, modo `SEASON`, episodio fallido parcial, worker no disponible y `prefers-reduced-motion`.
- [ ] Ejecutar `npm run build` para verificar tipos, imports y compilación Vite.

### Task 8: Despliegue gradual y validación con fuentes reales

- [ ] Ejecutar primero `000014` y `000015` en una base de datos de prueba; verificar que los jobs existentes conservan estado y reciben defaults seguros.
- [ ] Desplegar backend con `ADMIN_PROCESSING_STREAM_ENABLED=true`, pero mantener fallback polling disponible para cualquier proxy que cierre SSE.
- [ ] Cargar un episodio de 10 minutos, uno de 70 minutos y uno HLS. Confirmar que el Admin muestra etapas distintas, progreso y ETA sin congelarse.
- [ ] Preparar una temporada de un episodio. Confirmar inicio inmediato, sugerencia de intro/créditos y revisión manual.
- [ ] Agregar un segundo episodio con audio común. Confirmar que solo se analiza el nuevo audio y que la correlación muestra `2 de 2`.
- [ ] Simular fallo de red durante el bloque 4 de un episodio largo. Confirmar que el reintento comienza en el bloque guardado y no elimina los tres sprites anteriores.
- [ ] Detener el worker durante más de dos minutos y reiniciarlo. Confirmar que el Admin muestra “worker no disponible” y luego transición a `RUNNING` cuando el nuevo lease se toma.
- [ ] Navegar entre Dashboard, Películas y Series mientras los jobs corren. Confirmar que el dock conserva el estado y que no se multiplican las peticiones.
- [ ] Verificar que una fuente cambiada crea nueva revisión de asset, que la portada/sprite anterior no aparece en el nuevo manifiesto y que no se modifica ninguna marca manual.
- [ ] Revisar logs estructurados por `operation_id`, `job_id`, `entity_id`, `stage`, duración, intento y código de error; nunca por URL plana.

## Verification commands

Ejecutar desde la raíz del proyecto después de implementar cada fase:

```bash
cd backend && go test ./...
cd ../admin && npm test -- --run
cd ../admin && npm run build
cd .. && git diff --check
```

Para pruebas manuales del stream:

```bash
curl -N -H "Authorization: Bearer <token-admin>" \
  "http://localhost:8088/v1/admin/processing/stream"
```

Resultado esperado: snapshot inicial, eventos `processing.updated` o heartbeat, reconexión del cliente aproximadamente cada 25 segundos y ningún secreto en el payload.

## Definition of Done

- El Admin muestra en un dock persistente qué trabajos están en cola, cuál está activo, etapa, progreso real, episodios/bloques procesados, ETA, errores y disponibilidad del worker.
- Cambiar de sección, serie o temporada no elimina ni duplica el seguimiento; existe un único stream o un único polling de fallback.
- Un episodio de más de una hora no se reclama de nuevo a los 45 minutos y puede continuar después de un reinicio desde su checkpoint.
- La generación de previews usa bloques y progreso FFmpeg real; no lanza un proceso separado por cada frame de 10 segundos.
- Un episodio único se analiza inmediatamente con resultado conservador para revisión; no queda indefinidamente en espera de un segundo episodio.
- Una temporada con varios episodios reutiliza análisis anteriores, compara cabeceras para intros y colas reales para créditos, y continúa aunque un episodio falle.
- Los créditos de un episodio largo se calculan sobre su final real y quedan separados de la confianza/estado de intro.
- Los resultados manuales se conservan siempre; la automatización solo aplica detecciones con confianza y reglas explícitas.
- Las acciones de “Preparar para TV”, “Detectar intros” y “Reintentar” responden `202` rápido con `operation_id`; el progreso ocurre en segundo plano y es observable.
- Pasan las pruebas Go, Admin, build TypeScript y `git diff --check`; el reproductor TV no ha sido rediseñado ni alterado.
