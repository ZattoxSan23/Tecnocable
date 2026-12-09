# PIN de perfil y sesión persistente Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Evitar que el PIN de entrada vuelva a solicitarse durante una sesión activa y conservar la sesión con renovación silenciosa hasta que el refresh token expire, sea revocado o la cuenta deje de estar activa.

**Architecture:** Agregar un identificador estable de sesión (`sid`) compartido por los access tokens que se emiten al rotar un mismo refresh token. Vincular a ese `sid` la prueba opaca del PIN de perfil y mantenerla cifrada en Android mientras dure esa sesión; una rotación de access token no invalida la prueba. El servidor extiende el TTL del proof cuando lo autoriza, con el mismo TTL de inactividad configurado para refresh tokens. Mantener el refresh token rotativo actual y cerrar la sesión sólo ante una falla definitiva de renovación, logout explícito o cuenta inactiva.

**Tech Stack:** Go, PostgreSQL, Redis, JWT, Kotlin, OkHttp, Android Keystore, SharedPreferences, MockWebServer.

## Global Constraints

- Nunca persistir el PIN de entrada; sólo guardar la prueba opaca emitida por el servidor y cifrada con Android Keystore.
- Mantener refresh tokens de un solo uso, rotativos y almacenados en backend sólo como hash.
- La prueba de entrada sigue limitada al perfil y al `sid`; su TTL se extiende con cada uso válido y vence tras el mismo período de inactividad que los refresh tokens. Cambiar perfil, logout, cambiar o quitar el PIN invalida la prueba.
- Una renovación de access token dentro del mismo `sid` no borra ni invalida la prueba del PIN.
- Un access token vencido con refresh válido se renueva y reintenta una sola vez sin pantalla de login ni reinicio del video.
- Un refresh token inválido, vencido o revocado termina la sesión una sola vez y elimina sus pruebas locales.
- Los PIN parentales y permisos de administración conservan sus límites actuales; no se amplía su duración como efecto colateral.

---

## Archivos y responsabilidades

- `backend/internal/auth/application/service.go`: contrato de sesión en refresh y su persistencia.
- `backend/internal/auth/adapters/token/service.go`: crear `sid` al iniciar sesión y conservarlo al rotar refresh tokens; incluirlo en JWT.
- `backend/internal/auth/adapters/postgres/repository.go`: guardar y recuperar `sid` al consumir refresh tokens.
- `backend/cmd/api/main.go`: configurar el TTL del proof de PIN con el mismo valor que el TTL de refresh.
- `backend/migrations/000049_refresh_session_id.sql`: añadir `session_id` a refresh tokens y propagar el identificador durante la rotación.
- `backend/internal/profile/application/service.go`: validar y emitir pruebas de entrada ligadas a `sid`, con expiración igual a la del refresh de sesión.
- `backend/internal/profile/adapters/redis/grants.go`: guardar y validar pruebas por cliente, perfil y `sid`, y extender el TTL al validar un proof correcto.
- `backend/internal/profile/adapters/http/handler.go`, `entry_gate.go`: pasar `sid` en unlock, autorización y revocación.
- `app/src/main/java/com/tecnocable/go/data/remote/auth/AndroidKeystoreTokenStore.kt`: cifrar y recuperar pruebas de perfil usando la clave del Android Keystore.
- `app/src/main/java/com/tecnocable/go/data/remote/auth/TokenStore.kt`: exponer el `sid` del access token actual para distinguir una rotación de credenciales de un login nuevo.
- `app/src/main/java/com/tecnocable/go/data/remote/auth/ProofInvalidatingTokenStore.kt`: conservar pruebas de entrada en renovación y limpiarlas sólo al limpiar/cambiar sesión.
- `app/src/main/java/com/tecnocable/go/data/remote/auth/SessionAuthenticator.kt`: reintentar solicitudes autenticadas y preservar `X-Profile-Unlock` sólo cuando la renovación conserva el mismo `sid`; no reintentar más de una vez.
- `app/src/main/java/com/tecnocable/go/data/remote/tv/InMemoryProfileEntryStore.kt`, `RemoteProfileRepository.kt`, `TecnocableGoTvApi.kt`: reemplazar el almacén sólo en memoria con el almacén cifrado e invalidarlo al salir o cambiar perfil.
- `app/src/main/java/com/tecnocable/go/data/remote/tv/RemoteProfileManagementRepository.kt`: borrar el proof local al cambiar o quitar el PIN de entrada.
- `app/src/remote/java/com/tecnocable/go/di/RemoteRepositoryModule.kt`: inyectar el almacén cifrado en el interceptor que añade `X-Profile-Unlock` y configurar el autenticador de sesión.
- `app/src/main/java/com/tecnocable/go/data/remote/auth/RemoteAuthRepository.kt`: revocar pruebas y borrar sesión/pruebas al cerrar sesión explícitamente.
- Pruebas Go existentes de auth y PIN de perfil, más pruebas Android de `SessionAuthenticator`, `ProofInvalidatingTokenStore`, `ProfileEntryStore`, `RemoteProfileRepository` y `PlayerViewModel`.

