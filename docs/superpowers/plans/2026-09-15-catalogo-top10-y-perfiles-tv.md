# Catálogo TV, Top 10 y gestión de perfiles Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Corregir la expansión de tarjetas en TV, presentar un hero cinematográfico al entrar en Inicio, Películas y Series, añadir un Top 10 de películas basado en vistas cualificadas por perfil y permitir crear/configurar perfiles y control parental íntegramente desde el televisor.

**Architecture:** El catálogo conserva sus rails `LazyRow`, pero el ítem enfocado pasa a reservar su ancho ampliado dentro de la fila, de modo que los siguientes ítems se desplacen en vez de quedar cubiertos. El backend será la fuente de verdad para perfiles, límites de edad, PIN parental, grants efímeros y estadísticas de vistas. Android consumirá esos contratos mediante repositorios remotos, y aislará la UI de perfiles, hero y Top 10 en ViewModels y composables específicos.

**Tech Stack:** Kotlin, Jetpack Compose for TV, Hilt, Retrofit, kotlinx.serialization, Media3; Go, `net/http`, PostgreSQL/pgx, Redis, Argon2id y Goose migrations.

## Global Constraints

- No mezclar ni borrar los cambios no relacionados ya presentes en el worktree.
- Preservar el control por D-pad, claves estables de `LazyRow`, restauración de foco y el soporte de `ANIMATOR_DURATION_SCALE = 0`.
- La tarjeta enfocada debe ampliar su slot de layout. No puede dibujar una capa horizontal por encima de la tarjeta siguiente.
- El hero usa arte existente de backdrop y un título tipográfico. No inventar ni descargar logos de títulos sin una licencia/asset explícito.
- El Top 10 se calcula con vistas cualificadas únicas por par `(perfil, película)`, nunca con pulsaciones de Play ni con heartbeats. Una reproducción repetida del mismo perfil no aumenta el contador.
- Una vista de película se cualifica al alcanzar `min(120 segundos, 10% de su duración)`. El servidor decide, no el cliente.
- El endpoint público de Top 10 expone puesto y contador agregado, nunca IDs de perfiles ni historiales individuales.
- El límite inicial de perfiles por cuenta es **5**. Se valida en servidor y se refleja en la UI; si producto cambia esa regla, se modifica una sola constante de dominio y su prueba.
- El PIN es de cuenta, tiene exactamente cuatro dígitos, se almacena solo como hash Argon2id y nunca se registra, devuelve o persiste en Android. Los grants son opacos, duran 15 minutos y viven solo en memoria/Redis.
- Un perfil Kids se crea con límite `7`; un perfil Adult con `18`. Los límites editables son `0`, `7`, `13`, `16` y `18`.
- El filtrado por madurez se aplica tanto al catálogo como a la autorización de reproducción. Ocultar una tarjeta no sustituye la validación del servidor.

---

## Diagnóstico confirmado y decisiones de producto

| Hallazgo | Evidencia actual | Decisión del plan |
| --- | --- | --- |
| Una tarjeta ampliada tapa la siguiente. | `CenteredCarouselItem` reserva `width(cardWidth)`, mientras `ChannelPosterCard` crea una capa `requiredSize(expandedWidth, cardHeight)` con `zIndex(3f)`. El test `posterExpandsWithoutMovingItsNeighborAndCollapsesOnDpad` incluso codifica el comportamiento inverso al solicitado. | El slot del ítem enfocado cambia de `restingWidth` a `expandedWidth`; el póster queda anclado dentro de ese slot y los siguientes ítems se desplazan. Se actualiza el test para exigir el desplazamiento, no el solapamiento. |
| Ya hay hero, pero no representa una entrada de sección tipo Netflix de forma determinista. | `HomeScreen` siempre añade `HeroSection`, pero `HomeViewModel` toma como hero el último foco o el primer rail, y el `LazyColumn` no vuelve al inicio al cambiar de pestaña. | Se modelan candidatos hero por pestaña, se reinicia el scroll al elegir Inicio/Películas/Series y se presenta un hero full-bleed con título display, metadata y acciones. |
| No existe Top 10. | `playback_progress` guarda posición y completado; `ProgressService.SaveProgress` no genera una vista ni hay ruta de ranking. | Una transacción registra la primera vista cualificada por perfil, incrementa una estadística agregada y expone las diez películas publicadas permitidas para el perfil. |
| Los perfiles no se pueden administrar desde TV. | `ProfileRepository` solo tiene `getProfiles`, `getActiveProfile` y `setActiveProfile`; el handler Go solo hace `GET /v1/profiles`. | Se añaden creación y edición de perfil, límites de madurez, PIN y grants con rutas autenticadas, repositorios remotos y una pantalla TV de gestión. |
| El control parental remoto no está terminado. | Android inyecta `UnavailableParentalRepository`; la API crea `playbackService` con `parental.DenyAll{}`. | Se implementa un servicio parental real, un almacén Redis de grants y se hace que player y gestión usen el mismo grant efímero. |

### Contratos que se introducirán

```text
POST /v1/profiles
{ "name": "Ana", "type": "KIDS", "avatar_key": "cyan", "maturity_level": 7 }
  -> 201 ProfileResponse

PATCH /v1/profiles/{profile_id}
{ "name": "Ana", "avatar_key": "cyan", "maturity_level": 13 }
  -> 200 ProfileResponse

PUT /v1/parental/pin
{ "current_pin": "1234", "new_pin": "5678" }
  -> 204

POST /v1/parental/grants
{ "pin": "5678" }
  -> 201 { "token": "M0RZQ0VGTndZd2NtRjJZV3hwWkY5bmNtRnVkQT09", "expires_at": "2026-09-15T18:15:00Z" }

GET /v1/movies/top?limit=10
X-Profile-ID: <owned UUID>
  -> { "items": [{ "rank": 1, "view_count": 42, "id": "9c2c61c8-77a4-4d8f-85f5-6f4fd1b2e660", "title": "Película ejemplo" }] }
```

`current_pin` es obligatorio al reemplazar un PIN existente y se omite solo en la primera configuración de una cuenta autenticada. Las mutaciones de perfil exigen `X-Parental-Grant`; si no hay PIN aún, la UI debe llevar primero al flujo de creación de PIN y después pedir un grant.

El modelo de datos de Android queda así:

```kotlin
data class Profile(
    val id: String,
    val userId: String,
    val name: String,
    val type: ProfileType,
    val avatarKey: String,
    val maturityLevel: MaturityLevel,
)

enum class MaturityLevel(val apiValue: Int) {
    ALL(0), SEVEN(7), THIRTEEN(13), SIXTEEN(16), ADULT(18)
}

data class RankedMovie(
    val rank: Int,
    val viewCount: Long,
    val movie: Movie,
)
```

---

## File Structure

