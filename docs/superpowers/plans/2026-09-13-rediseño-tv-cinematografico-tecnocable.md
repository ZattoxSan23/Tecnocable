# Tecnocable TV Cinematic Redesign Implementation Plan

## Avance de implementación — 13 de septiembre de 2026

Se aplicó una primera integración mediante cambios puntuales en los componentes existentes, sin reemplazar pantallas completas ni modificar contratos del backend.

- Aplicado: paleta nocturna azul/cian, tipografía y radios compartidos; navegación textual con subrayado; hero integrado al desplazamiento del catálogo con iconos y acción de detalles; póster vertical real y expansión horizontal diferida como capa sin alterar el objetivo de foco; eliminación del doble escalado; filas horizontales para canales y continuar viendo; indicador de progreso persistente; thumbnails y duración de episodios; perfiles más limpios y adaptativos; acceso adaptable; cuenta desplazable; skeleton del catálogo y spinner animado.
- Conservado: reproducción, audio, subtítulos, marcadores, contratos API y protección que desactiva los previews de video del catálogo. La expansión utiliza imágenes, no decodificadores adicionales.
- Pruebas: se añadió una regresión que verifica expansión, posición estable de la tarjeta vecina, navegación a la derecha y cierre de la expansión. Se comprueba también que póster y backdrop no se confundan.
- Verificación ejecutada: `assembleStagingDebug`, `testStagingDebugUnitTest` y 22 pruebas instrumentadas de catálogo, acceso, perfiles/cuenta, splash, controles, opciones y salida del reproductor: todas aprobadas en el emulador Android 13 de 1080p. `git diff --check` sin errores.
- Pendiente del plan completo: navbar superpuesta al hero, coordinación única de previews si se decide reactivarlos, restauración persistente por identificadores entre rutas, variantes completas del detalle y cabecera de serie, sustitución del splash prolongado por skeleton y aceptación visual/perfilado en 720p, 4K y TV física. No se considera completada esa matriz ni se garantiza rendimiento en hardware no probado.

Las casillas originales se conservan como referencia: esta integración no ejecuta los pasos de commits ni introduce todas las abstracciones nuevas propuestas por el plan.

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Rediseñar todas las superficies del cliente Android TV con una experiencia de catálogo cinematográfica inspirada en patrones de Netflix TV, pero con identidad azul/cian propia de Tecnocable y sin copiar marca, textos, recursos ni arte de Netflix.

**Architecture:** Mantener Jetpack Compose para TV, la navegación actual y todos los contratos backend. Introducir un sistema de tokens TV, métricas adaptativas por viewport y componentes de catálogo separados por tipo de contenido. Las películas y series usarán póster vertical en reposo y una vista horizontal enriquecida al obtener foco, sin cambiar la geometría del `LazyRow`; episodios, continuar viendo y canales se conservarán horizontales porque su información depende de thumbnail, duración y progreso.

**Tech Stack:** Kotlin, Jetpack Compose, `androidx.tv.material3`, Compose Foundation `LazyRow`/`LazyColumn`, Coil 3, Media3, Hilt, pruebas JUnit y Compose UI tests.

## Global Constraints

- Usar exclusivamente `androidx.tv.material3.MaterialTheme` en interfaces TV. No mezclar Material móvil.
- Conservar colores Tecnocable: fondo nocturno azul, acento cian y azul de marca. No usar rojo Netflix, logotipo Netflix, textos Netflix ni artes Netflix.
- El D-pad es la interacción primaria. El foco debe ser visible, predecible y restaurarse al volver de detalle o reproducción.
- Ninguna pulsación de flecha debe crear, preparar o reproducir más de un preview Media3. No animar tamaño, padding, ancho, alto ni márgenes durante navegación por D-pad.
- La tarjeta enfocada puede cambiar de presentación, pero el espacio de la fila debe permanecer estable. El cambio usa capas, `zIndex`, `graphicsLayer` y una zona de expansión reservada, nunca una mutación de ancho dentro del `LazyRow`.
- No añadir un botón visible de Volver. El control Back físico conserva el comportamiento actual.
- Texto de lectura a distancia: cuerpo mínimo 18sp, título de rail mínimo 20sp, encabezados 28sp o más. Toda imagen interactiva lleva descripción semántica.
- Cubrir 720p, 1080p, 4K y televisores con overscan usando restricciones disponibles en dp y márgenes seguros, no una resolución fija en píxeles.
- El reproductor actual conserva su arquitectura, su lógica de marcadores y sus controles. Esta iniciativa solo alinea tokens, foco, tamaños y transiciones con el catálogo.
- Respetar `ANIMATOR_DURATION_SCALE = 0`: cuando el usuario desactive animaciones, los cambios de foco y preview son instantáneos.

---

## Design Read

**Lectura:** aplicación de streaming para sala, vista a diez pies y manejo con control remoto, con lenguaje cinematográfico sobrio, jerarquía tipo Netflix TV y acento tecnológico azul/cian de Tecnocable.

- `DESIGN_VARIANCE: 4/10`. El catálogo debe ser familiar, estable y fácil de recorrer.
- `MOTION_INTENSITY: 3/10`. Solo cambios que expliquen foco, cambio de backdrop y apertura de panel. Nunca coreografía decorativa ni retraso en flechas.
- `VISUAL_DENSITY: 4/10`. Mucho arte, poco texto simultáneo, metadatos solo donde ayudan a elegir.

## Auditoría de base

