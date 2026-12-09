# Detector de intros y créditos v3 Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development` (recommended) or `executing-plans` to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Encontrar con seguridad intros tardías, recaps, cold opens y créditos en temporadas de cualquier duración, evitando que una coincidencia incierta active un salto en el reproductor.

**Architecture:** Sustituir la comparación única de huellas de audio por dos fases: cada episodio genera y conserva un mapa temporal barato; una comparación estacional indexada descubre varios candidatos y una segunda fase de audio/imagen los refina. Las decisiones de intro y créditos serán independientes, con evidencia y versión del algoritmo; el reproductor sólo recibe valores activos confirmados o automáticos con precisión medida.

**Tech Stack:** Go, PostgreSQL/Goose, FFprobe, FFmpeg, Chromaprint/fpcalc, hashes perceptuales, React Admin, Kotlin/Media3.

## Diagnóstico de partida

- El detector actual de `backend/internal/admin/domain/intro_detection.go` busca una sola coincidencia continua; no conserva candidatos alternativos ni diferencia recap, intro y cold open.
- `ChromaprintExtractor` convierte hasta 7.200 s seguidos en un único WAV. Es costoso para temporadas largas y no permite reusar análisis al añadir un episodio.
- `FrameVerifier` compara tres `AverageHash` contra el primer episodio. Es una comprobación útil, pero no tiene mediana de temporada, variación temporal ni evidencia persistida.
- Intro y créditos comparten campos y progreso, por lo que el resultado no explica qué señal faltó. Las marcas `MANUAL/CONFIRMED` son decisiones humanas; nunca deben contarse como éxito del detector.
- El resultado actual de Miércoles T1 (`3/3`, `NO_PATTERN`) es seguro: no modifica episodios. No demuestra que no haya intro; demuestra que v1 no reunió evidencia suficiente.

## Global Constraints

- Nunca prometer 99% por configuración: `AUTO_APPLY` sólo se habilita cuando la evaluación medida tenga límite inferior de precisión >= 99%.
- Nunca sobrescribir `MANUAL`, `CONFIRMED`, ni valores ya revisados por el editor.
- Un episodio válido crea evidencia reutilizable; dos episodios sólo generan `REVIEW`; tres o más pueden generar `AUTO_APPLY`.
- No asumir intro al inicio ni créditos al 88%. Intro se busca desde `0` hasta el inicio de la zona final; créditos sólo dentro de la zona final y con evidencia multimodal.
- Reusar mapas si la fuente no cambió. No descargar ni decodificar una hora completa de video para cada reintento.
- El cliente no muestra `Saltar intro` ni `Siguiente episodio` con `REVIEW`, `NOT_FOUND`, `PENDING_COMPARISON` o evidencia vencida.

---

### Task 1: Separar decisiones, procedencia y evidencia por tipo

**Files:**
- Create: `backend/migrations/000017_intro_credits_v3_evidence.sql`
- Modify: `backend/internal/admin/domain/intro_detection.go`
- Modify: `backend/internal/admin/application/intro_worker.go`
- Modify: `backend/internal/admin/adapters/postgres/repository.go`
- Test: `backend/internal/admin/domain/intro_detection_test.go`

**Interfaces:**

```go
type DetectionKind string
const (
    DetectionIntro DetectionKind = "INTRO"
    DetectionCredits DetectionKind = "CREDITS"
)

type DetectionDecision string
const (
    DecisionAutoApply DetectionDecision = "AUTO_APPLY"
    DecisionReview DetectionDecision = "REVIEW"
    DecisionNotFound DetectionDecision = "NOT_FOUND"
)

type SegmentEvidence struct {
    EpisodeID, AlgorithmVersion string
    Kind DetectionKind
    StartSeconds, EndSeconds int64
    AudioScore, VisualScore, CoverageScore, PositionScore, Confidence float64
    Class string // RECAP, OPENING_THEME, COLD_OPEN, CREDITS, UNKNOWN
    Explanation map[string]any
}
```

- [ ] **Step 1: Write failing protection tests.** Add tests named `TestDecisionDoesNotOverwriteManualIntro`, `TestDecisionDoesNotTreatManualConfirmationAsAutomaticEvidence`, `TestCreditsDecisionIsIndependentFromIntroDecision`, and `TestTwoEpisodesNeverAutoApply`. Use a manual `0,0` marker fixture to prove it cannot become a valid automatic intro.

