# Corrección de T2, Continuar viendo y preparación visible Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Hacer que los MP4 de temporadas (incluida T2) se preparen y reproduzcan de forma fiable, mostrar en el Admin el estado real de validación/preparación, conservar portadas existentes con confirmación inmediata, y mostrar una sola tarjeta de cada serie en “Continuar viendo”: el último episodio reanudable visto.

**Architecture:** Separar tres responsabilidades. El servidor de medios debe satisfacer `Range` y solicitudes concurrentes; el worker debe leer el vídeo una vez para generar los sprites y mantener un estado persistente con lease/heartbeat; el Admin consume ese estado con stream SSE autenticado y sondeo de recuperación. “Continuar viendo” se resuelve en un endpoint de lectura específico, agrupado por serie en SQL, sin alterar el historial crudo de progreso por episodio.

**Tech Stack:** Go + pgx/PostgreSQL + Goose, FFmpeg/FFprobe, Nginx estático, HTTP SSE, React/TypeScript, Kotlin/Compose TV, JUnit/Go tests.

## Global Constraints

- No volver a usar `python3 -m http.server` para servir MP4 de TV. Debe responder `206 Partial Content`, `Accept-Ranges: bytes` y admitir varias solicitudes simultáneas.
- La fuente HTTP MP4 sólo se marca `VALID` si la prueba de rango es apta para búsqueda. Un `200 OK` a `Range: bytes=0-1023` no es suficiente.
- Una preparación nunca sobrescribe `artwork_url`, `poster_url` ni `thumbnail_url` existentes. “Portada conservada” es una confirmación inmediata, no un trabajo de captura ficticio.
- La fuente de verdad del progreso es PostgreSQL. El stream acelera la UI; una reconexión siempre rehidrata desde API.
- No reintroducir una llamada FFmpeg por cada 10 segundos de vídeo. Para el MP4 actual (3 620 s) eso son ~362 conexiones/decodificaciones y es precisamente la saturación observada.
- El endpoint actual de progreso crudo se mantiene compatible. La nueva rail de cliente usa un endpoint de resumen dedicado.

## Diagnóstico confirmado

1. `http://192.168.1.108:8081/MRLNAS02E01.mp4` devuelve `HTTP/1.0 200 OK` incluso al pedir `Range: bytes=0-1023`; declara un MP4 de 1 676 058 395 bytes y no devuelve `Content-Range`.
2. `local-media` registra decenas de `GET ... 200` consecutivos para el mismo archivo. `preview.go` hoy ejecuta una captura FFmpeg individual por cada intervalo de 10 s, por lo que T2 solicita aproximadamente 362 fotogramas.
3. El log del API confirma ambos efectos: `SCRUB_PREVIEW` falla con `incomplete preview frames: got 0 want 362` y `ARTWORK_CAPTURE` vence al abrir la URL LAN con FFmpeg. El `ConnectionResetError` de Python es el servidor intentando continuar una transferencia completa después de que el cliente/FFmpeg cerró la conexión; no es prueba de que el archivo esté corrupto.
4. El validador actual considera válido cualquier `2xx` de un MP4; por ello aprueba una fuente que después no soporta búsqueda ni extracción eficiente.
5. `GET /v1/progress/{profile}` devuelve cada episodio como fila independiente y `HomeViewModel` deduplica sólo por `episode.id`. T1:E1 y T2:E1 tienen IDs distintos, de modo que aparecen ambas tarjetas.
6. El Admin consulta cada fila cada segundo, oculta cualquier error (`catch {}`), no tiene estado de worker/lease y el contrato de progreso enriquecido aún no se persiste ni expone. Por eso “En cola” puede parecer congelado.

---

### Task 1: Reemplazar el servidor de medios y bloquear fuentes MP4 sin Range

**Files:**
- Create: `deploy/nginx/local-media.conf`
- Modify: `deploy/compose.yaml`
- Modify: `backend/internal/admin/adapters/source/validator.go`
- Modify: `backend/internal/admin/adapters/source/validator_test.go`
- Create: `backend/internal/admin/adapters/source/validator_range_test.go`
- Modify: `backend/internal/admin/application/service.go`
- Modify: `backend/internal/admin/adapters/http/handler.go`
- Modify: `backend/api/openapi.yaml`

