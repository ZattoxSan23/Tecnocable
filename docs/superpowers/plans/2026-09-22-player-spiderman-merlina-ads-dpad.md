# Reproductor TV-first: Spider-Man, Miércoles, banner y controles D-pad — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** impedir que una película se reanude al final de una fuente distinta o más corta, diagnosticar sin conjeturas el fallo de «Miércoles», y hacer predecibles Back, foco, autoocultación, seek, final de episodio y banner durante playback.

**Architecture:** mantener Android TV/Compose → API Go → PostgreSQL/Redis → Media3 y el `ExoPlayer`/`PlayerView` actual. Corregir primero el dato de fuente/duración y añadir defensas pequeñas en el borde de reanudación; el banner sigue siendo un overlay visual, nunca un `MediaItem`. No introducir reproductor alternativo ni endpoint nuevo salvo evidencia posterior.

**Tech Stack:** Kotlin 2.4, Compose TV, Media3 1.11.0, coroutines, Hilt, Retrofit, Go, PostgreSQL 17, pruebas JUnit/Compose instrumentadas.

## Global Constraints

- Preservar todo el trabajo preexistente: `git status --short` ya muestra cambios en Android, Go, admin, `deploy/.env`, `admin/dist` y planes. No limpiar ni sobrescribir otros cambios.
- TV-first: control remoto, foco cyan visible, Back siempre utilizable; conservar `HLS`, MP4, Media3, heartbeat, PIN parental y progreso por `profile_id`.
- No imprimir ni persistir URL de reproducción, token, DNI, PIN, cabeceras de autorización ni identificadores de perfil en diagnósticos públicos.
- El admin puede ayudar a identificar fuentes inconsistentes; no permitir que un cliente corrija contenido o duración modificando progreso arbitrariamente.
- Cada tarea exige reproducción/prueba roja específica, cambio mínimo, prueba verde y revisión antes de pasar a la siguiente. No publicar ni desplegar sin aceptación de usuario.

---

## 1. Resultado de la investigación actual (22-09-2026, hora de Lima)

### 1.1 Evidencia comprobada en código y PostgreSQL local

| Área | Evidencia | Conclusión | Estado |
| --- | --- | --- | --- |
| Spider-Man: No Way Home | `movies.duration_seconds=8880`; `media_analysis_artifacts.status=COMPLETED`, `duration_millis=635000`; el análisis es posterior a `playback_sources.updated_at`. Fuente HLS validada con HTTP 200, host de pruebas `test-streams.mux.dev`. | La ficha declara 148 min, pero el material analizado dura 10 min 35 s. La fuente asociada no coincide con la duración de la película. No se verificó visualmente el contenido del stream. | **CONFIRMADO: metadatos incompatibles.** |
| Reanudación Spider-Man | Dos registros de `playback_progress`: `9/8880` y `634/8880`, ambos `completed=false` (perfiles omitidos). `PlayerViewModel.authorize()` reanuda si posición ≥30 s y <90 % de `duration_seconds` guardado. | El registro `634/8880` se considera reanudable y manda a Media3 a 634 s, aproximadamente 1 s antes del fin de la fuente de 635 s. Esto explica el «aparece un segundo y se va» **para ese registro**, sin necesitar atribuírselo al banner. No se comprobó qué perfil estaba activo en la TV del usuario. | **CAUSA RAÍZ MUY BIEN SUSTENTADA; reproducción E2E pendiente.** |
| Persistencia que perpetúa el problema | `backend/internal/playback/application/progress.go:SaveProgress` reemplaza la duración enviada por Android con `movies.duration_seconds` mediante `GetAuthorizedMovieDuration`. | Incluso si Media3 descubre 635 s, el siguiente guardado de película vuelve a quedar con 8880 s; reiniciar la app no corrige la decisión de reanudación. | **CONFIRMADO.** |
| Créditos de Spider-Man | `movies.credits_start_seconds=0`; `PlayerViewModel.Movie.toPlayerContent()` no asigna marcador de créditos. | No hay salto programado a créditos para esa película desde `PlaybackMarkerPolicy`. Lo que se ve como créditos/final es probablemente el fin de la fuente corta; la escena exacta no se observó. | **Marcador descartado; escena no verificada.** |
| Banner publicado | Campaña global `[PRUEBA] Banner para Reproducción`, `PLAYBACK`, publicada y vigente en el horario consultado, 30 s visibles/60 s de espera, todos los días; `BottomBannerAd` solo dibuja una imagen y temporiza, no llama `seekTo` ni cambia el `MediaItem`. | El anuncio no inserta ni sustituye el video. Se oculta cuando `isPlaying` pasa a falso, aparecen controles, hay buffering, scrub, ajustes o marcador. Si el HLS termina enseguida, el banner puede verse brevemente y desaparecer aunque esté programado para 30 s. | **CONFIRMADO en diseño; secuencia visual no capturada.** |
| Ciclo del banner | `BottomBannerAd.kt:LaunchedEffect(ad, enabled, imageReady)` cancela/reinicia `runBannerCycle` cada vez que cambia `enabled`; `PlayerScreen.kt` lo cambia al mostrar controles o dejar de reproducir. | Hay una **interacción real** entre chrome/buffering y el calendario del banner: una interrupción reinicia la cuenta visible/espera. Es un defecto de temporización, no prueba de que cause el salto al final. | **CONFIRMADO por código.** |
| Miércoles (= Merlina) | Serie publicada `Miércoles`: T1 E1–E3 y T2 E1 publicados como MP4 desde un host privado `192.168.1.108`; los demás episodios revisados no tienen fuente/publicación. T1 E1 `3600` s declarados vs `3355` s analizados; E2 `2940` vs `2805`; E3 `2940` vs `2770`. | Hay discrepancias menores de duración y una dependencia de red LAN. La validación de origen desde el backend no demuestra acceso ni compatibilidad del emulador. No prueba por sí sola crash. | **Parcial; crash NO VERIFICADO.** |
| Marcador Miércoles T2 E1 | En DB `credits_start_seconds=528`, `credits_detection_status=REVIEW`, pero `series_handler.go:episodePayload()` solo envía créditos si `isVerifiedPlaybackSegment()` es verdadero. | Ese marcador no debe llegar a Android como créditos; no atribuir el fallo a créditos automáticos sin capturar el JSON efectivo. | **DESCARTADO para ese marcador no certificado.** |
| Emulador | `adb devices -l` no devuelve dispositivos en esta sesión. No hay stack trace `AndroidRuntime`, ANR ni `PlaybackException` del caso actual. | No se puede distinguir todavía cierre del proceso, error de decoder, pantalla verde, buffering o caída de red al reproducir «Miércoles». | **NO VERIFICADO; puerta de diagnóstico obligatoria.** |

