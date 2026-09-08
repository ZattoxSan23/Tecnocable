# Corrección de foco D-pad y subtítulos del reproductor TV — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Hacer que las flechas del mando naveguen de forma determinista desde el video hacia los controles inferiores y dejar una arquitectura de subtítulos funcional para HLS, MP4 y episodios.

**Architecture:** El reproductor tendrá cuatro zonas de foco: video, controles centrales, acciones inferiores y panel de opciones. La raíz solo procesará teclas globales cuando el foco esté en el video; cuando el chrome esté visible, los botones Compose TV recibirán las flechas mediante `focusProperties`. Los subtítulos se obtendrán primero del manifiesto HLS/DASH y, cuando el stream no los publique, desde una lista de pistas autorizadas por `POST /v1/playbacks`.

**Tech Stack:** Kotlin, Jetpack Compose for TV, `androidx.tv:tv-material`, Media3/ExoPlayer, Retrofit, kotlinx.serialization, Go, PostgreSQL y Goose migrations.

## Global Constraints

- El primer `ArrowUp` solo muestra controles pequeños; no abre metadata grande.
- Con controles visibles, `ArrowDown` baja a la primera acción inferior; no oculta controles.
- Con controles visibles, `ArrowLeft`/`ArrowRight` navegan entre botones. El seek rápido queda para el video sin foco o las teclas dedicadas de rebobinar/avanzar.
- Velocidad, audio, subtítulos y calidad deben modificar el `Player` real.
- Películas no muestran episodios; canales en vivo no muestran velocidad, progreso VOD ni calidad VOD.
- Foco blanco/translúcido; no borde azul/cian como indicación principal.
- Todo texto nuevo visible sale de `strings.xml` en español.
- Solo una `PlayerSurface` activa en la pantalla de reproducción; previews del catálogo permanecen desactivados.
- El cliente no consulta APIs públicas de subtítulos de terceros durante la reproducción.
- No se revierten cambios no relacionados del worktree.

## Diagnóstico confirmado

1. `PlayerControlState.kt:76-85` convierte `DirectionDown` en `HideControls` cuando el modo es `PLAYBACK`.
2. Esa misma rama convierte las flechas horizontales en scrubbing aun con controles visibles.
3. `PlayerScreen.kt:545-669` instala `onPreviewKeyEvent` en una raíz que conserva el foco en `screenFocus` y procesa el `KeyUp` antes de que los botones hijos naveguen.
4. `PlayerControlsOverlay.kt:111-112` solicita Play/Pause solo al entrar en `optionsFocused`; el primer `ArrowUp` deja los controles visibles sin mover el foco.
5. `PlayerOptionsSheet.kt:88` vuelve a enfocar “Cerrar” cada vez que cambia la sección.
6. `PlaybackInfo`, `PlaybackDto` y `toMediaItem()` no tienen pistas externas. El panel actual solo puede mostrar pistas que Media3 detecte desde HLS/DASH.
7. El contrato backend de `PlaybackInfo` en `backend/api/openapi.yaml:739-765` solo expone URL, protocolo, expiración, thumbnails y `video_presentation`.

## Task 1: Corregir la máquina de teclas

**Files:**

- Modify: `app/src/test/java/com/tecnocable/go/presentation/screens/player/PlayerControlStateTest.kt`
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/player/PlayerControlState.kt`

**Interfaces:** conservar `reducePlayerKey(state, key, seekable, isLive): PlayerKeyDecision`; eliminar `OPTIONS` como estado intermedio y conservar `PLAYBACK`, `SCRUBBING`, `SETTINGS` y `EXIT_DETAILS`.

- [ ] **Step 1: Escribir las pruebas rojas**

Actualizar la expectativa antigua de “segunda flecha arriba abre opciones” y añadir:

```kotlin
@Test
fun firstUpShowsControlsAndVisibleChromeDelegatesVerticalNavigation() {
    assertEquals(PlayerKeyDecision.ShowControls,
        reducePlayerKey(PlayerInteractionState(), Key.DirectionUp, true, false))
    assertEquals(PlayerKeyDecision.PassThrough,
        reducePlayerKey(PlayerInteractionState(controlsVisible = true), Key.DirectionDown, true, false))
    assertEquals(PlayerKeyDecision.PassThrough,
        reducePlayerKey(PlayerInteractionState(controlsVisible = true), Key.DirectionUp, true, false))
}