| Ruta | Responsabilidad |
| --- | --- |
| `app/src/main/java/com/tecnocable/go/presentation/screens/home/components/CenteredHorizontalPager.kt` | Reserva de layout enfocada en rails de películas y series. |
| `app/src/main/java/com/tecnocable/go/presentation/screens/home/components/ChannelPosterCard.kt` | Render del póster/preview en el slot que el rail asigna, sin capa desbordada. |
| `app/src/main/java/com/tecnocable/go/presentation/screens/home/components/HeroSection.kt` | Hero full-bleed de entrada, título display y acciones TV. |
| `app/src/main/java/com/tecnocable/go/presentation/screens/home/components/TopTenRail.kt` | Rail visual Top 10 con puesto, tarjeta y semántica. |
| `app/src/main/java/com/tecnocable/go/presentation/screens/home/HomeViewModel.kt` | Candidatos hero por pestaña, carga Top 10 y estado de catálogo. |
| `app/src/main/java/com/tecnocable/go/presentation/screens/home/HomeScreen.kt` | Scroll al hero al cambiar de sección y composición de Top 10. |
| `app/src/main/java/com/tecnocable/go/domain/model/{Profile,MaturityLevel,RankedMovie}.kt` | Contratos de dominio Android. |
| `app/src/main/java/com/tecnocable/go/domain/repository/{ProfileManagementRepository,TopMoviesRepository,ParentalRepository}.kt` | Puertos para gestión, ranking y autorización parental. |
| `app/src/main/java/com/tecnocable/go/data/remote/tv/{TecnocableGoTvApi,TvRemoteDataSource,TvDtos}.kt` | DTOs y llamadas HTTP protegidas. |
| `app/src/main/java/com/tecnocable/go/data/remote/tv/{RemoteProfileManagementRepository,RemoteTopMoviesRepository,RemoteParentalRepository,InMemoryParentalGrantStore}.kt` | Adaptadores remotos y custodia volátil del grant. |
| `app/src/main/java/com/tecnocable/go/presentation/screens/profiles/{ProfileManagementScreen,ProfileManagementViewModel,ParentalPinPad}.kt` | Creación/edición de perfiles y PIN con mando. |
| `app/src/main/java/com/tecnocable/go/presentation/navigation/{AppRoute,TecnocableNavHost}.kt` | Ruta de administración de perfiles y retorno de foco. |
| `backend/migrations/000021_profile_maturity_parental_and_movie_views.sql` | Límite de edad, funciones de normalización y tablas de vistas/ranking. |
| `backend/internal/profile/application/service.go`, `backend/internal/profile/adapters/http/handler.go`, `backend/internal/profile/adapters/postgres/repository.go` | Casos de uso y persistencia de perfiles/PIN/grants. |
| `backend/internal/profile/adapters/redis/grants.go` | Grants opacos, con TTL y revocación al cambiar PIN. |
| `backend/internal/catalog/application/movies.go`, `backend/internal/catalog/adapters/http/movie_handler.go`, `backend/internal/catalog/adapters/postgres/movie_repository.go` | Top 10 y filtrado de catálogo por madurez. |
| `backend/internal/playback/application/{service,progress}.go`, `backend/internal/playback/adapters/http/{handler,progress_handler}.go`, `backend/internal/playback/adapters/postgres/repository.go` | Registro transaccional de vista cualificada y validación de grant al reproducir. |
| `backend/cmd/api/main.go` | Composición de dependencias y registro de rutas/rate limits. |

---

### Task 1: Convertir el fallo de solapamiento en una especificación reproducible

**Files:**

- Modify: `app/src/androidTest/java/com/tecnocable/go/HomeScreenTest.kt`
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/home/components/CenteredHorizontalPager.kt`
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/home/components/ChannelPosterCard.kt`

**Interfaces:**

```kotlin
internal fun focusedSlotWidth(
    restingWidth: Dp,
    expandedWidth: Dp,
    isFocused: Boolean,
): Dp = if (isFocused) expandedWidth else restingWidth
```

- [ ] **Step 1: Reemplazar la aserción que fija el comportamiento incorrecto.**

  En `HomeScreenTest`, renombrar el caso a `posterExpansionPushesItsFollowingCardAndCollapsesOnDpad`. Guardar la posición del vecino, enfocar el primer póster, esperar `home-preview-poster-0` y exigir que el nuevo borde izquierdo del vecino sea mayor que el original:

  ```kotlin
  val neighborLeftAtRest = composeRule.onNodeWithTag("home-content-poster-1")
      .fetchSemanticsNode().boundsInRoot.left

  composeRule.runOnIdle { first.requestFocus() }
  composeRule.waitUntil(5_000) {
      composeRule.onAllNodesWithTag("home-preview-poster-0").fetchSemanticsNodes().isNotEmpty()
  }

  val neighborLeftFocused = composeRule.onNodeWithTag("home-content-poster-1")
      .fetchSemanticsNode().boundsInRoot.left
  assertTrue(neighborLeftFocused > neighborLeftAtRest)
  ```

- [ ] **Step 2: Ejecutar la prueba y confirmar el fallo.**

  Run: `./gradlew :app:connectedLanDebugAndroidTest -Pandroid.testInstrumentationRunnerArguments.class=com.tecnocable.go.HomeScreenTest`

  Expected: falla la nueva aserción porque el vecino mantiene su posición y el preview ocupa el mismo espacio horizontal.

- [ ] **Step 3: Hacer que el slot del rail cambie de ancho.**

  En `CenteredCarouselItem`, sustituir el `Box.width(cardWidth)` fijo por la anchura del slot calculada. Pasar esa anchura a la tarjeta sin dejar un overlay no medido:

  ```kotlin
  val slotWidth = focusedSlotWidth(cardWidth, expandedWidth, isFocused && portrait)
  Box(
      modifier = Modifier
          .width(slotWidth)
          .height(cardHeight)
          .zIndex(if (isFocused) 2f else 0f),
  ) {
      ChannelPosterCard(
          content = content,
          onClick = onClick,
          onToggleFavorite = onLongClick,
          onFocused = onFocused,
          focusRequester = focusRequester,
          favorite = favorite,
          progress = progress,
          portrait = portrait,
          restingWidth = cardWidth,
          restingHeight = cardHeight,
          expandedWidth = expandedWidth,
          expanded = isFocused && portrait,
          modifier = Modifier.fillMaxSize(),
      )
  }
  ```

  Mantener `itemsIndexed(..., key = { _, content -> "${content.badge}-${content.id}" })`; no usar el índice como clave y no recrear `FocusRequester` al expandir.

- [ ] **Step 4: Convertir `ChannelPosterCard` en renderer del slot asignado.**

  Eliminar el estado local `expanded`, el `LaunchedEffect` con `delay(450)` y la caja posterior que usa `wrapContentSize(unbounded = true)`. La expansión debe depender del parámetro explícito y ocupar el tamaño ya reservado:

  ```kotlin
  @Composable
  fun ChannelPosterCard(
      // argumentos actuales
      expanded: Boolean = false,
  ) {
      val visibleWidth = if (expanded) requireNotNull(expandedWidth) else cardWidth
      Box(Modifier.size(visibleWidth, cardHeight)) {
          Card(
              onClick = onClick,
              onLongClick = onToggleFavorite,
              modifier = Modifier
                  .size(cardWidth, cardHeight)
                  .focusRequester(focusRequester)
                  .onFocusChanged { if (it.isFocused) onFocused() },
          ) {
              Box(Modifier.fillMaxSize()) {
                  ContentArtwork(content, Modifier.fillMaxSize(), portrait = portrait)
              }
          }
          if (expanded) {
              Box(Modifier.matchParentSize().testTag("home-preview-${content.id}")) {
                  ContentArtwork(content, Modifier.fillMaxSize())
                  FocusExpandedOverlay(content, favorite)
              }
          }
      }
  }
  ```

  Para el último elemento, conservar la alineación visual a la derecha dentro de su slot, pero no expandir hacia la izquierda sobre el elemento anterior. Si no entra completo, `LazyRow` debe desplazarlo mediante `animateScrollToItem(index)` antes de activar el overlay.

