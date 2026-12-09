# Tecnocable GO Android TV Milestone 1 Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development` or an equivalent task-by-task execution workflow. Steps use checkbox syntax for tracking.

**Goal:** Entregar una app Android TV compilable y ejecutable que complete Splash -> Login mock -> Home por categorías -> Player HLS, totalmente operable con D-pad, inspirada en las experiencias premium de Netflix y Emby para la navegación, la agilidad de televisión en vivo de CableGO, y un modelo de datos rico listo para IMDb.

**Architecture:** Un único módulo `app` con paquetes por capa. Presentation depende de casos de uso e interfaces de Domain; Data implementa esas interfaces; Hilt compone el grafo. El flavor `mock` contiene credenciales, datos y URL HLS de prueba para que esos valores no entren en futuros artefactos de producción.

**Tech Stack:** Kotlin, Gradle Kotlin DSL, Jetpack Compose, Compose for TV, Navigation Compose, MVVM, StateFlow, Coroutines, Hilt, Media3/ExoPlayer, DataStore y recursos locales.

## Global Constraints

- Solo Android TV/Google TV. No backend real, plataformas de Smart TV, móvil, DRM, transcoding ni infraestructura.
- Package: `com.tecnocable.go`.
- UI principal completamente Compose, sin layouts XML.
- Un único player activo y liberado al abandonar Player.
- La UI nunca conoce si un repositorio es mock o API.
- DNI mock `12345678`, contraseña mock `123456` y cualquier otra combinación inválida.
- PIN mock `1234` queda aislado en `src/mock` y no se usa en el recorrido del milestone.
- Ningún secreto, token, contraseña o PIN se registra ni persiste en logs del sistema (Logcat).
- El tema será oscuro, con azul celeste como acento principal para foco, acciones y selección; todos los colores vivirán en tokens centralizados.
- Versiones mínimas reales de Android TV y branding final siguen pendientes de Tecnocable. Para el milestone se propone `minSdk 23` por compatibilidad con las dependencias estables actuales; debe aprobarse como piso técnico provisional.

### Precedencia de ejecución de M1

- Las secciones sobre geo-blocking, blackouts, DRM, on-net, políticas legales e infraestructura son análisis futuros, no requisitos implementables de M1.
- La metadata del dominio será neutral respecto al proveedor. IMDb es referencia visual/funcional y nunca una dependencia o nombre contractual.
- M1 usa las diez categorías confirmadas: General, Nacionales, Deportes, Noticias, Películas, Series, Infantil, Documentales, Música y Adultos.
- El filtrado KIDS se simula en `MockChannelRepository`; Home y sus ViewModels reciben un catálogo ya autorizado.
- Ante cualquier contradicción posterior del documento, gobiernan `Global Constraints`, `Confirmed Business Rules` y esta sección.

---

## 1. Alineación de Experiencia de Usuario (UI/UX) y Fuentes de Datos

### 1.1 UI de Navegación (Inspiración Netflix & Emby)
*   **Filas Horizontales Estilo Netflix:** La pantalla de Home organizará los canales y categorías en filas horizontales de desplazamiento perezoso (`LazyRow`), permitiendo una exploración rápida y fluida que se siente familiar y moderna.
*   **Panel de Detalles en Foco Estilo Emby:** Al navegar entre las tarjetas de los canales, la parte superior de la pantalla de Home se actualizará dinámicamente mostrando el "Backdrop" (imagen de fondo estilizada del canal o programa actual), logo grande, título del programa en emisión, sinopsis y clasificación por edad, evitando tener que presionar OK para conocer qué se está transmitiendo (reducción de fricción de navegación).

### 1.2 Agilidad en TV en Vivo (Referencia CableGO)
*   **TV-First Directo:** La app debe priorizar el acceso inmediato al flujo de televisión en vivo. El cambio entre Home y Player debe ser instantáneo y sin retrasos de software. El Player se centrará en la agilidad de CableGO, permitiendo que al presionar OK se muestre el overlay de información y con un solo click se pueda reanudar o reintentar el stream.

### 1.3 Catálogo de Metadata Rico (Esquema IMDb)
*   Las fichas de contenido y canales incluirán metadatos ricos inspirados en IMDb: valoración con estrellas (ej. ⭐ 8.7), géneros, año de lanzamiento, reparto, director, duración precisa y sinopsis detallada. Los modelos están diseñados para consumir este nivel de detalle cuando se realice la integración con el backend de Tecnocable GO en el Milestone 2.

