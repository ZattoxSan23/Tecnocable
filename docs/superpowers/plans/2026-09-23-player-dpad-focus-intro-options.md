# Reproductor TV: foco D-pad, «Saltar intro» y opciones — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** que ninguna transición de seek, controles, intro o ajustes deje el reproductor sin respuesta; «Saltar intro» debe poder activarse con un único OK/Enter cuando aparece; velocidad y calidad deben ser claras y fieles a las capacidades de la fuente.

**Architecture:** conservar `PlayerScreen` + `PlayerControlsOverlay` + `PlayerOptionsSheet` y el único `ExoPlayer`/`PlayerView` actuales. Ajustar propiedad y restauración de foco entre esos tres componentes; reutilizar `PlayerInteractionState`, `FocusRequester`, Media3 `currentTracks` y `trackSelectionParameters`. No modificar API Go, PostgreSQL, publicidad ni introducir otro reproductor.

**Tech Stack:** Kotlin, Compose for TV, Media3/ExoPlayer, pruebas JUnit y Compose instrumentadas en Android TV.

## Global Constraints

- El árbol está sucio: preservar cambios existentes; revisar `git status --short` antes de implementar, no limpiar artefactos ajenos ni refactorizar masivamente `PlayerScreen.kt`.
- TV-first: D-pad/OK/Back, foco visible cyan, HLS, MP4, canales normales y 18+, audio/subtítulos, heartbeat, progreso por perfil y banner deben seguir funcionando.
- `Back` cierra primero la capa visible, luego controles, luego reproductor. Una tecla genera una sola acción; el usuario nunca espera al autoocultamiento para recuperar el mando.
- La calidad manual solo se ofrece si Media3 expone variantes reales y soportadas. Un MP4 de una sola pista no adquiere «4K» ni calidad adaptativa por cambiar la UI.
- Cada tarea: prueba roja específica → cambio mínimo → prueba verde → comprobación manual D-pad. No desplegar ni hacer commits por este documento.

---

## 0. Diagnóstico comprobado en el código actual (23-09-2026)

| Síntoma | Flujo real y evidencia | Nivel de certeza |
| --- | --- | --- |
| Después de adelantar, los controles se ven pero parecen no recibir teclas hasta ocultarse | `PlayerScreen.kt:734–765` pone foco en `screenFocus` al empezar y al confirmar scrub; `interactionState.controlsVisible` ya era `true`. `PlayerControlsOverlay.kt:112–114` solo solicita foco a Play cuando cambia `showControls` o `controlsLocked`; confirmar scrub no cambia ninguno. `PlayerScreen.kt:706–713` deja pasar la navegación visible a los hijos, pero el foco sigue en la raíz. El temporizador de `PlayerControlsOverlay.kt:115–120` puede ocultar controles a los 5 s, tras lo cual la raíz vuelve a procesar teclas. | **Causa de cableado confirmada; reproducción visual del caso del usuario pendiente.** |
| En velocidad/calidad, el D-pad puede saltar a «Episodios» detrás del panel | `PlayerScreen.kt:864–925` mantiene `PlayerControlsOverlay` compuesto y con `showControls=true` mientras dibuja `PlayerOptionsSheet` encima. `controlsLocked=true` solo impide enfocar Play/autoocultar, no elimina botones subyacentes del recorrido. `PlayerOptionsSheet.kt:98–165` usa un scrim visual sin aislamiento de foco. | **Fuga de foco posible y sustentada por código; trayectoria exacta depende del layout/dispositivo.** |
| Al pulsar abajo en «Más opciones», a veces no hay destino | `PlayerOptionsSheet.kt:139–160` asigna `down` al primer ítem de la sección. `VideoQualityOptions()` no adjunta ese `FocusRequester` cuando `video.size <= 1`; `AudioAndSubtitleOptions()` tampoco tiene destino si faltan ambas clases de pistas. `MORE_OPTIONS` sigue visible incluso en live (`PlayerChromeCapabilities.kt`). | **Destino inexistente confirmado para fuentes sin variantes; efecto runtime por verificar.** |
| «Saltar intro» aparece, pero no queda listo para un único Enter | `PlayerScreen.kt:967–971` crea un `Button` sin `FocusRequester` ni solicitud de foco. Si los controles están ocultos, el `onPreviewKeyEvent` de la raíz (`:700–830`) procesa OK/Enter en `KeyUp` y lo convierte en `TogglePlay` antes de que el botón pueda recibirlo. | **Causa de interacción confirmada.** |
| Un marcador puede superponerse a ajustes | `PlayerScreen.kt:915–925` dibuja ajustes y después `:967–989` dibuja Saltar intro/créditos y Siguiente episodio sin condicionar su presencia por `SETTINGS`. El orden de composición los deja encima del sheet. | **Orden de capas confirmado; secuencia visual no verificada.** |
| Calidad «Automática» se ve mal marcada | `PlayerOptionsSheet.kt:259–275` selecciona Auto solo si ninguna pista de vídeo tiene `selected=true`. Una selección adaptativa automática también tiene una pista activa; el estado correcto es ausencia de override manual, no ausencia de pista activa. Con `video.size <= 1` se muestra «Automática» aun si es un MP4 fijo. | **Lógica incorrecta confirmada.** |
| Velocidad y calidad ya existen parcialmente | `PlayerPlaybackOptions.kt` ofrece 0,5×, 0,75×, 1×, 1,25×, 1,5× y 2×; `PlayerOptionsSheet.kt` aplica `playbackParameters.withSpeed()` y `TrackSelectionOverride`; `TvPlayerConfig.kt` usa `DefaultTrackSelector`. No se requiere endpoint nuevo. | **Implementado, con UX y pruebas de foco incompletas.** |

