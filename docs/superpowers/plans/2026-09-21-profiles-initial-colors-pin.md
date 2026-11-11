# Perfiles con inicial, colores y PIN Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Hacer que los perfiles adulto e infantil funcionen de forma predecible, mostrando la inicial del nombre y un color configurable, y asegurar que el PIN autorice y complete la creación o edición del perfil.

**Architecture:** Mantener el flujo actual de Compose → `ProfileManagementViewModel` → repositorios Android → API Go. El nombre completo seguirá persistido para identificación y accesibilidad; la representación visual del avatar será únicamente la primera letra y un color. El PIN seguirá siendo un secreto del backend: Android solo conserva temporalmente la entrada, obtiene un grant opaco y lo usa para una mutación.

**Tech Stack:** Kotlin, Jetpack Compose for TV, ViewModel, Coroutines, Retrofit/Kotlin Serialization, Go, PostgreSQL, Redis, tests JUnit/Compose/Go.

## Global Constraints

- La UI del perfil solo permite nombre y color; no se agregan imágenes ni avatares remotos.
- El avatar visual muestra la primera letra no vacía del nombre en mayúsculas.
- El backend conserva el nombre completo; no se reemplaza por la inicial en la base de datos.
- El tipo (`ADULT` o `KIDS`) se elige al crear el perfil y no cambia al editarlo.
- Un perfil infantil nunca puede recibir madurez `18`; sus valores por defecto y límites siguen siendo responsabilidad del dominio.
- El PIN nunca se guarda en estado observable, preferencias, logs ni respuestas HTTP.
- Las mutaciones de perfiles requieren un grant parental válido cuando la política del backend lo exige.
- No se modifica ni se revierte trabajo ajeno existente en el árbol sucio.

## Diagnóstico confirmado

- `backend/internal/profile/adapters/postgres/repository.go` sí persiste `avatar_key` al crear y editar.
- `backend/internal/profile/adapters/http/handler.go:305` devuelve `avatar_url: nil`, pero no devuelve `avatar_key`.
- `app/src/main/java/com/tecnocable/go/data/remote/auth/AuthDtos.kt:52` modela únicamente `avatar_url`.
- `app/src/main/java/com/tecnocable/go/data/remote/tv/RemoteProfileRepository.kt:61` y `RemoteProfileManagementRepository.kt` convierten `avatarUrl.orEmpty()` en `Profile.avatarKey`.
- Resultado: el color enviado se pierde al leer nuevamente el perfil. Esto explica que el cambio parezca no guardarse después de completar el PIN.
- `ProfileManagementViewModel` conserva `pendingMutation` y reintenta la mutación después de crear el PIN y el grant, pero el recorrido remoto no tiene una prueba de contrato completa.
- La suite Go de perfiles pasa; la suite unitaria Android completa no compila porque contiene tests antiguos que aún referencian `ProfileTemplateDto`, `ParentalSettingsDto` y APIs retiradas. La implementación debe corregir primero esa base de verificación.

---

### Task 1: Fijar el contrato de perfil y reproducir la pérdida del color

**Files:**
- Modify: `backend/internal/profile/adapters/http/handler.go:305-311`
- Modify: `app/src/main/java/com/tecnocable/go/data/remote/auth/AuthDtos.kt:51-59`
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/profiles/ProfilesScreen.kt:211-253`
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/profiles/ProfileManagementScreen.kt:238-274`
- Test: `backend/internal/profile/adapters/http/mutations_test.go`
- Test: `app/src/test/java/com/tecnocable/go/data/remote/RemoteProfileRepositoryTest.kt`

**Interfaces:**
- Produce the JSON field `avatar_key` in list/create/update profile responses.
- Consume `ProfileDto.avatarKey: String` on Android and map it directly to `Profile.avatarKey`.

- [ ] **Step 1: Write the failing backend contract test**

Add an assertion to the profile response test that a created profile response contains `"avatar_key":"green"` and does not require `avatar_url` for the profile color.

- [ ] **Step 2: Write the failing Android mapping test**

Use a `ProfileDto` with `avatarKey = "orange"` and assert that `RemoteProfileRepository.getProfiles()` returns `Profile.avatarKey == "orange"`.

- [ ] **Step 3: Implement the smallest contract correction**

Change the backend response mapping to include:

```go
return map[string]any{
    "id": profile.ID,
    "name": profile.Name,
    "type": profile.Type,
    "avatar_key": profile.AvatarKey,
    "principal": profile.Principal,
    "maturity_level": profile.MaturityLevel,
}
```

Add `@SerialName("avatar_key") val avatarKey: String = ""` to `ProfileDto` and replace both `avatarUrl.orEmpty()` mappings with `avatarKey`.

- [ ] **Step 4: Run the focused contract tests**

Run:

```bash
cd backend && go test ./internal/profile/...
./gradlew :app:testLanDebugUnitTest --tests '*RemoteProfileRepositoryTest'
```

Expected: the Go package passes and the Android mapping test passes. If compilation is blocked by obsolete tests, complete Task 2 before accepting the Android result.

---

### Task 2: Reconciliar los tests Android obsoletos antes de tocar el flujo PIN

**Files:**
- Modify: `app/src/test/java/com/tecnocable/go/data/remote/RemoteParentalRepositoryTest.kt`
- Modify: `app/src/test/java/com/tecnocable/go/data/remote/RemoteProfileManagementRepositoryTest.kt`
- Modify: `app/src/test/java/com/tecnocable/go/data/remote/RemoteProfileRepositoryTest.kt`
- Modify: `app/src/test/java/com/tecnocable/go/data/remote/tv/ParentalApiContractTest.kt`
- Modify: `app/src/test/java/com/tecnocable/go/data/remote/tv/*` only where the production interface changed

**Interfaces:**
- Tests must use the current `TvRemoteDataSource`, `ProfileManagementRepository`, `ParentalRepository`, `Profile`, `ProfileDraft`, and DTO constructors.
- No production compatibility aliases will be added únicamente para sostener tests retirados.

- [ ] **Step 1: Replace removed template tests with current create/update contract tests**

Test the actual request objects:

```kotlin
assertEquals(
    CreateProfileDto(
        name = "Mia",
        type = "KIDS",
        avatarKey = "green",
        maturityLevel = 7,
    ),
    remote.lastCreate,
)
```

- [ ] **Step 2: Update parental tests to the current API**

Use `SetParentalPinDto(currentPin, newPin)` and `ParentalGrantDto(token, expiresAt)`. Verify that the PIN is not present in `ProfileManagementUiState` or error messages.

- [ ] **Step 3: Compile the complete unit-test source set**

Run:

```bash
./gradlew :app:testLanDebugUnitTest
```

Expected: compilation succeeds. Individual failing behavioral tests remain visible for Task 3 instead of being hidden by source incompatibilities.

---

### Task 3: Hacer determinista la máquina de estados del PIN y la mutación pendiente