---

## 2. Análisis de Riesgos Legales y Cumplimiento Regulatorio

### 2.1 Restricciones Territoriales y Geo-blocking (Derechos de Distribución)
*   **Riesgo:** Los contratos de distribución de canales y VOD de Tecnocable suelen estar limitados a su territorio geográfico de operación. Distribuir estos contenidos fuera de estas fronteras viola los contratos de licencia y puede acarrear multas severas de los programadores.
*   **Solución:**
    1.  **Filtro en Play Store:** En producción, se limitará la distribución del APK en Google Play Console únicamente a los países autorizados.
    2.  **Geo-blocking por IP (Backend):** El endpoint `/playback` de Tecnocable GO API validará la IP pública del cliente antes de otorgar el `PlaybackInfo`. Si está fuera del rango, retornará `AppError.Unauthorized` (subtipo `Geoblocked`).
    3.  **Detección de red (On-Net):** Ciertos canales que exijan "reproducción en el hogar" requerirán que la IP del cliente pertenezca al ASN del sistema de cable de Tecnocable.

### 2.2 Derechos de Retransmisión OTT y Gestión de Blackouts
*   **Riesgo:** Los derechos de retransmisión por cable tradicional no otorgan automáticamente derechos para streaming por Internet (OTT). Ciertos eventos deportivos o películas pueden sufrir "blackouts" (bloqueos de señal) en la transmisión por streaming.
*   **Solución:**
    1.  **Auditoría de Derechos:** Tecnocable debe auditar sus contratos antes del lanzamiento en producción.
    2.  **Soporte de Blackouts en API:** Si un canal se encuentra en blackout, el backend responderá al solicitar reproducción con `AppError.ContentUnavailable` (subtipo `Blackout`). La UI de Android TV mostrará una placa informativa ("Este contenido no está disponible por streaming por derechos de autor") en lugar de un error de carga genérico.

### 2.3 Privacidad de Datos y Protección de Menores (COPPA / GDPR-K / Leyes Locales)
*   **Riesgo:** La recopilación de datos de comportamiento, historial de reproducción o perfiles de niños (KIDS) sin consentimiento parental es ilegal en la mayoría de las legislaciones de telecomunicaciones y privacidad.
*   **Solución:**
    1.  **No Tracking en Perfiles KIDS:** Los perfiles de tipo `KIDS` no enviarán telemetría de comportamiento ni recomendaciones personalizadas al backend.
    2.  **Sanitización de Logs en Android:** Se implementará una política estricta de "Cero Logs de PII". Ningún DNI, contraseña, token de sesión, PIN parental ni URL firmada de streaming se imprimirá en Logcat.
    3.  **Términos y Condiciones / Política de Privacidad:** El flujo de Login o Splash de producción incluirá la aceptación explícita de las políticas antes de acceder al servicio.

### 2.4 Clasificación de Contenido y Control Parental Obligatorio
*   **Riesgo:** La regulación de telecomunicaciones obliga a clasificar visualmente el contenido y restringir el acceso a material para adultos (+18) a menores de edad.
*   **Solución:**
    1.  **Filtrado por Backend:** El catálogo devuelto al perfil `KIDS` es pre-filtrado en el servidor.
    2.  **Validación de PIN:** El acceso a categorías o canales adultos en perfiles `ADULT` requiere un PIN validado en backend para obtener un `ParentalGrant` temporal.
    3.  **Etiquetas de Clasificación Visual:** Los modelos de datos (`Movie`, `Series`, `Channel`, `Program`) incluyen obligatoriamente el campo `ageRating`. Este se mostrará visualmente de forma prominente en la tarjeta de información (estilo Emby) y en los primeros 5 segundos de reproducción en el Player (estilo Netflix).

### 2.5 Protección contra Piratería (DRM y Tokenización de URLs)
*   **Riesgo:** Las URLs HLS en texto plano (.m3u8) sin protección pueden ser fácilmente extraídas y compartidas en listas IPTV piratas, saturando los servidores de streaming de Tecnocable y violando los contratos.
*   **Solución:**
    1.  **URLs de Reproducción Efímeras y Firmadas:** Las URLs de `PlaybackInfo` devueltas por el backend tendrán tokens de firma de corta duración y estarán vinculadas al IP y sesión del cliente.
    2.  **Soporte de DRM Widevine:** Aunque M1 usa HLS libre para pruebas, el reproductor Media3 se configurará listo para soportar Google Widevine DRM (L3 y L1) en cuanto se definan las llaves en producción.

