# PIN de entrada y PIN 18+ independientes por perfil, gestionados desde TV — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Permitir que cada perfil tenga un PIN opcional para entrar y que cada perfil ADULT tenga, además, un PIN propio para contenido 18+. Toda la configuración y recuperación del cliente ocurre en Android TV con D-pad. Ninguno de los dos PIN sustituye al otro.

**Architecture:** Conservar Android TV → API Go → PostgreSQL/Redis → playback. Reutilizar `profile_pins`, la generación/hash de PIN, los grants adultos, el gateway de clientes y los endpoints actuales. Añadir solo persistencia y autorización que faltan. La autenticación DNI/clave sigue siendo externa a Go cuando esté conectado PHP.

**Tech Stack:** Kotlin/Compose TV/Retrofit, Go, PostgreSQL, Redis, OpenAPI, pruebas Go/JUnit/Compose instrumentadas.

## Restricciones globales y decisión de producto

- Este documento es **solo planificación**. No se cambian código, migraciones ni configuración en esta entrega. El árbol de trabajo ya contiene numerosos cambios ajenos; preservarlos.
- La frase «cada perfil adulto aparte del bloqueo puede tener PIN» se interpreta como **un PIN adulto diferente para cada perfil ADULT**, no uno compartido por toda la cuenta. Esta decisión **reemplaza únicamente** el alcance de PIN adulto por cuenta del plan previo `2026-09-23-canales-adultos-miniaturas-borrosas-pin-whatsapp.md`; conserva su política de miniaturas/playback/WhatsApp. Confirmar esta decisión al aprobar la implementación, porque implica migración de datos y contratos.
- PIN de entrada: opcional en ADULT, TEEN y KIDS; protege seleccionar/usar el perfil. PIN 18+: solo ADULT; protege canales 18+ aun cuando el perfil ya esté abierto. Un PIN nunca sirve como el otro. Ambos son cuatro dígitos, almacenados solo como hash adaptativo con sal; no usar un PIN por defecto.
- No crear sección Adultos en navbar, ni administración de perfiles de clientes en React. `TECNOCABLE_WA_TEST_RECIPIENT` solo en Dev/Staging; no asumir envío real a WhatsApp sin proveedor. No duplicar DNI/clave ni modificar PHP.

## Estado comprobado y brechas

| Componente | Evidencia actual | Brecha |
| --- | --- | --- |
| PIN de entrada | `backend/migrations/000024_profile_security_and_teen.sql` crea `profile_pins`; `backend/internal/profile/application/service.go` tiene `SetProfilePIN` y `VerifyProfilePIN`; `backend/internal/profile/adapters/http/handler.go` expone `PUT /v1/profiles/{profile_id}/pin` y `POST /v1/profiles/{profile_id}/unlock`. | La verificación devuelve 204 sin prueba de sesión; con bearer y `profile_id` se puede seguir usando el perfil protegido. No existe opción de quitar el PIN ni indicador `has_profile_pin` en la respuesta. |
| Selector TV | `app/src/main/java/com/tecnocable/go/presentation/screens/profiles/ProfilesViewModel.kt`, `ProfilesScreen.kt`, `data/remote/tv/RemoteProfileRepository.kt`. | Selecciona directamente. `RemoteProfileRepository` usa erróneamente un **grant de contenido adulto** cuando `lockAdultProfile` está activo; no usa el PIN de entrada real. |
| Editor TV | `ProfileManagementViewModel.kt`, `ProfileManagementScreen.kt`, `ProfileManagementRepository.kt` y `RemoteProfileManagementRepository.kt`. | Su teclado PIN y modos SETUP/CHANGE/UNLOCK son del PIN parental; faltan acciones/estado separados por perfil para crear, cambiar, desactivar o recuperar el PIN de entrada. |
| PIN adulto | `backend/migrations/000001_core.sql` crea `parental_pins(customer_ref, pin_hash)`; `profile/application/service.go` genera/verifica uno por cuenta; `profile/adapters/postgres/repository.go` consulta por `customer_ref`. | No hay PIN 18+ independiente para dos perfiles Adultos. `GetSettings` expone `pinConfigured` global. |
| Grant adulto | `backend/internal/profile/adapters/redis/grants.go`; `CreateAdultGrant` en `service.go`; playback en `backend/internal/playback/application/service.go`. | El grant ya se liga a cuenta+perfil, pero se valida contra el hash global. Conservar TTL y cambiar solo el origen del hash. |
| Seguridad de sesión | `backend/internal/auth/adapters/token/service.go` emite JWT con `jti`, pero `Verify` solo entrega `customer_ref`; rutas en `backend/cmd/api/main.go` usan bearer. | El bloqueo de entrada requiere prueba temporal asociada al perfil **y a la sesión autenticada**, no solo verificación local Android. El `jti` existente permite ligarlo sin inventar otro login. |
| WhatsApp | `backend/internal/profile/adapters/notifier/dev.go`, `application/adult_pin_notifier.go`. | Adaptador de prueba, no proveedor real. Mantener `DEV_ONLY_NOT_SENT`; producción falla cerrado si no hay teléfono validado/proveedor. |

