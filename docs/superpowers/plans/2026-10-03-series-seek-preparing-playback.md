# Reproductor de series: avance sin pantalla de preparación — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** adelantar o retroceder un episodio sin que una pausa de búsqueda se presente como una nueva preparación ni que una carga breve oscurezca el video; medir y corregir por separado las demoras reales.

**Architecture:** conservar el `ExoPlayer` y la sesión autorizada mientras se busca posición. Separar los estados «inicio», «pausa», «búsqueda» y «esperando datos después de buscar» en la presentación; mostrar una señal discreta solo si la espera persiste. Ajustar política de carga o fuente únicamente si una traza del episodio demuestra que sigue habiendo demora material.

**Tech Stack:** Kotlin, Jetpack Compose para TV, AndroidX Media3/ExoPlayer, JUnit e instrumentación Android TV.

## Global Constraints

- Preservar los cambios ajenos ya presentes en el árbol; revisar el diff de cada archivo antes de editar.
- Mantener un solo reproductor por episodio, su `playbackId`, posición, subtítulos, progreso, heartbeat y eventos de publicidad. Un seek no acredita tiempo visto ni genera otra autorización por sí mismo.
- No cambiar el perfil de buffer global a ciegas: hay HLS, DASH y MP4, además de canales en vivo que comparten configuración.
- El D-pad, los botones ±10 s, «Saltar intro», pausa, reanudación y salida deben conservar una acción por pulsación.

---

## Evidencia y diagnóstico

1. `PlayerScreen.kt:742-753` llama `activePlayer.pause()` al empezar a adelantar con el D-pad. `PlayerScreen.kt:394-397` convierte `Player.STATE_READY` con `isPlaying=false` en `MediaPlaybackState.Preparing`, y `PlayerScreen.kt:512-519` aplica esa conversión al evento de pausa. `PlayerScreen.kt:960` dibuja entonces «Preparando reproducción». **Causa de interfaz confirmada por código:** una pausa intencional durante la búsqueda se etiqueta como preparación, incluso antes de enviar `seekTo`. La pausa normal puede presentar el mismo problema.
2. Al confirmar con OK o tras 2 s sin otra flecha, `PlayerScreen.kt:627-636,759-766` hace `seekTo` sobre el reproductor existente. Si Media3 entra en `STATE_BUFFERING`, la pantalla dibuja `PlayerLoading` desde el primer momento (`PlayerScreen.kt:961-964`); `PlayerLoading` oscurece toda la imagen al 72 % y muestra spinner aunque `message=null` (`PlayerScreen.kt:1253-1280`). El texto aparece tras 700 ms (`PlayerScreen.kt:611-619`). **Segunda causa visual confirmada por código:** el retraso del texto no evita el oscurecimiento inmediato.
3. Los botones visibles ±10 s llaman `seekTo` directamente (`PlayerControlsOverlay.kt:160-164`), por lo que sus saltos pueden provocar la segunda ruta aunque no activen la pausa de búsqueda. «Saltar intro» y «Saltar créditos» también llaman `seekTo` (`PlayerScreen.kt:978,988`).
4. La ruta ordinaria de seek no llama `createPlayer` ni `authorize`; `createPlayer` está protegido con `if (player != null) return` (`PlayerScreen.kt:562-574`). Una nueva autorización solo puede venir de otra ruta, como vencimiento de sesión o ciclo de vida. Esto descarta un reinicio explícito en el manejador de avance, pero **no** demuestra todavía qué ocurre en cada episodio/dispositivo.
5. `TvPlayerConfig.kt:130-145,185-194` fija 5 s de buffer después de interrupción para HLS y 6 s para otros formatos. Puede contribuir a una espera real después de un salto fuera de la zona cargada. No hay traza de red ni tiempos de seek del episodio afectado, por lo que no se atribuye la demora solo a estos valores.
6. `PlayerPresentationPolicyTest.kt` no cubre `STATE_READY` pausado y `TvPlayerConfigTest.kt` exige actualmente `bufferForPlaybackAfterRebufferMs >= 6_000` para VOD. Una reducción de ese umbral requeriría mediciones y actualizar el contrato de prueba deliberadamente.

## Mapa de archivos

