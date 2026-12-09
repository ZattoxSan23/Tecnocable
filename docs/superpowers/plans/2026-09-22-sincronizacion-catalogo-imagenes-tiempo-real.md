# Sincronización de catálogo e imágenes en tiempo real — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Conseguir que cualquier cambio de catálogo realizado por el panel admin o por un worker aparezca en las demás sesiones admin y en el cliente Android TV en pocos segundos, incluidas imágenes regeneradas, sin reiniciar ni borrar cachés manualmente.

**Architecture:** PostgreSQL será la fuente de verdad de una revisión monotónica del catálogo. Triggers transaccionales incrementarán esa revisión y emitirán `LISTEN/NOTIFY` después del commit; cada API convertirá la notificación en SSE para clientes y administradores. Los consumidores tratarán el SSE como una invalidación y volverán a leer sus endpoints autorizados; los archivos generados usarán claves inmutables para que navegador y Coil nunca confundan una imagen nueva con una versión cacheada.

**Tech Stack:** Go 1.27, PostgreSQL 17, pgx/pgxpool, SSE sobre `net/http`, React 19 + TypeScript + Vitest, Kotlin + Coroutines/Flow + OkHttp + Coil 3, JUnit/MockWebServer.

## Global Constraints

- Alcance: categorías, canales, películas, series, temporadas, episodios, fuentes de reproducción e imágenes/miniaturas generadas.
- No enviar datos privados por SSE: el evento sólo contiene revisión, recurso y fecha; cada cliente vuelve a consultar con su autorización y perfil.
- Objetivo local de propagación: menos de 2 segundos desde el commit hasta el inicio de la recarga; la descarga de la imagen depende de red y tamaño.
- SSE es una señal de invalidación, no la fuente de datos; después de reconectar siempre se fuerza una lectura actual.
- Las imágenes generadas son inmutables: una nueva captura crea una nueva clave de objeto y una nueva URL.
- No vaciar globalmente la caché de Coil ni usar `Cache-Control: no-store` para imágenes.
- Mantener el catálogo actual visible durante una recarga; un fallo temporal no reemplaza la pantalla por error.
- Conservar selección, foco y pestaña activa después de aplicar una actualización.
- Los formularios admin con cambios locales no se sobrescriben; muestran aviso de cambio remoto y recargan al cerrar/guardar.
- Quedan fuera de este plan progreso de reproducción, favoritos y presencia de usuarios, porque tienen ciclos de actualización distintos al catálogo editorial.

---

## File Structure

