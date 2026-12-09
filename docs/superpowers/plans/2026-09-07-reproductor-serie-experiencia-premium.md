# Reproductor de series, experiencia premium, Plan de implementación

> **Para agentes de implementación:** REQUIRED SUB-SKILL: usar `subagent-driven-development` para ejecutar este plan por tareas independientes y revisar cada entrega. Cada paso usa casillas de seguimiento.

**Goal:** Convertir el Player actual de Tecnocable GO en una experiencia TV-first con metadata temporal durante la reproducción y una ficha contextual completa al regresar de un episodio.

**Architecture:** Se conserva Media3/ExoPlayer, el ciclo de autorización, el guardado de progreso, el scrub, el salto de intro/créditos y el panel de audio/subtítulos. Se enriquece la proyección `PlayerContent`, se separa la capa visual de metadata de la capa de controles y se agrega un estado de salida que permite consultar la información de la serie sin convertir el Player en una pantalla móvil recargada.

**Tech Stack:** Kotlin, Jetpack Compose, Compose for TV, Navigation Compose, MVVM, StateFlow, Hilt, Coroutines, Media3/ExoPlayer, Retrofit, kotlinx.serialization, Coil y pruebas Compose/JUnit.

## Decisión visual definitiva: reproductor TV unificado

La referencia visual adjunta fue revisada y queda aprobada como dirección estética: video a pantalla completa, controles horizontales compactos sobre un degradado inferior, flecha de regreso arriba a la izquierda, título contextual pequeño centrado arriba, Cast arriba a la derecha, controles de transporte en el centro y acciones secundarias alineadas en la zona inferior. La implementación conservará esta jerarquía y densidad visual en español, usando los colores y la identidad de Tecnocable GO.

El reproductor no será una pantalla exclusiva de series. Será un componente inteligente que cambia sus controles, metadata y ficha de salida según `ContentKind`:

| Tipo | Barra inferior | Ficha al salir | Acciones que nunca deben aparecer |
|---|---|---|---|
| Película | Velocidad, Audio y subtítulos, Más opciones | Título, año, géneros, duración, calidad, rango dinámico, clasificación, avisos, sinopsis, continuar/reproducir y similares | Ver temporada, episodios, siguiente episodio |
| Episodio de serie | Velocidad, Episodios, Audio y subtítulos, Siguiente episodio si existe | Serie, título del episodio, año, géneros, calidad, rango dinámico, clasificación, avisos, sinopsis, continuar, temporada, episodios y similares | Ver temporada si la serie no tiene temporadas válidas, siguiente episodio si no existe |
| Canal en vivo | Audio y subtítulos, calidad si el backend la entrega, estado EN VIVO | Canal, programa actual, horario y acciones de retorno | Barra de progreso VOD, velocidad, episodios, siguiente episodio, temporada |

### Composición exacta del reproductor

1. **Video**: ocupa todo el viewport con `PlayerSurface` y `ContentScale.Crop` solo cuando la relación de aspecto lo permita. El video no debe reducirse para crear una tarjeta central.
2. **Barra superior**: margen seguro de 56 dp horizontal y 40 dp vertical. La flecha usa 28 dp, el título contextual usa 16 sp con peso medio y una sola línea, y Cast usa 28 dp solo si el dispositivo o la sesión lo soportan. La barra no muestra clasificación, violencia ni lenguaje inapropiado.
3. **Metadata inicial**: al iniciar una película o episodio se muestra como bloque pequeño en la esquina superior izquierda, con ancho máximo de 520 dp, alto máximo de 84 dp, padding 16 dp horizontal y 12 dp vertical, título de 16 sp y metadata de 14 sp. Se desvanece en 4 segundos. Para un canal solo muestra nombre y estado EN VIVO. No reaparece al presionar Up.
4. **Controles de transporte**: aparecen al presionar Up y se centran en el viewport, no en la esquina. Play/Pausa mide 76 dp y los botones laterales 64 dp, con iconos de 36 dp y 28 dp respectivamente. La separación horizontal es 16 dp. El orden lógico de foco es Play/Pausa, retroceder 10, avanzar 10, reiniciar y Audio y subtítulos.
5. **Progreso VOD**: solo aparece para películas y episodios con duración válida. Está a 48 dp del borde inferior, mide 5 dp de alto, ocupa como máximo 1080 dp y usa celeste para el tramo reproducido. Los tiempos se muestran a ambos extremos en 14 sp. En canales se reemplaza por el estado EN VIVO y nunca por `0:00 / 0:00`.
6. **Acciones inferiores**: se colocan en una fila centrada de ancho máximo 1080 dp. Cada acción combina icono de 24 a 28 dp y etiqueta de 14 a 16 sp. `Episodios` solo existe para episodios de serie. `Siguiente episodio` solo existe cuando el backend entrega un episodio válido. Las acciones se ocultan junto con el resto del control después de 5 segundos reproduciendo.
7. **Degradado**: transparente en el 0% al 30% superior, negro con alpha 0.18 en 35%, alpha 0.48 en 60%, alpha 0.78 en 82% y alpha 0.94 en el borde inferior. Debe permitir leer la barra sin oscurecer innecesariamente la escena.

### Iconografía obligatoria

| Acción | Icono | Etiqueta accesible en español |
|---|---|---|
| Regresar | `ArrowBack` | Volver |
| Cast | `Cast` | Transmitir |
| Reproducir | `PlayArrow` | Reproducir |
| Pausar | `Pause` | Pausar |
| Retroceder | `Replay10` | Retroceder 10 segundos |
| Avanzar | `Forward10` | Avanzar 10 segundos |
| Reiniciar | `RestartAlt` | Desde el inicio |
| Velocidad | `Speed` | Velocidad de reproducción |
| Episodios | `QueuePlayNext` o `VideoLibrary` | Episodios |
| Audio y subtítulos | `Subtitles` | Audio y subtítulos |
| Siguiente | `SkipNext` | Siguiente episodio |
| Más opciones | `MoreHoriz` | Más opciones |
| Carga | Arco circular dibujado | Cargando reproducción |

Los iconos no reemplazan el foco visible ni el texto accesible. Cada botón debe tener `contentDescription`, área mínima de 64 dp en TV y estado visual de reposo, foco, pulsación, deshabilitado y carga. El foco usa fondo `Cyan400`, contenido `Night950` y escala TV máxima de 1.04. No se utilizarán emojis, caracteres Unicode como iconos ni textos de reemplazo del tipo `>>`.

### Estados y comportamiento del control remoto

| Evento | Película / episodio / canal |
|---|---|
| Player listo | Video limpio, sin panel grande; solo metadata temporal cuando corresponde |
| Up con controles ocultos | Muestra exclusivamente los controles del reproductor y enfoca Play/Pausa |
| OK o Center | Pausa o reanuda; en un botón enfocado ejecuta ese botón |
| Left/Right durante VOD | Entra en scrub y mueve 10 segundos por paso, acelerando al mantener |
| Back con controles visibles | Oculta los controles y conserva la reproducción |
| Back con controles ocultos en película | Abre ficha de película |
| Back con controles ocultos en episodio | Pausa, guarda progreso y abre ficha de serie |
| Back con controles ocultos en canal | Sale del reproductor y libera la sesión |
| Back desde ficha | Guarda progreso, libera ExoPlayer y vuelve al destino anterior |
| Down | No debe abrir metadata ni robar el foco de los controles visibles |

En la ficha de episodio, `Continuar episodio` usa la posición guardada solo cuando está entre 30 segundos y el 90% de la duración. En película la misma regla se aplica al botón principal. Si no existe progreso válido se muestra `Reproducir`. Si la carga contextual falla, se conserva la reproducción y se muestra una ficha mínima con la información ya disponible.

### Carga y animación

- **Autorizando**: fondo `Night950`, spinner centrado de 44 dp, trazo de 4 dp, celeste, rotación continua de 360 grados cada 1000 ms y texto de 14 a 16 sp debajo.
- **Preparando video**: artwork de fondo con alpha aproximado de 0.46, degradado oscuro y spinner de 44 dp centrado.
- **Buffering breve**: spinner de 32 dp sobre el video, sin bloquear la navegación del control remoto. El texto solo aparece si el buffering supera 700 ms.
- **Mostrar u ocultar controles**: fade y desplazamiento vertical de 160 a 180 ms. La animación no debe desplazar el contenido del video ni cambiar el tamaño de la barra.
- **Metadata temporal**: entrada con fade y desplazamiento máximo de 8 dp, salida en 160 ms. Un cambio de episodio reinicia su temporizador.
- **Accesibilidad**: cuando el sistema solicita reducción de movimiento, mantener el cambio de visibilidad y quitar desplazamientos y escalas decorativas.

### Medidas de layout para 1920x1080

- Margen seguro superior e inferior: 40 dp.
- Margen seguro lateral: 56 dp.
- Contenedor de controles: `widthIn(max = 1080.dp).fillMaxWidth(0.88f)` y alineación `BottomCenter`.
- Fila de transporte: `wrapContentWidth`, `Arrangement.spacedBy(16.dp)` y `Alignment.CenterVertically`.
- Separación entre título, metadata, progreso y botones: 16 dp.
- Separación entre icono y etiqueta: 8 dp.
- Barra de progreso: 5 dp, sin bordes redondeados exagerados.
- Panel lateral de audio/subtítulos: ancho entre 420 y 520 dp, padding 24 dp, alineado a la derecha y centrado verticalmente.
- Ficha de salida: `LazyColumn`, ancho máximo 760 dp, padding 56 dp lateral, 44 dp superior y 64 dp inferior. No usar un diálogo flotante ni una tarjeta anidada que parezca una pantalla móvil.
- Rail de similares: poster de 176 dp, separación 16 dp, máximo seis tarjetas, foco máximo 1.04.