@Test
fun visibleChromeDelegatesHorizontalNavigationInsteadOfStartingScrub() {
    val visible = PlayerInteractionState(controlsVisible = true)
    assertEquals(PlayerKeyDecision.PassThrough, reducePlayerKey(visible, Key.DirectionLeft, true, false))
    assertEquals(PlayerKeyDecision.PassThrough, reducePlayerKey(visible, Key.DirectionRight, true, false))
}

@Test
fun hiddenVodStillStartsScrubWithHorizontalDpad() {
    assertEquals(PlayerKeyDecision.BeginScrub(10_000L),
        reducePlayerKey(PlayerInteractionState(), Key.DirectionRight, true, false))
}
```

- [ ] **Step 2: Ejecutar y confirmar el fallo**

```bash
./gradlew :app:testStagingDebugUnitTest --tests '*PlayerControlStateTest'
```

Expected: FAIL porque `DirectionDown` devuelve `HideControls` y las flechas horizontales visibles devuelven `BeginScrub`.

- [ ] **Step 3: Implementar la regla mínima**

La rama `PLAYBACK` de `reducePlayerKey` debe priorizar la delegación cuando los controles estén visibles:

```kotlin
PlayerInteractionMode.PLAYBACK -> when {
    state.controlsVisible && key in setOf(
        Key.DirectionUp, Key.DirectionDown, Key.DirectionLeft, Key.DirectionRight,
        Key.DirectionCenter, Key.Enter, Key.NumPadEnter,
    ) -> PlayerKeyDecision.PassThrough
    key == Key.DirectionLeft || key == Key.MediaRewind ->
        if (seekable && !isLive) PlayerKeyDecision.BeginScrub(-10_000L) else PlayerKeyDecision.Consumed
    key == Key.DirectionRight || key == Key.MediaFastForward ->
        if (seekable && !isLive) PlayerKeyDecision.BeginScrub(10_000L) else PlayerKeyDecision.Consumed
    key == Key.DirectionUp -> PlayerKeyDecision.ShowControls
    key == Key.DirectionDown -> PlayerKeyDecision.Consumed
    key == Key.DirectionCenter || key == Key.Enter || key == Key.NumPadEnter || key == Key.MediaPlayPause ->
        PlayerKeyDecision.TogglePlay
    else -> PlayerKeyDecision.PassThrough
}
```

En `SETTINGS`, las flechas y confirmaciones devuelven `PassThrough`; `Back` queda para `BackHandler`. Las teclas dedicadas `MediaRewind` y `MediaFastForward` siguen siendo atajos de seek en la pantalla.

- [ ] **Step 4: Verificar verde**

```bash
./gradlew :app:testStagingDebugUnitTest --tests '*PlayerControlStateTest'
```

Expected: PASS.

## Task 2: Conectar el foco central con la fila inferior

**Files:**

- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/player/PlayerScreen.kt`
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/player/components/PlayerControlsOverlay.kt`
- Modify: `app/src/androidTest/java/com/tecnocable/go/PlayerControlsOverlayTest.kt`

**Interfaces:** eliminar `optionsFocused` de `PlayerControlsOverlay`; pasar `FocusRequester` a `PlayerBottomChrome`, `SecondaryActionsRow`, `PlayerIconButton` y `PlayerSecondaryButton` mediante `Modifier`.

- [ ] **Step 1: Añadir prueba instrumentada de recorrido**

```kotlin
composeRule.onNodeWithTag("player-play-pause")
    .requestFocus()
    .assertIsFocused()
    .performKeyInput { keyDown(Key.DirectionDown); keyUp(Key.DirectionDown) }