- `backend/migrations/000026_catalog_revision_events.sql`: revisión persistente y triggers de cambios de catálogo.
- `backend/internal/catalog/domain/event.go`: contrato interno `CatalogEvent`.
- `backend/internal/catalog/adapters/postgres/events.go`: lectura de revisión y suscripción PostgreSQL con reconexión.
- `backend/internal/catalog/adapters/postgres/events_test.go`: pruebas del payload y la recuperación de revisión.
- `backend/internal/catalog/adapters/http/events.go`: broker tipado y streams SSE para cliente/admin.
- `backend/internal/catalog/adapters/http/events_test.go`: framing SSE, snapshot inicial y coalescencia.
- `backend/cmd/api/main.go`: arranque/cierre del listener y rutas protegidas para ambos tipos de sesión.
- `backend/api/openapi.yaml`: contrato de `/v1/catalog/events` y `/v1/admin/catalog/events`.
- `backend/internal/admin/adapters/thumbnail/capture.go`: claves inmutables para portadas capturadas.
- `backend/internal/admin/adapters/thumbnail/preview.go`: carpeta versionada para manifiesto y sprites de preview.
- `backend/internal/admin/adapters/thumbnail/capture_test.go`: prueba de que dos capturas producen URLs diferentes.
- `backend/internal/platform/s3store/handler.go`: ETag y caché larga para objetos inmutables.
- `backend/internal/platform/s3store/handler_test.go`: contrato HTTP de assets.
- `backend/internal/admin/application/asset_cleanup.go`: recolección conservadora de versiones sin referencia.
- `backend/internal/admin/application/asset_cleanup_test.go`: protección de assets activos y ventana de retención.
- `admin/src/catalogEvents.ts`: parser, reconexión y hook/provider del stream admin.
- `admin/src/catalogEvents.test.ts`: pruebas de eventos fragmentados y reconexión.
- `admin/src/main.tsx`: proveedor global y recarga selectiva de las vistas activas.
- `admin/src/main.test.tsx`: prueba de actualización remota sin perder un formulario abierto.
- `app/src/main/java/com/tecnocable/go/domain/model/CatalogChange.kt`: modelo de invalidación.
- `app/src/main/java/com/tecnocable/go/domain/repository/CatalogUpdatesRepository.kt`: `Flow<CatalogChange>` compartido.
- `app/src/main/java/com/tecnocable/go/data/remote/tv/RemoteCatalogUpdatesRepository.kt`: parser SSE, snapshot inicial y reconexión.
- `app/src/main/java/com/tecnocable/go/presentation/screens/home/HomeViewModel.kt`: recarga silenciosa del home.
- `app/src/main/java/com/tecnocable/go/presentation/screens/series/SeriesViewModel.kt`: recarga conservando temporada/episodio.
- `app/src/main/java/com/tecnocable/go/presentation/screens/player/PlayerViewModel.kt`: actualización de metadata, arte y previews activos.
- `app/src/mock/java/com/tecnocable/go/data/mock/MockCatalogUpdatesRepository.kt`: stream vacío para el flavor sin backend.
- `app/src/mock/java/com/tecnocable/go/di/MockRepositoryModule.kt`: binding mock del contrato actualizado.
- `app/src/test/java/com/tecnocable/go/data/remote/tv/RemoteCatalogUpdatesRepositoryTest.kt`: contrato y reconexión SSE.
- `app/src/test/java/com/tecnocable/go/presentation/screens/home/HomeViewModelTest.kt`: actualización visible y preservación de foco.
- `docs/verification/catalog-realtime-sync.md`: matriz de comprobación extremo a extremo y resultados.

---

### Task 1: Hacer que cada commit editorial produzca una revisión durable

**Files:**
- Create: `backend/migrations/000026_catalog_revision_events.sql`

**Interfaces:**
- Produces: tabla singleton `catalog_state(id boolean, revision bigint, updated_at timestamptz)`.
- Produces: canal PostgreSQL `catalog_changed` con JSON `{"revision":N,"resource":"channels","changed_at":"..."}`.

- [ ] **Step 1: Escribir la migración con estado y función transaccional**

```sql
-- +goose Up
CREATE TABLE catalog_state (
    id BOOLEAN PRIMARY KEY DEFAULT TRUE CHECK (id),
    revision BIGINT NOT NULL DEFAULT 0,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
INSERT INTO catalog_state (id) VALUES (TRUE) ON CONFLICT (id) DO NOTHING;

CREATE OR REPLACE FUNCTION publish_catalog_change() RETURNS trigger AS $$
DECLARE
    next_revision BIGINT;
    changed_at TIMESTAMPTZ;
BEGIN
    UPDATE catalog_state
       SET revision = revision + 1, updated_at = clock_timestamp()
     WHERE id = TRUE
     RETURNING revision, updated_at INTO next_revision, changed_at;
    PERFORM pg_notify('catalog_changed', json_build_object(
        'revision', next_revision,
        'resource', TG_TABLE_NAME,
        'changed_at', changed_at
    )::text);
    RETURN NULL;
END;
$$ LANGUAGE plpgsql;

DO $$
DECLARE catalog_table TEXT;
BEGIN
    FOREACH catalog_table IN ARRAY ARRAY[
        'categories', 'channels', 'movies', 'series', 'seasons', 'episodes',
        'playback_sources', 'content_preview_thumbnails'
    ] LOOP
        EXECUTE format(
            'CREATE TRIGGER %I_catalog_changed AFTER INSERT OR UPDATE OR DELETE ON %I FOR EACH STATEMENT EXECUTE FUNCTION publish_catalog_change()',
            catalog_table, catalog_table
        );
    END LOOP;
END;
$$;

-- +goose Down
DO $$
DECLARE catalog_table TEXT;
BEGIN
    FOREACH catalog_table IN ARRAY ARRAY[
        'categories', 'channels', 'movies', 'series', 'seasons', 'episodes',
        'playback_sources', 'content_preview_thumbnails'
    ] LOOP
        EXECUTE format('DROP TRIGGER IF EXISTS %I_catalog_changed ON %I', catalog_table, catalog_table);
    END LOOP;
END;
$$;
DROP FUNCTION IF EXISTS publish_catalog_change();
DROP TABLE IF EXISTS catalog_state;
```

