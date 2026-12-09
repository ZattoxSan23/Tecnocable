# Plan de diagnóstico y corrección: LATINA con reescalado y pantalla verde

**Fecha:** 2026-09-21  
**Alcance:** reproductor Android TV de canales HLS; no cambia backend, panel administrativo ni contratos API.  
**Estado:** diagnóstico realizado; implementación pendiente.

## 1. Resultado del diagnóstico

### Reescalado percibido como zoom — CONFIRMADO

Al reproducir LATINA, Media3 selecciona actualmente la variante HLS de **854×480**. `SurfaceFlinger` recibe el cuadro completo, sin recorte, y lo lleva a la superficie de **1920×1080**:

- `geomBufferSize=[0 0 854 480]`
- `sourceCrop=[0 0 854 480]`
- `displayFrame=[0 0 1920 1080]`
- transformación `SCALE`: aproximadamente `2.2482 × 2.2500`

El `RESIZE_MODE_FIT` actual sí conserva la relación 16:9, pero no impide ampliar una fuente de baja resolución. Por eso no hay un zoom por recorte; hay un reescalado de 2.25 veces que visualmente parece zoom y magnifica defectos de la señal.

La causa funcional es la combinación de:

1. selección ABR automática inicial en 480p;
2. reproducción a pantalla completa, que escala correctamente esa variante hasta 1080p;
3. la opción existente de calidad de video está oculta en contenido Live (`showMoreOptions=false`), por lo que no puede fijarse 720p/1080p con el control remoto.

### Pantalla verde — SOSPECHA FUERTE DEL EMULADOR, AÚN NO CONFIRMADA EN HARDWARE REAL

La señal maestra de LATINA ofrece variantes H.264/AAC estándar de 1920×1080, 1280×720, 854×480 y 426×240. Las variantes 480p y 1080p decodificaron individualmente con `ffmpeg` durante 15 segundos sin errores de video. El manifiesto actual no contiene discontinuidades activas.

El emulador que reproduce la señal usa:

- AVD `Television_1080p_2`, API 33 x86;
- `c2.goldfish.h264.decoder`;
- EGL de emulación y GPU `host`;
- composición de video mediante `SurfaceView`.

No se observó excepción fatal de MediaCodec ni rechazo en `media.metrics`. La hipótesis principal es un artefacto del decodificador Goldfish o de la composición de superficie durante inicio/cambio adaptativo de variante. No se debe implementar todavía un workaround global que degrade televisores reales.

## 2. Código implicado

- `app/src/main/java/com/tecnocable/go/presentation/screens/player/TvPlayerConfig.kt`
  - `TvPlayerConfig.createPlayer`
  - `DefaultBandwidthMeter`
  - `DefaultTrackSelector`
  - configuración HLS y adaptabilidad.
- `app/src/main/java/com/tecnocable/go/presentation/screens/player/PlayerChromeCapabilities.kt`
  - `PlayerContent.chromeCapabilities`
  - `secondaryActionsFor`
  - actualmente Live oculta `MoreOptions`.
- `app/src/main/java/com/tecnocable/go/presentation/screens/player/components/PlayerOptionsSheet.kt`
  - ya implementa `VideoQualityOptions` y overrides de track;
  - no requiere crear otro selector de calidad.
- `app/src/main/java/com/tecnocable/go/presentation/screens/player/components/AspectRatioPlayerSurface.kt`
  - usa `PlayerView` con `RESIZE_MODE_FIT` y `SurfaceView` por defecto.
- `app/src/main/java/com/tecnocable/go/presentation/screens/player/PlayerScreen.kt`
  - crea/libera el player y conecta listeners, superficie y controles.
- `app/src/test/java/com/tecnocable/go/presentation/screens/player/PlayerChromeCapabilitiesTest.kt`
- `app/src/test/java/com/tecnocable/go/presentation/screens/player/TvPlayerConfigTest.kt`
- `app/src/androidTest/java/com/tecnocable/go/PlayerOptionsSheetTest.kt`

## 3. Decisión técnica

La corrección debe dividirse en dos caminos independientes:

1. **Calidad/reescala:** permitir elegir calidad en Live y mejorar de forma medida la selección ABR inicial. No sustituir `FIT` por `ZOOM`; eso sí recortaría la imagen. Tampoco usar `FILL`, porque deformaría la relación de aspecto.
2. **Pantalla verde:** comprobar primero si es exclusiva del AVD API 33. Mantener `SurfaceView` en equipos reales, porque es el camino recomendado y más eficiente para video. Considerar `TextureView` solo como compatibilidad acotada si las pruebas demuestran que es indispensable.