### Criterios de aceptación de la revisión visual

- La captura debe parecer un reproductor TV de pantalla completa, no un panel de catálogo superpuesto.
- El título superior debe ser pequeño y centrado; nunca debe ocupar un bloque grande en la esquina izquierda.
- Up debe mostrar únicamente el reproductor: controles, progreso y acciones según el tipo de contenido.
- Una película no puede renderizar ningún control ni texto de temporada.
- Un canal no puede renderizar progreso VOD, velocidad ni episodios.
- Un episodio sin siguiente episodio no debe dejar un botón vacío ni un espacio reservado visible.
- Los iconos deben ser consistentes, reconocibles desde lejos y tener etiqueta accesible.
- Todos los grupos visuales deben quedar centrados según el viewport y respetar los márgenes indicados.
- El spinner debe rotar realmente y no ser un arco estático.
- La clasificación y los avisos aparecen solo cuando existen datos, nunca como valores inventados.

## Enmienda obligatoria: corrección punto a punto contra la referencia

Esta sección tiene prioridad sobre cualquier diagrama o regla anterior del documento que contradiga sus valores. La imagen adjunta es la referencia de composición del reproductor TV. Se replica su estructura, proporciones, jerarquía, iconografía y comportamiento, usando textos en español y la identidad cromática de Tecnocable GO. No se reutiliza una ficha de serie dentro de una película o un canal.

### 1. Diagnóstico exacto del reproductor actual

| Punto actual | Problema visible o funcional | Corrección obligatoria |
|---|---|---|
| Metadata grande en la esquina superior izquierda | Compite con la escena, parece una ficha de catálogo y ocupa demasiado espacio | Reducirla a un bloque de máximo 520 dp de ancho, textos de 14 y 16 sp, tres líneas como máximo y duración de 4 segundos |
| Metadata visible al presionar `Up` | `Up` debe abrir el reproductor, no volver a mostrar clasificación o avisos | Al entrar a `CONTROLS`, ocultar inmediatamente el bloque de entrada y mostrar solo el chrome del reproductor |
| Controles organizados como una fila inferior genérica | No coincide con la referencia, donde el transporte está distribuido alrededor del centro | Separar transporte central y acciones inferiores en dos capas independientes |
| Play/Pausa y saltos con botones grandes llenos | El reproductor se ve pesado y tapa el video | Usar botones transparentes, iconos blancos, anillo fino solo en los saltos y foco celeste sutil |
| Fila de controles alineada al inicio o a todo el ancho | El contenido no queda centrado en TV | Usar `Box` con transporte posicionado respecto al viewport y una fila inferior `wrapContentWidth` centrada |
| Texto de controles hardcodeado | Impide consistencia y localización | Todo copy visible y accesible sale de `strings.xml` |
| `Ver temporada` aplicado al flujo general | No corresponde a película ni canal | Renderizar acciones por `PlayerContentKind` |
| Barra de progreso en contenido live | Un canal no es VOD | En canal mostrar `EN VIVO`; mostrar progreso solo si existe DVR confirmado por el backend |
| Arco de carga estático | No comunica actividad | Usar rotación continua real de 360 grados mientras el estado sea de carga |
| Back cierra o mezcla estados | Se pierde el flujo de salida contextual | Aplicar la máquina de estados por tipo de contenido definida abajo |

### 2. Modelo de contenido que decide la interfaz

Crear un discriminador de UI derivado del dominio, sin duplicar el contenido ni la URL de playback:

```kotlin
enum class PlayerContentKind { MOVIE, SERIES_EPISODE, LIVE_CHANNEL }

data class PlayerChromeCapabilities(
    val showProgress: Boolean,
    val showSpeed: Boolean,
    val showEpisodes: Boolean,
    val showNextEpisode: Boolean,
    val showLiveStatus: Boolean,
    val showExitDetails: Boolean,
)

fun PlayerContent.chromeCapabilities(): PlayerChromeCapabilities = when {
    isLive -> PlayerChromeCapabilities(
        showProgress = false,
        showSpeed = false,
        showEpisodes = false,
        showNextEpisode = false,
        showLiveStatus = true,
        showExitDetails = false,
    )
    seriesId != null -> PlayerChromeCapabilities(
        showProgress = durationSeconds != null,
        showSpeed = true,
        showEpisodes = true,
        showNextEpisode = nextEpisode != null,
        showLiveStatus = false,
        showExitDetails = true,
    )
    else -> PlayerChromeCapabilities(
        showProgress = durationSeconds != null,
        showSpeed = true,
        showEpisodes = false,
        showNextEpisode = false,
        showLiveStatus = false,
        showExitDetails = true,
    )
}
```

Reglas de datos:

- `isLive == true` siempre gana sobre cualquier metadata VOD accidental.
- Un episodio es de serie solo cuando `seriesId` está presente y no está en blanco.
- Una película nunca recibe `seasonNumber`, `episodeNumber`, `seriesTitle` ni `nextEpisode` desde un fallback inventado.
- Un canal puede mostrar nombre de canal, programa actual, horario, clasificación y audio/subtítulos, pero nunca episodios.
- Un campo vacío elimina el elemento completo, incluyendo su separación. No deja un hueco visual.

### 3. Estructura visual exacta por capas

La composición de `PlayerScreen` debe quedar en este orden de z-index lógico:

```text
PlayerScreen
└── Box(fillMaxSize)
    ├── PlayerSurface(fillMaxSize)
    ├── ArtworkFallback(fillMaxSize, solo mientras prepara)
    ├── EntryMetadataOverlay(temporal, TopStart, solo al entrar)
    ├── PlayerTopChrome(solo CONTROLS y SCRUBBING)
    │   ├── BackButton(Start)
    │   ├── ContextTitle(Center)
    │   └── CastButton(End, si está disponible)
    ├── CenterTransport(solo CONTROLS y SCRUBBING)
    │   ├── Replay10(25% del ancho)
    │   ├── PlayPause(Center)
    │   └── Forward10(75% del ancho)
    ├── SkipAction(solo cuando intro o créditos aplican)
    ├── PlayerBottomChrome(solo CONTROLS y SCRUBBING)
    │   ├── ProgressOrLiveStatus
    │   └── SecondaryActionsRow
    ├── TrackSelectionPanel(solo SETTINGS)
    ├── NextEpisodeCard(solo cuando nextEpisode existe)
    ├── PlayerExitDetails(solo EXIT_DETAILS y VOD)
    └── LoadingOrErrorOverlay
```

La capa de artwork queda detrás de `PlayerSurface` o se usa como fallback, nunca como tarjeta. Las capas de controles no deben cambiar el tamaño ni la posición del video.

### 4. Barra superior de la referencia

La barra superior solo representa el reproductor activo. No es la ficha de contenido.

- Contenedor: `fillMaxWidth`, padding horizontal de 56 dp y superior de 40 dp.
- Flecha: `ArrowBack`, 28 dp, área interactiva de 64 dp, alineada a `TopStart`.
- Título: centrado en el viewport, ancho máximo 520 dp, 16 sp, peso medio, una línea y ellipsis.
- Episodio: `T1:E2 "Blue Cat"` cuando existe temporada, número y título. Usar strings localizadas para el formato.
- Película: solo el título de la película.
- Canal: nombre del canal y, si está disponible, `EN VIVO`.
- Cast: `Cast`, 28 dp, área de 64 dp, renderizado solo con capability real. Si no está disponible, no se reserva ancho.
- Color: `TextPrimary` con alpha 0.96 sobre el video; sin tarjeta, sin fondo sólido y sin clasificación en esta barra.
- Entrada y salida: fade de 160 ms; no bajar la barra desde fuera ni mover el video.

### 5. Metadata temporal de entrada

Este es el único lugar donde aparece la clasificación y los avisos durante el inicio. Nunca debe parecer un panel de detalle.

#### Película

```text
Título de la película
2026 · Comedia · 4K
+16 · Violencia · Lenguaje inapropiado
```

#### Episodio

```text
La serie · T2:E4
El episodio cuatro
+16 · Violencia · Lenguaje inapropiado
```

#### Canal

```text
Canal Uno
EN VIVO · Programa actual
```

Medidas obligatorias:

- Alineación: `TopStart`.
- Offset: 56 dp desde el inicio y 40 dp desde arriba.
- Ancho: `widthIn(max = 520.dp).fillMaxWidth(0.34f)` en 1920x1080.
- Padding: 16 dp horizontal y 12 dp vertical. No usar una card grande.
- Gap: 4 dp entre líneas y 12 dp entre grupos.
- Contexto: 14 sp, `TextSecondary`.
- Título: 16 sp, `TextPrimary`, máximo una línea.
- Metadata: 14 sp, `TextSecondary` para la línea de presentación y `TextPrimary` para clasificación/avisos.
- Máximo: tres líneas, ellipsis por línea cuando sea necesario.
- Duración: 4.000 ms desde `STATE_READY` o desde un cambio real de episodio.
- Si el usuario presiona `Up`, `Center` o cualquier tecla de control antes del timeout, ocultar este bloque y no reiniciar el temporizador.
- Si falta año, género, rating, aviso, resolución o rango dinámico, eliminar solo ese fragmento y recomponer los separadores.

