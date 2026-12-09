# Corrección del audio y proporción del reproductor Android TV

> Estado: planificación únicamente. No se modifica código de reproducción con este documento.

## Resumen de diagnóstico

Hay dos síntomas distintos y no deben corregirse como si compartieran causa.

1. **Reproductor agrandado/deformado — causa comprobada.**
   `PlayerReady` en
   `app/src/main/java/com/tecnocable/go/presentation/screens/player/PlayerScreen.kt`
   monta `androidx.media3.ui.compose.PlayerSurface` con `Modifier.fillMaxSize()`.
   La versión usada (`media3-ui-compose 1.11.0`) no expone una política de
   redimensionamiento (`FIT`, `ZOOM` o `CROP`). Por tanto, el reproductor no
   declara cómo conservar la relación de aspecto del video al llenar la pantalla.
   El resultado depende de la superficie/video y se percibe como imagen ampliada,
   recortada o estirada.

2. **Sin volumen — no se pudo atribuir a un mute de la aplicación.**
   La configuración primaria en
   `app/src/main/java/com/tecnocable/go/presentation/screens/player/TvPlayerConfig.kt`
   usa `PlayerAudioRole.PRIMARY`: audio habilitado, foco de audio habilitado y
   `volume = 1f`. El rol `SILENT_PREVIEW` solo se emplea por los previews de
   tarjetas de Inicio (`PosterPreviewPlayer.kt`), no por `PlayerScreen`.

   En el emulador, durante la reproducción, `logcat` mostró creación y decodificación
   de AAC a 48 kHz / 2 canales, y `dumpsys audio` mostró `STREAM_MUSIC` sin mute y
   con volumen 15. No apareció un error fatal del renderer de audio. La pantalla de
   opciones tampoco expone una acción para desactivar audio; solo permite elegir una
   pista o volver a `Automático`.

   **Pendiente de verificar con la señal que falla:** si el manifiesto ofrece una
   pista de audio seleccionable/compatible y cuál es la ruta de salida efectiva del
   emulador o TV. No se debe asumir que toda URL HLS contiene audio audible.

## Alcance y restricciones

- Solo Android TV: reproducción principal, selector de pistas y pruebas.
- No modificar backend, panel web, API, contratos de playback, HLS, Media3 ni
  heartbeat.
- Mantener D-pad, overlays, navegación atrás y reproducción de previews en silencio.
- La pantalla de video seguirá ocupando el contenedor completo; el contenido se
  mostrará con `FIT`, pudiendo dejar bandas para no cortar ni deformar imagen.
- No registrar URLs firmadas, tokens ni datos de sesión en diagnósticos.

## Archivos comprobados

| Archivo | Hallazgo |
| --- | --- |
| `app/src/main/java/com/tecnocable/go/presentation/screens/player/PlayerScreen.kt` | Crea el player principal con el rol predeterminado y renderiza `PlayerSurface(fillMaxSize())` sin política de aspecto. |
| `app/src/main/java/com/tecnocable/go/presentation/screens/player/TvPlayerConfig.kt` | El rol `PRIMARY` habilita audio/foco/volumen; `SILENT_PREVIEW` es explícitamente silencioso. |
| `app/src/main/java/com/tecnocable/go/presentation/screens/home/components/PosterPreviewPlayer.kt` | Usa `SILENT_PREVIEW`; no interviene en el player de detalle. |
| `app/src/main/java/com/tecnocable/go/presentation/screens/player/components/PlayerOptionsSheet.kt` | Muestra pistas de audio disponibles y permite restablecer `Automático`, sin acción de mutear audio. |
| `app/src/main/java/com/tecnocable/go/presentation/screens/player/components/TrackSelectionPanel.kt` | Implementa la misma semántica de selección de pista; verificar si aún está conectada a UI antes de modificarla. |
| `app/src/test/java/com/tecnocable/go/presentation/screens/player/TvPlayerConfigTest.kt` | Ya cubre estáticamente las políticas de audio PRIMARY/SILENT_PREVIEW. |
| `app/src/androidTest/java/com/tecnocable/go/PlayerOptionsSheetTest.kt` | Base existente para comprobar D-pad y opciones de audio. |

## Plan de implementación

### Tarea 1 — Reproducir y clasificar el problema de audio antes de tocar políticas

**Archivos a modificar:** ninguno inicialmente.

