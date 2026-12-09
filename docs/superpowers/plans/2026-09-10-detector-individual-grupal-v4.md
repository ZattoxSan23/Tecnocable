# Detección individual y grupal de intros y créditos V4 Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (- [ ]) syntax for tracking.

**Goal:** Construir un pipeline de análisis de medios individual y grupal que detecte intros, créditos y post-créditos de películas y series con evidencia de audio, imagen, escenas y texto; que funcione desde un solo episodio hasta temporadas completas; que sea idempotente, observable y seguro para el reproductor.

**Architecture:** Individual-first + consenso grupal. Cada episodio se analiza de forma independiente y guarda sus candidatos. Cuando hay dos o más episodios válidos, un segundo análisis compara huellas entre episodios sin elegir un episodio base. El consenso puede elevar o bajar la confianza, pero nunca borra un resultado individual ni modifica segmentos manuales sin confirmación.

**Tech Stack:** Go, PostgreSQL, FFmpeg/ffprobe, Chromaprint/fpcalc, análisis de frames, API HTTP/SSE, React/Vite para Admin y Kotlin/Media3 para el cliente TV.

## Global Constraints

- [ ] No tocar el diseño visual ya aprobado del reproductor salvo los cambios de lógica indicados en este plan.
- [ ] No autoaplicar una detección de baja confianza. En caso dudoso se guarda una sugerencia visible para confirmación.
- [ ] Preservar siempre segmentos MANUAL + CONFIRMED.
- [ ] El servidor solo enviará al cliente segmentos AUTOMATIC + DETECTED o MANUAL + CONFIRMED.
- [ ] Películas y canales no deben mostrar controles de temporada, episodios ni “ver temporada”.
- [ ] Una serie con un episodio debe recibir análisis individual; con dos o más debe recibir análisis individual más consenso.
- [ ] Reintentar un análisis no debe duplicar trabajos, candidatos, artefactos ni eventos.
- [ ] El procesamiento pesado no debe ejecutarse dentro del request HTTP ni bloquear el API, Admin o reproductor.
- [ ] La meta de precisión automática será mínimo 99% en un conjunto calibrado; no se prometerá 99% para cualquier archivo arbitrario sin datos de entrenamiento y revisión.

---

## 1. Cerrar el diagnóstico y establecer el contrato de datos

**Archivos:**

- backend/internal/admin/domain/intro_detection.go
- backend/internal/admin/domain/detection_decision.go
- backend/internal/admin/domain/segment_candidates.go
- backend/internal/admin/domain/segment_map.go

- [ ] Agregar los alcances INDIVIDUAL, SEASON_CONSENSUS y FINAL_DECISION.
- [ ] Definir los tipos de segmento INTRO, CREDITS y POST_CREDITS.
- [ ] Definir estados explícitos: QUEUED, ANALYZING_INDIVIDUAL, ANALYZING_GROUP, CANDIDATE_READY, REVIEW_REQUIRED, AUTO_APPLIED, NOT_FOUND, FAILED y CANCELLED.
- [ ] Definir un candidato con episodio, tipo, inicio, fin, duración, confianza, cobertura, scores de audio, visual, escena, OCR y posición, alcance, versión de algoritmo y motivo legible.
- [ ] Definir una decisión separada del candidato. Un candidato puede existir sin estar aplicado.
- [ ] Definir que el candidato grupal incluya los episodios que lo soportan y los episodios válidos que fueron comparados.
- [ ] Definir tolerancias: inicio recomendado ±2 segundos y fin recomendado ±3 segundos; guardar también el rango bruto detectado.
- [ ] Definir reglas de orden y solapamiento: intro antes de créditos, créditos antes de post-créditos, nunca permitir segmentos fuera de la duración.
- [ ] Definir la política: un episodio solo produce REVIEW_REQUIRED como máximo; dos episodios producen consenso informativo y normalmente REVIEW_REQUIRED; tres o más episodios pueden autoaplicar únicamente si cumplen las condiciones de calibración.
- [ ] Eliminar decisiones implícitas basadas solo en un valor numérico de confianza.

**Pruebas antes de implementar:**