### 6. Transporte central idéntico a la referencia

No implementar el transporte como una fila inferior. Debe estar distribuido alrededor del centro del video.

#### Geometría

- Contenedor: `Box(fillMaxSize)` sin interceptar el foco de los controles inferiores.
- Línea vertical: centro visual entre 45% y 50% de la altura. No usar el centro exacto si el contenido tiene subtítulos incrustados en esa zona.
- `Replay10`: centro horizontal al 25% del ancho, 64 dp de área, icono 32 dp.
- `PlayPause`: centro horizontal al 50% del ancho, 64 dp de área, icono 40 dp.
- `Forward10`: centro horizontal al 75% del ancho, 64 dp de área, icono 32 dp.
- En ventanas menores, usar `horizontalPadding = 12%` y evitar que los tres controles se toquen.
- No mostrar texto debajo de estos tres iconos. El número 10 debe estar dentro del propio icono o del anillo.

#### Apariencia

- Reposo: iconos `TextPrimary` alpha 0.94, fondo transparente.
- Foco: escala 1.04, icono `Cyan300`, anillo o borde de 2 dp `Cyan400` y sin rectángulo opaco.
- Pulsado: escala 0.98 durante 100 ms y alpha 0.80.
- Deshabilitado: alpha 0.38, sin anillo y sin acción.
- Pausa cambia a `PlayArrow`; reproducción cambia a `Pause` sin cambiar la posición del botón.
- Accesibilidad: `Reproducir`, `Pausar`, `Retroceder 10 segundos`, `Avanzar 10 segundos`.

### 7. Barra inferior de progreso y acciones

La barra inferior es la zona que más se parece a la captura de referencia.

#### Progreso

- Contenedor: `fillMaxWidth(0.84f).widthIn(max = 1_080.dp)` y alineación `BottomCenter`.
- Separación desde el borde inferior: 112 dp si existe fila de acciones; 64 dp si no existe.
- Altura: 5 dp en reposo, 7 dp durante scrub.
- Track: `TextPrimary.copy(alpha = 0.28f)`.
- Progreso: `Cyan500`; thumb: círculo de 14 dp `Cyan400` durante scrub y 10 dp en reposo.
- Tiempo actual a la izquierda y duración a la derecha, 14 sp, `TextPrimary`.
- No mostrar la barra si `duration <= 0`, `isLive == true` o el backend no declara una ventana DVR.
- Durante scrub mostrar la miniatura de preview ya existente sin bloquear los controles.

#### Fila secundaria

- Contenedor: `wrapContentWidth`, `Alignment.Center`, `Arrangement.spacedBy(28.dp)`.
- Línea base: 48 dp desde el borde inferior.
- Cada acción: área mínima 64 dp de alto, icono 24 dp, gap 8 dp, label 16 sp.
- No usar botones rectangulares rellenos. Reposo transparente y foco con línea o halo celeste discreto.

Variantes exactas:

```text
MOVIE:
[Speed  Velocidad]   [Subtitles  Audio y subtítulos]   [More  Más opciones]

SERIES_EPISODE:
[Speed  Velocidad]   [Episodes  Episodios]   [Subtitles  Audio y subtítulos]
[SkipNext  Siguiente episodio]  solo si nextEpisode existe

LIVE_CHANNEL:
[Subtitles  Audio y subtítulos]   [Quality  Calidad]  solo si backend la entrega
```

No renderizar `Episodes`, `Next episode`, `Speed` ni `More` como espacios vacíos. La fila se reconstruye con los elementos existentes.

### 8. Degradado inferior y legibilidad

Aplicar un solo degradado continuo detrás del chrome inferior:

```kotlin
Brush.verticalGradient(
    0.00f to Color.Transparent,
    0.32f to Color.Transparent,
    0.58f to Color.Black.copy(alpha = 0.16f),
    0.78f to Color.Black.copy(alpha = 0.52f),
    1.00f to Color.Black.copy(alpha = 0.90f),
)
```

- No añadir un segundo rectángulo negro detrás de cada botón.
- No aplicar blur al video.
- No aplicar `Color.Black` puro como fondo de controles.
- Verificar texto `TextPrimary` sobre el frame más claro y usar `TextSecondary` solo para información secundaria.
- La barra superior puede usar un gradiente independiente muy leve si el video no permite contraste, con alpha máximo 0.32.

### 9. Panel de audio y subtítulos

Al enfocar `Audio y subtítulos`, mostrar un panel lateral que preserve el video visible:

- Alineación: `CenterEnd`.
- Ancho: 420 dp en 1280x720, 520 dp máximo en 1920x1080.
- Padding externo: 40 dp; padding interno: 24 dp.
- Fondo: `Night900.copy(alpha = 0.96f)`.
- Radio: 12 dp máximo, sin glassmorphism ni sombra excesiva.
- Título: `Audio y subtítulos`, 20 sp.
- Filas: 64 dp mínimo, icono opcional 24 dp, texto 16 sp, indicador de selección no dependiente solo del color.
- Back: cerrar panel y regresar a `CONTROLS`.
- Down desde el panel: permanecer dentro del panel mientras existan opciones.
- Si no hay pistas, mostrar mensaje localizado y acción de volver, no una lista vacía.

### 10. Skip intro, créditos y siguiente episodio

- `Saltar intro`: botón compacto en la zona inferior derecha del video, fuera de la barra de progreso, con icono `FastForward` y label localizada.
- `Saltar créditos`: misma geometría y estilo; nunca usar texto hardcodeado.
- `NextEpisodeCard`: aparece solo con `nextEpisode` válido y cerca del final o de créditos, sin cubrir la fila principal durante más de 8 segundos.
- El siguiente episodio debe conservar el contexto de serie y liberar el playback anterior antes de navegar.
- En película y canal nunca montar `NextEpisodeCard` aunque exista un campo accidental en la respuesta.

### 11. Máquina de estados corregida

Usar estos estados de UI, con transición explícita por tipo:

```text
CLEAN
  Up -> CONTROLS con foco en Play/Pause
  Back -> sale según tipo

ENTRY_METADATA
  timeout 4 s -> CLEAN
  Up/Center/Left/Right -> CONTROLS o SCRUBBING y oculta metadata

CONTROLS
  OK -> pausa/reanuda
  Left/Right -> SCRUBBING si VOD seekable
  Down -> fila secundaria, no metadata
  Up -> fila de opciones o mantiene foco, nunca ficha
  Back -> CLEAN

SCRUBBING
  Left/Right -> mueve 10 s, acelera al mantener
  Center -> confirma
  Back -> cancela y regresa a CONTROLS

OPTIONS
  Center en Audio -> SETTINGS
  Center en Episodios -> EPISODE_SELECTOR
  Back -> CONTROLS

SETTINGS / EPISODE_SELECTOR
  Back -> OPTIONS o CONTROLS según origen

EXIT_DETAILS
  Center sobre Continuar/Reproducir -> PLAYBACK
  Back -> libera ExoPlayer y ejecuta onBack
```

Reglas de Back por contenido:

- Película: `CONTROLS -> CLEAN`; `CLEAN -> EXIT_DETAILS`; `EXIT_DETAILS -> salida`.
- Episodio: `CONTROLS -> CLEAN`; `CLEAN -> EXIT_DETAILS` de serie; `EXIT_DETAILS -> salida`.
- Canal: `CONTROLS -> CLEAN`; `CLEAN -> salida` directamente, liberando playback.
- `EXIT_DETAILS` nunca se muestra para un canal.
- Pausar al entrar a `EXIT_DETAILS`, guardar posición y liberar solo al salir definitivamente.
- `Continuar` limpia `EXIT_DETAILS`, reanuda el mismo ExoPlayer y restaura foco en Play/Pausa.

### 12. Ficha de salida por tipo

#### Película

Orden vertical en `LazyColumn` de ancho máximo 760 dp:

1. `Volver a reproducir`.
2. Título de película.
3. Año, géneros, duración, calidad y rango dinámico.
4. Clasificación y avisos.
5. Sinopsis de máximo cuatro líneas.
6. `Continuar película` o `Reproducir película`.
7. Títulos similares, solo si el backend devuelve resultados.

No mostrar temporada, episodios ni siguiente episodio.

#### Episodio

Orden vertical:

1. `Volver a reproducir`.
2. Label `SERIE`.
3. Nombre de la serie.
4. Título y contexto del episodio actual.
5. Año, géneros, duración, calidad y rango dinámico.
6. Clasificación y avisos.
7. Sinopsis del episodio o de la serie según disponibilidad.
8. `Continuar episodio` o `Reproducir episodio`.
9. `Ver temporada`, enfocando la temporada actual.
10. Fila de temporadas válidas.
11. Episodios de la temporada, marcando el actual con borde celeste, etiqueta textual y barra de progreso.
12. Títulos similares.

#### Canal

No abrir ficha de salida. Si el canal necesita información contextual, mostrarla únicamente mientras el chrome está visible: canal, programa actual, horario y estado EN VIVO.

### 13. Loading, buffering y errores

