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

## Conectar la API local

En el emulador, usa `stagingDebug` o `lanDebug`: ambas variantes apuntan por defecto a `http://10.0.2.2:8088/`, que Android resuelve hacia el equipo donde se ejecuta Docker.

Para una TV física, compila `lanDebug` indicando la IP LAN del equipo y conserva la barra final en la URL:

```bash
./gradlew :app:assembleLanDebug \
  -PTECNOCABLE_GO_LAN_API_BASE_URL=http://192.168.1.108:8088/
```

No uses `go.invalid` como URL de la API: es un host deliberadamente inexistente y provoca el mensaje de conexión y la imposibilidad de generar el QR.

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

## Guía para estudiar y mantener el proyecto

La [guía técnica de arquitectura y mantenimiento](docs/guia-tecnica-arquitectura-y-mantenimiento.md) explica el sistema actual de extremo a extremo: backend por dominio/aplicación/adaptadores, REST y SSE, PostgreSQL/Redis/MinIO, autenticación, reproductor Media3, límite de pantallas, audiencia, publicidad, panel web, Docker y el cambio entre emulador y TV física. Incluye un mapa para saber qué archivo modificar según cada tarea y una ruta de estudio progresiva.

El [mapa completo del proyecto](docs/mapa-completo-del-proyecto.md) enumera las carpetas del backend, panel web y los tres clientes TV, y sigue la comunicación HTTP, SSE y video entre ellos.

El [recorrido completo de un episodio](docs/recorrido-completo-de-un-episodio.md) explica el sistema con un único ejemplo: cargarlo en el panel, verlo en los tres clientes, autorizar la reproducción y guardar el progreso. También aclara el orden de construcción y los casos de uso.

La [evaluación inicial de capacidad](docs/estimacion-capacidad-10000-usuarios.md) y el [plan de escalado a 10 000 espectadores](tasks/plan.md) recogen las mediciones, los riesgos y las fases de trabajo.