- [ ] **Step 2: Aplicar la migración y comprobar atomicidad**

Run: `cd backend && go run ./cmd/api` con el stack local iniciado, después editar un canal desde admin.

Expected: `SELECT revision FROM catalog_state WHERE id=TRUE` aumenta sólo después de que la mutación responde correctamente; una transacción revertida no lo aumenta.

- [ ] **Step 3: Commit**

```bash
git add backend/migrations/000026_catalog_revision_events.sql
git commit -m "feat(backend): version catalog changes transactionally"
```

### Task 2: Convertir las revisiones PostgreSQL en SSE recuperable y multi-instancia

**Files:**
- Create: `backend/internal/catalog/domain/event.go`
- Create: `backend/internal/catalog/adapters/postgres/events.go`
- Create: `backend/internal/catalog/adapters/postgres/events_test.go`
- Modify: `backend/internal/catalog/adapters/http/events.go`
- Modify: `backend/internal/catalog/adapters/http/events_test.go`
- Modify: `backend/cmd/api/main.go`
- Modify: `backend/api/openapi.yaml`

**Interfaces:**
- Produces: `domain.CatalogEvent{Revision int64, Resource string, ChangedAt time.Time}`.
- Produces: `EventSource.Current(context.Context) (domain.CatalogEvent, error)` y `EventSource.Listen(context.Context, func(domain.CatalogEvent)) error`.
- Produces: SSE `catalog.snapshot` al conectar y `catalog.changed` tras cada commit; ambos llevan `id: <revision>`.
- Consumes: tabla/canal de Task 1.

- [ ] **Step 1: Escribir pruebas fallidas del contrato PostgreSQL**

En `events_test.go`, probar de forma separada que el decodificador acepta el JSON exacto y rechaza revisión cero, recurso vacío o fecha inválida:

```go
func TestDecodeCatalogEvent(t *testing.T) {
    got, err := decodeCatalogEvent([]byte(`{"revision":42,"resource":"channels","changed_at":"2026-09-22T15:04:05Z"}`))
    if err != nil || got.Revision != 42 || got.Resource != "channels" {
        t.Fatalf("event=%#v err=%v", got, err)
    }
}
```

- [ ] **Step 2: Ejecutar la prueba y confirmar el fallo**

Run: `cd backend && go test ./internal/catalog/adapters/postgres -run CatalogEvent -v`

Expected: FAIL porque `decodeCatalogEvent` todavía no existe.

- [ ] **Step 3: Crear el modelo y listener con reconexión**

```go
type CatalogEvent struct {
    Revision  int64     `json:"revision"`
    Resource  string    `json:"resource"`
    ChangedAt time.Time `json:"changed_at"`
}
```

`Current` lee `catalog_state`; `Listen` adquiere una conexión dedicada, ejecuta `LISTEN catalog_changed`, llama `WaitForNotification`, decodifica el JSON y vuelve a adquirir conexión con backoff de 1, 2, 4, 8 y máximo 30 segundos mientras el contexto siga activo. Después de cada reconexión compara `Current().Revision` con la última revisión entregada y emite un evento `resource: "catalog"` si existe un salto.

- [ ] **Step 4: Escribir primero las pruebas SSE**

Actualizar `events_test.go` para comprobar:

```go
func TestEventStreamStartsWithAuthorizedSnapshot(t *testing.T) { /* id + event + JSON */ }
func TestEventBrokerDropsOlderRevisionForSlowSubscriber(t *testing.T) { /* conserva la revisión mayor */ }
func TestEventStreamSendsCommittedChange(t *testing.T) { /* snapshot 41, changed 42 */ }
```

Expected framing:

```text
id: 42
event: catalog.changed
data: {"revision":42,"resource":"channels","changed_at":"2026-09-22T15:04:05Z"}

```

- [ ] **Step 5: Cambiar el broker de `struct{}` a revisión tipada**