Las pruebas existentes de `PlayerControlStateTest`, `PlayerPlaybackOptionsTest` y `PlaybackMarkerPolicyTest` pasan. Las instrumentadas `PlayerControlsOverlayTest` y `PlayerOptionsSheetTest` prueban componentes aislados; no simulan root + scrub + sheet + marcador juntos. En esta auditoría no se navegó la TV: el control remoto `argent` no está disponible en este entorno, por lo que la reproducción visual y el foco nativo de `PlayerView` quedan **NO VERIFICADOS EN RUNTIME**. No atribuir la incidencia a codec, red o anuncios sin traza.

### Mapa actual de teclas

| Estado | Flechas | OK/Enter | Back | Propietario previsto / actual |
| --- | --- | --- | --- | --- |
| Reproducción sin chrome | Izq/Der inicia scrub VOD; Arriba muestra controles; Abajo oculta | Play/Pause | Sale | Raíz `screenFocus`; correcto salvo intro visible. |
| Scrub | Izq/Der mueve 10/30/60 s según repetición; Arriba/Abajo se consume | Confirma seek; timeout de 2 s también confirma | Cancela | Raíz, pero al confirmar no devuelve foco al chrome. |
| Controles visibles | Navegación nativa entre transporte y acciones; teclas renuevan plazo de 5 s | Ejecuta botón enfocado | Oculta chrome | Debería ser botón visible; puede quedarse en raíz tras scrub. |
| Ajustes | Debería navegar solo pestañas/ítems del panel | Cambia velocidad/pista | Cierra ajustes | Sheet solicita foco inicial, pero controles de fondo siguen elegibles. |
| Intro visible | Debería ofrecer foco directo en «Saltar intro» | Saltar una vez | Mantiene salida normal | No hay foco inicial; la raíz puede interpretar OK como Play/Pause. |