| Hallazgo actual | Consecuencia | Decisión de rediseño |
| --- | --- | --- |
| `TvTopNavigation` usa tarjetas tipo píldora para cada pestaña. | Parece una barra de filtros móvil y distrae del arte. | Navegación textual transparente, activo por peso y subrayado cian. El foco usa contenedor sutil, no una píldora permanente. |
| El hero mide entre 176dp y 232dp y se recorta como tarjeta. | No genera entrada cinematográfica ni aprovecha el ancho TV. | Hero full-bleed de 42 a 52 por ciento de la altura útil, con degradados de legibilidad y barra superior superpuesta. |
| `HomeContentItem` descarta el `posterUrl` y usa backdrop en las tarjetas. | No es posible mostrar póster vertical real en películas y series. | Exponer `posterUrl` en el modelo de presentación y mantener `backdropUrl` solo para hero, detalle y expansión horizontal. |
| `CenteredCarouselItem` y `ChannelPosterCard` escalan ambos a 1.1. | La tarjeta recibe escala multiplicada, hasta 1.21, puede invadir rails y producir jank. | Un único propietario de foco y una única escala, máximo 1.045. |
| El cambio de foco actual mezcla spring, elevación, overlay y preview dentro de cada tarjeta. | Demasiado trabajo al recorrer rápido y resultado visual inconsistente. | Un controlador de foco por rail, preview diferido y `FocusPreviewLayer` único. |
| Detalle muestra un botón visual Volver. | Ocupa espacio y contradice el lenguaje natural de Android TV. | Eliminarlo de acciones. Back físico vuelve a catálogo. |
| La captura actual de error presenta texto rojo enorme en el centro. | Se siente técnico y rompe la inmersión. | Estado de recuperación contenido, icono, mensaje corto, detalle secundario y un solo CTA enfocado. |

## Especificación visual global

### Paleta y superficies

| Token | Valor | Uso |
| --- | --- | --- |
| `tvBackground` | `#03070F` | Fondo de app y zonas sin arte. |
| `tvBackdropScrimStart` | `#03070F` al 96% | Lado izquierdo de hero y detalle. |
| `tvBackdropScrimEnd` | `#03070F` al 78% | Pie de hero, detalle y listado. |
| `tvSurfaceRest` | `#0A1320` | Paneles, cards de cuenta y hojas. |
| `tvSurfaceFocus` | `#10243B` | Fondo de tabs, botones y filas enfocadas. |
| `tvBrand` | `#0284C7` | Acción primaria. |
| `tvFocus` | `#67E8F9` | Borde de foco de 3dp y acento seleccionado. |
| `tvTextPrimary` | `#F8FAFC` | Título y acción primaria sobre arte oscuro. |
| `tvTextSecondary` | `#CBD5E1` | Metadata y descripciones. |
| `tvTextTertiary` | `#94A3B8` | Datos auxiliares. |
| `tvDanger` | `#EF4444` | Solo errores y acción destructiva. Nunca como color de navegación. |

No dibujar bordes azules en reposo. Una tarjeta quieta debe depender del arte. El borde cian, una sombra azul tenue y una escala pequeña aparecen solo en foco. Los botones primarios son claros o azul marca, nunca un contorno azul translúcido por defecto.

### Tipografía, forma y espaciado

- Fuente: `FontFamily.SansSerif` existente, con jerarquía `displayLarge 52sp`, `headlineLarge 40sp`, `titleLarge 28sp`, `titleMedium 22sp`, `bodyLarge 20sp`, `bodyMedium 18sp`, `labelLarge 18sp`.
- Forma: media de 6dp para arte y controles; 8dp para paneles; 10dp solo para diálogos. El radio actual de 14dp y 20dp se reduce para un lenguaje más editorial y menos móvil.
- Escala base: `4, 8, 12, 16, 24, 32, 48, 64dp`.
- Margen seguro horizontal: `max(32dp, 4% del ancho disponible)`. Margen superior: `max(20dp, 3% de la altura)`. Ningún texto esencial toca bordes físicos.

### Viewports TV

`TvViewportMetrics` debe calcularse con `BoxWithConstraints` y no depender únicamente de `LocalConfiguration.screenWidthDp`.

| Clase | Ancho disponible | Catálogo | Hero | Gutter |
| --- | --- | --- | --- | --- |
| `CompactTv` | menor de 960dp | 4 pósters visibles | 42% de alto útil, mínimo 300dp | 32dp |
| `StandardTv` | 960dp a 1439dp | 5 pósters visibles | 46% de alto útil, máximo 520dp | 48dp |
| `WideTv` | 1440dp o más | 6 pósters visibles | 52% de alto útil, máximo 640dp | 64dp |

Los valores se aplican a área disponible, por lo que una TV 4K con densidad alta no genera controles microscópicos. Mantener relación 16:9 de backdrop y 2:3 de póster sin estirar imágenes.

### Foco y movimiento

1. Flecha: mover foco y actualizar `focusedId` inmediatamente. La tarjeta se escala una vez a `1.045f`, con borde cian 3dp y sombra 10dp. Si hay animación habilitada, usar `tween(90ms, FastOutSlowInEasing)`; en caso contrario `snap()`.
2. Después de 450ms de foco estable: mostrar `FocusPreviewLayer`. Si hay trailer y slot libre, iniciar un solo preview sin audio después de 700ms. Si la flecha vuelve a moverse, cancelar coroutine, liberar slot y conservar arte estático.
3. No cambiar ancho ni alto del ítem del `LazyRow`. La capa enfocada puede extenderse a la derecha, o a la izquierda en los dos últimos ítems, sobre una zona vacía reservada del rail.
4. Al abrir detalle o player: guardar `railId`, `itemId` y `LazyListState` del rail. Al volver, usar `focusRestorer()` y restaurar el mismo elemento antes de solicitar foco.
5. El backdrop puede hacer crossfade de 160ms solo tras 300ms de foco estable. El arte no cambia con cada pulsación rápida.

## Comportamiento por superficie

### 1. Splash

- Fondo nocturno uniforme, logotipo Tecnocable al centro y loader de arco cian de 28dp.
- Sin texto largo. Copia: `Preparando tu experiencia` con estilo secundario.
- Si tarda más de tres segundos, sustituir spinner por skeleton de hero y rails para evitar una pantalla vacía.

### 2. Acceso y QR