- [ ] **Step 5: Ejecutar las pruebas de foco y la compilación.**

  Run: `./gradlew :app:connectedLanDebugAndroidTest -Pandroid.testInstrumentationRunnerArguments.class=com.tecnocable.go.HomeScreenTest :app:assembleLanDebug`

  Expected: `BUILD SUCCESSFUL`; el vecino se mueve a la derecha durante foco y vuelve exactamente a su posición al perder foco.

- [ ] **Step 6: Commit.**

  ```bash
  git add app/src/main/java/com/tecnocable/go/presentation/screens/home/components/CenteredHorizontalPager.kt app/src/main/java/com/tecnocable/go/presentation/screens/home/components/ChannelPosterCard.kt app/src/androidTest/java/com/tecnocable/go/HomeScreenTest.kt
  git commit -m "fix(tv): reserve rail space for expanded cards"
  ```

### Task 2: Crear una entrada hero consistente para Inicio, Películas y Series

**Files:**

- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/home/HomeViewModel.kt`
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/home/HomeScreen.kt`
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/home/components/HeroSection.kt`
- Modify: `app/src/test/java/com/tecnocable/go/presentation/screens/home/HomeViewModelTest.kt`
- Modify: `app/src/androidTest/java/com/tecnocable/go/HomeScreenTest.kt`

**Interfaces:**

```kotlin
data class HomeHero(
    val tab: TopNavTab,
    val content: HomeContentItem,
)

internal fun selectHero(
    tab: TopNavTab,
    movies: List<HomeContentItem.VodMovie>,
    series: List<HomeContentItem.VodSeries>,
    fallback: HomeContentItem,
): HomeHero
```

- [ ] **Step 1: Escribir los tests de selección hero por sección.**

  Añadir casos que prueben: Inicio prioriza VOD destacado, Películas prioriza una película destacada y Series una serie destacada; cuando no hay destacados, elige el primer elemento de su tipo; En vivo y Mi lista conservan el fallback actual. Ejemplo:

  ```kotlin
  @Test fun moviesTabUsesFeaturedMovieInsteadOfStaleFocusedLiveChannel() {
      val result = selectHero(TopNavTab.MOVIES, movies, series, liveFallback)
      assertEquals(TopNavTab.MOVIES, result.tab)
      assertEquals("featured-movie", result.content.id)
  }
  ```

- [ ] **Step 2: Ejecutar la prueba y confirmar el fallo de compilación.**

  Run: `./gradlew :app:testLanDebugUnitTest --tests '*HomeViewModelTest'`

  Expected: falla porque `selectHero` y `HomeHero` todavía no existen.

- [ ] **Step 3: Separar selección de hero de foco de rail.**

  En `publishCatalog`, construir `movieItems` y `seriesItems`, calcular el hero con `selectHero` y dejar que `onContentFocused` solo cambie el hero cuando el foco pertenece al tab activo. Al seleccionar `MOVIES` o `SERIES`, no reutilizar un canal previamente enfocado. No añadir un temporizador que cambie el contenido mientras el usuario navega.

- [ ] **Step 4: Llevar la lista al hero cuando cambia la pestaña.**

  En `HomeCatalog`, usar un `LazyListState` estable y una señal `hero.tab`:

  ```kotlin
  LaunchedEffect(state.currentTab) {
      listState.scrollToItem(0)
  }
  ```

  El foco sigue en la pestaña que el usuario activó; al pulsar abajo, la ruta de foco debe llegar primero a la acción principal del hero y después al primer rail. Añadir `FocusRequester` para la acción principal solo cuando el usuario navegue desde la barra, nunca al recomponer por progreso.

- [ ] **Step 5: Ajustar el hero full-bleed, sin usar una fuente con licencia ajena.**

  En `HeroSection`, mantener `ContentArtwork` de backdrop y degradados de legibilidad, y definir un título display local:

  ```kotlin
  Text(
      text = content.title,
      style = MaterialTheme.typography.displayLarge.copy(
          fontWeight = FontWeight.Black,
          letterSpacing = (-1.2).sp,
          lineHeight = 58.sp,
      ),
      maxLines = 2,
      overflow = TextOverflow.Ellipsis,
  )
  ```

  Hacer que la altura sea `max(360.dp, min(0.58 * availableHeight, 640.dp))`, que el texto use un máximo de 560dp y que estén visibles `Reproducir` y `Más información`. Inicio, Películas y Series usan este hero; Live y Mi lista conservan el mismo componente con su fallback. Respetar escala de animación cero usando `snap()` en vez de `tween`.

- [ ] **Step 6: Añadir prueba UI del cambio de pestaña.**

  Componer catálogo con una película, una serie y un canal; seleccionar `home-tab-movies`; verificar que `home-hero` contiene el título de película y que el primer scroll index es cero. Repetir para Series. Mantener la prueba existente que el selector de tab despacha `TopNavTab`.

- [ ] **Step 7: Ejecutar las pruebas del módulo.**

  Run: `./gradlew :app:testLanDebugUnitTest --tests '*HomeViewModelTest' :app:connectedLanDebugAndroidTest -Pandroid.testInstrumentationRunnerArguments.class=com.tecnocable.go.HomeScreenTest`

  Expected: `BUILD SUCCESSFUL`.

- [ ] **Step 8: Commit.**

  ```bash
  git add app/src/main/java/com/tecnocable/go/presentation/screens/home app/src/test/java/com/tecnocable/go/presentation/screens/home/HomeViewModelTest.kt app/src/androidTest/java/com/tecnocable/go/HomeScreenTest.kt
  git commit -m "feat(tv): show cinematic hero per catalog tab"
  ```

### Task 3: Migrar límites de madurez y persistencia de vistas únicas

**Files:**

- Create: `backend/migrations/000021_profile_maturity_parental_and_movie_views.sql`
- Modify: `backend/migrations/000001_core.sql` only if the project policy requires fresh-schema parity; otherwise leave historical migrations immutable and test from Goose.
- Create: `backend/internal/profile/domain/maturity.go`
- Test: `backend/internal/profile/domain/maturity_test.go`

**Interfaces:**

```go
type MaturityLevel int16

const (
    MaturityAll MaturityLevel = 0
    Maturity7   MaturityLevel = 7
    Maturity13  MaturityLevel = 13
    Maturity16  MaturityLevel = 16
    Maturity18  MaturityLevel = 18
)