| Archivo | Responsabilidad |
| --- | --- |
| `app/src/main/java/com/tecnocable/go/presentation/screens/player/PlayerScreen.kt` | Estado de reproducción, búsqueda con D-pad, reacción a eventos Media3 y capas visuales. |
| `app/src/main/java/com/tecnocable/go/presentation/screens/player/PlayerControlState.kt` | Umbral y reglas puras de interacción/buffering si se extraen del composable. |
| `app/src/main/java/com/tecnocable/go/presentation/screens/player/components/PlayerControlsOverlay.kt` | Acciones ±10 s y su integración con la misma política visual de seek. |
| `app/src/main/java/com/tecnocable/go/presentation/screens/player/TvPlayerConfig.kt` | Perfil de carga; editar solo ante evidencia de la tarea 3. |
| `app/src/test/java/com/tecnocable/go/presentation/screens/player/PlayerPresentationPolicyTest.kt` | Transiciones de estado y decisión de mostrar indicador. |
| `app/src/test/java/com/tecnocable/go/presentation/screens/player/PlayerControlStateTest.kt` | D-pad, confirmación, cancelación y timeout. |
| `app/src/test/java/com/tecnocable/go/presentation/screens/player/TvPlayerConfigTest.kt` | Contrato de buffer, solo si cambia el perfil. |
| `app/src/androidTest/java/com/tecnocable/go/PlayerScreenTest.kt` y `PlayerControlsOverlayTest.kt` | Visibilidad real de capas, foco y acciones TV. |

## Task 1: fijar reproducción y tiempos de referencia

**Files:** Read: `PlayerScreen.kt`, `TvPlayerConfig.kt`, pruebas existentes. Create: ninguno.  
**Interfaces:** Produce un registro por intento: `contentId` anonimizado, protocolo, tipo de control, posición origen/destino, duración `BUFFERING`, tiempo hasta primer fotograma/audio, cambios de `playbackId`, errores de carga y rango solicitado. No guardar URL firmada, token ni datos de perfil.

- [ ] Revisar `git status --short` y diff de los archivos del mapa. Elegir un episodio que reproduzca la queja y una película comparable; anotar si cada fuente es HLS, DASH o MP4.
- [ ] En Android TV, registrar 10 intentos por ruta: D-pad `Derecha → Derecha → OK`, D-pad con confirmación automática tras 2 s, botón +10 s, botón −10 s y salto de intro. Incluir salto dentro de zona ya cargada, salto de 5 min y salto cercano al final. Repetir mientras está pausado y reproduciendo.
- [ ] Registrar mediante un `AnalyticsListener` temporal o una compilación de diagnóstico los tiempos monotónicos de `onPlaybackStateChanged`, `onIsPlayingChanged`, `onPositionDiscontinuity`, `onRenderedFirstFrame` y `onLoadError`, además de identidad del objeto `ExoPlayer`; desactivar o quitar esa instrumentación de la compilación final. Comparar p50/p95 de seek→primer fotograma y número de transiciones `BUFFERING`.
- [ ] Decisión: si «Preparando» aparece antes de `seekTo`, se confirma la ruta 1. Si la espera observada comienza después de `seekTo`, medir segmentos/HTTP Range, bytes y latencia antes de tocar el buffer. Si cambia identidad de player o `playbackId`, investigar el ciclo de vida o reautorización como incidente distinto.

**Gate:** un registro distingue la pantalla molesta del tiempo real sin imagen/audio. **Límite actual:** esta auditoría es estática; la sesión ADB del entorno no permitió leer `logcat`, así que no se atribuye a la red un tiempo concreto.

## Task 2: representar pausa y búsqueda sin «Preparando reproducción»

**Files:** Modify: `PlayerScreen.kt`. Test: `PlayerPresentationPolicyTest.kt`, `PlayerControlStateTest.kt`, `PlayerScreenTest.kt`.

- [ ] Añadir pruebas rojas para `mediaPlaybackState(STATE_READY, false, Playing)` y `(STATE_READY, false, Buffering)`: ambos deben devolver `Paused` (o estado equivalente), nunca `Preparing`. Probar que `STATE_IDLE` previo a primera preparación conserve la pantalla inicial; `STATE_ENDED` siga terminal y `STATE_BUFFERING` siga separado. Probar D-pad al entrar, mover, cancelar y confirmar scrub con controles visibles/ocultos.
- [ ] Introducir un estado `Paused` en `MediaPlaybackState` y mapear a él `STATE_READY && !isPlaying`. Mantener `Preparing` solo para la creación inicial/reautorización anterior al primer fotograma. Si Media3 entrega `READY,false` antes del primer fotograma, usar una bandera explícita `hasRenderedFirstFrame` o equivalente para conservar la pantalla inicial; no deducir inicio a partir de `isPlaying`.
- [ ] Mientras `scrubState != null`, mantener el último fotograma y la vista previa/posición sobre el video; `Paused` no dibuja `PlayerLoading`. En pausa normal, mostrar los controles y el icono de pausa existentes, sin texto de preparación.
- [ ] Ejecutar las pruebas unitarias de la política y de D-pad: `./gradlew :app:testStagingDebugUnitTest --tests '*PlayerPresentationPolicyTest' --tests '*PlayerControlStateTest' --offline --quiet`. Después ejecutar `PlayerScreenTest` en Android TV y recorrer entrada/cancelación/confirmación de búsqueda. Esperado: `READY,false` no muestra el texto ni tapa la vista previa; la preparación inicial sí aparece hasta que el video está listo.