Las consultas de DB anteriores fueron de **solo lectura** y no incluyeron fuente descifrada, credenciales ni IDs de perfil. No se editó DB. La discrepancia de Spider-Man no autoriza sustituir su material por otro sin un archivo legítimo/validado proporcionado por administración.

### 1.2 Flujo causal exacto de Spider-Man

`movies.duration_seconds=8880` + fuente HLS analizada de `635 s` → `SaveProgress()` fuerza `duration_seconds=8880` en PostgreSQL → existe progreso `634/8880`, incompleto → `PlayerViewModel.authorize()` calcula `634*10 < 8880*9` y prepara `initialPositionMs=634000` → Media3 arranca cerca del `STATE_ENDED` real → `onPlaybackCompleted()`, banner deshabilitado y cierre aparente. No hay marcador de créditos de película. **Confirmar con la traza de `currentPosition/duration` en el dispositivo antes de cambiar la política global de reanudación.**

### 1.3 Hallazgos de navegación/estado que sí se pueden corregir con pruebas

1. `PlayerScreen.kt:BackHandler`: Back con chrome visible lo oculta; otro Back en VOD abre `EXIT_DETAILS` y pausa; un tercer Back sale. En `EXIT_DETAILS`, Back llama `onExit`, mientras el botón de «reanudar» retorna. Para un usuario que intenta volver, parece que Back «no sale» o queda en pantalla de detalles. La guía Android TV desaconseja bloquear la salida con pantallas intermedias obligatorias.
2. `PlayerControlsOverlay.kt:LaunchedEffect(showControls, interactionKey, controlsLocked)` autooculta a 5 s mientras reproduce. El `interactionKey` se incrementa cuando el root revela controles, pero `PlayerScreen.kt:onPreviewKeyEvent` deja pasar las teclas de navegación del chrome; foco y pulsaciones dentro de los botones no renuevan el temporizador. Los controles pueden desaparecer mientras se recorren con D-pad.
3. `PlayerScreen.kt` tiene varias fuentes de estado: `BackHandler`, `reducePlayerKey`, callbacks de botones, `PlayerOptionsSheet`, `PlayerExitDetails`, listener Media3, polls y efecto de banner. No hay una sola transición de salida documentada; `exitRequested` evita llamadas repetidas pero no da feedback si red/lease tarda. `saveProgressNow()` y `releaseLease()` pueden consumir hasta 3+3 s antes de ejecutar `popBackStack`; si un guardado pendiente no termina o hay más trabajo en cola, la percepción de «congelado» es plausible, **no demostrada para este incidente**.
4. `PlayerReady.onPlaybackStateChanged(STATE_ENDED)` y el poll de progreso llaman a completado; el estado de Media3 `ENDED` no se representa explícitamente en `MediaPlaybackState` (solo `Preparing/Buffering/Playing/PlaybackError`). El final visual queda ambiguo, y la política de anuncio depende de `activePlayer.isPlaying`. Debe probarse final una vez, salida y siguiente episodio sin pantalla eterna de carga.
5. `TvPlayerConfig` activa fallback de decoder y aplica perfiles de buffer, pero `onPlayerError` no registra ni comunica a la UI la categoría concreta del fallo. No existe aquí telemetría `AnalyticsListener`/`EventLogger` que permita diferenciar `MediaCodec`, HTTP, timeout, fuente no seekable o error fatal. **No cambiar buffers/códec/versión de Media3 a ciegas.**
6. `backend/internal/admin/adapters/source/validator.go` valida HLS por prefijo `#EXTM3U` y MP4 por `Range 0–1023`; `VALID` no implica duración consistente, segmentos HLS alcanzables, audio/video decodificable ni conectividad desde TV.