composeRule.onNodeWithTag("player-secondary-Speed").assertIsFocused()
    .performKeyInput { keyDown(Key.DirectionCenter); keyUp(Key.DirectionCenter) }
```

La prueba debe verificar también que `onOpenSpeed` se ejecuta. Añadir un caso que mueva `ArrowRight` a `player-secondary-AudioAndSubtitles` y confirme su callback.

- [ ] **Step 2: Ejecutar y confirmar el rojo**

```bash
./gradlew :app:assembleStagingDebugAndroidTest
```

Expected: no se obtiene foco en Speed porque el overlay no enfoca el transporte en el primer `ArrowUp` y la raíz consume las flechas.

- [ ] **Step 3: Crear requesters estables**

En `PlayerControlsOverlay`, crear una vez por `player`:

```kotlin
val backFocusRequester = remember(player) { FocusRequester() }
val seekBackFocusRequester = remember(player) { FocusRequester() }
val playFocusRequester = remember(player) { FocusRequester() }
val seekForwardFocusRequester = remember(player) { FocusRequester() }
val firstSecondaryFocusRequester = remember(player) { FocusRequester() }
```

Conectar el botón central así:

```kotlin
modifier = Modifier
    .focusRequester(playFocusRequester)
    .focusProperties {
        up = backFocusRequester
        down = firstSecondaryFocusRequester
        left = seekBackFocusRequester
        right = seekForwardFocusRequester
    }
```

El primer botón inferior usará `firstSecondaryFocusRequester`; cada botón de la fila usará `focusProperties { up = playFocusRequester }`; la fila tendrá `focusGroup()` para que sus botones se recorran horizontalmente.

- [ ] **Step 4: Enfocar Play/Pause al mostrar el chrome**

Reemplazar el efecto condicionado solo por `optionsFocused` con:

```kotlin
LaunchedEffect(showControls, controlsLocked, interactionKey) {
    if (!showControls || controlsLocked) return@LaunchedEffect
    withFrameNanos { }
    runCatching { playFocusRequester.requestFocus() }
}
```

El frame de espera garantiza que `AnimatedVisibility` ya insertó el botón antes de solicitar foco.

- [ ] **Step 5: Dejar pasar flechas y confirmación desde la raíz**

En `PlayerScreen`, antes de `reducePlayerKey`, usar:

```kotlin
val chromeVisible = interactionState.mode == PlayerInteractionMode.PLAYBACK &&
    interactionState.controlsVisible
val directionalOrConfirm = event.key in setOf(
    Key.DirectionUp, Key.DirectionDown, Key.DirectionLeft, Key.DirectionRight,
    Key.DirectionCenter, Key.Enter, Key.NumPadEnter,
)
if (interactionState.mode == PlayerInteractionMode.SETTINGS) return@onPreviewKeyEvent false
if (chromeVisible && directionalOrConfirm) return@onPreviewKeyEvent false
```

La raíz conserva `Back`, las teclas multimedia, el scrubbing sin controles y el modo `SCRUBBING`.

- [ ] **Step 6: Eliminar `OPTIONS` y validar**

Cerrar el panel y regresar desde `BackHandler` a `PlayerInteractionState(controlsVisible = true)`. No abrir opciones con una segunda flecha arriba; las opciones se abren seleccionando los botones de la fila inferior.

```bash
./gradlew :app:assembleStagingDebug :app:assembleStagingDebugAndroidTest
```

Expected: `ArrowUp` enfoca Play/Pause, `ArrowDown` enfoca la primera acción y `ArrowRight` recorre la fila.

## Task 3: Hacer funcional el panel de opciones con D-pad

**Files:**

- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/player/components/PlayerOptionsSheet.kt`
- Modify: `app/src/androidTest/java/com/tecnocable/go/PlayerOptionsSheetTest.kt`
- Modify: `app/src/main/res/values/strings.xml`

