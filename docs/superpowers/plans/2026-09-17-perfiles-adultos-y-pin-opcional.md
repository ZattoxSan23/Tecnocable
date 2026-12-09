# Perfiles predefinidos, PIN opcional y catálogo adulto seguro Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Permitir crear perfiles tipo Netflix sin obligar un PIN inicialmente, ofrecer plantillas administrables, y hacer que todo contenido/categoría adulto solo pueda verse mediante una autorización PIN temporal de la cuenta adulta.

**Architecture:** La clasificación adulta permanece en el catálogo (`is_adult`) y se convierte en una regla de seguridad de extremo a extremo. Un ajuste por cuenta habilita el catálogo adulto; solo se puede habilitar después de que el titular elija un PIN de cuatro dígitos. El servidor verifica el permiso temporal tanto al listar/detallar catálogo como al crear reproducción, por lo que una TV modificada o un perfil adulto que quedó abierto no puede usar una URL directa para saltarse el control.

**Tech Stack:** Go 1.x, PostgreSQL/Goose, Redis, React 19/Vite/TypeScript, Kotlin/Jetpack Compose for TV, Retrofit, Hilt, JUnit, Vitest.

## Global Constraints

- El PIN es una elección inicial opcional; si no existe, el contenido adulto queda deshabilitado y oculto para toda la cuenta.
- No generar ni revelar un PIN aleatorio. El adulto debe elegirlo y confirmarlo; en base de datos solo se almacena Argon2id hash. Un PIN aleatorio que el niño pueda ver no mejora la seguridad.
- El código de vinculación de TV (`device_code`/`user_code`) no es un PIN, no comparte almacenamiento ni formato, vence y solo puede usarse una vez.
- `categories.is_adult`, `movies.is_adult`, `series.is_adult`, `episodes.is_adult` y `channels.is_adult` son la autoridad; el nombre "Adultos" es solo una etiqueta visual y nunca una regla de autorización.
- Un perfil `KIDS` nunca puede tener nivel 18 ni recibir contenido `is_adult`, incluso si se llama la API directamente.
- Un perfil `ADULT` no puede mostrar carátulas, títulos, búsqueda, detalles ni reproducción adultos sin un permiso temporal válido. El permiso dura 15 minutos y se elimina al cerrar/suspender la aplicación o cambiar el PIN.
- Al habilitar catálogo adulto, `lock_adult_profile` queda activado por defecto. La TV pide PIN para entrar en contenido adulto y, si esa opción sigue activa, para seleccionar un perfil adulto tras volver al selector.
- `SUPER_ADMIN` administra plantillas y clasifica contenido adulto. `CONTENT_MANAGER` puede editar catálogo no adulto; `SUPPORT` solo consulta clientes. Ningún usuario Admin puede leer, exportar o cambiar el PIN de un abonado.
- El worktree contiene cambios ajenos. Durante la ejecución solo se deben validar y revisar los archivos de cada tarea; no hacer `git reset`, `git checkout`, ni commits globales hasta que el propietario separe los cambios existentes.

---

## Decisiones de producto y contrato que implementa este plan

### Flujo de PIN y protección

| Situación | ¿Se puede crear perfil? | ¿Se muestra contenido adulto? | ¿Qué pide PIN? |
| --- | --- | --- | --- |
| Cuenta nueva, sin PIN | Sí: perfiles infantiles, adolescentes y adultos | No; la categoría y los títulos adultos no se devuelven | Nada, salvo que el adulto pulse “Habilitar contenido adulto” |
| Adulto configura PIN, pero no habilita catálogo adulto | Sí | No | Cambiar ajustes o perfiles sensibles requiere un permiso PIN temporal |
| Adulto habilita catálogo adulto | Sí, con permiso PIN para cambios sensibles | Solo en perfil `ADULT`, tras permiso PIN válido | Entrar a “Adultos”, abrir detalle adulto, reproducir adulto y seleccionar perfil adulto si `lock_adult_profile=true` |
| Perfil `KIDS`, con o sin PIN de la cuenta | Sí, dentro de su nivel permitido | Nunca | No hay ruta de desbloqueo adulta para un perfil infantil |

El PIN es de la **cuenta**, no del perfil. Esto evita que un niño pueda crear un perfil "Adulto" con un PIN propio. “Opcional” significa que el cliente puede usar perfiles normales sin configurarlo; no significa que se pueda activar o servir porno sin un secreto parental.

### Código generado de vinculación

El generador existente en `backend/internal/auth/application/device_authorization.go` seguirá creando `device_code` aleatorio de 32 bytes y `user_code` humano de ocho caracteres para vincular una TV. La interfaz Admin de activación lo usa para autenticar la cuenta y expira el código. Esta funcionalidad no participa en perfiles ni control parental. Se añaden pruebas de regresión y copy explícito para impedir que se presente como “código PIN”.

### Plantillas estilo Netflix

Las plantillas son globales y las define un `SUPER_ADMIN`; no son perfiles reales de un cliente. Las plantillas iniciales son:

| Slug | Nombre visible | Tipo | Nivel | Avatar |
| --- | --- | --- | --- | --- |
| `adulto` | Adulto | `ADULT` | 18 | `violet` |
| `adolescente` | Adolescente | `KIDS` | 16 | `blue` |
| `ninos` | Niños | `KIDS` | 7 | `green` |

Al crear un perfil, la TV muestra esas tarjetas y un acceso “Personalizado”. La API resuelve el tipo, avatar y nivel desde la plantilla para impedir que un cliente altere su restricción. El nombre lo elige el abonado. No se creará una pantalla Admin para inyectar perfiles directamente a cuentas ajenas: esa capacidad mezclaría soporte con identidad del cliente y no es necesaria para que las plantillas aparezcan como opción en la TV.

### Contratos HTTP finales

```text
GET  /v1/profile-templates
     -> {"items":[{"id","slug","name","profile_type","maturity_level","avatar_key","display_order"}]}

GET  /v1/parental/settings
     -> {"pin_configured", "adult_content_enabled", "lock_adult_profile"}

PUT  /v1/parental/settings
     Header: X-Parental-Grant: <opaque token>
     Body: {"adult_content_enabled": true, "lock_adult_profile": true}
     -> 204

POST /v1/profiles
     Body: {"name":"Lucía", "template_id":"uuid"}
     or:  {"name":"Lucía", "type":"KIDS", "avatar_key":"cyan", "maturity_level":7}
     Header: X-Parental-Grant is optional for ordinary profiles and mandatory
             when adult protection is already enabled or an adult-sensitive
             mutation is requested.

GET  /v1/catalog/* and GET /v1/movies/*
     Header: X-Parental-Grant is optional. Without a valid grant, all adult
             rows are excluded. With a valid grant, they remain excluded for
             KIDS profiles and are returned only if adult content is enabled.

GET/POST/PATCH /v1/admin/profile-templates
     -> SUPER_ADMIN only
```

`PUT /v1/parental/pin` remains the endpoint for first setup and PIN changes. First setup requires only `{new_pin}`. Changing an existing PIN requires `{current_pin,new_pin}` and revokes every grant. The response never contains the PIN or its hash.

## File Structure

