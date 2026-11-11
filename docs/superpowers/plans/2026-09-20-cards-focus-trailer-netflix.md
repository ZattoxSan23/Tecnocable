# Cards Netflix con expansión por foco y trailer

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Hacer que cada card de películas/series permanezca vertical con su carátula, se expanda horizontalmente al recibir foco D-pad, empuje a las siguientes cards sin solaparse y reproduzca su trailer de forma silenciosa después de un breve tiempo de foco.

**Architecture:** El ancho ocupado por cada item será el ancho real de su card, incluido durante la animación. La fila calculará el formato por item, no por sección, para que `Destacados` y `Mi lista` puedan mezclar películas, series y canales sin cambiar la geometría de las cards vecinas. El trailer será un único preview de catálogo activo a la vez, con fallback automático a la carátula.

**Tech Stack:** Kotlin, Jetpack Compose for TV, `androidx.tv.material3.Card`, `LazyRow`, Media3/ExoPlayer, Compose UI tests e instrumentación Android.

## Global Constraints

- No tocar backend, catálogo, perfiles, PIN, navegación de detalle ni reproducción principal.
- No agregar dependencias ni reescribir clases completas; modificar únicamente las líneas y funciones necesarias.
- La card sin foco siempre muestra `posterUrl` en formato vertical para películas y series.
- La card enfocada cambia a un slot horizontal 16:9; su vecino nunca puede quedar debajo de la card expandida.
- Solo la card actualmente enfocada puede reproducir trailer; el audio debe permanecer desactivado.
- El trailer espera 650 ms de foco antes de iniciar y se detiene/libera inmediatamente al perder foco o salir de la pantalla.
- Si no existe trailer, falla la red o el player no entrega primer frame, se conserva la carátula sin mostrar un rectángulo negro.
- Live, episodios sin trailer y contenido sin URL de preview no crean un player de preview.
- El máximo de previews simultáneos es 1, compartido entre hero y cards.
- Mantener tags de pruebas `home-content-*` y `home-preview-*` sin duplicar semantics nodes.
- La validación debe cubrir Inicio, Películas, Series, TV en vivo y Mi lista, incluyendo secciones mixtas.

---

### Task 1: Corregir la geometría de foco y slots de las filas

**Files:**

- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/home/components/CenteredHorizontalPager.kt`
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/home/components/ChannelPosterCard.kt`
- Test: `app/src/androidTest/java/com/tecnocable/go/HomeScreenTest.kt`

**Consumes:** `HomeContentItem`, `HomeContentSection`, `FocusRequester` y el componente actual `ChannelPosterCard`.

**Produces:** Una fila en la que el item enfocado reserva y dibuja exactamente el mismo ancho expandido.

- [ ] **Step 1: Añadir pruebas RED de geometría.**

Agregar a `HomeScreenTest`:

```kotlin
@Test
fun focusedMovieExpandsImmediatelyWhileOtherCardsStayPortrait() {
    // Montar dos VodMovie en CenteredChannelRail y enfocar el primero.
    // Verificar: first.width > first.height, second.width < second.height,
    // first.right <= second.left.
}

@Test
fun mixedSectionUsesPortraitGeometryOnlyForVodItems() {
    // Montar VodMovie + Live en una misma sección Destacados.
    // Verificar que aparece home-preview-movie y que movie.right <= live.left.
}
```

El test no debe esperar que un trailer exista para considerar expandida la card. El foco debe ser la única condición de expansión.

- [ ] **Step 2: Ejecutar RED.**

```bash
./gradlew :app:connectedLanDebugAndroidTest \
  -Pandroid.testInstrumentationRunnerArguments.class=com.tecnocable.go.HomeScreenTest
```

Resultado esperado: fallan las aserciones de expansión inmediata o de sección mixta si el código actual sigue dependiendo de `previewIndex` o del formato global de la fila.