- Composición de dos columnas solo en `StandardTv` y `WideTv`: QR en una tarjeta de superficie izquierda y explicación con código grande en la derecha.
- En `CompactTv`, QR centrado, código debajo y la alternativa DNI/contraseña como botón secundario inferior.
- El QR mide 240dp, el código 32sp con espaciado de letras moderado. Mantener temporizador legible y una acción `Generar un código nuevo` cuando expire.
- Los campos manuales son una ruta secundaria. Mostrar un foco claro de 3dp y teclado solamente después de OK.

### 3. Perfiles

- Sustituir cards altas con panel de fondo por avatares cuadrados de 152dp, 184dp o 216dp según viewport.
- Arte del perfil ocupa el cuadrado. Nombre debajo; distintivo infantil en texto secundario, no en una gran tarjeta.
- Foco: marco cian externo, escala 1.06, nombre blanco. Perfil seleccionado: marcador cian discreto bajo el nombre, no borde constante.

### 4. Navegación principal

- Estructura: logo Tecnocable compacto, `Inicio`, `Películas`, `Series`, `En vivo`, `Mi lista`; separador flexible; icono Buscar solo si existe búsqueda funcional; avatar de perfil.
- La barra inicia sobre el hero a 88% transparente. Al bajar desde hero se convierte en fondo `tvBackground` al 96%.
- Activo: texto primario semibold y línea inferior de 3dp cian. En foco sin seleccionar: fondo `tvSurfaceFocus` con radio 4dp. Sin píldoras permanentes.
- Al elegir pestaña con OK, el contenido cambia y el foco va al primer control significativo de la vista, no al primer elemento decorativo.

### 5. Hero de Inicio

- Backdrop 16:9 full-bleed, no encapsulado en card redondeada.
- Degradado horizontal fuerte a la izquierda y vertical al pie. El texto queda en una columna máxima de 560dp y ocupa máximo 42% del ancho.
- Orden: badge de tipo, logo/título, una línea de metadata, descripción máximo dos líneas, botones `Reproducir` y `Más información`.
- `Reproducir` es claro con icono play oscuro. `Más información` es superficie gris sólida, no vidrio ni borde azul.
- Autopreview solo si hay preview válido, red estable y foco se mantiene. Sin preview, backdrop permanece nítido.

### 6. Rails y cards

| Rail | Reposo | Foco | Acción OK |
| --- | --- | --- | --- |
| Películas | Póster 2:3, arte limpio sin texto duplicado | Capa 16:9 con backdrop, título, metadata, CTA y opcional preview | Abrir detalle |
| Series | Póster 2:3 | Igual a películas, badge `Serie` y temporadas | Abrir serie |
| Continuar viendo | Thumbnail 16:9 y barra de progreso | Thumbnail 16:9 más título, T:E, restante y CTA continuar | Reanudar episodio o película |
| En vivo | Logo/programa 16:9 | Programa actual, hora de fin y CTA ver canal | Abrir reproducción |
| Mi lista | Mismo tipo original | Misma capa según película, serie o canal | Abrir detalle o reproducir |

La transición solicitada de vertical a horizontal se implementa de manera profesional: el póster no cambia sus constraints. Al enfocar se mantiene el póster como ancla y aparece por encima una tarjeta horizontal 16:9 enriquecida. Esto evita que la fila salte, que el D-pad pierda su ruta y que Compose re-mida todos los ítems. Al salir de foco la capa desaparece de inmediato y vuelve el póster vertical.

### 7. Detalle de película y canal

- Fondo full-bleed con backdrop. Columna izquierda a 8% del ancho, centrada verticalmente.
- Sin botón `Volver`. Acciones: `Reproducir` o `Continuar`, `Mi lista`, `Tráiler` solo cuando exista y `Más como esto` como ancla que baja al rail.
- Metadata en una línea: año, clasificación, duración, calidad, audio y géneros. Los avisos de contenido se muestran debajo como texto leve, no como alarma roja.
- Descripción máximo cuatro líneas, reparto y dirección en dos líneas de tono terciario.
- Si falla el backdrop, fondo nocturno, poster a la derecha y texto intacto. Nunca vacío negro sin jerarquía.

### 8. Serie y temporadas

- Cabecera equivalente al detalle: backdrop de la serie, título, metadata, `Continuar T2:E1` cuando exista progreso y `Reproducir desde el inicio` como secundaria.
- Selector de temporadas en texto/botones compactos, activo con línea cian y no con botones gigantes.
- Episodios como filas horizontales de 16:9: thumbnail de 280x158dp en `StandardTv`, índice, título, duración, descripción de dos líneas y progreso individual.
- Foco eleva una fila a `1.02`, muestra el CTA `Reproducir` al extremo y cambia el backdrop al thumbnail si no hay arte de episodio. No duplicar la misma información del episodio en hero y fila al mismo tiempo.
- Los episodios no deben mezclarse entre temporadas. La clave de foco y progreso es `seriesId + seasonId + episodeId`; el rail de continuar viendo recibe solo el último progreso visto de la serie.

### 9. Reproductor

- Conservar el layout y la lógica premium ya implementados: controles centrales, barra de tiempo, previews de scrub, idioma/subtítulos, velocidad, siguiente episodio, rail de salida y similares.
- Sustituir solo superficies globales por `tvSurfaceRest`, `tvSurfaceFocus`, borde cian de 3dp y radio 6dp.
- El overlay aparece por interacción y se oculta por timeout. Flechas y playback no reinician más de una animación. Los botones de opciones no usan borde azul en reposo.
- La salida de episodios debe conservar imagen real de episodio, temporada activa, continuar en el último episodio visto y rail de títulos similares; no mostrar controles de temporada para películas o canales.

### 10. Cuenta, estados vacíos y errores

- Cuenta pasa a lista lateral de ajustes: perfil grande a la izquierda, datos y acciones en filas enfocables a la derecha. Separar `Cambiar perfil` de `Cerrar sesión` con un divisor y color destructivo solo al enfocar el segundo.
- Loading: skeleton de hero y cuatro cards por rail, no texto centrado.
- Vacío: arte contextual, titular corto, explicación de una línea y CTA única.
- Error: icono de conexión, título `No se pudo cargar este contenido`, detalle `Comprueba tu conexión e inténtalo de nuevo` y botón `Reintentar` enfocado. El error es `tvDanger` solo en icono pequeño; el titular usa texto primario.