```text
backend/
  migrations/000022_parental_settings_and_profile_templates.sql  # safe defaults, templates and Adultos seed
  internal/profile/domain/settings.go                             # account settings and template values
  internal/profile/application/service.go                         # mutation policy, settings and template resolution
  internal/profile/application/service_test.go                    # policy and validation unit tests
  internal/profile/adapters/postgres/repository.go                # profile, PIN, settings and template persistence
  internal/profile/adapters/http/handler.go                       # optional grant parsing and parental settings API
  internal/profile/adapters/http/mutations_test.go                # HTTP status/authorization contracts
  internal/catalog/application/access.go                          # decide whether this request may include adult rows
  internal/catalog/application/service.go                         # catalog ports with AdultAccess
  internal/catalog/application/movies.go                          # movie ports with AdultAccess
  internal/catalog/adapters/http/handler.go                       # parse opaque grant once
  internal/catalog/adapters/http/movie_handler.go                 # same for movie/top-ten/detail endpoints
  internal/catalog/adapters/postgres/*.go                         # SQL excludes adult rows unless access was granted
  internal/playback/application/service.go                        # keeps final server-side playback gate
  internal/admin/domain/admin.go                                  # adult/template permissions
  internal/admin/application/service.go                           # movie/series adult flag and template use cases
  internal/admin/adapters/http/handler.go                         # admin template handlers
  internal/admin/adapters/postgres/repository.go                  # persist/read adult flags and templates
  cmd/api/main.go                                                  # compose dependencies and routes
admin/src/main.tsx                                                 # template page and adult checkboxes in every create/edit form
admin/src/main.test.tsx                                            # Vitest request/UI coverage
app/src/main/java/com/tecnocable/go/
  domain/model/ParentalSettings.kt                                # safe settings DTO
  domain/model/ProfileTemplate.kt                                 # preset DTO
  domain/repository/ParentalRepository.kt                         # settings/grant/profile-lock operations
  domain/repository/ProfileManagementRepository.kt                # templates and template-based create command
  data/remote/tv/TvDtos.kt                                        # wire DTOs
  data/remote/tv/TecnocableGoTvApi.kt                             # Retrofit endpoints/header use
  data/remote/tv/TvRemoteDataSource.kt                            # remote port
  data/remote/tv/RemoteParentalRepository.kt                     # settings and ephemeral grant state
  data/remote/tv/RemoteProfileManagementRepository.kt             # template query/create mapping
  data/remote/tv/RemoteProfileRepository.kt                       # profile-selection lock
  presentation/screens/profiles/ProfilesViewModel.kt              # adult-selection PIN gate
  presentation/screens/profiles/ProfileManagementViewModel.kt     # optional PIN setup and normal profile creation
  presentation/screens/profiles/ProfileManagementScreen.kt        # preset cards/settings/4-digit UX
  presentation/screens/player/PlayerViewModel.kt                  # clear/renew adult grant result handling
  presentation/navigation/TecnocableNavHost.kt                    # background/session lock hooks
  src/test/...                                                     # unit tests for mappers, state and policies
```

### Task 1: Persist settings and Netflix-style profile templates safely

**Files:**
- Create: `backend/migrations/000022_parental_settings_and_profile_templates.sql`
- Create: `backend/internal/profile/domain/settings.go`
- Modify: `backend/internal/profile/adapters/postgres/repository.go`
- Test: `backend/internal/profile/application/service_test.go`

**Consumes:** Existing `profiles`, `parental_pins` and `authdomain.ProfileType` tables/types.

**Produces:** `profiledomain.ParentalSettings`, `profiledomain.ProfileTemplate`, and repository methods `GetSettings`, `UpdateSettings`, `ListEnabledTemplates`, `ListTemplates`, `SaveTemplate`, and `UpdateTemplate`.

- [ ] **Step 1: Add failing repository/service tests for defaults and template invariants.**

```go
func TestSettingsDefaultToAdultContentDisabled(t *testing.T) {
    settings := settingsMemory{}.GetOrCreate("customer-1")
    if settings.AdultContentEnabled || !settings.LockAdultProfile {
        t.Fatalf("unsafe defaults: %+v", settings)
    }
}

func TestTemplateRejectsKidsAtAdultMaturity(t *testing.T) {
    _, err := profiledomain.NewProfileTemplate(
        "id", "kids-18", "Niños", authdomain.ProfileKids,
        profiledomain.Maturity18, "green", 1, true,
    )
    if !errors.Is(err, profiledomain.ErrInvalidTemplate) {
        t.Fatalf("err=%v, want invalid template", err)
    }
}
```

- [ ] **Step 2: Run the focused tests and verify they fail because settings/templates do not exist.**

Run: `cd backend && go test ./internal/profile/application -run 'TestSettingsDefault|TestTemplateRejects' -count=1`

Expected: FAIL with missing `ParentalSettings`/`NewProfileTemplate` symbols.

- [ ] **Step 3: Add migration 000022 with fail-closed defaults and idempotent seeds.**

```sql
-- +goose Up
CREATE TABLE parental_settings (
    customer_ref TEXT PRIMARY KEY,
    adult_content_enabled BOOLEAN NOT NULL DEFAULT FALSE,
    lock_adult_profile BOOLEAN NOT NULL DEFAULT TRUE,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE profile_templates (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    slug TEXT NOT NULL UNIQUE CHECK (slug ~ '^[a-z0-9-]{1,40}$'),
    name TEXT NOT NULL CHECK (char_length(name) BETWEEN 1 AND 40),
    profile_type TEXT NOT NULL CHECK (profile_type IN ('ADULT', 'KIDS')),
    maturity_level SMALLINT NOT NULL CHECK (maturity_level IN (0, 7, 13, 16, 18)),
    avatar_key TEXT NOT NULL CHECK (avatar_key IN ('cyan','blue','violet','orange','green')),
    display_order INTEGER NOT NULL DEFAULT 0,
    enabled BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (profile_type = 'ADULT' OR maturity_level < 18)
);

INSERT INTO profile_templates(slug,name,profile_type,maturity_level,avatar_key,display_order)
VALUES
  ('adulto','Adulto','ADULT',18,'violet',10),
  ('adolescente','Adolescente','KIDS',16,'blue',20),
  ('ninos','Niños','KIDS',7,'green',30)
ON CONFLICT (slug) DO NOTHING;

INSERT INTO categories(slug,name,is_adult,display_order,published)
VALUES ('adultos','Adultos',TRUE,9990,FALSE)
ON CONFLICT (slug) DO UPDATE SET is_adult=TRUE, updated_at=now();

-- +goose Down
DROP TABLE IF EXISTS profile_templates;
DROP TABLE IF EXISTS parental_settings;
```

The seeded `Adultos` category is deliberately unpublished. A catalog manager must publish it after loading real content; it will still be invisible until the customer opts in and unlocks it.

- [ ] **Step 4: Define immutable domain values and validate them at the boundary.**

```go
type ParentalSettings struct {
    CustomerRef         string
    PINConfigured       bool
    AdultContentEnabled bool
    LockAdultProfile    bool
}

type ProfileTemplate struct {
    ID, Slug, Name, AvatarKey string
    Type                       authdomain.ProfileType
    MaturityLevel              MaturityLevel
    DisplayOrder               int
    Enabled                    bool
}

func NewProfileTemplate(id, slug, name string, kind authdomain.ProfileType,
    maturity MaturityLevel, avatar string, order int, enabled bool) (ProfileTemplate, error) {
    if !validProfileTemplate(slug, name, kind, maturity, avatar) {
        return ProfileTemplate{}, ErrInvalidTemplate
    }
    return ProfileTemplate{ID:id, Slug:slug, Name:name, Type:kind,
        MaturityLevel:maturity, AvatarKey:avatar, DisplayOrder:order, Enabled:enabled}, nil
}
```

`validProfileTemplate` must reuse the profile avatar/type/maturity rules and reject `KIDS + 18`; it must not inspect a category name.

- [ ] **Step 5: Implement PostgreSQL reads/writes with settings created on demand.**

```sql
INSERT INTO parental_settings(customer_ref) VALUES ($1)
ON CONFLICT (customer_ref) DO NOTHING;

SELECT s.customer_ref, EXISTS(SELECT 1 FROM parental_pins p WHERE p.customer_ref=s.customer_ref),
       s.adult_content_enabled, s.lock_adult_profile
FROM parental_settings s WHERE s.customer_ref=$1;
```

`UpdateSettings` must update only `adult_content_enabled`, `lock_adult_profile`, and `updated_at`; it never reads `parental_pins.pin_hash` into a response. `ListEnabledTemplates` orders `display_order, name`; Admin list also returns disabled templates.

- [ ] **Step 6: Run migration and focused backend tests.**

Run: `cd backend && go test ./internal/profile/... -count=1`

Expected: PASS. In an integration environment, run the project migration command and verify `SELECT * FROM parental_settings` contains no row until a customer first queries settings, and all created rows start with `adult_content_enabled=false`.

- [ ] **Step 7: Review only the changed task paths.**

Run: `git diff --check -- backend/migrations/000022_parental_settings_and_profile_templates.sql backend/internal/profile`

Expected: no whitespace errors. Do not stage or commit while unrelated worktree changes remain.

### Task 2: Make profile creation work without a PIN, while protecting sensitive changes