---

## 3. Resoluciones y Precisiones Técnicas

### 3.1 Limitación de Archivos AVI en VOD
*   **Precisión:** El formato AVI es un contenedor antiguo que no es soportado de forma nativa por la mayoría de decodificadores Android TV ni por el reproductor ExoPlayer por defecto.
*   **Solución Contractual:** Se establece formalmente que **Android TV no reproducirá archivos AVI de forma nativa**. Tecnocable debe implementar un pipeline de **transcoding en el backend** para convertir cualquier archivo AVI/MP4 legado a flujos HLS (.m3u8) o MP4 optimizados para web (H.264/AAC), garantizando así compatibilidad, bajo consumo de batería y fluidez total.

### 3.2 Generación y Persistencia Segura de `deviceId`
*   **Precisión:** Para controlar la concurrencia en backend se requiere un identificador único por dispositivo (`deviceId`).
*   **Solución:** En el primer arranque, la aplicación generará un UUID aleatorio y lo persistirá de forma segura en `DataStore` (Preferences). Este ID será enviado en cada solicitud de reproducción como cabecera o parámetro.

### 3.3 Sanitización Estricta de Credenciales y Logs
*   **Precisión:** Ningún dato sensible debe filtrarse por consola.
*   **Solución:** Se creará un objeto de utilidad de logging `TecnoLog` que actúe como wrapper sobre `Log`. Este wrapper deshabilitará los logs de depuración en compilaciones de producción (`release`) y filtrará cualquier palabra clave como "token", "password", "pin", "dni" u "otp" en compilaciones de desarrollo.

---

## 4. Estructura de Archivos

```text
Tecnocable/
├── settings.gradle.kts
├── build.gradle.kts
├── gradle.properties
├── gradle/libs.versions.toml
├── app/
│   ├── build.gradle.kts
│   └── src/
│       ├── main/
│       │   ├── AndroidManifest.xml
│       │   ├── java/com/tecnocable/go/
│       │   │   ├── TecnocableGoApp.kt
│       │   │   ├── MainActivity.kt
│       │   │   ├── core/
│       │   │   │   ├── result/AppError.kt
│       │   │   │   ├── result/AppResult.kt
│       │   │   │   └── log/TecnoLog.kt
│       │   │   ├── domain/
│       │   │   │   ├── model/
│       │   │   │   ├── repository/
│       │   │   │   └── usecase/
│       │   │   ├── data/
│       │   │   │   └── local/PreferencesSessionStore.kt
│       │   │   ├── di/
│       │   │   │   ├── AppModule.kt
│       │   │   │   └── DispatcherModule.kt
│       │   │   └── presentation/
│       │   │       ├── navigation/
│       │   │       ├── components/
│       │   │       ├── screens/{splash,login,home,player}/
│       │   │       └── theme/
│       │   └── res/{drawable,drawable-nodpi,mipmap-anydpi-v26,values}/
│       ├── mock/
│       │   └── java/com/tecnocable/go/
│       │       ├── data/mock/
│       │       └── di/MockRepositoryModule.kt
│       ├── test/
│       └── androidTest/
└── docs/
```

---

## 5. Dependencias

Las versiones base para el proyecto están definidas en el catálogo de versiones Gradle:

| Dependencia | Uso | Versión M1 |
|---|---|---|
| Compose BOM | Runtime Compose | `2026.08.00` |
| `androidx.tv:tv-material` | Componentes optimizados para TV con foco nativo | `1.1.0` |
| `navigation-compose` | Grafo de navegación | `2.9.8` |
| `lifecycle-viewmodel-compose` | Ciclo de vida y ViewModels | Estables |
| Dagger Hilt | Inyección de dependencias | `2.57.1` |
| DataStore Preferences | Persistencia del estado de sesión y deviceId | `1.2.1` |
| Media3 ExoPlayer | Motor de reproducción HLS | `1.11.0` |
| Coil | Carga de imágenes locales y remotas | `3.5.0` |

---

## 6. Modelos de Datos

Todos los modelos se definen en Kotlin puro dentro de `domain.model`.

