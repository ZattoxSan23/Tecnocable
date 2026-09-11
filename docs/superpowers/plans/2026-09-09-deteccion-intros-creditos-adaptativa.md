# Detección adaptativa de intros y créditos Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Detectar de forma segura intros y créditos en series de cualquier duración y posición —incluidas intros tardías como la de Miércoles—, y activar “Saltar intro”/“Siguiente episodio” sólo cuando la evidencia alcance un umbral de precisión calibrada.

**Architecture:** Separar descubrimiento barato de candidatos, verificación precisa y decisión. El worker obtiene duración y huellas de segmentos distribuidos por todo el episodio; agrupa patrones repetidos entre episodios de una misma temporada; valida cada candidato con audio de alta resolución y señal visual. La base persiste evidencia, versión del algoritmo y confianza calibrada; la UI autoaplica únicamente detecciones de confianza muy alta y envía las demás a revisión.

**Tech Stack:** Go, FFmpeg/FFprobe, Chromaprint/fpcalc, PostgreSQL/Goose, React Admin, Kotlin/Media3 TV, pruebas Go/Kotlin y fixtures sintéticos de audio/vídeo.

## Global Constraints

- No asumir que una intro está al inicio: debe poder detectarse desde 0 s hasta `duración - zona_de_créditos`.
- No usar la regla actual de créditos al 88% como detección; si no hay evidencia, guardar `NOT_FOUND`, nunca activar “Siguiente episodio”.
- No sobrescribir una marca manual (`intro_detection_method='MANUAL'`) ni una corrección de créditos manual.
- Con uno o dos episodios nunca declarar automáticamente 99% de certeza por comparación de temporada; ofrecer sugerencia y revisión, o usar sólo reglas individuales conservadoras.
- “99%” será un objetivo de **precisión de autoaplicación calibrada**, no una promesa matemática: sólo se autoaplica si el límite inferior de precisión medido en un conjunto etiquetado es >= 99%; de lo contrario queda en `REVIEW` o `NOT_FOUND`.
- El detector siempre debe producir un resultado útil: `DETECTED`, la mejor sugerencia `REVIEW`, `INSUFFICIENT_EPISODES` o `NO_REPEATED_PATTERN`; nunca inventar timestamps sólo para llenar un campo.
- Mantener los trabajos cancelables, con progreso persistente y límites de CPU/red; no descargar el episodio completo varias veces por cada candidato.
- El reproductor sólo muestra acciones cuando `intro_end > intro_start` o `credits_start` fue confirmado/autoaplicado de forma segura.

## Diagnóstico confirmado

| Área | Comportamiento actual | Consecuencia |
|---|---|---|
| Intro | `INTRO_DETECTION_ANALYSIS_SECONDS=600`; se normaliza sólo el inicio de cada episodio. | Una secuencia común después de 10 min o variable por cold-open puede no evaluarse. |
| Duración de intro | Ventana 20–180 s. | Falla con aperturas extendidas, recaps + intro o versiones cortas/largas. |
| Comparación | Busca un único match de audio más largo y el mayor cluster. | Puede confundir recap, música repetida, avance o escenas reutilizadas con una intro. |
| Créditos | Busca sólo últimos 180 s; cuando no hay match inventa inicio al 88% con confianza 0.45. | Falsos “Siguiente episodio” y créditos cortados en capítulos de 20, 50 o 60 min. |
| Estado | Al completar se reinicia intro, pero no limpia créditos automáticos obsoletos. | Un análisis nuevo puede dejar datos de créditos de una fuente anterior. |
| Caso de una temporada pequeña | Requiere comparación entre episodios. | Un único episodio no puede demostrar repetición; no debe autoaplicarse. |

## Flujo operativo: episodio individual + comparación acumulativa de temporada