- [ ] Test unitario: episodio de 50 minutos con intro en minuto 5.
- [ ] Test unitario: episodio con intro en minuto 0.
- [ ] Test unitario: créditos finales con escena post-créditos.
- [ ] Test unitario: un episodio sin patrón repetido queda en revisión y no se elimina su estado anterior.
- [ ] Test unitario: dos candidatos compatibles generan consenso; dos candidatos incompatibles generan revisión.
- [ ] Test unitario: un resultado manual confirmado nunca es reemplazado.

---

## 2. Persistir ejecuciones, evidencias y candidatos sin perder historial

**Archivo nuevo:**

- backend/migrations/000018_detection_pipeline_v4.sql

**Archivos a adaptar:**

- backend/internal/admin/adapters/postgres/repository.go
- backend/internal/admin/application/service.go

- [ ] Crear detection_runs con id, season_id, scope, algorithm_version, status, total_episodes, completed_episodes, current_episode_id, stage, progress, message, error_message, created_at, started_at, finished_at y cancel_requested_at.
- [ ] Crear episode_analysis_artifacts con episode_id, source_fingerprint, duration_seconds, audio_fingerprint_uri, visual_fingerprint_uri, scene_fingerprint_uri, text_fingerprint_uri, analyzer_version, status, error_message y timestamps.
- [ ] Crear detection_candidates con run_id, episode_id nullable, kind, scope, start_seconds, end_seconds, raw_start_seconds, raw_end_seconds, scores, support_count, compared_count, decision, reason, algorithm_version y timestamps.
- [ ] Crear índices por season_id, run_id, episode_id, kind y decision.
- [ ] Agregar restricciones para rangos válidos, scores entre 0 y 1, y decisiones válidas.
- [ ] Usar una clave idempotente por episode_id + source_fingerprint + analyzer_version + kind + scope.
- [ ] Mantener evidencias de ejecuciones anteriores para auditoría, pero marcar como obsoletas las que pertenezcan a una fuente cuyo fingerprint cambió.
- [ ] Nunca borrar una detección manual. Las detecciones automáticas antiguas se reemplazan solo dentro de una nueva versión y quedan auditables.
- [ ] Implementar consultas para obtener el estado de una ejecución, candidatos por episodio y resumen por temporada.
- [ ] Agregar transacciones para que el estado de la ejecución, el candidato y el progreso no queden desincronizados.
- [ ] Agregar migración reversible solo si el sistema de migraciones del proyecto lo exige; no eliminar datos de producción.

**Pruebas:**

- [ ] Migración limpia desde la versión actual.
- [ ] Migración ejecutada dos veces sin duplicar tablas o índices.
- [ ] Reintento de la misma fuente reutiliza el artefacto.
- [ ] Cambio de URL, duración o ETag crea una nueva versión de artefacto.
- [ ] Guardar un candidato no altera intro_start_seconds ni credits_start_seconds hasta la decisión final.

---

## 3. Separar el análisis pesado del API y crear caché de medios

**Archivos nuevos:**

- backend/internal/admin/application/media_analysis.go
- backend/internal/admin/application/media_analyzer.go
- backend/cmd/media-analyzer/main.go

**Archivos a adaptar:**

- backend/internal/admin/application/intro_worker.go
- backend/internal/platform/config/config.go
- deploy/compose.yaml
- deploy/Dockerfile o el Dockerfile que construya el servicio backend