```kotlin
package com.tecnocable.go.domain.model

import java.time.Instant

data class User(val id: String, val displayName: String, val plan: Plan)
data class Profile(val id: String, val userId: String, val name: String, val type: ProfileType, val avatarKey: String?)
enum class ProfileType { ADULT, KIDS }

data class Plan(
    val id: String,
    val name: String,
    val maxConcurrentStreams: Int,
)

data class Category(
    val id: String,
    val name: String,
    val isAdult: Boolean,
    val requiresParentalUnlock: Boolean,
)

data class Channel(
    val id: String,
    val name: String,
    val logoKey: String,
    val categoryId: String,
    val isFavorite: Boolean,
    val isAdult: Boolean,
    val ageRating: String, // Cumplimiento Legal: Clasificación (ej: "+18", "ATP")
    val rating: Double,    // Alineación IMDb (ej: 8.5)
    val currentProgram: Program?,
)

data class Program(
    val id: String,
    val channelId: String,
    val title: String,
    val description: String?,
    val startTime: Instant,
    val endTime: Instant,
)

data class Movie(
    val id: String,
    val title: String,
    val description: String?,
    val posterUrl: String?,
    val backdropUrl: String?,
    val year: Int?,
    val durationSeconds: Long?,
    val ageRating: String, // Cumplimiento Legal
    val rating: Double,    // Alineación IMDb (ej: 8.7)
    val genres: List<String>,
    val cast: List<String>,
    val director: String?,
    val isAdult: Boolean,
)

sealed interface PlayableContent {
    data class LiveChannel(val channelId: String) : PlayableContent
}

sealed interface HomeItem {
    data class ChannelItem(val channel: Channel) : HomeItem
}

data class HomeSection(
    val id: String,
    val title: String,
    val items: List<HomeItem>,
)

data class PlaybackInfo(
    val playbackUrl: String,
    val expiresAt: Instant?,
    val streamType: StreamType,
    val isDrmProtected: Boolean = false, // Preparación DRM
    val licenseUrl: String? = null
)
enum class StreamType { HLS, PROGRESSIVE, UNKNOWN }

data class Session(val user: User, val activeProfileId: String?)
data class ParentalGrant(val expiresAt: Instant)
```

---

## 7. Resultado y Errores

```kotlin
package com.tecnocable.go.core.result

sealed interface AppResult<out T> {
    data class Success<T>(val value: T) : AppResult<T>
    data class Failure(val error: AppError) : AppResult<Nothing>
}

sealed interface AppError {
    data object InvalidCredentials : AppError
    data object NetworkUnavailable : AppError
    data object Unauthorized : AppError
    data object Geoblocked : AppError                      // Cumplimiento Legal: Fuera de territorio
    data object Blackout : AppError                        // Cumplimiento Legal: Bloqueo de transmisión
    data object CustomerInactive : AppError
    data object ContentUnavailable : AppError
    data object PlaybackFailed : AppError
    data object ConcurrentStreamLimit : AppError
    data object ParentalAuthorizationRequired : AppError   // Cumplimiento Legal: Bloqueo PIN
    data object ParentalPinInvalid : AppError
    data class Unknown(val cause: Throwable? = null) : AppError
}
```

---

## 8. Interfaces Repository y Casos de Uso

```kotlin
package com.tecnocable.go.domain.repository

import com.tecnocable.go.core.result.AppResult
import com.tecnocable.go.domain.model.*
import kotlinx.coroutines.flow.Flow

interface AuthRepository {
    fun observeSession(): Flow<Session?>
    suspend fun login(dni: String, password: String): AppResult<Session>
    suspend fun logout()
    suspend fun getDeviceId(): String // Retorna UUID único del dispositivo
}

interface ChannelRepository {
    suspend fun getChannels(profileId: String): AppResult<List<Channel>>
    suspend fun getCategories(profileId: String): AppResult<List<Category>>
    suspend fun getChannel(profileId: String, channelId: String): AppResult<Channel>
}

interface ProfileRepository {
    suspend fun getProfiles(): AppResult<List<Profile>>
    suspend fun getActiveProfile(): AppResult<Profile>
    suspend fun setActiveProfile(profileId: String): AppResult<Unit>
}

interface PlaybackRepository {
    suspend fun requestPlayback(content: PlayableContent, profileId: String, deviceId: String): AppResult<PlaybackInfo>
}

interface FavoritesRepository {
    fun observeFavoriteIds(profileId: String): Flow<Set<String>>
    suspend fun setFavorite(profileId: String, channelId: String, favorite: Boolean): AppResult<Unit>
}

interface ParentalRepository {
    suspend fun validatePin(profileId: String, pin: String): AppResult<ParentalGrant>
}
```

