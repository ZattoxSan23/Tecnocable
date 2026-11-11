# Reproductor VOD de Tecnocable GO: estabilidad, controles y preparación de producción

> **Para quien implemente:** usar desarrollo guiado por pruebas y ejecutar las tareas en orden. Este documento es un plan; no autoriza publicar builds ni cambiar producción. Mantener los cambios preexistentes del árbol de trabajo.

**Objetivo:** eliminar los fallos reproducibles al iniciar o recorrer episodios y películas, evitar fugas de sesiones/decodificadores, y dejar controles TV-first predecibles sin romper canales HLS, anuncios, heartbeat ni progreso por perfil.

**Arquitectura:** conservar Compose TV → API Go → PostgreSQL/Redis → URL autorizada → Media3. No crear un reproductor alternativo, microservicio, base de datos ni endpoint nuevo por defecto. El player principal sigue siendo un `ExoPlayer` con `PlayerView` en modo FIT; los previews son recursos separados.

**Tecnologías verificadas:** Kotlin/Compose TV, Media3 1.11.0, coroutines, Hilt, Retrofit, Go, PostgreSQL. Variantes Android `staging`, `lan` y `prod`; el catálogo y la reproducción usan contratos ya existentes.

## 1. Alcance y límite de evidencia

- `git status --short` muestra muchos archivos modificados y sin seguimiento, entre ellos `PlayerScreen.kt`, `PlayerViewModel.kt`, `TvPlayerConfig.kt`, pruebas de player y anuncios. Son trabajo preexistente: preservarlo y revisar diffs antes de tocar cada archivo.
- En esta auditoría no hubo dispositivo ADB conectado (`adb devices -l` vacío), stack trace, contenido concreto de la serie/película que falla ni ejecución end-to-end. **La causa exacta del crash de series NO ESTÁ VERIFICADA.** Tampoco se ejecutaron builds ni pruebas: esta entrega es solo planificación.
- No atribuir un cierre de proceso a códec, emulador, publicidad o backend sin clasificar primero `AndroidRuntime`, `MediaCodec`, `OutOfMemoryError`, ANR, error de red/HTTP o excepción de Compose. Un `onPlayerError` de Media3 puede ser un fallo de reproducción recuperable y no necesariamente un crash de la app.
- Los planes anteriores de zoom/audio de canales y banners ya existen en `docs/superpowers/plans/`. No repetir esos rediseños; aquí solo se tocan cuando interfieran con VOD.

## 2. Flujo actual comprobado

| Paso | Implementación actual | Riesgo observado |
| --- | --- | --- |
| Elegir episodio/película | `SeriesScreen.kt`/`SeriesViewModel.kt`, Home/Detalle → `TecnocableNavHost.kt` → `AppRoute.Player` | La transición entre episodios reemplaza la ruta actual con `popUpTo(..., inclusive=true)`; hay que medir cuándo se libera el decoder anterior frente al nuevo. |
| Cargar contenido | `PlayerViewModel.authorize()` consulta perfil activo, `getEpisode`/`getMovie`; para episodio consulta `getNextEpisode` antes de crear playback | Una consulta lenta bloquea el comienzo; sus fallos se silencian como “sin siguiente episodio”. DTO de episodio exige varios campos no nulos. |
| Autorizar | `RemotePlaybackRepository` → `POST /v1/playbacks` con `profile_id`, tipo/ID y grant parental; Go `playback/application/service.go` valida cuenta, perfil, madurez, origen y lease | Contrato existente correcto en intención; errores HTTP/serialización y URL/códec deben distinguirse en diagnóstico. |
| Fuente | Go `playback/adapters/postgres/repository.go` consulta `playback_sources`; `.../source/resolver.go` descifra URL y devuelve protocolo | La validez administrativa de la fuente no demuestra compatibilidad del dispositivo, rango HTTP, audio, subtítulos ni duración. |
| Reproducir | `PlayerScreen.PlayerReady` crea `ExoPlayer` con `TvPlayerConfig`, `PlaybackInfo.toMediaItem()` y `AspectRatioPlayerSurface`/`PlayerView` FIT | El player se crea en `ON_START`, se libera en `ON_STOP`/dispose. Estado y efectos se identifican principalmente por `playbackUrl`, no por `playbackId`/contenido. |
| Controles | `PlayerControlState.reducePlayerKey`, `PlayerControlsOverlay`, `PlayerOptionsSheet`, marcadores y pantalla de salida | Hay rutas separadas para Back, key preview y botones; probar que no dupliquen acciones ni pierdan foco. |
| Progreso | Poll de 1 s en `PlayerScreen` → `PlayerViewModel.onPlaybackTick` → `RemotePlaybackProgressRepository` | Se guarda cada 10 s y al pausar/salir; la marca local de “guardado” se adelanta al resultado de red. |
| Sesión | heartbeat periódico en `PlayerScreen`, `releasePlayback()` en stop/dispose | El release obtiene el ID del `uiState.Ready` actual, lo que falla si la UI ya pasó a `Authorizing`. |
| Publicidad | `AdvertisingViewModel` y `BottomBannerAd` dentro de `PlayerReady` | La consulta cada 60 s y su limpieza deben quedar ligadas al contenido/perfil; nunca deben bloquear el stream ni tomar foco. |

