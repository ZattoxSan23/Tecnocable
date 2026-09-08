# Reproductor TV tipo Netflix: controles, opciones y rendimiento Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Construir un reproductor Android TV en español con estética equivalente al reproductor de Netflix TV, controles realmente funcionales para películas, episodios y canales en vivo, y una composición estable que no provoque líneas ni lag fuera del vídeo.

**Architecture:** El reproductor tendrá una única máquina de estados para mando/foco (`reproducción`, `opciones`, `ajustes`, `episodios` y `detalles de salida`). Las acciones secundarias abrirán una sección específica: velocidad, audio/subtítulos o más opciones; no compartirán un callback genérico. Media3 seguirá siendo la fuente de reproducción y pistas, pero Compose observará sus cambios mediante un adaptador con listener y liberará todos los recursos al abandonar la pantalla.

**Tech Stack:** Kotlin, Jetpack Compose, `androidx.tv.material3`, Media3/ExoPlayer 1.11.0, Hilt, Coil 3, JUnit y Compose UI instrumentation tests.

## Global Constraints

- La superficie está diseñada exclusivamente para Android TV/Google TV y control D-pad; no se debe adaptar un layout móvil ampliado.
- Mantener `androidx.tv.material3`; no mezclar componentes `androidx.compose.material3` en los controles del reproductor.
- Mantener Media3 1.11.0 y el `PlayerSurface` principal; no añadir otra librería de reproducción.
- Todo texto visible del reproductor debe estar en español y salir de `app/src/main/res/values/strings.xml`.
- Película, episodio y canal en vivo deben tener acciones distintas según sus capacidades reales.
- Velocidad solo se muestra para VOD; nunca para un canal en vivo.
- Audio y subtítulos solo mostrarán pistas que Media3 haya descubierto; no se mostrarán botones falsos sin acción.
- Los botones no tendrán borde azul permanente ni píldora visible en reposo. El azul/cian queda reservado para progreso y estados seleccionados; el foco será blanco/neutro y discreto.
- La primera flecha arriba solo revela el chrome del reproductor. No debe abrir detalles ni un panel enorme.
- Al abrir opciones el vídeo continúa reproduciéndose y el panel no cubre toda la pantalla.
- La pantalla Home/Detalle no debe crear `PlayerSurface`, decoder H.264 ni ExoPlayer de preview por defecto; primero se estabiliza el reproductor principal.
- No usar loops de 16 ms ni polling de 500 ms en varias composiciones para representar el mismo reloj del reproductor.
- Cada tarea termina con su prueba; no combinar refactor visual, tracks y optimización sin una medición intermedia.

## Evidence and reference decision

La referencia visual suministrada por el usuario fue revisada: tiene flecha atrás pequeña arriba a la izquierda, contexto del episodio centrado arriba, cast arriba a la derecha, pausa centrada, retroceso/avance de 10 segundos a ambos lados, barra de progreso inferior y una fila horizontal de acciones.

La referencia de comportamiento de Netflix TV también fue contrastada:

- Netflix indica que en Smart TV se presiona arriba o abajo en el mando para mostrar los controles y luego se elige “Audio y subtítulos”; en TV los idiomas pueden aparecer abajo sin un icono separado. [Centro de ayuda de Netflix](https://help.netflix.com/es-es/node/372)
- Netflix documenta el menú de audio en la zona inferior y distingue pistas estéreo, 5.1 y Atmos; las preferencias de audio pueden conservarse entre títulos. [Netflix Tudum: ajustes de audio](https://www.netflix.com/tudum/articles/netflix-audio-settings)
- El rediseño de TV reportado el 29 de julio de 2026 es un test, no una especificación estable: concentra controles abajo a la izquierda, amplía el scrubber y convierte audio/subtítulos en un overlay inferior. [Reporte visual del test de Netflix TV](https://www.whats-on-netflix.com/news/first-look-netflix-new-tv-video-player-redesign/)

La implementación seguirá la composición clásica de la imagen del usuario porque es la referencia estética solicitada, y adoptará el comportamiento TV de arriba/abajo, foco D-pad y panel inferior. No se agregará un icono Cast de adorno: solo aparecerá cuando exista una integración Cast real.

## Current code map and confirmed gaps

- `app/src/main/java/com/tecnocable/go/presentation/screens/player/components/PlayerControlsOverlay.kt:74` ya contiene la estructura superior, central e inferior, pero usa `PlayerIconButton` de 64 dp y `PlayerSecondaryButton` de 64 dp.
- `PlayerControlsOverlay.kt:350-363` agrega foco azul solo a algunos botones circulares, mientras `PlayerControlsOverlay.kt:367-383` agrega borde azul a toda acción secundaria. El resultado es inconsistente y visualmente pesado.
- `PlayerControlsOverlay.kt:309-332` envía `Speed`, `AudioAndSubtitles` y `MoreOptions` al mismo `onOpenSettings`; el reproductor no sabe qué sección debe abrir.
- `app/src/main/java/com/tecnocable/go/presentation/screens/player/components/TrackSelectionPanel.kt:42` es un drawer derecho de 460 dp y mezcla audio, subtítulos, calidad y velocidad en una sola lista vertical.
- `TrackSelectionPanel.kt:47-49` lee `player.currentTracks` directamente. Esa propiedad no es estado Compose; si las pistas llegan después de abrir el panel, la UI puede quedarse vacía o desactualizada.
- `TrackSelectionPanel.kt:90-93` cambia la velocidad, pero no marca la opción activa, no muestra el valor actual y no separa esta acción del resto de ajustes.
- `app/src/main/java/com/tecnocable/go/presentation/screens/player/PlayerScreen.kt:687-742` crea el `PlayerSurface` principal y monta controles/paneles, pero el estado solo distingue `OPTIONS` y `SETTINGS`; no existe un destino específico por acción.
- `PlayerScreen.kt:377-472` libera el ExoPlayer correctamente al detenerse la pantalla, por lo que la integración nueva debe conservar esa garantía.
- `app/src/main/java/com/tecnocable/go/presentation/screens/player/PlayerChromeCapabilities.kt:17-53` ya diferencia película, episodio y live, pero debe incluir “más opciones” y la política de velocidad de forma explícita.
- `app/src/main/java/com/tecnocable/go/presentation/screens/player/components/PlayerMetadataOverlay.kt:61-100` todavía reserva hasta 520 dp y usa una caja superior izquierda demasiado grande para la regla de “mensaje pequeño al entrar”.
- Home mantiene `HeroPreviewPlayer` y `PosterPreviewPlayer` con `PlayerSurface` de preview. Esa superficie explica los artefactos fuera del vídeo principal y debe quedar desactivada por política hasta completar una arquitectura de preview única.

---

### Task 1: Fijar el contrato de capacidades y las opciones de reproducción

**Files:**
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/player/PlayerChromeCapabilities.kt:3-56`
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/player/PlayerControlState.kt:5-181`
- Create: `app/src/main/java/com/tecnocable/go/presentation/screens/player/PlayerPlaybackOptions.kt`
- Test: `app/src/test/java/com/tecnocable/go/presentation/screens/player/PlayerChromeCapabilitiesTest.kt`
- Test: `app/src/test/java/com/tecnocable/go/presentation/screens/player/PlayerPlaybackOptionsTest.kt`

**Interfaces:**

- Produce `PlayerOptionsSection { SPEED, AUDIO, SUBTITLES, QUALITY }`.
- Produce `PlayerSpeedOption(val speed: Float, val labelRes: Int)` and `tvSpeedOptions()` con el orden `.5x`, `.75x`, `1x`, `1.25x`, `1.5x`, `2x`.
- Produce `speedLabel(speed: Float): String` para que `1x` se traduzca como “Normal” y no como una interpolación no localizada.
- Extend `PlayerChromeCapabilities` with `showMoreOptions` and `showQuality`.
- Change `secondaryActionsFor` so it returns:
  - película: `Velocidad`, `Audio y subtítulos`, `Más opciones`;
  - episodio: `Velocidad`, `Episodios`, `Audio y subtítulos`, `Siguiente episodio`, `Más opciones`;
  - canal: `Audio y subtítulos`, and `Más opciones` only when there are actual non-audio video options.

- [ ] **Step 1: Write the failing tests**

```kotlin
@Test
fun `speed options are ordered and normal is localized by formatter`() {
    assertEquals(listOf(.5f, .75f, 1f, 1.25f, 1.5f, 2f), tvSpeedOptions().map { it.speed })
    assertEquals("Normal", speedLabel(1f))
    assertEquals("1,5x", speedLabel(1.5f))
}

@Test
fun `more options are available to vod but not live without quality tracks`() {
    assertTrue(movie().chromeCapabilities().showMoreOptions)
    assertTrue(episode().chromeCapabilities().showMoreOptions)
    assertFalse(live().chromeCapabilities().showMoreOptions)
}
```

- [ ] **Step 2: Run the tests to verify they fail**

Run: `./gradlew :app:testStagingDebugUnitTest --tests '*PlayerPlaybackOptionsTest' --tests '*PlayerChromeCapabilitiesTest'`

Expected: FAIL because `PlayerOptionsSection`, `tvSpeedOptions`, `speedLabel` and `showMoreOptions` do not yet exist.

- [ ] **Step 3: Write the minimal implementation**

```kotlin
package com.tecnocable.go.presentation.screens.player

enum class PlayerOptionsSection { SPEED, AUDIO, SUBTITLES, QUALITY }

data class PlayerSpeedOption(val speed: Float, val label: String)

fun tvSpeedOptions(): List<PlayerSpeedOption> = listOf(
    PlayerSpeedOption(.5f, ".5x"),
    PlayerSpeedOption(.75f, ".75x"),
    PlayerSpeedOption(1f, "Normal"),
    PlayerSpeedOption(1.25f, "1,25x"),
    PlayerSpeedOption(1.5f, "1,5x"),
    PlayerSpeedOption(2f, "2x"),
)

fun speedLabel(speed: Float): String = tvSpeedOptions()
    .firstOrNull { kotlin.math.abs(it.speed - speed) < .01f }
    ?.label
    ?: "${speed}x"
```

Update `PlayerChromeCapabilities` with `showMoreOptions: Boolean` and calculate it from the actual content kind. Keep live speed false and do not infer “serie” only from `nextEpisode`; use `seriesId` as the episode discriminator already established in the project.

- [ ] **Step 4: Run the tests to verify they pass**

Run: `./gradlew :app:testStagingDebugUnitTest --tests '*PlayerPlaybackOptionsTest' --tests '*PlayerChromeCapabilitiesTest'`

Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add app/src/main/java/com/tecnocable/go/presentation/screens/player/PlayerChromeCapabilities.kt app/src/main/java/com/tecnocable/go/presentation/screens/player/PlayerControlState.kt app/src/main/java/com/tecnocable/go/presentation/screens/player/PlayerPlaybackOptions.kt app/src/test/java/com/tecnocable/go/presentation/screens/player/PlayerChromeCapabilitiesTest.kt app/src/test/java/com/tecnocable/go/presentation/screens/player/PlayerPlaybackOptionsTest.kt
git commit -m "feat: define tv player option capabilities"
```

### Task 2: Centralizar el lenguaje visual del chrome TV

**Files:**
- Create: `app/src/main/java/com/tecnocable/go/presentation/screens/player/components/PlayerChromeTokens.kt`
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/player/components/PlayerControlsOverlay.kt:117-384`
- Modify: `app/src/main/java/com/tecnocable/go/presentation/theme/Spacing.kt:5-16`
- Test: `app/src/androidTest/java/com/tecnocable/go/PlayerControlsOverlayTest.kt`

**Interfaces:**

- `PlayerChromeTokens` será la única fuente de métricas y colores del reproductor.
- El estado reposo será transparente; el estado focus tendrá fondo blanco al 12–16 %, borde blanco al 80–90 % de 2 dp y escala máxima 1.04x.
- El cian `TecnocableColors.Cyan400` se reservará para la línea de progreso, el thumb de scrub y la marca de selección dentro de un panel.
- El foco no debe modificar el tamaño del layout; usar `scale`/draw y una caja de hit de 56 dp.

- [ ] **Step 1: Write the failing UI assertions**

```kotlin
@Test
fun `secondary action row exposes compact spanish controls`() {
    composeRule.setContent {
        TecnocableTheme {
            PlayerControlsOverlay(
                player = fakePlayer(),
                content = movieContent(),
                showControls = true,
                interactionKey = 1L,
                optionsFocused = false,
                controlsLocked = false,
                onBack = {},
                onOpenSpeed = {},
                onOpenAudioAndSubtitles = {},
                onOpenMoreOptions = {},
                onOpenEpisodes = {},
                onPlayNextEpisode = {},
                onPaused = {},
                onDismiss = {},
            )
        }
    }

    composeRule.onNodeWithTag("player-secondary-actions").assertIsDisplayed()
    composeRule.onNodeWithTag("player-secondary-Speed").assertIsDisplayed()
    composeRule.onNodeWithTag("player-secondary-AudioAndSubtitles").assertIsDisplayed()
    composeRule.onNodeWithTag("player-secondary-MoreOptions").assertIsDisplayed()
}
```

- [ ] **Step 2: Run the test to verify it fails**

Run: `./gradlew :app:connectedStagingDebugAndroidTest --tests '*PlayerControlsOverlayTest'`

Expected: FAIL because the overlay still accepts only `onOpenSettings` and the new tags/callbacks do not exist.

- [ ] **Step 3: Write the minimal implementation**

Add the tokens:

```kotlin
internal object PlayerChromeTokens {
    val edgePadding = 48.dp
    val topPadding = 32.dp
    val bottomPadding = 28.dp
    val controlHitSize = 56.dp
    val mainIconSize = 32.dp
    val seekIconSize = 28.dp
    val secondaryIconSize = 22.dp
    val progressHeight = 4.dp
    val scrubProgressHeight = 6.dp
    val actionGap = 20.dp
    val focusFill = Color.White.copy(alpha = .14f)
    val focusBorder = Color.White.copy(alpha = .86f)
    val chromeSurface = Color(0xE6141414)
}
```

Refactor `PlayerControlsOverlay` as follows:

```kotlin
@Composable
fun PlayerControlsOverlay(
    player: Player,
    content: PlayerContent,
    showControls: Boolean,
    interactionKey: Long,
    optionsFocused: Boolean,
    controlsLocked: Boolean,
    onBack: () -> Unit,
    onOpenSpeed: () -> Unit,
    onOpenAudioAndSubtitles: () -> Unit,
    onOpenMoreOptions: () -> Unit,
    onOpenEpisodes: () -> Unit,
    onPlayNextEpisode: () -> Unit,
    onPaused: () -> Unit,
    onDismiss: () -> Unit,
    scrubPositionMs: Long? = null,
    autoHideDelayMs: Long = 5_000,
)
```

`PlayerIconButton` y `PlayerSecondaryButton` deben eliminar el borde cian de reposo. La regla visual será:

```kotlin
val focusModifier = if (focused) {
    Modifier
        .background(PlayerChromeTokens.focusFill, CircleShape)
        .border(2.dp, PlayerChromeTokens.focusBorder, CircleShape)
} else {
    Modifier
}
```

La cadena final debe conservar `Modifier.size(PlayerChromeTokens.controlHitSize)` y añadir `focusModifier` solo cuando tenga foco. Para acciones con texto se usará `heightIn(min = 52.dp)` y `padding(horizontal = 8.dp)`, no una caja de 64 dp con borde permanente.

Cambiar la fila secundaria para enviar cada acción a su callback:

```kotlin
when (action) {
    PlayerSecondaryAction.Speed -> onOpenSpeed
    PlayerSecondaryAction.AudioAndSubtitles -> onOpenAudioAndSubtitles
    PlayerSecondaryAction.MoreOptions -> onOpenMoreOptions
    PlayerSecondaryAction.Episodes -> onOpenEpisodes
    PlayerSecondaryAction.NextEpisode -> onPlayNextEpisode
}
```

Mantener la flecha superior y el título centrado; reducir el título a `bodySmall`/`labelLarge`, `maxWidth = 520.dp`, una sola línea. El botón de pausa central tendrá icono de 32 dp y hitbox de 56 dp: visible y accesible sin dominar la pantalla. La barra usará 4 dp en reposo y 6 dp durante scrub, con ancho máximo 1.200 dp y padding lateral de 48 dp.

- [ ] **Step 4: Run the test to verify it passes**

Run: `./gradlew :app:connectedStagingDebugAndroidTest --tests '*PlayerControlsOverlayTest'`

Expected: PASS; no selector de borde azul permanente debe aparecer en la captura de la fila secundaria y todos los tags deben estar centrados en el ancho disponible.

- [ ] **Step 5: Commit**

```bash
git add app/src/main/java/com/tecnocable/go/presentation/screens/player/components/PlayerChromeTokens.kt app/src/main/java/com/tecnocable/go/presentation/screens/player/components/PlayerControlsOverlay.kt app/src/main/java/com/tecnocable/go/presentation/theme/Spacing.kt app/src/androidTest/java/com/tecnocable/go/PlayerControlsOverlayTest.kt
git commit -m "feat: polish netflix-style tv player chrome"
```

### Task 3: Hacer observable el estado real de pistas y velocidad

**Files:**
- Create: `app/src/main/java/com/tecnocable/go/presentation/screens/player/PlayerTrackState.kt`
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/player/components/TrackSelectionPanel.kt:40-149`
- Test: `app/src/test/java/com/tecnocable/go/presentation/screens/player/PlayerTrackStateTest.kt`

**Interfaces:**

- `PlayerTrackState(val tracks: Tracks, val selectedSpeed: Float)`.
- `trackChoices(tracks: Tracks, type: Int): List<TrackChoiceModel>` as función pura y testeable.
- `trackLabel(type: Int, format: Format, index: Int): String` con idioma, descripción/label, canales y calidad legibles.
- `rememberPlayerTrackState(player: Player): State<PlayerTrackState>` registrará un único `Player.Listener` y lo eliminará en `onDispose`.

- [ ] **Step 1: Write the failing tests**

```kotlin
@Test
fun `track labels prefer human readable label and never expose blank text`() {
    assertEquals("Español", trackLabel(C.TRACK_TYPE_AUDIO, format(label = "Español", language = "es"), 0))
    assertEquals("Inglés", trackLabel(C.TRACK_TYPE_TEXT, format(label = "", language = "en"), 1))
}

@Test
fun `video label includes height when no label exists`() {
    assertEquals("1080p", trackLabel(C.TRACK_TYPE_VIDEO, format(label = "", height = 1080), 0))
}

@Test
fun `speed selection compares with tolerance`() {
    assertTrue(isSelectedSpeed(current = 1.001f, option = 1f))
    assertFalse(isSelectedSpeed(current = 1.1f, option = 1f))
}
```

- [ ] **Step 2: Run the tests to verify they fail**

Run: `./gradlew :app:testStagingDebugUnitTest --tests '*PlayerTrackStateTest'`

Expected: FAIL because the model, label formatter and listener-backed state do not exist.

- [ ] **Step 3: Write the minimal implementation**

Use `DisposableEffect(player)` to register a listener implementing `onTracksChanged`, `onTrackSelectionParametersChanged` and `onPlaybackParametersChanged`. Each callback updates a single snapshot:

```kotlin
@Composable
fun rememberPlayerTrackState(player: Player): State<PlayerTrackState> {
    var state by remember(player) {
        mutableStateOf(PlayerTrackState(player.currentTracks, player.playbackParameters.speed))
    }
    DisposableEffect(player) {
        val listener = object : Player.Listener {
            private fun refresh() {
                state = PlayerTrackState(player.currentTracks, player.playbackParameters.speed)
            }

            override fun onTracksChanged(tracks: Tracks) = refresh()
            override fun onTrackSelectionParametersChanged(parameters: TrackSelectionParameters) = refresh()
            override fun onPlaybackParametersChanged(playbackParameters: PlaybackParameters) = refresh()
        }
        player.addListener(listener)
        onDispose { player.removeListener(listener) }
    }
    return rememberUpdatedState(state)
}
```

`TrackSelectionPanel` dejará de leer `player.currentTracks` como estado directo. Todas las listas se calcularán desde `PlayerTrackState`, y cada opción activa tendrá un `Check`/estado semántico. Al pulsar una opción se conservarán las operaciones Media3 ya usadas (`TrackSelectionOverride`, `setTrackTypeDisabled`, `clearOverridesOfType`) y se actualizará el snapshot por listener.

- [ ] **Step 4: Run the tests to verify they pass**

Run: `./gradlew :app:testStagingDebugUnitTest --tests '*PlayerTrackStateTest'`

Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add app/src/main/java/com/tecnocable/go/presentation/screens/player/PlayerTrackState.kt app/src/main/java/com/tecnocable/go/presentation/screens/player/components/TrackSelectionPanel.kt app/src/test/java/com/tecnocable/go/presentation/screens/player/PlayerTrackStateTest.kt
git commit -m "feat: observe media3 tracks and playback speed"
```

### Task 4: Sustituir el drawer por un overlay inferior de opciones

**Files:**
- Create: `app/src/main/java/com/tecnocable/go/presentation/screens/player/components/PlayerOptionsSheet.kt`
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/player/components/TrackSelectionPanel.kt`
- Modify: `app/src/main/res/values/strings.xml:104-128`
- Test: `app/src/androidTest/java/com/tecnocable/go/PlayerOptionsSheetTest.kt`

**Interfaces:**

```kotlin
@Composable
fun PlayerOptionsSheet(
    player: Player,
    content: PlayerContent,
    initialSection: PlayerOptionsSection,
    onDismiss: () -> Unit,
)
```

El componente reemplazará visualmente al panel derecho actual. `TrackSelectionPanel` quedará como helper interno o se convertirá en el contenido de pistas; no se mantendrán dos paneles alternativos.

- [ ] **Step 1: Write the failing UI tests**

```kotlin
@Test
fun `audio and subtitle sheet is bottom anchored and does not show vod speed for live`() {
    composeRule.setContent {
        TecnocableTheme {
            PlayerOptionsSheet(
                player = fakeLivePlayer(),
                content = liveContent(),
                initialSection = PlayerOptionsSection.AUDIO,
                onDismiss = {},
            )
        }
    }

    composeRule.onNodeWithTag("player-options-sheet").assertIsDisplayed()
    composeRule.onNodeWithTag("player-options-audio").assertIsDisplayed()
    composeRule.onNodeWithTag("player-options-subtitles").assertIsDisplayed()
    composeRule.onNodeWithTag("player-options-speed").assertDoesNotExist()
}

@Test
fun `speed sheet marks current playback speed`() {
    composeRule.setContent { /* player fake with 1.5f */ }
    composeRule.onNodeWithTag("player-speed-1.5").assertIsSelected()
}
```

- [ ] **Step 2: Run the tests to verify they fail**

Run: `./gradlew :app:connectedStagingDebugAndroidTest --tests '*PlayerOptionsSheetTest'`

Expected: FAIL because the bottom sheet and section tags do not exist.

- [ ] **Step 3: Write the minimal implementation**

Layout exacto para TV 1080p:

```kotlin
Box(Modifier.fillMaxSize().testTag("player-options-scrim")) {
    Box(
        Modifier
            .align(Alignment.BottomCenter)
            .fillMaxWidth(.86f)
            .widthIn(max = 1_120.dp)
            .heightIn(min = 250.dp, max = 420.dp)
            .padding(bottom = 28.dp)
            .clip(RoundedCornerShape(12.dp))
            .background(PlayerChromeTokens.chromeSurface)
            .padding(horizontal = 36.dp, vertical = 24.dp)
            .testTag("player-options-sheet"),
    ) { /* contenido */ }
}
```

El scrim será `Color.Black.copy(alpha = .28f)`, no un negro opaco que destruya la imagen. El overlay tendrá:

- encabezado “Opciones” y botón “Cerrar” con foco inicial;
- selector de sección con iconos `Speed`, `Subtitles`, `Language` y `Tune` solo si la sección existe;
- Audio: “Automático” más pistas disponibles, mostrando idioma y formato (`Estéreo`, `5.1`, `Atmos`) cuando Media3 lo exponga;
- Subtítulos: “Desactivados” más pistas disponibles; no mostrar “sin subtítulos” como opción si no hay tracks;
- Velocidad: seis opciones de `tvSpeedOptions()`, check en la velocidad actual y llamada a `player.setPlaybackSpeed(option.speed)`;
- Más opciones/Calidad: “Automática” y resoluciones reales descubiertas por Media3; no inventar 4K si el manifest no la contiene;
- estado “Cargando opciones…” mientras las pistas aún no están disponibles;
- foco D-pad izquierda/derecha entre secciones y arriba/abajo entre opciones; OK aplica; Back devuelve a controles.

No se pausará el player al abrir el sheet. Se usará `Modifier.semantics` con `role = Role.RadioButton`, `selected` y descripción en español para las selecciones.

Agregar strings concretos:

```xml
<string name="player_options_title">Opciones</string>
<string name="player_options_close">Cerrar opciones</string>
<string name="player_options_audio">Audio</string>
<string name="player_options_subtitles">Subtítulos</string>
<string name="player_options_speed">Velocidad</string>
<string name="player_options_quality">Calidad</string>
<string name="player_options_automatic">Automática</string>
<string name="player_options_disabled">Desactivados</string>
<string name="player_options_loading">Cargando opciones…</string>
<string name="player_options_selected">Seleccionado</string>
```

- [ ] **Step 4: Run the tests to verify they pass**

Run: `./gradlew :app:connectedStagingDebugAndroidTest --tests '*PlayerOptionsSheetTest'`

Expected: PASS; el sheet debe quedar dentro de los límites de la pantalla, con una altura máxima de 420 dp y sin velocidad en live.

- [ ] **Step 5: Commit**

```bash
git add app/src/main/java/com/tecnocable/go/presentation/screens/player/components/PlayerOptionsSheet.kt app/src/main/java/com/tecnocable/go/presentation/screens/player/components/TrackSelectionPanel.kt app/src/main/res/values/strings.xml app/src/androidTest/java/com/tecnocable/go/PlayerOptionsSheetTest.kt
git commit -m "feat: add bottom player options sheet"
```

### Task 5: Integrar navegación D-pad y destino específico de cada botón

**Files:**
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/player/PlayerControlState.kt:5-81`
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/player/PlayerScreen.kt:349-743`
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/player/components/PlayerControlsOverlay.kt:74-156`
- Create: `app/src/main/java/com/tecnocable/go/presentation/screens/player/components/PlayerEpisodesSheet.kt`
- Modify: `app/src/test/java/com/tecnocable/go/presentation/screens/player/PlayerControlStateTest.kt`
- Modify: `app/src/androidTest/java/com/tecnocable/go/PlayerScreenTest.kt`

**Interfaces:**

- Extend `PlayerInteractionState` with `optionsSection: PlayerOptionsSection? = null`.
- Add `PlayerInteractionMode.EPISODES` only for episodic content.
- Add reducer decisions `OpenSpeed`, `OpenAudio`, `OpenMoreOptions`, `OpenEpisodes`, `CloseOverlay` if el reducer las necesita; las callbacks directas no deben volver a abrir un drawer genérico.

- [ ] **Step 1: Write the failing state and UI tests**

```kotlin
@Test
fun `opening speed stores speed section`() {
    val state = PlayerInteractionState(controlsVisible = true)
    assertEquals(PlayerKeyDecision.OpenSpeed, reducePlayerKey(state, Key.DirectionCenter, true, false))
}

@Test
fun `live never exposes speed decision`() {
    assertEquals(PlayerKeyDecision.Consumed, reducePlayerKey(PlayerInteractionState(), Key.DirectionUp, true, true))
}

@Test
fun `series player renders episodes action but movie does not`() {
    // Render the overlay with the existing fake player and assert the tags.
}
```

- [ ] **Step 2: Run the tests to verify they fail**

Run: `./gradlew :app:testStagingDebugUnitTest --tests '*PlayerControlStateTest' && ./gradlew :app:connectedStagingDebugAndroidTest --tests '*PlayerScreenTest'`

Expected: FAIL because the reducer and screen do not retain a selected options section and the episode action still routes to exit details.

- [ ] **Step 3: Write the minimal implementation**

In `PlayerScreen`, replace the generic callback mapping with explicit state updates:

```kotlin
onOpenSpeed = {
    interactionState = PlayerInteractionState(
        mode = PlayerInteractionMode.SETTINGS,
        controlsVisible = true,
        optionsSection = PlayerOptionsSection.SPEED,
    )
},
onOpenAudioAndSubtitles = {
    interactionState = PlayerInteractionState(
        mode = PlayerInteractionMode.SETTINGS,
        controlsVisible = true,
        optionsSection = PlayerOptionsSection.AUDIO,
    )
},
onOpenMoreOptions = {
    interactionState = PlayerInteractionState(
        mode = PlayerInteractionMode.SETTINGS,
        controlsVisible = true,
        optionsSection = PlayerOptionsSection.QUALITY,
    )
},
```

`TrackSelectionPanel`/`PlayerOptionsSheet` recibirá `initialSection` desde el estado. Back desde el sheet volverá a `OPTIONS` conservando controles visibles; Back desde `OPTIONS` ocultará controles; Back con controles ocultos mantendrá el detalle de salida existente.

`Episodios` abrirá `PlayerEpisodesSheet` usando `viewModel.loadExitDetails()` y el `exitDetails` ya existente. El sheet solo mostrará temporada, número, título, duración/progreso si está disponible y episodio actual. `Ver temporada`, “títulos similares” y la descripción completa seguirán perteneciendo a `PlayerExitDetails`; no se mezclará la pantalla de salida con el menu rápido del reproductor.

El episodio seleccionado llamará `viewModel.onExit { onPlayNextEpisode(episodeId) }`, pausará antes de salir y liberará el lease en el mismo flujo ya probado. En película y live el botón Episodios nunca se compone.

- [ ] **Step 4: Run the tests to verify they pass**

Run: `./gradlew :app:testStagingDebugUnitTest --tests '*PlayerControlStateTest' && ./gradlew :app:connectedStagingDebugAndroidTest --tests '*PlayerScreenTest'`

Expected: PASS; cada botón abre su sección, Back cierra una capa por vez y el contenido live no recibe velocidad ni episodios.

- [ ] **Step 5: Commit**

```bash
git add app/src/main/java/com/tecnocable/go/presentation/screens/player/PlayerControlState.kt app/src/main/java/com/tecnocable/go/presentation/screens/player/PlayerScreen.kt app/src/main/java/com/tecnocable/go/presentation/screens/player/components/PlayerControlsOverlay.kt app/src/main/java/com/tecnocable/go/presentation/screens/player/components/PlayerEpisodesSheet.kt app/src/test/java/com/tecnocable/go/presentation/screens/player/PlayerControlStateTest.kt app/src/androidTest/java/com/tecnocable/go/PlayerScreenTest.kt
git commit -m "feat: route tv player controls by content type"
```

### Task 6: Compactar entrada, carga y metadatos sin cubrir el vídeo

**Files:**
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/player/components/PlayerMetadataOverlay.kt:26-104`
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/player/PlayerScreen.kt:474-786`
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/player/PlayerMetadataOverlayState.kt:1-60`
- Test: `app/src/test/java/com/tecnocable/go/presentation/screens/player/PlayerMetadataOverlayStateTest.kt`
- Test: `app/src/androidTest/java/com/tecnocable/go/PlayerScreenTest.kt`

**Interfaces:**

- Metadata de entrada: una única aparición durante 4 s, máximo 420 dp, título de una línea y badges compactos.
- Al pulsar arriba con chrome oculto se muestran controles, no metadatos grandes.
- Spinner solo aparece en `Preparing`/`Buffering`; nunca se mantienen dos scrims opacos superpuestos.

- [ ] **Step 1: Write the failing tests**

```kotlin
@Test
fun `metadata timeout cannot be rearmed by showing controls`() {
    val initial = PlayerMetadataOverlayState.onPlaybackStarted()
    val hidden = initial.afterTimeout()
    assertFalse(hidden.visible)
    assertFalse(hidden.showAgainWhenControlsAppear)
}
```

- [ ] **Step 2: Run the test to verify it fails**

Run: `./gradlew :app:testStagingDebugUnitTest --tests '*PlayerMetadataOverlayStateTest'`

Expected: FAIL because the current state no distingue la aparición inicial del gesto arriba.

- [ ] **Step 3: Write the minimal implementation**

Reducir `PlayerMetadataOverlay` a:

```kotlin
Column(
    modifier = Modifier
        .padding(start = 48.dp, top = 32.dp, end = 16.dp)
        .widthIn(max = 420.dp)
        .fillMaxWidth(.30f),
    verticalArrangement = Arrangement.spacedBy(3.dp),
) {
    episodeContext?.let { Text(it, style = MaterialTheme.typography.labelMedium, maxLines = 1) }
    Text(content.title, style = MaterialTheme.typography.bodyMedium, maxLines = 1)
    metadata.primaryLine().takeIf(String::isNotBlank)?.let {
        Text(it, style = MaterialTheme.typography.labelSmall, maxLines = 1)
    }
    advisoryLine.takeIf(String::isNotBlank)?.let {
        Text(it, style = MaterialTheme.typography.labelSmall, maxLines = 1)
    }
}
```

Conservar `AnimatedVisibility`, pero usar entrada/salida de 160 ms y no `graphicsLayer` aplicado al `PlayerSurface`. Revisar `LiveIndicator`: reemplazar el loop manual de 16 ms por `rememberInfiniteTransition` con una sola animación de alpha de 900 ms y leerla en el lambda de `graphicsLayer`, para que no escriba estado Compose cada frame.

- [ ] **Step 4: Run the tests to verify they pass**

Run: `./gradlew :app:testStagingDebugUnitTest --tests '*PlayerMetadataOverlayStateTest' && ./gradlew :app:connectedStagingDebugAndroidTest --tests '*PlayerScreenTest'`

Expected: PASS; la captura de entrada muestra información compacta arriba a la izquierda y no una tarjeta grande.

- [ ] **Step 5: Commit**

```bash
git add app/src/main/java/com/tecnocable/go/presentation/screens/player/components/PlayerMetadataOverlay.kt app/src/main/java/com/tecnocable/go/presentation/screens/player/PlayerScreen.kt app/src/main/java/com/tecnocable/go/presentation/screens/player/PlayerMetadataOverlayState.kt app/src/test/java/com/tecnocable/go/presentation/screens/player/PlayerMetadataOverlayStateTest.kt app/src/androidTest/java/com/tecnocable/go/PlayerScreenTest.kt
git commit -m "perf: compact player entry metadata and live indicator"
```

### Task 7: Eliminar superficies de preview fuera del reproductor y medir la regresión

**Files:**
- Create: `app/src/main/java/com/tecnocable/go/presentation/screens/home/components/PreviewPlaybackPolicy.kt`
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/home/HomeScreen.kt`
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/home/components/HeroSection.kt`
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/home/components/HeroPreviewPlayer.kt`
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/home/components/PosterPreviewPlayer.kt`
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/home/components/ChannelPosterCard.kt`
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/home/ContentDetailScreen.kt`
- Test: `app/src/test/java/com/tecnocable/go/presentation/screens/home/PreviewPlaybackPolicyTest.kt`

**Interfaces:**

- `PreviewPlaybackPolicy.homePreviewsEnabled: Boolean = false` como default de release.
- `shouldRenderPreview(screen: PreviewScreen, focused: Boolean, featureEnabled: Boolean): Boolean` solo devuelve true para una pantalla permitida, focus real y flag activa.
- Las composiciones fuera de `PlayerScreen` renderizarán imagen estática si la política es false.

- [ ] **Step 1: Write the failing test**

```kotlin
@Test
fun `home never creates a preview surface while preview feature is disabled`() {
    assertFalse(shouldRenderPreview(PreviewScreen.HOME, focused = true, featureEnabled = false))
    assertFalse(shouldRenderPreview(PreviewScreen.DETAIL, focused = true, featureEnabled = false))
}

@Test
fun `preview requires actual focus even when feature is enabled`() {
    assertFalse(shouldRenderPreview(PreviewScreen.HOME, focused = false, featureEnabled = true))
    assertTrue(shouldRenderPreview(PreviewScreen.HOME, focused = true, featureEnabled = true))
}
```

- [ ] **Step 2: Run the test to verify it fails**

Run: `./gradlew :app:testStagingDebugUnitTest --tests '*PreviewPlaybackPolicyTest'`

Expected: FAIL because Home monta previews de forma independiente y no existe una política común.

- [ ] **Step 3: Write the minimal implementation**

```kotlin
enum class PreviewScreen { HOME, DETAIL }

object PreviewPlaybackPolicy {
    const val homePreviewsEnabled: Boolean = false
}

fun shouldRenderPreview(screen: PreviewScreen, focused: Boolean, featureEnabled: Boolean): Boolean =
    featureEnabled && focused && screen == PreviewScreen.HOME
```

Aplicar la política antes de componer `HeroPreviewPlayer` y `PosterPreviewPlayer`. Con el flag false, solo se dibujará `ContentArtwork`/poster y ningún composable ejecutará `TvPlayerConfig.createPlayer`, `PlayerSurface` o `prepare()`. No borrar todavía los componentes de preview: quedarán aislados para una segunda fase con coordinador único y un solo slot.

- [ ] **Step 4: Run the tests and runtime measurement**

Run:

```bash
./gradlew :app:testStagingDebugUnitTest --tests '*PreviewPlaybackPolicyTest' :app:assembleStagingDebug
/home/zattoxsan/Android/Sdk/platform-tools/adb -s emulator-5554 install -r app/build/outputs/apk/staging/debug/app-staging-debug.apk
/home/zattoxsan/Android/Sdk/platform-tools/adb -s emulator-5554 shell am force-stop com.tecnocable.go
/home/zattoxsan/Android/Sdk/platform-tools/adb -s emulator-5554 logcat -c
/home/zattoxsan/Android/Sdk/platform-tools/adb -s emulator-5554 shell am start -n com.tecnocable.go/.MainActivity
/home/zattoxsan/Android/Sdk/platform-tools/adb -s emulator-5554 shell dumpsys gfxinfo com.tecnocable.go reset
sleep 20
/home/zattoxsan/Android/Sdk/platform-tools/adb -s emulator-5554 shell dumpsys gfxinfo com.tecnocable.go
/home/zattoxsan/Android/Sdk/platform-tools/adb -s emulator-5554 logcat -d -v time
```

Expected: en Home no aparecen `CCodec`, `MediaCodec`, `EGL_BAD_ATTRIBUTE` ni cambios de generación de `Surface`; el jank de Home debe caer claramente respecto al baseline de 68.90 %. El reproductor principal sí debe crear una sola superficie al entrar a una película/episodio/canal.

- [ ] **Step 5: Commit**

```bash
git add app/src/main/java/com/tecnocable/go/presentation/screens/home/HomeScreen.kt app/src/main/java/com/tecnocable/go/presentation/screens/home/components/PreviewPlaybackPolicy.kt app/src/main/java/com/tecnocable/go/presentation/screens/home/components/HeroSection.kt app/src/main/java/com/tecnocable/go/presentation/screens/home/components/HeroPreviewPlayer.kt app/src/main/java/com/tecnocable/go/presentation/screens/home/components/PosterPreviewPlayer.kt app/src/main/java/com/tecnocable/go/presentation/screens/home/components/ChannelPosterCard.kt app/src/main/java/com/tecnocable/go/presentation/screens/home/ContentDetailScreen.kt app/src/test/java/com/tecnocable/go/presentation/screens/home/PreviewPlaybackPolicyTest.kt
git commit -m "perf: disable unmanaged tv preview surfaces"
```

### Task 8: Verificación final en TV y criterios de aceptación

**Files:**
- Modify: `docs/verification/player-premium.md`
- Test: `app/src/androidTest/java/com/tecnocable/go/PlayerScreenTest.kt`
- Test: `app/src/androidTest/java/com/tecnocable/go/HomeScreenTest.kt`

- [ ] **Step 1: Execute the complete automated suite**

Run:

```bash
./gradlew :app:testStagingDebugUnitTest
./gradlew :app:connectedStagingDebugAndroidTest
./gradlew :app:assembleStagingDebug
git diff --check -- app/src/main/java/com/tecnocable/go/presentation/screens/player app/src/main/java/com/tecnocable/go/presentation/screens/home app/src/main/res/values/strings.xml
```

Expected: all tasks PASS, APK generated and no whitespace errors in the touched paths.

- [ ] **Step 2: Validate the remote flow manually**

On the TV emulator:

1. Enter a movie, press Up once: only the small Netflix-style chrome appears.
2. Confirm the central pause icon, 10-second rewind/forward, scrubber and bottom actions are centered and do not have blue outlines at rest.
3. Focus `Velocidad`, press OK, choose `1,5x`, return to playback and verify the player reports speed 1.5 without restarting the media.
4. Open `Audio y subtítulos`, wait for tracks if necessary, select Spanish audio, select subtitles, disable subtitles, and return with Back. The video must continue.
5. Open `Más opciones`, choose only a quality that exists in the current manifest, and verify selection state.
6. Enter an episode: `Episodios` opens the episode sheet, `Siguiente episodio` appears only when `nextEpisode` exists, and exit details remain a separate Back flow.
7. Enter a live channel: no speed, no scrubber, no episodes, no next episode; audio/subtitles remain available when Media3 exposes tracks.
8. Leave the player to Home and navigate for 60 seconds. No preview decoder or flashing lines may appear.

- [ ] **Step 3: Capture performance evidence**

Collect the same transition twice: Home idle and player controls visible. Record `dumpsys gfxinfo`, logcat filtered to `CCodec|MediaCodec|EGL|SurfaceFlinger|Choreographer`, and a 10-second screen recording if the emulator supports it. Acceptance targets:

- Home static: less than 10 % jank in the same 20-second window.
- Player chrome visible: p90 frame time below 32 ms and no repeated decoder/surface generation.
- No main-thread exception or `RemoteApiException` while entering/exiting player.
- One primary `ExoPlayer` and one `PlayerSurface` per active playback route.
- Back closes one visual layer at a time and never loses playback position.

- [ ] **Step 4: Update the verification document**

In `docs/verification/player-premium.md`, record emulator model, APK version, exact commands, test result, jank percentages before/after, and whether the checks were repeated on a physical Android TV. Mark a criterion as passed only with a captured command/result or a reproducible manual step.

- [ ] **Step 5: Commit**

```bash
git add docs/verification/player-premium.md app/src/androidTest/java/com/tecnocable/go/PlayerScreenTest.kt app/src/androidTest/java/com/tecnocable/go/HomeScreenTest.kt
git commit -m "test: verify tv player controls and performance"
```

## Self-review checklist

- The plan covers all requested controls: velocidad, audio, subtítulos, más opciones, episodios, siguiente episodio, 10-second seek, progress and Back.
- It covers all requested content types: película, episodio/serie and canal live.
- It addresses the visual complaint about oversized controls and persistent transparent blue-bordered buttons.
- It preserves the user-provided Netflix TV layout while accounting for Netflix's newer bottom-overlay behavior.
- It addresses the confirmed outside-video artifact by preventing unmanaged Home/Detail preview surfaces.
- Every proposed code interface has an exact file owner and a test task.
- No task relies on an undefined “later” action; each one includes implementation content, test command and expected result.