**Files:**
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/profiles/ProfileManagementViewModel.kt:170-455`
- Modify: `app/src/main/java/com/tecnocable/go/data/remote/tv/RemoteProfileManagementRepository.kt:20-83`
- Modify: `app/src/main/java/com/tecnocable/go/data/remote/tv/RemoteParentalRepository.kt:17-54`
- Test: `app/src/test/java/com/tecnocable/go/presentation/screens/profiles/ProfileManagementViewModelTest.kt`
- Test: `app/src/test/java/com/tecnocable/go/data/remote/RemoteProfileManagementRepositoryTest.kt`

**Interfaces:**
- A pending mutation is either `Create(command)` or `Update(profileId, command)` and is executed exactly once after authorization.
- `SETUP`: enter new PIN, confirm it, call `PUT /v1/parental/pin`, then call `POST /v1/parental/grants` with the new PIN, then resume the pending mutation.
- `UNLOCK`: call `POST /v1/parental/grants`; on success resume the pending mutation.
- Any failed step keeps the draft and displays a specific error; it must not silently return to the profile list.

- [ ] **Step 1: Add failing tests for the complete remote sequence**

Cover these exact cases:

1. Existing PIN + new profile: `grant -> create`, one create call.
2. No PIN + new profile: `setPin -> grant -> create`, one create call.
3. Existing PIN + edit color: `grant -> update`, one update call.
4. Invalid PIN: no create/update call and the draft remains visible.
5. Network/API error after PIN setup: the draft remains visible with `SaveFailed` or `PinUpdateFailed`.

- [ ] **Step 2: Add error mapping assertions**

Verify that `PARENTAL_SETUP_REQUIRED`, `PARENTAL_AUTHORIZATION_REQUIRED`, `INVALID_REQUEST`, `PROFILE_LIMIT`, and `PROFILE_NOT_FOUND` map to distinct `AppError` values. Do not convert a profile save failure into a generic successful reload.

- [ ] **Step 3: Implement only the state transition corrections exposed by tests**

Keep the mutation pending until the server returns the created/updated profile. Clear `pendingMutation`, PIN buffers, and grant only after the mutation succeeds or the user cancels. Keep `isSubmitting = true` across the chained `setPin -> grant -> mutation` operation to prevent duplicate submissions.

- [ ] **Step 4: Run focused tests**

Run:

```bash
./gradlew :app:testLanDebugUnitTest --tests '*ProfileManagementViewModelTest' --tests '*RemoteProfileManagementRepositoryTest'
```

Expected: every PIN sequence passes and the mutation count is exactly one.

---

### Task 4: Reducir el editor a nombre, tipo inicial y color

**Files:**
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/profiles/ProfileManagementScreen.kt:278-380`
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/profiles/ProfileManagementViewModel.kt:25-168`
- Modify: `app/src/main/res/values/strings.xml:105-130`
- Test: `app/src/androidTest/java/com/tecnocable/go/ProfileManagementScreenTest.kt`
- Test: `app/src/test/java/com/tecnocable/go/presentation/screens/profiles/ProfileManagementViewModelTest.kt`

**Interfaces:**
- Create editor exposes: name, profile type (`ADULT`/`KIDS`), color, save, cancel.
- Edit editor exposes: name, color, save, cancel; type remains immutable.
- Maturity is derived internally: adult defaults to `18`, kids defaults to `7`; no maturity selector is shown in this first version.

- [ ] **Step 1: Add failing UI tests**

Assert that the editor shows the five supported color choices and does not show maturity controls or image/avatar controls. Assert that changing type during creation resets the internal default maturity but does not expose that implementation detail in the UI.

- [ ] **Step 2: Keep color keys stable**

Use the existing keys exactly: `cyan`, `blue`, `violet`, `orange`, `green`. The selected key must be sent as `avatar_key` and displayed consistently in profile picker and management cards.

- [ ] **Step 3: Remove only the obsolete visual controls**

Do not remove the backend `maturity_level` column or domain validation. Send the derived maturity required by the existing API while hiding the advanced maturity selector from the TV editor.

- [ ] **Step 4: Run the Compose profile tests**

Run:

```bash
./gradlew :app:connectedLanDebugAndroidTest -Pandroid.testInstrumentationRunnerArguments.class=com.tecnocable.go.ProfileManagementScreenTest
```

Expected: all profile editor and PIN keypad interactions pass without duplicate callbacks.

---

### Task 5: Render only the initial and selected color consistently

**Files:**
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/profiles/ProfilesScreen.kt:211-253`
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/profiles/ProfileManagementScreen.kt:238-274`
- Test: `app/src/androidTest/java/com/tecnocable/go/ProfilesAccountScreenTest.kt`
- Test: `app/src/androidTest/java/com/tecnocable/go/ProfileManagementScreenTest.kt`

**Interfaces:**
- `ProfileAvatar(profile)` derives a non-blank initial from `profile.name.trimStart().firstOrNull()`.
- Color is resolved from `profile.avatarKey`, with a deterministic fallback to `cyan` when the server returns an unknown/empty key.
- The full name remains available as visible supporting text or semantics, but the avatar never displays an image.

- [ ] **Step 1: Add failing tests for initials and colors**

Cover names `" Ana"`, `"ñandú"`, and an empty/invalid server color. Assert initial `A`, `Ñ`, and fallback color respectively.

- [ ] **Step 2: Implement centralized color resolution**

Create one small resolver in the profiles presentation package so picker and management cards cannot diverge:

```kotlin
internal fun profileInitial(name: String): String =
    name.trimStart().firstOrNull()?.uppercase() ?: "?"

internal fun profileColorKey(key: String): String =
    key.takeIf { it in setOf("cyan", "blue", "violet", "orange", "green") } ?: "cyan"