func ParseMaturityLevel(value int) (MaturityLevel, error)
func DefaultMaturityFor(profileType authdomain.ProfileType) MaturityLevel
```

- [ ] **Step 1: Escribir tests unitarios de límites permitidos.**

  ```go
  func TestParseMaturityLevelRejectsValuesOutsideProductLevels(t *testing.T) {
      _, err := ParseMaturityLevel(12)
      if err == nil { t.Fatal("expected invalid maturity level") }
  }

  func TestDefaultMaturityForKidsIsSeven(t *testing.T) {
      if got := DefaultMaturityFor(authdomain.ProfileKids); got != Maturity7 {
          t.Fatalf("got %d", got)
      }
  }
  ```

- [ ] **Step 2: Ejecutar los tests y confirmar que fallan.**

  Run: `cd backend && go test ./internal/profile/domain -run 'Test(ParseMaturityLevel|DefaultMaturity)'`

  Expected: fallo de compilación por símbolos inexistentes.

- [ ] **Step 3: Crear la migración con datos seguros y contadores idempotentes.**

  La sección `Up` debe:

  ```sql
  ALTER TABLE profiles
      ADD COLUMN maturity_level SMALLINT;

  UPDATE profiles
  SET maturity_level = CASE WHEN profile_type = 'KIDS' THEN 7 ELSE 18 END
  WHERE maturity_level IS NULL;

  ALTER TABLE profiles
      ALTER COLUMN maturity_level SET NOT NULL,
      ADD CONSTRAINT profiles_maturity_level_check
          CHECK (maturity_level IN (0, 7, 13, 16, 18));

  CREATE TABLE movie_profile_views (
      profile_id UUID NOT NULL REFERENCES profiles(id) ON DELETE CASCADE,
      movie_id UUID NOT NULL REFERENCES movies(id) ON DELETE CASCADE,
      qualified_at TIMESTAMPTZ NOT NULL,
      PRIMARY KEY (profile_id, movie_id)
  );

  CREATE TABLE movie_view_stats (
      movie_id UUID PRIMARY KEY REFERENCES movies(id) ON DELETE CASCADE,
      qualified_view_count BIGINT NOT NULL DEFAULT 0 CHECK (qualified_view_count >= 0),
      last_qualified_view_at TIMESTAMPTZ NOT NULL
  );

  CREATE INDEX movie_view_stats_top_ten_idx
      ON movie_view_stats (qualified_view_count DESC, last_qualified_view_at DESC);
  ```

  Añadir también una función SQL inmutable `content_maturity_level(age_rating TEXT, is_adult BOOLEAN) RETURNS SMALLINT` que normalice `ATP/G/TP -> 0`, `7+ -> 7`, `13+/PG-13 -> 13`, `16+ -> 16`, `18+/R/NC-17` o `is_adult -> 18`; una calificación no reconocida devuelve `18` para no filtrar contenido incierto hacia un perfil infantil. La sección `Down` elimina primero índices/tablas, después constraint/columna y la función.

- [ ] **Step 4: Implementar el tipo de dominio.**

  Implementar `ParseMaturityLevel` con el `switch` explícito sobre los cinco valores. No aceptar enteros intermedios mediante rangos.

- [ ] **Step 5: Aplicar migraciones en una base de desarrollo y verificar esquema.**

  Run: `docker compose -f deploy/compose.yaml exec api goose -dir /app/migrations postgres "$DATABASE_URL" up`

  Expected: la versión 21 se aplica una sola vez. Después ejecutar una consulta de lectura contra PostgreSQL que confirme `profiles.maturity_level`, `movie_profile_views` y `movie_view_stats`.

- [ ] **Step 6: Ejecutar los tests Go relevantes.**

  Run: `cd backend && go test ./internal/profile/domain ./internal/playback/...`

  Expected: `ok` en todos los paquetes.

- [ ] **Step 7: Commit.**

  ```bash
  git add backend/migrations/000021_profile_maturity_parental_and_movie_views.sql backend/internal/profile/domain
  git commit -m "feat(api): add maturity limits and movie view storage"
  ```

### Task 4: Implementar perfiles, PIN y grants parentales en el backend

**Files:**

- Modify: `backend/internal/auth/domain/customer.go`
- Modify: `backend/internal/profile/application/service.go`
- Modify: `backend/internal/profile/adapters/postgres/repository.go`
- Modify: `backend/internal/profile/adapters/http/handler.go`
- Create: `backend/internal/profile/adapters/redis/grants.go`
- Create: `backend/internal/profile/adapters/password/argon2id.go`
- Modify: `backend/cmd/api/main.go`
- Test: `backend/internal/profile/application/service_test.go`
- Test: `backend/internal/profile/adapters/http/handler_test.go`
- Test: `backend/internal/profile/adapters/postgres/repository_test.go`
- Test: `backend/internal/profile/adapters/redis/grants_test.go`

**Interfaces:**

```go
type Command struct {
    Name          string
    Type          authdomain.ProfileType
    AvatarKey     string
    MaturityLevel domain.MaturityLevel
}

type Service interface {
    List(ctx context.Context, customerRef string) ([]authdomain.Profile, error)
    Create(ctx context.Context, customerRef string, command Command) (authdomain.Profile, error)
    Update(ctx context.Context, customerRef, profileID string, command Command) (authdomain.Profile, error)
    SetPIN(ctx context.Context, customerRef, currentPIN, newPIN string) error
    CreateGrant(ctx context.Context, customerRef, pin string) (Grant, error)
}