- [ ] **Step 1: Cubrir selección de velocidad real**

El test debe enfocar la pestaña Speed, bajar a las opciones y seleccionar 1,5x:

```kotlin
composeRule.onNodeWithTag("player-options-tab-Speed")
    .assertIsFocused()
    .performKeyInput { keyDown(Key.DirectionDown); keyUp(Key.DirectionDown) }
composeRule.onNodeWithTag("player-speed-1.5")
    .assertIsFocused()
    .performKeyInput { keyDown(Key.DirectionCenter); keyUp(Key.DirectionCenter) }
composeRule.runOnIdle { assertEquals(1.5f, player.playbackParameters.speed, .001f) }
```

Conservar los casos de live sin velocidad y VOD sin episodios.

- [ ] **Step 2: Enfocar la pestaña inicial correcta**

Dar tags `player-options-tab-Speed`, `player-options-tab-AudioAndSubtitles` y `player-options-tab-MoreOptions`. Solicitar foco al tab correspondiente a `initialSection` después de un frame; el foco ya no debe caer siempre en “Cerrar”. “Cerrar” debe ser accesible con `ArrowUp` y `Back`.

Usar `focusGroup()` en tabs y contenido. Mantener `rememberPlayerTrackSnapshot(player)` con `DisposableEffect(player)` para actualizar velocidad y pistas después de cada cambio.

- [ ] **Step 3: Mantener operaciones reales de Media3**

```kotlin
player.playbackParameters = player.playbackParameters.withSpeed(option.speed)

player.trackSelectionParameters = player.trackSelectionParameters.buildUpon()
    .setTrackTypeDisabled(type, false)
    .clearOverridesOfType(type)
    .addOverride(TrackSelectionOverride(group.mediaTrackGroup, trackIndex))
    .build()

player.trackSelectionParameters = player.trackSelectionParameters.buildUpon()
    .clearOverridesOfType(C.TRACK_TYPE_TEXT)
    .setTrackTypeDisabled(C.TRACK_TYPE_TEXT, true)
    .build()
```

Mostrar únicamente grupos soportados de `player.currentTracks`. Si no hay pistas, mostrar texto español de disponibilidad sin crear opciones falsas.

- [ ] **Step 4: Conservar el estilo premium**

Botón normal transparente, texto blanco, sin borde. Foco:

```kotlin
Modifier
    .background(Color.White.copy(alpha = .14f), MaterialTheme.shapes.small)
    .border(2.dp, Color.White.copy(alpha = .86f), MaterialTheme.shapes.small)
```

Selección persistente con fondo cian tenue (`alpha = .16f`) y sin contorno cian. Mantener panel abajo centrado con `fillMaxWidth(.86f)`, máximo 1120dp, padding horizontal 36dp, vertical 24dp y margen inferior 28dp.

## Task 4: Implementar subtítulos nativos y externos

**Files:**