## Flujo funcional objetivo

1. Login DNI/clave existente → `GET /v1/profiles` entrega perfiles y `has_profile_pin`; para cada ADULT entrega `adult_pin_configured` **sin hash ni PIN**.
2. TV muestra tarjetas y candado de entrada. Seleccionar perfil sin PIN entra directamente; seleccionar uno con PIN abre teclado D-pad. `POST /v1/profiles/{id}/unlock` valida y entrega prueba opaca temporal para **esa sesión y ese perfil**. El servidor rechaza endpoints con `profile_id` protegido sin prueba; el grant 18+ no satisface esta condición.
3. Ya dentro de ADULT, Canales muestra adultos protegidos. `POST /v1/parental/grants` valida el PIN 18+ **de ese ADULT**, entrega el grant actual de 15 min y el playback vuelve a verificarlo. PIN de entrada no genera grant adulto. En KIDS/TEEN no hay PIN 18+ ni canales adultos.
4. «Gestionar perfiles» desde la TV: Adulto principal puede crear/editar perfiles, activar/cambiar/quitar PIN de entrada por perfil y configurar/generar/regenerar PIN 18+ por ADULT. Para cambiar un PIN conocido, pedir el PIN vigente; para recuperar uno olvidado, pedir reautenticación DNI/clave con el gateway existente y comprobar que devuelve el mismo `customer_ref`. No aceptar solo bearer como recuperación.
5. Cambio de perfil, logout o cierre: detener playback, revocar grant adulto, invalidar prueba de entrada anterior, borrar secretos en memoria y recargar cachés/Continue Watching para el nuevo `profile_id`. Una segunda TV conserva su propia sesión: no revocar indiscriminadamente a todos los dispositivos.

## Task 0 — Congelar contrato y pruebas que hoy deben fallar

**Dependencias:** ninguna. **Archivos exactos:** `backend/api/openapi.yaml`; pruebas en `backend/internal/profile/application/service_test.go`, `backend/internal/profile/adapters/http/mutations_test.go`, `app/src/test/java/com/tecnocable/go/presentation/screens/profiles/ProfilesViewModelTest.kt`.

- [ ] Especificar `has_profile_pin`, `adult_pin_configured` por ADULT, prueba de entrada y errores 401/403/429, sin hashes ni PIN en respuestas. Documentar compatibilidad: `POST /profiles/{id}/unlock` pasará de 204 a 200 con token efímero; Android antiguo debe actualizarse junto con Go.
- [ ] Escribir tests rojos para: perfil protegido rechazado sin unlock; PIN de entrada ≠ PIN adulto; Adulto A no usa PIN adulto de B; cambio de perfil invalida ambos permisos; PIN olvidado no puede restablecerse con solo bearer.
- [ ] Ejecutar pruebas específicas, guardar solo resumen de fallos esperados. No ejecutar suite completa todavía.

## Task 1 — Indicadores y administración segura del PIN de entrada

**Dependencias:** Task 0. **Backend:** `backend/internal/auth/domain/customer.go`, `backend/internal/profile/adapters/postgres/repository.go`, `backend/internal/profile/application/service.go`, `backend/internal/profile/adapters/http/handler.go`, `backend/cmd/api/main.go`, `backend/api/openapi.yaml`. **TV:** `app/src/main/java/com/tecnocable/go/domain/model/Profile.kt`, `data/remote/auth/AuthDtos.kt`, `data/remote/tv/TvDtos.kt`, `TecnocableGoTvApi.kt`, `TvRemoteDataSource.kt`, `domain/repository/ProfileManagementRepository.kt`, `data/remote/tv/RemoteProfileManagementRepository.kt`. **Pruebas:** `backend/internal/profile/application/service_test.go`, `backend/internal/profile/adapters/http/mutations_test.go`, `backend/internal/profile/adapters/postgres/repository_sql_test.go`, `app/src/test/java/com/tecnocable/go/data/remote/RemoteProfileManagementRepositoryTest.kt`.