type GrantStore interface {
    Put(ctx context.Context, customerRef, token string, expiresAt time.Time) error
    Valid(ctx context.Context, customerRef, token string) (bool, error)
    RevokeCustomer(ctx context.Context, customerRef string) error
}
```

- [ ] **Step 1: Escribir primero casos de aplicación.**

  Cubrir, como mínimo:

  ```go
  func TestCreateRejectsSixthProfile(t *testing.T) {
      service := NewService(profileRepositoryStub{count: 5}, pinRepositoryStub{}, hasherStub{}, grantStoreStub{}, fixedNow)
      _, err := service.Create(context.Background(), "customer-1", Command{Name: "Sexto", Type: authdomain.ProfileKids})
      if !errors.Is(err, ErrProfileLimit) { t.Fatalf("error = %v", err) }
  }

  func TestCreateKidsDefaultsToSevenWhenLevelIsOmitted(t *testing.T) {
      repository := profileRepositoryStub{}
      service := NewService(repository, pinRepositoryStub{}, hasherStub{}, grantStoreStub{}, fixedNow)
      profile, err := service.Create(context.Background(), "customer-1", Command{Name: "Niña", Type: authdomain.ProfileKids})
      if err != nil || profile.MaturityLevel != domain.Maturity7 { t.Fatalf("profile=%+v err=%v", profile, err) }
  }

  func TestSetPINRequiresCurrentPINAfterInitialSetup(t *testing.T) {
      service := newServiceWithExistingPIN("hash-of-1234")
      if err := service.SetPIN(context.Background(), "customer-1", "", "5678"); !errors.Is(err, ErrCurrentPINRequired) { t.Fatalf("error = %v", err) }
  }

  func TestCreateGrantExpiresInFifteenMinutes(t *testing.T) {
      now := time.Date(2026, 9, 15, 18, 0, 0, 0, time.UTC)
      service, store := newServiceWithVerifiedPIN(now)
      grant, err := service.CreateGrant(context.Background(), "customer-1", "1234")
      if err != nil || !grant.ExpiresAt.Equal(now.Add(15*time.Minute)) || store.puts != 1 { t.Fatalf("grant=%+v err=%v puts=%d", grant, err, store.puts) }
  }

  func TestInvalidPINNeverStoresAGrant(t *testing.T) {
      service, store := newServiceWithRejectedPIN()
      _, _ = service.CreateGrant(context.Background(), "customer-1", "9999")
      if store.puts != 0 { t.Fatalf("stored %d grants", store.puts) }
  }
  ```

- [ ] **Step 2: Ejecutar y comprobar que las interfaces faltan.**

  Run: `cd backend && go test ./internal/profile/application ./internal/profile/adapters/http ./internal/profile/adapters/redis`

  Expected: errores de compilación de `Create`, `SetPIN` y `CreateGrant`.

- [ ] **Step 3: Extender el dominio y repositorio Postgres.**

  Añadir `MaturityLevel` a `authdomain.Profile`. Implementar `ListOwned`, `CountOwned`, `CreateOwned`, `UpdateOwned`, `GetPINHash` y `UpsertPINHash` con `customer_ref` como condición obligatoria. La actualización nunca permite cambiar `customer_ref`, `is_principal` ni tipo de un perfil ya creado. Validar nombre tras `strings.TrimSpace`, longitud 1..40 y avatar contra una lista cerrada (`cyan`, `blue`, `violet`, `orange`, `green`).

- [ ] **Step 4: Crear hash y grant seguros.**

  Implementar el hash/verificación Argon2id en el nuevo paquete de perfil, con parámetros centralizados y comparación en tiempo constante. `grants.go` genera 32 bytes criptográficamente aleatorios, codifica base64url y guarda `sha256(token)` como parte de la clave Redis `parental-grant:{customerRef}:{hash}` con TTL exacto de 15 minutos. Al cambiar el PIN, `RevokeCustomer` borra el índice de grants de esa cuenta. No usar el PIN ni token en mensajes de error, logs o claves de almacenamiento sin hash.

- [ ] **Step 5: Exponer handlers pequeños y estrictos.**

  Añadir handlers para crear, actualizar, guardar PIN y emitir grant. Todos usan `MaxBytesReader`, `DisallowUnknownFields`, UUID válido, enum válido y respuestas de error existentes. `POST` y `PATCH /v1/profiles/...` requieren `X-Parental-Grant`; el primer `PUT /v1/parental/pin` se permite con sesión autenticada, posteriores exigen `current_pin`. Las rutas de PIN/grant reciben rate limit de 5 intentos por 15 minutos.

  Respuesta de perfil:

  ```go
  map[string]any{
      "id": profile.ID, "name": profile.Name, "type": profile.Type,
      "avatar_url": nil, "principal": profile.Principal,
      "maturity_level": profile.MaturityLevel,
  }
  ```

- [ ] **Step 6: Conectar rutas y dependencias.**

  En `main.go`, crear repositorio, servicio, store Redis y handler una vez. Registrar bajo `RequireAccessToken`:

  ```go
  mux.Handle("POST /v1/profiles", protected(http.HandlerFunc(profileHandler.Create)))
  mux.Handle("PATCH /v1/profiles/{profile_id}", protected(http.HandlerFunc(profileHandler.Update)))
  mux.Handle("PUT /v1/parental/pin", protected(authhttp.RateLimit(authRateLimiter, "parental-pin", 5, 15*time.Minute, http.HandlerFunc(profileHandler.SetPIN))))
  mux.Handle("POST /v1/parental/grants", protected(authhttp.RateLimit(authRateLimiter, "parental-grant", 5, 15*time.Minute, http.HandlerFunc(profileHandler.CreateGrant))))
  ```

- [ ] **Step 7: Ejecutar tests HTTP, aplicación y race detector del store.**

  Run: `cd backend && go test -race ./internal/profile/...`

  Expected: `ok`; los handlers devuelven 400 por payload inválido, 401/403 por falta de grant, 409 al sexto perfil y 201 para create/grant válidos.

- [ ] **Step 8: Commit.**

  ```bash
  git add backend/internal/auth/domain backend/internal/profile backend/cmd/api/main.go
  git commit -m "feat(api): manage profiles and parental grants"
  ```

### Task 5: Aplicar parental real a catálogo y reproducción

**Files:**

- Modify: `backend/internal/catalog/adapters/postgres/{movie_repository.go,series_repository.go,repository.go}`
- Modify: `backend/internal/playback/domain/playback.go`
- Modify: `backend/internal/playback/application/service.go`
- Modify: `backend/internal/playback/adapters/http/handler.go`
- Modify: `backend/internal/playback/adapters/postgres/repository.go`
- Modify: `backend/cmd/api/main.go`
- Test: `backend/internal/catalog/adapters/postgres/movie_repository_test.go`
- Test: `backend/internal/playback/application/service_test.go`
- Test: `backend/internal/playback/adapters/http/handler_test.go`

**Interfaces:**

```go
type Profile struct {
    ID            string
    CustomerRef   string
    Type          ProfileType
    MaturityLevel int16
}

type Content struct {
    ID            string
    Type          ContentType
    Adult         bool
    MaturityLevel int16
}

type CreateCommand struct {
    CustomerRef   string
    ProfileID     string
    ContentType   domain.ContentType
    ContentID     string
    ParentalGrant string
}
```

- [ ] **Step 1: Escribir tests de autorización antes de cambiar SQL.**

  Crear casos para: perfil Kids límite 7 no ve ni reproduce `13+`; Adult 18 con película `18+` sin grant recibe `ErrParentalAuthorizationRequired`; el mismo comando con grant válido reproduce; grant perteneciente a otra cuenta se rechaza. Añadir una prueba de repositorio que asegure que el Top/listado no devuelve contenido superior al límite.

- [ ] **Step 2: Ejecutar los tests y confirmar el fallo.**

  Run: `cd backend && go test ./internal/catalog/... ./internal/playback/...`

  Expected: fallan porque `MaturityLevel` y `ParentalGrant` aún no llegan a las consultas/servicio.

- [ ] **Step 3: Aplicar el mismo filtro a cada consulta visible.**

  Para películas, series, episodios y canales, unir el perfil owned y exigir:

  ```sql
  content_maturity_level(<age_rating>, <is_adult>) <= p.maturity_level
  ```

  No dejar el antiguo filtro especial de `KIDS` como única protección. El `FindAvailable` de playback debe seleccionar el nivel calculado y `Service.Create` debe denegar todo contenido sobre `profile.MaturityLevel`, aunque alguien llame al endpoint por UUID directamente.

- [ ] **Step 4: Validar el grant que realmente llegó en la solicitud.**

  Parsear `parental_grant` en el body existente de creación de playback, incluirlo en `CreateCommand` y cambiar el checker a `Valid(ctx, customerRef, token)`. Reemplazar `parental.DenyAll{}` por el store real construido en Task 4. Para contenido nivel 18, devolver `PARENTAL_SETUP_REQUIRED` si no hay PIN y `PARENTAL_AUTHORIZATION_REQUIRED` si el PIN existe pero no hay grant válido.

- [ ] **Step 5: Ejecutar regresión de catálogo y player backend.**

  Run: `cd backend && go test ./internal/catalog/... ./internal/playback/... ./cmd/api/...`

  Expected: `ok`; no ruta protegida permite saltar límite o grant.

- [ ] **Step 6: Commit.**

  ```bash
  git add backend/internal/catalog backend/internal/playback backend/cmd/api/main.go
  git commit -m "feat(api): enforce profile maturity and parental grants"
  ```

### Task 6: Registrar vistas cualificadas y exponer Top 10 de películas

**Files:**

- Modify: `backend/internal/playback/application/progress.go`
- Modify: `backend/internal/playback/adapters/postgres/repository.go`
- Modify: `backend/internal/catalog/application/movies.go`
- Modify: `backend/internal/catalog/adapters/http/movie_handler.go`
- Modify: `backend/internal/catalog/adapters/postgres/movie_repository.go`
- Modify: `backend/cmd/api/main.go`
- Test: `backend/internal/playback/application/progress_test.go`
- Test: `backend/internal/catalog/adapters/http/movie_handler_test.go`
- Test: `backend/internal/catalog/adapters/postgres/movie_repository_test.go`

**Interfaces:**

```go
const qualifiedMovieViewMinimumSeconds int64 = 120

func qualifiesMovieView(positionSec, durationSec int64) bool

type RankedMovie struct {
    Rank      int
    ViewCount int64
    Movie     domain.Movie
}