1. **Al subir o validar un episodio:** se ejecuta un análisis individual en segundo plano. FFprobe obtiene duración; FFmpeg/Chromaprint crea el mapa temporal de audio; se guardan keyframes de los segmentos prometedores. No se activa “Saltar intro” ni “Siguiente episodio” sólo por esta etapa.
2. **Con un solo episodio:** se guarda su evidencia para el futuro. Puede sugerirse un posible bloque final de créditos para revisión humana si hay señal visual/audio muy clara, pero nunca se autoaplica una intro o créditos por inferencia individual.
3. **Con dos episodios válidos:** se compara audio e imágenes de ambos. El resultado es preliminar (`REVIEW`); sirve para que el Admin vea una propuesta, pero aún no habilita saltos automáticos.
4. **Con tres o más episodios válidos:** se ejecuta la comparación de temporada. El índice busca patrones de audio repetidos en cualquier minuto, verifica los candidatos con imágenes de inicio/medio/fin y calcula cobertura, posición, duración y confianza. Sólo aquí puede existir `AUTO_APPLY`.
5. **Cuando se cargan más episodios:** no se vuelve a analizar todo desde cero. El nuevo episodio obtiene su mapa individual y el job comparativo sólo reindexa/compara ese mapa contra los existentes; la mejor hipótesis de temporada se recalcula para todos. Si cambia la fuente de un episodio, sólo se invalida su mapa.
6. **Cuándo se dispara:** cada episodio válido solicita un reanálisis de su temporada con debounce de 2 minutos. Si no hay más cargas, analiza todos los episodios válidos actuales. El botón `Analizar ahora` cancela el debounce y fuerza la comparación. No se necesita adivinar cuándo “terminaste” de subir una temporada.
7. **Audio + imagen son obligatorios para autoaplicar:** audio encuentra patrones repetidos aun cuando la intro esté al minuto 10; tres keyframes verifican que no sea música de recap, escenas reutilizadas o créditos falsos. Si audio e imagen discrepan, queda `REVIEW`.

## Refuerzo de precisión y recuperación de candidatos

- **No elegir sólo el match más largo:** conservar los 5 mejores candidatos de intro y los 3 mejores de créditos por temporada. Recaps, canción tema, openings cortos y créditos compiten con puntuaciones separadas; una falsa coincidencia no oculta la intro verdadera.
- **Alineación tolerante:** comparar audio con desplazamiento de ±3 s, ventanas superpuestas y distancia Hamming media/percentil, no con una única coincidencia exacta. Esto tolera logos, fundidos y cambios de fase del audio.
- **Dos resoluciones:** descubrimiento barato con ventanas cada 45 s; al hallar un candidato, reextraer audio continuo ±45 s alrededor de cada coincidencia para delimitar inicio/fin a 1 s. Así una intro en minuto 8 se encuentra sin procesar a máxima calidad toda la hora.
- **Imagen no idéntica, sino consistente:** comparar hash perceptual de inicio/medio/fin entre episodios, permitir pequeñas diferencias de compresión y penalizar sólo secuencias visualmente ajenas. Una intro con montaje o título variable no se descarta si audio, duración y estructura coinciden.
- **Créditos multimodal:** patrón de audio repetido + caída de diálogo + frames oscuros/fundido + texto de créditos cuando OCR esté disponible. Ninguna señal aislada crea auto-salto; varias débiles pueden generar `REVIEW`.
- **Aprendizaje de revisión:** cuando el administrador confirma/rechaza una sugerencia, se guarda como etiqueta de esa temporada y revisión de fuente. Los siguientes episodios se comparan contra esa plantilla confirmada, pero siguen requiriendo validación de imagen/audio antes de autoaplicar.
- **Casos sin patrón común:** episodio único, antología o créditos no repetidos generan candidato individual explicado (`posible crédito`, `sin intro compartida`) para revisión; no pasan a `DETECTED` por porcentaje de reproducción.

---

### Task 1: Definir contrato, procedencia y estados seguros

**Files:**
- Create: `backend/migrations/000014_intro_credit_detection_evidence.sql`
- Modify: `backend/internal/admin/domain/intro_detection.go`
- Modify: `backend/internal/admin/application/intro_worker.go`
- Modify: `backend/internal/admin/application/service.go`
- Modify: `backend/internal/admin/adapters/postgres/repository.go`
- Modify: `backend/api/openapi.yaml`

**Interfaces:**
- Produce `domain.DetectionKind` (`INTRO`, `CREDITS`) y `domain.DetectionDecision` (`AUTO_APPLY`, `REVIEW`, `NOT_FOUND`).
- Produce `domain.SegmentEvidence { EpisodeID string; Kind DetectionKind; StartSeconds, EndSeconds int64; AudioScore, VisualScore, CoverageScore, PositionScore, Confidence float64; AlgorithmVersion string }`.
- Replace the ambiguous `CompleteIntroDetection(ctx, seasonID, detections, autoApplyConfidence)` with `CompleteIntroDetection(ctx, seasonID string, result domain.SeasonDetectionResult) error`.