- `Authorizing`: pantalla completa `Night950`, spinner centrado de 44 dp, trazo 4 dp, `Cyan400`, rotación 360 grados cada 1000 ms, copy de 14 a 16 sp.
- `Preparing`: artwork del contenido al fondo, overlay oscuro alpha 0.60 y spinner centrado de 44 dp.
- `Buffering < 700 ms`: solo spinner de 32 dp sobre el video, sin texto.
- `Buffering >= 700 ms`: spinner de 32 dp y `Preparando reproducción` en 14 sp.
- El arco debe estar dentro de `graphicsLayer { rotationZ = rotation }` con `rememberInfiniteTransition`; no usar un `drawArc` sin animación.
- `PlaybackError`: mensaje centrado, acción `Reintentar` enfocada y no mostrar metadata vieja detrás.
- Mientras carga, el foco no debe quedar en un botón invisible.
- La reducción de movimiento mantiene el spinner reemplazado por un indicador estático y conserva el copy de estado.

### 14. Iconos y dependencia

Usar `androidx.tv.material3.Icon` y vectores de Material Icons Extended. No mezclar `androidx.compose.material.Icon` móvil con componentes TV.

```text
ArrowBack       Volver
Cast            Transmitir
Replay10        Retroceder 10 segundos
PlayArrow       Reproducir
Pause           Pausar
Forward10       Avanzar 10 segundos
Speed           Velocidad de reproducción
VideoLibrary    Episodios
Subtitles       Audio y subtítulos
SkipNext        Siguiente episodio
MoreHoriz       Más opciones
FastForward     Saltar intro o créditos
```

Cada icono debe conservar el mismo grosor visual, tamaño y color por estado. Las labels son obligatorias en la fila inferior; los controles centrales usan solo icono y `contentDescription`.

### 15. Plan de corrección por archivos

#### Fase A: contrato y pruebas de variantes

Archivos:

- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/player/PlayerControlState.kt`
- Create: `app/src/main/java/com/tecnocable/go/presentation/screens/player/PlayerChromeCapabilities.kt`
- Test: `app/src/test/java/com/tecnocable/go/presentation/screens/player/PlayerChromeCapabilitiesTest.kt`

Pruebas obligatorias antes de implementar:

```kotlin
@Test fun movieHidesSeriesOnlyActions()
@Test fun seriesEpisodeShowsEpisodesAndOnlyValidNextEpisode()
@Test fun liveChannelHidesVodControlsAndExitDetails()
@Test fun missingOptionalMetadataDoesNotReserveLayoutSpace()
```

Comando rojo y verde:

```bash
./gradlew :app:testStagingDebugUnitTest --tests '*PlayerChromeCapabilitiesTest'
```

#### Fase B: chrome visual de la referencia

Archivos:

- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/player/components/PlayerControlsOverlay.kt`
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/player/components/PlayerMetadataOverlay.kt`
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/player/PlayerScreen.kt`
- Modify: `app/src/main/res/values/strings.xml`
- Modify: `gradle/libs.versions.toml`
- Modify: `app/build.gradle.kts`

Trabajo exacto:

1. Separar `PlayerTopChrome`, `EntryMetadataOverlay`, `CenterTransport`, `PlayerProgressBar` y `SecondaryActionsRow`.
2. Eliminar la fila de transporte inferior que estira botones al ancho completo.
3. Posicionar los saltos al 25% y 75% y Play/Pausa al 50% del viewport.
4. Mantener la fila inferior centrada y reconstruirla por capabilities.
5. Remover fondos opacos de botones de transporte y aplicar foco celeste sutil.
6. Mover todos los textos a recursos.
7. Añadir `contentDescription` y tags estables para pruebas.

#### Fase C: interacción D-pad y Back

Archivos:

- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/player/PlayerControlState.kt`
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/player/PlayerScreen.kt`
- Test: `app/src/test/java/com/tecnocable/go/presentation/screens/player/PlayerControlStateTest.kt`
- Test: `app/src/androidTest/java/com/tecnocable/go/PlayerScreenTest.kt`

Casos instrumentados:

```kotlin
@Test fun upShowsOnlyPlayerChromeAndHidesEntryMetadata()
@Test fun backHidesControlsBeforeOpeningMovieDetails()
@Test fun backFromLivePlayerReleasesImmediately()
@Test fun centerOnPrimaryExitActionResumesPlayback()
@Test fun downMovesToSecondaryActionsWithoutShowingMetadata()
```

#### Fase D: ficha contextual inteligente

Archivos:

- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/player/components/PlayerExitDetails.kt`
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/player/PlayerViewModel.kt`
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/player/PlayerControlState.kt`
- Test: `app/src/test/java/com/tecnocable/go/presentation/screens/player/PlayerViewModelTest.kt`

Pruebas obligatorias:

```kotlin
@Test fun movieExitDetailsHasNoSeasonControls()
@Test fun episodeExitDetailsSelectsCurrentSeasonAndMarksCurrentEpisode()
@Test fun liveContentDoesNotBuildExitDetails()
@Test fun resumeActionUsesThirtySecondAndNinetyPercentThreshold()
@Test fun contextFailureKeepsPlaybackAvailableWithMinimalDetails()
```

#### Fase E: carga y motion

Archivos:

- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/player/PlayerScreen.kt`
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/player/components/PlayerMetadataOverlay.kt`
- Test: `app/src/androidTest/java/com/tecnocable/go/PlayerScreenTest.kt`

Verificar que el spinner cambia de ángulo entre dos capturas separadas, que se oculta al estar listo y que el texto de buffering no aparece antes de 700 ms.

#### Fase F: backend y datos opcionales

Archivos:

- Modify: `backend/internal/catalog/adapters/http/series_handler.go`
- Modify: `backend/internal/catalog/adapters/http/movie_handler.go`
- Modify: `backend/internal/playback/adapters/http/handler.go`
- Modify: `app/src/main/java/com/tecnocable/go/data/remote/tv/TvDtos.kt`
- Modify: `app/src/main/java/com/tecnocable/go/data/remote/tv/RemoteMovieRepository.kt`
- Modify: `app/src/main/java/com/tecnocable/go/data/remote/tv/RemoteSeriesRepository.kt`

El backend debe entregar `content_advisories`, `video_presentation`, `series_id`, `series_title`, temporada, episodio y siguiente episodio solo donde corresponda. El cliente no puede inferir 4K, Dolby Vision, género, rating ni recomendaciones por el tipo de pantalla.

#### Fase G: revisión visual final

Generar capturas 1920x1080 para estos estados:

1. Película limpia.
2. Película con `Up` y controles.
3. Episodio con metadata inicial.
4. Episodio con controles y fila de episodios.
5. Episodio en scrub.
6. Canal EN VIVO.
7. Panel de audio/subtítulos.
8. Loading giratorio.
9. Ficha de salida de película.
10. Ficha de salida de episodio.

Cada captura se revisa con esta lista: transporte central distribuido, título superior centrado, Cast condicional, metadata no gigante, barra de 5 dp, fila inferior centrada, iconos consistentes, foco visible, ningún control de tipo equivocado, copy en español y video siempre a pantalla completa.

### 16. Criterio de aprobación final

La implementación solo se considera terminada cuando las diez capturas coinciden con la composición de la referencia y pasan las pruebas funcionales. Una compilación exitosa por sí sola no basta. Deben pasar:

```bash
./gradlew :app:testStagingDebugUnitTest
./gradlew :app:assembleStagingDebug
./gradlew :app:assembleStagingDebugAndroidTest
GOCACHE=/tmp/tcgo-go-cache go test ./...
git diff --check -- app/src/main/java/com/tecnocable/go/presentation/screens/player app/src/androidTest/java/com/tecnocable/go/PlayerScreenTest.kt app/src/test/java/com/tecnocable/go/presentation/screens/player backend/internal/catalog backend/internal/playback
```

Además, debe validarse manualmente con un control remoto en 1920x1080. La aprobación se rechaza si aparece `Ver temporada` en película/canal, si `Up` vuelve a mostrar la metadata de entrada, si la fila se alinea a la izquierda, si el spinner no rota o si un campo ausente deja un espacio vacío.

## Global Constraints

- El alcance de esta entrega es únicamente la experiencia del reproductor y su ficha contextual de salida; no se rediseñan Home, Login, perfiles ni el catálogo general.
- Android TV/Google TV, operación completa con D-pad, OK, Back y teclado del sistema.
- Se reutilizan los tokens existentes de Tecnocable GO: fondo azul noche, celeste para foco/acción, escala de 8 dp y foco con borde, contraste y escala.
- No se copia la interfaz de Netflix; se toma como referencia funcional la metadata temporal, la continuidad de episodios y la ficha enriquecida.
- No se muestran chips vacíos. Si faltan año, géneros, avisos, calidad o rango dinámico, esos elementos desaparecen sin reemplazarse por valores inventados.
- La clasificación de edad y los avisos de contenido son datos informativos. La autorización y el control parental continúan perteneciendo al backend.
- Las URLs de playback no entran en rutas, estados de navegación serializados ni componentes de metadata.
- No se agrega una dependencia de proveedor de metadata. La API de Tecnocable GO es la única fuente de catálogo.
- Un solo ExoPlayer permanece activo; al entrar a la ficha de salida se pausa y al abandonar el Player se libera.
- Se preserva el trabajo no relacionado que ya existe en el árbol de trabajo.

## Resultado visual esperado (base histórica)

> La especificación punto a punto de **Enmienda obligatoria** prevalece sobre este diagrama cuando difiere. En particular, `Up` no vuelve a mostrar la metadata de entrada y las películas y canales no reciben controles de temporadas.

```text
Reproducción limpia
┌──────────────────────────────────────────────────────────────┐
│ SERIE · T2:E4                                  +16           │
│ Violencia · Lenguaje inapropiado                              │  <- aparece 4 s
│                                                              │
│                         VIDEO                                │
│                                                              │
│                                      Saltar intro / créditos │
│                                                              │
│ Título del episodio · 2026 · Comedia       4K · Dolby Vision │
│ ━━━━━━━━━━━━━━━●━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━ │
│ Pausa   -10 s   +10 s   Desde el inicio   Audio y subtítulos │
└──────────────────────────────────────────────────────────────┘