- [ ] Crear una interfaz MediaAnalyzer que reciba una fuente y un perfil de análisis y devuelva artefactos reutilizables.
- [ ] Descargar o leer la fuente de forma controlada, comprobando Content-Length, ETag y Last-Modified cuando existan.
- [ ] Generar un fingerprint con URL, tamaño, duración, ETag/Last-Modified y hash parcial; usar SHA-256 completo solo cuando el origen lo permita sin coste excesivo.
- [ ] Guardar artefactos en almacenamiento temporal persistente con retención configurable, no en memoria del API.
- [ ] Reutilizar ffprobe una sola vez por fuente para duración, streams, codec, FPS y sample rate.
- [ ] Hacer una pasada de audio y una pasada de vídeo por episodio; no lanzar un proceso FFmpeg por cada segundo.
- [ ] Limitar concurrencia por defecto a 1 episodio por worker para no saturar CPU, disco, red ni el emulador.
- [ ] Separar la cola de detección de la cola de captura de posters y fotogramas.
- [ ] Añadir timeout por episodio, cancelación cooperativa y limpieza de temporales al terminar.
- [ ] Si la fuente no soporta Range, hacer una descarga secuencial al staging y analizar localmente; reportar la limitación, no repetir infinitamente requests.
- [ ] Si hay error de red, permitir reintentos con backoff 5s, 15s y 45s; después marcar FAILED con causa.
- [ ] Crear un servicio de proceso separado en Compose. El API solo crea la ejecución, consulta estado y confirma resultados.
- [ ] No aumentar la resolución de vídeo para analizar. Usar frames reducidos y audio mono cuando sea suficiente.
- [ ] Aplicar límite de espacio y política de limpieza para que una temporada larga no llene el disco.

**Configuración:**

- DETECTION_V4_ENABLED=true
- DETECTION_V4_AUTO_APPLY_ENABLED=false
- DETECTION_V4_ANALYZER_CONCURRENCY=1
- DETECTION_V4_ANALYZER_TIMEOUT=2h
- DETECTION_V4_ARTIFACT_RETENTION=30d
- DETECTION_V4_AUDIO_STEP_SECONDS=1
- DETECTION_V4_VIDEO_STEP_SECONDS=1

**Pruebas:**

- [ ] Un análisis concurrente no supera el límite configurado.
- [ ] Cancelar un run termina FFmpeg y libera temporales.
- [ ] Un episodio ya cacheado no vuelve a descargar ni a ejecutar extracción completa.
- [ ] El analizador no bloquea respuestas de Admin, catálogo ni reproducción.
- [ ] Un archivo largo de una hora puede analizarse sin acumular todos los frames en RAM.

---

## 4. Implementar la detección individual por episodio

**Archivos:**

- backend/internal/admin/application/intro_worker.go
- backend/internal/admin/domain/segment_candidates.go
- backend/internal/admin/adapters/intro/chromaprint.go
- backend/internal/admin/adapters/intro/visual.go

- [ ] Analizar la línea de tiempo completa con muestreo adaptativo, no solo los primeros y últimos 720 segundos.
- [ ] Usar una pasada gruesa de bajo coste para localizar cambios y una pasada fina solo alrededor de candidatos.
- [ ] Detectar intro con combinación de audio fingerprint, similitud visual, cambio de escena, continuidad de imagen, OCR y posición temporal.
- [ ] Detectar créditos con densidad de texto, rolling credits, cambio visual de escena, reducción de diálogo, variación de audio y posición cercana al final.
- [ ] Detectar y clasificar por separado el bloque POST_CREDITS.
- [ ] Evaluar aperturas tardías, intros después del resumen, cold open y episodios con intro diferente.
- [ ] No asumir que la intro tiene la misma duración en todos los episodios.
- [ ] Devolver varios candidatos ordenados, no solo el primero.
- [ ] Rechazar falsos positivos de recap, tráiler, pantalla negra, pausas, anuncios, logos de canal y escenas repetidas breves.
- [ ] Guardar por qué cada señal votó a favor o en contra.
- [ ] Usar pesos iniciales calibrables: intro audio 0.35, visual 0.25, escena 0.20, OCR 0.10, posición 0.10.
- [ ] Usar pesos iniciales calibrables: créditos OCR 0.30, movimiento 0.25, audio 0.20, escena 0.15, posición 0.10.
- [ ] Requerir evidencia mínima de dos señales independientes para mostrar una sugerencia.
- [ ] En un solo episodio no aplicar automáticamente: guardar el mejor candidato como REVIEW_REQUIRED si supera el umbral de revisión; si no, NOT_FOUND.
- [ ] Si hay un candidato plausible pero con evidencia incompleta, mostrar “requiere revisión” y no inventar tiempos.

**Pruebas con fixtures:**