Cada suscriptor mantiene un canal de capacidad 1. Si está lleno, el broker retira el evento pendiente y conserva el evento con mayor `Revision`. `ServeHTTP` solicita `Current` y escribe primero `catalog.snapshot`; mantiene heartbeat cada 20 segundos y `X-Accel-Buffering: no`.

- [ ] **Step 6: Cablear una sola fuente a las dos rutas autenticadas**

En `main.go`:

```go
catalogEventSource := catalogpostgres.NewEventSource(database)
catalogEvents := cataloghttp.NewEventBroker(catalogEventSource)
go catalogEvents.Run(shutdownSignal)

mux.Handle("GET /v1/catalog/events", protected(catalogEvents))
mux.Handle("GET /v1/admin/catalog/events", adminProtected(catalogEvents))
```

Eliminar `NotifyOnSuccess` y las llamadas manuales `catalogEvents.Notify()`: los triggers cubren mutaciones HTTP, procesamiento asíncrono y miniaturas periódicas sin eventos duplicados.

- [ ] **Step 7: Documentar ambos streams en OpenAPI**

Definir respuesta `200 text/event-stream`, autenticación correspondiente y schema `CatalogEvent` con `revision`, `resource`, `changed_at`. Aclarar que `catalog.snapshot` obliga a refrescar al conectar/reconectar.

- [ ] **Step 8: Ejecutar backend completo**

Run: `cd backend && go test ./...`

Expected: PASS, incluyendo las pruebas nuevas y las existentes de rutas admin/catálogo.

- [ ] **Step 9: Commit**

```bash
git add backend/internal/catalog backend/cmd/api/main.go backend/api/openapi.yaml
git commit -m "feat(backend): stream durable catalog revisions"
```

### Task 3: Hacer inmutables las imágenes y previews generados

**Files:**
- Modify: `backend/internal/admin/adapters/thumbnail/capture.go`
- Modify: `backend/internal/admin/adapters/thumbnail/preview.go`
- Modify: `backend/internal/admin/adapters/thumbnail/capture_test.go`
- Modify: `backend/internal/admin/adapters/thumbnail/preview_test.go`
- Modify: `backend/internal/platform/s3store/handler.go`
- Create: `backend/internal/platform/s3store/handler_test.go`
- Create: `backend/internal/admin/application/asset_cleanup.go`
- Create: `backend/internal/admin/application/asset_cleanup_test.go`
- Modify: `backend/internal/platform/config/config.go`
- Modify: `backend/cmd/api/main.go`

**Interfaces:**
- Produces: `/assets/thumbnails/<tipo>/<entity-id>/<uuid>.jpg` por captura.
- Produces: `/assets/thumbnails/previews/<tipo>/<entity-id>/<uuid>/index.vtt` y sprites en la misma carpeta.
- Produces: `Cache-Control: public, max-age=31536000, immutable` y `ETag` del objeto.
- Consumes: actualización de URL en PostgreSQL, que dispara la revisión de Task 1.

- [ ] **Step 1: Escribir pruebas fallidas de versionado**

Inyectar `newVersion func() string` en `Capture` y comprobar que versiones `v1` y `v2` generan claves distintas para el mismo canal. Para previews, comprobar que `index.vtt` referencia sprites relativos dentro de la carpeta versionada.

```go
wantFirst := "/assets/thumbnails/channels/channel-1/v1.jpg"
wantSecond := "/assets/thumbnails/channels/channel-1/v2.jpg"
```

- [ ] **Step 2: Ejecutar las pruebas y confirmar que hoy se sobrescribe la misma clave**

Run: `cd backend && go test ./internal/admin/adapters/thumbnail -run 'Immutable|Versioned' -v`

Expected: FAIL; el código actual devuelve `channel-1.jpg` y reutiliza la carpeta de preview.

- [ ] **Step 3: Implementar claves inmutables**

Usar `uuid.NewString()` como versión por defecto y formar rutas con `filepath.Join(folder, entityID, version+".jpg")`. Crear una única versión al inicio de cada generación de preview y reutilizarla para `index.vtt` y todos los sprites. Guardar primero objetos en MinIO y actualizar después la URL de base de datos; si falla la captura, la URL anterior permanece válida.

- [ ] **Step 4: Añadir cabeceras de asset inmutable**