## Task 1: Estabilizar el identificador de sesión a través de refresh

**Files:**
- Modify: `backend/internal/auth/application/service.go`
- Modify: `backend/internal/auth/adapters/token/service.go`
- Modify: `backend/internal/auth/adapters/postgres/repository.go`
- Modify: `backend/cmd/api/main.go`
- Create: `backend/migrations/000049_refresh_session_id.sql`
- Test: `backend/internal/auth/adapters/token/service_test.go`
- Test: `backend/internal/auth/adapters/postgres/repository_test.go`

**Produces:**
```go
type RefreshTokenRecord struct {
    ID          string
    SessionID   string
    CustomerRef string
    TokenHash   []byte
    ExpiresAt   time.Time
}

type RefreshTokenRepository interface {
    Save(context.Context, RefreshTokenRecord) error
    Consume(context.Context, []byte, time.Time) (customerRef string, sessionID string, err error)
}
```

- [ ] Agregar pruebas que verifiquen que `Issue` entrega un JWT con `sid`, que dos emisiones dentro de la misma sesión tienen el mismo `sid`, y que un login nuevo genera uno distinto.
- [ ] Agregar prueba PostgreSQL de migración y rotación: `Consume` devuelve el mismo `session_id` para el refresh consumido y `Save` lo asigna al siguiente refresh token.
- [ ] Añadir `session_id UUID NOT NULL` a `refresh_tokens`; migrar filas existentes con identificadores nuevos. Actualizar `RefreshTokenRecord`, `Save`, `Consume` y las consultas de rotación para transportar ese campo.
- [ ] Hacer que el login cree un `sid` aleatorio; hacer que `Refresh` reutilice el `sid` recibido por `Consume`; incluir `sid` como claim JWT y en `AccessIdentity`.
- [ ] Ejecutar `go test ./internal/auth/adapters/token ./internal/auth/adapters/postgres ./internal/auth/application`; confirmar que login nuevo cambia `sid` y refresh conserva `sid`.

## Task 2: Vincular el PIN de entrada a la sesión estable

**Files:**
- Modify: `backend/internal/profile/application/service.go`
- Modify: `backend/internal/profile/adapters/redis/grants.go`
- Modify: `backend/internal/profile/adapters/http/handler.go`
- Modify: `backend/internal/profile/adapters/http/entry_gate.go`
- Modify: `backend/cmd/api/main.go`
- Test: `backend/internal/profile/application/entry_proof_test.go`
- Test: `backend/internal/profile/adapters/redis/entry_test.go`
- Test: `backend/internal/profile/adapters/http/entry_gate_test.go`

**Consumes:** `AccessIdentity.SessionID` estable de Task 1.

**Produces:**
```go
UnlockEntry(ctx context.Context, customerRef, profileID, sessionID, pin string) (Grant, error)
AuthorizeEntry(ctx context.Context, customerRef, profileID, sessionID, proof string) error
RevokeEntry(ctx context.Context, customerRef, profileID, sessionID string) error
```