---

## File Structure

| Ruta | Responsabilidad |
| --- | --- |
| `app/src/main/java/com/tecnocable/go/presentation/theme/TvViewportMetrics.kt` | Clasificación de viewport, gutters, alturas hero y tamaños de card. |
| `app/src/main/java/com/tecnocable/go/presentation/theme/TvCatalogTokens.kt` | Aspect ratios, escalas, bordes, radios y timing de foco. |
| `app/src/main/java/com/tecnocable/go/presentation/theme/Color.kt` | Tokens de color de superficies y foco. |
| `app/src/main/java/com/tecnocable/go/presentation/theme/Theme.kt` | Tipografía, shapes y providers de tokens. |
| `app/src/main/java/com/tecnocable/go/presentation/screens/home/HomeViewModel.kt` | Exponer `posterUrl` sin romper contratos existentes. |
| `app/src/main/java/com/tecnocable/go/presentation/screens/home/components/ImmersivePosterRail.kt` | Rail nuevo para película y serie: póster en reposo y overlay horizontal enfocado. |
| `app/src/main/java/com/tecnocable/go/presentation/screens/home/components/FocusedMediaPreview.kt` | Overlay, dwell, cancelación y preview único. |
| `app/src/main/java/com/tecnocable/go/presentation/screens/home/components/MediaArtwork.kt` | Selección segura de póster, backdrop, thumbnail y fallback. |
| `app/src/main/java/com/tecnocable/go/presentation/screens/home/components/TvTopNavigation.kt` | Navegación superior cinematográfica. |
| `app/src/main/java/com/tecnocable/go/presentation/screens/home/components/HeroSection.kt` | Hero full-bleed y acciones. |
| `app/src/main/java/com/tecnocable/go/presentation/screens/home/HomeScreen.kt` | Orquestar hero, rails y restauración de foco. |
| `app/src/main/java/com/tecnocable/go/presentation/screens/home/ContentDetailScreen.kt` | Detalle de película/canal sin botón Volver. |
| `app/src/main/java/com/tecnocable/go/presentation/screens/series/SeriesScreen.kt` | Cabecera de serie, selector de temporada y episodios. |
| `app/src/main/java/com/tecnocable/go/presentation/screens/login/LoginScreen.kt` | Acceso QR responsive. |
| `app/src/main/java/com/tecnocable/go/presentation/screens/profiles/ProfilesScreen.kt` | Selector de perfiles. |
| `app/src/main/java/com/tecnocable/go/presentation/screens/account/AccountScreen.kt` | Cuenta y acciones de sesión. |
| `app/src/main/java/com/tecnocable/go/presentation/screens/player/components/*.kt` | Alineación de tokens del player sin cambio funcional. |
| `app/src/test/java/com/tecnocable/go/presentation/theme/TvViewportMetricsTest.kt` | Prueba unitaria de tamaños por clase. |
| `app/src/test/java/com/tecnocable/go/presentation/screens/home/HomeContentItemArtworkTest.kt` | Prueba de prioridad póster/backdrop/thumbnail. |
| `app/src/androidTest/java/com/tecnocable/go/TvCatalogFocusTest.kt` | D-pad, foco, restauración y ausencia de doble escala. |

---

## Tasks

### Task 1: Fundaciones visuales y métricas adaptativas

**Files:**
- Create: `app/src/main/java/com/tecnocable/go/presentation/theme/TvViewportMetrics.kt`
- Create: `app/src/main/java/com/tecnocable/go/presentation/theme/TvCatalogTokens.kt`
- Modify: `app/src/main/java/com/tecnocable/go/presentation/theme/Color.kt`
- Modify: `app/src/main/java/com/tecnocable/go/presentation/theme/Theme.kt`
- Test: `app/src/test/java/com/tecnocable/go/presentation/theme/TvViewportMetricsTest.kt`

**Interfaces:**

```kotlin
enum class TvViewportClass { CompactTv, StandardTv, WideTv }

@Immutable
data class TvViewportMetrics(
    val viewportClass: TvViewportClass,
    val horizontalGutter: Dp,
    val heroHeight: Dp,
    val posterWidth: Dp,
    val focusedPreviewWidth: Dp,
    val episodeThumbnailWidth: Dp,
)

fun resolveTvViewportMetrics(maxWidth: Dp, maxHeight: Dp): TvViewportMetrics
```

- [ ] **Step 1: Write the failing metric tests.**

```kotlin
@Test fun standardTv_hasFivePosterSlotsAndSafeGutter() {
    val metrics = resolveTvViewportMetrics(1200.dp, 675.dp)
    assertEquals(TvViewportClass.StandardTv, metrics.viewportClass)
    assertEquals(48.dp, metrics.horizontalGutter)
    assertTrue(metrics.posterWidth * 5 < 1200.dp - metrics.horizontalGutter * 2)
}

@Test fun wideTv_doesNotIncreaseTextOrControlsBeyondReadableBounds() {
    val metrics = resolveTvViewportMetrics(1920.dp, 1080.dp)
    assertEquals(TvViewportClass.WideTv, metrics.viewportClass)
    assertTrue(metrics.heroHeight <= 640.dp)
}
```

- [ ] **Step 2: Run the test and confirm it fails because the resolver does not exist.**

Run: `./gradlew :app:testLanDebugUnitTest --tests '*TvViewportMetricsTest'`

Expected: compilation failure referencing `resolveTvViewportMetrics`.

- [ ] **Step 3: Implement only the metrics resolver and catalog tokens.**

```kotlin
object TvCatalogTokens {
    const val PosterAspect = 2f / 3f
    const val LandscapeAspect = 16f / 9f
    const val FocusedScale = 1.045f
    val FocusBorder = 3.dp
    val CardRadius = 6.dp
    const val FocusDwellMillis = 450L
    const val PreviewDwellMillis = 700L
}
```