- [ ] Add migration columns on `episodes`: `credits_detection_method`, `credits_detection_status`, `credits_detection_confidence`, `credits_suggested_start_seconds`, `credits_detected_at`, `intro_algorithm_version`, `credits_algorithm_version`; add `episode_detection_evidence` keyed by `(episode_id, kind, algorithm_version)` with scores and a compact JSON explanation.
- [ ] Backfill existing manual intro values to `intro_detection_method='MANUAL'`, and classify existing credits with unknown provenance as `REVIEW`, not confirmed automatic data.
- [ ] Define the decision function as a pure domain function. `AUTO_APPLY` requires: at least 3 qualifying episodes or 80% seasonal coverage (whichever is stricter), audio >= .985, visual >= .95 when visual is available, positional validity, and calibrated confidence >= configured auto threshold. `REVIEW` stores evidence but never changes player-active timestamps. `NOT_FOUND` stores an explicit negative result.
- [ ] Include `AlgorithmVersion` (initially `intro-v2`) in every result so re-analysis is intentional and historical decisions can be audited.
- [ ] Write failing domain tests for: manual values remain immutable; a 0.98 audio match alone is `REVIEW`; a high-quality repeated segment becomes `AUTO_APPLY`; no evidence produces `NOT_FOUND`; an old automatic credits value is cleared before a new `NOT_FOUND` result is committed.
- [ ] Run: `go test ./internal/admin/domain ./internal/admin/application -run 'Test.*Detection' -count=1`. Expected: red before implementation, green after implementation.

### Task 2: Extraer un mapa temporal de cada episodio sin limitarlo a los primeros diez minutos

**Files:**
- Create: `backend/internal/admin/domain/segment_map.go`
- Create: `backend/internal/admin/domain/segment_map_test.go`
- Modify: `backend/internal/admin/adapters/intro/chromaprint.go`
- Create: `backend/internal/admin/adapters/intro/chromaprint_test.go`
- Modify: `backend/internal/platform/config/config.go`
- Modify: `backend/internal/platform/config/config_test.go`
- Modify: `deploy/compose.yaml`

**Interfaces:**
- `BuildAnalysisWindows(durationSeconds int64, profile AnalysisProfile) []AnalysisWindow`
- `AnalysisWindow { StartSeconds, DurationSeconds int64; Zone AnalysisZone }`, where zone is `OPENING`, `MIDDLE`, `PRE_END`, or `ENDING`.
- `AudioFingerprintExtractor.ExtractMap(ctx, episodeID string, source PlaybackSource, windows []AnalysisWindow) (domain.EpisodeSegmentMap, error)`.

- [ ] Add a failing unit test for a 60-minute episode: windows cover opening, minute 5–10, middle probes, pre-end and ending; no gap longer than configured `INTRO_SCAN_STRIDE_SECONDS` exists before the credits exclusion zone. Add a 22-minute test and a 90-minute test.
- [ ] Replace one `-t 600` extraction with bounded windows. Default profile: 24 s sample every 45 s from 0 until `duration - 12 min`, plus dense 12 s samples every 12 s in the first 12 min and last 12 min. Merge adjacent promising samples later; never generate duplicate offsets.
- [ ] Query duration once via FFprobe (`format.duration`) before extraction. If duration is unavailable, use a conservative 20-minute rolling scan and mark duration confidence low; do not infer credits from a percentage fallback.
- [ ] Extract mono 11.025 kHz WAV only for selected windows; run `fpcalc` per window with exact actual duration. Store segment offset, fingerprint cadence and source revision, not raw audio. Delete temp WAVs immediately.
- [ ] Persist an **individual episode map** immediately after source validation: duration, sampled audio fingerprints, source revision and three visual keyframes only for promising segments. Its decision is always `PENDING_COMPARISON` for intro; it provides reusable evidence, not an automatic skip.
- [ ] Add profile limits in config: `INTRO_SCAN_STRIDE_SECONDS=45`, `INTRO_DENSE_OPENING_SECONDS=720`, `INTRO_DENSE_ENDING_SECONDS=720`, `INTRO_SAMPLE_SECONDS=24`, `INTRO_MAX_WINDOWS_PER_EPISODE=160`, `INTRO_ANALYSIS_TIMEOUT_PER_EPISODE=12m`. Reject invalid combinations at startup.
- [ ] Test alias rewriting and FFmpeg arguments for a late 8-minute segment; test that a one-hour episode respects the maximum-window budget and cancellation stops FFmpeg.

