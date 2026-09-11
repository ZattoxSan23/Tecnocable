# Progreso en tiempo real del detector de intros en Admin Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Mostrar en Admin el estado real, avance por episodio y resultado verificable del análisis de intros/créditos, especialmente cuando una temporada ya tiene tres episodios válidos.

**Architecture:** `intro_detection_jobs` pasa de ser una cola opaca a una operación persistente con etapa, progreso, episodio actual, elegibilidad y diagnóstico seguro. El worker actualiza esos datos después de cada límite de componente; un endpoint de snapshot los expone y el Admin los sondea mientras la temporada esté activa. La barra representa trabajo medido, nunca porcentajes inventados.

**Tech Stack:** Go, PostgreSQL/Goose, HTTP JSON, React/TypeScript Admin, pruebas Go y build Vite.

## Evidencia actual de Miércoles T1

- Hay 8 episodios en T1, pero sólo 3 fuentes `VALID`; por tanto es elegible para comparación de temporada.
- El job terminó a las 19:06:53 con `episodes=3` y `detections=0`.
- La configuración activa ya es la nueva: 7 200 s de análisis, 8–600 s de duración, 75% de cobertura y 99% de confianza.
- Admin no puede comunicar lo anterior porque `intro_detection_jobs` sólo conserva `status`, timestamps, intentos y `last_error`; no tiene porcentaje, etapa, episodio actual ni motivo `NO_PATTERN`.
- Los episodios muestran estados manuales/confirmados previos y timestamps 0–0; el análisis no debe sobrescribirlos. El panel debe indicarlo para no hacer creer que se recalcularon.

## Global Constraints

- Sólo `DETECTED`/`CONFIRMED` puede habilitar botones de salto; `REVIEW`, `NOT_FOUND` y `INSUFFICIENT_EPISODES` nunca lo hacen.
- Tres fuentes válidas permiten comparar; una/dos nunca autoaplican. Mostrar los contadores reales `valid/required`.
- No borrar ajustes manuales ni revelar URL de vídeo, salida de FFmpeg ni secretos en Admin.
- Si no existe patrón, terminar correctamente como `NOT_FOUND`; nunca dejar “En cola” ni simular progreso.

---

### Task 1: Persistir progreso y diagnóstico de cada análisis

**Files:**
- Create: `backend/migrations/000014_intro_detection_progress.sql`
- Modify: `backend/internal/admin/application/intro_worker.go`
- Modify: `backend/internal/admin/adapters/postgres/repository.go`
- Modify: `backend/internal/admin/application/intro_worker_test.go`

- [ ] Add nullable/non-breaking columns: `stage TEXT NOT NULL DEFAULT 'QUEUED'`, `progress_percent INTEGER NOT NULL DEFAULT 0`, `episodes_total INTEGER NOT NULL DEFAULT 0`, `episodes_completed INTEGER NOT NULL DEFAULT 0`, `current_episode_id UUID`, `eligible_episode_count INTEGER NOT NULL DEFAULT 0`, `result_code TEXT`, `result_message TEXT`, `updated_at TIMESTAMPTZ NOT NULL DEFAULT now()`.
- [ ] Introduce `IntroDetectionProgress { Stage string; Percent, EpisodesTotal, EpisodesCompleted, EligibleEpisodes int; CurrentEpisodeID, ResultCode, ResultMessage string }` and repository method `UpdateIntroDetectionProgress(ctx, seasonID string, update IntroDetectionProgress) error`.
- [ ] Write failing worker tests that expect: `PROBING_SOURCES` at 5%, `ANALYZING_AUDIO` at `10 + completed*55/total`, `VERIFYING_IMAGES` at 70–90%, `SAVING` at 95%, and `COMPLETED` 100%.
- [ ] During `RunOnce`, record source eligibility before extraction; update after each episode; set result codes exactly: `INSUFFICIENT_EPISODES`, `NO_PATTERN`, `PARTIAL_SOURCE_FAILURE`, `DETECTED`, `REVIEW_REQUIRED`, `FAILED`.
- [ ] In `CompleteIntroDetection`, save `NO_PATTERN` when no candidate exists; preserve manual values and explain `manual_overrides` in result message. In `FailIntroDetection`, save safe error and `FAILED`.
- [ ] Run `go test ./internal/admin/application -run TestIntroDetection -count=1` before/after implementation.

