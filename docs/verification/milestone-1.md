# Verificación de Milestone 1

Este registro distingue entre pruebas ejecutadas y artefactos que únicamente se compilaron.

## Base del proyecto

- `./gradlew :app:assembleMockDebug`: correcto.
- `./gradlew :app:testMockDebugUnitTest`: correcto.
- `./gradlew :app:assembleMockDebugAndroidTest`: correcto; el APK de pruebas instrumentadas compila.
- `TecnocableGoRootTest`: pendiente de ejecución en Android TV Emulator o hardware físico. No se considera ejecutado por compilar su APK.

Entorno validado: Android Gradle Plugin 9.2.1, Gradle 9.4.1, compile/target SDK 37 y flavor `mock`.

Este archivo se actualizará en el cierre del milestone con el resultado del flujo completo Splash → Login → Home → Player.