Back después de ocultar controles
┌──────────────────────────────────────────────────────────────┐
│ ← Volver a reproducir                                       │
│                                                              │
│ SERIE                                                        │
│ Título de la serie                                           │
│ 2026 · Comedia · 4K · Dolby Vision                          │
│ +16 · Violencia · Lenguaje inapropiado                       │
│                                                              │
│ Sinopsis de la serie o del episodio                           │
│ [Continuar episodio] [Ver temporada]                         │
│                                                              │
│ Temporada 2                                                 │
│ [E04  Episodio actual, barra de progreso] [E05 ...]          │
│                                                              │
│ Más títulos similares                                        │
│ [poster] [poster] [poster] [poster]                          │
└──────────────────────────────────────────────────────────────┘
```

La metadata temporal vive en la esquina superior izquierda, con margen seguro de 56 dp. Se desvanece después de 4 segundos y reaparece al iniciar reproducción, cambiar de episodio o mostrar controles. Los controles permanecen abajo, con gradiente oscuro y auto-ocultamiento de 5 segundos cuando el video está reproduciéndose.

## Mapa de archivos

| Archivo | Responsabilidad de esta entrega |
|---|---|
| `app/src/main/java/com/tecnocable/go/domain/model/PlayerMetadata.kt` | Formatear de manera determinista la metadata visible, sin chips vacíos. |
| `app/src/main/java/com/tecnocable/go/presentation/screens/player/PlayerViewModel.kt` | Construir la proyección enriquecida del contenido, cargar contexto de serie, progreso y relacionados, y coordinar la salida del Player. |
| `app/src/main/java/com/tecnocable/go/presentation/screens/player/PlayerControlState.kt` | Ampliar el reducer de teclado con el estado de ficha de salida y reglas de Back. |
| `app/src/main/java/com/tecnocable/go/presentation/screens/player/PlayerScreen.kt` | Componer video, metadata temporal, controles, estados de carga/error y ficha de salida. |
| `app/src/main/java/com/tecnocable/go/presentation/screens/player/components/PlayerMetadataOverlay.kt` | Renderizar título, clasificación, avisos, géneros y capacidades de video de forma transitoria. |
| `app/src/main/java/com/tecnocable/go/presentation/screens/player/components/PlayerExitDetails.kt` | Renderizar la ficha contextual de la serie al regresar. |
| `app/src/main/java/com/tecnocable/go/presentation/screens/player/components/SimilarTitlesRail.kt` | Renderizar la fila horizontal de títulos similares, con foco D-pad. |
| `app/src/main/java/com/tecnocable/go/domain/model/Episode.kt` | Conservar `seriesId`, clasificación y metadata de presentación del episodio. |
| `app/src/main/java/com/tecnocable/go/domain/model/Series.kt` | Transportar avisos, rating y capacidades de video de la serie. |
| `app/src/main/java/com/tecnocable/go/domain/model/Movie.kt` | Mantener el mismo contrato para que el Player no tenga ramas inconsistentes cuando se amplíe a películas. |
| `app/src/main/java/com/tecnocable/go/domain/model/PlaybackInfo.kt` | Transportar capacidades detectadas o declaradas por el backend para la sesión. |
| `app/src/main/java/com/tecnocable/go/data/remote/tv/TvDtos.kt` | Decodificar metadata enriquecida y relacionados. |
| `app/src/main/java/com/tecnocable/go/data/remote/tv/TecnocableGoTvApi.kt` | Declarar el endpoint de relacionados y los campos de playback. |
| `app/src/main/java/com/tecnocable/go/data/remote/tv/RemoteSeriesRepository.kt` | Mapear episodios, series, temporadas y relacionados. |
| `app/src/main/java/com/tecnocable/go/domain/repository/SeriesRepository.kt` | Exponer contexto de serie y títulos similares. |
| `app/src/main/java/com/tecnocable/go/presentation/navigation/TecnocableNavHost.kt` | Mantener el retorno contextual y el destino de reproducción del siguiente episodio. |
| `app/src/main/res/values/strings.xml` | Centralizar copy visible, accesible y localizada. |
| `app/src/androidTest/java/com/tecnocable/go/PlayerScreenTest.kt` | Verificar estados visibles y operación D-pad del Player. |
| `app/src/test/java/com/tecnocable/go/presentation/screens/player/PlayerControlStateTest.kt` | Verificar el reducer de interacción sin depender de Media3. |
| `app/src/test/java/com/tecnocable/go/presentation/screens/player/PlayerViewModelTest.kt` | Verificar construcción de metadata, carga de progreso y salida contextual. |
| `app/src/test/java/com/tecnocable/go/data/remote/RemoteSeriesRepositoryTest.kt` | Verificar el mapeo de metadata, avisos, capacidades y relacionados. |
| `backend/migrations/000012_content_presentation_metadata.sql` | Persistir avisos y capacidades de presentación, si aún no existen en el catálogo. |
| `backend/internal/catalog/domain/series.go` | Exponer metadata de contenido y episodios al caso de uso. |
| `backend/internal/catalog/adapters/http/series_handler.go` | Serializar el contrato de series, episodios y relacionados. |
| `backend/internal/catalog/adapters/http/movie_handler.go` | Serializar el mismo contrato para películas. |
| `backend/api/openapi.yaml` | Documentar los campos y endpoint, sin romper clientes existentes. |

---

### Task 1: Definir el contrato de metadata del Player

**Files:**

- Create: `app/src/main/java/com/tecnocable/go/domain/model/ContentAdvisory.kt`
- Create: `app/src/main/java/com/tecnocable/go/domain/model/VideoPresentation.kt`
- Create: `app/src/main/java/com/tecnocable/go/domain/model/PlayerMetadata.kt`
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/player/PlayerViewModel.kt`
- Modify: `app/src/main/java/com/tecnocable/go/domain/model/Episode.kt`
- Modify: `app/src/main/java/com/tecnocable/go/domain/model/Series.kt`
- Modify: `app/src/main/java/com/tecnocable/go/domain/model/Movie.kt`
- Modify: `app/src/main/java/com/tecnocable/go/domain/model/PlaybackInfo.kt`
- Test: `app/src/test/java/com/tecnocable/go/presentation/screens/player/PlayerMetadataTest.kt`

**Interfaces:**

- `ContentAdvisory(label: String, code: String)` representa avisos como `Violencia` o `Lenguaje inapropiado`.
- `VideoPresentation(resolutionLabel: String?, dynamicRangeLabel: String?)` representa `4K` y `Dolby Vision` sin atar la UI a codecs concretos.
- `PlayerMetadata(year: Int?, genres: List<String>, ageRating: String?, advisories: List<ContentAdvisory>, videoPresentation: VideoPresentation?)` expone las dos líneas de metadata que consume la UI.
- `PlayerMetadata.primaryLine(): String` une año, géneros y capacidades con ` · `, omitiendo valores vacíos.
- `PlayerMetadata.advisoryLine(): String` une clasificación y avisos con ` · `, omitiendo la línea completa si no hay ningún valor.
- `PlayerContent` debe añadir `seriesId`, `seriesTitle`, `seasonNumber`, `episodeNumber`, `year`, `genres`, `advisories`, `videoPresentation` y `durationSeconds`, todos opcionales o con listas vacías para contenido incompleto.
- `PlaybackInfo` debe añadir `videoPresentation: VideoPresentation?`, porque la sesión puede conocer una capacidad más precisa que el catálogo.

- [ ] **Step 1: Escribir el test de normalización de metadata.**

```kotlin
@Test
fun playerMetadataOmitsEmptyValuesAndKeepsAdvisoryOrder() {
    val metadata = PlayerMetadata(
        year = 2026,
        genres = listOf("Comedia"),
        ageRating = "+16",
        advisories = listOf(
            ContentAdvisory("Violencia", "violence"),
            ContentAdvisory("Lenguaje inapropiado", "language"),
        ),
        videoPresentation = VideoPresentation("4K", "Dolby Vision"),
    )

    assertEquals("2026 · Comedia · 4K · Dolby Vision", metadata.primaryLine())
    assertEquals("+16 · Violencia · Lenguaje inapropiado", metadata.advisoryLine())
}
```

- [ ] **Step 2: Ejecutar el test para confirmar que el contrato todavía no existe.**

Run: `./gradlew :app:testStagingDebugUnitTest --tests '*PlayerMetadataTest'`

Expected: FAIL porque `PlayerMetadata`, `ContentAdvisory`, `VideoPresentation` y sus funciones aún no existen.

- [ ] **Step 3: Implementar los modelos y la proyección.**

Usar `data class` inmutables, listas vacías como default y no convertir `null` en textos como `N/A`, `Desconocido` o `ATP` salvo que el dominio ya lo exija para clasificación. La implementación de las funciones de formato debe equivaler a:

```kotlin
data class PlayerMetadata(
    val year: Int?,
    val genres: List<String>,
    val ageRating: String?,
    val advisories: List<ContentAdvisory>,
    val videoPresentation: VideoPresentation?,
) {
    fun primaryLine() = buildList {
        year?.toString()?.let(::add)
        addAll(genres.filter(String::isNotBlank))
        videoPresentation?.resolutionLabel?.takeIf(String::isNotBlank)?.let(::add)
        videoPresentation?.dynamicRangeLabel?.takeIf(String::isNotBlank)?.let(::add)
    }.joinToString(" · ")

    fun advisoryLine() = buildList {
        ageRating?.takeIf(String::isNotBlank)?.let(::add)
        addAll(advisories.map(ContentAdvisory::label).filter(String::isNotBlank))
    }.joinToString(" · ")
}
```

- [ ] **Step 4: Ejecutar el test y los contratos de dominio existentes.**

Run: `./gradlew :app:testStagingDebugUnitTest --tests '*PlayerMetadataTest' --tests '*DomainContractTest'`

Expected: PASS.

- [ ] **Step 5: Commit.**

```bash
git add app/src/main/java/com/tecnocable/go/domain/model app/src/main/java/com/tecnocable/go/presentation/screens/player/PlayerViewModel.kt app/src/test/java/com/tecnocable/go/presentation/screens/player/PlayerMetadataTest.kt
git commit -m "feat: define player presentation metadata"
```

### Task 2: Extender el contrato remoto sin romper clientes existentes

**Files:**

- Create: `backend/migrations/000012_content_presentation_metadata.sql`
- Modify: `backend/internal/catalog/domain/movie.go`
- Modify: `backend/internal/catalog/domain/series.go`
- Modify: `backend/internal/catalog/adapters/http/movie_handler.go`
- Modify: `backend/internal/catalog/adapters/http/series_handler.go`
- Modify: `backend/internal/catalog/adapters/postgres/movie_repository.go`
- Modify: `backend/internal/catalog/adapters/postgres/series_repository.go`
- Modify: `backend/internal/playback/domain/playback.go`
- Modify: `backend/internal/playback/application/service.go`
- Modify: `backend/internal/playback/adapters/postgres/repository.go`
- Modify: `backend/internal/playback/adapters/http/handler.go`
- Modify: `backend/api/openapi.yaml`
- Modify: `app/src/main/java/com/tecnocable/go/data/remote/tv/TvDtos.kt`
- Modify: `app/src/main/java/com/tecnocable/go/data/remote/tv/TecnocableGoTvApi.kt`
- Modify: `app/src/main/java/com/tecnocable/go/data/remote/tv/RemoteSeriesRepository.kt`
- Modify: `app/src/main/java/com/tecnocable/go/data/remote/tv/RemoteMovieRepository.kt`
- Test: `backend/internal/catalog/adapters/http/series_handler_test.go`
- Test: `app/src/test/java/com/tecnocable/go/data/remote/RemoteSeriesRepositoryTest.kt`

**Interfaces:**

- Catalog content adds optional `content_advisories: string[]`.
- Catalog content adds optional `video_presentation: { resolution: string | null, dynamic_range: string | null }`.
- `EpisodeDto` must preserve `series_id`, `series_title`, season/episode numbers and receive the same optional metadata when available.
- `PlaybackDto` adds the optional `video_presentation` object so the Player can show capabilities actually entregadas por la sesión.
- Add `GET /v1/series/{series_id}/similar` returning `{ items: SeriesDto[] }`, limited to a small server-defined result, with an empty list accepted as a valid response.

- [ ] **Step 1: Write the backend response test.**

```go
const validProfileID = "00000000-0000-4000-8000-000000000001"

func TestSeriesPayloadIncludesPlayerPresentationMetadata(t *testing.T) {
    handler := NewSeriesHandler(seriesUseCaseStub{
        series: domain.Series{
            ID: "series-1", Title: "Comedia", AgeRating: "+16",
            Genres: []string{"Comedia"},
            ContentAdvisories: []string{"Violencia", "Lenguaje inapropiado"},
            VideoPresentation: domain.VideoPresentation{Resolution: "4K", DynamicRange: "Dolby Vision"},
        },
    })

    response := httptest.NewRecorder()
    request := httptest.NewRequest(http.MethodGet, "/v1/series/series-1", nil)
    request.Header.Set("X-Profile-ID", validProfileID)
    handler.Get(response, request)

    body := response.Body.String()
    if !strings.Contains(body, `"content_advisories":["Violencia","Lenguaje inapropiado"]`) {
        t.Fatal("series response did not include content advisories")
    }
    if !strings.Contains(body, `"dynamic_range":"Dolby Vision"`) {
        t.Fatal("series response did not include dynamic range")
    }
}
```

- [ ] **Step 2: Run the failing backend test.**

Run: `cd backend && go test ./internal/catalog/adapters/http -run TestSeriesPayloadIncludesPlayerPresentationMetadata`

Expected: FAIL because the domain and JSON payload do not yet contain the new fields.

- [ ] **Step 3: Add the migration, domain fields, repository scans and OpenAPI schema.**

Use nullable or empty defaults for existing catalog rows. Keep old clients valid by making every new response field optional from the Android decoder perspective. The migration must add these concrete columns:

```sql
ALTER TABLE movies ADD COLUMN IF NOT EXISTS content_advisories TEXT[] NOT NULL DEFAULT '{}';
ALTER TABLE series ADD COLUMN IF NOT EXISTS content_advisories TEXT[] NOT NULL DEFAULT '{}';
ALTER TABLE episodes ADD COLUMN IF NOT EXISTS content_advisories TEXT[] NOT NULL DEFAULT '{}';
ALTER TABLE playback_sources ADD COLUMN IF NOT EXISTS video_resolution TEXT;
ALTER TABLE playback_sources ADD COLUMN IF NOT EXISTS dynamic_range TEXT;
```

- [ ] **Step 4: Add the Android DTO and repository mapping tests.**

Verify that `null` maps to `emptyList()` or `null`, that the advisory order is preserved, and that `seriesId` is not discarded from `EpisodeDto`.

- [ ] **Step 5: Run backend and Android contract tests.**

Run: `cd backend && go test ./...`

Run: `./gradlew :app:testStagingDebugUnitTest --tests '*RemoteSeriesRepositoryTest' --tests '*RemoteMovieRepositoryTest'`

Expected: PASS.

- [ ] **Step 6: Commit.**

```bash
git add backend/migrations backend/internal/catalog backend/api/openapi.yaml app/src/main/java/com/tecnocable/go/data/remote/tv app/src/test/java/com/tecnocable/go/data/remote
git commit -m "feat: expose player presentation metadata"
```

### Task 3: Implementar la metadata temporal sobre el video

**Files:**

- Create: `app/src/main/java/com/tecnocable/go/presentation/screens/player/components/PlayerMetadataOverlay.kt`
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/player/PlayerScreen.kt`
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/player/PlayerControlState.kt`
- Modify: `app/src/main/res/values/strings.xml`
- Test: `app/src/test/java/com/tecnocable/go/presentation/screens/player/PlayerMetadataOverlayStateTest.kt`
- Test: `app/src/androidTest/java/com/tecnocable/go/PlayerScreenTest.kt`

**Interfaces:**

- `PlayerMetadataOverlay(content: PlayerContent, visible: Boolean, modifier: Modifier = Modifier)` no recibe `Player` y no controla navegación.
- `PlayerMetadataOverlayState(visible: Boolean, generation: Long)` debe permitir reiniciar el temporizador sin duplicar `LaunchedEffect`.
- El overlay es `focusable = false` y no interrumpe el foco de los controles.

- [ ] **Step 1: Testear la máquina de visibilidad.**

```kotlin
@Test
fun metadataOverlayShowsOnPlaybackStartAndHidesAfterTimeout() {
    val initial = PlayerMetadataOverlayState.onPlaybackStarted()
    assertTrue(initial.visible)
    val hidden = initial.afterTimeout()
    assertFalse(hidden.visible)
}
```

- [ ] **Step 2: Ejecutar el test fallido.**

Run: `./gradlew :app:testStagingDebugUnitTest --tests '*PlayerMetadataOverlayStateTest'`

Expected: FAIL porque el estado aún no existe.

- [ ] **Step 3: Implementar el overlay.**

Renderizar en esquina superior izquierda:

1. Serie y episodio: `SERIE · T2:E4` cuando exista contexto.
2. Título del episodio en una sola línea, máximo 56 caracteres visibles.
3. Línea de metadata: año, género y capacidades de video.
4. Línea de clasificación: edad y hasta tres avisos; si existen más, mostrar `+N avisos`.

Usar `AnimatedVisibility` con fade/slide de 160 ms, ocultar después de 4 segundos y respetar la escala de animación del sistema. No mostrar un panel opaco grande ni un logo permanente.

- [ ] **Step 4: Integrar eventos de reproducción y controles.**

Mostrar al iniciar un episodio, al cambiar al siguiente episodio, al reanudar después de pausa y al primer evento que hace visibles los controles. No reiniciar el temporizador por cada tick de posición.

- [ ] **Step 5: Añadir prueba Compose.**

Verificar `player-metadata-overlay`, el texto `+16`, `Violencia`, `Lenguaje inapropiado`, `4K` y `Dolby Vision`; verificar que un modelo sin avisos no renderice una fila vacía.