- [ ] **Step 3: Hacer que el foco controle directamente el ancho.**

En `CenteredHorizontalPager.kt`:

1. Eliminar el estado `previewIndex` y la condición `previewReady` como requisito de expansión.
2. Mantener el scroll del último item enfocado, pero calcular:

```kotlin
val portrait = content is HomeContentItem.VodMovie || content is HomeContentItem.VodSeries
val restingWidth = if (portrait) cardHeight * (2f / 3f) else cardHeight * (16f / 9f)
val expanded = isFocused && portrait
val targetSlotWidth = if (expanded) expandedWidth else restingWidth
val slotWidth by animateDpAsState(
    targetValue = targetSlotWidth,
    animationSpec = tween(180),
    label = "catalog-card-slot",
)
```

El `Box` del item y el contenido de `ChannelPosterCard` deben recibir el mismo `slotWidth`. Así el vecino se mueve durante la animación y nunca queda debajo.

3. Calcular `portrait` por item. No usar `section.items.all { ... }`, porque rompe `Destacados` y `Mi lista` cuando mezclan canales.
4. Conservar una clave estable por `badge + id` y no usar el índice como key.

- [ ] **Step 4: Hacer que `ChannelPosterCard` tenga una única superficie visual.**

En `ChannelPosterCard.kt`:

- Mantener una sola `Card` interactiva.
- Eliminar cualquier segunda capa que vuelva a dibujar artwork/overlay expandido.
- La `Card` debe usar el ancho del slot recibido y cambiar solo el origen visual:

```kotlin
ContentArtwork(
    content = content,
    modifier = Modifier.fillMaxSize(),
    portrait = portrait && !expanded,
)
```

- En reposo: carátula vertical.
- En foco: artwork horizontal, overlay de título y acciones.
- Para cards portrait, `focusedScale = 1f`; la expansión la controla el slot. Para cards live horizontales, la escala máxima debe quedar en `1.02f` para no invadir el `spacedBy(16.dp)`.
- Conservar `home-content-${content.id}` en la `Card` y poner `home-preview-${content.id}` únicamente en el contenedor expandido.

- [ ] **Step 5: Ejecutar GREEN.**

```bash
./gradlew :app:connectedLanDebugAndroidTest \
  -Pandroid.testInstrumentationRunnerArguments.class=com.tecnocable.go.HomeScreenTest
```

Resultado esperado: todas las pruebas de `HomeScreenTest` pasan; las cards enfocadas son horizontales, las restantes siguen verticales y sus bounds no se cruzan.

---

### Task 2: Habilitar trailer silencioso únicamente para la card enfocada

**Files:**

- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/home/components/PreviewPlaybackPolicy.kt`
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/home/components/PosterPreviewPlayer.kt`
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/player/TvPlayerConfig.kt`
- Test: `app/src/test/java/com/tecnocable/go/presentation/screens/home/components/PreviewPlaybackPolicyTest.kt`
- Test: `app/src/test/java/com/tecnocable/go/presentation/screens/player/TvPlayerConfigTest.kt`

**Consumes:** `HomeContentItem.previewUrl`, `PosterPreviewPlayer`, `PreviewSlotManager` y `PlayerAudioRole.SILENT_PREVIEW`.

**Produces:** Preview de trailer de una sola card, con espera, cancelación y fallback visual.

- [ ] **Step 1: Añadir pruebas RED de política.**

Actualizar `PreviewPlaybackPolicyTest` con estos casos:

```kotlin
@Test
fun focusedCatalogCardMayPreviewWhenCatalogPreviewsAreEnabled() {
    assertTrue(shouldRenderPreview(PreviewSurface.CHANNEL_CARD, true, previewsEnabled = true))
}