1. Reproducir una señal con audio conocido en la misma build y dispositivo donde
   ocurre el fallo.
2. Abrir **Opciones → Audio y subtítulos** con D-pad y comprobar si hay pistas de
   audio soportadas y cuál está seleccionada.
3. Recoger, durante el fallo, exclusivamente: estado del player, `volume`,
   `playWhenReady`, grupos de audio disponibles/seleccionados, `audioSessionId` y
   eventos `onPlayerError` / `onTracksChanged`. Omitir URL, cabeceras y tokens.
4. Comparar contra una señal de control que tenga AAC estéreo. Si la señal de
   control suena, el defecto es de catálogo/manifiesto/códec o de la señal concreta;
   no se modifica `TvPlayerConfig` globalmente.
5. Si ambas fallan y los grupos existen/están seleccionados, verificar la ruta de
   salida del dispositivo (TV/emulador/HDMI/Bluetooth) antes de cambiar el código.

**Criterio de salida:** una causa etiquetada como una de: `sin pista`, `pista no
soportada`, `selección inválida`, `ruta de audio`, `renderer` o `no reproducible`.
No cambiar idioma preferido, foco ni volumen basándose solo en el síntoma.

### Tarea 2 — Declarar un modo de presentación conservador para el video principal

**Archivos a modificar:**

- `app/src/main/java/com/tecnocable/go/presentation/screens/player/PlayerScreen.kt`
- `app/src/main/java/com/tecnocable/go/presentation/screens/player/components/AspectRatioPlayerSurface.kt` (nuevo, si no existe un componente equivalente al momento de implementar)
- `app/src/test/java/com/tecnocable/go/presentation/screens/player/PlayerSurfacePolicyTest.kt` (nuevo)

**Implementación:**

1. Crear un composable local, específico para reproducción principal, que encapsule
   `androidx.media3.ui.PlayerView` mediante `AndroidView`.
2. Configurar `PlayerView.useController = false` porque los controles Compose ya
   viven en `PlayerControlsOverlay`.
3. Configurar `PlayerView.resizeMode = AspectRatioFrameLayout.RESIZE_MODE_FIT`.
   No utilizar `ZOOM` ni `FILL`; ambos pueden recortar o deformar contenido.
4. Adjuntar y soltar el mismo `Player` de forma segura al actualizar o liberar la
   vista, sin cambiar el ciclo de vida que ya libera `ExoPlayer` en `PlayerScreen`.
5. Sustituir solo el `PlayerSurface` de reproducción principal en `PlayerReady`.
   No sustituir los `PlayerSurface` de previews, ya que tienen intención visual y
   de audio distinta.
6. Mantener `Modifier.fillMaxSize()` para la capa de video y para overlays. Las
   bandas generadas por FIT quedan detrás de controles/metadata y no afectan foco
   ni D-pad.

**Prueba primero:** añadir una prueba pura de la política de superficie que falle
si el modo deja de ser `FIT`; después implementar el componente hasta verla pasar.

### Tarea 3 — Endurecer observabilidad de audio sin filtrar información sensible

**Archivos a modificar solo si la Tarea 1 no clasifica el fallo:**

- `app/src/main/java/com/tecnocable/go/presentation/screens/player/PlayerScreen.kt`
- `app/src/main/java/com/tecnocable/go/presentation/screens/player/components/PlayerOptionsSheet.kt`
- `app/src/androidTest/java/com/tecnocable/go/PlayerOptionsSheetTest.kt`

**Implementación mínima:**

1. Conservar la sección actual de audio y hacer explícito su estado:
   `Sin pistas de audio disponibles`, `Pista automática` o etiqueta de la pista
   seleccionada. Ya existe el estado de lista vacía; revisar que se actualice tras
   `onTracksChanged` y que reciba foco correcto.
2. Añadir una acción de recuperación `Automático` solamente si la reproducción
   puede conservar una selección persistida inválida. Debe llamar a la función
   existente `clearOverride(..., C.TRACK_TYPE_AUDIO)`, nunca a `disableType`.
3. Agregar listener acotado de diagnóstico de eventos de pista y errores para builds
   de desarrollo, sin imprimir identificadores de cuenta, URL, token, cookies o PIN.
   No añadir telemetría remota hasta definir su política de privacidad.
4. No cambiar `PlayerAudioRole.PRIMARY`, `setPreferredAudioLanguages`, volumen o
   foco salvo que la Tarea 1 produzca evidencia reproducible.