- [ ] **Step 6: Ejecutar verificación.**

Run: `./gradlew :app:testStagingDebugUnitTest --tests '*PlayerMetadataOverlayStateTest'`

Run: `./gradlew :app:assembleStagingDebug`

Expected: PASS y APK compilable.

- [ ] **Step 7: Commit.**

```bash
git add app/src/main/java/com/tecnocable/go/presentation/screens/player app/src/main/res/values/strings.xml app/src/test app/src/androidTest/java/com/tecnocable/go/PlayerScreenTest.kt
git commit -m "feat: show transient player content metadata"
```

### Task 4: Pulir la capa de controles y el estado de interacción

**Files:**

- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/player/components/PlayerControlsOverlay.kt`
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/player/PlayerControlState.kt`
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/player/PlayerScreen.kt`
- Modify: `app/src/main/res/values/strings.xml`
- Test: `app/src/test/java/com/tecnocable/go/presentation/screens/player/PlayerControlStateTest.kt`
- Test: `app/src/androidTest/java/com/tecnocable/go/PlayerScreenTest.kt`

**Interfaces:**

- Añadir `PlayerInteractionMode.EXIT_DETAILS`.
- `reducePlayerKey` debe distinguir estas transiciones:

```text
PLAYBACK + Up                  -> mostrar controles
PLAYBACK + Back con controles  -> ocultar controles
PLAYBACK + Back sin controles  -> abrir ficha de salida
OPTIONS + Back                 -> volver a reproducción con controles
SETTINGS + Back                -> volver a opciones
EXIT_DETAILS + Back            -> salir del Player
EXIT_DETAILS + Play/Continue   -> volver a reproducción en la posición guardada
```

- El orden de foco de controles debe ser `Pausa/Reproducir`, `-10 s`, `+10 s`, `Desde el inicio`, `Audio y subtítulos`.
- La barra de progreso debe mantener 5 dp, mostrar tiempos legibles y usar el mismo celeste de foco.

- [ ] **Step 1: Añadir casos fallidos al reducer.**

```kotlin
@Test
fun backOpensExitDetailsOnlyAfterControlsAreHidden() {
    assertEquals(
        PlayerKeyDecision.HideControls,
        reducePlayerKey(PlayerInteractionState(controlsVisible = true), Key.Back, true, false),
    )
    assertEquals(
        PlayerKeyDecision.OpenExitDetails,
        reducePlayerKey(PlayerInteractionState(controlsVisible = false), Key.Back, true, false),
    )
}
```

- [ ] **Step 2: Ejecutar el test fallido.**

Run: `./gradlew :app:testStagingDebugUnitTest --tests '*PlayerControlStateTest'`

Expected: FAIL porque `EXIT_DETAILS` y `OpenExitDetails` aún no existen.

- [ ] **Step 3: Implementar el reducer y conservar el comportamiento actual.**

No cambiar el seek por D-pad, el commit/cancel de scrub, el auto-hide, el salto de intro ni el panel de pistas salvo para conectar los nuevos eventos.

- [ ] **Step 4: Ajustar el overlay de controles.**

Agregar título contextual pequeño sobre la barra, badges de calidad a la derecha y copy desde `strings.xml`. Mantener el gradiente inferior y eliminar textos hardcodeados como `EN VIVO`, `Audio y subtítulos` y `Saltar créditos`.

- [ ] **Step 5: Verificar D-pad y Back en Compose.**

Cubrir que OK pausa/reanuda, Up muestra controles, Back oculta controles antes de abrir la ficha y Down no roba foco a los controles visibles.

- [ ] **Step 6: Commit.**

```bash
git add app/src/main/java/com/tecnocable/go/presentation/screens/player app/src/main/res/values/strings.xml app/src/test/java/com/tecnocable/go/presentation/screens/player/PlayerControlStateTest.kt app/src/androidTest/java/com/tecnocable/go/PlayerScreenTest.kt
git commit -m "feat: refine tv player controls and back state"
```

### Task 5: Construir la ficha contextual al regresar de un episodio

**Files:**

- Create: `app/src/main/java/com/tecnocable/go/presentation/screens/player/components/PlayerExitDetails.kt`
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/player/PlayerScreen.kt`
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/player/PlayerViewModel.kt`
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/player/PlayerControlState.kt`
- Modify: `app/src/main/res/values/strings.xml`
- Test: `app/src/test/java/com/tecnocable/go/presentation/screens/player/PlayerViewModelTest.kt`
- Test: `app/src/androidTest/java/com/tecnocable/go/PlayerScreenTest.kt`

**Interfaces:**

- `PlayerExitDetails(content: PlayerContent, seasons: List<SeasonEpisodes>, progress: PlaybackProgress?, similar: List<Series>, onResume: () -> Unit, onSeason: (String) -> Unit, onEpisode: (Episode) -> Unit, onBack: () -> Unit)`.
- `PlayerExitDetailsState(selectedSeasonTitle: String?, progress: PlaybackProgress?, primaryActionLabel: String, similar: List<Series>)` es el estado puro que usa la composición.
- `buildPlayerExitDetails(...)` devuelve `PlayerExitDetailsState` y aplica el umbral de reanudación de 30 segundos y 90% del runtime.
- El botón primario será `Continuar episodio` si hay progreso entre 30 segundos y 90% del runtime; será `Reproducir episodio` en cualquier otro caso.
- `Ver temporada` enfoca la fila de temporadas; la temporada actual se selecciona de forma inicial.
- La fila de episodios marca el episodio actual con borde celeste y barra de progreso, sin depender solo del color.
- La ficha debe poder desplazarse con LazyColumn, comenzar enfocada en el botón primario y restaurar el foco a ese botón al volver desde el listado.

- [ ] **Step 1: Añadir test de carga contextual para episodio.**

```kotlin
@Test
fun playerExitDetailsMapperKeepsSeriesContextAndResumeProgress() {
    val content = PlayerContent(
        id = "episode-4",
        title = "El episodio cuatro",
        description = "Una descripción",
        ageRating = "+16",
        rating = null,
        artworkUrl = "backdrop.jpg",
        logoUrl = null,
        currentProgram = null,
        isLive = false,
        seriesId = "series-1",
        seriesTitle = "La serie",
        seasonNumber = 2,
        episodeNumber = 4,
        year = 2026,
        genres = listOf("Comedia"),
        advisories = listOf(ContentAdvisory("Violencia", "violence")),
    )
    val state = buildPlayerExitDetails(
        content = content,
        detail = SeriesDetail(
            series = Series("series-1", "La serie", "Descripción", "poster.jpg", "backdrop.jpg", 2026, "+16", listOf("Comedia"), emptyList(), false),
            seasons = listOf(
                SeasonEpisodes(
                    season = Season("season-2", "series-1", 2, "Temporada 2"),
                    episodes = listOf(Episode("episode-4", "season-2", 4, "El episodio cuatro", "Descripción", 1_200, "thumb.jpg", "La serie", 2)),
                ),
            ),
        ),
        progress = PlaybackProgress("profile-1", ContentType.EPISODE, "episode-4", 420, 1_200, Instant.EPOCH, false),
        similar = emptyList(),
    )

    assertEquals("Temporada 2", state.selectedSeasonTitle)
    assertEquals(420L, state.progress?.positionSeconds)
    assertEquals("Continuar episodio", state.primaryActionLabel)
}
```

`buildPlayerExitDetails` debe tener esta firma pública dentro del paquete de Player:

```kotlin
fun buildPlayerExitDetails(
    content: PlayerContent,
    detail: SeriesDetail,
    progress: PlaybackProgress?,
    similar: List<Series>,
): PlayerExitDetailsState
```

- [ ] **Step 2: Ejecutar el test fallido.**

Run: `./gradlew :app:testStagingDebugUnitTest --tests '*PlayerViewModelTest.playerExitDetailsMapperKeepsSeriesContextAndResumeProgress'`

Expected: FAIL porque el estado actual no expone contexto de serie ni ficha de salida.

- [ ] **Step 3: Cargar el contexto de serie en `PlayerViewModel`.**

Para un episodio, usar `episode.seriesId` para solicitar `getSeriesDetail`, conservar la lista de temporadas, encontrar temporada/episodio actual y mezclar el progreso ya cargado. Si la carga contextual falla, mantener reproducción y mostrar la ficha mínima con título, descripción y botón de regreso.

- [ ] **Step 4: Implementar la ficha visual.**

Orden vertical:

1. Acción de retorno a reproducción.
2. Etiqueta `SERIE` y título.
3. Línea `año · géneros · calidad · rango dinámico`.
4. Línea de edad y avisos.
5. Sinopsis con máximo 4 líneas.
6. `Continuar episodio` y `Ver temporada`.
7. Selector horizontal de temporadas.
8. Lista de episodios de la temporada seleccionada.
9. Fila de títulos similares, si existe.

Usar backdrop con degradado horizontal y una columna de contenido con ancho máximo de 760 dp. La ficha no debe parecer un diálogo flotante ni una pantalla móvil escalada.

- [ ] **Step 5: Integrar pausa, reanudación y liberación.**

Al entrar a `EXIT_DETAILS`, guardar progreso, pausar el player y conservar la instancia solo mientras el usuario permanezca en la ficha. `Continuar episodio` vuelve a `PLAYBACK` y reanuda desde la posición actual. `Back` desde la ficha guarda progreso, libera el playback y ejecuta el callback existente de navegación.