- [ ] **Step 2: Run the focused tests.**

  Run: `go test ./internal/admin/domain -run 'Test(Decision|Credits)' -count=1`

  Expected: FAIL because `DetectionKind`, `DetectionDecision` and decision separation do not exist.

- [ ] **Step 3: Add additive schema only.** Create one migration that adds independent credits fields to `episodes`:

  ```sql
  ALTER TABLE episodes
    ADD COLUMN credits_detection_method TEXT NOT NULL DEFAULT 'NONE',
    ADD COLUMN credits_detection_status TEXT NOT NULL DEFAULT 'NOT_ANALYZED',
    ADD COLUMN credits_detection_confidence DOUBLE PRECISION,
    ADD COLUMN credits_suggested_start_seconds BIGINT,
    ADD COLUMN credits_detected_at TIMESTAMPTZ,
    ADD COLUMN intro_algorithm_version TEXT,
    ADD COLUMN credits_algorithm_version TEXT;

  CREATE TABLE episode_detection_evidence (
    episode_id UUID NOT NULL REFERENCES episodes(id) ON DELETE CASCADE,
    kind TEXT NOT NULL CHECK (kind IN ('INTRO','CREDITS')),
    algorithm_version TEXT NOT NULL,
    start_seconds BIGINT NOT NULL,
    end_seconds BIGINT NOT NULL,
    audio_score DOUBLE PRECISION NOT NULL,
    visual_score DOUBLE PRECISION,
    coverage_score DOUBLE PRECISION NOT NULL,
    position_score DOUBLE PRECISION NOT NULL,
    confidence DOUBLE PRECISION NOT NULL,
    class TEXT NOT NULL,
    explanation JSONB NOT NULL DEFAULT '{}',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (episode_id, kind, algorithm_version)
  );
  ```

- [ ] **Step 4: Implement a pure decision function.** Add `DecideDetection(evidence SegmentEvidence, eligibleEpisodes int) DetectionDecision` with these literal rules: manual values bypass it; fewer than 3 eligible episodes => `REVIEW`; `confidence >= 0.99`, `audio >= .985`, `coverage >= .80`, and (`visual` absent or `visual >= .90`) => `AUTO_APPLY`; `.75 <= confidence < .99` => `REVIEW`; otherwise `NOT_FOUND`.

- [ ] **Step 5: Make persistence selective.** Replace the ambiguous `CompleteIntroDetection(ctx, seasonID, detections, threshold)` with `CompleteSeasonDetection(ctx, seasonID string, evidence []domain.SegmentEvidence) error`. It must first clear only prior values whose corresponding method is `AUTOMATIC`, then write active values only for `AUTO_APPLY`, suggestions for `REVIEW`, evidence for every outcome and no writes to `MANUAL` rows.

- [ ] **Step 6: Run tests.**

  Run: `go test ./internal/admin/domain ./internal/admin/application -run 'Test(Decision|Credits|IntroDetection)' -count=1`

  Expected: PASS.

- [ ] **Step 7: Commit.**

  ```bash
  git add backend/migrations/000017_intro_credits_v3_evidence.sql backend/internal/admin/domain/intro_detection.go backend/internal/admin/domain/intro_detection_test.go backend/internal/admin/application/intro_worker.go backend/internal/admin/adapters/postgres/repository.go
  git commit -m "feat: persist independent intro and credits evidence"
  ```

### Task 2: Crear mapas temporales incrementales por episodio

**Files:**
- Create: `backend/migrations/000018_episode_segment_maps.sql`
- Create: `backend/internal/admin/domain/segment_map.go`
- Create: `backend/internal/admin/domain/segment_map_test.go`
- Modify: `backend/internal/admin/adapters/intro/chromaprint.go`
- Modify: `backend/internal/admin/adapters/intro/chromaprint_test.go`
- Modify: `backend/internal/platform/config/config.go`
- Modify: `backend/internal/platform/config/config_test.go`
- Modify: `deploy/compose.yaml`

**Interfaces:**