- Create: `backend/migrations/000013_content_subtitle_tracks.sql`
- Modify: `backend/internal/playback/domain/playback.go`
- Modify: `backend/internal/playback/application/service.go`
- Modify: `backend/internal/playback/adapters/postgres/repository.go`
- Modify: `backend/internal/playback/adapters/http/handler.go`
- Modify: `backend/api/openapi.yaml`
- Modify: `app/src/main/java/com/tecnocable/go/data/remote/tv/TvDtos.kt`
- Modify: `app/src/main/java/com/tecnocable/go/domain/model/PlaybackInfo.kt`
- Modify: `app/src/main/java/com/tecnocable/go/data/remote/tv/RemotePlaybackRepository.kt`
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/player/PlayerScreen.kt`
- Create: `app/src/test/java/com/tecnocable/go/presentation/screens/player/PlaybackSubtitleMappingTest.kt`
- Modify: `app/src/test/java/com/tecnocable/go/data/remote/RemotePlaybackRepositoryTest.kt`

**Interfaces:**

```kotlin
data class SubtitleTrack(
    val id: String,
    val label: String,
    val language: String?,
    val url: String,
    val mimeType: String,
    val forced: Boolean = false,
    val isDefault: Boolean = false,
)
```

El `PlaybackDto` y `POST /v1/playbacks` añadirán `subtitle_tracks`, opcional y vacío por defecto:

```json
{
  "id": "subtitle-es",
  "label": "Español",
  "language": "es",
  "url": "https://cdn.example/signed/subtitle-es.vtt",
  "mime_type": "text/vtt",
  "forced": false,
  "default": true
}
```

- [ ] **Step 1: Crear persistencia**

```sql
CREATE TABLE content_subtitle_tracks (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    content_type TEXT NOT NULL CHECK (content_type IN ('MOVIE', 'EPISODE', 'CHANNEL')),
    content_id UUID NOT NULL,
    label TEXT NOT NULL,
    language TEXT,
    asset_url TEXT NOT NULL,
    mime_type TEXT NOT NULL CHECK (mime_type IN ('text/vtt', 'application/ttml+xml', 'application/x-subrip')),
    forced BOOLEAN NOT NULL DEFAULT FALSE,
    is_default BOOLEAN NOT NULL DEFAULT FALSE,
    active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (content_type, content_id, label, language)
);
CREATE INDEX content_subtitle_tracks_lookup
    ON content_subtitle_tracks (content_type, content_id)
    WHERE active = TRUE;
```

La URL se guarda bajo control del backend/CDN. La respuesta devuelve una URL firmada con expiración no superior a `PlaybackInfo`; nunca devuelve tokens administrativos ni rutas internas.

- [ ] **Step 2: Propagar pistas autorizadas**

Extender `domain.Content`, `domain.Info` y `FindAvailable` para cargar `[]SubtitleTrack`. `Service.Create` las adjunta después de validar cliente, perfil, contenido, parental control, fuente y lease. El handler siempre serializa `subtitle_tracks: []` aunque no existan pistas.

- [ ] **Step 3: Mapear DTO Android**

En `TvDtos.kt`, usar `@SerialName("subtitle_tracks")`; en `RemotePlaybackRepository`, conservar id, label, idioma, MIME, `forced` y `default`.

```kotlin
assertEquals("Español", info.subtitleTracks.single().label)
assertEquals("text/vtt", info.subtitleTracks.single().mimeType)
assertTrue(info.subtitleTracks.single().isDefault)
```

- [ ] **Step 4: Adjuntar al MediaItem**

En `PlaybackInfo.toMediaItem()` usar `MediaItem.SubtitleConfiguration`:

```kotlin
setSubtitleConfigurations(
    subtitleTracks.map { track ->
        MediaItem.SubtitleConfiguration.Builder(Uri.parse(track.url))
            .setId(track.id)
            .setLabel(track.label)
            .setLanguage(track.language)
            .setMimeType(track.mimeType)
            .setSelectionFlags(if (track.isDefault) C.SELECTION_FLAG_DEFAULT else 0)
            .setRoleFlags(if (track.forced) C.ROLE_FLAG_FORCED else 0)
            .build()
    },
)
```

La lista vacía no agrega pistas y cambiar de pista no reinicia el video; solo actualiza `TrackSelectionParameters`.

- [ ] **Step 5: Probar mapeo**

Crear casos para lista vacía y una pista VTT:

```kotlin
val configuration = playbackInfo(
    subtitleTracks = listOf(
        SubtitleTrack("es", "Español", "es", "https://cdn/es.vtt", "text/vtt", isDefault = true),
    ),
).toMediaItem().localConfiguration!!.subtitleConfigurations.single()