type MovieRepository interface {
    ListTopMovies(ctx context.Context, customerRef, profileID string, limit int) ([]RankedMovie, error)
}
```

- [ ] **Step 1: Escribir pruebas que fijen la semántica del contador.**

  ```go
  func TestQualifiesMovieViewAtMinimumOfTenPercentAndTwoMinutes(t *testing.T) {
      if !qualifiesMovieView(120, 7_200) { t.Fatal("two minutes must qualify") }
      if qualifiesMovieView(119, 7_200) { t.Fatal("one second short must not qualify") }
      if !qualifiesMovieView(12, 120) { t.Fatal("ten percent of a short movie qualifies") }
  }

  func TestSaveMovieProgressCountsProfileOnlyOnce(t *testing.T) {
      // guardar dos posiciones cualificadas para mismo perfil/película
      // assert: RecordQualifiedMovieView se invoca una vez
  }
  ```

- [ ] **Step 2: Ejecutar la prueba y comprobar el fallo.**

  Run: `cd backend && go test ./internal/playback/application -run 'Test(QualifiesMovieView|SaveMovieProgressCounts)'`

  Expected: símbolos y comportamiento inexistentes.

- [ ] **Step 3: Registrar la vista en la misma transacción que el progreso.**

  Extender el puerto con `SaveProgressAndRecordQualifiedMovieView(ctx, progress)`. Para contenido que no sea `MOVIE` o que no cualifique, solo hace upsert de progreso. Para una película cualificada, ejecutar una transacción con este patrón:

  ```sql
  WITH first_view AS (
      INSERT INTO movie_profile_views (profile_id, movie_id, qualified_at)
      VALUES ($1, $2, $3)
      ON CONFLICT (profile_id, movie_id) DO NOTHING
      RETURNING movie_id
  )
  INSERT INTO movie_view_stats (movie_id, qualified_view_count, last_qualified_view_at)
  SELECT movie_id, 1, $3 FROM first_view
  ON CONFLICT (movie_id) DO UPDATE
      SET qualified_view_count = movie_view_stats.qualified_view_count + 1,
          last_qualified_view_at = EXCLUDED.last_qualified_view_at;
  ```

  El resultado de `INSERT` vacío significa que esa pareja ya contaba. No implementar un `SELECT` seguido de `INSERT`, porque falla con dos dispositivos concurrentes.

- [ ] **Step 4: Implementar Top 10 filtrado y estable.**

  `ListTopMovies` reutiliza el mismo criterio de publicación y madurez de `ListMovies`, une `movie_view_stats`, descarta títulos con cero vistas y ordena por `qualified_view_count DESC`, `last_qualified_view_at DESC`, `m.id ASC`. Limitar a `min(max(limit, 1), 10)` y asignar `rank` en Go de uno a N. Añadir `GET /v1/movies/top` antes de la ruta con `{movie_id}` para que `top` no se trate como UUID.

- [ ] **Step 5: Probar handler y protección de datos.**

  El test HTTP debe verificar que `limit=99` responde como máximo diez, que una solicitud sin `X-Profile-ID` falla con `INVALID_PROFILE`, que el JSON contiene `rank` y `view_count`, y que nunca contiene `profile_id`.

- [ ] **Step 6: Ejecutar todo el backend afectado.**

  Run: `cd backend && go test ./internal/playback/... ./internal/catalog/... ./cmd/api/...`

  Expected: `ok` en todos los paquetes.

- [ ] **Step 7: Commit.**

  ```bash
  git add backend/internal/playback backend/internal/catalog backend/cmd/api/main.go
  git commit -m "feat(api): rank movies by qualified profile views"
  ```

### Task 7: Conectar los nuevos contratos al cliente Android

**Files:**

- Modify: `app/src/main/java/com/tecnocable/go/domain/model/Profile.kt`
- Create: `app/src/main/java/com/tecnocable/go/domain/model/MaturityLevel.kt`
- Create: `app/src/main/java/com/tecnocable/go/domain/model/RankedMovie.kt`
- Modify: `app/src/main/java/com/tecnocable/go/domain/repository/ProfileRepository.kt`
- Create: `app/src/main/java/com/tecnocable/go/domain/repository/ProfileManagementRepository.kt`
- Create: `app/src/main/java/com/tecnocable/go/domain/repository/TopMoviesRepository.kt`
- Modify: `app/src/main/java/com/tecnocable/go/domain/repository/ParentalRepository.kt`
- Modify: `app/src/main/java/com/tecnocable/go/data/remote/tv/{TvRemoteDataSource,TecnocableGoTvApi,TvDtos}.kt`
- Create: `app/src/main/java/com/tecnocable/go/data/remote/tv/{RemoteProfileManagementRepository,RemoteTopMoviesRepository,RemoteParentalRepository,InMemoryParentalGrantStore}.kt`
- Modify: `app/src/remote/java/com/tecnocable/go/di/RemoteRepositoryModule.kt`
- Modify: `app/src/mock/java/com/tecnocable/go/di/MockRepositoryModule.kt`
- Test: `app/src/test/java/com/tecnocable/go/data/remote/{RemoteProfileRepositoryTest,RemoteTopMoviesRepositoryTest,RemoteParentalRepositoryTest}.kt`
- Test: `app/src/testMock/java/com/tecnocable/go/data/mock/MockProfileRepositoryTest.kt`

**Interfaces:**

```kotlin
data class CreateProfileCommand(
    val name: String,
    val type: ProfileType,
    val avatarKey: String,
    val maturityLevel: MaturityLevel,
)

interface ProfileManagementRepository {
    suspend fun create(command: CreateProfileCommand): AppResult<Profile>
    suspend fun update(profileId: String, command: CreateProfileCommand): AppResult<Profile>
    suspend fun setPin(currentPin: String?, newPin: String): AppResult<Unit>
}

interface TopMoviesRepository {
    suspend fun getTopMovies(profileId: String): AppResult<List<RankedMovie>>
}