**Alternativa si se confirma una pista incompatible:** corregir el manifiesto o
transcodificación de la fuente en catálogo/ingesta, no ocultar el fallo forzando
una pista inexistente desde Android.

### Tarea 4 — Validación de regresión TV-first

**Archivos de prueba a modificar:**

- `app/src/test/java/com/tecnocable/go/presentation/screens/player/TvPlayerConfigTest.kt`
- `app/src/test/java/com/tecnocable/go/presentation/screens/player/PlayerSurfacePolicyTest.kt`
- `app/src/androidTest/java/com/tecnocable/go/PlayerOptionsSheetTest.kt`
- `app/src/androidTest/java/com/tecnocable/go/PlayerScreenTest.kt` (solo si ya
  contiene el arnés reutilizable para el player)

1. Unitario: PRIMARY mantiene `handleAudioFocus=true`, audio habilitado y
   volumen `1f`; preview sigue siendo silencioso.
2. Unitario: el modo de superficie de reproducción principal resuelve a `FIT`.
3. Instrumentado: abrir Opciones con D-pad, entrar a Audio y subtítulos y verificar
   que `Automático` y pistas disponibles se pueden enfocar/seleccionar sin perder
   el foco cyan ni cerrar el player.
4. Manual/emulador: reproducir un HLS 16:9 y uno 4:3. Ambos deben respetar su
   proporción; en 4:3 se esperan bandas laterales, no zoom/crop.
5. Manual/dispositivo: reproducir una señal AAC conocida, cambiar entre pista
   manual y Automático, volver al contenido y confirmar audio continuo.
6. Regresión: reproducir canal normal, VOD, back, abrir/cerrar opciones, iniciar y
   cerrar preview de Inicio. Confirmar que solo previews permanecen silenciosos.

## Comandos de validación propuestos

Ejecutar después de cada tarea afectada, sin construir servicios no relacionados:

```bash
./gradlew :app:testStagingDebugUnitTest \
  --tests 'com.tecnocable.go.presentation.screens.player.TvPlayerConfigTest' \
  --tests 'com.tecnocable.go.presentation.screens.player.PlayerSurfacePolicyTest'

./gradlew :app:connectedStagingDebugAndroidTest \
  -Pandroid.testInstrumentationRunnerArguments.class=com.tecnocable.go.PlayerOptionsSheetTest
```

Para la verificación visual/audio, usar la misma AVD/TV física del reporte; una
prueba de UI por sí sola no puede certificar que el altavoz/HDMI emite sonido.

## Riesgos y mitigación

| Riesgo | Mitigación |
| --- | --- |
| `FIT` deja bandas que se interpreten como fallo | Documentarlo como comportamiento correcto para preservar proporción y validar con 4:3/16:9. |
| Adjuntar `PlayerView` duplica controles | Fijar `useController=false`; los controles actuales Compose permanecen como única UI. |
| Cambiar una preferencia de audio oculta un problema de señal | No cambiar política global sin clasificación de Tarea 1. |
| Logs de diagnóstico exponen URL firmada | Limitar el payload a estado, tipos y selección de pista; excluir URL/cabeceras/tokens. |
| Romper previews | No tocar `PosterPreviewPlayer` ni el rol `SILENT_PREVIEW`. |

## Criterios de aceptación

- El reproductor principal conserva proporción con material 16:9 y 4:3; no estira,
  corta ni aplica zoom involuntario.
- Los overlays, navegación D-pad, foco cyan, volver atrás, HLS, VOD, heartbeat y
  Media3 continúan funcionando.
- El player principal mantiene audio habilitado, foco de audio y volumen normal.
- El diagnóstico identifica, para una señal sin audio, si existe una pista
  soportada y seleccionada, sin filtrar información de sesión.
- Un problema de señal o ruta de dispositivo se reporta como tal, sin introducir
  una corrección global insegura.
- Los previews de Inicio siguen sin audio.

## Orden recomendado

1. Tarea 1 (clasificar audio con señal que falla).
2. Tarea 2 (corregir proporción confirmada).
3. Ejecutar pruebas unitarias e instrumentadas de Tarea 4 para la corrección visual.
4. Tarea 3 únicamente si la clasificación de audio muestra un defecto Android.
5. Validación manual final de Tarea 4.