No se recomienda “no ampliar” 480p: produciría una imagen de 854×480 centrada con grandes bordes negros. La solución de producto preferida es reproducir una variante HD cuando la red y el decodificador lo soporten y conservar Auto como fallback.

## 4. Fase A — Matriz A/B antes de cambiar comportamiento

**Objetivo:** aislar si el verde depende del stream, del cambio ABR o del AVD API 33.

### Pruebas

1. Reproducir LATINA durante 10 minutos en el AVD actual API 33.
2. Repetir en el AVD `Television_1080p` API 36 disponible.
3. Repetir en un Android TV/Google TV físico cuando esté disponible.
4. En cada entorno probar:
   - Auto;
   - variante fija 1080p;
   - variante fija 720p;
   - al menos un cambio manual 480p → 1080p.
5. Registrar solamente datos técnicos no sensibles:
   - resolución/bitrate seleccionados;
   - nombre del decoder;
   - cambios de track;
   - frames perdidos;
   - estado Media3 y error code;
   - aparición y duración del cuadro verde.

### Criterio de decisión

- Si el verde ocurre solo en API 33 Goldfish: actualizar el AVD de desarrollo y no alterar producción.
- Si ocurre al cambiar de variante en varios dispositivos: limitar adaptabilidad no seamless para Live y repetir.
- Si ocurre incluso con variante fija en hardware real: investigar codec/perfil de esa variante y superficie.
- Si no ocurre con calidad fija, pero sí en Auto: la corrección se concentra en transiciones ABR.

## 5. Fase B — Habilitar calidad de video en canales Live

**Objetivo:** dar una solución inmediata y verificable, reutilizando el selector ya existente y conservando D-pad.

### Prueba primero

Modificar `PlayerChromeCapabilitiesTest.kt`:

- reemplazar la expectativa “Live no tiene More Options” por “Live permite More Options”;
- esperar que `secondaryActionsFor(live)` incluya `AudioAndSubtitles` y `MoreOptions`;
- mantener ocultos velocidad, episodios, progreso y detalle de salida.

Extender `PlayerOptionsSheetTest.kt`:

- comprobar que Live muestra `player-options-section-MORE_OPTIONS`;
- comprobar que D-pad baja desde la pestaña de calidad a la primera opción;
- comprobar que Live sigue sin mostrar velocidad;
- con tracks HLS simulados o media de prueba local, verificar que seleccionar una resolución crea un override de video y que “Auto” lo elimina.

### Cambio mínimo

En `PlayerChromeCapabilities.kt`, establecer `showMoreOptions=true` para `LIVE_CHANNEL`. No duplicar `VideoQualityOptions` ni crear otra pantalla.

### Validación

```bash
./gradlew testStagingDebugUnitTest --tests '*PlayerChromeCapabilitiesTest'
./gradlew connectedStagingDebugAndroidTest -Pandroid.testInstrumentationRunnerArguments.class=com.tecnocable.go.PlayerOptionsSheetTest
```

Validación manual: abrir LATINA, controles → Más opciones → Calidad, elegir 1080p y comprobar foco cyan, navegación D-pad, audio y retorno al player.

## 6. Fase C — Observabilidad DEV/STAGING del reproductor

**Objetivo:** poder demostrar qué variante y decoder están activos cuando aparece el fallo, sin exponer URL de playback, token ni datos de cuenta.

### Archivos

- crear `app/src/main/java/com/tecnocable/go/presentation/screens/player/PlayerVideoDiagnostics.kt`;
- modificar `PlayerScreen.kt` para conectar y desconectar el listener con el ciclo del player;
- crear `app/src/test/java/com/tecnocable/go/presentation/screens/player/PlayerVideoDiagnosticsTest.kt`.

### Eventos permitidos

- `onTracksChanged`: ancho, alto, bitrate, MIME y codec;
- `onVideoSizeChanged`: tamaño realmente renderizado;
- decoder inicializado mediante `AnalyticsListener`;
- frames perdidos y error code;
- estimación de ancho de banda, redondeada.

Los mensajes deben compilarse o emitirse únicamente con `BuildConfig.DEBUG`; nunca incluir `playbackUrl`, headers, token ni PIN. El listener debe retirarse en `onDispose`/`releasePlayer`.

### Pruebas

- formateo de evento sin secretos;
- cambios de resolución generan una sola actualización útil;
- desconexión no conserva referencias al player.

## 7. Fase D — Política ABR inicial para Live, condicionada por resultados

**Objetivo:** evitar que una conexión estable de desarrollo arranque innecesariamente en 480p sin forzar HD cuando la red no alcanza.

### Prueba primero