**Files:**
- Modify: `backend/internal/profile/application/service.go`
- Modify: `backend/internal/profile/adapters/postgres/repository.go`
- Modify: `backend/internal/profile/adapters/http/handler.go`
- Modify: `backend/cmd/api/main.go`
- Test: `backend/internal/profile/application/service_test.go`
- Test: `backend/internal/profile/adapters/http/mutations_test.go`

**Consumes:** Task 1 `ParentalSettings`, templates, existing Redis `GrantStore` and Argon2 PIN hasher.

**Produces:** `GetSettings`, `UpdateSettings`, `ListTemplates`, an optional opaque grant on profile mutation, and a single `MutationNeedsGrant` policy used by the HTTP handler and service.

- [ ] **Step 1: Write failing service tests for the four profile paths.**

```go
func TestCreateKidsProfileWithoutPINWhenAdultContentDisabled(t *testing.T) {
    service := newProfileService(settings{AdultContentEnabled:false})
    _, err := service.Create(ctx, "customer-1", Command{Name:"Mia", Type:authdomain.ProfileKids})
    if err != nil { t.Fatalf("create: %v", err) }
}

func TestCreateAdultProfileWithoutPINDoesNotEnableAdultCatalog(t *testing.T) {
    service := newProfileService(settings{AdultContentEnabled:false})
    _, err := service.Create(ctx, "customer-1", Command{Name:"Papá", Type:authdomain.ProfileAdult})
    if err != nil { t.Fatal(err) }
    got, _ := service.GetSettings(ctx, "customer-1")
    if got.AdultContentEnabled { t.Fatal("adult catalog was silently enabled") }
}

func TestProfileMutationNeedsGrantAfterAdultProtectionEnabled(t *testing.T) {
    service := newProfileService(settings{AdultContentEnabled:true})
    err := service.AuthorizeMutation(ctx, "customer-1", "")
    if !errors.Is(err, ErrParentalAuthorizationRequired) { t.Fatalf("err=%v", err) }
}

func TestKidsCannotRequestMaturity18(t *testing.T) {
    _, err := normalizeCommand(Command{Type:authdomain.ProfileKids, Name:"Leo", MaturityLevel:profiledomain.Maturity18, MaturityLevelSet:true})
    if !errors.Is(err, ErrValidation) { t.Fatalf("err=%v", err) }
}
```

- [ ] **Step 2: Run them to establish the current regression.**

Run: `cd backend && go test ./internal/profile/application -run 'TestCreateKidsProfileWithout|TestCreateAdultProfileWithout|TestProfileMutationNeeds|TestKidsCannot' -count=1`

Expected: FAIL because profile mutation is gated in HTTP unconditionally and the service permits a KIDS level 18 command.

- [ ] **Step 3: Put the authorization decision in the application service, not in a UI branch.**

```go
func (s Service) MutationNeedsGrant(ctx context.Context, customerRef string) (bool, error) {
    settings, err := s.GetSettings(ctx, customerRef)
    if err != nil { return false, err }
    return settings.AdultContentEnabled, nil
}

func (s Service) AuthorizeMutation(ctx context.Context, customerRef, token string) error {
    required, err := s.MutationNeedsGrant(ctx, customerRef)
    if err != nil || !required { return err }
    valid, err := s.Valid(ctx, customerRef, strings.TrimSpace(token))
    if err != nil || !valid { return ErrParentalAuthorizationRequired }
    return nil
}
```

Use `AuthorizeMutation` before `Create`/`Update` only after decoding and normalizing the requested command. Normal creation/rename/avatar changes work when `adult_content_enabled=false`; once the adult catalog is enabled, a valid grant is required for profile mutation. This preserves the existing five-profile atomic limit in `CreateOwnedIfBelowLimit`.

- [ ] **Step 4: Make templates authoritative and validate profile types at the server.**

```go
type Command struct {
    Name string
    TemplateID string
    Type authdomain.ProfileType
    AvatarKey string
    MaturityLevel profiledomain.MaturityLevel
    MaturityLevelSet bool
}

func (s Service) ResolveCreateCommand(ctx context.Context, command Command) (Command, error) {
    if command.TemplateID == "" { return normalizeCommand(command) }
    template, err := s.templates.GetEnabled(ctx, command.TemplateID)
    if err != nil { return Command{}, ErrValidation }
    command.Type, command.AvatarKey = template.Type, template.AvatarKey
    command.MaturityLevel, command.MaturityLevelSet = template.MaturityLevel, true
    return normalizeCommand(command)
}
```

`normalizeCommand` and `normalizeUpdateCommand` must reject every KIDS maturity level `>= Maturity18`. `auth/adapters/postgres/repository.go` must also select and scan `maturity_level` in `EnsurePrincipal`; the current principal response loses this value by selecting only six columns.

- [ ] **Step 5: Replace handler-wide `requireGrant` with per-request service authorization and expose settings/templates.**

```go
func (handler Handler) Create(w http.ResponseWriter, r *http.Request) {
    input := createProfileRequest{}
    if !decodeJSON(w, r, &input) { invalidProfile(w); return }
    customer := authhttp.CustomerRef(r.Context())
    command, err := handler.mutations.ResolveCreateCommand(r.Context(), toCommand(input))
    if err == nil { err = handler.mutations.AuthorizeMutation(r.Context(), customer, r.Header.Get("X-Parental-Grant")) }
    if err != nil { writeMutationError(w, err); return }
    profile, err := handler.mutations.Create(r.Context(), customer, command)
    if err != nil { writeMutationError(w, err); return }
    writeJSON(w, http.StatusCreated, profileResponse(profile))
}
```

Add `GET /v1/parental/settings`, `PUT /v1/parental/settings`, and `GET /v1/profile-templates` to the protected routes in `cmd/api/main.go`. `PUT` always requires a currently valid grant, checks `PINConfigured` before allowing `adult_content_enabled=true`, returns `PARENTAL_SETUP_REQUIRED` if no PIN exists, and revokes grants when adult content is disabled. Keep both PIN/grant rate limiters on the existing endpoints.

- [ ] **Step 6: Add HTTP contract tests, including status codes.**

```go
func TestCreateKidsProfileWithoutGrantWhenAdultCatalogDisabled(t *testing.T) {
    response := executeProfileRequest(t, http.MethodPost, "/v1/profiles", "", `{"name":"Mia","type":"KIDS","maturity_level":7}`)
    if response.Code != http.StatusCreated { t.Fatalf("status=%d body=%s", response.Code, response.Body.String()) }
}
func TestCreateProfileRequiresGrantWhenAdultCatalogEnabled(t *testing.T) {
    response := executeProfileRequest(t, http.MethodPost, "/v1/profiles", "", `{"name":"Papá","type":"ADULT","maturity_level":18}`)
    assertErrorCode(t, response, http.StatusForbidden, "PARENTAL_AUTHORIZATION_REQUIRED")
}
func TestEnableAdultCatalogWithoutPINReturnsSetupRequired(t *testing.T) {
    response := executeProfileRequest(t, http.MethodPut, "/v1/parental/settings", "valid-grant", `{"adult_content_enabled":true,"lock_adult_profile":true}`)
    assertErrorCode(t, response, http.StatusForbidden, "PARENTAL_SETUP_REQUIRED")
}
func TestSettingsNeverContainPinOrHash(t *testing.T) {
    response := executeProfileRequest(t, http.MethodGet, "/v1/parental/settings", "", "")
    var body map[string]json.RawMessage
    if err := json.NewDecoder(response.Body).Decode(&body); err != nil { t.Fatal(err) }
    if len(body) != 3 || body["pin"] != nil || body["pin_hash"] != nil { t.Fatalf("unsafe response: %v", body) }
}
```

Use a real JSON decode assertion in `TestSettingsNeverContainPinOrHash`, not a substring check. Verify invalid template IDs and a template/type mismatch return `400 INVALID_REQUEST`.

- [ ] **Step 7: Run profile tests and inspect the public surface.**

Run: `cd backend && go test ./internal/profile/... ./internal/auth/... -count=1`

Expected: PASS. Then run `git diff --check -- backend/internal/profile backend/internal/auth backend/cmd/api/main.go` and keep the worktree unstaged.

### Task 3: Gate adult catalog data before it reaches the TV