```go
type AnalysisWindow struct { StartSeconds, DurationSeconds int64; Zone string }
type EpisodeSegment struct { StartSeconds, DurationSeconds int64; Values []uint32; SecondsPerFingerprint float64 }
type EpisodeSegmentMap struct { EpisodeID, SourceRevision string; DurationSeconds int64; Segments []EpisodeSegment }

func BuildAnalysisWindows(durationSeconds int64, profile AnalysisProfile) []AnalysisWindow
func (ChromaprintExtractor) ExtractMap(ctx context.Context, episodeID string, source application.PlaybackSource, windows []domain.AnalysisWindow) (domain.EpisodeSegmentMap, error)
```

- [ ] **Step 1: Write failing map tests.** Add exactly these fixtures to `segment_map_test.go`: 22 min, 60 min and 90 min. Assert a dense opening window `[0,720]`, sparse samples every 45 s through the non-credit region, dense last 12 min, no duplicate start time and no more than 160 windows.

- [ ] **Step 2: Run the tests.**

  Run: `go test ./internal/admin/domain -run TestBuildAnalysisWindows -count=1`

  Expected: FAIL because no map API exists.

- [ ] **Step 3: Measure duration once.** Implement `ProbeDuration(ctx, sourceURL) (int64, error)` in `chromaprint.go` with `ffprobe -v error -show_entries format=duration -of default=nw=1:nk=1`. If it fails, return an explicit `DurationKnown=false` map and use a capped 20-minute conservative profile; never infer credits from a percentage fallback.

- [ ] **Step 4: Extract bounded windows.** For each `AnalysisWindow`, execute FFmpeg with `-ss <start> -t <duration> -vn -ac 1 -ar 11025 -c:a pcm_s16le`; execute `fpcalc` on that temporary WAV, assign the original offset, then remove the WAV. Do not use the current single `ffmpeg ... -t 7200` path for v3.

- [ ] **Step 5: Persist reuse keys.** Add `episode_segment_maps(episode_id, source_id, source_revision, duration_seconds, duration_known, algorithm_version, segments JSONB, completed_at)` keyed by `(episode_id, algorithm_version)`. `source_revision` is `source_id + SHA-256(decrypted URL) + duration`. A matching revision skips extraction; a changed URL invalidates only that episode map.

- [ ] **Step 6: Add config validation.** Add and validate:

  ```text
  INTRO_SCAN_STRIDE_SECONDS=45
  INTRO_DENSE_OPENING_SECONDS=720
  INTRO_DENSE_ENDING_SECONDS=720
  INTRO_SAMPLE_SECONDS=24
  INTRO_MAX_WINDOWS_PER_EPISODE=160
  INTRO_ANALYSIS_TIMEOUT_PER_EPISODE=12m
  ```

  Reject a stride below 10 s, a sample below 8 s, or a profile exceeding `INTRO_MAX_WINDOWS_PER_EPISODE`.

- [ ] **Step 7: Verify execution characteristics.** Add adapter tests that assert `-ss 480` is issued for a late minute-8 sample, source aliases remain `local-media:8081`, cancellation kills FFmpeg and a 60-minute map has <=160 windows.

- [ ] **Step 8: Run tests and commit.**

  Run: `go test ./internal/admin/domain ./internal/admin/adapters/intro ./internal/platform/config -count=1`

  Expected: PASS.

  ```bash
  git add backend/migrations/000018_episode_segment_maps.sql backend/internal/admin/domain/segment_map.go backend/internal/admin/domain/segment_map_test.go backend/internal/admin/adapters/intro backend/internal/platform/config/config.go backend/internal/platform/config/config_test.go deploy/compose.yaml
  git commit -m "feat: cache temporal fingerprint maps per episode"
  ```

### Task 3: Descubrir varios candidatos sin comparar horas completas cuadráticamente

**Files:**
- Create: `backend/internal/admin/domain/fingerprint_index.go`
- Create: `backend/internal/admin/domain/fingerprint_index_test.go`
- Modify: `backend/internal/admin/domain/intro_detection.go`
- Create: `backend/internal/admin/domain/intro_detection_v3_test.go`

**Interfaces:**