@Test
fun unfocusedOrUnsupportedContentNeverPreviews() {
    assertFalse(shouldRenderPreview(PreviewSurface.CHANNEL_CARD, false, previewsEnabled = true))
    assertFalse(shouldRenderPreview(PreviewSurface.DETAIL, true, previewsEnabled = true))
}
```

Añadir a `TvPlayerConfigTest` una prueba de que el límite predeterminado de `PreviewSlotManager` es 1 y que una segunda adquisición falla hasta liberar la primera.

- [ ] **Step 2: Ejecutar RED.**

```bash
./gradlew :app:testDebugUnitTest \
  --tests '*PreviewPlaybackPolicyTest' \
  --tests '*TvPlayerConfigTest'
```

Resultado esperado: falla porque la política actual solo permite HERO y `catalogPreviewsEnabled` está desactivado.

- [ ] **Step 3: Cambiar la política sin habilitar superficies no solicitadas.**

En `PreviewPlaybackPolicy.kt`:

```kotlin
internal object PreviewPlaybackPolicy {
    const val catalogPreviewsEnabled = true
}

internal fun shouldRenderPreview(
    surface: PreviewSurface,
    isFocused: Boolean,
    previewsEnabled: Boolean = PreviewPlaybackPolicy.catalogPreviewsEnabled,
): Boolean = previewsEnabled && isFocused && when (surface) {
    PreviewSurface.HERO,
    PreviewSurface.CHANNEL_CARD,
    -> true
    PreviewSurface.DETAIL -> false
}
```

Usar paréntesis o una función `surface in setOf(...)` para que la precedencia sea inequívoca. `DETAIL` permanece sin preview automático.

En `TvPlayerConfig.kt`, cambiar únicamente el valor predeterminado de `DEFAULT_MAX_CONCURRENT_PREVIEWS` a `1`.

- [ ] **Step 4: Hacer robusto `PosterPreviewPlayer`.**

Mantener `dwellTimeMs = 650L`, pero agregar:

- `Player.Listener` dentro de `DisposableEffect`.
- estado `firstFrameReady`, inicialmente `false`.
- `onRenderedFirstFrame` cambia el estado a `true`.
- `onPlayerError` lo devuelve a `false`.
- La superficie usa alpha 0 mientras carga, dejando visible la carátula debajo.
- Al cambiar `previewUrl` o desmontar: pausar, limpiar media, cancelar el delay, liberar el slot y liberar el player.
- No crear player si `previewUrl` está vacío.

El player seguirá usando `PlayerAudioRole.SILENT_PREVIEW`, volumen 0 y sin audio focus.

- [ ] **Step 5: Ejecutar GREEN y revisar datos sensibles.**

```bash
./gradlew :app:testDebugUnitTest \
  --tests '*PreviewPlaybackPolicyTest' \
  --tests '*TvPlayerConfigTest'
rg -n 'Log\.|println|SharedPreferences|DataStore' \
  app/src/main/java/com/tecnocable/go/presentation/screens/home/components/PosterPreviewPlayer.kt
```

Resultado esperado: pruebas verdes y ningún trailer escrito en logs o almacenamiento.

---

### Task 3: Integrar estado visual carátula, trailer y foco

**Files:**

- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/home/components/ChannelPosterCard.kt`
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/home/components/PosterPreviewPlayer.kt`
- Test: `app/src/androidTest/java/com/tecnocable/go/HomeScreenTest.kt`

- [ ] **Step 1: Añadir pruebas RED de estados.**

Cubrir estas transiciones:

```text
sin foco -> poster vertical visible, sin PlayerSurface
foco sin URL -> card horizontal, poster/artwork visible, sin PlayerSurface
foco con URL -> card horizontal, poster visible durante 650 ms, luego preview tag/player
perder foco -> preview desaparece y la card vecina queda vertical
```

Las pruebas de red deben usar un `previewUrl` controlado y no depender de un servidor externo. Para la parte visual, comprobar tags/bounds y la política; no esperar reproducción real de una URL de Internet.

- [ ] **Step 2: Ejecutar RED.**

```bash
./gradlew :app:connectedLanDebugAndroidTest \
  -Pandroid.testInstrumentationRunnerArguments.class=com.tecnocable.go.HomeScreenTest
