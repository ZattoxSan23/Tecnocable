# Verificación de Milestone 1

Este registro distingue entre pruebas ejecutadas y artefactos que únicamente se compilaron.

## Base del proyecto

- `./gradlew :app:testMockDebugUnitTest`: correcto.
- `./gradlew :app:assembleMockDebug`: correcto.
- `./gradlew :app:assembleMockDebugAndroidTest`: correcto; el APK de pruebas instrumentadas compila.
- `./gradlew :app:lintMockDebug`: correcto, sin errores.
- `TecnocableGoRootTest`: pendiente de ejecución en Android TV Emulator o hardware físico. No se considera ejecutado por compilar su APK.

Entorno validado: Android Gradle Plugin 9.2.1, Gradle 9.4.1, compile/target SDK 37 y flavor `mock`.

## Cierre del Milestone 1

- Flujo implementado: Splash → Login mock → Home por categorías → Player.
- Credenciales mock: DNI `12345678`, contraseña `123456`.
- Player: autorización mediante `PlaybackRepository`, Media3/ExoPlayer, HLS explícito, loading, error, retry, overlay y liberación en `ON_STOP`/salida.
- D-pad: navegación de login y carruseles, restauración de foco fuera de viewport, OK/Enter/NumPadEnter y Back mediante Navigation Compose.
- HLS público configurado: respondió HTTP 200 el 25 de agosto de 2026. Esta comprobación de disponibilidad no sustituye una reproducción real en Android TV.
- Revisión independiente final: 0 hallazgos Critical y 0 Important bloqueantes.

Artefactos:

- Aplicación: `app/build/outputs/apk/mock/debug/app-mock-debug.apk`.
- Pruebas instrumentadas: `app/build/outputs/apk/androidTest/mock/debug/app-mock-debug-androidTest.apk`.

Validación pendiente antes de considerar el milestone operativo en hardware: ejecutar el recorrido completo y confirmar reproducción, Back, foco y liberación del player en Android TV Emulator o TV físico. `adb`/emulador no está disponible en este entorno.

Seguimiento para API real: reautorizar playback al regresar a foreground cuando una URL firmada haya vencido según `PlaybackInfo.expiresAt`.