```go
w.Header().Set("Content-Type", stat.ContentType)
w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
w.Header().Set("ETag", fmt.Sprintf("%q", stat.ETag))
if r.Header.Get("If-None-Match") == w.Header().Get("ETag") {
    w.WriteHeader(http.StatusNotModified)
    return
}
```

- [ ] **Step 5: Recolectar únicamente versiones antiguas sin referencia**

Crear `AssetCleanupWorker` con dos puertos: el repositorio devuelve el conjunto de URLs internas actualmente referenciadas por canales, películas, series, episodios y previews; el almacén lista objetos bajo `thumbnails/` y elimina sólo los que simultáneamente (a) no están referenciados y (b) tienen más de 7 días. Ejecutarlo una vez al día desde `main.go`, configurable con `ASSET_CLEANUP_ENABLED` y `ASSET_RETENTION=168h`. La prueba debe demostrar que nunca elimina la URL activa, aunque sea antigua, y que conserva durante siete días una versión reemplazada para clientes que aún la tengan en pantalla.

- [ ] **Step 6: Ejecutar pruebas focalizadas y backend completo**

Run: `cd backend && go test ./internal/admin/adapters/thumbnail ./internal/platform/s3store && go test ./...`

Expected: PASS; dos capturas tienen URLs distintas y un GET condicional responde `304`.

- [ ] **Step 7: Commit**

```bash
git add backend/internal/admin/adapters/thumbnail backend/internal/admin/application/asset_cleanup.go backend/internal/admin/application/asset_cleanup_test.go backend/internal/platform/s3store backend/internal/platform/config/config.go backend/cmd/api/main.go
git commit -m "fix(media): version generated image assets"
```

### Task 4: Sincronizar todas las sesiones del panel admin

**Files:**
- Create: `admin/src/catalogEvents.ts`
- Create: `admin/src/catalogEvents.test.ts`
- Modify: `admin/src/main.tsx`
- Modify: `admin/src/main.test.tsx`

**Interfaces:**
- Consumes: `GET /v1/admin/catalog/events` con Bearer admin.
- Produces: `CatalogChange { revision: number; resource: string; changed_at: string }`.
- Produces: hook `useCatalogChange(resources: string[]): CatalogChange | null`.

- [ ] **Step 1: Escribir pruebas fallidas del parser y backoff**

Cubrir un evento dividido entre varios chunks, heartbeats, `catalog.snapshot`, `catalog.changed`, aborto sin reconexión y reconexión 1–30 segundos. Usar timers falsos de Vitest.

```ts
expect(events).toEqual([
  { revision: 42, resource: "channels", changed_at: "2026-09-22T15:04:05Z" },
]);
```

- [ ] **Step 2: Implementar un único stream global**

`CatalogEventsProvider` abre `fetch(..., { headers: { Accept: "text/event-stream", Authorization: ... }, signal })`, conserva la mayor revisión y expone el último cambio por contexto. Cierra el `AbortController` al cerrar sesión/desmontar y reinicia el backoff al recibir cualquier evento válido.

- [ ] **Step 3: Conectar recargas por recurso**

En `Dashboard`, `Movies`, `SeriesAdmin`, `Channels`, `Categories` y `Featured`, leer el hook y añadir `change?.revision` a los efectos de carga sólo cuando `resource` sea relevante. `SeriesAdmin` vuelve a cargar serie, temporada y episodios seleccionados respetando los request IDs que ya evitan respuestas fuera de orden.

- [ ] **Step 4: Proteger borradores activos**

Si hay un diálogo/formulario con campos modificados, no reemplazar sus estados. Actualizar la lista detrás y mostrar `El catálogo cambió en otra sesión. Guarda o cierra para cargar la versión nueva.` con `aria-live="polite"`. Al cerrar o guardar, ejecutar `load()` y limpiar el aviso.

- [ ] **Step 5: Probar sincronización entre dos sesiones simuladas**

En `main.test.tsx`, emitir `catalog.changed` después de la carga inicial y verificar una segunda petición al endpoint activo. Abrir un diálogo, editar un texto, emitir otro evento y comprobar que el valor escrito se conserva y aparece el aviso.

- [ ] **Step 6: Ejecutar frontend**

Run: `cd admin && npm test && npm run build`