```

- [ ] **Step 3: Integrar la capa de preview en el orden correcto.**

Dentro de `ChannelPosterCard`, mantener este orden de dibujo:

```text
1. ContentArtwork, poster si está en reposo
2. PosterPreviewPlayer, solo si está enfocado y existe URL
3. FocusExpandedOverlay, encima del video o carátula
4. Barra de progreso, si existe
```

La pérdida de foco debe desmontar el `PosterPreviewPlayer`; no dejar players pausados ocupando slots.

- [ ] **Step 4: Ejecutar GREEN.**

```bash
./gradlew :app:connectedLanDebugAndroidTest \
  -Pandroid.testInstrumentationRunnerArguments.class=com.tecnocable.go.HomeScreenTest
```

Resultado esperado: solo la card con foco muestra el estado expandido y solo ella intenta reproducir trailer.

---

### Task 4: Verificar todas las secciones del navbar y cierre visual

**Files:**

- Test: `app/src/androidTest/java/com/tecnocable/go/HomeScreenTest.kt`
- Modify only if a failing test demuestra un defecto: `HomeScreen.kt`, `TopTenRail.kt` o `CenteredHorizontalPager.kt`

- [ ] **Step 1: Agregar una prueba por superficie de navegación.**

Verificar con datos locales:

```text
HOME: Destacados mixtos, película enfocada se expande y canal siguiente no se cruza.
PELÍCULAS: todas las cards reposo vertical; solo una enfocada horizontal.
SERIES: misma regla que Películas.
TV EN VIVO: cards horizontales estables, sin trailer ni solapamiento.
MI LISTA: mezcla de canal, película y serie sin cambiar el ancho de vecinos.
```

- [ ] **Step 2: Ejecutar la batería focalizada.**

```bash
./gradlew :app:connectedLanDebugAndroidTest \
  -Pandroid.testInstrumentationRunnerArguments.class=com.tecnocable.go.HomeScreenTest
./gradlew :app:compileLanDebugKotlin
git diff --check -- \
  app/src/main/java/com/tecnocable/go/presentation/screens/home/components/CenteredHorizontalPager.kt \
  app/src/main/java/com/tecnocable/go/presentation/screens/home/components/ChannelPosterCard.kt \
  app/src/main/java/com/tecnocable/go/presentation/screens/home/components/PosterPreviewPlayer.kt \
  app/src/main/java/com/tecnocable/go/presentation/screens/home/components/PreviewPlaybackPolicy.kt \
  app/src/main/java/com/tecnocable/go/presentation/screens/player/TvPlayerConfig.kt \
  app/src/androidTest/java/com/tecnocable/go/HomeScreenTest.kt
```

- [ ] **Step 3: Validación manual en TV/emulador.**

Recorrer cada tab con D-pad y confirmar:

1. La carátula vertical aparece antes del foco.
2. La card enfocada ocupa formato horizontal sin cubrir al vecino.
3. Tras 650 ms comienza el trailer silencioso si existe URL.
4. Al mover foco, el trailer anterior se detiene y la card vuelve a su ancho vertical.
5. Nunca hay dos previews activos ni pantalla negra cuando falta URL.

No modificar backend ni persistencia como parte de esta corrección.

---

## Revisión final del plan

- El problema geométrico queda cubierto por tests de bounds, no solo por screenshots.
- Las secciones mixtas quedan cubiertas por cálculo de formato por item.
- La política actual que desactiva previews queda cubierta por una prueba RED explícita.
- El máximo de un player evita trailers concurrentes y conflictos de decoder.
- La carátula permanece como fallback en carga, error o ausencia de URL.
- No se agregan dependencias ni se modifican APIs de catálogo o reproducción principal.