```go
type CandidateClass string
const (
    CandidateRecap CandidateClass = "RECAP"
    CandidateOpeningTheme CandidateClass = "OPENING_THEME"
    CandidateColdOpen CandidateClass = "COLD_OPEN"
    CandidateCredits CandidateClass = "CREDITS"
    CandidateUnknown CandidateClass = "UNKNOWN"
)
type SegmentCandidate struct {
    Kind DetectionKind
    Class CandidateClass
    Ranges []EpisodeRange
    AudioScore, CoverageScore, PositionScore float64
}
type EpisodeRange struct { EpisodeID string; StartSeconds, EndSeconds int64 }

func DiscoverRepeatedSegments(maps []EpisodeSegmentMap, kind DetectionKind, policy DetectionPolicy) []SegmentCandidate
```

- [ ] **Step 1: Write candidate fixtures before code.** Cover these exact scenarios: a 70 s theme at 8:20, 5:10 and 9:40; a 90 s recap preceding a 55 s common theme; one anthology with no common content; variable end credits; and a 22-minute show with an intro at 0:45. Verify the late theme is returned, the recap is retained as a `REVIEW` candidate, and the anthology has no `AUTO_APPLY` candidate.

- [ ] **Step 2: Run the test.**

  Run: `go test ./internal/admin/domain -run TestDiscoverRepeatedSegments -count=1`

  Expected: FAIL because discovery only returns one v1 match.

- [ ] **Step 3: Build a coarse index.** Convert each 8-second shingle into a SimHash bucket. Compare only shingles sharing a bucket and episode IDs differ. Store `{episode, start, bucket}`; reject repeated audio within the same episode. This removes the current full N×M dynamic-programming comparison over every sampled hour.

- [ ] **Step 4: Refine every coarse hit.** For each bucket collision, compare offsets `-3..+3` seconds using Hamming distance over the full overlap. Keep the longest stable range between 8 and 360 seconds, with median bit distance rather than only the final fingerprint difference.

- [ ] **Step 5: Cluster and rank, not just choose one.** Group aligned matches by their per-episode range. Return top 5 intro-region candidates and top 3 credits candidates. Score each candidate as:

  ```go
  score := .45*audioScore + .25*coverageScore + .20*durationStability + .10*positionScore
  ```

  `durationStability` is `1 - min(1, standardDeviation/meanDuration)`. A rejected recap leaves the next ranked candidate available.

- [ ] **Step 6: Apply classification boundaries.** `RECAP` may occur before the theme and must not be auto-applied when a later stable `OPENING_THEME` exists. `CREDITS` must start in the final 35% or have coverage >= .90 plus visual credits evidence. An intro cannot overlap a credits candidate. A one-episode map yields no seasonal candidate.

- [ ] **Step 7: Keep v1 wrappers during rollout.** Leave `DetectSeasonIntros` and `DetectSeasonCredits` as compatibility wrappers; the v3 worker calls `DiscoverRepeatedSegments` directly. Delete v1 only after corpus metrics pass.

- [ ] **Step 8: Run and commit.**

  Run: `go test ./internal/admin/domain -count=1`

  Expected: PASS.

  ```bash
  git add backend/internal/admin/domain/fingerprint_index.go backend/internal/admin/domain/fingerprint_index_test.go backend/internal/admin/domain/intro_detection.go backend/internal/admin/domain/intro_detection_v3_test.go
  git commit -m "feat: rank repeated intro and credits candidates"
  ```

### Task 4: Refinar visualmente y calibrar decisiones, no sólo hashes contra el episodio uno

**Files:**
- Modify: `backend/internal/admin/adapters/intro/visual.go`
- Modify: `backend/internal/admin/adapters/intro/visual_test.go`
- Create: `backend/internal/admin/domain/confidence.go`
- Create: `backend/internal/admin/domain/confidence_test.go`
- Modify: `backend/internal/admin/application/intro_worker.go`

**Interfaces:**

```go
type VisualEvidence struct { EpisodeID string; Start, Middle, End float64; Median float64 }
type ConfidenceInputs struct { Audio, Visual, Coverage, Position, DurationStability float64; EligibleEpisodes int }
func CalibrateConfidence(input ConfidenceInputs) float64
func (FrameVerifier) VerifyCandidate(ctx context.Context, probes []application.VisualDetectionProbe) ([]domain.VisualEvidence, error)
```

- [ ] **Step 1: Write failing confidence tests.** Prove: repeated music with unrelated frames returns `REVIEW`; title cards that differ but share two of three frames remain viable; visual `.90`, audio `.995`, coverage `1` can autoapply; two episodes cannot; and a false credits candidate before the last 8% is rejected.