### Task 3: Descubrir candidatos repetidos de intro, recap y créditos con posición adaptable

**Files:**
- Modify: `backend/internal/admin/domain/intro_detection.go`
- Create: `backend/internal/admin/domain/intro_detection_v2_test.go`
- Create: `backend/internal/admin/domain/fingerprint_index.go`
- Create: `backend/internal/admin/domain/fingerprint_index_test.go`

**Interfaces:**
- `DiscoverRepeatedSegments(maps []EpisodeSegmentMap, kind DetectionKind, policy DetectionPolicy) []SegmentCandidate`
- `SegmentCandidate { PerEpisode []EpisodeRange; Coverage, AudioScore, PositionScore float64; Classification CandidateClass }`
- `CandidateClass` is `OPENING`, `RECAP`, `CREDITS`, `UNKNOWN`.

- [ ] Write fixture tests where the same 70-second intro is located at 8:20, 5:10 and 9:40 in three 60-minute episodes; verify one candidate is found and exact per-episode offsets are retained.
- [ ] Add a counter-fixture: a 90-second recap at different opening positions plus a 60-second theme later. The late theme must win as `OPENING`/intro candidate only when it has stronger repeated coverage, stable order and higher audiovisual score; otherwise both are `REVIEW`.
- [ ] Build a coarse fingerprint index from 4–8 second shingles with SimHash/bit buckets. Compare only candidate pairs from matching buckets instead of full N×M dynamic programming across every hour. Expand each coarse hit into a precise Chromaprint comparison and calculate mean bit distance across its entire overlap, not only the final frame.
- [ ] Keep ranked candidates instead of one winner: `TopIntroCandidates=5`, `TopCreditCandidates=3`; score each by audio median/percentile distance, coverage, duration stability, positional validity and visual evidence. Rejecting a recap candidate must promote the next candidate rather than returning an empty result immediately.
- [ ] During refinement, align every match over offsets `-3..+3` seconds and re-fingerprint `candidate_start-45 .. candidate_end+45`. Select the alignment with lowest median Hamming distance and compute precise boundaries from the longest stable subrange.
- [ ] Detect intro candidates across all non-ending windows. Do not require a fixed start time. Accept a duration range 8–360 s; choose the stable overlapping core, then expand boundaries with neighbouring matches so recaps are not merged automatically with the theme.
- [ ] Detect credits only in the final configurable 35% of each episode and require one of: repeated end pattern across the season, sustained low-dialogue/music transition followed by rolling credits visual evidence, or explicit manual value. Remove `total * 88 / 100` completely.
- [ ] Make the comparison threshold explicit: 1 valid episode stores only its map; 2 valid episodes can produce `REVIEW`; 3+ valid episodes can produce `AUTO_APPLY` if all confidence gates pass. A season with more episodes recalculates coverage using every valid episode, not merely the first three.
- [ ] Enforce exclusion rules: a credits candidate cannot precede the final 8% without overwhelming repeat evidence; an intro candidate cannot overlap the resolved credits range; candidates shorter than 8 s or covering fewer than required episodes are never autoapplied.
- [ ] Preserve `DetectSeasonIntros` and `DetectSeasonCredits` as compatibility wrappers during migration, but route worker v2 through `DiscoverRepeatedSegments`; remove old fallback only after v2 fixtures pass.

### Task 4: Verificar candidatos con señal visual, duración y calibración

**Files:**
- Create: `backend/internal/admin/adapters/intro/visual.go`
- Create: `backend/internal/admin/adapters/intro/visual_test.go`
- Create: `backend/internal/admin/domain/confidence.go`
- Create: `backend/internal/admin/domain/confidence_test.go`
- Modify: `backend/internal/admin/application/intro_worker.go`

**Interfaces:**
- `VisualVerifier.Verify(ctx, source PlaybackSource, ranges []domain.EpisodeRange) ([]domain.VisualEvidence, error)`.
- `CalibrateConfidence(audio, visual, coverage, position float64, profile CalibrationProfile) float64`.

