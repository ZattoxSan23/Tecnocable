# Canales TV y errores específicos de Admin Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Mostrar la pestaña `Canales` en Android TV y permitir crear canales desde Admin con errores de solicitud específicos y accionables.

**Architecture:** Se conserva la pantalla Home como catálogo tabulado: `TopNavTab.LIVE` sigue siendo el identificador interno y solo cambia su texto visible a `Canales`. Admin continúa enviando `CreateChannelCommand` a la API Go; el handler debe decodificar el mismo contrato que la capa de aplicación para evitar divergencias.

**Tech Stack:** Kotlin/Compose for TV, Android instrumented/unit tests, React/Vite/TypeScript, Go `net/http`, PostgreSQL.

## Global Constraints

- No crear una ruta Android ni endpoint público nuevo para Canales.
- Conservar navegación D-pad, el tag estable `home-tab-live` y los filtros de catálogo por `X-Profile-ID`.
- No relajar `decoder.DisallowUnknownFields()`.
- Mantener `thumbnail_interval_minutes` entre 5 y 1440 minutos, conforme a `application.ErrInvalidThumbnailInterval`.
- No exponer URLs HLS ni credenciales en errores de Admin.
- Preservar cambios no relacionados del worktree.

## Diagnóstico comprobado

| Síntoma | Evidencia | Causa raíz |
| --- | --- | --- |
| En TV no aparece “Canales” | `TopNavTab.entries` se renderiza en `TvTopNavigation`, pero `home_tab_live` vale `En vivo`. | La pestaña existe como `LIVE`, pero el copy no coincide con el navbar requerido: `Inicio`, `Películas`, `Series`, `Canales`, `Mi lista`. |
| Canales parece vacío | `HomeViewModel.publishCatalog()` crea secciones por categoría solo para `TopNavTab.LIVE`; el mensaje vacío sería “No hay canales disponibles”. | La pantalla depende del catálogo, no de una ruta separada. PostgreSQL tiene 2 canales normales publicados, con categoría publicada y fuente `VALID`, por lo que el backend debe devolverlos al perfil activo. |
| Admin muestra “Datos de canal inválidos” al guardar | `Channels.save()` envía `thumbnail_interval_minutes`; `CreateChannel` declara un struct local sin ese campo y `decode()` usa `DisallowUnknownFields()`. | Divergencia entre el contrato HTTP local y `application.CreateChannelCommand`, que sí declara `ThumbnailIntervalMinutes`. |
| Mensaje no explica el campo | `CreateChannel` transforma cualquier error de `decode()` en el mismo texto fijo. | El handler descarta el tipo de error JSON antes de responder. |

---

### Task 1: Alinear el contrato HTTP de creación de canales

**Files:**
- Modify: `backend/internal/admin/adapters/http/handler.go:535-555`
- Modify: `backend/internal/admin/adapters/http/handler_test.go:75-105,` test nuevo cerca de los tests de mutaciones
- Test: `backend/internal/admin/adapters/http/handler_test.go`

**Interfaces:**
- Consumes: `application.CreateChannelCommand` con `ThumbnailIntervalMinutes int \`json:"thumbnail_interval_minutes"\``.
- Produces: `POST /v1/admin/channels` acepta exactamente el contrato de `CreateChannelCommand` y no pierde el intervalo de miniaturas.

- [ ] **Step 1: Escribir la prueba HTTP que reproduce el formulario de Admin**

  Añadir al mux de pruebas la ruta `POST /v1/admin/channels`. Usar un stub de `contentUseCase` que capture el `CreateChannelCommand` y responder 201. Enviar este cuerpo real:

  ```json
  {
    "category_id":"category-1",
    "name":"Canal prueba",
    "playback_url":"https://cdn.example/master.m3u8",
    "thumbnail_interval_minutes":15,
    "publish":false
  }
  ```

  Aserciones: HTTP 201, `command.ThumbnailIntervalMinutes == 15` y `command.PlaybackURL` no vacío.

- [ ] **Step 2: Ejecutar la prueba en rojo**

  Run: `cd backend && go test ./internal/admin/adapters/http -run TestCreateChannelAcceptsThumbnailInterval -count=1`

  Expected: FAIL con HTTP 400 / `INVALID_REQUEST`, porque el struct local no reconoce `thumbnail_interval_minutes`.

- [ ] **Step 3: Eliminar la duplicación del contrato en el handler**

  Sustituir el struct anónimo de `Handler.CreateChannel` por:

  ```go
  var input application.CreateChannelCommand
  if err := decode(response, request, &input); err != nil {
      writeRequestDecodeError(response, err, "canal")
      return
  }
  item, err := handler.content.CreateChannel(request.Context(), Actor(request.Context()), input)
  ```

  No modificar `CreateChannelCommand`, la validación de URL ni la capa PostgreSQL: ya contienen `thumbnail_interval_minutes`.