Use `BoxWithConstraints` at each root screen and provide metrics through a static `CompositionLocal`; do not compute multiple different width breakpoints inside card composables.

- [ ] **Step 4: Apply tokenized color, shape and typography changes.**

Keep existing blue/cyan roles but map them to rest, focus, primary action and readable text roles. Reduce image/card radius to 6dp and set global `usesCleartextTraffic` changes out of scope.

- [ ] **Step 5: Run the focused test, all unit tests and compilation.**

Run: `./gradlew :app:testLanDebugUnitTest :app:assembleLanDebug`

Expected: `BUILD SUCCESSFUL`.

- [ ] **Step 6: Commit.**

```bash
git add app/src/main/java/com/tecnocable/go/presentation/theme app/src/test/java/com/tecnocable/go/presentation/theme
git commit -m "feat(tv): add responsive cinematic design tokens"
```

### Task 2: Modelo de arte por intención

**Files:**
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/home/HomeViewModel.kt`
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/home/components/ChannelArtGenerator.kt`
- Create: `app/src/main/java/com/tecnocable/go/presentation/screens/home/components/MediaArtwork.kt`
- Test: `app/src/test/java/com/tecnocable/go/presentation/screens/home/HomeContentItemArtworkTest.kt`

**Interfaces:**

```kotlin
sealed interface HomeContentItem {
    val posterUrl: String?
    val backdropUrl: String?
    val thumbnailUrl: String?
}

enum class MediaArtworkRole { Poster, Backdrop, Thumbnail }

fun HomeContentItem.artworkFor(role: MediaArtworkRole): String?
```

- [ ] **Step 1: Write the failing artwork priority tests.**

```kotlin
@Test fun movie_usesPosterForCollapsedCatalogCard() {
    val item = movieItem(poster = "poster.jpg", backdrop = "backdrop.jpg")
    assertEquals("poster.jpg", item.artworkFor(MediaArtworkRole.Poster))
}

@Test fun episode_usesThumbnailForPosterFallbackAndBackdrop() {
    val item = episodeItem(thumbnail = "episode.jpg")
    assertEquals("episode.jpg", item.artworkFor(MediaArtworkRole.Poster))
    assertEquals("episode.jpg", item.artworkFor(MediaArtworkRole.Backdrop))
}
```

- [ ] **Step 2: Run and confirm failure.**

Run: `./gradlew :app:testLanDebugUnitTest --tests '*HomeContentItemArtworkTest'`

Expected: missing `posterUrl` and `artworkFor`.

- [ ] **Step 3: Implement field mapping.**

`VodMovie.posterUrl` maps `movie.posterUrl`; `VodSeries.posterUrl` maps `series.posterUrl`; episodes use `thumbnailUrl`; live channels use their art/logo. Preserve `backdropUrl` for hero and detail only.

- [ ] **Step 4: Replace generic artwork usage with semantic artwork usage.**

`MediaArtworkRole.Poster` uses `ContentScale.Crop` at 2:3. `Backdrop` uses 16:9 with a neutral surface fallback. Never crop a poster into the hero if a backdrop exists.

- [ ] **Step 5: Run focused test and full unit suite.**

Run: `./gradlew :app:testLanDebugUnitTest`

Expected: all tests pass.

- [ ] **Step 6: Commit.**

```bash
git add app/src/main/java/com/tecnocable/go/presentation/screens/home app/src/test/java/com/tecnocable/go/presentation/screens/home
git commit -m "feat(tv): separate poster and backdrop artwork roles"
```

### Task 3: Navegación y hero cinematográficos

**Files:**
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/home/components/TvTopNavigation.kt`
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/home/components/HeroSection.kt`
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/home/HomeScreen.kt`
- Test: `app/src/androidTest/java/com/tecnocable/go/HomeScreenTest.kt`

- [ ] **Step 1: Add failing UI assertions for navigation semantics.**

```kotlin
composeRule.onNodeWithTag("home-tab-home").assertIsSelected()
composeRule.onNodeWithTag("home-hero-play").assertExists()
composeRule.onNodeWithTag("home-top-nav").assertExists()
```

Add a test that pressing right between tabs changes selected tab without requesting playback preview.

- [ ] **Step 2: Run the instrumentation test and record the expected failure.**

Run: `./gradlew :app:connectedLanDebugAndroidTest --tests '*HomeScreenTest'`

Expected: missing `home-top-nav` semantics or preview assertion.

- [ ] **Step 3: Replace tab cards with focusable text destinations.**

Use transparent rest state, selected underline, a subtle 4dp focused surface, `focusProperties` for deterministic left/right movement and a single selected semantics role. Keep current top-level destinations.

- [ ] **Step 4: Rebuild `HeroSection` using viewport metrics.**

The hero must fill width, use full-bleed backdrop, have un-clipped gradients, title width cap, metadata, `Reproducir` and `Más información`. Do not auto-play preview until focus remains stable for `PreviewDwellMillis` and slot acquisition succeeds.

- [ ] **Step 5: Verify D-pad behavior and screenshots.**

Run: `./gradlew :app:connectedLanDebugAndroidTest --tests '*HomeScreenTest'`

Manually capture 720p, 1080p and 4K emulator screenshots. Verify no title, CTA or profile avatar enters overscan margins.

- [ ] **Step 6: Commit.**

```bash
git add app/src/main/java/com/tecnocable/go/presentation/screens/home app/src/androidTest/java/com/tecnocable/go/HomeScreenTest.kt
git commit -m "feat(tv): redesign navigation and hero for living room"
```

### Task 4: Rails verticales con expansión horizontal estable

**Files:**
- Create: `app/src/main/java/com/tecnocable/go/presentation/screens/home/components/ImmersivePosterRail.kt`
- Create: `app/src/main/java/com/tecnocable/go/presentation/screens/home/components/FocusedMediaPreview.kt`
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/home/components/CenteredHorizontalPager.kt`
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/home/components/ChannelRail.kt`
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/home/components/ContinueWatchingRail.kt`
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/home/HomeScreen.kt`
- Test: `app/src/androidTest/java/com/tecnocable/go/TvCatalogFocusTest.kt`

**Interfaces:**

```kotlin
@Immutable
data class RailFocusState(
    val railId: String,
    val itemId: String,
    val index: Int,
)