- [ ] Leer `EXISTS` de `profile_pins` en `ListOwned`/`GetOwned`; devolver solo `has_profile_pin`. Verificar también serialización de perfiles en login (`backend/internal/auth/adapters/http/handler.go`) para que el selector no reciba flags contradictorios.
- [ ] Reutilizar `PUT /v1/profiles/{id}/pin` para alta/cambio, exigiendo PIN actual si existe. Añadir `DELETE /v1/profiles/{id}/pin` **solo** para desactivar: PIN vigente o recuperación por reautenticación, más revocación de pruebas de entrada. No exponer hash.
- [ ] Definir autorización de administración: el Adulto principal desbloqueado y reautenticado puede gestionar perfiles de la cuenta; un KIDS/TEEN no cambia PIN ajeno por poseer bearer. Para auto-cambio, exigir PIN vigente y sesión desbloqueada. Aplicar rate limit por cuenta+perfil, no únicamente por IP.
- [ ] Exponer contratos en TV. No activar aún navegación a perfil protegido hasta completar Task 2.
- [ ] Pruebas primero: alta/cambio/baja, hash ≠ PIN, perfil ajeno, errores de PIN, intentos agotados, lectura de flags. Ejecutar `go test ./internal/profile/... ./internal/auth/adapters/http/...` desde `backend` y tests JUnit de repositorio relacionados.

## Task 2 — Prueba temporal de entrada obligatoria en servidor

**Dependencias:** Task 1. **Archivos:** `backend/internal/auth/adapters/token/service.go`, `backend/internal/auth/adapters/http/` (middleware/contexto existente), `backend/internal/profile/application/service.go`, `backend/internal/profile/adapters/redis/grants.go` (patrón de almacenamiento), `backend/internal/profile/adapters/http/handler.go`, `backend/cmd/api/main.go`; puntos de consumo de `profile_id` en `backend/internal/catalog/adapters/http/handler.go`, `backend/internal/playback/application/service.go`, y handlers de progreso existentes. **Pruebas:** `backend/internal/profile/application/service_test.go`, `backend/internal/profile/adapters/redis/grants_test.go`, `backend/internal/playback/application/service_test.go`, tests de handlers de catálogo/progreso.

- [ ] Propagar el `jti` validado del JWT al contexto de request, sin cambiar la fuente de autenticación. Al desbloquear, generar token opaco aleatorio; almacenar **solo su hash** en Redis con TTL acotado por vida del access token. Clave/registro ligado a `customer_ref`, `profile_id` y `jti`; no reutilizarlo como grant adulto. Añadir revocación explícita del token de entrada para la sesión actual.
- [ ] Validar pertenencia y, si `has_profile_pin`, requerir prueba de entrada en cada operación de perfil protegido: catálogo list/detail, playback, progreso/heartbeat, Continue Watching y demás endpoints perfilados existentes. Preferir middleware/helper compartido de autorización sin nueva capa arquitectónica; no confiar en `X-Profile-ID` aislado ni en un flag Android. Evitar bloquear `GET /profiles` y `/unlock`, necesarios antes de entrar.
- [ ] Si el access token se refresca, la prueba atada a `jti` caduca; TV repide PIN o realiza un intercambio seguro expresamente autorizado. No permitir fallback silencioso por bearer. Redis caído = acceso denegado a perfil bloqueado, no entrada libre.
- [ ] Pruebas primero: sin PIN entra; con PIN sin token/otro perfil/otro `jti` falla; token correcto pasa; TTL, revocación y rotación fallan cerrado; grant adulto no abre perfil. Ejecutar Go tests enfocados de auth/profile/catalog/playback/progress antes de seguir.

## Task 3 — PIN 18+ propio de cada perfil ADULT y migración