## 2. Mapa de archivos y contratos reales

| Responsabilidad | Archivos/símbolos actuales | Contrato actual |
| --- | --- | --- |
| Ruta y salida | `app/src/main/java/com/tecnocable/go/presentation/navigation/TecnocableNavHost.kt:PlayerRoute`, `.../screens/player/PlayerScreen.kt:PlayerReady` | `AppRoute.Player`; `onBack={navController.popBackStack()}`. |
| Autorización y reanudación | `.../screens/player/PlayerViewModel.kt:authorize`, `saveProgressNow`, `onExit`, `releasePreviousPlayback` | Perfil activo → `getMovie/getEpisode/getNextEpisode` → `POST /v1/playbacks`; `GET/POST /v1/progress`; heartbeat/release existentes. |
| Superficie/decoder | `.../screens/player/TvPlayerConfig.kt`, `components/AspectRatioPlayerSurface.kt` | Un `ExoPlayer` principal, `PlayerView` en `RESIZE_MODE_FIT`, HLS/MP4; liberar en stop/dispose. |
| Teclado/foco | `.../screens/player/PlayerControlState.kt:reducePlayerKey`, `components/PlayerControlsOverlay.kt`, `components/PlayerOptionsSheet.kt`, `components/PlayerExitDetails.kt` | Estados `PLAYBACK/SCRUBBING/OPTIONS/SETTINGS/EXIT_DETAILS`; foco Compose TV. |
| Marcadores/episodios | `.../screens/player/PlaybackMarkerPolicy.kt`, `.../catalog/adapters/http/series_handler.go:episodePayload`, `.../catalog/adapters/postgres/series_repository.go` | Intro/créditos solo certificados en payload; next episode autorizado. |
| Banner | `.../presentation/advertising/AdvertisingViewModel.kt`, `BottomBannerAd.kt`, `.../screens/player/PlayerBannerPolicy.kt`, `.../data/remote/tv/RemoteAdvertisingRepository.kt`, `backend/internal/advertising/application/service.go` | `GET /v1/ads/active` por perfil/placement/contexto; imagen superpuesta, máx. 1/8 de alto; consulta cada 60 s. |
| Fuente y duración | `backend/internal/admin/adapters/source/validator.go`, `backend/internal/playback/adapters/postgres/repository.go`, `backend/internal/playback/application/progress.go`, `backend/internal/playback/adapters/postgres/repository.go`, `backend/internal/catalog/adapters/postgres/movie_repository.go` | `movies.duration_seconds` canónica para progreso; URL de playback descifrada y autorizada por Go. |
| Datos actuales | `movies`, `episodes`, `playback_sources`, `media_analysis_artifacts`, `playback_progress`, `ad_campaigns`, `ad_campaign_targets` | Tablas existentes; **sin migración propuesta de entrada**. |

## 3. Contrato UX propuesto: «familiar como Netflix» sin copiar interfaz propietaria