@Composable
fun ImmersivePosterRail(
    section: HomeContentSection,
    focusState: RailFocusState?,
    onFocus: (RailFocusState) -> Unit,
    onOpenDetails: (HomeContentItem) -> Unit,
    modifier: Modifier = Modifier,
)
```

- [ ] **Step 1: Write failing focus and geometry tests.**

```kotlin
@Test fun movieRail_hasPortraitRestingCardsAndOneFocusedLandscapeLayer() {
    composeRule.setContent { MovieRailFixture(focusedIndex = 1) }
    composeRule.onNodeWithTag("poster-card-movie-1").assertExists()
    composeRule.onNodeWithTag("focused-preview-movie-1").assertExists()
    composeRule.onAllNodesWithTag("focused-preview").assertCountEquals(1)
}

@Test fun movingFocus_doesNotStartMoreThanOnePreview() {
    val tracker = PreviewTracker()
    composeRule.setContent { MovieRailFixture(previewTracker = tracker) }
    sendDpadRight(times = 4)
    composeRule.runOnIdle { assertTrue(tracker.maximumConcurrentPreviews <= 1) }
}
```

- [ ] **Step 2: Run and confirm failure.**

Run: `./gradlew :app:connectedLanDebugAndroidTest --tests '*TvCatalogFocusTest'`

Expected: `ImmersivePosterRail` and tags absent.

- [ ] **Step 3: Implement rail slots with fixed layout geometry.**

Each movie/series item occupies a fixed `posterWidth` slot plus preview breathing room. Use portrait `PosterArtwork` at rest. The focused preview is a sibling overlay with `zIndex(2f)`, `graphicsLayer` scale and `clip = false`; it opens toward the interior of the row based on index. Do not use `animateContentSize`, `AnimatedVisibility` that changes parent measurement, width animation, or nested `CardDefaults.scale`.

- [ ] **Step 4: Remove duplicate scaling.**

Delete scale/elevation animation ownership from either `CenteredCarouselItem` or `ChannelPosterCard`; the new rail is the only owner. Confirm focused scale is exactly `TvCatalogTokens.FocusedScale`.

- [ ] **Step 5: Keep semantic rail variants.**

Movies and series use `ImmersivePosterRail`. Continue watching, channels and episode rails retain landscape layouts with their existing progress/context. Long click favorite behavior stays available but preview overlay never becomes an extra focus target.

- [ ] **Step 6: Run instrumentation tests, memory check and build.**

Run: `./gradlew :app:connectedLanDebugAndroidTest --tests '*TvCatalogFocusTest' :app:assembleLanDebug`

On emulator, hold right for 30 cards. Verify no stale video continues, no row clipping occurs and focus returns to the exact card after opening and returning from detail.

- [ ] **Step 7: Commit.**

```bash
git add app/src/main/java/com/tecnocable/go/presentation/screens/home app/src/androidTest/java/com/tecnocable/go/TvCatalogFocusTest.kt
git commit -m "feat(tv): add poster-to-landscape focused catalog rails"
```

### Task 5: Detalle, serie, temporada y episodios

**Files:**
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/home/ContentDetailScreen.kt`
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/series/SeriesScreen.kt`
- Modify: `app/src/main/java/com/tecnocable/go/presentation/navigation/TecnocableNavHost.kt`
- Test: `app/src/androidTest/java/com/tecnocable/go/SeriesScreenTest.kt`

- [ ] **Step 1: Write failing screen tests.**

```kotlin
@Test fun detail_hasNoVisibleBackActionAndPlayReceivesInitialFocus() {
    composeRule.setContent { DetailFixture() }
    composeRule.onNodeWithText("Volver").assertDoesNotExist()
    composeRule.onNodeWithTag("detail-play").assertIsFocused()
}

@Test fun selectingSeason_restoresFocusToItsFirstEpisode() {
    composeRule.setContent { SeriesFixture() }
    composeRule.onNodeWithTag("season-2").performClick()
    composeRule.onNodeWithTag("episode-season-2-0").assertIsFocused()
}
```

- [ ] **Step 2: Run and confirm failure.**

Run: `./gradlew :app:connectedLanDebugAndroidTest --tests '*SeriesScreenTest'`

Expected: current Back action exists and tags/focus contract do not exist.

- [ ] **Step 3: Implement movie/channel detail.**

Render full-bleed backdrop, one left content column, metadata, content advisory text and actions in priority order. Remove visible Back action while preserving `BackHandler`. Detail selection must preserve the home focus key in navigation saved state.

- [ ] **Step 4: Implement series header and episode rows.**

Use the series backdrop before an episode is focused. Season selector has compact labels and selected underline. Episode cards include thumbnail, `Episodio N`, title, duration, summary and progress. The exact selected season id controls episode list, preview and focus requester; do not use episode number alone.

- [ ] **Step 5: Run tests and perform D-pad pass.**

Run: `./gradlew :app:connectedLanDebugAndroidTest --tests '*SeriesScreenTest'`

Verify: Home to Series, T1 episode, T2 episode, Player, Back, then only the last viewed episode is represented in Continue Watching.

- [ ] **Step 6: Commit.**

```bash
git add app/src/main/java/com/tecnocable/go/presentation/screens/home/ContentDetailScreen.kt app/src/main/java/com/tecnocable/go/presentation/screens/series app/src/main/java/com/tecnocable/go/presentation/navigation/TecnocableNavHost.kt app/src/androidTest/java/com/tecnocable/go/SeriesScreenTest.kt
git commit -m "feat(tv): redesign details and season episode browsing"
```

### Task 6: Onboarding, perfiles, cuenta y resiliencia visual

**Files:**
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/splash/SplashScreen.kt`
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/login/LoginScreen.kt`
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/profiles/ProfilesScreen.kt`
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/account/AccountScreen.kt`
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/home/HomeScreen.kt`
- Test: `app/src/androidTest/java/com/tecnocable/go/TvRecoveryStatesTest.kt`

