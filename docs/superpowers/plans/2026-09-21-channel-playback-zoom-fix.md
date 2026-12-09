# Channel Playback Zoom Fix Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Eliminar la percepción de zoom al iniciar un canal, conservando reproducción fullscreen TV-first, relación de aspecto correcta y navegación D-pad.

**Architecture:** Se conserva el flujo actual `Home/Canales → AppRoute.Player → PlayerScreen`. La corrección se limita a la presentación Android: mantener `PlayerView` en modo `FIT`, reemplazar el artwork de arranque recortado por una transición neutral que preserve proporción y validar el tamaño real del video contra la superficie. No se cambia API, backend, HLS, Media3, heartbeat ni navegación.

**Tech Stack:** Kotlin, Jetpack Compose for TV, Android View interop, Media3 `ExoPlayer`/`PlayerView`, JUnit y pruebas instrumentadas Compose.

## Global Constraints

- Mantener el navbar de la aplicación: Inicio, Películas, Series, Canales y Mi lista.
- La reproducción continúa en una ruta fullscreen; un reproductor embebido dentro de Canales queda fuera de este plan.
- No usar `ZOOM`, `FILL` ni `ContentScale.Crop` para la presentación principal del canal.
- No modificar URL HLS, autorización de playback, heartbeat, progreso ni `profile_id`.
- No modificar los previews silenciosos de tarjetas en Inicio.
- Mantener D-pad, foco, overlays y botón Atrás.
- No registrar URLs firmadas, tokens ni cabeceras de playback.

---

## Diagnóstico comprobado

El problema no es un zoom aplicado por Android ni una alteración de resolución:

- Antes de reproducir, el canal está dentro de una tarjeta aproximada de `676×380`.
- Al pulsar OK, `TecnocableNavHost.kt` navega a `AppRoute.Player`.
- `PlayerScreen.kt` crea un `Box` con `Modifier.fillMaxSize()` y monta la superficie con `Modifier.fillMaxSize()`.
- En el AVD, la Activity, el buffer de video y la `SurfaceView` midieron `1920×1080`.
- SurfaceFlinger reportó transformación `IDENTITY`, `sourceCrop 1920×1080` y `displayFrame 1920×1080`.
- La señal inspeccionada también entregó frames `1920×1080`; por eso ocupa naturalmente toda la pantalla 16:9.
- No hay `graphicsLayer.scale`, rotación ni cambio de tamaño de ventana en el flujo del player.

La percepción de zoom tiene dos causas concretas:

1. **Cambio de contexto:** se pasa directamente de una tarjeta pequeña a un destino fullscreen. Es el comportamiento diseñado, pero visualmente parece una ampliación súbita.
2. **Fallback recortado:** mientras `player == null`, `PlayerScreen.kt` pinta `content.artworkUrl` con `ContentScale.Crop`. Una imagen de catálogo con otra relación de aspecto se amplía y recorta justo antes del primer frame, reforzando el efecto de zoom.

La superficie principal ya usa `AspectRatioFrameLayout.RESIZE_MODE_FIT` mediante `AspectRatioPlayerSurface.kt`. Esa política debe conservarse y cubrirse mejor con pruebas; reemplazarla por `ZOOM` o `FILL` reintroduciría el defecto.

## Mapa de archivos

| Archivo | Responsabilidad en la corrección |
| --- | --- |
| `app/src/main/java/com/tecnocable/go/presentation/screens/player/PlayerScreen.kt` | Eliminar el artwork fullscreen con `Crop` durante el arranque y mantener una transición neutral. |
| `app/src/main/java/com/tecnocable/go/presentation/screens/player/components/AspectRatioPlayerSurface.kt` | Aplicar explícitamente `FIT`, fondo negro y limpieza segura del `PlayerView`. |
| `app/src/test/java/com/tecnocable/go/presentation/screens/player/TvPlayerConfigTest.kt` | Conservar la prueba existente de `RESIZE_MODE_FIT`. |
| `app/src/test/java/com/tecnocable/go/presentation/screens/player/PlayerPresentationPolicyTest.kt` | Probar la política del artwork de arranque sin levantar Media3. |
| `app/src/androidTest/java/com/tecnocable/go/PlayerScreenTest.kt` | Verificar el estado de preparación, fullscreen estable y foco D-pad. |
| `app/src/androidTest/java/com/tecnocable/go/HomeScreenTest.kt` | Mantener la prueba existente que abre el canal enfocado con OK. |