- [ ] Sustituir el servicio `local-media` basado en Python por Nginx, manteniendo la exposición `:8081`, con `/home/zattoxsan/Descargas` montado en sólo lectura. Configurar `listen 8081`, `sendfile on`, `tcp_nopush on`, `aio threads`, `accept_ranges on` y `types { video/mp4 mp4; }`. No almacenar ni transcodificar medios en Nginx.
- [ ] Antes de modificar la aplicación, añadir pruebas HTTP con `httptest`: MP4 con respuesta `206` + `Content-Range` válido debe ser `VALID`; respuesta `200` a una petición Range debe producir `INVALID` con código seguro `RANGE_UNSUPPORTED`; HLS sigue validando el prefijo `#EXTM3U`.
- [ ] Cambiar `Validator.probe` para MP4: solicitar sólo `bytes=0-1023`, exigir `206`, verificar `Content-Range: bytes 0-1023/<total>` (o un rango menor válido si el fichero es menor), leer como máximo 1 KiB y cerrar el cuerpo. Registrar por intento `route` (`LOCAL_MEDIA` u `ORIGIN`), `http_status`, `range_supported`, `elapsed_ms` y `safe_code`; nunca devolver URL, host interno ni salida de FFmpeg al navegador.
- [ ] Mantener los candidatos `local-media` y origen, pero informar cuál falló. Si `local-media` falla por archivo ausente o Range inválido, intentar el origen una única vez; no iniciar el procesamiento pesado si ninguno pasa. La UI debe poder decir “el servidor de medios no permite adelantar” en lugar de quedar en cola.
- [ ] Extender `SourceValidation` y la respuesta HTTP con `code`, `message` y `attempts`. Para `RANGE_UNSUPPORTED`, el mensaje es: “La fuente responde al video completo y no permite adelantar por bytes. Configura un servidor con Range.” Para timeout: “El servidor no respondió a tiempo desde el API.”
- [ ] Conservar la ruta síncrona sólo para compatibilidad/API; la UI nueva usará la operación persistente de Task 3. Ambos caminos deben reutilizar el mismo validador y el mismo resultado seguro.
- [ ] Verificar manualmente, desde host y contenedor API, que `curl --range 0-1023` contra T2 responde `206`, `Accept-Ranges: bytes`, `Content-Length: 1024` y `Content-Range`; luego ejecutar `ffprobe` con timeout sobre el alias `local-media`.

### Task 2: Reducir la preparación de fotogramas a una lectura continua y hacerla observable

**Files:**
- Modify: `backend/internal/admin/adapters/thumbnail/preview.go`
- Modify: `backend/internal/admin/adapters/thumbnail/preview_test.go`
- Modify: `backend/internal/admin/adapters/thumbnail/capture.go`
- Modify: `backend/internal/admin/application/media_processing.go`
- Modify: `backend/internal/platform/config/config.go`
- Modify: `backend/internal/platform/config/config_test.go`

- [ ] Crear primero una prueba que pruebe el parser de `-progress pipe:1`: `out_time_ms` se transforma en segundos procesados, porcentaje no retrocede, `units_completed` se deriva de `processed_seconds / 10`, y el evento final llega a 100 %.
- [ ] Hacer que `CapturePreviewWithProgress` use por defecto una sola invocación de FFmpeg con `fps=1/10`, salida `frame-%06d.jpg` y `-progress pipe:1`; leer stdout línea a línea y enviar `ProcessingProgress` con `processed_seconds`, `total_seconds`, `units_completed`, `units_total`, etapa `GENERATING_PREVIEWS` y ETA calculada de una media móvil. Mantener stderr limitado para diagnóstico interno.
- [ ] Eliminar `fillMissingPreviewFrames` como camino normal de MP4 remoto. Si se conserva un fallback para un caso excepcional, limitarlo a una sola reintento puntual y nunca a un bucle de cientos de procesos. Las imágenes negras se corrigen al componer sprites copiando el frame útil vecino, sin abrir nuevamente la fuente.
- [ ] Probar duración una vez mediante FFprobe sobre el candidato que pasó validación. Guardar en el job la revisión/huella de fuente y duración para que una reanudación no vuelva a probar múltiples orígenes.
- [ ] Ajustar los timeouts: conexión/lectura FFmpeg acotadas por operación, pero timeout global proporcional a duración y con heartbeat. Un episodio largo no se reclama de nuevo a los 45 minutos mientras el proceso informe progreso.
- [ ] Cambiar errores seguros: `RANGE_UNSUPPORTED`, `SOURCE_TIMEOUT`, `SOURCE_UNREACHABLE`, `NO_VIDEO_STREAM`, `PREVIEW_INCOMPLETE`; no sugerir “pulsa de nuevo” si la infraestructura sigue siendo incompatible.
- [ ] Añadir prueba de integración con un fixture MP4 corto servido con Range: genera frames, sprites y VTT; prueba negativa con servidor que siempre devuelve `200` al Range y verifica que el worker no se inicia.