- [ ] **Step 1: Write failing recovery-state test.**

```kotlin
@Test fun catalogError_hasOneFocusedRetryAndNoOversizedDangerParagraph() {
    composeRule.setContent { HomeScreen(uiState = HomeUiState.Error, onRetry = {}) }
    composeRule.onNodeWithTag("home-retry").assertIsFocused()
    composeRule.onNodeWithTag("home-error-icon").assertExists()
}
```

- [ ] **Step 2: Run and confirm failure.**

Run: `./gradlew :app:connectedLanDebugAndroidTest --tests '*TvRecoveryStatesTest'`

Expected: tags and standardized recovery layout absent.

- [ ] **Step 3: Implement consistent recovery components.**

Create a local reusable layout inside the screen package or a `TvStatePanel` atom. It accepts icon, title, supporting copy and one primary action. Use it for loading, empty, offline and retry states with skeletons for catalog loading.

- [ ] **Step 4: Rework onboarding screens with viewport metrics.**

Profiles become art-first square avatars. QR login becomes a two-column composition only when metrics permit it. Account becomes grouped, focusable setting rows with destructive logout isolated at the end.

- [ ] **Step 5: Verify at all target layouts.**

Run: `./gradlew :app:connectedLanDebugAndroidTest --tests '*TvRecoveryStatesTest' :app:assembleLanDebug`

Capture loading, no-profile, QR expired, account and disconnected catalog in each viewport class.

- [ ] **Step 6: Commit.**

```bash
git add app/src/main/java/com/tecnocable/go/presentation/screens/splash app/src/main/java/com/tecnocable/go/presentation/screens/login app/src/main/java/com/tecnocable/go/presentation/screens/profiles app/src/main/java/com/tecnocable/go/presentation/screens/account app/src/main/java/com/tecnocable/go/presentation/screens/home app/src/androidTest/java/com/tecnocable/go/TvRecoveryStatesTest.kt
git commit -m "feat(tv): unify onboarding account and recovery states"
```

### Task 7: Alineación visual del reproductor sin regresiones de playback

**Files:**
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/player/PlayerScreen.kt`
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/player/components/PlayerControlsOverlay.kt`
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/player/components/PlayerOptionsSheet.kt`
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/player/components/PlayerExitDetails.kt`
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/player/components/EpisodeExitRail.kt`
- Test: `app/src/test/java/com/tecnocable/go/presentation/screens/player/PlayerControlStateTest.kt`

- [ ] **Step 1: Add failing token and content-kind tests.**

```kotlin
@Test fun movieExit_doesNotExposeSeasonAction() {
    val state = PlayerExitDetailsState.forMovie(movieMetadata())
    assertFalse(state.showSeasonAction)
}

@Test fun episodeExit_exposesArtworkForCurrentEpisode() {
    val state = PlayerExitDetailsState.forEpisode(episodeMetadata())
    assertEquals("episode.jpg", state.currentEpisodeArtworkUrl)
}
```

- [ ] **Step 2: Run and confirm failure if required state is absent.**

Run: `./gradlew :app:testLanDebugUnitTest --tests '*PlayerControlStateTest'`

- [ ] **Step 3: Apply only shared tokens.**

Replace rest borders, radios, focused surface and focus border by `TvCatalogTokens`. Do not alter playback source selection, markers, Media3 initialization, seek logic, audio/subtitle logic, speed selection or timeout policy.

- [ ] **Step 4: Verify player paths.**

Run: `./gradlew :app:testLanDebugUnitTest :app:connectedLanDebugAndroidTest`

Manual pass: movie, series episode and channel. Check D-pad up, down, options, audio/subtitles, speed, scrub preview, Back exit, next episode and post-credit behavior.

- [ ] **Step 5: Commit.**

```bash
git add app/src/main/java/com/tecnocable/go/presentation/screens/player app/src/test/java/com/tecnocable/go/presentation/screens/player
git commit -m "style(tv): align player chrome with catalog design system"
```

### Task 8: Performance, focus graph and visual acceptance

**Files:**
- Modify: files from Tasks 3 through 7 only where tests expose an issue.
- Create: `docs/verification/tv-cinematic-acceptance.md`
- Test: all existing `app/src/test` and `app/src/androidTest` suites.

- [ ] **Step 1: Add a failing regression test for focus restoration.**

```kotlin
@Test fun returnFromDetail_restoresThePreviouslyFocusedPoster() {
    composeRule.setContent { HomeDetailNavigationFixture() }
    composeRule.onNodeWithTag("poster-card-movie-4").performClick()
    pressBack()
    composeRule.onNodeWithTag("poster-card-movie-4").assertIsFocused()
}
```

- [ ] **Step 2: Run it and confirm failure before the restoration fix.**

Run: `./gradlew :app:connectedLanDebugAndroidTest --tests '*TvCatalogFocusTest.returnFromDetail*'`

- [ ] **Step 3: Implement focus restoration with keys.**

Persist `RailFocusState` by stable ids, use `LazyRow` keys and `focusRestorer()`. Never restore by stale index alone.

- [ ] **Step 4: Run performance pass.**

On a physical TV and emulator, navigate 100 D-pad moves through posters. Confirm one active preview maximum, no layout jump, no double scale, no clipped overlay and no focus trap on an empty rail.

- [ ] **Step 5: Run the full verification matrix.**

Run:

```bash
./gradlew :app:testLanDebugUnitTest :app:connectedLanDebugAndroidTest :app:assembleLanDebug
```

Expected: `BUILD SUCCESSFUL`.

Check 720p, 1080p and 4K screenshots against `docs/verification/tv-cinematic-acceptance.md`. Test reduced-motion setting and TalkBack focus descriptions.

- [ ] **Step 6: Commit.**

```bash
git add app/src/main/java app/src/test app/src/androidTest docs/verification/tv-cinematic-acceptance.md
git commit -m "test(tv): verify cinematic focus and responsive catalog"
```

---

## Prompt listo para Astra

```text
Actúa como un diseñador e ingeniero senior de Android TV. Rediseña el cliente Tecnocable Go para que tenga la calidad, jerarquía y comportamiento de navegación de una plataforma de streaming de sala inspirada en Netflix TV, pero NO copies marca, logotipo, textos, arte, color rojo ni recursos de Netflix. Tecnocable conserva su identidad azul/cian nocturna.