interface ParentalRepository {
    suspend fun authorize(pin: String): AppResult<ParentalGrant>
    fun clearGrant()
}
```

- [ ] **Step 1: Escribir tests de mapping y custodia del grant.**

  Añadir un DTO `ProfileDto` con `maturity_level=7` y verificar que se convierte a `MaturityLevel.SEVEN`. Probar que `RemoteTopMoviesRepository` mapea `rank=1` y `view_count=42`. Probar que el store devuelve el token antes de `expiresAt`, devuelve null después y se limpia al llamar `clearGrant`.

- [ ] **Step 2: Ejecutar los tests y confirmar su fallo.**

  Run: `./gradlew :app:testLanDebugUnitTest --tests '*Remote*RepositoryTest'`

  Expected: fallo de compilación por DTOs, repositorios y store ausentes.

- [ ] **Step 3: Añadir Retrofit y DTOs sin romper endpoints actuales.**

  Añadir métodos para perfiles, PIN, grant y Top 10. `CreatePlaybackDto` conserva `profile_id` y añade `@SerialName("parental_grant") val parentalGrant: String? = null`. El datasource adjunta el grant actual solo a `createPlayback`; nunca lo copia a logs, `SavedStateHandle` o DataStore.

- [ ] **Step 4: Implementar repositorios remotos y mocks equivalentes.**

  `RemoteProfileManagementRepository` traduce 400/403/409 a errores de dominio específicos. `RemoteParentalRepository.authorize` guarda el token en `InMemoryParentalGrantStore` hasta la fecha ISO-8601 que devolvió el servidor. Actualizar todos los fakes que implementan las interfaces extendidas; ningún test debe recibir una implementación por defecto que oculte una llamada no configurada.

- [ ] **Step 5: Corregir el flujo parental existente del player.**

  Cambiar `ValidateParentalPinUseCase` para invocar `authorize(pin)`. `PlayerViewModel.submitParentalPin` solicita el grant y luego repite `authorize()`. Añadir estado/copy para `ParentalSetupRequired` con CTA que navega a gestión de perfiles, no un error genérico.

- [ ] **Step 6: Ejecutar pruebas de datos, PlayerViewModel y mocks.**

  Run: `./gradlew :app:testLanDebugUnitTest --tests '*Remote*RepositoryTest' --tests '*PlayerViewModelTest' :app:testMockDebugUnitTest`

  Expected: `BUILD SUCCESSFUL`.

- [ ] **Step 7: Commit.**

  ```bash
  git add app/src/main/java/com/tecnocable/go/domain app/src/main/java/com/tecnocable/go/data/remote app/src/remote/java/com/tecnocable/go/di app/src/mock/java/com/tecnocable/go/di app/src/test app/src/testMock
  git commit -m "feat(tv): connect profiles parental grants and top movies"
  ```

### Task 8: Permitir gestionar perfiles y control parental con mando

**Files:**

- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/profiles/ProfilesScreen.kt`
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/profiles/ProfilesViewModel.kt`
- Create: `app/src/main/java/com/tecnocable/go/presentation/screens/profiles/ProfileManagementViewModel.kt`
- Create: `app/src/main/java/com/tecnocable/go/presentation/screens/profiles/ProfileManagementScreen.kt`
- Create: `app/src/main/java/com/tecnocable/go/presentation/screens/profiles/ParentalPinPad.kt`
- Modify: `app/src/main/java/com/tecnocable/go/presentation/navigation/{AppRoute,TecnocableNavHost}.kt`
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/account/{AccountScreen,AccountViewModel}.kt`
- Modify: `app/src/main/res/values/strings.xml`
- Test: `app/src/test/java/com/tecnocable/go/presentation/screens/profiles/ProfileManagementViewModelTest.kt`
- Test: `app/src/androidTest/java/com/tecnocable/go/ProfilesAccountScreenTest.kt`
- Test: `app/src/androidTest/java/com/tecnocable/go/ProfileManagementScreenTest.kt`

**Interfaces:**

```kotlin
sealed interface ProfileManagementUiState {
    data object Loading : ProfileManagementUiState
    data class List(val profiles: List<Profile>, val canCreate: Boolean) : ProfileManagementUiState
    data class Editing(val draft: ProfileDraft, val pinMode: PinMode) : ProfileManagementUiState
    data class Error(val message: ProfileManagementMessage) : ProfileManagementUiState
}

data class ProfileDraft(
    val id: String? = null,
    val name: String = "",
    val type: ProfileType = ProfileType.KIDS,
    val avatarKey: String = "cyan",
    val maturityLevel: MaturityLevel = MaturityLevel.SEVEN,
)

enum class PinMode { SETUP, UNLOCK, CHANGE, NONE }
```

- [ ] **Step 1: Escribir tests de ViewModel de la gestión.**

  Cubrir: crear Kids envía nivel 7; crear Adult selecciona nivel 18; el sexto perfil deja `canCreate=false`; el PIN inválido no ejecuta create/update; configurar PIN, recibir grant y luego crear perfil sí navega/recarga; cambiar PIN exige confirmación y limpia el estado de dígitos.

- [ ] **Step 2: Ejecutar los tests y comprobar el fallo inicial.**

  Run: `./gradlew :app:testLanDebugUnitTest --tests '*ProfileManagementViewModelTest'`

  Expected: clases y estados inexistentes.

- [ ] **Step 3: Añadir navegación con rutas tipadas.**

  Crear `AppRoute.ProfileManagement`. Desde cuenta añadir la fila enfocable `Gestionar perfiles`; desde el selector añadir una card final `Gestionar perfiles` con tag `profiles-manage`. Back vuelve al selector y restaura el foco sobre esa card, no sobre el primer perfil.

- [ ] **Step 4: Construir la pantalla de lista y formulario.**

  La lista muestra avatar, nombre, tipo y límite de edad. `Crear perfil` aparece solo si `canCreate`. El formulario tiene nombre, selector Adulto/Infantil, avatar de paleta cerrada y límites permitidos. Al alternar a Kids, seleccionar 7 por defecto; nunca permitir 18 en Kids sin una confirmación explícita de adulto. Usar `FocusRequester` por control y `focusProperties` para que el D-pad tenga rutas arriba/abajo predecibles.

- [ ] **Step 5: Construir un teclado PIN de diez dígitos apto para mando.**

  `ParentalPinPad` se compone de botones `0..9`, Borrar y Confirmar, con selección circular solo donde sea natural. Renderiza cuatro puntos, no el PIN. `Confirmar` permanece deshabilitado hasta cuatro dígitos. Limpiar el `String` de estado tras éxito, fallo, Back y `DisposableEffect` de salida. En modo setup pedir PIN y confirmación antes de llamar a API.

- [ ] **Step 6: Solicitar grant antes de mutar.**

  Si no existe grant, el botón Crear/Guardar abre `PinMode.UNLOCK`; si el backend informa PIN no configurado, abre `PinMode.SETUP`. Tras un grant correcto se reanuda exactamente la acción pendiente. No repetir la API si el usuario pulsa OK dos veces mientras `isSubmitting` es true.

- [ ] **Step 7: Añadir pruebas instrumentadas de D-pad y seguridad.**

  Probar: se llega desde Cuenta a `profiles-manage`; foco inicial en Crear o primer perfil; los cuatro dígitos habilitan Confirmar; Back borra el pad sin exponer números; crear perfil vuelve a la lista y enfoca el nuevo avatar. Comprobar que TalkBack anuncia nombre, tipo y límite, y que no anuncia el PIN.

- [ ] **Step 8: Ejecutar test suite focal.**

  Run: `./gradlew :app:testLanDebugUnitTest --tests '*Profiles*' --tests '*ProfileManagement*' :app:connectedLanDebugAndroidTest -Pandroid.testInstrumentationRunnerArguments.class=com.tecnocable.go.ProfilesAccountScreenTest,com.tecnocable.go.ProfileManagementScreenTest`

  Expected: `BUILD SUCCESSFUL`.

- [ ] **Step 9: Commit.**

  ```bash
  git add app/src/main/java/com/tecnocable/go/presentation/screens/profiles app/src/main/java/com/tecnocable/go/presentation/screens/account app/src/main/java/com/tecnocable/go/presentation/navigation app/src/main/res/values/strings.xml app/src/test/java/com/tecnocable/go/presentation/screens/profiles app/src/androidTest/java/com/tecnocable/go
  git commit -m "feat(tv): manage profiles and parental control by remote"
  ```

### Task 9: Presentar Top 10 en el catálogo TV

**Files:**

- Create: `app/src/main/java/com/tecnocable/go/presentation/screens/home/components/TopTenRail.kt`
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/home/HomeViewModel.kt`
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/home/HomeScreen.kt`
- Modify: `app/src/main/java/com/tecnocable/go/presentation/theme/Color.kt`
- Modify: `app/src/main/res/values/strings.xml`
- Test: `app/src/test/java/com/tecnocable/go/presentation/screens/home/TopTenRailTest.kt`
- Test: `app/src/test/java/com/tecnocable/go/presentation/screens/home/HomeViewModelTest.kt`
- Test: `app/src/androidTest/java/com/tecnocable/go/TopTenRailScreenTest.kt`

**Interfaces:**