- [ ] **Step 4: Ejecutar la prueba en verde**

  Run: `cd backend && go test ./internal/admin/adapters/http -run TestCreateChannelAcceptsThumbnailInterval -count=1`

  Expected: PASS.

- [ ] **Step 5: Commit**

  ```bash
  git add backend/internal/admin/adapters/http/handler.go backend/internal/admin/adapters/http/handler_test.go
  git commit -m "fix: align admin channel creation contract"
  ```

### Task 2: Convertir errores JSON de canal en mensajes seguros y específicos

**Files:**
- Modify: `backend/internal/admin/adapters/http/handler.go:757-760` y helper nuevo junto a `decode`
- Modify: `backend/internal/admin/adapters/http/handler_test.go`
- Test: `backend/internal/admin/adapters/http/handler_test.go`

**Interfaces:**
- Consumes: errores de `json.Decoder` generados por `decode()`.
- Produces: envelope existente `{"error":{"code":"INVALID_REQUEST","message":"..."}}` con una explicación segura para el formulario de canal.

- [ ] **Step 1: Escribir pruebas de mensajes de decode**

  Crear tres casos sobre `POST /v1/admin/channels`:

  ```go
  {name: "unknown field", body: `{"category_id":"c","name":"N","playback_url":"https://cdn.example/a.m3u8","unexpected":true}`, want: "Campo no permitido: unexpected"},
  {name: "wrong type", body: `{"category_id":123}`, want: "El campo category_id tiene un tipo inválido"},
  {name: "malformed JSON", body: `{`, want: "El JSON del canal es inválido"},
  ```

  En todos: HTTP 400 y `error.code == "INVALID_REQUEST"`.

- [ ] **Step 2: Ejecutar las pruebas en rojo**

  Run: `cd backend && go test ./internal/admin/adapters/http -run TestCreateChannelReportsDecodeErrors -count=1`

  Expected: FAIL porque la respuesta actual siempre es `Datos de canal inválidos`.

- [ ] **Step 3: Implementar un traductor limitado de errores**

  Crear `writeRequestDecodeError(response, err, resource)` en `handler.go`. Debe:

  ```go
  switch typed := err.(type) {
  case *json.UnmarshalTypeError:
      writeError(response, 400, "INVALID_REQUEST", "El campo "+typed.Field+" tiene un tipo inválido")
  default:
      // detectar `json: unknown field "..."` y responder solo el nombre del campo;
      // para EOF, sintaxis y otros errores, usar "El JSON del canal es inválido".
  }
  ```

  Usar `strconv.Unquote` para extraer un campo desconocido y nunca devolver el body recibido ni una URL HLS. Mantener `DisallowUnknownFields` activo.

- [ ] **Step 4: Ejecutar pruebas en verde y regresión administrativa**

  Run: `cd backend && go test ./internal/admin/adapters/http -count=1`

  Expected: PASS.

- [ ] **Step 5: Commit**

  ```bash
  git add backend/internal/admin/adapters/http/handler.go backend/internal/admin/adapters/http/handler_test.go
  git commit -m "fix: explain invalid admin channel requests"
  ```

### Task 3: Mostrar la pestaña TV con el nombre requerido

**Files:**
- Modify: `app/src/main/res/values/strings.xml:50-54`
- Modify: `app/src/androidTest/java/com/tecnocable/go/HomeScreenTest.kt:470-486`
- Test: `app/src/androidTest/java/com/tecnocable/go/HomeScreenTest.kt`

**Interfaces:**
- Consumes: `TopNavTab.LIVE` y el tag de prueba `home-tab-live`.
- Produces: navbar visible `Inicio | Películas | Series | Canales | Mi lista`, sin cambiar rutas ni estados internos.

- [ ] **Step 1: Escribir una prueba instrumentada para la pestaña Canales**

  Extender `topNavigationShowsSelectedTabAndDispatchesFavorites` o crear `topNavigationShowsChannelsAndDispatchesLiveTab`:

  ```kotlin
  composeRule.onNodeWithText("Canales").assertIsDisplayed()
  composeRule.onNodeWithTag("home-tab-live")
      .performSemanticsAction(SemanticsActions.RequestFocus)
      .performKeyInput { keyDown(Key.DirectionCenter); keyUp(Key.DirectionCenter) }
  composeRule.runOnIdle { assertEquals(TopNavTab.LIVE, selected) }
  ```

- [ ] **Step 2: Ejecutar la prueba en rojo**

  Run: `./gradlew connectedStagingDebugAndroidTest -Pandroid.testInstrumentationRunnerArguments.class=com.tecnocable.go.HomeScreenTest`

  Expected: FAIL porque el texto actual es `En vivo`.

- [ ] **Step 3: Cambiar exclusivamente el recurso visible**

  En `strings.xml`:

  ```xml
  <string name="home_tab_live">Canales</string>
  ```

  No renombrar `TopNavTab.LIVE`, `home-tab-live`, endpoints ni claves guardadas: son contratos internos existentes.

- [ ] **Step 4: Ejecutar la prueba en verde**

  Run: `./gradlew connectedStagingDebugAndroidTest -Pandroid.testInstrumentationRunnerArguments.class=com.tecnocable.go.HomeScreenTest`

  Expected: PASS; foco cyan y activación D-pad conservados.

- [ ] **Step 5: Commit**

  ```bash
  git add app/src/main/res/values/strings.xml app/src/androidTest/java/com/tecnocable/go/HomeScreenTest.kt
  git commit -m "fix: label live TV tab as channels"
  ```

### Task 4: Verificar entrega del catálogo y comportamiento end-to-end

**Files:**
- Modify: `backend/internal/catalog/adapters/http/handler_test.go` solo si falta una prueba de lista no adulta por perfil.
- Modify: `app/src/test/java/com/tecnocable/go/presentation/screens/home/HomeViewModelTest.kt` solo si falta una prueba de secciones para `TopNavTab.LIVE`.
- No modificar: esquema PostgreSQL, endpoints públicos, Media3/ExoPlayer o navegación de reproducción.

**Interfaces:**
- Consumes: `GET /v1/channels`, `GET /v1/categories`, cabecera `X-Profile-ID` y `HomeViewModel.publishCatalog`.
- Produces: un perfil propietario recibe las categorías y canales normales publicados; `TopNavTab.LIVE` los presenta agrupados por categoría.

- [ ] **Step 1: Añadir o confirmar prueba de backend para canal normal**

  La prueba debe usar un `Query` de perfil válido sin permiso adulto y afirmar que un canal no adulto, publicado y con fuente válida se serializa en `GET /v1/channels` con su categoría. No debe ampliar visibilidad de contenido adulto.

- [ ] **Step 2: Añadir prueba unitaria de HomeViewModel**

  Cargar una categoría `Noticias` y un canal normal con `categoryId = "news"`; seleccionar `TopNavTab.LIVE`; afirmar:

  ```kotlin
  assertEquals(listOf("Noticias"), success.sections.map { it.title })
  assertEquals("Canal prueba", success.sections.single().items.single().title)
  ```

- [ ] **Step 3: Ejecutar pruebas de regresión**

  Run:

  ```bash
  cd backend && go test ./internal/admin/adapters/http ./internal/catalog/adapters/http -count=1
  cd ../app && ./gradlew testStagingDebugUnitTest
  ```

  Expected: PASS.

- [ ] **Step 4: Validación manual final**

  1. Iniciar sesión en TV y seleccionar un perfil Adulto y luego Niño.
  2. Confirmar navbar: `Inicio`, `Películas`, `Series`, `Canales`, `Mi lista`.
  3. Abrir `Canales` con D-pad: aparecen las categorías y los 2 canales normales publicados.
  4. En Admin, crear un canal con intervalo de 15 minutos: se crea como borrador y pasa a validación.
  5. Enviar JSON malformado o un campo no admitido usando la API de prueba: se muestra el campo/causa concreta, no `Datos de canal inválidos`.

- [ ] **Step 5: Commit**

  ```bash
  git add backend/internal/catalog/adapters/http/handler_test.go app/src/test/java/com/tecnocable/go/presentation/screens/home/HomeViewModelTest.kt
  git commit -m "test: cover channels tab catalog delivery"
  ```

## Riesgos y decisiones

- El catálogo requiere que **todas** las cargas paralelas de Home tengan éxito. Si `movies`, `series` o progreso falla, `fetchCatalog()` devuelve `null` y la UI puede mostrar error aunque canales sí estén disponibles. No se cambia en este plan porque sería un cambio de producto y consistencia más amplio; se registra como seguimiento si la prueba en dispositivo demuestra ese caso.
- El nombre visible se cambia sin renombrar `LIVE`: evita romper estado guardado (`CURRENT_TAB_KEY`), tags de pruebas y navegación existente.
- Los mensajes de decoder deben ser específicos solo sobre estructura JSON. Nunca incluir la URL ni detalles internos de red.
- No se modifica el filtrado de madurez: la base actual tiene 2 canales normales elegibles y el SQL ya los entrega a perfiles autorizados.

## Criterios de aceptación

- La TV muestra `Canales`, no `En vivo`, y puede abrirse con D-pad.
- Los canales normales publicados aparecen agrupados por categoría para el perfil activo.
- `POST /v1/admin/channels` acepta `thumbnail_interval_minutes` y conserva su valor.
- Un campo JSON desconocido, un tipo incorrecto y JSON malformado devuelven mensajes distintos, seguros y visibles en Admin.
- La validación HLS, controles parentales, Media3 y rutas existentes no cambian.
- Todas las pruebas de las tareas pasan y `git diff --check` no informa errores.

## Orden recomendado de implementación

1. Task 1, porque desbloquea la creación real de canales.
2. Task 2, porque hace diagnosticable el siguiente error sin perder validación estricta.
3. Task 3, porque corrige el contrato visual del navbar sin riesgo funcional.
4. Task 4, porque confirma API, ViewModel y TV con el catálogo real.
