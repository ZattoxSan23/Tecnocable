# Verificación del reproductor premium TV

## Evidencia automatizada

- Android: `./gradlew :app:testStagingDebugUnitTest :app:assembleStagingDebug` pasó el 2026-09-07.
- Android tests: `./gradlew :app:assembleStagingDebugAndroidTest` pasó el 2026-09-07.
- Backend: `GOCACHE=/tmp/tcgo-go-cache go test ./...` pasó el 2026-09-07.
- APK: `app/build/outputs/apk/staging/debug/app-staging-debug.apk`.

## Flujo cubierto por pruebas

- Metadata de edad, avisos y capacidades sin valores inventados.
- Metadata temporal y controles: `Up`, scrub, auto-ocultamiento y reglas de `Back`.
- `Back` con controles los oculta; sin controles abre ficha; desde la ficha reanuda o sale.
- La ficha elige `Continuar episodio` solo entre los 30 segundos y el 90% del runtime.
- Similares se filtran por API, excluyen la serie actual y aceptan una lista vacía.

## Validación manual TV pendiente

Antes de publicar, validar en un emulador o dispositivo Android TV 1920x1080: foco inicial en la acción principal, navegación D-pad entre controles, transición de carga giratoria, metadata de 4 segundos y contraste de los estados de foco.