Expected: Vitest PASS y build TypeScript/Vite exitoso.

- [ ] **Step 7: Commit**

```bash
git add admin/src/catalogEvents.ts admin/src/catalogEvents.test.ts admin/src/main.tsx admin/src/main.test.tsx
git commit -m "feat(admin): refresh catalog from live revisions"
```

### Task 5: Consolidar la sincronización Android y refrescar imágenes sin parpadeo

**Files:**
- Create: `app/src/main/java/com/tecnocable/go/domain/model/CatalogChange.kt`
- Modify: `app/src/main/java/com/tecnocable/go/domain/repository/CatalogUpdatesRepository.kt`
- Modify: `app/src/main/java/com/tecnocable/go/data/remote/tv/RemoteCatalogUpdatesRepository.kt`
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/home/HomeViewModel.kt`
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/series/SeriesViewModel.kt`
- Modify: `app/src/main/java/com/tecnocable/go/presentation/screens/player/PlayerViewModel.kt`
- Create: `app/src/mock/java/com/tecnocable/go/data/mock/MockCatalogUpdatesRepository.kt`
- Modify: `app/src/mock/java/com/tecnocable/go/di/MockRepositoryModule.kt`
- Modify: `app/src/test/java/com/tecnocable/go/data/remote/tv/RemoteCatalogUpdatesRepositoryTest.kt`
- Modify: `app/src/test/java/com/tecnocable/go/presentation/screens/home/HomeViewModelTest.kt`
- Modify: `app/src/test/java/com/tecnocable/go/presentation/screens/player/PlayerViewModelTest.kt`

**Interfaces:**
- Produces: `data class CatalogChange(val revision: Long, val resource: String, val changedAt: Instant)`.
- Changes: `CatalogUpdatesRepository.observeChanges(): Flow<CatalogChange>`.
- Consumes: `catalog.snapshot` y `catalog.changed` del Task 2.

- [ ] **Step 1: Actualizar primero las pruebas de red**

Hacer que MockWebServer entregue snapshot 41 y cambio 42; esperar ambos en orden, ignorar una repetición de 42 y aceptar 43 tras reconexión. Verificar Bearer y `Accept: text/event-stream`.

- [ ] **Step 2: Implementar parsing tipado, deduplicación y una sola conexión compartida**

Decodificar `data:` con kotlinx.serialization, emitir sólo revisiones mayores que la última observada y mantener el backoff existente. Dentro del repositorio `@Singleton`, convertir el flow frío en `shareIn(CoroutineScope(SupervisorJob() + Dispatchers.IO), SharingStarted.WhileSubscribed(5_000), replay = 1)` para que Home, Series y Player compartan una sola conexión. Un `catalog.snapshot` también se emite: garantiza una lectura actual al volver del background o recuperar red.

- [ ] **Step 3: Mantener actualización silenciosa en Home**

Cambiar la colección de `Unit` por `CatalogChange`; `refreshCatalogNow()` mantiene el `Success` actual durante la petición, aplica el snapshot completo al finalizar y conserva `currentTab`, `focusedContentId`, favoritos y progreso. `collectLatest` cancela una recarga obsoleta si llega una revisión nueva.

- [ ] **Step 4: Actualizar detalle de serie y player**

`SeriesViewModel` conserva temporada y episodio por ID. `PlayerViewModel`, ante recursos `movies`, `series`, `episodes` o `content_preview_thumbnails`, vuelve a consultar metadata del contenido actual y previews sin reiniciar ExoPlayer ni solicitar un playback nuevo; sólo reemplaza los datos visuales del estado `Ready`.

- [ ] **Step 5: Verificar que Coil carga el objeto nuevo por URL**

En pruebas de ViewModel, devolver primero `/assets/.../v1.jpg` y después `/assets/.../v2.jpg`; confirmar que el estado publicado contiene `v2.jpg`. No llamar a `imageLoader.memoryCache.clear()`: la clave de URL inmutable provoca la carga nueva y conserva rendimiento del resto de imágenes.

- [ ] **Step 6: Mantener operativo el flavor mock**

Crear `MockCatalogUpdatesRepository` con `observeChanges() = emptyFlow<CatalogChange>()` y enlazarlo en `MockRepositoryModule`; el mock no inventa cambios remotos, pero sigue compilando con el contrato tipado.