- [ ] **Step 2: Run them.**

  Run: `go test ./internal/admin/domain ./internal/admin/adapters/intro -run 'Test(Calibrate|Visual)' -count=1`

  Expected: FAIL because visual comparison uses only a single baseline and confidence has no calibrated model.

- [ ] **Step 3: Replace first-episode baseline with seasonal median.** Extract five frames per candidate (`start`, `25%`, `50%`, `75%`, `end-1`). Calculate dHash and existing aHash per frame; compare every episode with the median pairwise similarity, not only with `probes[0]`. Record failures per episode without failing a whole season.

- [ ] **Step 4: Define calibrated confidence.** Implement:

  ```go
  func CalibrateConfidence(x ConfidenceInputs) float64 {
      base := .45*x.Audio + .20*x.Visual + .20*x.Coverage + .10*x.Position + .05*x.DurationStability
      if x.EligibleEpisodes < 3 { base *= .70 }
      return math.Max(0, math.Min(1, base))
  }
  ```

  Visual is neutral `.75` when a frame cannot be decoded; it is not silently treated as a strong match. Store each component in `episode_detection_evidence`.

- [ ] **Step 5: Add optional supporting credits signals.** Under `INTRO_OCR_ENABLED=false` by default, add a lightweight OCR/text probe only after a candidate reaches `REVIEW`. Credits may gain confidence from rolling-text evidence, fade-to-dark and sustained dialogue reduction, but no single cue can autoapply.

- [ ] **Step 6: Run tests and commit.**

  Run: `go test ./internal/admin/domain ./internal/admin/adapters/intro ./internal/admin/application -count=1`

  Expected: PASS.

  ```bash
  git add backend/internal/admin/adapters/intro/visual.go backend/internal/admin/adapters/intro/visual_test.go backend/internal/admin/domain/confidence.go backend/internal/admin/domain/confidence_test.go backend/internal/admin/application/intro_worker.go
  git commit -m "feat: calibrate visual and audio detection confidence"
  ```

### Task 5: Hacer el worker incremental, recuperable y transparente

**Files:**
- Create: `backend/migrations/000019_intro_detection_jobs_v3.sql`
- Modify: `backend/internal/admin/application/intro_worker.go`
- Modify: `backend/internal/admin/application/intro_worker_test.go`
- Modify: `backend/internal/admin/adapters/postgres/repository.go`
- Modify: `backend/internal/admin/adapters/http/handler.go`
- Modify: `backend/cmd/api/main.go`
- Modify: `admin/src/main.tsx`
- Modify: `admin/src/styles.css`

**Interfaces:**

```go
type IntroJobStage string
const (
    StageMappingEpisode IntroJobStage = "MAPPING_EPISODE"
    StageIndexing IntroJobStage = "INDEXING"
    StageRefining IntroJobStage = "REFINING_CANDIDATES"
    StageVerifying IntroJobStage = "VERIFYING_VISUAL"
    StageSaving IntroJobStage = "SAVING"
)
```

- [ ] **Step 1: Add worker failure tests.** Test resuming a job after worker restart, one broken source among four valid sources, source revision reuse when adding episode 5, and a lease that expires without duplicate completion.

- [ ] **Step 2: Add job checkpoint schema.** Add `algorithm_version`, `current_episode_id`, `valid_maps`, `failed_maps`, `checkpoint JSONB`, `heartbeat_at`, `lease_token`, `lease_expires_at`, and `safe_error` to `intro_detection_jobs`. Claim only jobs whose lease is absent/expired; renew heartbeat after every map.

- [ ] **Step 3: Split the queue.** On source `VALID`, enqueue `EPISODE_MAP`; after 120 seconds of no new validated episode in the season enqueue `SEASON_COMPARE`. The Admin button queues `SEASON_COMPARE` immediately. Map jobs never overwrite completed maps for an unchanged source revision.

- [ ] **Step 4: Persist meaningful progress.** Update the existing route `GET /v1/admin/seasons/{season_id}/intro-detection` with `stage`, `current_episode_title`, `valid_maps`, `failed_maps`, `candidate_count`, `intro_decision`, and `credits_decision`. Use real persisted values after each completed episode, not estimated time.