- [ ] Episodio de 10 minutos.
- [ ] Episodio de 50–60 minutos con intro en minuto 5.
- [ ] Episodio con intro variable.
- [ ] Episodio con resumen inicial y luego intro.
- [ ] Episodio sin intro.
- [ ] Episodio con créditos largos, créditos sobre escenas y post-créditos.
- [ ] Película y canal: detección posible, pero sin lógica de temporada.
- [ ] Fixture con Range HTTP no soportado.
- [ ] Verificar que los resultados no dependan del orden de los frames.

---

## 5. Implementar el consenso grupal sin usar un episodio base

**Archivo nuevo:**

- backend/internal/admin/application/season_consensus.go

**Archivos a adaptar:**

- backend/internal/admin/domain/segment_candidates.go
- backend/internal/admin/application/intro_worker.go

- [ ] Ejecutar consenso únicamente sobre episodios con artefactos válidos y misma temporada.
- [ ] Comparar huellas de audio entre todos los episodios mediante similitud pair-to-pair y mediana; no elegir el episodio 1 como baseline.
- [ ] Comparar visuales usando hashes perceptuales normalizados y mediana de similitud; excluir un episodio outlier del centro si la evidencia lo justifica, sin ocultarlo.
- [ ] Alinear candidatos por inicio relativo y duración aproximada, permitiendo variaciones de edición.
- [ ] Calcular support_count, compared_count, cobertura y dispersión temporal.
- [ ] Considerar consenso fuerte solo si al menos 3 episodios apoyan el patrón y la cobertura es 100% de los episodios válidos, salvo episodios explícitamente marcados como especiales.
- [ ] Con 2 episodios: crear consenso, pero dejar REVIEW_REQUIRED salvo que el conjunto calibrado autorice una excepción muy controlada.
- [ ] Con 3 episodios: permitir AUTO_APPLIED solo con confianza >= 0.99, cobertura 1.0, dispersión dentro de tolerancia, audio >= 0.985 y visual >= 0.90.
- [ ] Si 2 de 3 coinciden y uno es diferente, guardar el consenso de 2/3 como sugerencia y dejar el episodio outlier con su resultado individual.
- [ ] Si los 3 difieren, no forzar un resultado grupal; conservar resultados individuales.
- [ ] Fusionar ventanas contiguas antes de calcular duración para evitar intros fragmentadas.
- [ ] Ejecutar la misma lógica para créditos y post-créditos, permitiendo que estos últimos no sean obligatorios para habilitar “siguiente episodio”.
- [ ] Nunca asumir que todos los episodios de una temporada comparten intro o créditos.

**Pruebas:**

- [ ] Tres episodios con intro idéntica y créditos idénticos: consenso fuerte.
- [ ] Tres episodios con intro desplazada ±10 segundos: consenso correcto.
- [ ] Dos episodios idénticos y uno con intro distinta: consenso 2/3 y outlier individual.
- [ ] Tres episodios con tres intros distintas: no forzar consenso.
- [ ] Un episodio especial sin intro: no penalizar el patrón principal.
- [ ] Créditos con distinta duración pero mismo inicio aproximado.
- [ ] Episodio post-créditos: no mezclarlo con créditos principales.

---

## 6. Hacer el pipeline incremental para 1, 2 y 3 episodios

**Archivos:**

- backend/internal/admin/application/intro_worker.go
- backend/internal/admin/application/service.go
- backend/internal/admin/adapters/postgres/repository.go

- [ ] Al validar una fuente, crear o actualizar el análisis individual de ese episodio.
- [ ] Si el episodio ya tiene portada, no reemplazarla; la captura de fotogramas debe ser una tarea independiente.
- [ ] Con el primer episodio, finalizar el alcance individual y publicar progreso completo de ese episodio.
- [ ] Con el segundo episodio válido, reutilizar el artefacto del primero y ejecutar consenso entre ambos.
- [ ] Con el tercero o siguientes, recalcular solo el consenso afectado; no volver a extraer medios que no cambiaron.
- [ ] Si cambia la URL, duración, ETag o fingerprint, invalidar solo ese episodio y el consenso dependiente.
- [ ] Si se pulsa Retry, reanudar desde el último artefacto válido; ofrecer “forzar recaptura” separado.
- [ ] Mantener resultado individual aunque el consenso posterior sea NOT_FOUND.
- [ ] Mostrar en Admin: “individual listo”, “comparando temporada”, “consenso listo” y “requiere confirmación”.
- [ ] No mostrar “completado” hasta que termine el episodio individual; no dejar una cola silenciosa.
- [ ] Evitar dos workers analizando la misma temporada mediante lock por season_id.
- [ ] Si el usuario agrega episodios durante un run, incorporar el nuevo episodio en una ejecución incremental segura.