- [ ] Cambiar las pruebas de aplicación para demostrar que un proof válido autoriza el mismo perfil bajo el mismo `sid`, sigue válido al rotar access token, y no autoriza otro `sid` ni otro perfil.
- [ ] Cambiar la prueba de expiración para verificar que el grant inicia con el TTL de refresh configurado, no con el access token corto; verificar que cada validación correcta renueva ese TTL.
- [ ] Cambiar las llaves Redis de prueba de entrada para usar `sessionID` en lugar de `jti`; conservar hash del proof, revocación por sesión y revocación por perfil. Configurar el almacén con el TTL de refresh de la aplicación y extender el TTL sólo cuando el proof enviado coincide con el hash guardado.
- [ ] Actualizar `UnlockEntry` para calcular su vencimiento con el TTL configurado del refresh; actualizar unlock, middleware de autorización y endpoint de revocación para leer `AccessIdentity.SessionID`. No cambiar el binding por `jti` de grants parentales ni administrativos.
- [ ] Ejecutar `go test ./internal/profile/application ./internal/profile/adapters/redis ./internal/profile/adapters/http`; confirmar mismo `sid` permite continuar, `sid` diferente exige PIN y PIN cambiado revoca el proof.

## Task 3: Conservar el proof cifrado en Android al rotar access tokens

**Files:**
- Modify: `app/src/main/java/com/tecnocable/go/data/remote/auth/AndroidKeystoreTokenStore.kt`
- Modify: `app/src/main/java/com/tecnocable/go/data/remote/auth/TokenStore.kt`
- Modify: `app/src/main/java/com/tecnocable/go/data/remote/auth/ProofInvalidatingTokenStore.kt`
- Modify: `app/src/main/java/com/tecnocable/go/data/remote/auth/SessionAuthenticator.kt`
- Modify: `app/src/main/java/com/tecnocable/go/data/remote/tv/InMemoryProfileEntryStore.kt`
- Modify: `app/src/main/java/com/tecnocable/go/data/remote/tv/RemoteProfileRepository.kt`
- Modify: `app/src/main/java/com/tecnocable/go/data/remote/tv/TecnocableGoTvApi.kt`
- Modify: `app/src/remote/java/com/tecnocable/go/di/RemoteRepositoryModule.kt`
- Test: `app/src/test/java/com/tecnocable/go/data/remote/auth/ProofInvalidatingTokenStoreTest.kt`
- Test: `app/src/test/java/com/tecnocable/go/data/remote/auth/SessionAuthenticatorTest.kt`
- Test: `app/src/test/java/com/tecnocable/go/data/remote/ProfileEntryStoreTest.kt`

**Consumes:** grant `token` y `expires_at` del endpoint de unlock; access/refresh token response con `sid` estable.

**Produces:** almacenamiento cifrado de pruebas opacas por perfil y sesión, limpiable al logout/cambio de perfil; autenticador que puede reintentar una solicitud con el proof de entrada de la sesión actual.

- [ ] Añadir pruebas donde guardar un access token nuevo con el mismo `sid` conserve el proof y un login con `sid` distinto lo elimine; verificar que `clear()` siempre lo elimina.
- [ ] Añadir prueba de almacén cifrado: el token guardado se recupera para el perfil correcto tras crear una nueva instancia del store, se elimina al limpiar/cambiar sesión y no se escribe el PIN en preferencias. El cliente no descarta el proof por el `expires_at` inicial; el servidor determina la expiración por inactividad.
- [ ] Extender `TokenStore` para exponer el `sid` del access token actual y hacer que `AndroidKeystoreTokenStore` descifre sólo ese claim para comparar sesión; extenderlo para cifrar el proof con la clave Keystore existente y hacer escrituras/borrados atómicos dentro de `SharedPreferences`.
- [ ] Hacer que `ProofInvalidatingTokenStore` conserve sólo pruebas de entrada cuando access cambia dentro del mismo `sid`; borrar proofs parentales/administrativos como hasta ahora y borrar todas las pruebas si el `sid` cambia o los tokens se limpian.
- [ ] Ajustar `SessionAuthenticator`: si 401 viene de API y refresh funciona, reintentar una vez con access nuevo; preservar `X-Profile-Unlock` sólo si el `sid` no cambió, y seguir quitando grants atados a `jti` que no sobreviven refresh.
- [ ] Ejecutar `./gradlew :app:testLanDebugUnitTest --tests 'com.tecnocable.go.data.remote.auth.ProofInvalidatingTokenStoreTest' --tests 'com.tecnocable.go.data.remote.auth.SessionAuthenticatorTest' --tests 'com.tecnocable.go.data.remote.ProfileEntryStoreTest'`; esperar PASS.

## Task 4: Mantener el PIN de perfil como una entrada por sesión activa