- [ ] **Step 5: Update Admin copy.** Show these exact states: `Analizando episodio 3 de 8`, `Esperando al menos 3 fuentes válidas`, `Comparando 5 mapas de audio`, `Validando 2 candidatos con imagen`, `Intro: revisión necesaria 86.4%`, and `Créditos: sin evidencia suficiente`. Keep the existing progress bar and disable requeue only while lease is active.

- [ ] **Step 6: Preserve partial data.** A failing source is listed with its error and skipped; comparison proceeds when >=2 maps exist. Automatic changes require >=3. Only `0` usable maps causes job `FAILED`.

- [ ] **Step 7: Run and commit.**

  Run: `go test ./internal/admin/application ./internal/admin/adapters/postgres -count=1 && npm run build --prefix admin`

  Expected: PASS.

  ```bash
  git add backend/migrations/000019_intro_detection_jobs_v3.sql backend/internal/admin/application/intro_worker.go backend/internal/admin/application/intro_worker_test.go backend/internal/admin/adapters/postgres/repository.go backend/internal/admin/adapters/http/handler.go backend/cmd/api/main.go admin/src/main.tsx admin/src/styles.css
  git commit -m "feat: make intro analysis incremental and observable"
  ```

### Task 6: Añadir revisión humana que enseña al detector sin poner en riesgo el player

**Files:**
- Create: `backend/migrations/000020_season_detection_templates.sql`
- Modify: `backend/internal/admin/adapters/http/handler.go`
- Modify: `backend/internal/admin/adapters/postgres/repository.go`
- Modify: `backend/api/openapi.yaml`
- Create: `admin/src/introDetection/DetectionReview.tsx`
- Modify: `admin/src/main.tsx`
- Modify: `admin/src/styles.css`

**Interfaces:**

```go
type ReviewCommand struct { Kind DetectionKind; Action string; StartSeconds, EndSeconds int64 }
// Action is APPLY, EDIT, REJECT, or NO_SEGMENT.
```

- [ ] **Step 1: Write API tests.** Verify `APPLY` becomes `MANUAL/CONFIRMED`; `REJECT` preserves playback timestamps and saves a suppression; `NO_SEGMENT` avoids proposing the same source revision again; and a template cannot override a manual value.

- [ ] **Step 2: Add review/template tables.** Persist `detection_reviews(episode_id, kind, source_revision, action, range, evidence, reviewer_id)` and `season_detection_templates(season_id, kind, source_revision, audio_shingles, visual_hashes, confirmed_range)`. A rejection is scoped to source revision, avoiding permanent false negatives after a corrected file upload.

- [ ] **Step 3: Add review endpoints.** Implement `GET /v1/admin/episodes/{episode_id}/detection-evidence` and `POST /v1/admin/episodes/{episode_id}/detection-review`. Both require catalog-manage permission and write audit records.

- [ ] **Step 4: Build compact Admin review.** Per episode and per kind, render candidate time range, a preview link, audio/visual/coverage scores and buttons `Aplicar`, `Editar`, `Rechazar`, `No hay intro` or `No hay créditos`. An `APPLY` submits the candidate; `EDIT` requires `end > start`; a reject has no destructive side effect.

- [ ] **Step 5: Use templates safely.** When an episode map is created, compare it first to confirmed templates. A template match with confidence < .99 becomes only `REVIEW`; it never produces automatic playback timestamps by itself.

- [ ] **Step 6: Run and commit.**

  Run: `go test ./internal/admin/adapters/http ./internal/admin/application -count=1 && npm run build --prefix admin`

  Expected: PASS.

  ```bash
  git add backend/migrations/000020_season_detection_templates.sql backend/internal/admin/adapters/http/handler.go backend/internal/admin/adapters/postgres/repository.go backend/api/openapi.yaml admin/src/introDetection/DetectionReview.tsx admin/src/main.tsx admin/src/styles.css
  git commit -m "feat: add safe intro and credits review workflow"
  ```

### Task 7: Blindar el reproductor con estado explícito y medir precisión antes del auto-salto