**Gate:** al pulsar la primera flecha, «Preparando reproducción» no aparece. Pausar y abrir «Episodios» tampoco lo muestran.

## Task 3: indicar espera real sin tapar el episodio

**Files:** Modify: `PlayerScreen.kt`; `PlayerControlState.kt` solo si conviene aislar la regla temporal. Test: `PlayerPresentationPolicyTest.kt`, `PlayerScreenTest.kt` y `PlayerControlsOverlayTest.kt`.

- [ ] Añadir pruebas rojas para tres contextos de `BUFFERING`: inicio sin fotograma, seek con fotograma previo y recuperación de error. En seek, una espera menor de 700 ms no debe dibujar capa ni spinner; pasado el umbral debe mostrar un indicador pequeño junto a la barra/posición, sin cubrir el fotograma ni bloquear controles. En inicio, conservar la pantalla de carga completa. Al volver a `READY`, retirar el indicador.
- [ ] Sustituir el uso de `PlayerLoading` a pantalla completa para `BUFFERING` posterior al primer fotograma por un indicador de carga contextual; diferenciar `initialLoad` de `seekRebuffer` mediante estado explícito del reproductor. Retrasar **toda** la indicación visual del seek hasta el umbral, no solo su texto. Usar etiqueta accesible «Cargando esta parte del episodio» para una espera prolongada; «Preparando reproducción» queda reservado al inicio.
- [ ] Mantener el `PlayerView` y último fotograma durante la espera. Comprobar que la capa de carga no quite foco a la vista previa, controles, Back u OK y que no marque el anuncio como visto mientras `isPlaying=false`.
- [ ] Ejecutar `PlayerPresentationPolicyTest` y los dos tests instrumentados; recorrer 20 saltos cortos y 10 largos por D-pad y por botones ±10 s. Esperado: sin destello oscuro en saltos rápidos; espera larga visible pero discreta; errores finales siguen mostrando `PlayerFailure` y reintento.

**Gate:** mismo comportamiento visual para D-pad, ±10 s e intro; no se oculta una espera larga ni un error real.

## Task 4: reducir demora real solo si la línea base lo demuestra

**Files:** Modify conditionally: `TvPlayerConfig.kt`, `TvPlayerConfigTest.kt` o la fuente/servicio concreto identificado por la traza; no modificar ambos caminos sin atribución.

- [ ] Si las trazas muestran `BUFFERING` prolongado con HTTP lento o fallos, inspeccionar únicamente la fuente del episodio afectado: respuesta a Range (MP4), manifiesto/segmentos (HLS/DASH), saltos a keyframe, tiempos 206/200/4xx/5xx y velocidad efectiva. Corregir origen/CDN/archivo si el servidor no permite acceso aleatorio o entrega segmentos demasiado lentos; conservar una muestra reproducible.
- [ ] Si la red entrega datos rápido pero el reproductor espera por política de carga, ensayar variantes acotadas de `bufferForPlaybackAfterRebufferMs` **solo para VOD y dispositivo objetivo**. Comparar p50/p95 de seek→audio/fotograma, cantidad y duración de rebuffers en 30 min, y errores frente a la línea base. Actualizar `TvPlayerConfigTest` con el valor elegido y su razón medida; conservar el perfil anterior si la mejora no supera la variación entre intentos o aumentan los cortes.
- [ ] Repetir en episodio HLS, episodio MP4/DASH si existe, película y canal en vivo; probar subtítulos, pausa, velocidad, regreso desde segundo plano, progreso y publicidad. Confirmar que un salto no crea otra autorización ni acredita los segundos omitidos como consumo.

**Gate:** si hay cuello de botella real, la corrección elegida reduce el tiempo medido sin aumentar interrupciones; si no lo hay, cerrar esta tarea con evidencia y dejar el arreglo visual de las tareas 2–3 como solución.

## Criterios de salida

- Un episodio ya iniciado no muestra «Preparando reproducción» al pausar, pulsar una flecha o confirmar un seek normal.
- Los saltos rápidos mantienen el fotograma/vista previa y los controles; las esperas prolongadas se comunican sin oscurecer toda la pantalla.
- El primer arranque, la reautorización real y los errores siguen siendo distinguibles; no se simula reproducción mientras faltan datos.
- Cada ruta de avance conserva player/sesión y el progreso correcto. El resultado incluye tiempos antes/después en el mismo dispositivo y red; la mejora de latencia se declara solo si se midió.