**Files:**
- Modify: `app/src/main/java/com/tecnocable/go/data/remote/tv/RemoteProfileRepository.kt`
- Modify: `app/src/main/java/com/tecnocable/go/data/remote/auth/RemoteAuthRepository.kt`
- Modify: `app/src/main/java/com/tecnocable/go/data/remote/tv/ProfileExitCoordinator.kt`
- Test: `app/src/test/java/com/tecnocable/go/data/remote/RemoteProfileRepositoryTest.kt`
- Test: `app/src/test/java/com/tecnocable/go/data/remote/ProfileExitCoordinatorTest.kt`
- Test: `app/src/test/java/com/tecnocable/go/presentation/screens/player/PlayerViewModelTest.kt`

- [ ] Añadir prueba de reproducción: un playback que devuelve `PROFILE_UNLOCK_REQUIRED` muestra el PIN sólo si no hay proof vigente para el perfil/sesión; renovar access y reanudar playback conserva reproducción y no vuelve a mostrar el diálogo.
- [ ] Añadir pruebas de revocación: cambiar de perfil, cerrar sesión o cambiar/quitar PIN borra el proof local y el remoto; cerrar la app y abrirla con la misma sesión recupera el proof cifrado vigente.
- [ ] Inyectar el store seguro en repositorios y coordinadores; quitar `InMemoryProfileEntryStore` como fuente de verdad y usarlo sólo si un adaptador temporal de test lo necesita.
- [ ] Ante refresh definitivamente inválido, dejar que el flujo de sesión existente limpie access/refresh y proof cifrado y navegue al login una sola vez; ante error de red de refresh, conservar credenciales para reintentar luego y mostrar el error de red correspondiente sin cerrar sesión.
- [ ] Ejecutar pruebas focalizadas Android de repositorio, coordinador y `PlayerViewModel`; esperar que switching de perfil o logout requiera PIN la próxima vez, y refresh exitoso no interrumpa el video.

## Task 5: Verificar escenarios completos

**Files:**
- Test: pruebas existentes de auth, profile entry, `SessionAuthenticator` y `PlayerViewModel`.

- [ ] Ejecutar `go test ./internal/auth/... ./internal/profile/...`; esperar PASS.
- [ ] Ejecutar `./gradlew :app:testLanDebugUnitTest`; esperar PASS.
- [ ] En emulador, ingresar una vez al perfil con PIN, iniciar una reproducción de más de 15 minutos y confirmar que la rotación del access token no solicita PIN, login ni reinicia la reproducción.
- [ ] En emulador, reiniciar el proceso con sesión vigente y confirmar que el perfil continúa autorizado; cerrar sesión/cambiar de perfil y confirmar que se vuelve a pedir PIN al entrar de nuevo.
- [ ] Simular refresh vencido/revocado y confirmar una única salida a login; simular indisponibilidad temporal de refresh y confirmar que la sesión local no se borra.
- [ ] Revisar logs y requests de prueba para asegurar que nunca se envíe el PIN fuera del endpoint de unlock ni se registren PIN, proof o refresh token.

## Criterios de aceptación

- Durante una sesión activa en el mismo perfil, una renovación de access token no vuelve a solicitar el PIN de entrada ni interrumpe el video.
- Tras reiniciar el proceso, el proof cifrado sigue disponible mientras la sesión esté activa; el servidor vence la sesión y el proof tras el mismo período de inactividad.
- Al cambiar de perfil, cerrar sesión, modificar/quitar el PIN o cambiar de cuenta, el proof queda revocado y se solicita PIN al volver a entrar.
- El access token se renueva silenciosamente mediante refresh rotativo; login sólo aparece si el refresh token no se puede renovar de forma definitiva o la cuenta fue desactivada.
- Un error transitorio de red no borra la sesión local ni provoca un ciclo de login.

## Autorrevisión del plan

- Cubre los dos síntomas: el PIN repetido ocurre porque el proof actual está vinculado al `jti` y al vencimiento del access token; la sesión se conserva mediante el refresh token rotativo y una política que diferencia refresh inválido de error de red.
- Mantiene separadas las autorizaciones parentales/administrativas del PIN de entrada, con sus límites actuales.
- La implementación fue aplicada en el workspace; las pruebas automatizadas no se ejecutaron en este paso.