**Files:**
- Create: `backend/internal/catalog/application/access.go`
- Modify: `backend/internal/catalog/application/service.go`
- Modify: `backend/internal/catalog/application/movies.go`
- Modify: `backend/internal/catalog/adapters/http/handler.go`
- Modify: `backend/internal/catalog/adapters/http/movie_handler.go`
- Modify: `backend/internal/catalog/adapters/postgres/repository.go`
- Modify: `backend/internal/catalog/adapters/postgres/movie_repository.go`
- Modify: `backend/internal/catalog/adapters/postgres/series_repository.go`
- Test: `backend/internal/catalog/application/*_test.go`
- Test: `backend/internal/catalog/adapters/http/*_test.go`
- Test: `backend/internal/catalog/adapters/postgres/repository_sql_test.go`

**Consumes:** Task 2 settings/grant service and all existing maturity SQL.

**Produces:** `AdultAccess{Allowed bool}`, passed to every catalog repository call; adult rows only enter a response if the account opted in, the token is valid, and the profile is adult-capable.

- [ ] **Step 1: Write the policy tests before changing SQL.**

```go
func TestAdultAccessRequiresEnabledSettingAndValidGrant(t *testing.T) {
    tests := []struct{ enabled, grant, want bool }{
        {false, true, false}, {true, false, false}, {true, true, true},
    }
    for _, tt := range tests {
        got, _ := policy.Resolve(ctx, "customer-1", "token", tt.enabled)
        if got.Allowed != tt.want { t.Fatalf("got=%v want=%v", got.Allowed, tt.want) }
    }
}

func TestKidsProfileNeverGetsAdultAccessEvenWithAccountGrant(t *testing.T) {
    got, _ := policy.ResolveForProfile(ctx, adultEnabledGrant, kidsProfile)
    if got.Allowed { t.Fatal("kids profile received adult access") }
}
```

- [ ] **Step 2: Verify the current catalog leaks adult metadata to an adult profile.**

Run: `cd backend && go test ./internal/catalog/... -run 'TestAdultAccess|TestKidsProfileNever' -count=1`

Expected: FAIL because `AdultAccess` does not exist and current repositories only compare maturity.

- [ ] **Step 3: Create a dedicated access resolver that validates the opaque header once.**

```go
type AdultAccess struct { Allowed bool }

type ParentalAccess interface {
    GetSettings(context.Context, string) (profiledomain.ParentalSettings, error)
    Valid(context.Context, string, string) (bool, error)
}

func (p AccessPolicy) Resolve(ctx context.Context, customerRef, grant string, profile domain.Profile) (AdultAccess, error) {
    if profile.Type != authdomain.ProfileAdult || profile.MaturityLevel < profiledomain.Maturity18 {
        return AdultAccess{}, nil
    }
    settings, err := p.parental.GetSettings(ctx, customerRef)
    if err != nil || !settings.AdultContentEnabled { return AdultAccess{}, err }
    valid, err := p.parental.Valid(ctx, customerRef, strings.TrimSpace(grant))
    return AdultAccess{Allowed: err == nil && valid}, err
}
```

For an absent/invalid grant, return `Allowed:false`, not a 403, for lists. This allows the TV to show a single locked “Adultos” entry without exposing titles. For a direct adult detail, return 404/`CONTENT_UNAVAILABLE` when access is false so content IDs cannot be enumerated.

- [ ] **Step 4: Extend catalog ports so authorization cannot be accidentally omitted.**

```go
type Query struct {
    CustomerRef string
    ProfileID string
    AdultAccess AdultAccess
}

type MovieRepository interface {
    ListMovies(context.Context, Query) ([]domain.Movie, error)
    GetMovie(context.Context, Query, string) (domain.Movie, error)
    ListTopMovies(context.Context, Query, int) ([]domain.RankedMovie, error)
}
```

Apply the same `Query` to channel/category/series ports. Update all test doubles at compile time; there must be no alternate three-string function that skips `AdultAccess`.

- [ ] **Step 5: Make SQL enforce the access flag alongside maturity.**

For movies, use this eligibility predicate and bind `$3` to `query.AdultAccess.Allowed`:

```sql
AND content_maturity_level(m.age_rating, m.is_adult) <= p.maturity_level
AND (NOT m.is_adult OR $3::boolean)
```

For channels, use the effective adult expression already used by playback:

```sql
AND (
  NOT (c.is_adult OR cat.is_adult)
  OR $3::boolean
)
```

For series and episodes, use `s.is_adult OR e.is_adult`; for categories use `NOT c.is_adult OR $3::boolean`. Keep the existing maturity predicates as a second, independent defense. Top 10 uses the same movie predicate so adult movies do not leak a ranking card. Query placeholders must be renumbered consistently in every list and detail query; update `repository_sql_test.go` to assert both predicates.

- [ ] **Step 6: Parse the parental grant only at HTTP boundaries.**

```go
grant := strings.TrimSpace(request.Header.Get("X-Parental-Grant"))
query, err := handler.catalogQuery(request.Context(), authhttp.CustomerRef(request.Context()), profileID, grant)
if err != nil { writeCatalogError(response, err); return }
items, err := handler.movies.ListMovies(request.Context(), query)
```

Use the identical helper for channels, categories, movies, series, detail endpoints, and Top 10. The header is never echoed in JSON, logs, errors, analytics, or URLs.

- [ ] **Step 7: Preserve the final playback gate and make its condition explicit.**

Update `backend/internal/playback/application/service.go` tests so all three conditions are required for 18+ playback: `profile.Type == ADULT`, `profile.MaturityLevel == 18`, and `grant` valid for an account with `adult_content_enabled=true`. Return `PARENTAL_SETUP_REQUIRED` when no PIN, `PARENTAL_AUTHORIZATION_REQUIRED` for absent/expired grant, and `CONTENT_UNAVAILABLE` for a KIDS profile. Do not rely on catalog filtering for playback safety.

- [ ] **Step 8: Run the catalog/playback suite.**

Run: `cd backend && go test ./internal/catalog/... ./internal/playback/... -count=1`

Expected: PASS, including direct movie/episode requests and Top 10 when a grant is absent or belongs to another customer.

- [ ] **Step 9: Check the SQL change mechanically.**

Run: `git diff --check -- backend/internal/catalog backend/internal/playback`

Expected: no whitespace errors; review that every `is_adult` query received the access predicate.

### Task 4: Retain and clarify the device-code generator without conflating it with PINs

**Files:**
- Modify: `backend/internal/auth/application/device_authorization.go`
- Test: `backend/internal/auth/application/device_authorization_test.go`
- Modify: `admin/src/main.tsx`
- Test: `admin/src/main.test.tsx`

**Consumes:** Existing device authorization store and Admin activation form.

**Produces:** Clear “Código de vinculación” terminology and tests proving the short-lived activation mechanism is independent from `parental_pins` and grants.

- [ ] **Step 1: Add the failing device authorization test.**

```go
func TestBeginDeviceAuthorizationDoesNotCreateParentalData(t *testing.T) {
    store := &deviceStoreStub{}
    authorization, err := newDeviceService(store).Begin(ctx, "Sala", "ANDROID_TV")
    if err != nil { t.Fatal(err) }
    if authorization.DeviceCode == "" || authorization.UserCode == "" { t.Fatal("missing device code") }
    if store.parentalWrites != 0 || store.grantWrites != 0 { t.Fatal("device pairing touched parental state") }
}
```

- [ ] **Step 2: Run it before implementation.**

Run: `cd backend && go test ./internal/auth/application -run TestBeginDeviceAuthorizationDoesNotCreateParentalData -count=1`

Expected: FAIL until the test double and explicit boundary are added.

- [ ] **Step 3: Keep the interface separate and make names unambiguous.**

Do not import `internal/profile` in `device_authorization.go`. Retain `DeviceAuthorizationRecord`, `DeviceCode`, and `UserCode`; add this comment above `Begin`:

```go
// Begin creates a one-time device pairing credential. It is intentionally
// independent from parental PINs and must never authorize restricted content.
```

In `admin/src/main.tsx`, rename user-facing copy to “Código de vinculación del televisor” and “El código vence y se usa una sola vez; no es tu PIN parental.” Keep the form password field as account authentication only.

- [ ] **Step 4: Run backend and Admin tests.**