- [ ] Add a failing test showing that repeated music with unrelated frames cannot autoapply: audio may be high, but visual score below .95 forces `REVIEW`.
- [ ] For each short-listed candidate only, extract JPEG keyframes at start, midpoint and end for each episode. Calculate dHash/pHash distance after normalizing size; do not run OCR or decode every frame by default.
- [ ] Compare visual evidence with a tolerant profile: pHash/dHash similarity above `.88` is supportive, `.72-.879` is neutral, below `.72` penalizes only when audio/coverage are also weak. Store the three component scores so a title-card variation does not erase a strong repeated opening.
- [ ] Optionally add an OCR adapter behind `INTRO_OCR_ENABLED=false`. It is supporting evidence for rolling names/end cards, never a prerequisite or a source of an automatic skip alone.
- [ ] Calculate confidence from independent signals: audio similarity 45%, season coverage 25%, visual consistency 20%, positional/classification validity 10%. Apply penalties for high variance in length, candidate overlap, incomplete source scans and fewer than three episodes.
- [ ] Calibrate this score using labelled fixtures and held-out series. Persist calibration profile version and measured precision/recall. Set `INTRO_AUTO_APPLY_CONFIDENCE=0.99`, `INTRO_REVIEW_CONFIDENCE=0.75`; lower scores are `NOT_FOUND`.
- [ ] Add tests for autoapply at .99, review at .75–.9899, no action below .75, and confidence decline when only two eligible episodes exist.
- [ ] Add fixtures for cold open + recap + late theme, a variable title sequence with the same audio, variable credits, an anthology with no repeated segment and a season where the second-best audio candidate is the actual intro after the first candidate is rejected as recap.

### Task 5: Hacer el worker resiliente, incremental y observable

**Files:**
- Modify: `backend/migrations/000010_episode_intro_detection.sql` only if a reversible additive migration is not possible; otherwise create `backend/migrations/000015_intro_detection_jobs_v2.sql`
- Modify: `backend/internal/admin/application/intro_worker.go`
- Modify: `backend/internal/admin/application/intro_worker_test.go`
- Modify: `backend/internal/admin/adapters/postgres/repository.go`
- Modify: `backend/cmd/api/main.go`
- Modify: `backend/internal/platform/config/config.go`

- [ ] Extend `intro_detection_jobs` with progress fields: `algorithm_version`, `episodes_total`, `episodes_completed`, `stage`, `current_episode_id`, `heartbeat_at`, `lease_expires_at`, `safe_error`, `checkpoint JSONB`. Claim using a token/lease so a one-hour season is not duplicated by another worker.
- [ ] Split `RunOnce` into stages: `PROBING_DURATION`, `SAMPLING_AUDIO`, `INDEXING`, `VERIFYING_CANDIDATES`, `SAVING`, `COMPLETED`. Persist checkpoint after each episode map and resume unchanged source revisions after restart.
- [ ] Treat one failing episode as partial data: record it in job diagnostics, continue with valid episodes, and lower confidence. Fail the full season only when fewer than two valid episode maps remain or no source can be analysed.
- [ ] Add source revision to the extracted map (source ID + URL hash + duration). A source change invalidates only that episode map; adding one new episode reuses existing seasonal maps.
- [ ] Queue two job kinds: `EPISODE_MAP` when one episode becomes `VALID`, then `SEASON_COMPARE` after a 2-minute per-season debounce. `SEASON_COMPARE` reads every currently valid episode map. The Admin action `Analizar ahora` moves that season job to the front immediately; a later upload resets only the debounce, never discards completed maps.
- [ ] Persist per-season eligibility counts (`valid_maps`, `failed_maps`, `manual_overrides`) and expose the next action: `Esperando más episodios`, `Comparación preliminar`, or `Comparando N episodios`. This tells the user exactly why a one-episode season has no automatic skip.
- [ ] Emit progress through the existing processing event hub/snapshot path. Admin receives `episode 4/8 · verificando intro tardía`, not an opaque job for an hour.
- [ ] Test cancellation, lease renewal, resume after worker restart, partial episode failure, and preservation of manual values.

### Task 6: Corregir persistencia, Admin y revisión humana

**Files:**
- Modify: `backend/internal/admin/adapters/postgres/repository.go`
- Modify: `backend/internal/admin/adapters/http/handler.go`
- Modify: `backend/api/openapi.yaml`
- Modify: `admin/src/main.tsx`
- Modify: `admin/src/styles.css`
- Create: `admin/src/introDetection/DetectionReview.tsx`