Contexto técnico obligatorio:
- Proyecto Kotlin Jetpack Compose TV con androidx.tv.material3, Coil 3 y Media3.
- D-pad es la interacción principal. No uses controles táctiles como patrón principal.
- Conserva backend, rutas, modelos de reproducción, lógica del reproductor, detección de intro/créditos y audio/subtítulos.
- No mezcles Material móvil con TV Material.
- No añadas Leanback ni dependencias visuales nuevas sin justificación.

Objetivo visual:
1. Inicio cinematográfico con navbar transparente sobre hero full-bleed y que se vuelva opaca al salir del hero.
2. Navegación: Inicio, Películas, Series, En vivo, Mi lista y perfil. Activo con subrayado cian, foco con superficie oscura discreta. No uses píldoras permanentes.
3. Películas y series: en reposo deben ser pósters verticales 2:3. Al recibir foco, el póster se mantiene como ancla y se muestra sobre él una tarjeta horizontal 16:9 con backdrop, título, metadata, CTA y preview opcional. La fila no puede cambiar su ancho, saltar ni re-medida al mover D-pad. La tarjeta expandida abre hacia el interior del rail y nunca crea otro elemento enfocable.
4. Continuar viendo, canales y episodios permanecen horizontales 16:9. Deben mostrar progreso, temporada/episodio o programa actual según el tipo de contenido.
5. Detalle de película/serie con backdrop full-bleed, columna izquierda, Play/Continuar, Mi lista y metadata. No dibujes botón Volver porque Android TV ya tiene Back físico.
6. Series: header de serie, selector compacto de temporada y filas de episodio con thumbnail, número, título, duración, resumen y progreso. El foco y continuar viendo se identifican por serie + temporada + episodio, nunca solo por E1.
7. Perfiles: avatares cuadrados sin tarjetas altas. Login QR: dos columnas en TV estándar/ancha, una columna en TV compacta. Cuenta: filas de ajustes enfocables. Loading con skeleton, empty/error con icono pequeño, título corto y un CTA. No uses texto rojo gigante.
8. Mantén el reproductor actual funcionalmente intacto. Solo unifica radio, colores de panel, borde de foco y superficies con el catálogo. No modifiques Media3, seek, tracks, marcadores, intro, créditos ni siguiente episodio.

Sistema visual:
- Fondo #03070F, superficie #0A1320, superficie enfocada #10243B, azul primario #0284C7, foco cian #67E8F9, texto #F8FAFC y secundario #CBD5E1.
- Card y botones con radio 6dp. Sin bordes azules en reposo.
- Foco: escala máxima 1.045, borde cian 3dp, sombra suave. Un solo componente es dueño de la escala. No dupliques escalas.
- Texto mínimo: body 18sp, rail title 20sp, títulos 28sp o más.
- Usa safe gutters: mínimo 32dp en TV compacta, 48dp estándar, 64dp ancha. Diseña con BoxWithConstraints y métricas de área disponible, no con resolución fija.

Rendimiento y movimiento:
- Flechas D-pad actualizan foco instantáneamente. Si animas, máximo 90ms y solo transform/alpha. No animes ancho, alto, padding, margins ni animateContentSize durante foco.
- Preview: esperar 450ms de foco estable; preparar Media3 solo tras 700ms y si hay un único slot libre. Cancelar y liberar al cambiar foco. Máximo un preview activo.
- Backdrop hace crossfade breve solo cuando el foco se estabiliza. Nada debe parpadear o laggear al recorrer una fila rápido.
- Compatible con animator duration scale en cero y con TalkBack.

Implementa por fases: tokens/viewport, arte semántico con posterUrl y backdropUrl, navbar y hero, rails de póster con overlay, detalle/series, onboarding/errores, alineación visual de player y pruebas. Antes de código escribe tests que fallen para: métricas de viewport, prioridad de arte, una sola capa enfocada, máximo un preview activo, foco restaurado al volver, temporadas correctas y ausencia de botón Volver en detalle. Ejecuta pruebas unitarias, UI D-pad, screenshots 720p/1080p/4K y prueba física de TV antes de concluir.
```

## Self-review

- Cobertura: inicio, navegación, hero, catálogo, detalle, series, episodios, perfiles, login, cuenta, estados de recuperación y reproductor están cubiertos por una tarea.
- Rendimiento: la especificación prohíbe reflow de `LazyRow`, doble escala y más de un preview; Task 4 y Task 8 los verifican.
- Responsive: `TvViewportMetrics`, screenshots y verificación en tres clases cubren tamaños de TV sin usar medidas de píxel fijas.
- Identidad: se especifica lenguaje inspirado, no una copia de Netflix; paleta, marca y textos son de Tecnocable.
- Seguridad funcional: las tareas del player restringen el cambio a tokens visuales, preservando la lógica crítica actual.

## Execution Handoff

Plan complete and saved to `docs/superpowers/plans/2026-09-13-rediseño-tv-cinematografico-tecnocable.md`.

1. Subagent-Driven (recommended): dispatch a fresh subagent per task, with review gates.
2. Inline Execution: execute the tasks in this session in small batches, with visual checkpoints after each surface.
