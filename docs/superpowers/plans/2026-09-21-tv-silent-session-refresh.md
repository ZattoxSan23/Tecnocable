# TV Silent Session Refresh Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Mantener sesión TV activa como Netflix, renovando credenciales sin interrumpir reproducción ni pedir login hasta que el refresh token sea inválido, revocado o venza.

**Architecture:** Access JWT dura poco y nunca se reutiliza tras vencer. Refresh token opaco, hash-only en PostgreSQL, se consume atómicamente y rota por cada renovación; Android coalescea renovaciones concurrentes, repite exactamente una petición fallida y conserva Login como último recurso.

**Tech Stack:** Go `net/http`, pgx/PostgreSQL, JWT, Android Kotlin, Retrofit/OkHttp, Android Keystore, coroutines.

## Global Constraints

- No extender TTL access para ocultar problema.
- Nunca registrar, exponer en errores ni enviar refresh token fuera de `/v1/auth/refresh`.
- Rotación single-use: replay, expiración, revocación o cuenta inactiva => `401 INVALID_REFRESH_TOKEN`.
- Una petición sólo se reintenta una vez; refresh concurrente único por proceso.
- No renovar preview/trailer; sólo llamadas API autenticadas normales.
- Mantener Login sólo cuando renovación definitiva falla.

---

### Task 1: Contrato y persistencia refresh rotativo

**Files:**
- Modify: `backend/internal/auth/application/service.go`
- Modify: `backend/internal/auth/adapters/token/service.go`
- Modify: `backend/internal/auth/adapters/postgres/repository.go`
- Create: `backend/migrations/000022_refresh_token_rotation.sql`
- Test: `backend/internal/auth/application/service_test.go`, `backend/internal/auth/adapters/token/service_test.go`, `backend/internal/auth/adapters/postgres/repository_test.go`

**Produces:**
```go
type RefreshTokenRepository interface {
  Save(context.Context, RefreshTokenRecord) error
  Consume(context.Context, tokenHash []byte, now time.Time) (customerRef string, error)
}
type TokenService interface { Issue(context.Context,string)(IssuedTokens,error); Refresh(context.Context,string)(IssuedTokens,error) }
func (Service) Refresh(ctx context.Context, raw string) (IssuedTokens, error)
```

- [ ] Write failing tests: valid token yields new access+different refresh; second use fails; expired token fails; repository `Consume` returns one row only.
- [ ] Run `go test ./internal/auth/application ./internal/auth/adapters/token ./internal/auth/adapters/postgres`; expect failures missing `Consume`/`Refresh`.
- [ ] Migration: add `used_at timestamptz`; index active lookup `token_hash WHERE used_at IS NULL`; `Consume` atomically `UPDATE ... SET used_at=$now WHERE token_hash=$hash AND used_at IS NULL AND expires_at>$now RETURNING customer_ref`.
- [ ] Hash raw token SHA-256, consume it, verify customer active, then call `Issue`; no token plaintext stored.
- [ ] Rerun command; expect PASS. Commit scoped backend auth change.

### Task 2: HTTP refresh endpoint

**Files:**
- Modify: `backend/internal/auth/adapters/http/handler.go`
- Modify: `backend/cmd/api/main.go`
- Test: `backend/internal/auth/adapters/http/handler_test.go`, `backend/cmd/api/main_test.go`

**Consumes:** `Refresh(ctx, raw string) (IssuedTokens,error)`.

- [ ] Write failing handler tests for `POST /v1/auth/refresh` body `{"refresh_token":"..."}`: 200 token payload, malformed body 400, invalid/used/expired 401 `INVALID_REFRESH_TOKEN`, inactive 403.
- [ ] Run `go test ./internal/auth/adapters/http ./cmd/api`; expect missing route/handler.
- [ ] Add bounded decoder, `Refresh` handler and rate limit `refresh` (30/minute); return only `access_token`, `refresh_token`, `expires_in_seconds`.
- [ ] Register endpoint outside access-token middleware; never accept token in query/header.
- [ ] Rerun; expect PASS. Commit.

### Task 3: Android refresh transport and atomic storage

**Files:**
- Modify: `app/src/main/java/com/tecnocable/go/data/remote/auth/AuthRemoteDataSource.kt`
- Modify: `TecnocableGoAuthApi.kt`, `AuthDtos.kt`, `AndroidKeystoreTokenStore.kt`
- Create: `RefreshingTokenProvider.kt`
- Test: `app/src/test/java/com/tecnocable/go/data/remote/auth/RefreshingTokenProviderTest.kt`

**Produces:**
```kotlin
interface TokenProvider { suspend fun bearer(): String?; suspend fun refresh(): Boolean; suspend fun clear(): Unit }
```

- [ ] Write failing tests: two simultaneous `refresh()` calls make one HTTP exchange; success replaces both tokens atomically; invalid refresh clears both; network failure retains tokens and returns false.
- [ ] Add Retrofit `POST v1/auth/refresh`; encrypted store gains atomic `replace(access, refresh)`.
- [ ] Provider guards exchange with `Mutex`, rechecks access token after lock, accepts no empty values.
- [ ] Run targeted test; expect PASS. Commit.

### Task 4: Retry authenticated requests once

**Files:**
- Modify: `TecnocableGoTvApi.kt`, `RemoteCatalogUpdatesRepository.kt`, DI HTTP module
- Test: `app/src/test/java/com/tecnocable/go/data/remote/tv/AuthenticatedRequestRetryTest.kt`

- [ ] Write failing MockWebServer tests: 401→refresh 200→original 200; repeated 401 stops after one retry; five concurrent 401 cause one refresh; refresh endpoint itself never intercepts itself.
- [ ] Introduce one OkHttp authenticator/interceptor using `TokenProvider`; attach fresh bearer and close first response before retry.
- [ ] SSE catalog stream reconnects with current bearer after refresh, with existing backoff.
- [ ] Run targeted tests; expect PASS. Commit.

### Task 5: Player/session UX and end-to-end verification

**Files:**
- Modify: `PlayerViewModel.kt`, `PlayerScreen.kt`, `TecnocableNavHost.kt`
- Test: `PlayerViewModelTest.kt`, `PlayerScreenTest.kt`, backend/API and Android instrumentation suites

- [ ] Write failing tests: expired access + valid refresh leads `Ready`/episode playback; invalid refresh routes once to Login; no generic channel error.
- [ ] Remove temporary `SessionExpired` prompt for recoverable 401; retain it only after refresh invalid/expired.
- [ ] Verify movie, episode, home reload, heartbeat and app cold start after access expiry; active video never restarts merely because token refreshed.
- [ ] Run `go test ./...`, targeted Android unit/instrumentation, `:app:compileLanDebugKotlin`, then emulator playback episode after forced access expiry. Commit.

## Verification checklist

- Access expires while TV idle → next episode/play request renews silently.
- Two rails/player calls 401 together → exactly one refresh request.
- Stolen/used refresh token → rejected; no session recovery.
- Refresh expires/revoked → Login once, no retry loop.
- Logs redact `Authorization`, `refresh_token`, URL query credentials.