Basarse en convenciones oficiales de Android TV: centro play/pause, izquierda/derecha ±10 s, pulsación sostenida para scrub, arriba/abajo para revelar información sin pausar, Back para retroceder de capa. El botón físico Back tiene prioridad sobre un icono de Back en pantalla. Fuente: [Controles TV](https://developer.android.com/training/tv/playback/controls), [Navegación TV](https://developer.android.com/training/tv/get-started/navigation), [Foco TV](https://developer.android.com/design/ui/tv/guides/styles/focus-system). La [ayuda de Netflix](https://help.netflix.com/en/node/24855) confirma atajos de 10 s en teclado, **no** define internamente sus estados de TV; este diseño es una decisión de Tecnocable GO, no una afirmación sobre su implementación.

| Estado actual | Tecla/acción | Resultado requerido | Foco/temporizador |
| --- | --- | --- | --- |
| Video reproduciendo, chrome oculto | Centro/Enter/MediaPlayPause | Pausar una sola vez y mostrar Play/Pause enfocado. | No autoocultar mientras esté pausado. |
| Video pausado, chrome visible | Centro sobre Play/Pause | Reanudar una sola vez. | Si se deja sin interacción, ocultar chrome tras 5 s de reproducción. |
| Chrome oculto | Izquierda/derecha, pulsación breve | VOD: seek ±10 s limitado a `[0,duration)` y conservar play/pause previo; live: no scrub salvo ventana seekable verificada. | Mostrar feedback de posición sin robar foco. |
| Chrome oculto | Mantener izquierda/derecha | Scrub acumulado con aceleración existente; OK confirma, Back cancela y restaura estado previo. | Timer suspendido mientras se hace scrub. |
| Chrome oculto | Arriba/abajo | Mostrar chrome/información sin pausar; no usar Abajo como ocultación inesperada desde pantalla limpia. | Foco inicial en Play/Pause, indicador cyan. |
| Chrome visible | Flechas/OK | Navegar y activar solo control enfocado; nunca además ejecutar el atajo global. | Cada tecla/foco relevante reinicia los 5 s; no ocultar debajo del dedo ni con sheet abierto. |
| Sheet/opciones visible | Back | Cerrar solo sheet, restaurar foco al botón que lo abrió; reproducción previa inalterada. | Sin banner encima del sheet. |
| Scrub/preview | Back | Cancelar target, no salir ni guardar el target no confirmado. | Restaurar foco/control previo. |
| Chrome visible | Back | Ocultar chrome y devolver foco a raíz. | Video continúa si estaba reproduciendo. |
| Video limpio VOD/live | Back | Salir al detalle/catálogo de origen de manera visible y acotada; **no abrir obligatoriamente `EXIT_DETAILS`**. `EXIT_DETAILS` queda accesible desde «Episodios»/opción explícita si se desea conservar. | Guardado/release asíncrono acotado; no overlay infinito. |
| Pantalla `EXIT_DETAILS` abierta explícitamente | Back | Cerrarla y volver al video pausado/estado previo; usar acción «Salir» explícita si se necesita. | Foco restaurado. |
| Error/buffering/fin | Back | Siempre permitir salir, incluso si API de progreso o release falla; ningún callback tardío puede volver a navegar. | Mostrar error o estado final claro; no foco perdido. |
| Intro/créditos/siguiente | OK/Back | Solo se muestran con marcador certificado y posición válida; «Saltar créditos» no debe efectuar un seek más allá de `duration` real ni disparar doble navegación. | Mantener control visible y accesible. |

Para controles en reproducción: autoocultar después de 5 s **desde la última interacción real**. Mantenerlos mientras esté pausado, hay foco sobre ajustes/menú/next card, un PIN parental, scrub o error. El banner no participa del árbol de foco; 250 ms de subida / 200 ms de bajada y altura ≤12,5 % se conservan. Su cronómetro de 30/60 s debe estar ligado a campaña/contenido/perfil y **no reiniciarse** al abrir/cerrar chrome o por un rebuffer breve; solo se suspende visualmente. Un anuncio no puede pausar, hacer seek, modificar progreso, cambiar sesión ni tapar controles/episodios.

## 4. Plan de ejecución en tareas pequeñas

### Task 0: ficha reproducible y captura mínima antes de arreglar el crash de Miércoles

**Files:** sin cambios funcionales inicialmente. Si la ausencia de logs lo exige, modificar solo `app/src/main/java/com/tecnocable/go/presentation/screens/player/PlayerScreen.kt` y añadir/actualizar `app/src/androidTest/java/com/tecnocable/go/PlayerScreenTest.kt`; un flag de diagnóstico para `stagingDebug` puede ir en `TvPlayerConfig.kt`, nunca activo en producción sin revisión.

**Interfaces:** `Player.Listener.onPlaybackStateChanged`, `onPlayerError`, `onPositionDiscontinuity`, `onVideoSizeChanged`; `onExit` y `BottomBannerAd` existentes. No endpoint nuevo.

- [ ] Reproducir por separado: Spider-Man con progreso 634 s y con perfil/progreso 9 s; Miércoles T1E1, T1E2, T1E3 y T2E1; con campaña publicada y sin campaña **solo en entorno de prueba**, sin cambiar el estado de producción. Registrar hora, modelo/API, flavor, memoria, estado de red, episodio y si proceso muere o solo player entra en error. No usar material ni datos de clientes no autorizados.
- [ ] Capturar cronología por sesión sin URL/IDs: `playbackId` redactado/correlación efímera, `initialPositionMs`, `currentPosition`, `player.duration`, `STATE_*`, `playWhenReady`, `isPlaying`, reason de discontinuidad, errorCode/cause clasificada, showControls/exitRequested y banner visible. Capturar primero `AndroidRuntime/FATAL EXCEPTION`, `MediaCodec/CCodec`, `OutOfMemoryError`, ANR y HTTP status. Usar `adb logcat` filtrado si hay emulador conectado; hoy `adb devices -l` está vacío.
- [ ] Si falla solo Miércoles, repetir sin preview del Home/Detalle y luego con una TV física o emulador alterno para separar decodificador insuficiente de fuente MP4/red LAN. No cambiar buffers hasta clasificar el error. Contrastar `ffprobe` de la fuente autorizada (desde entorno con acceso, sin publicar URL): codecs/perfiles, resolución, fps, audio, `duration`, `movflags`, `Range` y conexión TV→host `192.168.1.108`.
- [ ] Registrar una prueba de regresión concreta para el primer fallo reproducido. Si no se obtiene traza, escribir **NO VERIFICADO** y no etiquetar ninguna hipótesis de crash como solución.

**Gate:** caso de Miércoles clasificado en app crash, Media3 renderer, buffering/red, ANR/OOM o emulador solamente; trazas redactadas. La tarea de crash específica queda bloqueada si no existe esa evidencia, pero las tareas independientes de duración/controles pueden seguir.

### Task 1: corregir la fuente/duración de Spider-Man en el origen y blindar reanudación

**Files:**
- Modify (solo con una fuente correcta autorizada): registro existente de `movies`/`playback_sources` mediante admin actual; `admin/src/main.tsx` solo si falta avisar de duración inconsistente en el editor. **No escribir SQL ad-hoc de producción desde este plan.**
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/player/PlayerViewModel.kt:authorize`, `PlayerScreen.kt:createPlayer` solo si test de Media3 muestra `initialPositionMs` al borde del final.
- Modify: `backend/internal/playback/application/progress.go:SaveProgress` y/o `backend/internal/playback/adapters/postgres/repository.go:GetAuthorizedMovieDuration` **solo después de decidir cuál duración verificada es canónica**; no confiar en duración enviada sin validación por cliente.
- Test: `app/src/test/java/com/tecnocable/go/presentation/screens/player/PlayerViewModelTest.kt`, `backend/internal/playback/application/progress_test.go`; test de repositorio/consulta si se cambia Go.

**Interfaces:** reutilizar `GET /v1/movies/{id}`, `GET/POST /v1/progress`, `POST /v1/playbacks`; `movies.duration_seconds`, `media_analysis_artifacts.duration_millis`, `PlaybackInfo.initialPositionMs`. Sin migración inicial.

- [ ] Prueba roja: catálogo 8880 s + progreso `634/8880` + duración verificada 635 s produce inicio seguro (desde 0 si se desconoce identidad estable de la fuente, o desde posición acotada claramente lejos del final); no debe reproducir 1 s y terminar. Añadir caso normal `634/8880` con fuente real de 8880 s que **sí** se reanuda. Añadir caso `completed=true` y caso cambio de fuente para mismo `content_id`.
- [ ] Inspeccionar en admin si la fuente actual es clip de prueba; cargar un archivo/manifest autorizado que corresponda a la película **o** quitarla temporalmente de publicación si no existe. No «arreglar» solo `duration_seconds=635` si el título sigue apuntando al clip equivocado: eso haría consistente el progreso pero no el catálogo.
- [ ] Si se reemplaza la fuente, definir tratamiento no destructivo de progreso anterior por `profile_id`: conservar respaldo/registro, empezar desde 0 si fingerprint de fuente cambió o si posición antigua queda fuera del rango nuevo; no borrar progresos de todos los perfiles sin aprobación. Ejecutar en staging y verificar los dos progresos observados de 9 y 634 s.
- [ ] Como defensa Android, **no iniciar ciegamente en posición cercana al fin real**. Media3 solo sabe la duración después de `prepare`, por lo que validar el `initialPositionMs` cuando llega la timeline/duración; si excede el límite o queda dentro de una ventana de cierre razonable, reubicar una sola vez a 0 y evitar `STATE_ENDED` prematuro. No aplicar esto a live ni a quien eligió manualmente seek al final. El criterio exacto debe quedar probado, no introducir un umbral que reinicie películas normales en créditos por error.
- [ ] En backend, evaluar alerta de discrepancia entre duración declarada y análisis completado para publicación VOD (p. ej. diferencia >5 % y >60 s), sin que un cliente falsifique metadatos; usar tablas/análisis existentes. Si la fuente se actualiza, invalidar análisis obsoleto por fingerprint antes de decidir; no promover automáticamente metadatos de una fuente distinta.
- [ ] Ejecutar `./gradlew :app:testStagingDebugUnitTest --tests '*PlayerViewModelTest'` y, si cambia Go, `cd backend && go test ./internal/playback/... ./internal/catalog/...`. Comprobar manualmente inicio, pausa, salida y reentrada de Spider-Man con ambos casos de progreso.

**Gate:** ninguna reproducción inicia al final por discrepancia conocida; los datos de catálogo y fuente corresponden al mismo material, y cada perfil conserva su progreso sin contaminaciones.

### Task 2: salida Back y cola de progreso/release sin congelar la TV

**Files:** `app/src/main/java/com/tecnocable/go/presentation/screens/player/PlayerScreen.kt:BackHandler,PlayerReady`, `PlayerControlState.kt:reducePlayerKey`, `PlayerViewModel.kt:onExit,saveProgressNow,releaseLease`; `components/PlayerExitDetails.kt` solo si se conserva como pantalla opcional; `app/src/test/java/com/tecnocable/go/presentation/screens/player/PlayerControlStateTest.kt`, `PlayerViewModelTest.kt`, `app/src/androidTest/java/com/tecnocable/go/PlayerScreenTest.kt`.

**Interfaces:** `onExit(onComplete)`, `onBack`, `DELETE /v1/playbacks/{id}`, `POST /v1/progress`. No ruta nueva.

- [ ] Pruebas rojas del contrato de §3: `Back` en sheet cierra sheet; en scrub cancela; con chrome oculta; en video limpio navega una vez; en `EXIT_DETAILS` opcional vuelve a video; en buffering/error sale; doble Back/OK no duplica guardado/release/navegación. Cubrir progreso lento, request colgado y fallo de release.
- [ ] Eliminar el `EXIT_DETAILS` **obligatorio** de Back VOD; mantener acceso por «Episodios» si su UI aporta valor. Evitar que el botón virtual Back salte el estado global y llame directamente a `popBackStack()` sin pasar por la política única.
- [ ] Mostrar salida inmediata o feedback «Guardando avance…» acotado (máximo combinado presupuestado, por ejemplo 3 s de progreso + 3 s de release, y navegación aun ante fallo). Congelar la captura de progreso de la sesión que sale: un tick posterior no debe añadir guardados ni extender indefinidamente la cola; callbacks tardíos no pueden completar una navegación vieja después de abrir otro episodio.
- [ ] Mantener release idempotente por `playbackId` y no liberar lease nueva desde un callback de sesión vieja. Probar que al volver Home no queda player/superficie/heartbeat activo y que la próxima apertura funciona.
- [ ] Ejecutar pruebas específicas del reducer/VM y `PlayerScreenTest` instrumentado. Recorrer 20 veces Back en película y episodio con anuncio activo/sin anuncio.

**Gate:** máximo una navegación y una liberación efectiva por salida; Back responde aun sin servidor; no pantalla de carga permanente.

### Task 3: controles, foco, autoocultación y fin coherentes

**Files:** `app/src/main/java/com/tecnocable/go/presentation/screens/player/PlayerControlState.kt`, `PlayerScreen.kt`, `components/PlayerControlsOverlay.kt`, `PlaybackMarkerPolicy.kt` **solo si un caso real falla**; tests `app/src/test/java/com/tecnocable/go/presentation/screens/player/PlayerControlStateTest.kt`, `PlaybackMarkerPolicyTest.kt`, `app/src/androidTest/java/com/tecnocable/go/PlayerControlsOverlayTest.kt`, `PlayerOptionsSheetTest.kt`, `PlayerExitDetailsTest.kt`.

**Interfaces:** estados actuales `PLAYBACK/SCRUBBING/OPTIONS/SETTINGS/EXIT_DETAILS`, `reducePlayerKey`, `onDismiss`, `onFocusChanged`, `Player.Listener`; no librería de UI nueva.

- [ ] Pruebas rojas parametrizadas para cada fila de §3 con `KeyDown/KeyUp` y pulsación sostenida; asegurar una sola acción por tecla. `MediaPlayPause` debe funcionar si está oculto el chrome; OK en un botón enfocado no debe duplicar acción del root.
- [ ] Hacer que el temporizador de 5 s responda a navegación y cambios de foco en controles, no solo a la primera aparición del overlay. No autoocultar mientras un control está siendo manipulado, sheet/next card está abierto, reproducción está pausada o hay error; rearmar cuando vuelva a reproducir y cesa interacción.
- [ ] Mantener estados de fin explícitos: `STATE_ENDED` no se trata como «Preparando» ni deja spinner; guardar completado una vez; serie con siguiente elegible muestra tarjeta o transita una vez según política existente; serie sin siguiente y película muestran estado final/retorno. Marcadores no certificados no aparecen.
- [ ] Verificar que scrub a `duration` no produce bucle fin→reinicio ni banner de 1 frame; los botones ±10 s deben acotar a duración real conocida. Restaurar foco cyan en el elemento invocante tras cerrar ajustes; comprobar lectura a 10 pies.
- [ ] Ejecutar tests unitarios de estado/marcadores e instrumentados de overlay/foco. No cambiar `AspectRatioPlayerSurface` FIT ni navegación D-pad de Canales.

**Gate:** controles se pueden recorrer enteros solo con control remoto sin desaparición en medio; pausa y fin tienen estados visibles coherentes.

### Task 4: publicidad sin reinicio de calendario ni interferencia con playback

**Files:** `app/src/main/java/com/tecnocable/go/presentation/advertising/BottomBannerAd.kt`, `AdvertisingViewModel.kt` solo si prueba confirma refresco indebido; `.../screens/player/PlayerBannerPolicy.kt`, `PlayerScreen.kt`; tests `app/src/test/java/com/tecnocable/go/presentation/advertising/BannerCycleTest.kt`, `AdvertisingViewModelTest.kt`, `.../screens/player/PlayerBannerPolicyTest.kt`, `app/src/androidTest/java/com/tecnocable/go/BottomBannerAdTest.kt`. Go `backend/internal/advertising/application/service.go` solo si API entrega campaña fuera de horario/madurez, no por el salto de Spider-Man.

**Interfaces:** `GET /v1/ads/active` y `BannerAd(displaySeconds,repeatAfterSeconds)` existentes. No tocar admin si su configuración 30/60 se devuelve correctamente.

- [ ] Prueba roja con tiempo virtual: campaña 30/60; tras 10 s visibles se abre chrome 2 s; banner queda visualmente oculto y **no vuelve a iniciar 30 s desde cero** al cerrar chrome. Lo mismo para buffer breve y pausa; cambio de campaña/contenido/perfil sí reinicia y borra imagen antigua.
- [ ] Separar reloj de exposición de `enabled` temporal. Elegir una semántica única, verificable: contar solo segundos de reproducción visible y pausar reloj mientras el overlay está suprimido; no registrar impresiones falsas. Mantener reconsulta cada 60 s sin cancelar el ciclo si la misma campaña/equivalente vuelve.
- [ ] Prueba UI: altura ≤1/8, anclaje inferior, animación ascendente, sin foco y no intercepta Back/OK ni tapa controles/next card; reproducción, seek, `currentPosition` y heartbeat siguen iguales con/sin campaña.
- [ ] Ejecutar tests `BannerCycleTest`, `PlayerBannerPolicyTest`, `AdvertisingViewModelTest` e instrumentado `BottomBannerAdTest`. Verificar además la campaña real de 30 s desde una reproducción de más de 30 s, no desde Spider-Man reanudado a 634 s.

**Gate:** banner no altera el player y su duración coincide con lo configurado bajo controles/buffering.

### Task 5: crash de «Miércoles», únicamente tras clasificar Task 0

**Files condicionales, elegir solo el locus demostrado:** `app/src/main/java/com/tecnocable/go/presentation/screens/player/TvPlayerConfig.kt`, `PlayerScreen.kt`, `.../home/components/PosterPreviewPlayer.kt`, `.../data/remote/tv/RemoteSeriesRepository.kt`, `backend/internal/admin/adapters/source/validator.go`, `backend/internal/playback/adapters/source/resolver.go` y test vecino. No modificar todos a la vez.

- [ ] Si `AndroidRuntime` identifica excepción Kotlin/Compose: test con episodio/estado exacto y arreglo en línea culpable, sin tocar encoder/buffer. Si hay `MediaCodec`/`ExoPlaybackException` de decoder: registrar errorCode, MIME/resolución/codec (no URL), comparar TV física y fuente H.264/AAC de control; corregir ingesta/fuente o uso de decoders, no añadir dependencia pesada por conjetura.
- [ ] Si es HTTP/red: verificar que el emulador llega al host privado `192.168.1.108`, Range, expiración y redirecciones; la validez medida desde contenedor backend no basta. Mostrar error accionable y Back funcional; no reintentar infinitamente.
- [ ] Si es presión de recursos al pasar Home/Detalle→episodio o episodio→episodio: medir número de decoders, tiempos de `release()` y `prepare()`, memoria y superficies. Ajustar coordinación de preview/principal solo si hay solapamiento demostrado. Conservar el `PreviewSlotManager` ya existente.
- [ ] Si es duración/seek: comparar `e.duration_seconds` con análisis/reproducción efectiva y progreso guardado; no mezclar episodios. Si es marker: comprobar JSON filtrado por `isVerifiedPlaybackSegment` antes de tocar certificación.
- [ ] Añadir prueba roja específica de la ruta causal, arreglar una sola variable, volver a ejecutar y observar el mismo episodio tres veces seguidas en emulador y TV física. Marcar el resto de hipótesis como descartadas/no verificadas.

**Gate:** tipo de fallo demostrado y regresión verde; si no hay traza, **no afirmar que el crash está solucionado**.

### Task 6: matriz E2E y salida a producción

**Files:** tests afectados anteriores; `docs/superpowers/plans/2026-09-22-player-spiderman-merlina-ads-dpad.md` para registrar resultados y hallazgos; sin cambios extra de producto por defecto.

- [ ] Usar dos perfiles, uno con progreso previo de Spider-Man y otro sin él; comprobar reanudación independiente y que `GET/POST /v1/progress` conserva `profile_id`. Probar película real con duración/fuente concordantes y clip HLS control separado; Miércoles T1E1→E2→E3 y T2E1, con/sin campaña.
- [ ] Recorrer 20 ciclos abrir→pausa→seek→Back→reabrir, 20 aperturas de opciones, 10 cambios de episodio, 10 background/foreground, y 30 min de reproducción continua en emulador y al menos una TV de recursos modestos. Medir crashes/ANR, decoder count, memoria, rebuffer, lease de Redis, progreso, focus y audio; no fijar umbrales de rendimiento sin línea base del mismo equipo/red.
- [ ] Regresión obligatoria: canales HLS normales/zoom FIT, película MP4, subtítulos/idioma, heartbeat, PIN de contenido adulto, perfil distinto, Continue Watching, intro/créditos certificados, banner de 30 s/60 s; sin URL HLS adulta no autorizada.
- [ ] Ejecutar suites específicas primero; luego Android unit/instrumented afectados y `go test ./internal/playback/... ./internal/catalog/... ./internal/advertising/...` solo según archivos tocados. Revisar `git diff --check` y `git status --short`; no incluir `admin/dist`, `.env` ni artefactos generados por accidente.

**Gate:** 0 crashes/ANR en la matriz, 0 reanudaciones al final por duración falsa, 0 Back bloqueados, 0 leases huérfanas, un solo `ExoPlayer` principal por sesión, banner dentro de 1/8 de pantalla y navegación D-pad operable.

## 5. Riesgos, decisiones y límites

- **Dato antes que parche:** cambiar solo el umbral de reanudación no arregla que «Spider-Man» apunta a una fuente HLS de 635 s con duración declarada 8880 s. Prioridad P0: corregir asociación fuente↔título/duración en admin, con material autorizado. La defensa cliente y validación de publicación son capas adicionales, no sustitutos.
- **Duración canónica y seguridad:** no aceptar `duration_seconds` arbitrario de Android en Go solo para sortear el bug: el cliente puede manipular progreso/vistas. Contrastar con fuente/análisis validado y huella vigente. Una migración para fingerprint de progreso solo se justifica si las tablas actuales no permiten invalidar progreso tras cambio de fuente de forma segura.
- **Merlina no tiene causa asignada:** MP4 desde LAN, duración parcialmente discrepante, preview concurrente y decoder del emulador son hipótesis separadas. Sin dispositivo/traza el plan las prueba, no las presenta como hechos.
- **Banner no es pre-roll:** la implementación actual solo superpone imagen; no inserta ni hace seek en video. Si el banner parece durar un segundo, medir primero estado real del player y condiciones de supresión.
- **Back sin gate:** usar el botón físico para volver; conservar la pantalla de episodios como opción accesible, no requisito para salir. Guardado/release deben ser idempotentes y acotados, sin perder el `profile_id` capturado.
- **Sin datos sensibles en logs:** para diagnóstico usar códigos de error, duraciones, tipo de fuente y correlación efímera; no publicar URLs privadas, paths firmados, IDs de cliente/perfil, PIN ni tokens.

## 6. Criterios de aceptación resumidos

- [ ] Spider-Man no inicia a 634/635 s por un progreso `634/8880`; fuente y duración publicadas coinciden o el título se retira temporalmente del catálogo de prueba. El perfil con progreso 9 s y el de 634 s se comportan de forma independiente.
- [ ] El anuncio global 30/60 aparece/desaparece según reloj real sin modificar reproducción; pausa, controles y buffering solo suspenden visibilidad. Nunca cubre más de 1/8 ni roba foco.
- [ ] Back cierra una capa por vez y finalmente sale siempre; no se impone la pantalla de salida intermedia ni se espera indefinidamente a red. Seek, Play/Pause, opciones, intro, créditos y siguiente tienen una sola acción por pulsación.
- [ ] «Miércoles» puede verse/pausarse/salir en emulador y TV física sin crash; si falla, hay traza clasificada y error accionable, no atribución especulativa a anuncios.
- [ ] Película, serie, HLS live, audio, superficie FIT, perfil/progreso, heartbeat y control parental siguen funcionando. La implementación parcial y sus verificaciones figuran en §8; este criterio requiere la matriz completa.

## 7. Orden recomendado de implementación

1. Task 0: capturar el crash de Miércoles y reproducir secuencias precisas sin cambiar arquitectura.
2. Task 1: resolver discrepancia de Spider-Man y blindar reanudación; validación específica antes de seguir.
3. Task 2: Back/salida y guardado/release acotados.
4. Task 3: controles/auto-hide/foco/fin.
5. Task 4: ciclo de banner independiente de chrome/buffering.
6. Task 5: arreglo del crash de Miércoles **solo sobre causa confirmada**.
7. Task 6: matriz E2E y gate de producción.

**Fuentes externas primarias consultadas:** [eventos y estados Media3](https://developer.android.com/media/media3/exoplayer/listening-to-player-events), [diagnóstico Media3](https://developer.android.com/media/media3/exoplayer/troubleshooting), [controles de playback TV](https://developer.android.com/training/tv/playback/controls), [navegación TV y Back](https://developer.android.com/training/tv/get-started/navigation), [sistema de foco TV](https://developer.android.com/design/ui/tv/guides/styles/focus-system). Ninguna fuente externa sustituye la evidencia del repositorio ni de PostgreSQL aquí documentada.

## 8. Avance de implementación (23-09-2026)

- **Implementado en Android:** reanudación diferida hasta conocer la duración real y reinicio desde cero solo en los últimos 15 s; Back sale sin pantalla intermedia obligatoria; progreso de salida queda congelado; navegación D-pad rearma el autoocultamiento; `ENDED` tiene estado explícito y Replay inicia desde cero; el banner pausa su reloj cuando está oculto sin reiniciar el ciclo; errores Media3 registran solo código/estado no sensible en DEBUG.
- **Verificado:** pruebas unitarias específicas y suite `testStagingDebugUnitTest`; 14 pruebas instrumentadas específicas en emulador (0 fallos). Spider-Man reprodujo con duración real de 10:34 en el emulador y Back volvió a la ficha en dos pulsaciones; Miércoles T1:E1 abrió y reprodujo en dos intentos sin `AndroidRuntime`/`ExoPlayerImplInternal` fatal observado. Esto no equivale a una prueba de 30 min ni de TV física.
- **Pendiente externo:** la fuente publicada de Spider-Man sigue sin corresponder a los 148 min de catálogo. No se sustituyó material ni se cambió publicación sin un archivo HLS/MP4 autorizado. La causa del crash reportado de Miércoles **no quedó reproducida**; no se cambió decoder, buffer ni fuente por conjetura. Faltan matriz de dos perfiles, campañas completas 30/60, estrés, TV física y aprobación de contenido antes del gate de producción.