### Task 3: Persistir operación, heartbeat y progreso real de validación/preparación

**Files:**
- Create: `backend/migrations/000014_processing_operations_realtime.sql`
- Modify: `backend/internal/admin/application/processing.go`
- Modify: `backend/internal/admin/application/processing_events.go`
- Modify: `backend/internal/admin/application/media_processing.go`
- Modify: `backend/internal/admin/application/service.go`
- Modify: `backend/internal/admin/adapters/postgres/repository.go`
- Modify: `backend/internal/admin/adapters/http/handler.go`
- Modify: `backend/cmd/api/main.go`
- Modify: `backend/api/openapi.yaml`
- Create: `backend/internal/admin/application/processing_realtime_test.go`
- Create: `backend/internal/admin/adapters/http/processing_events_test.go`

- [ ] Diseñar una migración aditiva para `media_processing_jobs`: `claim_token UUID`, `heartbeat_at`, `lease_expires_at`, `units_completed`, `units_total`, `processed_seconds`, `total_seconds`, `estimated_remaining_seconds`, `current_item`, `current_index`, `total_items`, `message`, `source_revision` y `checkpoint JSONB`. Añadir una tabla pequeña `processing_worker_heartbeats(worker_name, heartbeat_at, version)` para distinguir “en cola” de “worker apagado”.
- [ ] Añadir el job/operación `SOURCE_VALIDATION` con el mismo estado persistente, o una tabla de operaciones equivalente, sin mezclarlo semánticamente con `ARTWORK_CAPTURE`/`SCRUB_PREVIEW`. Estados visibles: `QUEUED`, `CHECKING_LOCAL_MEDIA`, `CHECKING_ORIGIN`, `CHECKING_RANGE`, `VALID`, `REJECTED`, `RUNNING`, `COMPLETED`, `FAILED`.
- [ ] Cambiar el claim a lease por token. `Claim` asigna token y vencimiento; cada actualización exige el token, incrementa `heartbeat_at` y extiende lease. Sólo se recupera un RUNNING cuyo `lease_expires_at` haya expirado, no un trabajo sano de 45 minutos. `Complete`/`Fail` también exigen token para impedir que un worker antiguo cierre un trabajo reclamado por otro.
- [ ] Registrar heartbeat del worker al arrancar y cada 10 s. Exponer `worker_state` (`HEALTHY`, `STALE`, `OFFLINE`) y `queue_position` en el resumen. Si no hay heartbeat reciente, la UI muestra “Worker de preparación detenido; no se está procesando nada”, no una barra interminable.
- [ ] Hacer que `Validate source` en el Admin cree y responda inmediatamente `202 { operation }`. El worker valida candidatos, persiste cada intento y, sólo si resulta válido, encola portada/fotogramas. Así la pantalla puede mostrar desde el primer instante “Comprobando servidor de medios…” y no parece bloqueada durante los timeouts.
- [ ] Al encolar preparación, consultar `ArtworkPresence` en la misma operación. Si hay portada de metadatos/IMDB o artwork existente, devolver y publicar `artwork_preserved: true`, marcar la línea “Portada existente conservada ✓” y encolar exclusivamente `SCRUB_PREVIEW`. Si no existe, mostrar “Portada: en cola” hasta que termine de verdad. Mantener `SetArtworkIfMissing` como segunda protección atómica contra carreras.
- [ ] Publicar eventos SSE autenticados en `GET /admin/processing/events`, con `id`, `event` y payload `ProcessingItem`; enviar heartbeat cada 15 s. El endpoint de snapshot `GET /admin/processing/summary` devuelve los trabajos activos, último evento, posición y salud del worker. Reconectar siempre rehidrata desde snapshot; el hub en memoria sólo optimiza latencia y no es fuente de verdad.
- [ ] Cubrir con pruebas: actualización con token inválido no modifica job; heartbeat evita reclaim; operación sin worker se reporta `OFFLINE`; validación con artwork existente no crea `ARTWORK_CAPTURE`; reconexión SSE seguida de snapshot no pierde el estado final.