Rutas: `GET /v1/episodes/{id}`, `GET /v1/episodes/{id}/next`, `GET /v1/movies/{id}`, `POST /v1/playbacks`, `PUT /v1/playbacks/{id}/heartbeat`, `DELETE /v1/playbacks/{id}` y progreso existente. No se requieren endpoints nuevos para las primeras correcciones.

## 3. Hallazgos y prioridad

### Confirmados por lectura de código

1. **P0 — posible fuga de lease al reintentar.** `PlayerReady.createPlayer()` y el botón de error llaman `onRetry`; `PlayerViewModel.authorize()` publica `Authorizing` de inmediato. Al salir `Ready`, `onDispose` invoca `releasePlayback()`, pero esta función solo lee `(_uiState.value as? Ready)?.playbackInfo?.playbackId`. Si el estado ya cambió, no libera ese ID. Repetir reintentos puede agotar `MaxConcurrentStreams` aunque el ExoPlayer local sí se libere. Verificar con una prueba que reproduzca esa secuencia; no asumir que explica el crash inicial.
2. **P1 — progreso susceptible de perderse tras fallo de red.** `saveProgressNow()` actualiza `lastPersistedPositionSec` antes de `progressRepository.saveProgress(progress)` y no revierte ni reintenta si falla. Un cierre o pausa con POST fallido puede perder el último avance. `onExit` además espera el resultado antes de navegar, así que una red lenta puede dejar la TV “atascada” visualmente.
3. **P1 — identidad de reproducción incompleta.** En `PlayerReady`, varios `remember`/`DisposableEffect` usan solo `playbackInfo.playbackUrl`. Dos autorizaciones del mismo contenido pueden producir la misma URL pero distinto `playbackId`, expiración o posición inicial; la sesión y controles podrían conservar estado anterior. Reproducir con un test antes de cambiar las keys.
4. **P1 — acabado/errores VOD.** `onPlayerError` reintenta automáticamente VOD solo para ciertas fallas de audio/decoder; errores de red/HTTP pasan a una pantalla genérica. `RemotePlaybackRepository` agrupa varios errores en `PlaybackFailed`, y `RemoteSeriesRepository` convierte la mayoría de fallos del episodio en `ContentUnavailable`. La UI no diferencia acceso, origen caído y códec no soportado.
5. **P2 — transición de episodios y acciones repetidas.** `STATE_ENDED` llama a `onPlaybackCompleted()` y puede navegar a siguiente; el poll de progreso también llama a `onPlaybackCompleted()`. Los botones “siguiente episodio”/tarjeta/rail llaman `onExit` por separado. Falta una prueba de navegación exactamente una vez ante fin + pulsación simultánea.