Run: `cd backend && go test ./internal/auth/... -count=1 && cd ../admin && npm test -- --run`

Expected: PASS.

- [ ] **Step 5: Check only these paths.**

Run: `git diff --check -- backend/internal/auth/application/device_authorization.go admin/src/main.tsx admin/src/main.test.tsx`

Expected: no errors.

### Task 5: Add admin-only template management and complete adult classification APIs

**Files:**
- Modify: `backend/internal/admin/domain/admin.go`
- Modify: `backend/internal/admin/application/service.go`
- Modify: `backend/internal/admin/adapters/http/handler.go`
- Modify: `backend/internal/admin/adapters/postgres/repository.go`
- Modify: `backend/cmd/api/main.go`
- Test: `backend/internal/admin/domain/admin_test.go`
- Test: `backend/internal/admin/application/service_test.go`
- Test: `backend/internal/admin/adapters/http/handler_test.go`

**Consumes:** Task 1 templates and the pre-existing `is_adult` columns on categories, channels, movies, series and episodes.

**Produces:** Admin template CRUD and a complete `adult` field in create/list/update responses for movies and series as well as the already-supported channels/categories.

- [ ] **Step 1: Add permission tests first.**

```go
func TestOnlySuperAdminCanManageRestrictedConfiguration(t *testing.T) {
    if !domain.RoleSuperAdmin.Allows(domain.PermissionManageProfileTemplates) { t.Fatal("super admin denied") }
    if domain.RoleContentManager.Allows(domain.PermissionManageProfileTemplates) { t.Fatal("content manager allowed") }
    if domain.RoleContentManager.Allows(domain.PermissionClassifyAdultContent) { t.Fatal("content manager allowed") }
}
```

- [ ] **Step 2: Run to prove the permissions are absent.**

Run: `cd backend && go test ./internal/admin/domain -run TestOnlySuperAdminCanManageRestrictedConfiguration -count=1`

Expected: FAIL with undefined permissions.

- [ ] **Step 3: Add explicit permissions and preserve ordinary catalog roles.**

```go
const (
    PermissionManageProfileTemplates Permission = "MANAGE_PROFILE_TEMPLATES"
    PermissionClassifyAdultContent   Permission = "CLASSIFY_ADULT_CONTENT"
)

func (role Role) Allows(permission Permission) bool {
    if role == RoleSuperAdmin { return true }
    if role == RoleContentManager { return permission == PermissionManageCatalog }
    if role == RoleSupport { return permission == PermissionReadCustomers }
    return false
}
```

For create/update category/channel/movie/series, require `PermissionClassifyAdultContent` only when the submitted `adult` field is true or changes from/to true; other metadata remains available to `CONTENT_MANAGER`. Write audit metadata `{ "adult": true|false }` without source URLs or PIN data.

- [ ] **Step 4: Thread `Adult` through movie and series DTOs, commands, services, and SQL.**

```go
type Movie struct {
    Adult bool `json:"adult"`
}
type Series struct {
    Adult bool `json:"adult"`
}
type CreateMovieCommand struct {
    Adult bool `json:"adult"`
}
type UpdateMovieCommand struct {
    Adult *bool `json:"adult"`
}
type CreateSeriesCommand struct {
    Adult bool `json:"adult"`
}
type UpdateSeriesCommand struct {
    Adult *bool `json:"adult"`
}
```

Modify these exact persistence points:

```sql
-- SaveMovie / ListMovies / UpdateMovie
INSERT INTO movies (..., is_adult, published, featured, priority) VALUES (..., $22, $23, $24, $25);
UPDATE movies SET ..., is_adult=COALESCE($15,is_adult), updated_at=now() ...;

-- SaveSeries / ListSeries / UpdateSeries
INSERT INTO series (..., is_adult, published, featured, priority) VALUES (..., $18, $19, $20, $21);
UPDATE series SET ..., is_adult=COALESCE($15,is_adult), updated_at=now() ...;
```

Use the real new placeholder numbers after editing the full queries, then scan `is_adult` into the returned DTO. `Adult=true` forces the effective maturity to 18 through the already-existing `content_maturity_level` function; do not overwrite the editor’s `age_rating` label.

- [ ] **Step 5: Enforce category/channel consistency without duplicating security.**

For a channel, calculate `effectiveAdult := command.Adult || category.Adult` in the service after looking up the selected category. Persist the explicit channel checkbox; catalog/playback continue using `channel.is_adult OR category.is_adult`. When category Adultos is selected, the Admin UI checks and disables the channel box with text “Heredado de la categoría Adultos”. A general category can still contain an explicitly adult channel, which remains gated.

- [ ] **Step 6: Add template management use cases and routes.**

```text
GET    /v1/admin/profile-templates
POST   /v1/admin/profile-templates
PATCH  /v1/admin/profile-templates/{template_id}
```

The service requires `PermissionManageProfileTemplates`, validates `KIDS < 18`, writes audit actions `PROFILE_TEMPLATE_CREATED`/`PROFILE_TEMPLATE_UPDATED`, and never accepts `customer_ref` on these routes. Register reads with `adminProtected` and mutations with `adminMutation` in `cmd/api/main.go`.

- [ ] **Step 7: Add application and HTTP tests for all requested flags.**

```go
func TestCreateMoviePersistsAdultFlag(t *testing.T) {
    repository := &adminRepositoryStub{}
    service := NewService(repository)
    _, err := service.CreateMovie(ctx, superAdmin, CreateMovieCommand{Title:"Prueba", PlaybackURL:"https://cdn.test/a.m3u8", SourceType:"HLS", Adult:true})
    if err != nil || !repository.savedMovie.Adult { t.Fatalf("err=%v adult=%v", err, repository.savedMovie.Adult) }
}
func TestUpdateSeriesCanClearAdultFlagOnlyForSuperAdmin(t *testing.T) {
    adult := false
    _, err := NewService(&adminRepositoryStub{}).UpdateSeries(ctx, contentManager, "series-1", UpdateSeriesCommand{Adult:&adult})
    if !errors.Is(err, ErrForbidden) { t.Fatalf("err=%v", err) }
}
func TestAdultCategoryMakesChannelEffectiveAdult(t *testing.T) {
    repository := &adminRepositoryStub{category:Category{ID:"cat-1", Adult:true}}
    _, err := NewService(repository).CreateChannel(ctx, superAdmin, CreateChannelCommand{CategoryID:"cat-1", Name:"Canal", PlaybackURL:"https://cdn.test/live.m3u8"})
    if err != nil || !repository.savedChannel.Adult { t.Fatalf("err=%v adult=%v", err, repository.savedChannel.Adult) }
}
func TestTemplateCRUDRejectsKidsMaturity18(t *testing.T) {
    response := executeAdminRequest(t, http.MethodPost, "/v1/admin/profile-templates", `{"slug":"kids-18","name":"Niños","profile_type":"KIDS","maturity_level":18,"avatar_key":"green"}`)
    assertAdminErrorCode(t, response, http.StatusBadRequest, "INVALID_REQUEST")
}
```

Add a handler test that an Admin response includes `"adult":true` for a movie and series. That prevents the React checkbox from silently resetting an existing restricted item.

- [ ] **Step 8: Run Admin backend checks.**

Run: `cd backend && go test ./internal/admin/... -count=1`

Expected: PASS.

- [ ] **Step 9: Review no source URL or PIN appears in audit metadata.**

Run: `rg -n 'PIN|pin_hash|PlaybackURL|source_url' backend/internal/admin`

Expected: no new template/adult audit entry includes a PIN/hash or a playback URL.

### Task 6: Finish the Admin web UX for Adultos and profile presets

**Files:**
- Modify: `admin/src/main.tsx`
- Create: `admin/src/main.test.tsx` (if the repository does not already contain it)
- Modify: `admin/src/styles.css` only if existing utility classes cannot render the explanatory disabled checkbox
- Test: `admin/src/main.test.tsx`

**Consumes:** Task 5 Admin routes, `adult` DTO fields, role values `SUPER_ADMIN`, `CONTENT_MANAGER`, `SUPPORT`.

**Produces:** A “Perfiles predefinidos” Admin page and a clear adult toggle at category/channel/movie/series creation and editing.

- [ ] **Step 1: Write failing Vitest cases using mocked `request`.**