**Dependencias:** Tasks 1–2. **Migración nueva propuesta:** `backend/migrations/000031_adult_profile_pins.sql` (confirmar siguiente número libre antes de crearla). **Archivos:** `backend/internal/profile/application/service.go`, `adult_pin_notifier.go`, `backend/internal/profile/adapters/postgres/repository.go`, `backend/internal/profile/adapters/http/handler.go`, `backend/internal/profile/adapters/redis/grants.go`, `backend/internal/profile/domain/` (settings existentes), `backend/internal/playback/application/service.go`, `backend/api/openapi.yaml`, `backend/cmd/api/main.go`. **Pruebas:** `backend/internal/profile/application/service_test.go`, `backend/internal/profile/adapters/postgres/repository_sql_test.go`, `backend/internal/playback/application/service_test.go`.

- [ ] Crear tabla `adult_profile_pins(profile_id UUID PRIMARY KEY REFERENCES profiles(id) ON DELETE CASCADE, pin_hash TEXT NOT NULL, updated_at ...)`. Migrar cada hash existente de `parental_pins(customer_ref)` **solo** al perfil principal ADULT de esa cuenta; no copiar a secundarios. Si hay cuentas ambiguas/sin principal, reportar y bloquear su acceso 18+ hasta configurar PIN; no asignar hash arbitrariamente. Mantener tabla antigua durante despliegue compatible y retirarla únicamente en migración posterior verificada.
- [ ] `GenerateAdultPIN`, `SetPIN`, `CreateAdultGrant`, estado `PINConfigured` y consultas deben usar `profile_id` ADULT propiedad del customer. Reutilizar rutas `/v1/parental/pin`, `/pin/generate`, `/grants`, pasando `profile_id` explícito y validando que coincide con el perfil seleccionado/desbloqueado; `GET /profiles` expone `adult_pin_configured` solo para ADULT. Resolver `GET /parental/settings` global: conservar `adult_content_enabled` como política de cuenta, pero dejar de usar `pinConfigured` global como autoridad para grants. `lockAdultProfile` legado no debe sustituir `has_profile_pin`.
- [ ] Cambiar/regenerar PIN de un ADULT exige su PIN actual o reautenticación DNI/clave válida y misma cuenta; generar primera vez solo si está ausente. No cambiar el hash si la entrega falla; revocar grants de **ese perfil** tras cambio confirmado. PIN incorrecto nunca crea grant. Hash adaptativo/sal, limitador cuenta+perfil, 429 y cooldown en Redis.
- [ ] Preservar Dev/Staging `DEV_ONLY_NOT_SENT` sin declarar WhatsApp enviado. Producción sin proveedor/teléfono PHP validado no genera un PIN inaccesible. No añadir el número de prueba al código ni a la respuesta productiva.
- [ ] Pruebas de migración sobre cuenta con principal y secundario ADULT, cuenta sin PIN, rollback seguro; A≠B, A no desbloquea B, TEEN/KIDS denegados, grants aislados y playback protegido. Ejecutar `go test ./internal/profile/... ./internal/playback/...` más pruebas SQL con Postgres de test existente si está disponible.

## Task 4 — Selector y gestor TV-first con D-pad

**Dependencias:** Tasks 1–3 backend desplegado en entorno de prueba. **Archivos:** `app/src/main/java/com/tecnocable/go/presentation/screens/profiles/ProfilesViewModel.kt`, `ProfilesScreen.kt`, `ProfileManagementViewModel.kt`, `ProfileManagementScreen.kt`, `data/remote/tv/RemoteProfileRepository.kt`, `RemoteProfileManagementRepository.kt`, `TecnocableGoTvApi.kt`, `TvRemoteDataSource.kt`, `TvDtos.kt`, `domain/repository/ProfileRepository.kt`, `ProfileManagementRepository.kt`, `presentation/navigation/TecnocableNavHost.kt`; tests `app/src/test/java/com/tecnocable/go/presentation/screens/profiles/ProfilesViewModelTest.kt`, `ProfileManagementViewModelTest.kt`, `app/src/androidTest/java/com/tecnocable/go/ProfilesAccountScreenTest.kt`, `ProfileManagementScreenTest.kt`.