```

- [ ] **Step 3: Replace type-based gradients with selected-color gradients**

Adult and kids profiles may use the same color palette. Their distinction is the `ProfileType` label and content policy, not a forced color.

- [ ] **Step 4: Verify TV focus and single activation**

Ensure one D-pad center action invokes one callback. Add an instrumentation assertion for one edit callback and one save callback.

---

### Task 6: Define and enforce adult/child behavior

**Files:**
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/profiles/ProfilesViewModel.kt` only if selection policy requires it
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/profiles/ProfileManagementViewModel.kt` only if UI policy requires it
- Review/modify: `backend/internal/profile/application/service.go:239-304`
- Review/modify: `backend/internal/catalog/adapters/http/*` and catalog access policy where profile maturity is applied
- Test: `backend/internal/profile/application/service_test.go`
- Test: existing playback/catalog policy tests

**Behavior contract:**

- Adult profile:
  - Can be selected normally.
  - Uses maturity `18` internally.
  - Can receive adult catalog only when account parental settings allow it and the request carries a valid parental grant where required.
  - Can manage profiles and PIN only through the protected management flow.

- Child profile:
  - Can be selected normally without entering the parental PIN.
  - Uses a non-adult maturity default (`7` for the current first release).
  - Must not receive content with maturity `18` or adult catalog items.
  - Cannot be converted into an adult profile through edit; creation of a new adult profile is the only type-selection operation.

- [ ] **Step 1: Add backend policy tests**

Test that a kids profile cannot be created or updated with maturity `18`, an adult profile remains adult on update, and profile ownership is enforced by customer.

- [ ] **Step 2: Add playback/catalog tests**

Test that the active profile ID and maturity are used in catalog/playback authorization, and that a child profile cannot bypass the adult restriction by changing only its color or name.

- [ ] **Step 3: Keep profile selection PIN-free**

The PIN protects adult content and profile administration, not the act of choosing a normal profile. If product later requires a PIN to enter the adult profile itself, add that as a separate policy state rather than coupling it to profile creation.

---

### Task 7: End-to-end validation of profile creation and editing

**Files:**
- Test: `app/src/androidTest/java/com/tecnocable/go/ProfileManagementScreenTest.kt`
- Test: `app/src/androidTest/java/com/tecnocable/go/ProfilesAccountScreenTest.kt`
- Test: `backend/internal/profile/adapters/http/mutations_test.go`
- Test: `backend/internal/profile/application/service_test.go`
- Test: add a focused integration harness under `app/src/androidTest` only if the existing LAN backend harness can authenticate safely

- [ ] **Step 1: Validate create adult profile**

Enter name `Ana`, choose `violet`, enter/setup PIN, save, reload profiles, and verify the profile remains `Ana`, `ADULT`, initial `A`, color `violet`.

- [ ] **Step 2: Validate create child profile**

Enter name `Leo`, choose `green`, save through the same protected mutation flow, and verify the profile remains `Leo`, `KIDS`, initial `L`, color `green`, with no adult catalog access.

- [ ] **Step 3: Validate edit**

Edit only the color and name, authorize with the existing PIN, reload, and verify the server response round-trips both fields.

- [ ] **Step 4: Validate failure retention**

Use an invalid PIN and a forced API failure. Verify the editor/draft remains visible, no duplicate profile is created, no PIN is displayed, and the error is actionable.

- [ ] **Step 5: Run the final verification set**

```bash
cd backend && go test ./internal/profile/... ./internal/playback/...
cd ..
./gradlew :app:testLanDebugUnitTest
./gradlew :app:connectedLanDebugAndroidTest -Pandroid.testInstrumentationRunnerArguments.class=com.tecnocable.go.ProfileManagementScreenTest
./gradlew :app:connectedLanDebugAndroidTest -Pandroid.testInstrumentationRunnerArguments.class=com.tecnocable.go.ProfilesAccountScreenTest
```

Expected: backend profile/playback tests pass, Android unit tests compile and pass, and the two focused TV suites pass without duplicate callbacks.

## Self-review

- Spec coverage: initial-only avatar, color persistence, PIN setup/unlock/change, adult behavior, child behavior, error retention, API contract, and TV validation are covered by Tasks 1–7.
- No production migration is required for the color field because `profiles.avatar_key` already exists and is persisted; the missing response field is corrected at the HTTP contract.
- The plan does not introduce remote images, editable type changes, profile deletion, or maturity UI beyond the requested scope.
- The current compile failures from obsolete Android tests are explicitly handled in Task 2 before relying on unit-test results.