---

## 9. Plan de Implementación por Tareas (Milestone 1)

> **Flujo de Trabajo:** Cada tarea se realiza con TDD (Test-Driven Development), compilación de validación local y commit específico.

### Tarea 1: Scaffolding y Configuración Base de Android TV

**Entrega:** El proyecto compila limpiamente en `mockDebug`, corre en emulador Android TV y contiene la configuración base (Hilt, Coroutines, Gradle Wrapper) con soporte de orientación landscape y banner TV.

- [ ] **Paso 1:** Inicializar repositorio Git local y configurar `.gitignore` de Android estándar.
- [ ] **Paso 2:** Configurar `gradle/libs.versions.toml` con las versiones estables para Jetpack Compose, Compose for TV, Dagger Hilt y Media3.
- [ ] **Paso 3:** Configurar los archivos `build.gradle.kts` (raíz y `:app`) definiendo el flavor `mock` y el flavor de producción provisional `prod`. Configurar `minSdk = 23`.
- [ ] **Paso 4:** Crear la clase de aplicación `TecnocableGoApp` y `MainActivity` anotada con `@AndroidEntryPoint`. Configurar `AndroidManifest.xml` con los atributos TV requeridos (banner, leanback launcher, hardware touch false, orientación landscape).
- [ ] **Paso 5:** Escribir un smoke test instrumental que verifique que la app inicia sin crasheos en un entorno de TV.
- [ ] **Paso 6:** Ejecutar verificación local: `./gradlew :app:assembleMockDebug :app:testMockDebugUnitTest`.
- [ ] **Paso 7:** Realizar commit con mensaje descriptivo: `feat: initialize android tv project skeleton`.

### Tarea 2: Estructura del Dominio y Contratos de Datos

**Entrega:** Los modelos de dominio, resultados de error (incluyendo geo-blocking y blackouts) y firmas de repositorios compilan sin depender de frameworks externos (sin Compose ni dependencias Android UI).

- [ ] **Paso 1:** Escribir pruebas unitarias iniciales que validen el mapeo de `AppResult` y la normalización preliminar de entradas como el formato del DNI.
- [ ] **Paso 2:** Crear el paquete `com.tecnocable.go.core.result` con las interfaces `AppResult` y `AppError` detalladas en este plan.
- [ ] **Paso 3:** Crear el paquete `com.tecnocable.go.domain.model` con todas las clases de modelo Kotlin puro (User, Profile, Plan, Category, Channel, Program, PlaybackInfo, etc.) incluyendo los campos de valoración de IMDb y clasificaciones de edad.
- [ ] **Paso 4:** Crear las interfaces del paquete `com.tecnocable.go.domain.repository`.
- [ ] **Paso 5:** Crear la utilidad de logging sanitizada `TecnoLog` dentro de `com.tecnocable.go.core.log` que garantice la no filtración de datos sensibles en producción.
- [ ] **Paso 6:** Ejecutar tests unitarios para verificar consistencia.
- [ ] **Paso 7:** Realizar commit con mensaje descriptivo: `feat: add core domain models and repository contracts`.

### Tarea 3: Implementación de Repositorios Mock y Persistencia DataStore

**Entrega:** Implementaciones robustas en `src/mock` que proveen datos mock realistas con ricas valoraciones y sinopsis al estilo IMDb (20-30 canales, varias categorías, un canal de prueba HLS reproducible). Simulación de autenticación exitosa/fallida, filtrado de contenido KIDS/Adult real a nivel de repositorio y persistencia del estado de sesión y generación de `deviceId` único en `PreferencesSessionStore`.

- [ ] **Paso 1:** Escribir tests unitarios que verifiquen el comportamiento de los mocks (que un perfil KIDS no reciba canales adultos, validación correcta del PIN parental `1234`, login mock para DNI `12345678` y contraseña `123456`).
- [ ] **Paso 2:** Implementar `PreferencesSessionStore` usando AndroidX DataStore para persistir el marcador de sesión y generar un UUID aleatorio persistente como `deviceId`.
- [ ] **Paso 3:** Implementar `MockAuthRepository`, `MockChannelRepository` (con 25 canales con metadata tipo IMDb y 8 categorías), `MockProfileRepository`, `MockPlaybackRepository` y `MockParentalRepository`.
- [ ] **Paso 4:** Configurar `MockRepositoryModule` en Hilt dentro de `src/mock` para proveer estas implementaciones simuladas.
- [ ] **Paso 5:** Ejecutar pruebas unitarias para garantizar el correcto aislamiento y comportamiento de los mocks.
- [ ] **Paso 6:** Realizar commit con mensaje descriptivo: `feat: implement mock repositories and session store`.