- [ ] Selector: candado visible solo si `has_profile_pin`; al Enter, diálogo de cuatro cifras con foco inicial, borrar, confirmar, Back, error claro y contador/cooldown. No activar perfil ni navegar antes de recibir prueba válida; al cancelar, restaurar foco a su tarjeta. Perfil sin PIN conserva apertura directa.
- [ ] Gestor: en editor de **cada perfil** añadir «Bloqueo de entrada: activar/cambiar/desactivar», confirmado en TV. Para **cada ADULT**, sección aparte «PIN de canales 18+: generar/cambiar/regenerar» y estado configurado; no mostrarla a TEEN/KIDS. El Adulto principal puede hacer gestión de cuenta tras autorización/reautenticación; no pedir PIN adulto como permiso para cambiar nombre/avatar si el contrato no lo requiere.
- [ ] Recuperación: pantalla D-pad para reautenticar DNI/clave, sin guardar clave; usar gateway de login existente y comprobación de misma cuenta. Nunca mostrar PIN anterior. Estado de entrega: «DEV_ONLY, no enviado» cuando aplique; «enviado» solo si el proveedor real confirma.
- [ ] Separar estado ViewModel: `profileEntryPin` y `adultContentPin` jamás comparten variable ni callback. Vaciar ambos al confirmar/cancelar/salir. Conservar la primera configuración TV: crear Adulto principal, ofrecer bloqueo opcional y PIN 18+, luego otros perfiles.
- [ ] JUnit primero, después `./gradlew :app:testDebugUnitTest --tests '*ProfilesViewModelTest' --tests '*ProfileManagementViewModelTest'` (adaptar variante real) y pruebas instrumentadas de foco con emulador/TV disponible. Verificar D-pad, Enter, Back, error, rotación/recomposición y retorno de foco.

## Task 5 — Integración con Canales, sesión y playback

**Dependencias:** Task 4. **Archivos:** `app/src/main/java/com/tecnocable/go/presentation/screens/home/AdultChannelViewModel.kt`, `AdultPinDialog.kt`, `data/remote/tv/RemoteParentalRepository.kt`, `InMemoryParentalGrantStore.kt`, `RemoteProfileRepository.kt`, `RemotePlaybackRepository.kt`, `MainActivity.kt`, `presentation/navigation/TecnocableNavHost.kt`; Go `backend/internal/catalog/application/access.go`, `backend/internal/playback/application/service.go`, `backend/internal/profile/application/service.go` solo si los tests muestran brechas. **Pruebas:** tests existentes de canales/perfil/player y `backend/internal/playback/application/service_test.go`.

- [ ] Canales adultos siguen neutros/borrosos antes de autorización; seleccionar tarjeta requiere PIN 18+ del ADULT activo, no PIN de entrada. Mantener foco cyan y no iniciar reproducción hasta grant y permiso de playback válidos. El perfil bloqueado tiene que haber pasado previamente su propio gate.
- [ ] Al cambiar perfil/logout/onStop: revocar grants adulto y entrada de la sesión, limpiar tokens en memoria, detener Media3, invalidar catálogo/Continue Watching/favoritos/Mi lista del perfil anterior y recargar por nuevo `profile_id`. Revocación remota best effort + borrado local inmediato; TTL cubre desconexión, pero no prometer revocación instantánea de URL HLS de tercero ya emitida.
- [ ] Tests: ADULT A entra con PIN de perfil A y no ve adultos sin PIN 18+ A; PIN 18+ A no abre B; A→B no conserva grants/estado; KIDS/TEEN sin canal 18+; normal HLS/heartbeat/progreso no cambia. Ejecutar tests TV y Go enfocados antes de E2E.

## Task 6 — Validación E2E y salida controlada

**Dependencias:** Tasks 0–5. **Archivos de tests:** `backend/internal/profile/application/service_test.go`, `backend/internal/playback/application/service_test.go`, tests de catálogo/progreso ya existentes, `app/src/androidTest/java/com/tecnocable/go/ProfilesAccountScreenTest.kt`, `ProfileManagementScreenTest.kt` y tests instrumentados de Canales/Player existentes. **Sin cambios React necesarios.**