**Casos de aceptación:**

- [ ] 1 episodio: se analiza y queda candidato individual.
- [ ] 2 episodios: ambos individuales más consenso.
- [ ] 3 episodios: tres individuales más consenso global.
- [ ] Reintento: mismo resultado sin duplicados.
- [ ] Fuente caída: estado FAILED visible con acción Retry.
- [ ] Episodio lento: progreso cambia por muestra sin congelar la interfaz.

---

## 7. API y Admin con progreso real y revisión profesional

**Archivos:**

- backend/internal/admin/adapters/http/*
- admin/src/main.tsx
- admin/src/styles.css

**Endpoints:**

- [ ] POST /v1/admin/seasons/{season_id}/detection-runs
- [ ] GET /v1/admin/seasons/{season_id}/detection-runs/{run_id}
- [ ] GET /v1/admin/seasons/{season_id}/detection-runs/{run_id}/events
- [ ] GET /v1/admin/episodes/{episode_id}/detection-candidates
- [ ] POST /v1/admin/episodes/{episode_id}/detection-candidates/{candidate_id}/confirm
- [ ] POST /v1/admin/seasons/{season_id}/detection-runs/{run_id}/cancel

- [ ] Exponer progreso por etapa: STAGING, PROBE, AUDIO, VIDEO, INDIVIDUAL_DECISION, GROUP_CONSENSUS, PERSISTENCE y COMPLETED.
- [ ] Exponer completed_episodes, total_episodes, episodio actual, muestra actual, porcentaje de episodio, porcentaje total, velocidad y ETA estimada.
- [ ] Emitir eventos SSE con heartbeat cada 15 segundos y reconexión desde Last-Event-ID.
- [ ] Mantener polling de 2 segundos como fallback si SSE falla.
- [ ] No actualizar el DOM completo en cada evento; actualizar solo el panel y las filas afectadas.
- [ ] Mostrar check inmediato cuando la portada existente se conserva o cuando se detecta una nueva.
- [ ] Mostrar por episodio dos líneas claras: resultado individual y resultado grupal.
- [ ] Mostrar evidencia resumida: inicio/fin sugeridos, confianza, señales, episodios que apoyan y motivo de revisión.
- [ ] Añadir botones separados “Confirmar intro”, “Confirmar créditos”, “Descartar candidato” y “Reanalizar episodio”.
- [ ] Confirmar explícitamente antes de modificar tiempos existentes.
- [ ] Mantener el diseño actual del reproductor sin rediseñarlo desde Admin.
- [ ] Probar desconexión, reconexión, run terminado durante la navegación y dos pestañas abiertas.

---

## 8. Mantener el reproductor seguro, fluido y específico por tipo de contenido

**Archivos:**

- backend/internal/catalog/adapters/http/series_handler.go
- backend/internal/catalog/domain/series.go
- app/src/main/java/com/tecnocable/go/ui/player/PlayerScreen.kt
- app/src/main/java/com/tecnocable/go/data/RemoteSeriesRepository.kt
- app/src/test/* o el directorio de tests existente

- [ ] Conservar el gate del backend: solo enviar segmentos verificados.
- [ ] Crear PlaybackMarkerPolicy.kt para centralizar intro, créditos, post-créditos y reglas por MOVIE, SERIES y CHANNEL.
- [ ] Sustituir el polling permanente de 500 ms por callbacks del player más un ticker solo cuando exista un marcador activo.
- [ ] No buscar ni cargar metadatos de temporada para películas o canales.
- [ ] “Siguiente episodio” debe activarse con créditos verificados o al finalizar el video; nunca por un timestamp no confirmado.
- [ ] La pantalla de regreso debe mostrar únicamente las acciones válidas para el tipo de contenido.
- [ ] No cargar imágenes de episodios fuera del viewport; usar caché y tamaños reducidos.
- [ ] Evitar recomposición completa del reproductor cuando cambia el progreso.
- [ ] No cambiar controles, colores, padding ni composición visual aprobada, excepto corregir estados funcionales.
- [ ] Tests: marker oculto si no está verificado, skip intro solo en rango válido, siguiente episodio correcto, película sin temporada y canal sin temporada.

---

## 9. Calibración para acercarse al 99% sin falsos positivos

**Archivos nuevos:**

- backend/internal/admin/domain/detection_metrics.go
- backend/internal/admin/application/detection_calibration.go
- docs/detection-v4-calibration.md

- [ ] Crear dataset etiquetado con al menos 100 episodios y 20 series, incluyendo animación, drama, comedia, anime, reality, episodios cortos, episodios de una hora, especiales y películas.
- [ ] Etiquetar inicio y fin de intro, créditos y post-créditos con las tolerancias acordadas.
- [ ] Medir precision, recall, cobertura, error medio de inicio, error medio de fin y falsos positivos por señal.
- [ ] Separar entrenamiento/calibración y validación; no calibrar y medir sobre los mismos archivos.
- [ ] Ajustar pesos y umbrales usando resultados reales, no intuición.
- [ ] Autoaplicar solo si la precisión validada sea >= 99% y la cobertura >= 90%; si no, usar REVIEW_REQUIRED.
- [ ] Registrar versión del algoritmo, configuración y métricas de cada run.
- [ ] Crear casos de regresión para cada falso positivo encontrado.
- [ ] Mantener AUTO_APPLY_ENABLED=false hasta que el dataset cumpla las métricas.
- [ ] Permitir activar autoaplicación por temporada o tipo de contenido durante una fase piloto.

---

## 10. Despliegue y verificación punto a punto

**Archivos a actualizar:**

- deploy/compose.yaml
- .env.example o archivo de configuración documentado
- docs/detection-v4-calibration.md

- [ ] Aplicar migración 000018 en un entorno de prueba.
- [ ] Construir y levantar API, Admin y media-analyzer.
- [ ] Verificar que el worker antiguo no procese el mismo tipo de run V4.
- [ ] Ejecutar pruebas backend: go test ./...
- [ ] Construir Admin: npm run build.
- [ ] Ejecutar tests del cliente: ./gradlew :app:testMockDebugUnitTest.
- [ ] Ejecutar git diff --check.
- [ ] Probar una temporada con un episodio.
- [ ] Probar una temporada con dos episodios.
- [ ] Probar la temporada de tres episodios de Miércoles/Merlina y verificar resultados individuales y grupales separados.
- [ ] Confirmar que la portada existente permanece intacta al validar fuente y al reintentar.
- [ ] Confirmar que la portada nueva se marca inmediatamente y que su captura no bloquea el análisis.
- [ ] Simular fuente lenta, Range no soportado, desconexión y cancelación.
- [ ] Verificar consumo de CPU, RAM, disco y cantidad de procesos FFmpeg.
- [ ] Verificar reproducción de vídeo y audio mientras el analizador trabaja en segundo plano.
- [ ] Revisar logs para asegurar que no haya requests infinitos, fugas de temporales ni duplicación de candidatos.

## Criterio final de éxito

- [ ] Cada episodio tiene resultado individual auditable.
- [ ] La temporada tiene consenso cuando hay al menos dos episodios, sin usar un episodio base.
- [ ] Tres episodios similares producen un candidato grupal fuerte; episodios distintos conservan su resultado individual.
- [ ] Un solo episodio no queda “sin análisis”: queda detectado individualmente o marcado claramente para revisión.
- [ ] Intro, créditos y post-créditos se diferencian.
- [ ] Ninguna decisión dudosa modifica automáticamente el reproductor.
- [ ] El Admin muestra actividad real en tiempo real y permite confirmar o descartar.
- [ ] La portada existente nunca se reemplaza accidentalmente.
- [ ] El reproductor no se ralentiza ni cambia su diseño aprobado por causa del análisis.
- [ ] Los tests, la calibración y la prueba con medios reales pasan antes de activar autoaplicación.