### Tarea 4: Infraestructura de Navegación y Pantalla de Splash

**Entrega:** Flujo de navegación inicial Splash -> Login o Home, removiendo Splash del back stack. Operable con D-pad.

- [ ] **Paso 1:** Crear `DESIGN.md` y definir `TecnocableTheme` optimizado para TV: fondos azul noche/neutros, azul celeste para foco/acciones/selección, tipografía legible, escalas claras, contraste verificable y cero colores hardcodeados en pantallas.
- [ ] **Paso 2:** Configurar Navigation Compose con las rutas fuertemente tipadas o seguras para Splash, Login, Home y Player.
- [ ] **Paso 3:** Implementar `SplashViewModel` que verifique el estado de sesión y emita el estado de navegación de forma inmediata.
- [ ] **Paso 4:** Implementar `SplashScreen` básica que renderice el logo corporativo e inicie la redirección correspondiente.
- [ ] **Paso 5:** Escribir pruebas de navegación instrumental simulando pulsaciones para garantizar que no hay navegación cíclica ni Splash queda en el back stack.
- [ ] **Paso 6:** Realizar commit con mensaje descriptivo: `feat: establish navigation foundation and splash screen`.

### Tarea 5: Pantalla de Login TV-First

**Entrega:** Interfaz de login operable con D-pad. Soporte exclusivo de DNI `12345678` y clave `123456`. Visualización clara de estados de carga, campos de texto interactivos de TV, control del teclado en pantalla y gestión de errores sin revelar secretos.

- [ ] **Paso 1:** Escribir pruebas en `LoginViewModelTest` para asegurar transiciones correctas de estados (Idle, Loading, Success, InvalidCredentials).
- [ ] **Paso 2:** Diseñar la pantalla de Login con dos campos (`BasicTextField` enfocables y personalizados) para DNI y contraseña, y un botón "Iniciar Sesión" TV Material.
- [ ] **Paso 3:** Configurar el orden de navegación por foco (D-pad abajo: DNI -> Password -> Botón) y el comportamiento del botón Back para ocultar teclado o salir.
- [ ] **Paso 4:** Implementar manejo visual del foco (borde de alto contraste, cambio tonal, incremento sutil de escala 1.04 sin alterar layout).
- [ ] **Paso 5:** Realizar pruebas instrumentadas con D-pad simulando navegación e inicio de sesión.
- [ ] **Paso 6:** Realizar commit con mensaje descriptivo: `feat: implement d-pad friendly authentication screen`.

### Tarea 6: Catálogo de Canales en Home (Carruseles Netflix y Panel Emby)

**Entrega:** Pantalla de Home mostrando filas horizontales de canales al estilo Netflix procedentes de los repositorios mock, con una zona superior de información de canal/programa en foco al estilo Emby (backdrop, sinopsis, clasificación, rating IMDb). Soporta navegación con D-pad, escalado de tarjetas al enfocarse y guarda/restaura correctamente el foco al volver del reproductor.

- [ ] **Paso 1:** Escribir pruebas unitarias sobre `HomeViewModel` que validen la composición de secciones a partir de un catálogo ya autorizado; el filtrado KIDS pertenece al repositorio mock/backend.
- [ ] **Paso 2:** Diseñar la pantalla con un panel de información en foco (superior) que consuma el canal enfocado actualmente, renderizando dinámicamente backdrop, logo, programa actual, descripción, rating IMDb y ageRating.
- [ ] **Paso 3:** Diseñar componentes `ChannelCard` y `CategoryRow` usando Compose Foundation `LazyRow`/`LazyColumn` (no Leanback, no TvLazyRow deprecado) con claves estables (`key`).
- [ ] **Paso 4:** Añadir escala `1.04` animada (150ms) y bordes contrastados cuando una tarjeta obtiene el foco, actualizando inmediatamente el estado del canal en foco para el panel Emby superior.
- [ ] **Paso 5:** Implementar persistencia de foco usando `SavedStateHandle` y un mecanismo de restauración de foco (`focusedChannelId`) para que al volver de la reproducción, el foco retorne exactamente al mismo canal.
- [ ] **Paso 6:** Ejecutar pruebas de interfaz de usuario con D-pad navegando horizontal y verticalmente.
- [ ] **Paso 7:** Realizar commit con mensaje descriptivo: `feat: implement home screen with netflix rows and emby detail panel`.