```kotlin
data class HomeTopTenState(
    val movies: List<RankedMovie> = emptyList(),
    val isLoading: Boolean = false,
)

@Composable
fun TopTenRail(
    rankedMovies: List<RankedMovie>,
    onFocused: (RankedMovie) -> Unit,
    onOpenDetails: (HomeContentItem.VodMovie) -> Unit,
    modifier: Modifier = Modifier,
)
```

- [ ] **Step 1: Escribir tests de orden y fallback.**

  `HomeViewModelTest` debe verificar que Top 10 se carga con el perfil activo, se normaliza a posiciones 1..10 y que una falla de Top 10 no convierte en error todo el catálogo. `TopTenRailTest` debe verificar que los puestos se muestran en orden recibido y que no acepta una lista de más de diez elementos.

- [ ] **Step 2: Ejecutar los tests y confirmar que fallan.**

  Run: `./gradlew :app:testLanDebugUnitTest --tests '*TopTen*' --tests '*HomeViewModelTest'`

  Expected: no existe estado ni rail.

- [ ] **Step 3: Cargar ranking como dato suplementario del catálogo.**

  En `fetchCatalog`, lanzar `topMoviesRepository.getTopMovies(profileId)` en paralelo. Un fallo del ranking se transforma en `emptyList`, mientras que fallos de catálogo base conservan la semántica actual de error. Incluir `HomeTopTenState` en `HomeUiState.Success` y refrescarlo al volver a cargar catálogo.

- [ ] **Step 4: Diseñar rail de puesto con jerarquía TV.**

  Ubicarlo en Inicio después del hero y antes de los rails generales, solo cuando haya resultados. Cada item muestra un número grande de puesto parcialmente detrás del póster, un póster 2:3 y foco cian coherente con las demás cards. El número es decorativo para vista, pero la semántica anuncia `"Puesto ${rank}. ${title}"`; no hablar el contador exacto durante navegación. Al pulsar OK, abrir detalle de la película. No mezclar este rail con el componente de tarjetas ampliadas hasta que esté cubierto por su propia prueba de foco.

- [ ] **Step 5: Añadir test de mando e integración visual.**

  En `TopTenRailScreenTest`, enfocar puesto 1, pulsar derecha y comprobar que puesto 2 tiene foco, pulsar OK y verificar el `movie.id` entregado. Asegurar que un Top 10 vacío no deja un heading sin contenido ni altera la ruta de foco hacia `Continuar viendo`.

- [ ] **Step 6: Ejecutar pruebas Android relevantes.**

  Run: `./gradlew :app:testLanDebugUnitTest --tests '*TopTen*' --tests '*HomeViewModelTest' :app:connectedLanDebugAndroidTest -Pandroid.testInstrumentationRunnerArguments.class=com.tecnocable.go.TopTenRailScreenTest,com.tecnocable.go.HomeScreenTest`

  Expected: `BUILD SUCCESSFUL`.

- [ ] **Step 7: Commit.**

  ```bash
  git add app/src/main/java/com/tecnocable/go/presentation/screens/home app/src/main/java/com/tecnocable/go/presentation/theme/Color.kt app/src/main/res/values/strings.xml app/src/test/java/com/tecnocable/go/presentation/screens/home app/src/androidTest/java/com/tecnocable/go
  git commit -m "feat(tv): add movies top ten rail"
  ```

### Task 10: Verificación extremo a extremo, accesibilidad y documentación operativa

**Files:**

- Create: `docs/verification/catalogo-top10-perfiles-tv.md`
- Modify: `backend/api/openapi.yaml`
- Modify: `README.md` only if it documents supported TV features or API routes.

- [ ] **Step 1: Actualizar OpenAPI a partir de los handlers terminados.**

  Documentar schemas para `Profile`, `CreateProfileRequest`, `UpdateProfileRequest`, `SetParentalPinRequest`, `ParentalGrantResponse` y `RankedMovie`. Documentar 400, 403, 409 y 429. Marcar `parental_grant` como write-only y no incluir PIN/token en ejemplos de respuesta.

- [ ] **Step 2: Crear checklist de verificación manual reproducible.**

  Incluir estos casos exactos:

  1. En 720p, 1080p y 4K: enfocar cinco tarjetas seguidas y confirmar que la tarjeta de la derecha siempre queda íntegra y navegable.
  2. Abrir Inicio, Películas y Series desde la barra: la lista vuelve al inicio y muestra backdrop, título, clasificación, Reproducir y Más información.
  3. Ver dos minutos de una película como Perfil A, salir, volver a verla y verificar por SQL que `movie_profile_views` tiene una fila y el contador aumentó uno. Repetir con Perfil B y verificar aumento a dos.
  4. Crear un perfil Kids desde TV, ajustar a 7+, recargar catálogo y comprobar que una película 13+ no aparece ni se puede reproducir por UUID.
  5. Configurar PIN, obtener grant, reproducir 18+ como Adulto, esperar 15 minutos en entorno de prueba y comprobar que vuelve a pedir PIN.
  6. Con TalkBack: verificar anuncios de foco, Top 10 y perfiles; el PIN no se verbaliza ni se muestra.
  7. Con escala de animación del sistema en cero: no queda overlay residual, no se duplica preview y la navegación conserva foco.

- [ ] **Step 3: Ejecutar verificaciones automatizadas completas.**

  Run: `cd backend && go test ./...`

  Expected: `ok` en todos los paquetes.

  Run: `./gradlew :app:testLanDebugUnitTest :app:testMockDebugUnitTest :app:connectedLanDebugAndroidTest :app:assembleLanDebug`

  Expected: `BUILD SUCCESSFUL`.

- [ ] **Step 4: Inspeccionar worktree antes de finalizar.**

  Run: `git diff --check && git status --short`

  Expected: ningún error de whitespace; solo cambios de esta iniciativa y los cambios preexistentes preservados.

- [ ] **Step 5: Commit de documentación.**

  ```bash
  git add backend/api/openapi.yaml docs/verification/catalogo-top10-perfiles-tv.md README.md
  git commit -m "docs: document top ten and TV parental flows"
  ```

## Cobertura de requisitos

| Requisito solicitado | Tareas |
| --- | --- |
| La expansión no tapa la siguiente tarjeta y la empuja | 1 |
| Hero tipo streaming al abrir Inicio, Películas y Series | 2 |
| Top 10 de películas más vistas | 3, 6, 7, 9 |
| Contador basado en visualización por perfil | 3, 6, 10 |
| Crear perfiles desde TV | 4, 7, 8 |
| Configurar y aplicar control parental desde TV | 3, 4, 5, 7, 8 |
| Seguridad, mando, TalkBack y reducción de animación | 1, 2, 5, 8, 10 |

## Self-review

- Cobertura: todos los puntos solicitados tienen una tarea implementable y pruebas asociadas.
- Compatibilidad: los contratos actuales de progreso, catálogo, player, mock flavor y remote flavor se amplían de forma explícita.
- Riesgo principal: el filtrado parental toca consultas de catálogo y playback. Por eso se prueba en dos capas y no se confía en la UI.
- No hay placeholders: cada nueva interfaz, ruta, umbral, tabla y comando de verificación está definido en este documento.

## Execution Handoff

Plan complete and saved to `docs/superpowers/plans/2026-09-15-catalogo-top10-y-perfiles-tv.md`. Two execution options:

1. Subagent-Driven (recommended) - I dispatch a fresh subagent per task, review between tasks, fast iteration.

2. Inline Execution - Execute tasks in this session using executing-plans, batch execution with checkpoints.

Which approach?