### Hipótesis que requieren traza o prueba de dispositivo

- Decoder agotado durante la transición episodio→episodio o por previews concurrentes. `PreviewSlotManager` limita previews, pero no es una prueba de que todos los dispositivos liberen el decoder a tiempo. Comparar recuento y orden de `onDispose`/`release()`/nuevo `prepare()`.
- Fuente VOD inválida o no compatible: contenedor AVI, códec/perfil HDR, audio, URL firmada vencida, redirección o servidor sin `Range`. `TvPlayerConfig` usa `DefaultMediaSourceFactory` para MP4/UNKNOWN y `HlsMediaSource` para HLS; se debe contrastar protocolo, MIME, cabeceras y capacidades reales sin registrar URL privada.
- Excepción por datos de episodio o lista duplicada en Compose. El `EpisodeDto` exige `series_id`, `series_title`, números y título; el handler Go aparentemente los emite, pero el contenido que falla no se ha capturado. La lista de salida usa claves por `episode.id`: comprobar unicidad solo si la traza apunta a Compose.
- El emulador puede tener limitaciones de decodificación; eso no exime de probar al menos una TV física de gama baja. [Android advierte que ciertos emuladores no implementan bien el stack multimedia](https://developer.android.com/media/media3/exoplayer/supported-devices).

## 4. Diseño de controles TV-first para producción

Mantener controles Compose y la superficie FIT existentes. No cambiar de biblioteca ni introducir `MediaSession` como remedio del crash sin requerimiento de control externo demostrado.

| Estado/contexto | D-pad / botón | Resultado esperado y prueba |
| --- | --- | --- |
| Video sin chrome | Centro/Enter/Play-Pause | Pausa o reanuda una sola vez y muestra controles; foco visible cyan en Play/Pause. |
| Video sin chrome | Izquierda/Derecha pulsación corta | VOD seek ±10 s conservando el estado previo; live sin seek si no es seekable. Mantener límites `[0,duration]`. |
| Video sin chrome | Izquierda/Derecha sostenido | Scrubbing incremental existente; confirmar con OK, cancelar con Back y restaurar play/pause previo; no hacer `seekTo` en cada repetición. |
| Video sin chrome | Arriba/Abajo | Mostrar información y controles sin pausar, salvo decisión explícita de ocultarlos al bajar desde chrome. [Guía oficial de controles TV](https://developer.android.com/training/tv/playback/controls). |
| Chrome visible | D-pad | Navegar Back, Play/Pause, ±10 s, velocidad, audio/subtítulos, opciones, episodios y siguiente; el root no debe interceptar OK/Enter de botones enfocados. Ocultación a los 5 s solo si reproduce y no hay sheet, scrub ni foco activo que requiera interacción. |
| Opciones | Back/cerrar | Cierra primero el sheet; recupera foco en el botón que lo abrió. Velocidad solo VOD; pistas y calidad solo si están disponibles, con estado vacío explícito. |
| Créditos/fin | “Omitir intro”, “Omitir créditos”, “Siguiente” | Marcadores válidos, botón focusable, una sola navegación y guardado de progreso consistente. Si no hay próximo episodio, mostrar final normal. |
| Error/retorno | Reintentar/Back | Reintento idempotente que libera lease anterior, muestra causa accionable y permite salir siempre. Al volver del background, reautorizar solo si expiró la URL/lease. |

La guía oficial Media3 recomienda liberar `ExoPlayer` al terminar para recuperar decodificadores y señala la excepción de acceso desde hilo incorrecto; aquí todo acceso al player debe verificarse en el hilo de aplicación. [Media3, creación y liberación](https://developer.android.com/media/media3/exoplayer/hello-world). No asumir que “decoder fallback” vuelve compatible un archivo de formato no soportado; clasificarlo con `PlaybackException.errorCode`/`EventLogger` solo en builds de diagnóstico, sin URL/tokens. [Media3 troubleshooting](https://developer.android.com/media/media3/exoplayer/troubleshooting).

## 5. Plan ejecutable en tareas pequeñas

Cada tarea empieza con prueba roja o reproducción documentada, hace un cambio mínimo, corre la suite específica y se detiene si falla. No modificar archivos de backend/admin por un síntoma solo de Android.

### Tarea 0 — Capturar crash y línea base (sin cambios funcionales)

**Archivos:** ninguno inicialmente; si hace falta un test de reproducción, `app/src/androidTest/java/com/tecnocable/go/PlayerScreenTest.kt` y/o nuevo `PlayerVodLifecycleTest.kt` en el mismo directorio.

- [ ] Revisar `git status --short` y `git diff --` de los archivos exactos antes de editar; no limpiar ni sobreescribir cambios ajenos.
- [ ] Identificar serie/temporada/episodio y película de control, dispositivo/API, build/flavor, momento exacto (al abrir, al preparar, al seek, fin, siguiente, background) y si el proceso se cierra o solo falla el player. Usar material de prueba autorizado, no URLs privadas en el documento.
- [ ] Reproducir 3 veces cada ruta: Home→película; Serie→episodio 1→2; reintento tras fallo; volver al catálogo; rotación/background si el dispositivo lo permite. Capturar únicamente primera excepción fatal/ANR, `PlaybackException.errorCode`, causa encadenada, códec/MIME, memoria y cronología de sesiones. Redactar IDs, URLs firmadas, headers, PIN y DNI. No depender de `adb logcat -d` si se desconectó la app; recolectar durante la reproducción.
- [ ] Clasificar: **app crash** (stack trace con línea), **renderer failure** (error Media3), **buffering/red**, **ANR**, **OOM** o **solo emulador**. Abrir un caso de prueba de regresión para el primer caso confirmado. Si no se reproduce, conservar este plan y marcar la causa `NO VERIFICADA`; no aplicar correcciones especulativas a códecs/buffers.
- [ ] Ejecutar base específica al empezar implementación: `./gradlew :app:testStagingDebugUnitTest --tests '*PlayerViewModelTest' --tests '*PlayerControlStateTest' --tests '*TvPlayerConfigTest'`; `cd backend && go test ./internal/playback/... ./internal/catalog/...` solo si se tocará Go. Resumir resultados, sin logs completos. No hacer build del panel para este alcance.

**Salida:** ficha reproducible + traza redactada + test que falle por el defecto confirmado o justificación de por qué exige dispositivo real.

### Tarea 1 — Identidad de sesión, release y reintento idempotente (P0)

**Archivos:** `app/src/main/java/com/tecnocable/go/presentation/screens/player/PlayerViewModel.kt`, `PlayerScreen.kt`; `app/src/test/java/com/tecnocable/go/presentation/screens/player/PlayerViewModelTest.kt`; prueba instrumentada `PlayerScreenTest.kt` si necesita lifecycle real. Sin cambio de API.

- [ ] Añadir test: Ready con lease A → Retry publica Authorizing → dispose libera exactamente A; nueva autorización crea B → heartbeat usa B; doble dispose no libera B por accidente; `ON_STOP`+dispose no duplican release; reentrada tras URL caducada no deja A viva.
- [ ] Pasar el `playbackId` capturado por la instancia de `PlayerReady` a la operación de liberación, o mantener un registro explícito de lease activa en VM; elegir la forma más pequeña. No derivar el ID solo del `uiState.Ready` mutable. Evitar que `onRetry` pueda ejecutar dos autorizaciones simultáneas.
- [ ] Ligar efectos/estado local a una clave estable de sesión (`playbackId` más contenido/perfil si procede), no únicamente a la URL. Asegurar que la nueva autorización aplica nuevo `initialPositionMs`, subtítulos y expiración aunque la URL se repita.
- [ ] Hacer que `ON_STOP`/dispose limpien player, listener, superficie, heartbeat y lease una sola vez; al volver a STARTED pedir autorización nueva si la anterior fue liberada. Probar orden de callbacks y navegación rápida episodio→episodio.
- [ ] Validar con `:app:testStagingDebugUnitTest --tests '*PlayerViewModelTest'` y prueba instrumentada específica; comprobar en servidor que el número de leases vuelve al valor base al salir.

**Aceptación:** 10 ciclos abrir/reintentar/salir no elevan el número de streams activos; un lease nuevo nunca se cierra por un callback viejo.

### Tarea 2 — Progreso, fin y navegación de episodios

**Archivos:** `PlayerViewModel.kt`, `PlayerScreen.kt`, `TecnocableNavHost.kt` solo si se reproduce duplicación; `PlayerViewModelTest.kt`, `PlayerControlStateTest.kt`, `PlayerExitDetailsState.kt`/su test solo si la traza lo exige. Backend `backend/internal/playback/adapters/http/progress_handler.go` y `.../postgres/repository.go` únicamente si la prueba muestra fallo de contrato/aislamiento.

- [ ] Escribir pruebas de fallo de `saveProgress`: la marca local no avanza al fallar la red; pausa/salida permite reintento acotado; `profile_id`, tipo e ID de episodio/película no cambian durante una transición.
- [ ] Evitar doble finalización y doble navegación cuando coinciden `STATE_ENDED`, poll de 1 s, tarjeta “siguiente” y pulsación OK; la acción de salida debe ser exactamente una vez por sesión. Guardar completado antes de cambiar a siguiente episodio, con timeout razonable y salida utilizable si la red se demora.
- [ ] Para la transición 1→2, detener/liberar la sesión A antes de preparar B o demostrar mediante prueba que el orden actual no duplica decodificadores. No reescribir la navegación si `popUpTo` ya funciona.
- [ ] Pruebas: episodio 1 guarda progreso propio, episodio 2 inicia en su posición propia; película no hereda progreso; perfil B no recibe avance de A; fallo de progreso no bloquea Back; fin sin siguiente no navega. Ejecutar `:app:testStagingDebugUnitTest --tests '*PlayerViewModelTest'` y test UI de transición.

**Aceptación:** una acción de cambio produce una sola ruta/lease, sin salto de progreso ni congelamiento por red.

### Tarea 3 — Fuente VOD, compatibilidad y errores útiles

**Archivos Android condicionales:** `app/src/main/java/com/tecnocable/go/presentation/screens/player/TvPlayerConfig.kt`, `PlayerScreen.kt`, `app/src/main/java/com/tecnocable/go/data/remote/tv/RemotePlaybackRepository.kt`, `RemoteSeriesRepository.kt`, pruebas `TvPlayerConfigTest.kt`, `RemotePlaybackRepositoryTest.kt`, `RemoteSeriesRepositoryTest.kt`, `PlayerMediaItemTest.kt`.

**Archivos Go solo si la traza/fixture señala contrato u origen:** `backend/internal/playback/adapters/source/resolver.go`, `backend/internal/playback/adapters/postgres/repository.go`, `backend/internal/playback/application/service.go` y sus tests; `backend/internal/catalog/adapters/http/series_handler.go` si faltan campos obligatorios. No migración por defecto.

- [ ] Construir matriz de fixtures autorizadas: MP4 H.264/AAC, HLS VOD, MP4 con subtítulo WebVTT, episodio sin próximo, URL expirada, 401/403/404, servidor sin Range, formato/códec no soportado y AVI si hay datos reales. Comprobar `protocol` de Go, `streamType` Android y `toMediaItem`; nunca inferir compatibilidad por extensión solamente.
- [ ] Añadir pruebas de mapeo de contrato: JSON de episodio real/redactado con campos requeridos y opcionales; falta de `next` no debe bloquear reproducción; respuesta de playback con protocolo inesperado produce error controlado. No atrapar indiscriminadamente `Throwable` como “contenido no disponible” si oculta error de contrato.
- [ ] Si Media3 falla, clasificar `PlaybackException` por autorización vencida, HTTP/origen, red temporal, decodificador y formato. Reautorizar solo cuando la URL/lease caducó; limitar reintentos automáticos y ofrecer Reintentar/Volver. Mantener `playerRecoveryAction` de live. Mensajes sin URL ni detalles sensibles.
- [ ] Si se confirma AVI/códec no soportado, corregir la fuente/ingesta a un formato reproducible por la TV o validar el archivo al publicarlo; no prometer soporte universal ni añadir FFmpeg al cliente sin evaluar tamaño/licencia/dispositivos. Si falla solo el emulador, validar en TV física antes de cambiar configuración global.
- [ ] Ejecutar tests Android específicos y `go test ./internal/playback/... ./internal/catalog/...` si hubo cambio Go. Reproducir la misma fixture en el dispositivo que fallaba.

**Aceptación:** una fuente incompatible muestra error accionable y Back funciona; una fuente compatible reproduce audio/video sin crash y sin cambiar HLS live.

### Tarea 4 — Controles, D-pad, foco, subtítulos y anuncios

**Archivos:** `PlayerControlState.kt`, `PlayerScreen.kt`, `components/PlayerControlsOverlay.kt`, `components/PlayerOptionsSheet.kt`, `components/NextEpisodeCard.kt` solo si aplica; `app/src/androidTest/java/com/tecnocable/go/PlayerControlsOverlayTest.kt`, `PlayerOptionsSheetTest.kt`, `PlayerExitDetailsTest.kt`, `BottomBannerAdTest.kt`; tests unitarios de reducer.

- [ ] Testear tabla de controles de §4 en video pausado/reproduciendo, primer foco, Back encadenado, seek corto/largo, opciones sin pistas, siguiente episodio y error. Comprobar que OK sobre un botón enfocado activa solo ese botón, no también el root `onPreviewKeyEvent`.
- [ ] Corregir únicamente rutas que fallen: prioridad del sheet y del overlay frente al root, restauración de foco, estado auto-hide y acciones deshabilitadas cuando no hay duración/seek. Mantener aro/foco cyan y labels accesibles. La pista automática debe ser recuperable.
- [ ] Verificar que banner no toma foco, no tapa la línea de tiempo ni “siguiente episodio”, no se muestra en buffering/error y se limpia al cambiar contenido/perfil. Si los tests pasan, no tocar `BottomBannerAd`.
- [ ] Validar que `AspectRatioPlayerSurface` mantiene `RESIZE_MODE_FIT` y que el video no hace zoom. No mezclar arreglos de LATINA/live con esta tarea VOD.

**Aceptación:** se puede usar el player entero solo con control remoto, sin foco perdido ni pulsaciones dobles.

### Tarea 5 — Prueba de resistencia y puerta de producción

**Archivos:** preferir ampliar `PlayerScreenTest.kt`, `PlayerOptionsSheetTest.kt` y tests de VM existentes; crear un test instrumentado de lifecycle/episodios solo si el arnés actual no cubre secuencias reales. Sin cambio de producto salvo defectos encontrados.

- [ ] Matriz: emulador + al menos una Android TV física de recursos modestos; `stagingDebug` y build `prodRelease` configurada contra un entorno de prueba, sin publicar a clientes. Verificar API 23 si se soporta realmente; el código actual usa `ON_START`/`ON_STOP`, mientras la guía oficial recomienda `onResume`/`onPause` en API 23 para video cuando otras ventanas pueden superponerse. Ajustar solo si una prueba en API 23 lo demuestra. [Media3 lifecycle](https://developer.android.com/media/implement/playback-app).
- [ ] Soak test: 30 minutos por película y 3 episodios seguidos; pausar/reanudar 20 veces; 50 seeks; abrir/cerrar opciones 20 veces; mandar la app a background y volver 10 veces; alternar entre contenido con/sin subtítulos; incluir anuncio activo y sin anuncio. Registrar memoria, decoders, leases, dropped frames, rebuffer y errores, sin datos sensibles.
- [ ] Comprobar 0 crashes/ANR, 0 sesiones huérfanas, 0 URLs adultas sin permiso, progreso correcto por perfil, audio estable, FIT, heartbeat vigente, y que un canal HLS normal sigue funcionando. Criterio de rendimiento de salida: sin crecimiento sostenido de memoria/decoders entre ciclos y sin rebuffer adicional introducido por el cambio; establecer umbrales numéricos con la línea base del mismo dispositivo/red, no inventarlos aquí.
- [ ] Correr suites específicas afectadas, `git diff --check`, revisar diff y confirmar que no se tocaron `admin/`, Docker, migraciones ni `.env` salvo evidencia y aprobación. No ejecutar builds que reescriban `admin/dist`.

## 6. Archivos exactos previstos por prioridad

| Prioridad | Ruta | Razón |
| --- | --- | --- |
| P0 | `app/src/main/java/com/tecnocable/go/presentation/screens/player/PlayerViewModel.kt` | Lease, retry, progreso, fin y estado por sesión. |
| P0 | `app/src/main/java/com/tecnocable/go/presentation/screens/player/PlayerScreen.kt` | Lifecycle, efectos, keys, listeners, D-pad y overlays. |
| P0 | `app/src/test/java/com/tecnocable/go/presentation/screens/player/PlayerViewModelTest.kt` | Regresión de retry/release/progreso/episodios. |
| P1 | `app/src/main/java/com/tecnocable/go/presentation/screens/player/TvPlayerConfig.kt` y `.../components/AspectRatioPlayerSurface.kt` | Solo si traza apunta a decoder, source o superficie; FIT actual se conserva. |
| P1 | `app/src/main/java/com/tecnocable/go/data/remote/tv/RemotePlaybackRepository.kt`, `RemoteSeriesRepository.kt`, `TvDtos.kt` | Solo si fixture demuestra fallo de contrato/mapeo. |
| P1 | `app/src/main/java/com/tecnocable/go/presentation/screens/player/PlayerControlState.kt`, `.../components/PlayerControlsOverlay.kt`, `PlayerOptionsSheet.kt` | Fallos probados de D-pad/controles. |
| P1 | `app/src/androidTest/java/com/tecnocable/go/PlayerScreenTest.kt`, `PlayerControlsOverlayTest.kt`, `PlayerOptionsSheetTest.kt`, `PlayerMediaItemTest.kt` | Pruebas reales de foco, MediaItem y lifecycle. |
| Condicional | `app/src/main/java/com/tecnocable/go/presentation/navigation/TecnocableNavHost.kt` | Solo si se reproduce doble navegación/transición. |
| Condicional | `backend/internal/playback/application/service.go`, `backend/internal/playback/adapters/postgres/repository.go`, `backend/internal/playback/adapters/source/resolver.go`, `backend/internal/catalog/adapters/http/series_handler.go` y tests vecinos | Solo si falla autorización, fuente, protocolo o JSON del servidor. |

**Sin migraciones/endpoints previstos.** Si un problema real exige uno, documentar prueba fallida, contrato mínimo y compatibilidad antes de ampliar alcance. El panel web no necesita cambio de UI para estabilizar el player; solo se revisaría validación/publicación de archivos si la fuente concreta demuestra incompatibilidad.

## 7. Criterios finales de aceptación

- [ ] Crash original reproducido y clasificado con evidencia; test de regresión falla antes y pasa después, o se declara explícitamente **NO REPRODUCIBLE** con matriz de intentos.
- [ ] Película y episodio inician, pausan, hacen seek, reanudan y terminan; siguiente episodio navega una sola vez. Sin app crash, ANR ni pantalla verde/zoom introducidos.
- [ ] Cada reproducción crea y libera una sola sesión efectiva; retry/background/cambio de episodio no dejan leases ni decoders huérfanos.
- [ ] Progreso y Continue Watching quedan asociados al `profile_id` correcto; fallos de red no se disfrazan de guardado exitoso.
- [ ] D-pad, Play/Pause, ±10 s, scrubbing, velocidad, audio/subtítulos, opciones, Back, intro/créditos y siguiente episodio son utilizables con foco visible y sin acciones duplicadas.
- [ ] Error de fuente/permiso/códec muestra salida y reintento acotado; no filtra URL firmada, token, DNI o PIN en UI/logs.
- [ ] Anuncios no bloquean controles ni redimensionan video. Canal HLS, audio, heartbeat y control parental siguen operativos.
- [ ] Pruebas unitarias, instrumentadas y soak de la tarea 5 pasan en entorno de prueba; ninguna afirmación de “listo para producción” se basa solo en emulador.

## 8. Orden recomendado y decisión de avance

1. Tarea 0: obtener evidencia del crash de serie/película; si hay stack trace, corregir primero su causa exacta.
2. Tarea 1: cerrar fuga de lease/retry comprobada por inspección.
3. Tarea 2: progreso, fin y transición de episodios.
4. Tarea 3: fuentes VOD y errores, limitada por evidencia.
5. Tarea 4: controles D-pad, foco y overlays.
6. Tarea 5: resistencia y puerta de producción.

No iniciar la siguiente tarea con pruebas rojas de la anterior. La guía de depuración exige confirmar la causa antes de modificar buffers, códecs o arquitectura; la guía Compose TV motiva probar foco y D-pad en dispositivo. Esto evita que una “optimización” global oculte el crash real.

## 9. Avance de implementación (22 de septiembre de 2026)

- **Tarea 0, parcial:** se verificó el árbol de trabajo y se arrancó un emulador TV; no se obtuvo una traza del crash de un episodio real ni una reproducción autenticada. Los errores de `AndroidRuntime` filtrados tras abrir la app estaban vacíos. La causa del crash reportado permanece **NO VERIFICADA**.
- **Tarea 1, implementada y probada a nivel unitario:** el release conserva el `playbackId` de la sesión que lo originó; un reintento espera la liberación anterior antes de crear otra sesión; `PlayerReady` separa estado/efectos por identidad de sesión, aunque la URL sea igual. Pruebas rojas previas y verdes posteriores en `PlayerViewModelTest`.
- **Tarea 2, implementada parcialmente y probada:** se serializan y coalescen guardados de progreso, no se marca éxito ante fallo, hay timeout de 3 s para evitar salida bloqueada, se evita doble navegación y `onExit` espera liberación de lease antes de navegar. Se descartan miniaturas tardías de una autorización anterior. Pendiente medir transición decoder→decoder y progreso real de dos perfiles en TV física.
- **Tarea 3, sin cambios de formato/códec/backend:** el crash no se ha asociado a una fuente concreta. El esquema histórico permite `AVI`, pero la administración actual valida `HLS` o `MP4`; no se activó soporte universal ni se alteró el buffer sin un archivo fallido reproducible.
- **Tarea 4, pruebas existentes pasadas:** `PlayerScreenTest`, `PlayerControlsOverlayTest`, `PlayerOptionsSheetTest`, `PlayerExitDetailsTest`, `PlayerMediaItemTest` y `BottomBannerAdTest` en el emulador TV. No se cambió diseño ni mapping D-pad porque no apareció una falla en esas suites. Falta recorrido manual completo durante VOD real.
- **Tarea 5, parcial:** `:app:testStagingDebugUnitTest` pasó (236 pruebas), `:app:assembleProdRelease` pasó, y `git diff --check` no reportó errores. No se hizo soak de película de 30 minutos ni de tres episodios: hace falta una sesión de prueba y contenido identificable. No se publicó ni desplegó la build.

**Archivos de producto tocados en esta ejecución:** `PlayerScreen.kt` y `PlayerViewModel.kt`; se amplió `PlayerViewModelTest.kt`. No se modificaron Go, PostgreSQL, React, Docker ni `.env` para este trabajo. El árbol ya contenía cambios ajenos en esos y otros archivos, preservados.

**Condición para cerrar el objetivo original:** aportar el episodio/película que falla o una traza redactada y repetir la matriz de las tareas 0 y 5. Hasta entonces no afirmar que el crash reportado desapareció en producción.