- [ ] Datos de prueba: una cuenta con ADULT A (PIN entrada 1111, adulto 2222), ADULT B (entrada 3333, adulto 4444), TEEN y KIDS; usar valores solo en fixtures, nunca credenciales de producción.
- [ ] E2E API: comprobar hash en DB, ningún PIN en JSON/log, PIN cruzado rechazado, 429 tras intentos, expiración/revocación Redis, canal adulto ausente para KIDS/TEEN, catálogo adulto neutral antes de grant, URL HLS adulta denegada sin grant, playback normal intacto.
- [ ] E2E TV: primer login sin perfiles, configuración principal, activación/desactivación del bloqueo, entrada D-pad, creación de segundo ADULT, cambio de perfil, cierre/reapertura, progreso/Continue Watching independiente. Probar Media3, controles remotos, Back, foco, heartbeat y canal normal en emulador y dispositivo físico si existe.
- [ ] Despliegue: aplicar migración aditiva y backend, luego TV compatible; no activar enforcement de prueba de entrada antes de actualizar clientes. Verificar migración de PIN global al principal; observar 401/403/429 sin registrar secretos. Retroceso: desactivar enforcement temporalmente mediante configuración solo si previamente existe mecanismo seguro, sin restaurar acceso a adultos sin PIN; preservar hashes y datos migrados.

## Contratos mínimos a implementar

| Operación | Ruta existente/nueva | Cambio requerido |
| --- | --- | --- |
| Listar perfiles | `GET /v1/profiles` | `has_profile_pin`; `adult_pin_configured` por ADULT; jamás hash. También alinear perfiles de respuesta de login. |
| Configurar/cambiar bloqueo | `PUT /v1/profiles/{profile_id}/pin` | `current_pin` si existe; `new_pin` de cuatro dígitos; autorización y rate limit. |
| Quitar bloqueo | `DELETE /v1/profiles/{profile_id}/pin` **nueva, indispensable** | PIN vigente o reautenticación fuerte; revocar tokens de entrada. |
| Entrar a perfil | `POST /v1/profiles/{profile_id}/unlock` | Respuesta 200 con prueba opaca y vencimiento; se exige solo cuando hay PIN de entrada. |
| Salir de perfil | `DELETE /v1/profiles/{profile_id}/unlock` **nueva, indispensable** | Revoca prueba de entrada de esa sesión; TV también borra memoria local. |
| PIN adulto por ADULT | `PUT /v1/parental/pin`, `POST /v1/parental/pin/generate` | Añadir `profile_id`, propiedad+tipo+sesión desbloqueada; cambio/recuperación separados; sin PIN en respuesta de producción. |
| Grant y revocación 18+ | `POST /v1/parental/grants`, `DELETE /v1/parental/grants/{profile_id}` | Verificar hash del ADULT indicado y mismo perfil de la sesión; TTL actual 15 min. |
| Catálogo/playback/progreso | Rutas existentes | Si perfil tiene PIN de entrada, exigir prueba de entrada ligada al `jti`; playback adulto exige además grant 18+; mantener aislamiento por `profile_id`. |

## Riesgos y criterios de aceptación

- **Compatibilidad:** el PIN adulto actual es global. Migrarlo solo al principal preserva su PIN pero cambia el comportamiento de otros ADULT; deben configurarse individualmente antes de acceder a 18+. Coordinar backend/TV y vigilar clientes antiguos.
- **Recuperación:** si el gateway PHP aún es simulado, la recuperación reautenticada solo es válida en Dev; no promocionar el flujo a producción hasta verificar identidad real. Si no hay WhatsApp real, no prometer entrega. No usar el número Dev como teléfono de producción.
- **Fuerza de cuatro dígitos:** rate limit por cuenta/perfil, cooldown, hash adaptativo y sin fugas. Bloqueo temporal visible sin revelar si el PIN existe para cuentas ajenas.
- **Assets/HLS:** un grant revocado impide nuevas URLs emitidas por Go; no invalida mágicamente una URL ya emitida por origen externo. Conservar protección de originales adultos del plan de miniaturas previo.
- **Aceptación:** los cuatro perfiles se crean/gestionan desde TV; cada perfil puede activar/quitar su bloqueo; dos ADULT tienen PIN 18+ distintos; los PIN no son intercambiables; sin prueba de entrada no hay API de perfil bloqueado; KIDS/TEEN no descubren adultos; A→B limpia permisos/Continue Watching; playback normal, HLS, Media3, heartbeat y D-pad pasan regresión. Cada tarea se cierra con sus pruebas antes de avanzar.

**Orden recomendado:** Task 0 → 1 → 2 → 3 → 4 → 5 → 6. Implementar después de aprobar esta decisión de PIN adulto por perfil; no empezar automáticamente.