```tsx
it("sends adult:true when a super admin creates a movie", async () => {
  render(<MovieForm session={superAdmin} onDone={vi.fn()} />)
  await user.click(screen.getByLabelText("Contenido para adultos"))
  await user.click(screen.getByRole("button", { name: "Guardar película" }))
  expect(requestBodyFor("/admin/movies")).toMatchObject({ adult: true })
})

it("shows the preset page only to SUPER_ADMIN", () => {
  render(<Nav role="CONTENT_MANAGER" page="dashboard" onPage={vi.fn()} />)
  expect(screen.queryByText("Perfiles predefinidos")).toBeNull()
})
```

- [ ] **Step 2: Run the test file.**

Run: `cd admin && npm test -- --run src/main.test.tsx`

Expected: FAIL because movie/series forms have no `adult` state and there is no template navigation item.

- [ ] **Step 3: Add adult state to every relevant type and form.**

```ts
type AdminMovie = {
  id: string;
  title: string;
  description?: string;
  year: number;
  age_rating?: string;
  published: boolean;
  featured: boolean;
  priority: number;
  source_status: string;
  adult: boolean;
};
type AdminSeries = {
  id: string;
  title: string;
  description: string;
  year: number;
  age_rating: string;
  published: boolean;
  featured: boolean;
  priority: number;
  adult: boolean;
};
```

Add `const [adult, setAdult] = useState(false)` in `MovieForm` and `SeriesAdmin` creation state; include `adult` in their POST JSON. Add the same checkbox to `MovieEditDialog` and `SeriesEditDialog`, initialized from the item and sent as `{ adult }` in PATCH. The existing Categories and channel edit modal retain their checkbox; add it to the channel **creation** form, which currently omits the field despite backend support.

Use this shared label and helper text next to all four resource forms:

```tsx
<label className="check-field">
  <input type="checkbox" checked={adult} onChange={(event) => setAdult(event.target.checked)} />
  <span>Contenido para adultos</span>
  <small>Solo perfiles adultos con PIN podrán verlo.</small>
</label>
```

For Adultos category selection in Channels, set `adult=true`, render the input disabled, and state that it is inherited. Do not infer adult status from a typed category name.

- [ ] **Step 4: Add the templates page and role-aware navigation.**

```tsx
const items = [
  ["Dashboard", "dashboard"],
  ...(role === "SUPPORT" ? [] : catalog),
  ...(role === "SUPER_ADMIN" ? [["Perfiles predefinidos", "profile-templates"] : []),
  ...(role === "SUPER_ADMIN" || role === "SUPPORT" ? [["Clientes", "customers"]] : []),
  ...(role === "SUPER_ADMIN" ? [["Administración", "administrators"]] : []),
]
```

`ProfileTemplates` loads `/admin/profile-templates`, has create/edit fields name, profile type, permitted maturity, avatar, order and enabled. Changing type to `KIDS` removes level 18 from its select options before submit. It does not contain PIN, customer selection, reset, or direct profile assignment controls.

- [ ] **Step 5: Make restricted content visible to operators without leaking it to customers.**

Show a compact `Contenido adulto` status pill in list rows for categories, channels, movies and series. It is an Admin-only management indication; it does not modify public catalog payloads. Render the adult checkbox read-only/hidden for a `CONTENT_MANAGER` and show “Solo Super Admin puede clasificar contenido adulto” rather than making a request that will predictably fail.

- [ ] **Step 6: Run typecheck, UI tests and production build.**

Run: `cd admin && npm test -- --run && npm run build`

Expected: PASS; `tsc -b` accepts all `adult` fields and the production Vite bundle is produced.

- [ ] **Step 7: Check scope of the client change.**

Run: `git diff --check -- admin/src/main.tsx admin/src/main.test.tsx admin/src/styles.css`

Expected: no whitespace errors and no unrelated Admin page changes.

### Task 7: Extend Android data/domain models without persisting parental permission

**Files:**
- Create: `app/src/main/java/com/tecnocable/go/domain/model/ParentalSettings.kt`
- Create: `app/src/main/java/com/tecnocable/go/domain/model/ProfileTemplate.kt`
- Modify: `app/src/main/java/com/tecnocable/go/domain/repository/ParentalRepository.kt`
- Modify: `app/src/main/java/com/tecnocable/go/domain/repository/ProfileManagementRepository.kt`
- Modify: `app/src/main/java/com/tecnocable/go/data/remote/tv/TvDtos.kt`
- Modify: `app/src/main/java/com/tecnocable/go/data/remote/tv/TecnocableGoTvApi.kt`
- Modify: `app/src/main/java/com/tecnocable/go/data/remote/tv/TvRemoteDataSource.kt`
- Modify: `app/src/main/java/com/tecnocable/go/data/remote/tv/RemoteParentalRepository.kt`
- Modify: `app/src/main/java/com/tecnocable/go/data/remote/tv/RemoteProfileManagementRepository.kt`
- Modify: `app/src/main/java/com/tecnocable/go/data/remote/tv/RemoteProfileRepository.kt`
- Test: `app/src/test/java/com/tecnocable/go/data/remote/tv/RemoteParentalRepositoryTest.kt`
- Test: `app/src/test/java/com/tecnocable/go/data/remote/tv/RemoteProfileManagementRepositoryTest.kt`

**Consumes:** Task 2 public endpoints and Task 3 optional request header.

**Produces:** Safe typed settings/templates and a process-memory-only grant used for adult requests.

- [ ] **Step 1: Write mapper tests before adding Retrofit methods.**

```kotlin
@Test fun `settings maps without a pin value`() = runTest {
    remote.settingsResult = ParentalSettingsDto(true, true, true)
    assertEquals(
        ParentalSettings(pinConfigured = true, adultContentEnabled = true, lockAdultProfile = true),
        repository.getSettings().valueOrThrow(),
    )
}

@Test fun `template create sends only template id and name`() = runTest {
    repository.createProfile(CreateProfileCommand(name = "Mia", templateId = "kids-id"))
    assertEquals(CreateProfileDto(name = "Mia", templateId = "kids-id"), remote.lastCreate)
}
```

- [ ] **Step 2: Run the focused Android unit tests.**

Run: `./gradlew :app:testDebugUnitTest --tests '*RemoteParentalRepositoryTest' --tests '*RemoteProfileManagementRepositoryTest'`

Expected: FAIL because the settings/template DTOs and methods do not exist.

- [ ] **Step 3: Define immutable models and API DTOs.**

```kotlin
data class ParentalSettings(
    val pinConfigured: Boolean,
    val adultContentEnabled: Boolean,
    val lockAdultProfile: Boolean,
)

data class ProfileTemplate(
    val id: String,
    val slug: String,
    val name: String,
    val type: ProfileType,
    val maturityLevel: MaturityLevel,
    val avatarKey: String,
    val displayOrder: Int,
)
```

Add `ParentalSettingsDto`, `UpdateParentalSettingsDto`, `ProfileTemplateDto`, and `ProfileTemplatesDto` with `@SerialName` matching the API. `CreateProfileDto` gets nullable `template_id`; when non-null, the repository sends no mutable type/maturity override fields.

- [ ] **Step 4: Make the repositories expose settings and templates.**

```kotlin
interface ParentalRepository {
    suspend fun getSettings(): AppResult<ParentalSettings>
    suspend fun updateSettings(settings: ParentalSettings): AppResult<Unit>
    suspend fun authorize(pin: String): AppResult<ParentalGrant>
    fun currentGrantTokenForPlayback(): String?
    fun clearGrant()
}

interface ProfileManagementRepository {
    suspend fun templates(): AppResult<List<ProfileTemplate>>
    suspend fun createProfile(command: CreateProfileCommand): AppResult<Profile>
    suspend fun updateProfile(profileId: String, command: UpdateProfileCommand): AppResult<Profile>
}
```

`RemoteParentalRepository.updateSettings` passes the current opaque grant in `X-Parental-Grant`; it maps `403 PARENTAL_SETUP_REQUIRED` and `403 PARENTAL_AUTHORIZATION_REQUIRED` to explicit `AppError` values. Extend `InMemoryParentalGrantStore` only with a `clear()` call; never use DataStore, SharedPreferences, logs, or saved state for the token or PIN.

- [ ] **Step 5: Make profile selection enforce the local adult-profile lock.**