### Task 4: Sustituir el estado ambiguo del Admin por un panel operativo en tiempo real

**Files:**
- Create: `admin/src/processing/types.ts`
- Create: `admin/src/processing/useProcessingFeed.ts`
- Create: `admin/src/processing/ProcessingDock.tsx`
- Modify: `admin/src/main.tsx`
- Modify: `admin/src/styles.css`
- Create: `admin/src/processing/ProcessingDock.test.tsx`

- [ ] Reemplazar `ProcessingStatus` local por un store/hook único de sesión. Consumir SSE mediante `fetch` streaming con cabecera Authorization, pues `EventSource` no permite ese header; reconectar con backoff 1/2/5/10 s y, al reconectar, pedir el snapshot. Mantener sondeo de seguridad cada 20 s sólo mientras haya trabajos activos.
- [ ] No ignorar fallos. El dock muestra una línea de conexión: punto verde “En tiempo real”, ámbar “Reconectando; último estado hace 12 s”, rojo “No se puede consultar preparación”. El contenido ya cargado permanece visible mientras se reintenta.
- [ ] Al pulsar Validar, insertar de inmediato una operación optimista `CHECKING_LOCAL_MEDIA` con barra indeterminada y texto “Validando desde el servidor…”. Al recibir eventos, reemplazarla por progreso real, intento actual y tiempo transcurrido. Nunca mostrar porcentajes inventados durante validación.
- [ ] Presentar cada título como dos filas compactas y claras: `Portada` y `Fotogramas para adelantar`. Cada fila muestra icono de estado, etapa humana, `n/total` o `mm:ss / total`, barra azul fina y ETA sólo cuando sea calculable. Portada preservada usa check verde y no barra. Error muestra el código seguro, la acción correcta (corregir fuente/Preparar de nuevo) y “ver detalle técnico” restringido a admins.
- [ ] Añadir un dock persistente en la parte inferior/derecha de Admin con los trabajos activos, contador y enlace al episodio/película. Así cambiar de temporada o navegar fuera del formulario no hace desaparecer la preparación de T2.
- [ ] Consolidar las dos reglas duplicadas de `.processing-status`. Usar superficie oscura `#08151e`, borde `#294654`, texto principal `#e8f5fb`, texto secundario existente y barra azul de 6 px. Respetar `prefers-reduced-motion`; el indicador de trabajo usa opacidad suave, sin spinner grande ni animaciones continuas.
- [ ] Probar con fake timers: carga snapshot, evento aumenta barra, desconexión muestra reconexión, respuesta `artwork_preserved` muestra el check de inmediato, y error de rango ofrece explicación sin quedarse en “En cola”.

### Task 5: Entregar “Continuar viendo” agrupado por serie y sin N+1 en TV