## Task 1: Fijar la política de presentación con una prueba fallida

**Files:**

- Create: `app/src/test/java/com/tecnocable/go/presentation/screens/player/PlayerPresentationPolicyTest.kt`
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/player/PlayerScreen.kt`

**Interfaces:**

- Consumes: `androidx.compose.ui.layout.ContentScale`.
- Produces: `internal fun playerStartupArtworkScale(): ContentScale`.

- [ ] **Step 1: Escribir la prueba fallida**

```kotlin
package com.tecnocable.go.presentation.screens.player

import androidx.compose.ui.layout.ContentScale
import org.junit.Assert.assertEquals
import org.junit.Test

class PlayerPresentationPolicyTest {
    @Test
    fun `startup artwork never crops channel content`() {
        assertEquals(ContentScale.Fit, playerStartupArtworkScale())
    }
}
```

- [ ] **Step 2: Ejecutar la prueba y confirmar RED**

Run:

```bash
./gradlew :app:testStagingDebugUnitTest \
  --tests 'com.tecnocable.go.presentation.screens.player.PlayerPresentationPolicyTest'
```

Expected: FAIL de compilación porque `playerStartupArtworkScale` todavía no existe.

- [ ] **Step 3: Implementar la política mínima**

Agregar en `PlayerScreen.kt`, fuera de los composables:

```kotlin
internal fun playerStartupArtworkScale(): ContentScale = ContentScale.Fit
```

En el `AsyncImage` que se muestra cuando `player == null`, cambiar únicamente:

```kotlin
contentScale = playerStartupArtworkScale(),
```

No cambiar los `ContentScale.Crop` de scrubbing, episodios, similares o detalles: no forman parte de la superficie principal del canal.

- [ ] **Step 4: Ejecutar GREEN**

Run:

```bash
./gradlew :app:testStagingDebugUnitTest \
  --tests 'com.tecnocable.go.presentation.screens.player.PlayerPresentationPolicyTest'
```

Expected: PASS.

- [ ] **Step 5: Revisar visualmente el estado previo al primer frame**

Abrir un canal cuyo artwork sea 4:3. Durante `Preparando reproducción`, la imagen debe quedar completa con bandas negras si son necesarias; nunca recortada ni ampliada.

- [ ] **Step 6: Commit de la tarea**

```bash
git add \
  app/src/main/java/com/tecnocable/go/presentation/screens/player/PlayerScreen.kt \
  app/src/test/java/com/tecnocable/go/presentation/screens/player/PlayerPresentationPolicyTest.kt
git commit -m "fix(android): preserve channel artwork aspect ratio"
```

## Task 2: Hacer explícita la superficie segura del player

**Files:**

- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/player/components/AspectRatioPlayerSurface.kt`
- Modify: `app/src/test/java/com/tecnocable/go/presentation/screens/player/TvPlayerConfigTest.kt`

**Interfaces:**

- Consumes: `Player`, `PlayerView`, `AspectRatioFrameLayout.RESIZE_MODE_FIT`.
- Produces: `AspectRatioPlayerSurface(player, modifier)` con fondo neutral y sin controles nativos.

- [ ] **Step 1: Extender la prueba existente de política**

Mantener la prueba existente:

```kotlin
@Test
fun `primary playback preserves video aspect ratio`() {
    assertEquals(
        AspectRatioFrameLayout.RESIZE_MODE_FIT,
        primaryPlayerResizeMode(),
    )
}
```

No crear modos alternativos ni parámetros configurables: el player principal siempre debe usar `FIT`.

- [ ] **Step 2: Ejecutar la prueba de regresión antes del cambio**

Run:

```bash
./gradlew :app:testStagingDebugUnitTest \
  --tests 'com.tecnocable.go.presentation.screens.player.TvPlayerConfigTest.primary playback preserves video aspect ratio'
```

Expected: PASS; esta es una prueba de caracterización del arreglo ya presente.

- [ ] **Step 3: Endurecer `PlayerView` sin cambiar su tamaño**

En el bloque `PlayerView(context).apply` de `AspectRatioPlayerSurface.kt`, dejar explícito:

```kotlin
useController = false
resizeMode = primaryPlayerResizeMode()
setShutterBackgroundColor(android.graphics.Color.BLACK)
this.player = player
```

En `update`, conservar:

```kotlin
playerView.resizeMode = primaryPlayerResizeMode()
playerView.player = player
```

En `onRelease`, conservar:

```kotlin
playerView.player = null
```

El fondo negro evita que un frame anterior o el fondo transparente parezcan una ampliación durante el cambio de superficie. No usar `keepContentOnPlayerReset = true` para canales en vivo.

- [ ] **Step 4: Ejecutar las pruebas de player**

Run:

```bash
./gradlew :app:testStagingDebugUnitTest \
  --tests 'com.tecnocable.go.presentation.screens.player.TvPlayerConfigTest' \
  --tests 'com.tecnocable.go.presentation.screens.player.PlayerPresentationPolicyTest'
```

Expected: PASS.

- [ ] **Step 5: Commit de la tarea**

```bash
git add \
  app/src/main/java/com/tecnocable/go/presentation/screens/player/components/AspectRatioPlayerSurface.kt \
  app/src/test/java/com/tecnocable/go/presentation/screens/player/TvPlayerConfigTest.kt
git commit -m "fix(android): stabilize channel player surface"
```

## Task 3: Cubrir la transición TV-first y el foco

**Files:**

- Modify: `app/src/androidTest/java/com/tecnocable/go/PlayerScreenTest.kt`
- Verify: `app/src/androidTest/java/com/tecnocable/go/HomeScreenTest.kt`

**Interfaces:**

- Consumes: `PlayerScreen`, `PlayerUiState.Authorizing` y tags existentes de controles.
- Produces: regresión instrumentada de preparación y navegación D-pad.

- [ ] **Step 1: Añadir test de contenedor estable durante autorización**

Añadir a `PlayerScreenTest.kt`:

```kotlin
@Test
fun authorizationKeepsAStableFullscreenContainer() {
    composeRule.setContent {
        TecnocableTheme {
            PlayerScreen(PlayerUiState.Authorizing, onRetry = {})
        }
    }

    composeRule.onNodeWithText("Autorizando reproducción").assertIsDisplayed()
}
```

Esta prueba reutiliza el estado real existente y evita crear un `ExoPlayer` falso.

- [ ] **Step 2: Ejecutar pruebas instrumentadas específicas**

Run:

```bash
./gradlew :app:connectedStagingDebugAndroidTest \
  -Pandroid.testInstrumentationRunnerArguments.class=com.tecnocable.go.PlayerScreenTest,com.tecnocable.go.PlayerOptionsSheetTest
```

Expected: todas las pruebas pasan y las opciones conservan foco D-pad.

- [ ] **Step 3: Verificar apertura del canal con OK**

Run:

```bash
./gradlew :app:connectedStagingDebugAndroidTest \
  -Pandroid.testInstrumentationRunnerArguments.class=com.tecnocable.go.HomeScreenTest#dpadOkPlaysFocusedChannelId
```

Expected: PASS; el canal enfocado sigue enviando el ID correcto al flujo de reproducción.