When `RemoteProfileRepository.setActiveProfile` receives an adult profile and current settings have `adultContentEnabled && lockAdultProfile`, it returns a distinct `AppError.ParentalAuthorizationRequired` unless the in-memory grant is valid. This is a UX gate; Task 3 remains the authoritative server gate. A KIDS profile bypasses no restriction by selecting it because catalog queries still use that profile’s maturity.

- [ ] **Step 6: Run compile and focused tests.**

Run: `./gradlew :app:testDebugUnitTest --tests '*RemoteParentalRepositoryTest' --tests '*RemoteProfileManagementRepositoryTest'`

Expected: PASS. Then run `./gradlew :app:compileDebugKotlin` with no type errors.

- [ ] **Step 7: Inspect that sensitive data is not durable.**

Run: `rg -n 'parental.*(DataStore|SharedPreferences)|grant.*(DataStore|SharedPreferences)|pin.*(DataStore|SharedPreferences)' app/src/main/java`

Expected: only no matches for parental grant/PIN persistence; the existing ephemeral `InMemoryParentalGrantStore` remains the sole grant storage.

### Task 8: Rework TV profile management into optional PIN setup and preset selection

**Files:**
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/profiles/ProfileManagementViewModel.kt`
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/profiles/ProfileManagementScreen.kt`
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/profiles/ProfilesViewModel.kt`
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/profiles/ProfilesScreen.kt`
- Modify: `app/src/main/java/com/tecnocable/go/presentation/navigation/TecnocableNavHost.kt`
- Modify: `app/src/main/res/values/strings.xml`
- Test: `app/src/test/java/com/tecnocable/go/presentation/screens/profiles/ProfileManagementViewModelTest.kt`
- Test: `app/src/test/java/com/tecnocable/go/presentation/screens/profiles/ProfilesViewModelTest.kt`

**Consumes:** Task 7 settings, templates and AppErrors.

**Produces:** A TV-safe flow: choose preset → name/avatar → create; control parental is an explicit optional card; adult catalog activation requires chosen-and-confirmed PIN and a grant.

- [ ] **Step 1: Add failing state tests for optional PIN behavior.**

```kotlin
@Test fun `kids profile saves without showing pin when adult catalog is disabled`() = runTest {
    viewModel.startCreate(); viewModel.selectTemplate(kidsTemplate); viewModel.updateName("Mia")
    viewModel.submitDraft()
    assertEquals(1, managementRepository.createCalls)
    assertEquals(PinMode.NONE, viewModel.editingState().pinMode)
}

@Test fun `enable adult catalog requests set then confirm pin`() = runTest {
    viewModel.startEnableAdultCatalog()
    assertEquals(PinMode.SETUP, viewModel.editingState().pinMode)
    enter(viewModel, "1234"); viewModel.submitPin()
    enter(viewModel, "1234"); viewModel.submitPin()
    assertTrue(parentalRepository.settingsAdultEnabled)
}

@Test fun `kids has no adult maturity choice`() {
    assertFalse(allowedMaturityLevels(ProfileType.KIDS).contains(MaturityLevel.ADULT))
}
```

- [ ] **Step 2: Run the view-model tests.**

Run: `./gradlew :app:testDebugUnitTest --tests '*ProfileManagementViewModelTest' --tests '*ProfilesViewModelTest'`

Expected: FAIL because `selectTemplate`/`startEnableAdultCatalog` and the optional mutation path are absent.

- [ ] **Step 3: Model the UI with explicit settings and pending operation types.**

```kotlin
sealed interface PendingOperation {
    data class SaveProfile(val command: CreateProfileCommand) : PendingOperation
    data object EnableAdultCatalog : PendingOperation
    data object ChangeParentalSettings : PendingOperation
    data class SelectLockedAdultProfile(val profileId: String) : PendingOperation
}
```

Load profiles, templates and settings together. Do not put `pinInput`, `currentPin`, `nextPin`, an opaque grant, or the PIN hash in `StateFlow`; preserve the existing private in-memory buffers only until submission.

- [ ] **Step 4: Replace the unconditional unlock in `submitDraft`.**

```kotlin
fun submitDraft() {
    val command = draft.toCommandOrNull() ?: return showInvalidProfile()
    if (!settings.adultContentEnabled) return runMutation(PendingOperation.SaveProfile(command))
    if (parentalRepository.currentGrantTokenForPlayback() == null) {
        pendingOperation = PendingOperation.SaveProfile(command)
        beginPinEntry(PinMode.UNLOCK)
    } else runMutation(PendingOperation.SaveProfile(command))
}
```

`startEnableAdultCatalog` first checks `pinConfigured`. If false it enters `SETUP` → `NEW` → `CONFIRMATION`; after `setParentalPin` succeeds it asks the owner to enter that new PIN once to obtain a server grant, then calls `updateSettings(adultContentEnabled=true, lockAdultProfile=true)`. If the owner chooses “Ahora no”, it returns to the list and changes nothing. There is no generated/recoverable PIN screen.

- [ ] **Step 5: Implement remote-focusable visual flow.**

At the start of profile creation, show template cards: Adulto, Adolescente, Niños, and Personalizado. Each card has type/age explanation, focus border and a stable `testTag`. On the account/profile-management page, show:

```text
Control parental
  Sin PIN — el contenido Adultos está desactivado        [Configurar PIN]
  PIN configurado — contenido Adultos desactivado        [Habilitar Adultos]
  Adultos protegido — solicita PIN cada 15 minutos       [Cambiar ajustes]
```

The “Habilitar Adultos” copy makes clear that the category will be available only to adult profiles and asks for PIN before opening. Keep the four-digit keypad D-pad friendly, with focus returning to the action that opened it on cancel/error.

- [ ] **Step 6: Protect an adult profile left selected.**

When `ProfilesViewModel.selectProfile` receives `ParentalAuthorizationRequired`, enter a new `ProfilesUiState.PinRequired(profileId)` rather than the generic error. Reuse the same 4-digit component to acquire a grant, retry selection, and navigate home. On app `ON_STOP`, logout, profile change, and PIN change call `parentalRepository.clearGrant()`. At the 15-minute server expiry, display the locked adult entry again; never silently retry or retain previous adult cards.

- [ ] **Step 7: Run tests and lint/compile.**

Run: `./gradlew :app:testDebugUnitTest --tests '*ProfileManagementViewModelTest' --tests '*ProfilesViewModelTest' :app:compileDebugKotlin`

Expected: PASS. Use the existing Compose screenshot/instrumentation workflow if configured to verify D-pad focus on all preset cards and PIN buttons.

- [ ] **Step 8: Review strings for the correct distinction.**

Run: `rg -n -i 'vinculaci.n|pin|adultos' app/src/main/res/values/strings.xml app/src/main/java/com/tecnocable/go/presentation/screens/profiles`

Expected: pairing code copy never calls itself a parental PIN; no UI asks a KIDS profile to unlock adult content.

### Task 9: Teach TV catalog/player flows to request unlock without exposing content first

**Files:**
- Modify: `app/src/main/java/com/tecnocable/go/data/remote/tv/TecnocableGoTvApi.kt`
- Modify: `app/src/main/java/com/tecnocable/go/data/remote/tv/RemoteCatalogRepository.kt` and existing movie/series repository files
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/home/HomeViewModel.kt`
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/catalog/CatalogViewModel.kt`
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/player/PlayerViewModel.kt`
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/player/PlayerScreen.kt`
- Test: `app/src/test/java/com/tecnocable/go/presentation/screens/catalog/CatalogViewModelTest.kt`
- Test: `app/src/test/java/com/tecnocable/go/presentation/screens/player/PlayerViewModelTest.kt`

**Consumes:** Task 3 catalog header contract and Task 7 grant store.

**Produces:** Locked Adultos tile/CTA, reload after a successful grant, and correct behavior for expired grants and direct playback.

- [ ] **Step 1: Add failing catalog state tests.**

```kotlin
@Test fun `adult category opens pin gate before adult rows are loaded`() = runTest {
    repository.catalogResult = Catalog(items = listOf(lockedAdultCategory))
    viewModel.openCategory(lockedAdultCategory.id)
    assertEquals(CatalogUiState.ParentalUnlock, viewModel.uiState.value)
    assertTrue(repository.lastCatalogGrant.isNullOrBlank())
}

@Test fun `valid pin reloads adult catalog with opaque grant`() = runTest {
    viewModel.submitAdultPin("1234")
    assertEquals("opaque-grant", repository.lastCatalogGrant)
}
```