**Files:**
- Modify: `backend/internal/catalog/domain/series.go`
- Modify: `backend/internal/catalog/adapters/postgres/series_repository.go`
- Modify: `backend/internal/catalog/adapters/http/series_handler.go`
- Modify: `backend/api/openapi.yaml`
- Modify: `app/src/main/java/com/tecnocable/go/data/remote/tv/TvDtos.kt`
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/player/PlayerViewModel.kt`
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/player/PlayerScreen.kt`
- Test: `app/src/test/java/com/tecnocable/go/presentation/screens/player/PlayerViewModelTest.kt`
- Create: `backend/testdata/intro-detection/README.md`
- Create: `backend/internal/admin/domain/evaluation_test.go`

- [ ] **Step 1: Add player gating tests.** Assert that `REVIEW`, `NOT_FOUND`, stale source revision, `PENDING_COMPARISON`, and a `0,0` range never expose a skip action. Assert that `AUTOMATIC/DETECTED` with confidence `.99` and `MANUAL/CONFIRMED` do expose their appropriate action only while current position lies in its range.

- [ ] **Step 2: Extend the API model.** Return independent intro/credits fields: `{start_seconds,end_seconds,status,method,confidence,algorithm_version}`. Maintain old timestamp fields for compatibility, but only populate them when active values pass the gate.

- [ ] **Step 3: Update Kotlin model and ViewModel.** Introduce `SkipSegment(startSeconds: Long, endSeconds: Long, verified: Boolean)`. Build it only from `verified=true`; `skip intro` seeks to end, and next episode eligibility begins at verified credits start. Cancel timers when playback is buffering, source switches or player disposes.

- [ ] **Step 4: Create labelled evaluation corpus.** Document legal/local fixtures for: 22-min sitcom; 50-min drama; 60-min late intro at 8–10 min; cold open + recap + theme; no shared intro; short/long credits; variable title card; a single episode. Each fixture records ground-truth ranges in JSON:

  ```json
  {"episode":"late-theme-01","intro":{"start":505,"end":568},"credits":{"start":3140}}
  ```

- [ ] **Step 5: Add metric test.** Calculate precision, recall, false positive rate, median boundary error and p95 separately for intro and credits. Require `lower95Precision >= .99`, median error <=3 s and p95 <=8 s for `AUTO_APPLY`; otherwise force those cases to `REVIEW`.

- [ ] **Step 6: Run full validation and commit.**

  Run: `go test ./... && npm run build --prefix admin && ./gradlew testStagingDebugUnitTest`

  Expected: PASS. The evaluation output must print precision bounds, not a claimed constant.

  ```bash
  git add backend/internal/catalog backend/api/openapi.yaml app/src/main/java/com/tecnocable/go/data/remote/tv/TvDtos.kt app/src/main/java/com/tecnocable/go/presentation/screens/player app/src/test/java/com/tecnocable/go/presentation/screens/player backend/testdata/intro-detection backend/internal/admin/domain/evaluation_test.go
  git commit -m "feat: gate player skips on verified segment evidence"
  ```

## Rollout

1. Deploy Tasks 1–2 with `AUTO_APPLY` effectively disabled (`INTRO_AUTO_APPLY_CONFIDENCE=1.01`); gather maps and review evidence without changing playback.
2. Enable Task 3–5 in shadow mode for existing seasons. Show candidates in Admin, but only manual review changes timestamps.
3. Use the labelled corpus plus accepted/rejected reviews to calibrate thresholds. Only then enable automatic changes for >=3 valid episodes.
4. Reanalyse Miércoles T1 after replacing the three `0,0` manual placeholders with a real review decision. The v3 map must explicitly search the 5–10 minute area and report whether it found recap, theme or neither.
5. Monitor worker duration, source failures, false skips and reviewer rejection rate. Emergency rollback is setting the auto-apply threshold above `1.0`; maps and manual values remain intact.

## Acceptance Criteria

- A recurring theme at minutes 5–10 is a ranked candidate even when a recap precedes it.
- Credits are never produced solely from playback percentage or a single dark frame.
- Uploading episode 4 reuses the maps from episodes 1–3 and compares all four after debounce.
- Manual timestamps survive validation, retry and every reanalysis.
- Admin always reports whether it is waiting for sources, mapping an episode, comparing candidates, reviewing evidence or completed with no pattern.
- `Saltar intro` and `Siguiente episodio` appear only from verified/manual active segments.
- The measured lower 95% precision bound for auto-applied values is >=99%; uncertain detections are visible for review rather than silently skipped.