- [ ] **Step 6: Añadir pruebas Compose.**

Verificar que se muestran el título de serie, `2026`, `Comedia`, `+16`, `Violencia`, `Lenguaje inapropiado`, `Continuar episodio`, `Ver temporada`, la temporada seleccionada y la barra de progreso del episodio actual.

- [ ] **Step 7: Ejecutar la suite del Player.**

Run: `./gradlew :app:testStagingDebugUnitTest --tests '*PlayerViewModelTest' --tests '*PlayerControlStateTest'`

Run: `./gradlew :app:assembleStagingDebugAndroidTest`

Expected: PASS.

- [ ] **Step 8: Commit.**

```bash
git add app/src/main/java/com/tecnocable/go/presentation/screens/player app/src/main/res/values/strings.xml app/src/test/java/com/tecnocable/go/presentation/screens/player app/src/androidTest/java/com/tecnocable/go/PlayerScreenTest.kt
git commit -m "feat: add contextual series details from player"
```

### Task 6: Añadir títulos similares sin contaminar el flujo de reproducción

**Files:**

- Modify: `app/src/main/java/com/tecnocable/go/domain/repository/SeriesRepository.kt`
- Modify: `backend/internal/catalog/application/series.go`
- Modify: `backend/internal/catalog/adapters/postgres/series_repository.go`
- Modify: `backend/internal/catalog/adapters/http/series_handler.go`
- Modify: `backend/internal/catalog/adapters/http/series_handler_test.go`
- Modify: `backend/api/openapi.yaml`
- Modify: `app/src/main/java/com/tecnocable/go/data/remote/tv/TvRemoteDataSource.kt`
- Modify: `app/src/main/java/com/tecnocable/go/data/remote/tv/TecnocableGoTvApi.kt`
- Modify: `app/src/main/java/com/tecnocable/go/data/remote/tv/RemoteSeriesRepository.kt`
- Create: `app/src/main/java/com/tecnocable/go/presentation/screens/player/components/SimilarTitlesRail.kt`
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/player/components/PlayerExitDetails.kt`
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/player/PlayerViewModel.kt`
- Modify: `app/src/main/res/values/strings.xml`
- Test: `app/src/test/java/com/tecnocable/go/data/remote/RemoteSeriesRepositoryTest.kt`
- Test: `app/src/androidTest/java/com/tecnocable/go/PlayerScreenTest.kt`

**Interfaces:**

- `SeriesRepository.getSimilarSeries(profileId: String, seriesId: String): AppResult<List<Series>>`.
- `SimilarTitlesRail(items: List<Series>, onOpen: (Series) -> Unit, modifier: Modifier = Modifier)`.
- La fila muestra como máximo 6 resultados, excluye la serie actual y no se renderiza si la respuesta está vacía o falla.
- Cada tarjeta debe mostrar poster, título y clasificación; el foco debe usar los tokens TV existentes y una escala máxima de 1.04.

- [ ] **Step 1: Escribir el test de mapeo del endpoint.**

```kotlin
@Test
fun similarSeriesResponseMapsMetadataAndAllowsEmptyList() = runTest {
    server.enqueue(MockResponse().setResponseCode(200).setBody(
        """{"items":[{"id":"series-2","title":"Otra comedia","age_rating":"+13","genres":["Comedia"],"poster_url":"poster.jpg"}]}""",
    ))

    val result = repository.getSimilarSeries("profile-1", "series-1")
    val success = result as AppResult.Success

    assertEquals(listOf("series-2"), success.value.map(Series::id))
    assertEquals("+13", success.value.single().ageRating)
}
```

El mismo test debe cubrir una segunda respuesta `{"items":[]}` y verificar `AppResult.Success(emptyList())`, no error.

- [ ] **Step 2: Ejecutar el test fallido.**

Run: `./gradlew :app:testStagingDebugUnitTest --tests '*RemoteSeriesRepositoryTest'`

Expected: FAIL porque el método y el endpoint aún no existen.

- [ ] **Step 3: Implementar endpoint, data source y repositorio.**

El backend debe filtrar por perfil antes de responder. El Android no debe construir recomendaciones usando contenido que no fue autorizado por API.

- [ ] **Step 4: Implementar la rail lazy y su foco.**

Usar `LazyRow`, claves estables por `series.id`, contenido `contentDescription` accesible y un fallback silencioso cuando no haya relacionados.

- [ ] **Step 5: Integrar navegación al tocar una serie.**

Cerrar el Player liberando playback y navegar a `AppRoute.Series.create(series.id)`. No lanzar otro Player directamente desde la tarjeta similar.

- [ ] **Step 6: Ejecutar pruebas y compilación.**

Run: `cd backend && go test ./...`

Run: `./gradlew :app:testStagingDebugUnitTest :app:assembleStagingDebug`

Expected: PASS.

- [ ] **Step 7: Commit.**

```bash
git add backend app/src/main/java/com/tecnocable/go/domain/repository app/src/main/java/com/tecnocable/go/data/remote/tv app/src/main/java/com/tecnocable/go/presentation/screens/player app/src/main/res/values/strings.xml app/src/test app/src/androidTest/java/com/tecnocable/go/PlayerScreenTest.kt
git commit -m "feat: add similar titles to player exit details"
```

### Task 7: Validar accesibilidad, foco, motion y regresiones

**Files:**

- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/player/components/PlayerMetadataOverlay.kt`
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/player/components/PlayerExitDetails.kt`
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/player/components/SimilarTitlesRail.kt`
- Modify: `app/src/androidTest/java/com/tecnocable/go/PlayerScreenTest.kt`
- Create: `docs/verification/player-premium.md`

- [ ] **Step 1: Probar navegación completa con D-pad.**

Validar la secuencia: abrir episodio, esperar metadata, presionar Up, navegar controles, Back, Back, continuar, abrir temporada, bajar a episodio actual, volver arriba, abrir similar y salir.

- [ ] **Step 2: Validar estados de contenido.**

Cubrir:

- película sin avisos;
- serie sin calidad declarada;
- episodio sin siguiente episodio;
- metadata similar vacía;
- error de catálogo contextual mientras el video continúa;
- error de playback con acción `Reintentar`;
- perfil KIDS sin contenido adulto.

- [ ] **Step 3: Validar reglas visuales.**

Comprobar que el texto mantiene contraste mínimo, que ningún foco queda fuera de pantalla, que no hay chips vacíos, que la metadata desaparece y reaparece correctamente, y que la reducción de animaciones elimina desplazamientos innecesarios.

- [ ] **Step 4: Ejecutar verificación final.**

Run: `./gradlew :app:testStagingDebugUnitTest :app:assembleStagingDebug :app:assembleStagingDebugAndroidTest`

Run: `git diff --check`

Expected: todos los comandos terminan correctamente y no aparecen errores de formato.

- [ ] **Step 5: Documentar evidencia.**

En `docs/verification/player-premium.md` registrar APK generado, dispositivo/emulador usado, resolución, foco inicial, casos de Back, metadata visible, reproducción de siguiente episodio y resultado de accesibilidad.

- [ ] **Step 6: Commit.**

```bash
git add docs/verification/player-premium.md app/src/main/java/com/tecnocable/go/presentation/screens/player app/src/androidTest/java/com/tecnocable/go/PlayerScreenTest.kt
git commit -m "test: verify premium player tv flow"
```

## Criterios de aceptación

- Al empezar un episodio se muestran título/contexto, clasificación y avisos en la esquina superior; desaparecen automáticamente en 4 segundos.
- Al mostrar controles se ve título, progreso, reproducción, seek, audio/subtítulos y capacidades de video sin tapar el contenido principal.
- `4K` y `Dolby Vision` se muestran solo si vienen del catálogo o de la sesión de playback; nunca se inventan por el tamaño de la pantalla.
- Back no saca inmediatamente al usuario de la experiencia: primero oculta controles y luego abre la ficha contextual.
- La ficha muestra nombre de serie, año, géneros, capacidades, edad, avisos, sinopsis, temporada, episodio actual, progreso y siguiente episodio cuando existan.
- `Continuar episodio` reanuda la posición guardada y `Ver temporada` lleva el foco a la temporada correcta.
- Los títulos similares son opcionales por datos, están autorizados por backend y no rompen la ficha si fallan.
- El Player conserva operación completa por D-pad, no deja reproductores activos al salir y mantiene las pruebas actuales de autorización, error, parental unlock, scrub y audio/subtítulos.

## Revisión del plan

- **Cobertura:** clasificación y avisos están cubiertos en Tasks 1, 2 y 3; controles y desaparición automática en Task 4; ficha de regreso, temporada, episodio y progreso en Task 5; similares en Task 6; validación TV y accesibilidad en Task 7.
- **Placeholders:** no se dejan tareas `TBD`, URLs inventadas, valores de metadata ficticios ni pruebas genéricas sin comportamiento esperado.
- **Consistencia:** `PlayerContent` es la fuente de metadata de la UI, `PlaybackInfo.videoPresentation` aporta la información propia de la sesión, `PlayerExitDetails` consume la ficha contextual y `SimilarTitlesRail` consume `List<Series>` autorizada por `SeriesRepository`.
- **Riesgo controlado:** la ficha contextual puede funcionar con metadata mínima si el endpoint enriquecido falla; la reproducción no depende de recomendaciones ni de la carga de similares.