- [ ] **Step 7: Ejecutar unit tests y compilación remota**

Run:

```bash
./gradlew :app:testStagingDebugUnitTest :app:assembleStagingDebug :app:assembleMockDebug
```

Expected: BUILD SUCCESSFUL; pruebas SSE, Home y Player en verde.

- [ ] **Step 8: Commit**

```bash
git add app/src/main app/src/test
git commit -m "feat(android): apply live catalog and artwork updates"
```

### Task 6: Verificar el recorrido completo y fijar criterios operativos

**Files:**
- Create: `docs/verification/catalog-realtime-sync.md`
- Modify: `deploy/nginx/nginx.conf`

**Interfaces:**
- Validates: admin → PostgreSQL → listener → SSE → admin/Android → nueva URL de imagen.

- [ ] **Step 1: Añadir configuración explícita para SSE en nginx**

Para las rutas de eventos, fijar `proxy_buffering off`, `proxy_cache off`, `proxy_read_timeout 1h` y conservar `Authorization`. Mantener el resto de `/v1/` con su configuración actual.

- [ ] **Step 2: Levantar el stack y abrir dos consumidores**

Run: `docker compose -f deploy/compose.yaml up -d --build api admin nginx` y abrir el admin en dos pestañas; ejecutar `stagingDebug` en el emulador Android TV.

Expected: ambos admins y TV reciben snapshot inicial sin errores; las conexiones permanecen abiertas más de 60 segundos gracias al heartbeat.

- [ ] **Step 3: Ejecutar matriz de aceptación**

Registrar hora de commit, hora de evento y hora de render para:

1. cambiar nombre/orden/publicación de categoría;
2. cambiar portada y backdrop de película/serie;
3. editar thumbnail de episodio;
4. recapturar manualmente un canal dos veces;
5. esperar una captura periódica del worker;
6. desconectar la TV, cambiar contenido y reconectarla;
7. mantener un formulario admin sucio mientras otra sesión cambia el mismo recurso;
8. reiniciar una instancia API durante un stream.

Expected: actualización visible sin reinicio, imagen nueva con URL distinta, foco conservado, sin pérdida de borrador y recuperación automática tras reconectar.

- [ ] **Step 4: Medir y documentar el SLO**

La verificación pasa si el evento empieza a recargar en menos de 2 segundos en LAN en 19 de 20 cambios, no hay imágenes antiguas después de aplicar el nuevo snapshot y no se observa más de una recarga simultánea por pantalla. Guardar comandos, versiones, resultados y cualquier desviación reproducible en el documento.

- [ ] **Step 5: Ejecutar la regresión completa**

Run:

```bash
cd backend && go test ./...
cd ../admin && npm test && npm run build
cd .. && ./gradlew :app:testStagingDebugUnitTest :app:assembleStagingDebug :app:lintStagingDebug
```

Expected: todas las suites pasan y Android lint no introduce errores nuevos.

- [ ] **Step 6: Commit**

```bash
git add deploy/nginx/nginx.conf docs/verification/catalog-realtime-sync.md
git commit -m "docs: verify realtime catalog synchronization"
```

---

## Rollout recomendado

1. Desplegar Tasks 1–3 primero: el backend seguirá siendo compatible con el cliente actual, pero ya cerrará el problema de imágenes cacheadas y cambios de workers.
2. Desplegar Task 4: las sesiones admin comenzarán a sincronizarse entre sí.
3. Publicar el APK de Task 5: acepta el evento tipado; durante transición el endpoint conserva la misma URL y autenticación.
4. Ejecutar Task 6 en staging antes de producción.

## Criterios de cierre

- Una mutación exitosa y una actualización de worker incrementan `catalog_state.revision`.
- Ambas rutas SSE entregan snapshot inicial y cambios posteriores con la misma revisión.
- Dos capturas del mismo contenido producen URLs diferentes.
- Otra pestaña admin y Android muestran el cambio sin recarga/reinicio manual.
- Reconexión recupera el estado vigente aunque el evento original se haya perdido.
- Ningún evento expone título, URL privada, customer ref, perfil o token.
- Formularios sucios, foco de TV y reproducción activa no se reinician por una invalidación.
