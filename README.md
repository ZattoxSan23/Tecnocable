# Tecnocable GO — Android TV

Cliente Android TV de Tecnocable GO. El recorrido principal incluye:

`Splash → Login → Home por categorías → Player HLS`

La aplicación depende de contratos de dominio. Las variantes actuales `staging`, `lan` y `prod` usan la API remota.

## Ejecutar la app en Android Studio

Requisitos:

- Android Studio con Android SDK 37 y Gradle JDK 25 (la versión fijada en `gradle/gradle-daemon-jvm.properties`).
- Android TV Emulator o dispositivo Android TV/Google TV.
- API local disponible en el puerto 8088 para iniciar sesión y cargar el contenido.

Abrir la carpeta raíz del proyecto, esperar la sincronización de Gradle, seleccionar la variante `stagingDebug` en **Build Variants**, elegir un emulador Android TV y ejecutar `app`. Desde terminal:

```bash
./gradlew :app:assembleStagingDebug
```

El APK queda en `app/build/outputs/apk/staging/debug/app-staging-debug.apk`.

La antigua variante `mockDebug` ya no está declarada en `app/build.gradle.kts`. Los archivos bajo `app/src/mock` no forman parte de las variantes actuales.

Credenciales de los datos mock antiguos (no aplican a `stagingDebug`):

- DNI: `12345678`
- Contraseña: `123456`

Estas credenciales y el stream público están aislados en `src/mock`; no son aptos para producción.

## Conectar la API local

En el emulador, usa `stagingDebug`: apunta por defecto a `http://10.0.2.2:8088/`, que Android resuelve hacia el equipo donde se ejecuta Docker. `lanDebug` apunta por defecto a `http://192.168.6.39:8088/`.

Para una TV física, compila `lanDebug` indicando la IP LAN del equipo y conserva la barra final en la URL:

```bash
./gradlew :app:assembleLanDebug \
  -PTECNOCABLE_GO_LAN_API_BASE_URL=http://192.168.1.108:8088/
```

No uses `go.invalid` como URL de la API: es un host deliberadamente inexistente y provoca el mensaje de conexión y la imposibilidad de generar el QR.

## Verificación

```bash
./gradlew :app:testStagingDebugUnitTest \
  :app:assembleStagingDebug \
  :app:assembleStagingDebugAndroidTest \
  :app:lintStagingDebug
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
