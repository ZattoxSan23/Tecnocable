# Tecnocable GO — Android TV

Cliente Android TV de Tecnocable GO. El Milestone 1 implementa el recorrido TV-first:

`Splash → Login mock → Home por categorías → Player HLS`

La aplicación depende de contratos de dominio; el flavor `mock` aporta las implementaciones locales. Ninguna pantalla conoce el futuro sistema PHP, bases de datos ni URLs internas de Tecnocable.

## Ejecutar el flavor mock

Requisitos:

- Android Studio con Android SDK 37.
- Android TV Emulator o dispositivo Android TV/Google TV.
- Conexión a Internet para el HLS público de prueba.

Desde Android Studio, seleccionar la variante `mockDebug` y ejecutar `app`. Desde terminal:

```bash
./gradlew :app:assembleMockDebug
```

El APK queda en `app/build/outputs/apk/mock/debug/app-mock-debug.apk`.

Credenciales exclusivas del mock:

- DNI: `12345678`
- Contraseña: `123456`

Estas credenciales y el stream público están aislados en `src/mock`; no son aptos para producción.

## Verificación

```bash
./gradlew :app:testMockDebugUnitTest \
  :app:assembleMockDebug \
  :app:assembleMockDebugAndroidTest \
  :app:lintMockDebug
```

Compilar el APK instrumentado no equivale a ejecutar sus pruebas. El recorrido completo debe validarse con D-pad, OK y Back en un Android TV Emulator o hardware real.

## Límites actuales

Este milestone no implementa backend, VOD, EPG completo, DRM, perfiles parentales, concurrencia real ni plataformas Tizen/webOS. Los contratos futuros están documentados sin ampliar el alcance de la primera entrega.

Pendiente de especificación de Tecnocable: versión mínima definitiva, muestras reales de streaming/codecs/bitrate, contrato API PHP, EPG, límites comerciales, DRM y validación AVI en hardware objetivo.

Consulta [PRODUCT.md](PRODUCT.md), [DESIGN.md](DESIGN.md) y [el registro de verificación](docs/verification/milestone-1.md) para decisiones y estado comprobado.