- [ ] **Step 2: Run tests before adding header plumbing.**

Run: `./gradlew :app:testDebugUnitTest --tests '*CatalogViewModelTest' --tests '*PlayerViewModelTest'`

Expected: FAIL because catalog Retrofit methods do not accept a parental grant/header.

- [ ] **Step 3: Add `X-Parental-Grant` to every catalog Retrofit request.**

```kotlin
@GET("v1/movies")
suspend fun movies(
    @Header("Authorization") authorization: String,
    @Query("profile_id") profileId: String,
    @Header("X-Parental-Grant") parentalGrant: String?,
): MoviesDto
```

Mirror it for channels, categories, movie details, series details and Top 10. Repositories read `parentalRepository.currentGrantTokenForPlayback()` at call time; they do not cache adult results once a grant disappears.

- [ ] **Step 4: Render a single locked Adultos entry and no restricted preview cards.**

The server returns no adult category/content without a grant. The client adds a neutral `Adultos · protegido` entry only when the active profile is Adult and `settings.adultContentEnabled=true`; it contains no poster, title, synopsis, count, search result or Top 10 rank. Selecting it opens the existing PIN keypad; success reloads from the server with the grant. A KIDS profile does not receive this entry at all.

- [ ] **Step 5: Normalize expired/setup responses.**

Map `PARENTAL_AUTHORIZATION_REQUIRED` to the unlock keypad and `PARENTAL_SETUP_REQUIRED` to the profile-management CTA. For player playback, keep the current final response handling, clear the in-memory grant on expiration, and do not show the attempted adult title in a KIDS error surface.

- [ ] **Step 6: Run targeted Android tests.**

Run: `./gradlew :app:testDebugUnitTest --tests '*CatalogViewModelTest' --tests '*PlayerViewModelTest' :app:compileDebugKotlin`

Expected: PASS.

- [ ] **Step 7: Manually verify four remote flows on a TV/emulator.**

1. Create a Niños profile without any PIN; confirm creation succeeds and Adultos is absent.
2. In Adulto, configure and confirm PIN, enable Adultos, then confirm the category asks PIN before any adult poster is shown.
3. Let the 15-minute grant expire or background the app; confirm Adultos locks again and direct playback returns to PIN rather than starting.
4. Select Niños with a valid adult grant still in process memory; confirm all adult category/detail/playback calls remain unavailable because server maturity filtering wins.

### Task 10: Run end-to-end security regression and deploy in a fail-closed order

**Files:**
- Modify: `README.md` or the existing operator runbook that documents Admin catalog publishing
- Modify: `backend/internal/catalog/adapters/postgres/repository_sql_test.go`
- Modify: `backend/internal/playback/application/service_test.go`
- Modify: `app/src/test/java/com/tecnocable/go/presentation/screens/profiles/ProfileManagementViewModelTest.kt`

**Consumes:** Tasks 1–9.

**Produces:** An executable acceptance matrix and release order that cannot accidentally open existing adult rows.

- [ ] **Step 1: Add SQL/security regression cases for every content kind.**

```go
func TestEveryCatalogQueryRequiresAdultAccessForRestrictedRows(t *testing.T) {
    source := readRepositorySources(t)
    for _, predicate := range []string{
        "NOT m.is_adult OR $3::boolean",
        "NOT (c.is_adult OR cat.is_adult) OR $3::boolean",
        "NOT (s.is_adult OR e.is_adult) OR $3::boolean",
        "NOT c.is_adult OR $3::boolean",
    } {
        if !strings.Contains(source, predicate) { t.Fatalf("missing %s", predicate) }
    }
}
```

Include movie list/detail/Top 10, series list/detail/episodes, channel list/detail, and category list. Also assert the playback path has all three adult conditions described in Task 3.

- [ ] **Step 2: Run the whole relevant test set.**

Run: `cd backend && go test ./internal/auth/... ./internal/profile/... ./internal/catalog/... ./internal/playback/... ./internal/admin/... -count=1 && cd ../admin && npm test -- --run && cd .. && ./gradlew :app:testDebugUnitTest`

Expected: PASS. Resolve a failure in the component that owns the contract; do not weaken a test by moving a catalog decision to the client.

- [ ] **Step 3: Perform a staging acceptance test with a real restricted movie, series and channel.**

Use one published `is_adult=true` item of each type plus a published Adultos category. Test these account/profile combinations and record status/visible result:

| Account setting / profile / grant | Expected result |
| --- | --- |
| no PIN / Adult / none | no adult category or items; playback `PARENTAL_SETUP_REQUIRED` |
| PIN, adult disabled / Adult / valid | no adult category/items; playback `CONTENT_UNAVAILABLE` |
| PIN, adult enabled / Adult / none | locked category only; adult detail hidden; playback `PARENTAL_AUTHORIZATION_REQUIRED` |
| PIN, adult enabled / Adult / valid | adult category, details and playback available |
| PIN, adult enabled / KIDS / valid | no adult category/items/details/playback |
| grant from a different customer / Adult | no adult access |

- [ ] **Step 4: Deploy in this exact order.**

1. Apply backend migration `000022`; settings default to disabled and seeded Adultos stays unpublished.
2. Deploy backend Tasks 2–5 and verify all adult catalog API responses exclude adult rows without a grant.
3. Deploy Admin web Tasks 5–6 so operators can label content and define templates.
4. Deploy TV Tasks 7–9; accounts can then configure their own PIN and enable Adultos.
5. Publish the Adultos category only after the staging matrix passes.

This order is deliberately fail-closed: existing `is_adult=true` rows go hidden until an adult account makes an explicit PIN-backed choice.

- [ ] **Step 5: Document operations and recovery boundaries.**

Add to the operator documentation:

```text
- Crear “Adultos” con checkbox Contenido para adultos; no usar el nombre como control.
- Marcar cada película, serie y canal restringido antes de publicar.
- El PIN lo crea el titular en su TV; soporte/Admin nunca lo ve ni lo restablece.
- El código de vinculación de TV expira y no desbloquea contenido.
- Para una cuenta sin PIN, explicar cómo abrir Perfiles > Control parental > Configurar PIN;
  nunca solicitar al cliente que envíe el PIN por chat o correo.
```

- [ ] **Step 6: Final scope and formatting check.**

Run: `git diff --check -- backend admin app README.md docs && git status --short`

Expected: no whitespace errors. Hand the owner the list of only files touched by this feature; keep unrelated pre-existing modifications untouched and uncommitted.

## Self-review

- **Cobertura:** Task 2 corrige creación de perfiles/PIN opcional; Task 4 conserva y aclara el generador de código; Tasks 1, 5 y 6 agregan perfiles definidos desde Admin; Tasks 3 y 9 impiden acceso por perfil adulto abierto; Tasks 5 y 6 añaden checkbox adulto a categorías, canales, películas y series; Tasks 1, 2, 8 y 9 describen dónde se activa/crea PIN; Task 10 valida categoría Adultos oculta para Kids y desbloqueada para adultos mediante PIN.
- **Seguridad:** Todas las capas importantes aplican controles: SQL de catálogo no expone metadata, reproducción vuelve a validar, perfiles KIDS se validan en dominio, los grants expiran en servidor y el cliente los conserva únicamente en memoria.
- **Consistencia:** El contrato usa siempre `adult_content_enabled`, `lock_adult_profile`, `ProfileTemplate`, `AdultAccess` y `X-Parental-Grant`; el código de vinculación no aparece en ninguna interfaz parental.
- **Despliegue:** Las migraciones y el orden de release dejan el catálogo adulto cerrado por defecto, incluso para contenido adulto que ya existía.

## Execution Handoff

Plan complete and saved to `docs/superpowers/plans/2026-09-17-perfiles-adultos-y-pin-opcional.md`. Two execution options:

1. **Subagent-Driven (recommended)** - I dispatch a fresh subagent per task, review between tasks, fast iteration.
2. **Inline Execution** - Execute tasks in this session using executing-plans, batch execution with checkpoints.

Which approach?
