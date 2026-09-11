# Plan: Corrección del cruce de fuentes y portadas entre episodios

## Goal

Corregir el episodio 1 de “Tom y JErry” para que reproduzca y muestre únicamente su propio contenido, eliminar la portada de “Miércoles” que quedó asociada a ese episodio y prevenir que una misma fuente de video vuelva a registrarse en dos episodios distintos.

El alcance incluye datos, backend, Admin web y los contratos del cliente TV. No se rediseñará el reproductor ni se modificarán sus colores, tamaños, controles o navegación visual.

## Architecture and data flow

La fuente de verdad para un episodio debe seguir esta cadena:

```text
Admin URL del episodio
  -> playback_sources.source_url_encrypted
  -> validación HTTP/FFmpeg
  -> reproducción TV mediante playback_id
  -> captura de artwork/fotogramas desde la misma URL
  -> catálogo: episode_id -> season_id -> series_id
  -> tarjeta y reproductor TV
```

La imagen generada debe identificarse como perteneciente a la revisión de la fuente que la produjo. `thumbnail_url` (fotograma de metadata, si existe) y `artwork_url` (captura generada desde el video) no deben volver a tratarse como el mismo dato.

## Tech stack

- Backend: Go, PostgreSQL, pgx, Goose migrations, FFmpeg y MinIO.
- Admin: React + TypeScript + Vite.
- Cliente TV: Kotlin, Jetpack Compose for TV, Retrofit/JSON y Coil.
- Validación: tests Go, tests unitarios Android, Compose tests, build TypeScript y prueba manual contra Docker Compose.

## Global constraints

- No confiar en el nombre del archivo (`MRLNAS01E01`, `MRLNAS02E01`, etc.); verificar siempre el contenido mediante preview o un frame real.
- No ejecutar un `UPDATE` amplio sobre episodios ni borrar portadas sin identificar primero los UUID exactos.
- No imprimir URLs desencriptadas, tokens ni secretos en logs de producción.
- No reutilizar una URL de episodio para otra serie salvo que exista una decisión editorial explícita y registrada.
- Mantener cada episodio como borrador hasta que su fuente haya sido validada.
- Conservar las imágenes de metadata válidas; solo invalidar la captura generada que pertenece a una fuente anterior.
- No tocar el diseño existente del reproductor.

## Diagnóstico confirmado

La relación de catálogo no está mezclando los UUID:

- “Miércoles”, temporada 1, episodio 1: `fe29af9b-f2d2-419c-8850-5dd1d78ae343`.
- “Tom y JErry”, temporada 1, episodio 1: `048fef01-484f-4167-a3c6-6edddb715b17`.
- La consulta episodio → temporada → serie devuelve el `series_id` correcto y no hay duplicados de `(season_id, episode_number)`.

El error está en las fuentes persistidas:

- Miércoles E1 y Tom y JErry E1 apuntan a `MRLNAS01E01.mp4`.
- Tom y JErry E2 apunta a `MRLNAS02E01.mp4`.
- Los dos archivos locales inspeccionados contienen material de Miércoles, no de Tom y Jerry.
- La portada guardada bajo el UUID de Tom y JErry E1 es visualmente el mismo fotograma de Miércoles.

Además, el flujo actual conserva una portada existente cuando se cambia la fuente. Por eso corregir únicamente la URL y pulsar “Preparar para TV” no necesariamente reemplaza la imagen errónea: `queuePreparation` detecta `artwork_url`/`thumbnail_url` no vacíos y el worker evita recapturarla.

## Plan de implementación

### 1. Reparar los registros actuales de forma controlada

Archivos/áreas:

- Admin web: `admin/src/main.tsx`.
- Endpoints existentes: `POST /v1/admin/{entity_type}/{entity_id}/preview`, `POST /v1/admin/{entity_type}/{entity_id}/validate-source` y `POST /v1/admin/{entity_type}/{entity_id}/recapture-thumbnail`.
- Datos PostgreSQL de las filas identificadas arriba.

Pasos:

1. Auditar todos los episodios de “Tom y JErry”, no solo el E1. Mostrar para cada uno título, temporada, número, UUID y preview de la fuente actual.
2. No usar `MRLNAS01E01.mp4` ni `MRLNAS02E01.mp4` como reemplazo de Tom y Jerry sin verificar el contenido; ambos están identificados como material de Miércoles.
3. En Admin, editar cada episodio de Tom y Jerry con el enlace real de Tom y Jerry. El backend debe mantenerlo como borrador, reemplazar la fuente y dejarla en `PENDING` hasta validarla.
4. Ejecutar validación de fuente y comprobar dos cosas: que responde correctamente y que el preview muestra Tom y Jerry. HTTP 200/206 por sí solo no confirma identidad editorial.
5. Después de validar la fuente correcta, recapturar la portada del episodio. La acción debe sobrescribir únicamente la captura generada obsoleta y generar una nueva revisión de asset.
6. Regenerar los fotogramas de scrub del episodio y comprobar que el primer, medio y último frame pertenecen al mismo contenido.
7. Verificar reproducción completa desde el catálogo TV, entrada directa por episodio y salida del reproductor. La tarjeta de E1 debe mostrar la imagen de Tom y Jerry y la sección “Temporada 1” debe contener solo sus episodios.

Resultado esperado de esta fase: ningún episodio de Tom y Jerry conserva una fuente o artwork originado en Miércoles. Si no existe todavía una fuente real de Tom y Jerry en el almacenamiento local, el episodio debe seguir como borrador y mostrar “fuente pendiente”, no reutilizar una fuente de otra serie.

### 2. Separar identidad de fuente y generación de artwork en backend

Archivos:

- Nueva migración: `backend/migrations/000014_episode_source_integrity.sql`.
- `backend/internal/admin/application/service.go`.
- `backend/internal/admin/adapters/postgres/repository.go`.
- `backend/internal/admin/application/media_processing.go`.
- `backend/internal/admin/adapters/thumbnail/capture.go`.

Cambios:

1. Agregar a `playback_sources` una huella determinística de la URL normalizada, por ejemplo `source_url_fingerprint`, indexada y nullable durante la migración inicial. La URL continuará cifrada; la huella no debe permitir reconstruirla.
2. Normalizar solo lo seguro para comparar: espacios exteriores, esquema/host en minúsculas y puertos equivalentes. No cambiar la ruta ni la URL usada por el reproductor si su servidor distingue mayúsculas.
3. Agregar al episodio una referencia de revisión de artwork, por ejemplo `artwork_source_fingerprint` y `artwork_revision` o un equivalente. Esto permite saber si la imagen fue generada desde la fuente actual.
4. Al crear o reemplazar una fuente, calcular la huella en la capa de aplicación y guardarla junto con el registro cifrado.
5. Antes de guardar un episodio, buscar otra asociación activa de tipo episodio con la misma huella. Si la encuentra, responder `409 SOURCE_ALREADY_ASSIGNED` con los datos seguros de la serie, temporada y episodio que ya la usan. No devolver la URL desencriptada.
6. Aplicar el bloqueo únicamente entre episodios. No bloquear canales que compartan señal ni películas que por operación puedan tener una fuente reutilizada.
7. En un reemplazo de fuente, marcar como obsoleta la captura generada de la fuente anterior. No borrar automáticamente el `thumbnail_url` de metadata si está identificado como una imagen editorial válida.
8. Cambiar `ArtworkPresence` para que no considere una captura de otra revisión como “portada existente”. La cola debe volver a incluir `ARTWORK_CAPTURE` cuando cambió la fuente.
9. Hacer que `SetArtworkIfMissing` y `UpdateArtworkURL` registren la huella de la fuente que produjo la captura. Evitar copiar automáticamente una captura generada a `thumbnail_url` cuando ese campo representa metadata de episodio.
10. Generar un key versionado para el artwork, por ejemplo usando UUID de episodio + revisión o huella corta. No reutilizar el mismo objeto y URL HTTP después de recapturar: Nginx y Coil pueden conservar la imagen vieja durante el `max-age` actual.
11. Mantener una limpieza posterior de assets huérfanos, separada de la reparación. Primero se debe garantizar que el nuevo asset está referenciado y servido correctamente.

### 3. Hacer la reparación de artwork segura y visible en Admin

Archivos:

- `admin/src/main.tsx`.
- `admin/src/components/Dialogs.tsx` si el preview o confirmación necesita una variante.
- `admin/src/styles.css` solo para el estado de la nueva acción, sin alterar el layout del reproductor.
- `backend/internal/admin/adapters/http/handler.go` para mapear errores `409` y estados de recaptura.

Cambios:

1. En `EpisodeEditDialog`, incluir una acción “Previsualizar fuente” antes de guardar el enlace.
2. Mostrar el contexto completo al editar: serie, temporada, número y título del episodio. Esto reduce errores al pegar enlaces en una temporada distinta.
3. Añadir “Recapturar portada” para episodios. Debe pedir confirmación y explicar que sustituirá la captura generada, no la metadata editorial.
4. Si el backend devuelve `SOURCE_ALREADY_ASSIGNED`, mostrar: “Esta fuente ya está asignada a [serie] · [temporada] · [episodio]”. No permitir guardar hasta elegir otra fuente.
5. Mostrar estados separados: fuente validada, portada capturada para la revisión actual, fotogramas generados y metadata de episodio.
6. Después de reemplazar/recapturar, volver a cargar el episodio y usar la URL versionada devuelta por API. No confiar en el objeto React anterior para pintar la imagen.
7. Añadir protección contra respuestas fuera de orden al cambiar rápidamente de serie o temporada: cada carga de temporadas/episodios debe verificar que la respuesta corresponde al `seriesId`/`seasonId` vigente antes de hacer `setState`.
8. Mantener las claves React por UUID (`series.id`, `season.id`, `episode.id`) y nunca por número de episodio o índice.

### 4. Endurecer el contrato de catálogo y el cliente TV

Archivos:

- `backend/internal/catalog/adapters/postgres/series_repository.go`.
- `backend/internal/catalog/adapters/http/series_handler.go`.
- `backend/internal/catalog/adapters/http/series_handler_test.go`.
- `app/src/main/java/com/tecnocable/go/data/remote/tv/TvDtos.kt`.
- `app/src/main/java/com/tecnocable/go/data/remote/tv/RemoteSeriesRepository.kt`.
- `app/src/main/java/com/tecnocable/go/domain/model/Episode.kt`.
- `app/src/main/java/com/tecnocable/go/presentation/screens/player/PlayerViewModel.kt`.
- `app/src/main/java/com/tecnocable/go/presentation/screens/player/components/EpisodeExitRail.kt`.
- `app/src/main/java/com/tecnocable/go/presentation/screens/series/SeriesScreen.kt`.

Cambios:

1. Mantener explícita la cadena `episode.season_id -> season.series_id` en las consultas de catálogo. La consulta actual ya filtra la serie correctamente; agregar una aserción/test de pertenencia para que una futura modificación no pueda devolver un episodio de otra serie.
2. Mantener en cada payload `id`, `season_id`, `series_id`, `series_title`, `season_number`, `episode_number`, `thumbnail_url` y `artwork_url`.
3. Evitar en `RemoteSeriesRepository.toEpisode()` perder la semántica haciendo únicamente `artworkUrl ?: thumbnailUrl`. Representar ambas imágenes o definir una función de selección explícita por superficie:
   - reproductor y portada generada: `artwork_url` versionado;
   - tarjeta editorial de episodio: `thumbnail_url`, con fallback a artwork si falta.
4. En `PlayerViewModel`, aceptar detalles de salida solo si `detail.series.id == content.seriesId` y el episodio actual existe dentro de la temporada seleccionada. Si no coincide, descartar la respuesta y mostrar estado seguro, nunca datos de otra serie.
5. En `PlayerExitDetailsState`, seleccionar temporada por `content.seasonNumber` y episodio actual por UUID; no usar el número `1` como identidad.
6. Mantener las claves `LazyRow` por `episode.id` y `season.id`. No modificar el diseño, tamaño ni estilo de las tarjetas ya aprobadas.
7. Hacer que Coil reciba la URL versionada completa. Al cambiar el asset, la nueva URL debe provocar una nueva carga sin depender de limpiar manualmente toda la caché.

### 5. Backfill y auditoría de datos existentes

Archivos sugeridos:

- `backend/internal/admin/adapters/postgres/source_integrity.go`.
- `backend/internal/admin/application/source_integrity.go`.
- Comando operativo nuevo, por ejemplo `backend/cmd/source-audit/main.go`, protegido para entorno administrativo.
- Tests asociados en `backend/internal/admin/application/source_integrity_test.go`.

Procedimiento:

1. Crear un modo de auditoría solo lectura que recorra fuentes de episodios, las desencripte dentro del backend, calcule su huella y reporte grupos duplicados con serie/temporada/episodio.
2. Ejecutar el reporte antes de actualizar cualquier dato. El reporte debe identificar como mínimo los dos episodios de Tom y Jerry y Miércoles afectados.
3. Ejecutar un backfill controlado de `source_url_fingerprint` para fuentes existentes. La migración SQL no puede calcularlo directamente porque el valor original está cifrado.
4. Clasificar el artwork actual: metadata externa, captura generada, captura de fuente antigua o desconocido.
5. Para la reparación concreta, invalidar únicamente el artwork de Tom y Jerry que proviene de Miércoles, recapturar después de asociar una fuente real y conservar el asset viejo hasta confirmar la nueva respuesta.
6. Registrar auditoría con UUID, acción, huella, fuente anterior/nueva en forma segura y resultado de validación, sin guardar la URL plana.

### 6. Pruebas automatizadas

Backend:

- `backend/internal/admin/application/service_test.go`: rechaza una URL de episodio ya usada por otro episodio; permite la misma URL al editar el propio episodio; no bloquea canales.
- `backend/internal/admin/application/media_processing_worker_test.go`: una fuente nueva invalida la revisión anterior y vuelve a capturar artwork; una fuente sin cambio conserva el artwork correcto.
- `backend/internal/admin/adapters/thumbnail/capture_test.go`: dos revisiones producen keys distintos y el key no depende de una URL cacheada anterior.
- `backend/internal/catalog/adapters/http/series_handler_test.go`: dos series con episodio 1 no cruzan `series_id`, `series_title` ni URLs; el payload mantiene ambos campos de imagen.
- Test de integración PostgreSQL, si el arnés existente lo permite: `GetSeriesDetail` nunca agrupa un episodio bajo una temporada de otra serie.

Android:

- `app/src/test/java/com/tecnocable/go/data/remote/RemoteSeriesRepositoryTest.kt`: conserva por separado `thumbnail_url` y `artwork_url`, y no sustituye el ID de serie recibido.
- `app/src/test/java/com/tecnocable/go/presentation/screens/player/PlayerViewModelTest.kt`: una respuesta tardía de otra serie no reemplaza el detalle del episodio actual.
- `app/src/androidTest/java/com/tecnocable/go/PlayerExitDetailsTest.kt`: el rail de Tom y Jerry solo muestra episodios de Tom y Jerry y marca como actual el UUID correcto, aunque otra serie también tenga episodio 1.
- Prueba visual/manual: cambiar de Miércoles a Tom y Jerry, abrir E1, regresar del video y recorrer temporada; no debe permanecer imagen, título ni descripción de Miércoles.

Admin:

- Probar cambio rápido de series y temporadas para confirmar que una respuesta vieja no rellena la lista actual.
- Probar el conflicto 409 de URL duplicada y verificar el mensaje contextual.
- Probar reemplazo de fuente, validación, recaptura y actualización de imagen sin recargar toda la aplicación.

## Verification commands

Ejecutar desde las carpetas indicadas después de implementar:

```bash
cd backend && go test ./...
cd ../admin && npm run build
cd .. && ./gradlew test
git diff --check
```

Validación manual contra Docker Compose:

1. Consultar Admin y confirmar que Tom y Jerry E1 tiene una huella distinta a Miércoles E1.
2. Solicitar `/v1/series/{tom_series_id}` y comprobar que todos los episodios devueltos tienen el mismo `series_id` de Tom y Jerry.
3. Solicitar `/v1/episodes/{tom_episode_id}` y comprobar título, serie, temporada, número e imágenes.
4. Abrir el playback del UUID de Tom y Jerry y verificar el contenido del video, no solo el código HTTP.
5. Verificar que el artwork nuevo usa URL/key de revisión nueva y que una segunda carga no recibe la imagen anterior por caché.
6. Repetir con Miércoles y comprobar que su fuente y portada permanecen intactas.

## Definition of done

- Tom y Jerry E1 ya no usa la fuente de Miércoles ni su portada.
- Todos los episodios de Tom y Jerry fueron auditados, incluidos los que actualmente usan `MRLNAS01E01.mp4` o `MRLNAS02E01.mp4`.
- Una URL de episodio duplicada se rechaza antes de guardar y el Admin explica dónde ya está usada.
- Cambiar la fuente invalida la captura generada anterior y produce un artwork versionado.
- El catálogo, la salida del reproductor y el rail de episodios conservan la identidad por UUID y serie.
- Las pruebas backend, Admin y Android pasan.
- El reproductor mantiene exactamente el diseño visual aprobado.