assertEquals("Español", configuration.label)
assertEquals("es", configuration.language)
assertEquals("text/vtt", configuration.mimeType)
assertEquals(C.SELECTION_FLAG_DEFAULT, configuration.selectionFlags)
```

## Cómo se consiguen los subtítulos

1. **Manifiesto HLS/DASH, opción preferida:** si el HLS master publica `EXT-X-MEDIA:TYPE=SUBTITLES` o el MPD DASH publica una adaptación de texto, Media3 detecta las pistas y `player.currentTracks` las entrega al panel. La película no necesita consultar otro API.
2. **Backend de Tecnocable, fallback:** el administrador asocia `.vtt`, `.ttml` o `.srt` a película/episodio. El endpoint de playback devuelve pistas autorizadas y firmadas; Android las añade con `SubtitleConfiguration`.

No conviene que Android consulte OpenSubtitles, TMDB u otra API pública durante la reproducción: puede introducir latencia, devolver una pista incorrecta, exponer datos del catálogo y no respetar derechos de distribución. Si se usa un proveedor externo, debe integrarse en backend, almacenar la pista autorizada y entregar una URL firmada.

Media3 documenta URI, MIME, idioma, label, flags y role de `SubtitleConfiguration`, además de `setSubtitleConfigurations`; también advierte que el sideload no aplica a DASH multi-periodo. Fuentes oficiales: [SubtitleConfiguration](https://developer.android.com/reference/androidx/media3/common/MediaItem.SubtitleConfiguration), [Media items y sideloading](https://developer.android.com/media/media3/exoplayer/media-items), [TrackSelectionParameters](https://developer.android.com/reference/androidx/media3/common/TrackSelectionParameters).

## Task 5: Verificación final

**Files:**

- Verify: `app/src/main/java/com/tecnocable/go/presentation/screens/home/components/PreviewPlaybackPolicy.kt`
- Modify: `app/src/androidTest/java/com/tecnocable/go/PlayerControlsOverlayTest.kt`
- Modify: `app/src/androidTest/java/com/tecnocable/go/PlayerOptionsSheetTest.kt`

- [ ] **Step 1: Suite Android**

```bash
./gradlew :app:testStagingDebugUnitTest
./gradlew :app:assembleStagingDebug :app:assembleStagingDebugAndroidTest
```

- [ ] **Step 2: Prueba instrumentada del reproductor**

```bash
/home/zattoxsan/Android/Sdk/platform-tools/adb -s emulator-5554 shell am instrument -w -r -e class com.tecnocable.go.PlayerControlsOverlayTest,com.tecnocable.go.PlayerOptionsSheetTest com.tecnocable.go.test/androidx.test.runner.AndroidJUnitRunner
```

Expected: pasan foco central→fila, Speed, Audio/Subtítulos, Más opciones y restricción live.

- [ ] **Step 3: Prueba manual**

Con película: reproducir, `ArrowUp`, `ArrowDown`, `ArrowRight`, OK en Audio/Subtítulos, volver, Más opciones y Speed `1,5x`. Confirmar que los controles no desaparecen al bajar y que el video continúa.

Con canal en vivo: confirmar solo Audio/Subtítulos, sin Speed, episodios, progreso VOD ni Más opciones.

- [ ] **Step 4: Medir superficies/decodificadores**

```bash
/home/zattoxsan/Android/Sdk/platform-tools/adb -s emulator-5554 shell dumpsys gfxinfo com.tecnocable.go
/home/zattoxsan/Android/Sdk/platform-tools/adb -s emulator-5554 logcat -d -s MediaCodec CCodec EGL_emulation OpenGLRenderer ExoPlayer
```

Inicio no debe montar `PlayerSurface` ni múltiples H264 por tarjetas; Player debe tener una sola superficie y liberar `ExoPlayer` en `ON_STOP` y al salir.

- [ ] **Step 5: Revisar formato**

```bash
git diff --check
```

Expected: sin espacios finales ni errores de formato.

## Criterio final de aceptación

`ArrowUp` muestra solo el chrome, `ArrowDown` mueve el foco a la fila inferior, las flechas laterales recorren sus acciones, OK abre cada panel, las selecciones cambian el `Player` real, live no recibe controles VOD, el manifiesto aporta subtítulos sin API adicional y las pistas externas llegan autorizadas por playback sin reintroducir previews fuera del reproductor.