- [ ] **Step 4: Commit de la tarea**

```bash
git add app/src/androidTest/java/com/tecnocable/go/PlayerScreenTest.kt
git commit -m "test(android): cover stable channel playback transition"
```

## Task 4: Validación real con relaciones de aspecto distintas

**Files:**

- Modify: ninguno.

**Interfaces:**

- Consumes: build `stagingDebug`, AVD/TV y dos señales conocidas.
- Produces: evidencia de aceptación sin modificar código.

- [ ] **Step 1: Instalar la build validada**

Run:

```bash
./gradlew :app:installStagingDebug
```

Expected: instalación correcta en el Android TV conectado.

- [ ] **Step 2: Validar señal 16:9**

Abrir Canales, enfocar un canal 1920×1080 y pulsar OK. Verificar:

- El destino de reproducción ocupa la pantalla completa.
- No hay animación de escala ni salto de tamaño después del primer frame.
- La superficie no recorta logos, textos de borde ni subtítulos incrustados.
- Los controles aparecen encima del video y desaparecen sin modificar su escala.

- [ ] **Step 3: Validar señal 4:3**

Abrir una señal 4:3. Verificar:

- Aparecen bandas laterales negras.
- La imagen completa permanece visible.
- No se estira a 16:9.
- No se usa crop para llenar la pantalla.

- [ ] **Step 4: Comparar dimensiones del compositor**

Run:

```bash
adb -s emulator-5554 shell dumpsys SurfaceFlinger --layers | \
  rg -n -C 12 'SurfaceView\[com\.tecnocable\.go/com\.tecnocable\.go\.MainActivity\]'
```

Expected para una señal 16:9: transformación `IDENTITY` y `displayFrame` dentro de `1920×1080`. Para 4:3, la presentación debe preservar proporción; la aceptación visual de las bandas es obligatoria aunque el buffer físico siga siendo de tamaño de salida.

- [ ] **Step 5: Validar regresiones funcionales**

Confirmar con control remoto:

1. OK inicia el canal.
2. Atrás muestra/cierra controles según el comportamiento actual y luego retorna a Canales.
3. Izquierda/derecha no cambian escala del video.
4. Opciones de audio/subtítulos conservan foco.
5. El audio sigue habilitado.
6. Heartbeat y cierre de playback continúan ejecutándose.

## Criterios de aceptación

- La entrada a un canal sigue siendo fullscreen, pero ya no muestra una imagen previa recortada o ampliada.
- El primer frame no provoca un segundo cambio visible de escala.
- Video 16:9 llena la pantalla sin recorte.
- Video 4:3 muestra bandas laterales sin deformación.
- `PlayerView.resizeMode` permanece en `RESIZE_MODE_FIT`.
- No existe `ZOOM`, `FILL` ni `ContentScale.Crop` en la presentación principal del canal.
- No se altera la navegación D-pad, controles, audio, HLS, Media3, heartbeat ni retorno a Canales.
- No se modifican backend, panel web ni contratos API.

## Riesgos y límites

- Una señal que ya venga recortada desde el proveedor no puede reconstruirse desde Android; debe corregirse en origen.
- Un canal 16:9 en una TV 16:9 debe llenar toda la pantalla. Eso no es zoom.
- Si el producto desea mantener navbar y catálogo visibles durante playback, se requiere un diseño de reproductor embebido distinto; no es una corrección de zoom y queda fuera de este plan.
- `FLAG_SECURE` puede impedir capturas del video; la verificación debe combinar inspección visual directa y `SurfaceFlinger`.

## Orden recomendado de implementación

1. Task 1: eliminar el fallback `Crop` con TDD.
2. Task 2: hacer explícita la superficie negra + `FIT`.
3. Task 3: ejecutar regresiones Compose/D-pad.
4. Task 4: aceptar visualmente con señales 16:9 y 4:3.