**Referencia de producto, no copia exacta:** Netflix documenta velocidad para navegador/móvil, no promete esa opción en TV; Tecnocable GO puede conservar sus seis valores de velocidad como decisión propia. Netflix también recomienda Auto para calidad variable, pero la lista manual de Tecnocable debe depender de pistas reales del HLS. [Ayuda Netflix: velocidad](https://help.netflix.com/en/node/116584), [calidad](https://help.netflix.com/en/node/13444). Compose recomienda `FocusRequester`, grupos de foco y excluir destinos no elegibles; Media3 permite overrides sobre grupos disponibles. [Foco Compose](https://developer.android.com/develop/ui/compose/touch-input/focus/change-focus-behavior), [selección de pistas Media3](https://developer.android.com/media/media3/exoplayer/track-selection).

## 1. Mapa de archivos y límites

| Archivo existente | Responsabilidad en este plan |
| --- | --- |
| `app/src/main/java/com/tecnocable/go/presentation/screens/player/PlayerScreen.kt` | transiciones `PLAYBACK/SCRUBBING/SETTINGS`, dueño de foco, tecla OK ante intro, retorno de ajustes. |
| `app/src/main/java/com/tecnocable/go/presentation/screens/player/PlayerControlState.kt` | reglas puras de rutas D-pad y estado/foco si hace falta un token explícito. |
| `app/src/main/java/com/tecnocable/go/presentation/screens/player/components/PlayerControlsOverlay.kt` | restaurar foco del botón correcto sin robarlo en cada tecla; bloquear acciones bajo ajustes. |
| `app/src/main/java/com/tecnocable/go/presentation/screens/player/components/PlayerOptionsSheet.kt` | navegación confinada al panel; sección vacía/fija; estado real Auto/manual. |
| `app/src/main/java/com/tecnocable/go/presentation/screens/player/PlayerPlaybackOptions.kt` y `PlayerTrackState.kt` | conservar valores y etiquetas; tocar solo si se extrae una regla pura probada. |
| `app/src/androidTest/java/com/tecnocable/go/PlayerControlsOverlayTest.kt`, `PlayerOptionsSheetTest.kt`, `PlayerScreenTest.kt` | pruebas instrumentadas de foco, navegación y Enter. |
| `app/src/test/java/com/tecnocable/go/presentation/screens/player/PlayerControlStateTest.kt`, `PlayerPlaybackOptionsTest.kt`, `PlayerTrackStateTest.kt`, `PlaybackMarkerPolicyTest.kt` | tests unitarios de transición, selección y marcadores. |

No se planean cambios en `TvPlayerConfig.kt`, `AspectRatioPlayerSurface.kt`, backend, catálogo ni `BottomBannerAd.kt`, salvo que una prueba roja demuestre que alguno interfiere. `PlayerView.useController=false` ya evita el controlador nativo de Media3; si runtime muestra que `PlayerView` adquiere foco, agregar un diagnóstico/test específico antes de tocarlo.

## 2. Plan ejecutable por tareas pequeñas

### Task 0: reproducir y fijar línea base del foco

**Dependencias:** ninguna. **Archivos:** pruebas existentes arriba; no cambiar producción.

- [ ] Ejecutar `git status --short` y revisar diffs solo de los archivos de §1. Crear una matriz de foco observado: `root`, `play`, `speed`, `sheet/tab`, `sheet/item`, `skip-intro`, `next-episode`.
- [ ] En emulador con un VOD con duración y marcador de intro reales: reproducir `Derecha → Derecha → OK → Derecha/Abajo/OK` sin esperar 5 s; registrar estado `controlsVisible`, `mode` y testTag enfocado, sin URLs/tokens. Repetir por timeout de 2 s y Back.
- [ ] Abrir «Velocidad» y «Más opciones»; pulsar todas las direcciones desde primer/último ítem y desde sección sin variantes. Verificar si el foco toca `player-secondary-Episodes` detrás. Si no se reproduce visualmente, conservar el hallazgo de cableado como riesgo, no como crash confirmado.
- [ ] Ejecutar base: `./gradlew :app:testStagingDebugUnitTest --tests '*PlayerControlStateTest' --tests '*PlayerPlaybackOptionsTest' --tests '*PlaybackMarkerPolicyTest' --offline --quiet`. Esperado: PASS (se ejecutó en la auditoría). No usar un build completo como sustituto del recorrido D-pad.

**Gate:** pasos reproducibles o evidencia explícita de lo que no se pudo observar. **Riesgo:** diferencias entre teclado del emulador y remoto físico.

### Task 1: devolver foco al chrome tras seek, sin esperar auto-hide

**Dependencias:** Task 0. **Modificar:** `PlayerScreen.kt`, `PlayerControlsOverlay.kt`; **probar:** `PlayerControlStateTest.kt`, `PlayerControlsOverlayTest.kt` y recorrido Task 0.

- [ ] Prueba roja: cuando `showControls=true`, el usuario inicia y confirma scrub, `player-play-pause` vuelve a estar enfocado inmediatamente y `Abajo` llega a `player-secondary-Speed`; repetir para timeout y cancelación. En controles visibles, `Derecha` debe mover foco sin que Play lo recapture. Esas son tres pruebas independientes.
- [ ] Separar **actividad para auto-hide** (`interactionKey` existente) de **solicitud de restauración de foco** (token que cambia solo al cerrar scrub o abrir chrome). No usar `interactionKey` para solicitar foco: cambia con cada flecha y haría rebotar el foco a Play.
- [ ] En `PlayerScreen.kt`, quitar `screenFocus.requestFocus()` de las ramas `CommitScrub`, timeout y cancelación después de volver a `PLAYBACK`; pedir foco al control mediante el token cuando los botones ya están compuestos. Mantener foco raíz mientras `SCRUBBING` está activo. Evitar `runCatching` silencioso como sustituto de un destino inexistente: registrar solo evento/estado en DEBUG si falla la solicitud.
- [ ] Prueba verde: `./gradlew :app:testStagingDebugUnitTest --tests '*PlayerControlStateTest' --offline --quiet` y `./gradlew :app:connectedStagingDebugAndroidTest -Pandroid.testInstrumentationRunnerArguments.class=com.tecnocable.go.PlayerControlsOverlayTest --offline --quiet`; luego recorrer 20 veces seek→OK→flecha/OK con pausa y reproducción.

**Gate:** control enfocado en el primer frame disponible tras confirmar seek; sin navegación congelada ni doble seek. **Riesgo:** solicitar foco antes de que el control reaparezca; usar efecto asociado a presencia real, no un delay arbitrario.

### Task 2: hacer de opciones una capa de foco real

**Dependencias:** Task 1. **Modificar:** `PlayerScreen.kt`, `PlayerControlsOverlay.kt`, `PlayerOptionsSheet.kt`; **probar:** `PlayerOptionsSheetTest.kt` y `PlayerControlsOverlayTest.kt`.

- [ ] Prueba roja de composición conjunta: con velocidad abierta, `Izq/Der/Arriba/Abajo/OK` nunca enfoca ni activa `player-secondary-Episodes`, Play u otro botón del chrome; `Back` cierra el panel y restaura foco al botón «Velocidad». Repetir para Audio/Subtítulos y Más opciones.
- [ ] Mientras `SETTINGS` está activo, excluir los controles del fondo del recorrido D-pad; el scrim por sí solo no basta. Conservar solo su apariencia si es necesaria. En el sheet, agrupar foco dentro del panel y definir salida direccional `Cancel` en sus bordes; el único escape es Back o «Cerrar». No introducir un segundo `BackHandler` que compita con el de `PlayerScreen`.
- [ ] Registrar qué acción abrió el sheet (`SPEED`, `AUDIO_AND_SUBTITLES`, `MORE_OPTIONS`) y solicitar foco a ese botón al cerrarlo, no siempre a Play; reutilizar `PlayerSecondaryAction` y `FocusRequester` por acción en vez de crear navegación global.
- [ ] En secciones sin pista elegible, no asociar `down` a un `FocusRequester` sin nodo. Fallback concreto: permanecer en la pestaña o enviar el foco a «Cerrar», con texto «Esta fuente no ofrece opciones de calidad/audio» no interactivo.
- [ ] Prueba verde instrumentada: `./gradlew :app:connectedStagingDebugAndroidTest -Pandroid.testInstrumentationRunnerArguments.class=com.tecnocable.go.PlayerOptionsSheetTest --offline --quiet`; recorrer hoja completa con TV remote y cerrar/abrir 20 veces.

**Gate:** cero saltos a controles de fondo, foco inicial y retorno deterministas, Back en una sola pulsación. **Riesgo:** al desmontar controles pueden perderse requesters; restaurar solo después de recomposición visible.

### Task 3: «Saltar intro» enfocado y un único OK/Enter

**Dependencias:** Tasks 1–2. **Modificar:** `PlayerScreen.kt`; **probar:** `PlayerScreenTest.kt` y `PlaybackMarkerPolicyTest.kt`.

- [ ] Prueba roja con intro certificado: al entrar en `[introStartSeconds, introEndSeconds)`, con chrome oculto y sin panel modal, `player-skip-intro` recibe foco y una pulsación `DirectionCenter`, `Enter` o `NumPadEnter` solicita exactamente un `seekTo(introEndSeconds*1000)`. La tecla no debe pausar/reanudar video.
- [ ] Dar `FocusRequester` al botón y solicitar foco **solo** al hacerse elegible con reproducción libre; no robar foco si el usuario ya está en controles, settings o episodios. Mostrar aro/borde cyan y estado seleccionado inequívoco, con área mínima de botón TV.
- [ ] No componer las acciones de marcador encima del sheet, detalles o scrub. Conservar la elegibilidad por posición, pero reanudar la acción visible/focalizable solo al volver a reproducción libre si el intervalo aún está vigente.
- [ ] Corregir precedencia de `onPreviewKeyEvent`: cuando un botón overlay tiene foco, OK/Enter llega al botón; la raíz solo usa OK para Play/Pause cuando ella es dueña del foco y no hay acción prioritaria. Mantener Izq/Der de VOD para scrub y Back para salida. Evitar disparar en `KeyDown` y `KeyUp` a la vez.
- [ ] Al saltar o expirar el marcador, devolver el foco a raíz si chrome oculto o al control pertinente si está visible. Si el marcador reaparece por un seek hacia atrás, repetir la regla sin atrapar al usuario en el botón. Aplicar la misma política a «Saltar créditos» solo tras validar su marcador.
- [ ] Prueba verde: `./gradlew :app:testStagingDebugUnitTest --tests '*PlaybackMarkerPolicyTest' --offline --quiet` y test instrumentado `PlayerScreenTest`; manualmente intro normal, intro inexistente, seek dentro/fuera y episodio siguiente.

**Gate:** una pulsación = un salto, sin Play/Pause accidental ni foco perdido. **Riesgo:** cambios de marcador cerca del límite temporal; comprobar que Media3 ya notificó nueva posición antes de restaurar.

### Task 4: calidad y velocidad honestas, legibles y dinámicas

**Dependencias:** Task 2. **Modificar:** `PlayerOptionsSheet.kt`, y solo si hay lógica reutilizable `PlayerTrackState.kt`/`PlayerPlaybackOptions.kt`; **probar:** `PlayerOptionsSheetTest.kt`, `PlayerTrackStateTest.kt`, `PlayerPlaybackOptionsTest.kt`.

- [ ] Prueba roja de calidad: HLS con varias pistas soportadas muestra «Automática» activa **sin override** y opciones con resolución real; selección manual marca la pista/override elegido; volver a Auto elimina solo override de vídeo. MP4 de pista única muestra «Calidad fija · 1080p» (o resolución real conocida), sin control de calidad falso. Si aún no hay `currentTracks`, mostrar «Cargando opciones» sin destino de foco inválido.
- [ ] Derivar el estado seleccionado desde `player.trackSelectionParameters.overrides` de tipo vídeo y `player.currentTracks`, no desde `group.isTrackSelected()` para Auto. Filtrar pistas no soportadas y evitar filas duplicadas equivalentes; conservar formato/bitrate cuando haga falta distinguir variantes de igual resolución. No crear resoluciones superiores a la fuente ni al dispositivo.
- [ ] Prueba roja de velocidad: VOD muestra seis valores existentes, selección actual visible separada del foco, cambia `playbackParameters.speed` una vez y confirma actualización en `onEvents`. En live no aparece velocidad. Si `COMMAND_SET_SPEED_AND_PITCH` no está disponible, deshabilitar opción con explicación; no dejar botón que no haga nada.
- [ ] Pulir sin rediseñar toda la TV: panel inferior sobrio de 10 pies, jerarquía clara «Velocidad / Audio y subtítulos / Calidad», fila o lista que no desborde 720p, borde cyan 2 dp para foco, selección persistente distinguible, etiquetas legibles, textos de no disponibilidad; feedback inmediato, sin animación que bloquee D-pad.
- [ ] Pruebas verdes: los dos suites unitarios y `PlayerOptionsSheetTest` instrumentado. Validar en HLS adaptativo de al menos dos variantes, MP4 único, HLS live, fuente sin pistas adicionales, cambio de pista durante reproducción y rebuffer. Si el HLS no ofrece variantes, la UI no debe fingirlas.

**Gate:** calidad/velocidad reflejan estado real del player, no se congela el foco, no se interrumpe el audio salvo rebuffer esperado por cambio de pista. **Riesgo:** override manual puede dejar de aplicar si cambia el `TrackGroup`; dejar Auto como salida segura.

### Task 5: regresión integrada y entrega

**Dependencias:** Tasks 1–4. **Archivos:** solo pruebas relacionadas y este plan para anotar resultados, si se desea; sin cambios nuevos de arquitectura.

- [ ] Ejecutar primero suites específicas rojas/verdes de cada task y luego `./gradlew :app:testStagingDebugUnitTest --offline --quiet`. Ejecutar instrumentadas específicas `PlayerScreenTest`, `PlayerControlsOverlayTest`, `PlayerOptionsSheetTest`; no presentar el total como prueba E2E si no se recorrió la TV real.
- [ ] Matriz TV/emulador: película MP4, serie con intro, HLS VOD adaptativo, canal HLS live, episodio final y siguiente, contenido adulto tras PIN; para cada uno probar pausa, 20 seeks cortos/largos, 20 aperturas de hoja, Back, OK, Enter, D-pad rápido y espera de auto-hide.
- [ ] Verificar audio, subtítulos, aspecto FIT, heartbeat, progreso por `profile_id`, banner no foco, sin crash/ANR ni `PlaybackException` nuevo. Capturar solo estado de foco y códigos de error, nunca URLs firmadas ni credenciales.
- [ ] Revisar `git diff --check`, `git status --short` y diff acotado. Registrar separado lo que no se pudo verificar en TV física o fuente real de múltiples calidades.

**Gate de producción:** cero teclas perdidas tras seek y settings, cero saltos de foco a capas ocultas, intro activable con un OK, velocidad/calidad coherentes con Media3, 0 regresiones de reproducción normal y Back.

## 3. Orden y decisiones finales

1. P0: restauración de foco post-seek (Task 1).
2. P0: aislamiento del panel y retorno al botón que lo abrió (Task 2).
3. P0: prioridad de «Saltar intro» y ruta de OK/Enter (Task 3).
4. P1: estado Auto/manual real, pista fija, velocidad disponible y polish visual (Task 4).
5. P1: matriz de regresión en emulador y TV física (Task 5).

No cambiar el tamaño de buffer, decoder, API ni el ciclo publicitario para tratar un problema de foco. Si una prueba muestra que el dispositivo entrega una secuencia de eventos distinta (por ejemplo, `KeyUp` al hijo antes de la raíz), documentar esa traza y ajustar la hipótesis antes de codificar.