- [ ] In `CompleteIntroDetection`, clear only prior **automatic** intro/credits values for the season before saving v2 output. Never clear manual values. When no credits evidence exists, set automatic `credits_start_seconds=NULL`, status `NOT_FOUND`; this removes stale false auto-detections.
- [ ] Return both active values and suggested values with independent statuses for intro and credits. Do not overload intro status to represent credits status.
- [ ] Add a compact per-episode review panel: video timestamp chips, confidence, audio/visual/coverage reasons, `Aplicar`, `Editar`, `Rechazar` and `Marcar como sin intro/sin créditos`. Applying or editing becomes MANUAL; rejecting stores a suppression for the current source revision so retry does not repeatedly propose it.
- [ ] When an admin applies/rejects a candidate, persist a `season_detection_template` containing the confirmed range, audio shingles, visual hashes and source revisions. New episodes first compare against this template, then run the general seasonal ranking; template matches below the high-confidence threshold still remain `REVIEW`.
- [ ] In the season toolbar, show current phase/progress, successful/failed episode count and a “reanálisis v2” action. A retry may be started only after source validation is valid; it cannot overwrite manual values.
- [ ] Use concise labels: `Detectada automáticamente 99.3%`, `Revisión necesaria 84.1%`, `Sin evidencia suficiente`; never label a low confidence guess as detected.
- [ ] Add React tests/build checks for state rendering: no automated skip when status is `REVIEW`/`NOT_FOUND`, active manual value is visible, and a rejected candidate is not re-applied.

### Task 7: Proteger la experiencia del reproductor y validar precisión real

**Files:**
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/player/PlayerScreen.kt`
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/player/PlayerViewModel.kt`
- Modify: `app/src/test/java/com/tecnocable/go/presentation/screens/player/PlayerScreenTest.kt`
- Create: `backend/testdata/intro-detection/README.md`
- Create: `backend/internal/admin/domain/evaluation_test.go`
- Modify: `README.md`

- [ ] Extend the episode API/client model with intro and credits status/method. Preserve existing timestamps for compatible clients, but gate buttons: “Saltar intro” only on `DETECTED`/`CONFIRMED`; “Siguiente episodio” only on confirmed or high-confidence automatic credits.
- [ ] Keep the button visibility reactive to position and use the resolved `intro_end_seconds`/`credits_start_seconds`; hide immediately after skip. Never seek from a `REVIEW` suggestion.
- [ ] Build a labelled local evaluation corpus of synthetic audio/video plus manually marked timestamps from legally available test media. Include: 22-min sitcom, 50-min drama, 60-min show with intro at 8–10 min, cold opens, variable recaps, no intro, short credits, long credits, and a single-episode season.
- [ ] Compute precision, recall, false-positive rate and timestamp error separately for intro and credits. Require: autoapply precision lower confidence bound >= 99%, median boundary error <= 3 s, p95 <= 8 s. If the threshold is not achieved, increase review rate; do not lower safeguards to claim 99%.
- [ ] Run: `go test ./...`, Admin build, `./gradlew testStagingDebugUnitTest`, then replay the labelled corpus in CI. Document metrics by algorithm/calibration version.

## Rollout order

1. Ship migration, evidence storage, UI statuses and worker progress with automatic application disabled (`INTRO_AUTO_APPLY_CONFIDENCE=1.01`) to gather review labels safely.
2. Run v2 in shadow mode for existing seasons; compare proposed timestamps with manual review and current v1 without changing playback.
3. Calibrate on labelled results; enable autoapply only for the high-confidence cohort and only for seasons with >=3 valid episodes.
4. Reanalyse Miércoles after Nginx/Range sources are active. Its late common segment must be discovered rather than constrained to a three-minute intro window.
5. Monitor false skips, reviewer acceptance/rejection, processing time per hour, timeouts and worker retries. Roll back by setting autoapply threshold above 1.0; stored evidence and manual values remain intact.

## Acceptance criteria

- An intro located at minute 5–10 in 50–60 minute episodes is found as a candidate and is not discarded by an initial 600-second/180-second rule.
- Credits are never guessed solely because playback reached 88% of duration.
- A season with one/two episodes never autoactivates speculative skip buttons.
- Manual intro/credits settings survive queue, retry, source validation and v2 reanalysis.
- The player never exposes “Saltar intro” or “Siguiente episodio” from a `REVIEW`/`NOT_FOUND` value.
- Auto-applied detections meet the measured 99% lower-confidence precision criterion; uncertain content requires review instead of producing a false skip.
