# Portadas preservadas, salida de series TV y rendimiento Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Al agregar o reintentar una fuente, generar automáticamente portada solo si el contenido no tiene una imagen válida, generar siempre los fotogramas de scrub, y convertir la salida de un episodio en una experiencia TV con miniaturas de la temporada sin degradar vídeo ni audio.

**Architecture:** La decisión de preservar una imagen se toma antes de encolar trabajos, se repite en el worker para cubrir carreras, y la escritura en PostgreSQL vuelve a ser condicional. En Android TV no hace falta una API nueva: `SeriesDetail` ya expone episodios y `thumbnail_url`; se transformará en un rail horizontal de episodios con estado estable. El reloj del reproductor tendrá un único productor de estado y los cambios de buffer se harán únicamente si Perfetto demuestra que son necesarios.

**Tech Stack:** Go, PostgreSQL, React 19 + TypeScript + Vite, Kotlin, Jetpack Compose for TV, Media3/ExoPlayer, Coil 3, JUnit, Compose UI tests, Perfetto.

## Global Constraints

- Alcance: Admin web, contratos de administración necesarios, worker de preparación y cliente Android TV. No rediseñar el chrome ya aprobado del reproductor, ni cambiar sus botones, colores o layout.
- Una imagen de metadata es una imagen existente: película usa `poster_url` o `artwork_url`; episodio usa `thumbnail_url` o `artwork_url`. Una cadena vacía no cuenta.
- La validación exitosa de una fuente y el botón `Preparar para TV` preservan toda imagen existente y solo encolan `SCRUB_PREVIEW` en ese caso.
- El worker nunca puede sobrescribir una imagen existente, incluso si el trabajo fue encolado antes de que llegara metadata.
- `Recapturar portada` no será una acción normal ni estará detrás de `Reintentar preparación`. Si se conserva el endpoint administrativo actual, debe ser explícitamente destructivo y con confirmación separada en una iteración posterior.
- Películas, episodios y canales no comparten copy ni acciones falsas. Este plan añade el rail solo a `SERIES_EPISODE`.
- La referencia de Netflix se usa como patrón de TV: jerarquía cinematográfica, acción principal, selector de temporada y rail de episodios 16:9. No se usan marca, logotipo, textos ni assets de Netflix. La captura que aportaste se conserva como referencia de controles; el patrón de navegación arriba/abajo de TV también coincide con la guía de Netflix. [Netflix Help](https://help.netflix.com/es-es/node/372)
- No cambiar `TvPlayerConfig` ni tamaños de buffer sin una traza que relacione un corte con red, decoder, audio o UI.
- Todo texto nuevo va a `app/src/main/res/values/strings.xml`; no introducir strings literales visibles en composables.
- La corrección local de `playbackSourceContentUpdateSQL` para `episodes` se conserva y se prueba. `episodes` no tiene `updated_at`, por lo que volver a usarlo bloquearía todo el flujo de fuente.

## Comportamiento final acordado

| Evento | Sin imagen existente | Con poster/thumbnail/artwork existente |
| --- | --- | --- |
| Validar fuente válida | Encola `ARTWORK_CAPTURE` y `SCRUB_PREVIEW` | Encola solo `SCRUB_PREVIEW` |
| Preparar para TV / Reintentar | Encola ambos | Encola solo `SCRUB_PREVIEW` |
| Worker recibe captura atrasada | Captura y guarda | La marca completada sin ejecutar FFmpeg |
| Episodio al pulsar Back sin chrome | Pausa vídeo y abre ficha con temporada actual y rail | Igual; se muestra su `thumbnail_url` existente |

## Current code map and confirmed gaps

- `backend/internal/admin/application/service.go:568-570` y `:605` siempre solicitan ambos trabajos.
- `backend/internal/admin/adapters/postgres/repository.go:746-759` restablece cualquier trabajo con `ON CONFLICT`, sin consultar portada.
- `backend/internal/admin/application/media_processing.go:109-115` captura y `UpdateArtworkURL` escribe sin condición.
- `repository.go:703-730` ya distingue episodios, pero para ellos puede cambiar `artwork_url` aunque exista `thumbnail_url`; el cliente prioriza ese `artwork_url`.
- `admin/src/main.tsx:527-534` inventa dos trabajos al pulsar Preparar y consulta el backend cada 300 ms. Esto puede informar una captura que realmente se omitió.
- `PlayerExitDetails.kt:139-168` ya recibe `SeasonEpisodes`, pero renderiza botones verticales de 72 dp y no usa `Episode.thumbnailUrl`.
- `RemoteSeriesRepository.kt:58-76` ya mapea `artworkUrl ?: thumbnailUrl`; no hace falta cambiar contrato de catálogo para mostrar fotos.
- `PlayerViewModel.kt:165-191` obtiene detalle, progreso y similares en serie al abrir la salida. `PlayerScreen.kt:489-542` y `PlayerControlsOverlay.kt:91-101` mantienen dos ticks independientes de posición.
- No hay una traza Perfetto aportada. Por ello no se atribuye el rayado o el lag a Compose, Media3, GPU, codec o audio sin medirlos.

## File structure

- `backend/internal/admin/application/service.go` decide qué trabajo es legítimo y devuelve el resultado de la cola al caso de uso.
- `backend/internal/admin/adapters/postgres/repository.go` consulta y escribe imágenes con condiciones atómicas; no contiene reglas visuales ni decisiones de UI.
- `backend/internal/admin/application/media_processing.go` aplica la segunda barrera contra carreras antes de usar FFmpeg.
- `backend/internal/admin/adapters/http/handler.go` y `backend/cmd/api/main.go` publican el resultado real para películas y episodios.
- `admin/src/main.tsx` presenta ese resultado y no inventa tareas; `admin/src/styles.css` conserva el sistema visual existente.
- `PlayerExitDetailsState.kt` contiene solo estado inmutable de salida; `PlayerViewModel.kt` carga y cancela datos; `EpisodeExitRail.kt` renderiza y navega tarjetas visibles.
- `PlayerScreen.kt` será el único propietario del reloj UI del reproductor si la traza demuestra duplicación; `PlayerControlsOverlay.kt` será consumidor pasivo de ese estado.
- `RemoteSeriesRepository.kt`, DTOs y endpoints de catálogo no se modifican: ya transportan las miniaturas necesarias.

---

### Task 1: Fijar el contrato de preparación que preserva imágenes

**Files:**

- Modify: `backend/internal/admin/application/service.go:240-270, 550-611`
- Modify: `backend/internal/admin/application/service_test.go:105-153, 415-460`
- Modify: `backend/internal/admin/application/media_processing.go:10-40`
- Test: `backend/internal/admin/application/service_test.go`

**Interfaces:**

- Add `ArtworkPresence(ctx context.Context, entityType, entityID string) (bool, error)` to `Repository` and `MediaProcessingRepository`.
- Add `QueueMediaProcessing(ctx context.Context, entityType, entityID string, jobTypes ...string) error`; retain this name, but callers pass only work that is actually needed.
- Add pure helper `preparationJobs(hasArtwork bool) []string` returning `{ARTWORK_CAPTURE, SCRUB_PREVIEW}` or `{SCRUB_PREVIEW}`.
- Add `MediaProcessingQueueResult{QueuedJobTypes []string, ArtworkPreserved bool}`. Task 1 keeps the public HTTP response unchanged; Task 3 exposes this type to Admin.

- [ ] **Step 1: Write the failing service tests**

```go
func TestValidEpisodeSourceWithMetadataImageQueuesOnlyScrubPreview(t *testing.T) {
    repository := &repositorySpy{
        source: PlaybackSource{ID: "source-1", URL: "https://vod.test/e1.mp4", Type: "MP4"},
        artworkPresent: true,
    }
    service := NewService(repository, metadataStub{}).
        WithSourceValidator(sourceValidatorStub{result: SourceValidation{Status: "VALID"}})

    _, err := service.ValidateSource(context.Background(), Actor{ID: "admin-1", Role: domain.RoleContentManager}, "EPISODE", "episode-1")

    if err != nil { t.Fatal(err) }
    if !reflect.DeepEqual([]string{ProcessingJobScrubPreview}, repository.queuedProcessing) {
        t.Fatalf("queued jobs=%v", repository.queuedProcessing)
    }
}

func TestRetryWithoutArtworkQueuesCaptureAndScrubPreview(t *testing.T) {
    repository := &repositorySpy{sourceStatus: "VALID", artworkPresent: false}
    err := NewService(repository, metadataStub{}).RetryMediaProcessing(context.Background(), Actor{ID: "admin-1", Role: domain.RoleContentManager}, "MOVIE", "movie-1")
    if err != nil { t.Fatal(err) }
    if !reflect.DeepEqual([]string{ProcessingJobArtwork, ProcessingJobScrubPreview}, repository.queuedProcessing) {
        t.Fatalf("queued jobs=%v", repository.queuedProcessing)
    }
}
```

- [ ] **Step 2: Run the focused test before implementation**

Run: `GOCACHE=/tmp/tcgo-go-cache go test ./internal/admin/application -run 'Test(ValidEpisodeSourceWithMetadataImageQueuesOnlyScrubPreview|RetryWithoutArtworkQueuesCaptureAndScrubPreview)' -count=1`

Expected: FAIL because the repository spy has no artwork presence and both paths always enqueue artwork.

- [ ] **Step 3: Implement the one preparation decision**

```go
func preparationJobs(hasArtwork bool) []string {
    if hasArtwork {
        return []string{ProcessingJobScrubPreview}
    }
    return []string{ProcessingJobArtwork, ProcessingJobScrubPreview}
}

func (service Service) queuePreparation(ctx context.Context, entityType, entityID string) (MediaProcessingQueueResult, error) {
    hasArtwork, err := service.repository.ArtworkPresence(ctx, entityType, entityID)
    if err != nil { return MediaProcessingQueueResult{}, err }
    jobs := preparationJobs(hasArtwork)
    if err := service.repository.QueueMediaProcessing(ctx, entityType, entityID, jobs...); err != nil {
        return MediaProcessingQueueResult{}, err
    }
    return MediaProcessingQueueResult{QueuedJobTypes: jobs, ArtworkPreserved: hasArtwork}, nil
}
```

Call `queuePreparation` from the valid branch of `ValidateSource` and from `RetryMediaProcessing`, discarding the result until Task 3. Preserve the episode intro-detection call after queuing. Add `artworkPresent bool` and `ArtworkPresence` to `repositorySpy`, and add `reflect` to `service_test.go`; no test should inspect an implementation query.

- [ ] **Step 4: Verify focused and package tests**

Run: `GOCACHE=/tmp/tcgo-go-cache go test ./internal/admin/application -count=1`

Expected: PASS. Existing invalid-source and permission tests remain green.

- [ ] **Step 5: Commit**

```bash
git add backend/internal/admin/application/service.go backend/internal/admin/application/service_test.go backend/internal/admin/application/media_processing.go
git commit -m "feat: skip artwork jobs when metadata already has an image"
```

### Task 2: Hacer la presencia y escritura de artwork atómicas en PostgreSQL

**Files:**

- Modify: `backend/internal/admin/adapters/postgres/repository.go:703-759`
- Modify: `backend/internal/admin/application/media_processing.go:28-128`
- Modify: `backend/internal/admin/application/media_processing_worker_test.go`
- Modify: `backend/internal/admin/adapters/postgres/repository_playback_source_test.go`

**Interfaces:**

- Implement `ArtworkPresence` with the following exact source of truth:
  - `MOVIE`: `artwork_url` or `poster_url` after `BTRIM`.
  - `EPISODE`: `artwork_url` or `thumbnail_url` after `BTRIM`.
- Replace `UpdateArtworkURL` in the worker interface with `SetArtworkIfMissing(ctx, entityType, entityID, artworkURL string) (stored bool, err error)`.
- Retain a separate force-only `UpdateArtworkURL` for the existing explicit `recapture-thumbnail` endpoint. It must not be called by source validation, retry, or the normal worker.

- [ ] **Step 1: Write worker race tests**

```go
func TestArtworkJobSkipsCaptureWhenArtworkAppearsBeforeWorkerRuns(t *testing.T) {
    repository := &processingRepositorySpy{
        jobs: []MediaProcessingJob{{ID: "job-1", EntityType: "EPISODE", EntityID: "episode-1", JobType: ProcessingJobArtwork}},
        artworkPresent: true,
    }
    processor := &processingCaptureStub{artworkURL: "/assets/new.jpg"}

    result, err := NewMediaProcessingWorker(repository, processor).RunBatch(context.Background(), 1)

    if err != nil { t.Fatal(err) }
    if result.Completed != 1 || processor.artworkCalls != 0 || repository.setArtworkCalls != 0 {
        t.Fatalf("job must preserve artwork: %#v", result)
    }
}

func TestArtworkJobDoesNotReplaceImageLostInConcurrentWrite(t *testing.T) {
    repository := &processingRepositorySpy{
        jobs: []MediaProcessingJob{{ID: "job-2", EntityType: "MOVIE", EntityID: "movie-1", JobType: ProcessingJobArtwork}},
        artworkPresent: false,
        storeArtwork: false,
    }
    processor := &processingCaptureStub{artworkURL: "/assets/captured.jpg"}

    _, err := NewMediaProcessingWorker(repository, processor).RunBatch(context.Background(), 1)

    if err != nil { t.Fatal(err) }
    if processor.artworkCalls != 1 || repository.setArtworkCalls != 1 { t.Fatal("capture/write path was not attempted") }
    if repository.storedArtwork { t.Fatal("existing image was replaced") }
}
```

- [ ] **Step 2: Run the worker tests before implementation**

Run: `GOCACHE=/tmp/tcgo-go-cache go test ./internal/admin/application -run 'TestArtworkJob' -count=1`

Expected: FAIL because `MediaProcessingRepository` cannot query presence or conditional-write artwork.

- [ ] **Step 3: Implement database guards**

Use a fixed entity switch, never interpolate untrusted table names. The query shape must be equivalent to:

```sql
-- EPISODE
SELECT EXISTS (
  SELECT 1 FROM episodes
  WHERE id = $1
    AND COALESCE(NULLIF(BTRIM(artwork_url), ''), NULLIF(BTRIM(thumbnail_url), '')) IS NOT NULL
);

UPDATE episodes
SET artwork_url = $2,
    thumbnail_url = COALESCE(NULLIF(BTRIM(thumbnail_url), ''), $2)
WHERE id = $1
  AND COALESCE(NULLIF(BTRIM(artwork_url), ''), NULLIF(BTRIM(thumbnail_url), '')) IS NULL;
```

Use the equivalent movie condition with `poster_url`. Return `RowsAffected() == 1` from `SetArtworkIfMissing`. Extend `processingRepositorySpy` with `artworkPresent`, `storeArtwork`, `setArtworkCalls` and `storedArtwork`; make `processingCaptureStub` a pointer receiver with `artworkCalls`. In the worker, check `ArtworkPresence` before `CaptureArtwork`; after capturing, call `SetArtworkIfMissing` and treat `stored=false` as a successful preservation, not a failed job. Keep `SavePreviewThumbnails` unconditional because a source replacement must refresh scrub sprites.

Keep `playbackSourceContentUpdateSQL("episodes", ...)` without `updated_at`, and keep its regression test. It is a prerequisite for an episode link to reach validation and preparation.

- [ ] **Step 4: Verify backend behavior**

Run: `GOCACHE=/tmp/tcgo-go-cache go test ./internal/admin/application ./internal/admin/adapters/postgres -count=1`

Expected: PASS. A unit test confirms episode source SQL never contains `updated_at`; worker tests confirm two preservation points.

- [ ] **Step 5: Commit**

```bash
git add backend/internal/admin/adapters/postgres/repository.go backend/internal/admin/adapters/postgres/repository_playback_source_test.go backend/internal/admin/application/media_processing.go backend/internal/admin/application/media_processing_worker_test.go
git commit -m "fix: preserve existing artwork during media preparation"
```

### Task 3: Mostrar en Admin solo el trabajo real y reducir polling inútil

**Files:**

- Modify: `backend/internal/admin/application/service.go:550-611`
- Modify: `backend/internal/admin/adapters/http/handler.go:88-105`
- Modify: `backend/cmd/api/main.go:239-245`
- Modify: `admin/src/main.tsx:491-593, 635-715, 2199-2229`
- Modify: `admin/src/styles.css:323-350, 1090-1110`
- Test: `backend/internal/admin/application/service_test.go`
- Test: `admin/package.json` only if a lightweight test runner is deliberately introduced. Otherwise verify with `npm run build` and manual workflow below; do not add a test dependency solely for this panel.

**Interfaces:**

- `RetryMediaProcessing` returns `MediaProcessingQueueResult{QueuedJobTypes []string, ArtworkPreserved bool}`.
- `POST /v1/admin/{movies|episodes}/{id}/processing/retry` responds `202` with that JSON object.
- `ValidateSource` includes the same result only after status `VALID`; for invalid sources it returns an empty queue result.

- [ ] **Step 1: Extend the backend service tests**

```go
func TestRetryReportsPreservedArtworkAndOnlyQueuedScrub(t *testing.T) {
    repository := &repositorySpy{sourceStatus: "VALID", artworkPresent: true}
    result, err := NewService(repository, metadataStub{}).
        RetryMediaProcessing(context.Background(), Actor{ID: "admin-1", Role: domain.RoleContentManager}, "EPISODE", "episode-1")

    if err != nil { t.Fatal(err) }
    if !result.ArtworkPreserved || !reflect.DeepEqual(result.QueuedJobTypes, []string{ProcessingJobScrubPreview}) {
        t.Fatalf("queue result=%#v", result)
    }
}
```

- [ ] **Step 2: Run test before changing HTTP/UI**

Run: `GOCACHE=/tmp/tcgo-go-cache go test ./internal/admin/application -run TestRetryReportsPreservedArtworkAndOnlyQueuedScrub -count=1`

Expected: FAIL because retry returns only `error`. Add `reflect` to the test imports with the implementation.

- [ ] **Step 3: Change the response and Admin component**

Replace the synthetic jobs in `ProcessingStatus` with server truth. Its minimal prop contract is:

```tsx
type PreparationResult = {
  queued_job_types: Array<"ARTWORK_CAPTURE" | "SCRUB_PREVIEW">;
  artwork_preserved: boolean;
};

<ProcessingStatus
  session={session}
  entityType="episodes"
  entityId={episode.id}
  existingArtwork={Boolean(episode.artwork_url || episode.thumbnail_url)}
  onMessage={setMessage}
/>
```

On a successful retry, call `load()` immediately, show `"Portada existente conservada. Generando fotogramas para adelantar."` if `artwork_preserved`, and poll only while the last real response contains `PENDING` or `RUNNING`. Use a 1,000 ms interval, cancel it on unmount and after terminal state. Do not poll at all for an empty queue.

For movies pass `Boolean(item.artwork_url || item.poster_url)`. Update all success messages for source edits, individual episode creation and bulk creation so they say `"portada existente conservada; se generan fotogramas"` only when the API reports preservation. Never promise a generated cover before the worker confirms it.

Keep the current channel `Capturar imagen` behavior separate: live channels are not part of `media_processing_jobs` and their image capture must not be altered by this feature.

- [ ] **Step 4: Build and manually verify Admin**

Run: `npm --prefix admin run build`

Expected: PASS.

Manual checks:

1. Create an episode with `thumbnail_url`; validate its MP4. The row shows only `Fotogramas al adelantar` and its image does not change.
2. Create an episode with neither image. The row shows both real jobs, then receives the captured image.
3. Press `Preparar para TV` twice with an existing image. No `ARTWORK_CAPTURE` job is returned and the network panel polls no faster than once per second.
4. Confirm a failed `SCRUB_PREVIEW` exposes `Reintentar preparación`; it does not recreate `ARTWORK_CAPTURE` when an image is present.

- [ ] **Step 5: Commit**

```bash
git add backend/internal/admin/application/service.go backend/internal/admin/application/service_test.go backend/internal/admin/adapters/http/handler.go backend/cmd/api/main.go admin/src/main.tsx admin/src/styles.css
git commit -m "feat: report preserved artwork in admin preparation"
```

### Task 4: Modelar una salida de episodio que use la temporada actual

**Files:**

- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/player/PlayerExitDetailsState.kt`
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/player/PlayerViewModel.kt:97-198`
- Modify: `app/src/test/java/com/tecnocable/go/presentation/screens/player/PlayerViewModelTest.kt:120-220`

**Interfaces:**

- Add immutable `EpisodeExitItem(val episode: Episode, val isCurrent: Boolean, val progress: Float?)`.
- Add `currentEpisode: EpisodeExitItem?` and `seasonEpisodes: List<EpisodeExitItem>` to `PlayerExitDetailsState`.
- Keep `selectedSeason: SeasonEpisodes?` as the season selector source; it chooses `content.seasonNumber`, then the first season as fallback.

- [ ] **Step 1: Add mapper tests**

```kotlin
@Test
fun exitDetailsUsesCurrentSeasonAndCurrentEpisodeThumbnail() {
    val state = buildPlayerExitDetails(content = episodeFour(), detail = detailWithSeasonTwo(), progress = progressAt(420), similar = emptyList())

    assertEquals("season-2", state.selectedSeason?.season?.id)
    assertEquals("episode-4", state.currentEpisode?.episode?.id)
    assertEquals("thumb-4.jpg", state.currentEpisode?.episode?.thumbnailUrl)
    assertEquals(420f / 1_200f, state.currentEpisode?.progress)
}

@Test
fun movieExitDetailsDoNotCreateEpisodeRailState() {
    val state = buildPlayerExitDetails(movieContent(), null, progressAt(20), emptyList())

    assertNull(state.currentEpisode)
    assertTrue(state.seasonEpisodes.isEmpty())
}
```

- [ ] **Step 2: Run failing tests**

Run: `./gradlew :app:testStagingDebugUnitTest --tests '*PlayerViewModelTest'`

Expected: FAIL because the state has no current episode card or rail items.

- [ ] **Step 3: Implement stable exit data loading**

Create the initial exit state from the current in-memory position immediately. Start one cancellable `exitDetailsJob` for `getSeriesDetail`; when it returns, merge detail into the state while retaining the selected season and current progress. Start `getSimilarSeries` only after the initial state is visible, then update only `similar`.

Use this cancellation rule:

```kotlin
private var exitDetailsJob: Job? = null

fun clearExitDetails() {
    exitDetailsJob?.cancel()
    exitDetailsJob = null
    _exitDetails.value = null
}
```

Do not call `getProgress` before showing the exit sheet when `currentDurationSec > 0`; that value is already authoritative for this paused session. It avoids an unnecessary request in the critical Back transition. `SeriesDetail` already carries all episode URLs, so add no catalog endpoint and no per-card network request.

- [ ] **Step 4: Run mapper and remote mapping tests**

Run: `./gradlew :app:testStagingDebugUnitTest --tests '*PlayerViewModelTest' --tests '*RemoteSeriesRepositoryTest'`

Expected: PASS. The fallback remains safe when a season has no episodes or an image URL is null.

- [ ] **Step 5: Commit**

```bash
git add app/src/main/java/com/tecnocable/go/presentation/screens/player/PlayerExitDetailsState.kt app/src/main/java/com/tecnocable/go/presentation/screens/player/PlayerViewModel.kt app/src/test/java/com/tecnocable/go/presentation/screens/player/PlayerViewModelTest.kt
git commit -m "feat: prepare current season episode rail state"
```

### Task 5: Reemplazar la lista de salida por una ficha TV con fotos de episodios

**Files:**

- Create: `app/src/main/java/com/tecnocable/go/presentation/screens/player/components/EpisodeExitRail.kt`
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/player/components/PlayerExitDetails.kt:45-180`
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/player/PlayerScreen.kt:757-774`
- Modify: `app/src/main/res/values/strings.xml`
- Test: `app/src/androidTest/java/com/tecnocable/go/PlayerScreenTest.kt`

**Visual and interaction specification:**

- The paused video remains behind the exit screen. Use one backdrop only, supplied by `PlayerExitDetails`; remove the redundant full-screen `AsyncImage` from the active `PlayerScreen` path while the `PlayerSurface` is attached.
- Content column: `start=64.dp`, `end=64.dp`, `top=52.dp`, width up to `1,792.dp` at 1080p. The copy column is at most `680.dp`; rails use available width.
- Header order: small `Serie`, series title, metadata/advisories, two lines maximum of synopsis, then `Continuar episodio` and `Temporada N`. Do not show `Ver temporada` for a movie or live channel.
- The current episode card appears before the rail: image 16:9, `320.dp x 180.dp`, episode label `T2:E4`, title, runtime, and a cyan progress line only when current progress exists.
- The rail title is `Temporada N`; it follows the current season selector. Each lazy item is 16:9 at `288.dp x 162.dp`, with image, episode number, title and duration. Missing image uses the existing dark image placeholder, not a generated poster.
- Focus is visual only: white/neutral 2 dp outline, background alpha at most 0.14, transform scale at most `1.04f`; cyan remains reserved for progress and selected information. No permanent blue border.
- D-pad: initial focus is `Continuar episodio`; Down enters the season selector, then Down enters the current episode/rail; Left/Right stay in the active row; Up returns predictably to the preceding row. Back from this screen saves progress and returns to the prior navigation destination. Selecting an episode saves progress then uses existing `onPlayNextEpisode(id)`.

- [ ] **Step 1: Write failing UI tests**

```kotlin
@Test
fun seriesExitShowsCurrentEpisodeImageAndSeasonRail() {
    composeRule.setContent { TecnocableTheme { PlayerExitDetails(state = seriesExitState(), content = episodeFour(), onResume = {}, onEpisode = {}, onBack = {}) } }

    composeRule.onNodeWithTag("exit-current-episode").assertIsDisplayed()
    composeRule.onNodeWithTag("exit-episode-episode-4").assertIsDisplayed()
    composeRule.onNodeWithText("Temporada 2").assertIsDisplayed()
}

@Test
fun movieExitDoesNotExposeSeasonRail() {
    composeRule.setContent { TecnocableTheme { PlayerExitDetails(state = movieExitState(), content = movieContent(), onResume = {}, onBack = {}) } }

    composeRule.onNodeWithTag("exit-season-rail").assertDoesNotExist()
}
```

- [ ] **Step 2: Run tests before rendering the rail**

Run: `./gradlew :app:connectedStagingDebugAndroidTest --tests '*PlayerScreenTest'`

Expected: FAIL because there are no episode image tags and the exit screen is a vertical button list.

- [ ] **Step 3: Implement `EpisodeExitRail` with bounded image work**

`EpisodeExitRail` consumes `List<EpisodeExitItem>`, uses `LazyRow(key = { it.episode.id })`, and renders only visible cards. Pass each URL through Coil with its 16:9 constraints; do not prefetch a whole season. The focus callback can prefetch only the next two cards and must cancel that prefetch when selection or the composable changes.

`PlayerExitDetails` owns `selectedSeason` locally, initialized from `state.selectedSeason`. Season buttons update that local state and the rail. Delete the existing `LazyColumn.items(season.episodes)` button list. Keep `SimilarTitlesRail` below the episode rail, but request its data after the main detail has drawn as specified in Task 4.

Use `AnimatedVisibility` only for the entire exit overlay with `fadeIn/fadeOut` under 200 ms. Do not animate on D-pad focus, size, padding, card width or card height.

- [ ] **Step 4: Verify TV navigation and rendering**

Run: `./gradlew :app:connectedStagingDebugAndroidTest --tests '*PlayerScreenTest' --tests '*PlayerControlsOverlayTest'`

Expected: PASS.

Manual 1920x1080 validation:

1. Play episode 4 of season 2, hide controls, press Back. The paused frame stays visible and episode 4 thumbnail appears in the first card.
2. Move Down then Right across at least six episodes. Focus never falls into the player below or vanishes.
3. Select episode 5. The current position is saved before navigation and only episode 5 opens.
4. Play a movie and a channel. Neither exposes season controls or episode cards.

- [ ] **Step 5: Commit**

```bash
git add app/src/main/java/com/tecnocable/go/presentation/screens/player/components/EpisodeExitRail.kt app/src/main/java/com/tecnocable/go/presentation/screens/player/components/PlayerExitDetails.kt app/src/main/java/com/tecnocable/go/presentation/screens/player/PlayerScreen.kt app/src/main/res/values/strings.xml app/src/androidTest/java/com/tecnocable/go/PlayerScreenTest.kt
git commit -m "feat: show episode thumbnails in tv exit details"
```

### Task 6: Medir el lag antes de tocar buffer, audio o decoder

**Files:**

- Create: `docs/verification/player-performance-baseline.md`
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/player/PlayerScreen.kt:320-820` only after the measurements identify UI work.
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/player/components/PlayerControlsOverlay.kt:74-180` only after the measurements identify duplicated UI state.
- Test: `app/src/test/java/com/tecnocable/go/presentation/screens/player/PlayerControlStateTest.kt`
- Test: `app/src/androidTest/java/com/tecnocable/go/PlayerScreenTest.kt`

**Measurement protocol:**

1. Build `staging` once and test both the reported emulator and one physical Android TV if available.
2. Record separate 30-second Perfetto traces for: idle Home, opening a 1080p MP4, opening/closing player chrome ten times, opening exit details and moving across 20 episode cards, and changing audio/subtitle/speed options.
3. Capture app process, main thread, RenderThread, SurfaceFlinger, GPU, `MediaCodec`, audio, network and memory counters. Mark exact timestamps of every visible line, audio cut, frame stall and control delay.
4. For each trace, record `droppedFrames`, `audioUnderruns`, player error code, heap growth, p95 UI-frame duration and number of active `PlayerSurface` instances. A missing trace is a gap, not proof that a code path is guilty. Android documents Perfetto tracing and Media3 analytics as the appropriate evidence sources. [Android performance tracing](https://developer.android.com/topic/performance/tracing), [Media3 analytics](https://developer.android.com/media/media3/exoplayer/analytics)

- [ ] **Step 1: Add a reproducible baseline document**

Create this exact table in `docs/verification/player-performance-baseline.md` and fill it from the traces, without invented values:

```markdown
| Scenario | Device/build | Trace path | Symptom timestamp | Main/Render/GPU finding | MediaCodec finding | Audio finding | Decision |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Home idle | | | | | | | |
| 1080p playback | | | | | | | |
| Chrome D-pad | | | | | | | |
| Exit episode rail | | | | | | | |
| Tracks/options | | | | | | | |
```

- [ ] **Step 2: Run existing behavioral tests before optimization**

Run: `./gradlew :app:testStagingDebugUnitTest :app:connectedStagingDebugAndroidTest --tests '*Player*Test'`

Expected: PASS or a list of pre-existing unrelated failures. Do not treat an emulator-only rendering artifact as a decoder fix without trace support.

- [ ] **Step 3: Apply the smallest repair only if trace shows duplicate Compose clock work**

If the trace and recomposition counters show duplicate player-clock invalidations, create one internal immutable snapshot:

```kotlin
internal data class PlayerRuntimeSnapshot(
    val positionMs: Long = 0L,
    val durationMs: Long = 0L,
    val isPlaying: Boolean = false,
    val isSeekable: Boolean = false,
    val playbackState: Int = Player.STATE_IDLE,
)
```

`PlayerScreen` becomes its sole producer: sample every 500 ms only while chrome or scrub is visible, otherwise every 1,000 ms while playback is active. It also drives progress persistence, intro/credits visibility and next-episode eligibility. `PlayerControlsOverlay` receives the snapshot and removes its own position polling loop. Do not update a `mutableStateOf` when the immutable snapshot is equal to the current value.

If the trace instead shows codec, audio or network starvation, keep Compose unchanged and document the evidence. For codec pressure, first verify there is exactly one active main `ExoPlayer` and catalog previews remain disabled. For audio underruns, record the selected track and renderer error before considering audio attributes. For network buffering, compare bitrate and response timing before increasing buffers.

- [ ] **Step 4: Re-measure exactly the affected scenario**

Run: `./gradlew :app:testStagingDebugUnitTest --tests '*PlayerControlStateTest' --tests '*TvPlayerConfigTest'`

Expected: PASS.

Record a second Perfetto trace with the same script and add a Before/After row. Accept the optimization only if it reduces work at the measured boundary without changing playback correctness, D-pad behavior, selected track, progress saving, video rendering or audio focus.

- [ ] **Step 5: Commit measured changes separately**

```bash
git add docs/verification/player-performance-baseline.md app/src/main/java/com/tecnocable/go/presentation/screens/player/PlayerScreen.kt app/src/main/java/com/tecnocable/go/presentation/screens/player/components/PlayerControlsOverlay.kt app/src/test/java/com/tecnocable/go/presentation/screens/player/PlayerControlStateTest.kt app/src/androidTest/java/com/tecnocable/go/PlayerScreenTest.kt
git commit -m "perf: remove measured player ui work"
```

### Task 7: Verificar el flujo completo y publicar sin regresión

**Files:**

- Modify: `docs/verification/player-premium.md`
- Modify: `docs/verification/player-performance-baseline.md`

- [ ] **Step 1: Run complete backend and Admin verification**

Run: `GOCACHE=/tmp/tcgo-go-cache go test ./...`

Expected: PASS.

Run: `npm --prefix admin run build`

Expected: PASS.

- [ ] **Step 2: Run Android verification**

Run: `./gradlew :app:testStagingDebugUnitTest :app:assembleStagingDebug`

Expected: PASS.

Run: `./gradlew :app:connectedStagingDebugAndroidTest --tests '*Player*Test'`

Expected: PASS. If a known unrelated Home test fails, record its full test name separately; do not classify it as a player regression.

- [ ] **Step 3: Execute acceptance flows**

1. Movie imported with metadata poster, attach a valid link, validate, press Preparar. Poster stays unchanged and only preview sprites regenerate.
2. Episode imported with metadata thumbnail, replace its link, validate, press Preparar. Episode still shown in Admin and TV with the original thumbnail.
3. Episode without an image gets exactly one captured artwork after source validation, then its scrub frames.
4. Repeated retry never replaces a preserved image and never produces two active jobs of the same type.
5. Episode Back opens the season containing the playing episode, with its image, title, duration and current progress.
6. Movie and channel Back never show episode rails.
7. Video and sound remain stable through the trace scenarios in Task 6.

- [ ] **Step 4: Commit verification evidence**

```bash
git add docs/verification/player-premium.md docs/verification/player-performance-baseline.md
git commit -m "docs: verify artwork preservation and tv episode exit"
```

## Self-review

- Preservation on initial validation, manual preparation, retry, delayed worker execution and conditional database write is covered by Tasks 1 and 2.
- Admin reflects only real jobs, exposes no accidental recapture path and stops 300 ms polling in Task 3.
- Episode photo, season context, D-pad contract and movie/channel exclusion are covered by Tasks 4 and 5.
- The performance section requires evidence before changing Media3 buffers or audio, and targets the concrete duplicate-clock and exit-loading observations from current code in Task 6.
- No new catalog endpoint, no schema migration and no Netflix-branded element are required for the planned rail.