### Tarea 8: Reproductor de Streaming Media3 HLS (Agilidad CableGO)

**Entrega:** Selección de un canal en Home navega a Player pasándole el `channelId`. Player solicita autorización efímera de reproducción (`requestPlayback`), inicializa un único `ExoPlayer` con el flujo HLS mockeado, renderiza mediante `PlayerSurface` Compose y despliega un overlay con la información del canal, clasificación por edad visual obligatoria, estados de buffering, errores y botón Reintentar, ofreciendo la agilidad instantánea de CableGO. Libera completamente el reproductor al salir.

- [ ] **Paso 1:** Escribir pruebas unitarias para `PlayerViewModel` verificando los estados (Authorizing, Ready, Denied, Error) ante respuestas exitosas y de fallo legal/técnico de playback.
- [ ] **Paso 2:** Crear la pantalla `PlayerScreen` que instancie de forma segura y única el `ExoPlayer` de Media3 asociado a un `SurfaceView` Compose.
- [ ] **Paso 3:** Diseñar el overlay de controles para TV: botón Play/Pause grande, barra de progreso sutil, nombre del canal, programa actual y **etiqueta visual prominente de clasificación legal de edad** (`ageRating`) junto al rating IMDb.
- [ ] **Paso 4:** Implementar la lógica del ciclo de vida de Android para pausar y liberar (`release()`) el reproductor inmediatamente al entrar en segundo plano o al presionar Back (salida de la pantalla).
- [ ] **Paso 5:** Implementar estados de buffering persistentes y control de fallas con pantalla de reintento.
- [ ] **Paso 6:** Probar manualmente con la URL de transmisión HLS pública configurada en el gradle del flavor mock.
- [ ] **Paso 7:** Realizar commit con mensaje descriptivo: `feat: integrate media3 hls player with fast cablego zapping experience`.

### Tarea 9: Cierre de Milestone 1 y Documentación de Validación

**Entrega:** Ejecución completa de tests, análisis estático (lint), build final y documentación detallada en `README.md` del proceso de pruebas para validación por parte de Tecnocable.

- [ ] **Paso 1:** Ejecutar suite completa de tests locales e instrumentales y corregir advertencias.
- [ ] **Paso 2:** Correr herramientas de linteo (`./gradlew lint` o `ktlintCheck`) para asegurar calidad e higiene de código.
- [ ] **Paso 3:** Documentar exhaustivamente en `README.md` las credenciales mock de acceso, el PIN mock parental, cómo configurar la URL HLS alternativa por Gradle, comandos de construcción y la matriz de viabilidad legal resuelta.
- [ ] **Paso 4:** Realizar commit final del milestone: `docs: complete milestone 1 validation documentation`.

---

## 10. Criterios de Aceptación para el Milestone 1

1.  El proyecto abre y compila sin errores (`./gradlew assembleMockDebug`) desde un entorno limpio.
2.  La aplicación se despliega como app de Android TV, requiriendo y respondiendo a comandos de D-pad únicamente (totalmente utilizable sin touch).
3.  El flujo Splash es instantáneo.
4.  La pantalla de login valida exitosamente y de manera asíncrona las credenciales mock de prueba.
5.  La pantalla de Home agrupa los canales por categorías en carruseles tipo Netflix y despliega un panel de información en foco estilo Emby con backdrop, nombres, sinopsis, edad y puntuación IMDb. El catálogo se filtra si el perfil activo es KIDS.
6.  La navegación entre tarjetas de canales es fluida, con una indicación visual de foco clara, e indexa la posición para recuperar el foco exacto tras volver de reproducción.
7.  El Player inicia la transmisión HLS de forma fluida y rápida (al estilo CableGO), muestra el overlay con la clasificación por edad (`ageRating`) en primer plano, maneja transiciones de buffering/error y libera el 100% de la memoria al volver atrás.
8.  Los logs se encuentran sanitizados frente a credenciales, contraseñas, PIN y tokens.
9.  Se provee documentación detallada en el `README.md` del proyecto con pasos claros de reproducción y pruebas.