Añadir a `TvPlayerConfigTest.kt` pruebas de una política pura, por ejemplo `liveInitialBitrateEstimate(streamType)`, que demuestre:

- HLS Live recibe una estimación inicial configurable suficiente para evaluar HD;
- VOD/progressive conserva la configuración actual;
- Auto sigue pudiendo bajar de calidad;
- no se usa `setForceHighestSupportedBitrate(true)` globalmente.

### Implementación propuesta

En `TvPlayerConfig.kt`:

1. reemplazar el singleton creado con valores por defecto por una instancia construida para el player Live con una estimación inicial medida;
2. compartir exactamente la misma instancia entre `DefaultHttpDataSource.Factory.setTransferListener(...)` y `ExoPlayer.Builder.setBandwidthMeter(...)`;
3. conservar el selector adaptativo y los límites del dispositivo;
4. no aplicar el cambio hasta que la Fase A compruebe que 720p/1080p es estable.

El valor inicial no debe elegirse a ciegas. La fuente requiere aproximadamente 2.20 Mbps para 720p y 2.60 Mbps para 1080p; se escogerá usando mediciones de startup y buffering. Si la red medida no sostiene HD, Auto debe bajar a 480p sin producir recorte.

### Validación

- 20 inicios en red local estable: registrar variante inicial y tiempo al primer frame;
- red limitada por debajo de 1 Mbps: debe bajar sin error;
- pérdida/reconexión: debe recuperar borde Live;
- no debe aumentar rebuffers respecto de la línea base.

## 8. Fase E — Corrección del verde según resultado A/B

### Caso 1: solo falla el AVD API 33

No modificar el reproductor de producción. Usar el AVD API 36 para validación de video y documentar API 33 Goldfish como entorno no confiable para evaluación visual H.264. Mantener API 33 para pruebas funcionales que no dependan de decodificación.

### Caso 2: falla durante cambios ABR en varios equipos

En `TvPlayerConfig.kt`, probar con TDD una política Live que desactive adaptación no seamless entre formatos incompatibles. Verificar que Media3 mantiene calidad o realiza el cambio con rebuffer controlado, sin verde. No tocar VOD.

### Caso 3: falla con variante fija en hardware real

Capturar un trace Perfetto y métricas MediaCodec alrededor del evento. Solo entonces evaluar:

- fallback a decoder alternativo mediante `DefaultRenderersFactory`;
- exclusión específica de un perfil/decoder defectuoso;
- fallback de superficie.

### Último recurso: `TextureView` acotado

Si una prueba A/B demuestra que `SurfaceView` es la causa en una familia concreta, introducir una política `PlayerSurfacePolicy` testeable y seleccionar `TextureView` solo para esa combinación conocida. No detectar “emulador” de forma genérica ni cambiar todos los televisores. El componente afectado sería `AspectRatioPlayerSurface.kt`; debe conservar relación de aspecto, fondo negro, detach del player y lifecycle actual.

## 9. Regresión y criterios de aceptación

### Automatizadas

```bash
./gradlew testStagingDebugUnitTest --tests '*PlayerChromeCapabilitiesTest' --tests '*TvPlayerConfigTest' --tests '*PlayerVideoDiagnosticsTest'
./gradlew connectedStagingDebugAndroidTest -Pandroid.testInstrumentationRunnerArguments.class=com.tecnocable.go.PlayerOptionsSheetTest
```

### Manuales TV-first

1. LATINA abre con audio y sin recorte.
2. En red estable selecciona 720p/1080p o permite fijarla con D-pad.
3. “Más opciones” es accesible en Live y devuelve el foco correctamente.
4. Auto puede bajar a 480p con red insuficiente sin deformar la imagen.
5. No aparece pantalla verde en AVD API 36 ni en equipo físico durante 10 minutos y dos cambios de calidad.
6. El AVD API 33 queda clasificado con evidencia: compatible o limitación conocida.
7. No se rompe HLS, audio, heartbeat, autorización de playback, Back ni navegación D-pad.
8. No se registran URL firmada, token, DNI, PIN ni headers.

## 10. Orden recomendado

1. Ejecutar matriz A/B de Fase A.
2. Implementar Fase B para hacer accesible el selector existente.
3. Añadir observabilidad acotada de Fase C.
4. Medir y, solo con resultados, aplicar política ABR de Fase D.
5. Elegir exactamente uno de los casos de Fase E.
6. Ejecutar regresión completa y prueba física.

No se recomienda aplicar simultáneamente cambios de ABR, decoder y superficie: impediría saber cuál corrige el verde y podría introducir regresiones innecesarias en televisores reales.