### Task 2: Exponer snapshot seguro para una temporada

**Files:**
- Modify: `backend/internal/admin/application/service.go`
- Modify: `backend/internal/admin/adapters/http/handler.go`
- Modify: `backend/cmd/api/main.go`
- Modify: `backend/api/openapi.yaml`
- Create: `backend/internal/admin/adapters/http/intro_progress_handler_test.go`

- [ ] Add `GET /v1/admin/seasons/{season_id}/intro-detection` returning `{status, stage, progress_percent, episodes_total, episodes_completed, eligible_episode_count, minimum_required:3, result_code, result_message, updated_at}`.
- [ ] Return `200` for no historical job with an `IDLE` snapshot; return `403` for unauthorized Admin access and `404` for missing season. Do not return decrypted source URLs or raw command failures.
- [ ] Add a failing HTTP test where a `RUNNING` job returns 42%, 1/3 episodes and `ANALYZING_AUDIO`; add a completed no-pattern test returning `COMPLETED`, 100%, `NO_PATTERN`.
- [ ] Reuse the existing mutation endpoint `POST /admin/seasons/{season_id}/detect-intros`; it immediately returns `202` and its snapshot starts `QUEUED`, so UI can render before worker claims it.

### Task 3: Reemplazar el mensaje opaco por una barra de análisis real en Admin

**Files:**
- Create: `admin/src/introDetection/IntroDetectionStatus.tsx`
- Modify: `admin/src/main.tsx`
- Modify: `admin/src/styles.css`
- Modify: `admin/src/introDetection/IntroDetectionStatus.test.tsx` if a test runner is added; otherwise `admin/package.json` and Vite build are the verification.

- [ ] Fetch snapshot on opening a season; poll every 2 s only for `QUEUED`/`RUNNING`; stop at terminal status and surface fetch failure rather than swallowing it.
- [ ] The component text must map states exactly: `En cola`, `Comprobando 3 fuentes válidas`, `Analizando audio: episodio 2 de 3`, `Comparando imágenes`, `Guardando resultado`, `Sin patrón suficientemente fiable`, `Faltan episodios válidos: 2/3`, `Revisión requerida`, `Análisis falló`.
- [ ] Render a 6 px progress bar with `aria-valuenow`; show actual `completed/total`, last update time and a “Reanalizar” action only on terminal status. Disable the action while active.
- [ ] Present final result inline beneath the season toolbar: `Analizó 3/3 episodios; no encontró una intro o créditos repetidos con confianza suficiente.` This resolves the current Miércoles T1 ambiguity.
- [ ] Keep the existing per-episode manual/automatic labels, but add `Protegido manualmente` next to `CONFIRMED`; do not describe `0–0` as detected intro.

### Task 4: Verificar Miércoles T1 y la precisión operativa

**Files:**
- Modify: `README.md`
- Create: `scripts/inspect-intro-detection.sh`

- [ ] The read-only script accepts a season UUID and prints eligibility, active config, snapshot and per-episode detection values without printing source URLs.
- [ ] Rebuild/restart API, click `Detectar intros automáticamente` for T1, and assert Admin transitions `QUEUED -> PROBING_SOURCES -> ANALYZING_AUDIO -> VERIFYING_IMAGES -> COMPLETED`.
- [ ] For the existing T1 run, verify its final Admin message is `NO_PATTERN` rather than a perpetual loader. Inspect whether the three videos truly contain identical theme audio/frames; if they do, record a fixture and investigate the detector score, not the UI.
- [ ] Run `go test ./...`, `npm run build` in `admin`, and `docker compose -f deploy/compose.yaml config --quiet`.

## Acceptance criteria

- Clicking detection instantly reveals a progress card, not only a toast.
- With 3 valid episodes Admin visibly says it is comparing three; with fewer it says why autoapply is unavailable.
- A completed run always communicates detected/review/no-pattern/failed and never remains “En cola”.
- Manual episode values remain untouched and visibly identified.