**Files:**
- Modify: `backend/internal/playback/domain/progress.go`
- Modify: `backend/internal/playback/application/progress.go`
- Modify: `backend/internal/playback/adapters/postgres/repository.go`
- Modify: `backend/internal/playback/adapters/http/progress_handler.go`
- Modify: `backend/internal/playback/adapters/http/progress_handler_test.go`
- Create: `backend/internal/playback/adapters/postgres/continue_watching_test.go`
- Modify: `backend/cmd/api/main.go`
- Modify: `backend/api/openapi.yaml`
- Modify: `app/src/main/java/com/tecnocable/go/data/remote/tv/TecnocableGoTvApi.kt`
- Modify: `app/src/main/java/com/tecnocable/go/data/remote/tv/TvRemoteDataSource.kt`
- Modify: `app/src/main/java/com/tecnocable/go/data/remote/tv/RemotePlaybackProgressRepository.kt`
- Modify: `app/src/main/java/com/tecnocable/go/domain/repository/PlaybackProgressRepository.kt`
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/home/HomeViewModel.kt`
- Create: `app/src/test/java/com/tecnocable/go/presentation/screens/home/HomeViewModelTest.kt`

- [ ] Mantener `GET /v1/progress/{profile_id}` como historial por contenido. Añadir `GET /v1/continue-watching/{profile_id}` cuyo contrato devuelva tarjetas listas para Home: tipo, `resume_content_id`, porcentaje/posición, título de película o serie, `series_id` opcional, número de temporada, número/título de episodio, artwork con fallback y `updated_at`.
- [ ] Implementar la consulta SQL en el repositorio de playback: películas no finalizadas se mantienen individuales; episodios no finalizados se unen a `episodes -> seasons -> series`, se ordenan por `playback_progress.updated_at DESC` y se elige `ROW_NUMBER() OVER (PARTITION BY series_id ORDER BY updated_at DESC, episode_id DESC) = 1`. El resultado se ordena de nuevo por actividad global descendente.
- [ ] Definir que “último” significa la última actividad no completada. Si T1:E1 se vio antes y T2:E1 después, se devuelve exclusivamente T2:E1. Si se vuelve a reproducir T1:E1 después, T1:E1 reemplaza T2:E1 de forma deliberada. Episodios completados (>=90 %) no aparecen.
- [ ] Exponer el título visual de serie y subtítulo inequívoco `T{season}:E{episode} · {título episodio}`. Usar miniatura del episodio; si no existe, usar backdrop/poster de la serie. Al seleccionar la tarjeta, abrir directamente `resume_content_id` como `EPISODE`, no la página inicial de serie.
- [ ] En Android, remplazar el bloque actual que pide `getEpisode()` una vez por cada progreso durante la carga de Home. Consumir el endpoint agregado, formar la rail directamente y añadir una deduplicación defensiva por `seriesId` para tolerar una respuesta antigua durante despliegue gradual.
- [ ] Añadir pruebas: dos episodios de temporadas diferentes de la misma serie producen una sola tarjeta; dos series producen dos; una película coexiste; episodio completado desaparece; la acción de la tarjeta conserva el ID del episodio más reciente. Comprobar además que Home no hace solicitudes N+1 de episodios para poblar esa rail.

### Task 6: Verificación de extremo a extremo y despliegue seguro

**Files:**
- Modify: `README.md`
- Modify: `deploy/compose.yaml`
- Create: `scripts/verify-tv-media-source.sh`

- [ ] Documentar las precondiciones de una fuente TV: MP4/HLS accesible desde API, soporte Range para MP4, duración/codec legibles por FFprobe y URL reproducible desde el dispositivo. Incluir el diagnóstico de `200` ante Range como incompatibilidad, no como reintento recomendado.
- [ ] Crear un script de sólo lectura que verifica URL desde host y desde `api`: cabeceras Range, FFprobe con timeout, resultado de validación, health del worker y trabajos activos. El script debe ocultar credenciales/tokens y terminar con un diagnóstico accionable.
- [ ] Ejecutar `go test ./...`, tests de Admin y `./gradlew testStagingDebugUnitTest`; ejecutar además el test de integración de fuentes con Nginx y el de SQL de agrupación.
- [ ] En entorno local, importar T2 con su URL, validar y observar: `SOURCE_VALIDATION` avanza, `Portada existente conservada ✓` aparece inmediatamente si aplica, `SCRUB_PREVIEW` avanza con tiempo/unidades y termina sin reintentos masivos. Verificar en el reproductor saltos adelante/atrás, audio y vídeo.
- [ ] En emulador TV, reproducir T1:E1 y luego T2:E1 de la misma serie. Regresar a Inicio y comprobar que existe una sola tarjeta, rotulada `T2:E1`, que reanuda T2:E1. Reproducir luego T1:E1 y comprobar el reemplazo por ser la última actividad.
- [ ] Antes de habilitarlo para todos, observar durante una hora: número de conexiones al servidor de medios, duración media de preparación, reintentos, trabajos con heartbeat vencido y errores por código. El criterio de salida es cero `RANGE_UNSUPPORTED` en fuentes aprobadas, cero duplicados por `series_id` y ningún RUNNING sano reclamado dos veces.

## Acceptance criteria

- La fuente de T2 no se aprueba si el servidor no permite Range; tras migrar a Nginx se valida y FFprobe/FFmpeg la alcanzan mediante `local-media`.
- Preparar un episodio largo abre una sola lectura FFmpeg principal, informa progreso real y no genera cientos de GET completos al servidor.
- El Admin diferencia validación, cola sana, worker detenido, ejecución, portada preservada y fallo accionable; ningún error de polling queda oculto.
- Una portada ya existente nunca se sobrescribe y el check se muestra al confirmar la operación de validación/preparación.
- “Continuar viendo” muestra un solo episodio por serie, siempre el no finalizado con `updated_at` más reciente, con temporada y episodio explícitos.
