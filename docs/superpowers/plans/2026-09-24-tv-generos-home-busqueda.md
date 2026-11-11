# Géneros, Inicio y búsqueda TV-first Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Descubrir películas y series por género y búsqueda TV-first usando PostgreSQL, importar/clasificar por edades con revisión segura y minimizar consultas al proveedor externo sin romper perfiles, control parental ni reproducción.

**Architecture:** Conservar la navegación Android TV y el módulo `catalog` de Go. La búsqueda del cliente lee exclusivamente títulos publicados en PostgreSQL; TMDB/OMDb se consultan solo al registrar o revisar metadata en el panel. Extender lecturas existentes con filtros/paginación y construir filas en Home a partir de datos autorizados por `profile_id`; cachear en PostgreSQL únicamente las consultas administrativas externas, con vencimiento y sujeto a licencia. No introducir buscador externo, microservicio ni tabla de géneros en la primera entrega.

**Tech Stack:** Kotlin, Compose for TV, Hilt, Retrofit, Go, PostgreSQL, React/TypeScript únicamente si se necesita normalizar la captura de géneros existente.

## Global Constraints

- Navbar intacto: `Inicio | Películas | Series | Canales | Mi lista`. Búsqueda global como acción con icono, no sexta pestaña.
- Todos los resultados deben estar autorizados para la cuenta, el perfil seleccionado y su madurez; un perfil infantil nunca debe recibir metadatos de contenido adulto.
- No alterar URLs ni permisos de playback. Entrar al reproductor conserva el flujo actual de `POST /v1/playbacks`.
- Búsqueda y filtros deben funcionar con D-pad, foco cyan visible, Back predecible y teclado de Android TV.
- Mantener el estado de Continuar viendo, favoritos y Mi lista aislado por perfil.
- La clasificación etaria (`age_rating`) y la bandera de contenido sexual 18+ (`is_adult`) son conceptos distintos; una película `18+` no recibe automáticamente PIN adulto, ni `ATP` se presume cuando TMDB carece de certificación.
- No convertir una búsqueda de TMDB en título publicado: sin fuente de reproducción validada y revisión editorial, permanece fuera del catálogo TV.
- El almacenamiento de metadata de TMDB queda condicionado a verificar contrato comercial, atribución, límites de caché y permisos de uso; ninguna optimización técnica sustituye esa autorización.
- Primero pruebas específicas de cada tarea; no modificar archivos de otras funcionalidades.

---

## 0. Estado real comprobado y decisiones

| Área | Evidencia actual | Consecuencia |
|---|---|---|
| Navbar y pestañas | `HomeViewModel.kt`: `TopNavTab` tiene `HOME`, `MOVIES`, `SERIES`, `LIVE`, `MYLIST`; `TvTopNavigation.kt` los dibuja. | No crear pantallas duplicadas para Películas y Series. Añadir barra secundaria contextual dentro de Home. |
| Inicio | `HomeViewModel.publishCatalog()` arma Continuar viendo, TV en vivo, Destacados, Películas destacadas y Series populares. `selectHero()` elige el primer destacado. | No hay selección aleatoria verificada. Se recomienda curaduría (`featured`, `priority`) y diversidad estable, no barajar al navegar. |
| Metadatos de género | `movies.genres` y `series.genres` son `TEXT[]` (`backend/migrations/000001_core.sql`); los listados Go/Android ya los incluyen. | Reutilizar esos arreglos. Una tabla nueva de géneros no es necesaria ahora. |
| Tres perfiles | `profile/domain/maturity.go`: ADULT=18, TEEN=16 y KIDS=7 por defecto; el sistema permite niveles 0/7/13/16/18 y actualmente solo impide 18 en KIDS. | Filtrado por madurez existe, pero la política KIDS podría configurarse a 13/16. Decidir y validar límite por tipo si se requiere semántica estricta. |
| Importación TMDB/OMDb | `admin/adapters/metadata/provider.go` mapea `AgeRating: "ATP"` para película y serie; OMDb también devuelve `ATP`. `provider_rating` es puntuación de votos, no edad. | **No se obtiene hoy una clasificación fiable +13/+18 automáticamente.** Debe corregirse antes de confiar en filtros infantiles. |
| Conversión de edades | `backend/migrations/000021_profile_maturity_parental_and_movie_views.sql` convierte `13+`, `PG-13`, `18+`, etc.; `+13`/`+18` no están en su lista y caen en 18. | Normalizar/validar ambos formatos antes de guardar y en la función SQL para datos existentes. |
| Persistencia | `movies`/`series` ya guardan metadata y `metadata_provider_id`, con índice único por proveedor (`000004_metadata_provider.sql`). `CreateMovie`/`CreateSeries` hacen otra consulta al proveedor al guardar. | Los títulos importados sí quedan en PostgreSQL; la búsqueda administrativa previa no tiene caché persistente comprobada y puede repetir consultas. |
| Administración | `admin/src/main.tsx` permite géneros separados por coma en película y serie; también existe prioridad/destacado. | El panel ya puede alimentar las filas; mejora de captura solo si las pruebas revelan etiquetas inconsistentes. |
| Catálogo autorizado | `catalog/application/access.go` valida propiedad de perfil y permiso adulto; SQL de películas/series une `profiles` y filtra madurez/publicación. | Todo filtro y búsqueda debe aplicar dentro de esas consultas, nunca filtrando una tabla global sin autorización. |
| Búsqueda | En `TecnocableGoTvApi.kt`, handlers de catálogo y `openapi.yaml` revisados no existe búsqueda pública de títulos ni parámetros `q`/`genre`. | AUSENTE; ampliar endpoints actuales. |
| Detalle desde resultados | `TecnocableNavHost.kt` resuelve `Detail` buscando el ID solo en `HomeUiState.Success.sections`; `RemoteMovieRepository.getMovie()` vuelve a listar. | Un resultado fuera de la fila visible podría abrir una ficha vacía; corregir la carga por ID antes de conectar la búsqueda. |
| Series | `SeriesScreen.kt` es la ficha de temporadas/episodios, no la pestaña de Series. | Los géneros y buscador de Series van en `HomeScreen`, no en `SeriesScreen`. |
| Cambio de perfil | `HomeViewModel.load()` cancela la carga, limpia estado anterior y vuelve a pedir catálogo; `TecnocableNavHost` descarta Home al volver a Perfiles. | Integrar estado de filtros/búsqueda en ese ciclo, sin compartirlo entre perfiles. |

**Decisión de producto:** Inicio debe ser predecible: Continuar viendo personal primero, Destacados administrados, novedades y filas por género que contengan títulos publicados del perfil. Si se desea variar el hero, hacerlo como rotación estable por día/perfil entre destacados autorizados; no escoger al azar en cada recomposición. Una fila sin títulos no aparece. Géneros vacíos, repetidos o con diferencias de mayúsculas/acentos se normalizan para la interfaz, conservando el valor original de los títulos.

**Aclaración de flujos:** `Buscar` en la TV = consulta a Go/PostgreSQL del catálogo propio; nunca consulta a TMDB. `Buscar metadata` en el panel = consulta administrativa a TMDB/OMDb para importar, con caché temporal persistente en PostgreSQL si el contrato lo permite. Las palabras buscadas por espectadores no se insertan como películas/series ni se almacenan como historial por defecto.

## 1. Comportamiento TV propuesto

```
Inicio    Películas    Series    Canales    Mi lista            [Buscar] [Perfil]

Películas:  [Todos] [Acción] [Aventura] [Comedia] [...] [Buscar en películas]
Series:     [Todas] [Drama] [Documental] [Suspenso] [...] [Buscar en series]

Inicio:     Continuar viendo → Destacados → Recién añadidos → Películas → Series
            → Acción → Comedia → Drama ... (solo géneros con títulos visibles)

Buscar:     [Escribe un título...]  [Todo] [Películas] [Series]
            Resultados autorizados y separados por tipo; sin URLs de reproducción.
```

- La barra de géneros se muestra debajo del navbar solo en Películas o Series, permanece a la vista al recorrer sus filas y usa chips horizontales con foco cyan. Seleccionar un género filtra la sección y actualiza título/recuento; `Todos` restaura el catálogo. El usuario puede moverse con D-pad sin que cambiar de foco active accidentalmente otro género: se aplica con OK.
- `Buscar en películas` y `Buscar en series` abren la misma pantalla de búsqueda con tipo preseleccionado. El icono del navbar abre la búsqueda global con `Todo`. El campo enfocado invoca el teclado del sistema, no uno virtual casero; mostrar consulta, carga, sin resultados y error con opción Reintentar. Back cierra primero teclado, luego vuelve al origen y restaura foco, filtro y posición.
- Búsqueda sin autoplay/tráiler al escribir o navegar resultados. Seleccionar una tarjeta abre ficha; reproducir requiere el flujo normal de playback. En Adulto sin permiso no se muestran VOD adultos, igual que ahora; en Niño/Adolescente jamás aparecen. No basar esa garantía en filtros locales.
- Inicio conserva filas de Canales y Continuar viendo. Las filas por género se construyen solo con películas/series recibidas del perfil, se limitan a una cantidad visible por fila y tienen IDs estables (`genre:<clave>`). Evitar una fila por cada etiqueta si genera ruido: mostrar como máximo 4–6 géneros con suficiente contenido, ordenados por cobertura/prioridad editorial y luego alfabéticamente.

### Clasificación visible para los tres perfiles

| Perfil | Nivel por defecto comprobado | Regla deseada de catálogo |
|---|---:|---|
| KIDS | 7 | Solo ATP/7+ o menor que el nivel configurado; nunca contenido marcado `is_adult`. Recomendar límite máximo 7 para que el tipo mantenga su significado. |
| TEEN | 16 | ATP/7+/13+/16+ según configuración; jamás `is_adult` ni títulos 18+. |
| ADULT | 18 | Títulos hasta 18+; `is_adult` requiere permiso adulto separado cuando aplique. |

La TV debe mostrar la edad guardada en la ficha/tarjetas como `ATP`, `7+`, `13+`, `16+` o `18+`, pero **no** derivar autorización local a partir de esa etiqueta. El servidor decide visibilidad en catálogo, búsqueda, detalle y playback. Las etiquetas de país extranjero (por ejemplo `PG-13` o `R`) no equivalen automáticamente a la clasificación peruana; si no hay mapeo aprobado, se marca para revisión editorial. El PIN de contenido adulto protege el contenido sexual explícito, no toda película cuya edad recomendada sea 18+.

### Importación y ahorro de consultas externas

```
Panel: buscar metadata → PostgreSQL cache vigente → (miss) TMDB/OMDb → cache temporal
Panel: elegir ficha → PostgreSQL cache vigente → (miss) proveedor + certificación → cache temporal
Panel: revisar edad/fuente → crear borrador movies/series → publicar tras validación
TV: buscar título/género → Go → PostgreSQL (movies/series publicados + perfil)
```

- TMDB ofrece certificaciones de películas en `movie/{id}/release_dates` y de series en `tv/{id}/content_ratings`. Los resultados generales de búsqueda no sustituyen esas fichas. El proveedor actual solo solicita `credits` al cargar detalle; se puede usar `append_to_response` donde esté soportado o una solicitud adicional **una vez por ficha**, no una por pulsación del control remoto. Si falta certificación de Perú, no inventar `ATP`: exigir revisión manual o una política de equivalencias explícita aprobada.
- La caché de metadata del panel es **temporal** y separada de `movies`/`series`: guardar query normalizada y resultados por proveedor/tipo/idioma con TTL sugerido 24 h; ficha completa y certificación por provider ID con TTL sugerido 7 días. Un `metadata_id` ya seleccionado debe reutilizar la ficha cacheada al crear borrador, evitando el GET repetido de `CreateMovie`/`CreateSeries`. Una falla del proveedor no se cachea como resultado válido; respuestas negativas, si se cachean, TTL corto (p. ej. 10 min).
- El borrador de catálogo creado por el administrador sí se guarda en `movies`/`series` con su provider ID y metadata; no aparece en TV hasta `published=true` y fuente válida. No se copian automáticamente todos los resultados de TMDB al catálogo. Para metadata obtenida de TMDB, definir revalidación/borrado dentro del plazo contractual y atribución exigida. Si la licencia comercial no está validada, usar solo metadata propia/autorizada y no desplegar nueva persistencia de TMDB.
- PostgreSQL debe ser la fuente de verdad de la búsqueda del espectador. Redis solo sería opcional como caché de respuestas no sensibles **después** de medir; nunca compartir entre perfiles una respuesta autorizada ni almacenar permisos adultos en caché de catálogo global.

## 2. Contratos y modelo mínimo

### API existente a ampliar, sin endpoint nuevo inicial

- `GET /v1/movies` y `GET /v1/series` mantienen `{ "items": [...] }` cuando no se envían filtros. Añadir opcionales `q`, `genre`, `limit`, `cursor`; respuesta agregada `next_cursor` y `available_genres` opcional (sin romper consumidores antiguos).
- `q`: texto recortado, longitud 2–80, búsqueda de título y título original cuando exista; ordenar coincidencia exacta/prefijo primero, luego `featured`, `priority`, título e ID. Los parámetros SQL siempre enlazados. `genre`: coincidencia exacta normalizada/case-insensitive sobre `TEXT[]`, nunca interpolación de SQL.
- `limit`: tope de 24 por tipo en búsqueda; cursor estable para cargar más. La lista inicial de Home puede conservar su comportamiento de lectura completa durante la transición, pero no debe usar la página limitada como si fuera todo el catálogo. Si se introduce paginación en el listado por defecto, Home debe paginar o consumir una proyección de filas explícita antes de activarla en producción.
- `available_genres` debe representar todos los géneros publicados/autorizados para el perfil y tipo, no solo los de la primera página ni solo los resultados de `q`. Alternativa si agregarlo a cada respuesta resulta costoso: endpoints de facetas dedicados en una fase posterior, justificados por métricas.
- Búsqueda general: consultar ambos endpoints en paralelo, mantener cursores independientes y mezclar el primer bloque con encabezados Películas/Series. No crear `GET /v1/search` mientras esos dos endpoints cubran el caso; medir latencia y uso antes de reconsiderarlo.
- Mantener `Authorization`, `X-Profile-ID` y, cuando corresponda, `X-Parental-Grant`. Todo `q` y `genre` debe pasar por `catalogQuery()` y `AccessPolicy.Query()`; no enviar ID de cuenta desde el cliente.
- Errores esperados: 400 para parámetros inválidos, 401/403 del middleware existente, 404 o respuesta sin ítems según contrato actual de acceso; no revelar existencia de un título oculto.

### PostgreSQL y datos

- Reutilizar `movies.genres`, `series.genres`, `featured`, `priority`, `published`, ventanas de publicación y restricciones de madurez. No migrar a un modelo relacional de géneros solo por este UX.
- Primero medir `EXPLAIN (ANALYZE, BUFFERS)` con catálogo representativo. Si hace falta, migración nueva y acotada para índices de texto/arrays; no activar `pg_trgm`/`unaccent` ni indexar campos adicionales sin evidencia de latencia. Se puede empezar con `ILIKE` parametrizado y límites estrictos.
- Estandarizar etiquetas al ingresar/editar: recortar espacios, eliminar vacíos y duplicados sin alterar el orden editorial. Para datos existentes, comprobar colisiones (`Accion`/`Acción`, `Drama`/`drama`) antes de una migración de limpieza; no reescribir automáticamente sin revisión.
- **Migración de edad necesaria:** `backend/migrations/000033_rating_provenance.sql` agregaría a `movies` y `series` `age_rating_source`, `age_rating_country` y `age_rating_verified_at`, y actualizaría la función SQL. Conservar `age_rating` existente; las filas antiguas con `ATP` importado no deben marcarse verificadas por defecto. Antes de publicar o mantener visible contenido de clasificación dudosa, auditar y corregir los títulos afectados con el administrador.
- **Migración de caché administrativa, condicionada a licencia:** `backend/migrations/000034_metadata_cache.sql` crearía una tabla acotada `metadata_cache` con proveedor, tipo (`MOVIE`/`SERIES`), clase (`SEARCH`/`DETAIL`), clave normalizada, idioma, respuesta JSONB, `fetched_at` y `expires_at`; índice único sobre clave lógica e índice de expiración. No guardar secretos, DNI, `profile_id` ni preferencias de espectadores en ella. Limpieza periódica de expirados mediante mecanismo de mantenimiento ya disponible; si no existe, documentar una tarea operativa explícita, no dejar filas eternamente.
- **Normalización SQL:** ampliar `content_maturity_level` para `+7/+13/+16/+18` y `7+/13+/16+/18+`, manteniendo `UNKNOWN → 18` como fallo seguro. Revisar el impacto de películas antiguas `ATP` antes de liberar búsqueda infantil. Si el producto aprueba KIDS máximo 7, añadir validación Go y restricción/migración de perfiles existentes por separado.

## 3. Plan por tareas verificables

### Tarea 0A: Clasificación etaria real y revisión editorial antes de publicar

**Dependencia:** definir/validar con el negocio la tabla de equivalencias por país y si KIDS se limita a 7. **Archivos a modificar:** `backend/internal/admin/adapters/metadata/provider.go`, `backend/internal/admin/adapters/metadata/omdb_provider.go` si ese fallback está activo, `backend/internal/admin/application/service.go`, `backend/internal/admin/adapters/postgres/repository.go`, `admin/src/main.tsx`, `backend/api/openapi.yaml`. **Migración nueva:** `backend/migrations/000033_rating_provenance.sql`; `backend/migrations/000021_profile_maturity_parental_and_movie_views.sql` es referencia histórica y no se edita. **Pruebas:** `backend/internal/admin/adapters/metadata/tmdb_provider_test.go`, `backend/internal/admin/application/adult_content_test.go`, `backend/internal/catalog/adapters/postgres/repository_sql_test.go`, `admin/src/main.test.tsx`.

- [ ] Añadir pruebas de proveedor con certificación PE para película/serie, certificación ausente, etiqueta extranjera sin equivalencia aprobada y discrepancias. Esperado: `AgeRating` verificado solo cuando hay regla confiable; ausencia queda `SIN_CLASIFICAR`/pendiente y nunca se convierte silenciosamente en `ATP`.
- [ ] Probar importación/edición: edad seleccionada visible y editable en el panel; creación de borrador permitida; publicar con edad sin verificar/seleccionar produce error específico; revisar manualmente marca procedencia y fecha. Edad 18+ ordinaria mantiene `is_adult=false` salvo marcado explícito de contenido sexual.
- [ ] Cambiar el adaptador TMDB para recuperar `release_dates` de película y `content_ratings` de serie en la consulta de detalle. Normalizar solo certificaciones conocidas; proveedor no disponible o región ausente exige revisión. En `CreateSeries`, copiar edad verificada del detalle solo si el comando no la sobrescribe; hoy inicializa `ATP` antes de consultar metadata. En el panel, distinguir claramente “Clasificación por edades” de “Valoración de usuarios” y de “Contenido sexual 18+”.
- [ ] Migrar la función SQL con alias `+13`/`13+`, etc.; probar KIDS 7, TEEN 13/16 y ADULT 18 sobre listado, búsqueda, ficha y playback. Auditar títulos existentes `ATP` de origen TMDB/OMDb: no asumir que son aptos para todo público. Si se aprueba el límite KIDS 7, actualizar `backend/internal/profile/application/service.go`, `backend/internal/profile/domain/settings.go` y sus pruebas, migrando perfiles KIDS 13/16 sin dejarlos temporalmente más permisivos.
- [ ] Ejecutar desde `backend`: `go test ./internal/admin/adapters/metadata ./internal/admin/application ./internal/catalog/... ./internal/profile/...`; desde `admin`, las pruebas del formulario afectado. Criterio: ninguna clasificación desconocida habilita contenido de forma accidental y el panel exige decisión humana cuando el proveedor no es concluyente.

### Tarea 0B: Persistencia de metadata administrativa y reutilización al importar

**Dependencia obligatoria:** comprobar autorización comercial y política vigente de atribución, caché y retención del proveedor externo. **Archivos a modificar:** `backend/internal/admin/application/service.go`, `backend/internal/admin/adapters/metadata/provider.go` solo si se necesita envolver el proveedor, `backend/internal/admin/adapters/http/handler.go`, `backend/cmd/api/main.go`. **Archivos a crear si se habilita:** `backend/internal/admin/adapters/postgres/metadata_cache.go`, `backend/migrations/000034_metadata_cache.sql`; pruebas `backend/internal/admin/adapters/postgres/metadata_cache_test.go` y `backend/internal/admin/application/metadata_cache_test.go`. Reutilizar `MetadataProvider` y `SeriesMetadataProvider` existentes: no crear subsistema de catálogo nuevo. Confirmar numeración al implementar porque el árbol está en desarrollo.

- [ ] Probar `SEARCH` por `(provider, type, idioma, query_normalizada)` y `DETAIL` por `(provider, type, idioma, provider_id)`: primera lectura consulta proveedor y persiste; segunda usa PostgreSQL; vencida vuelve a consultar; fallo upstream no se presenta como ficha actual; dos administradores que buscan la misma clave no generan duplicados.
- [ ] Implementar tabla única con `payload` JSONB, timestamps e índice único; adapter de caché por detrás de `MetadataProvider`. TTL sugeridos: 24 h búsqueda, 7 días detalle, sujetos al contrato real. Crear una rutina/tarea operativa de borrado de expirados; no guardar búsqueda de espectadores ni datos personales. No guardar URLs de playback en caché de TMDB.
- [ ] Corregir `CreateMovie` y `CreateSeries` para que el `metadata_id` seleccionado reutilice el detalle cacheado vigente y no llame otra vez al proveedor; si el caché expiró, refrescar una sola vez o comunicar error específico al panel. La inserción en `movies`/`series` sigue siendo borrador hasta publicación.
- [ ] Pruebas de límites de tamaño y caracteres de consulta, saturación/timeout upstream, concurrencia, TTL, permisos admin y deduplicación por `(metadata_provider, metadata_provider_id)` existente. Ejecutar `go test ./internal/admin/...`; medir antes/después número de llamadas al proveedor para buscar→elegir→guardar una película y una serie.
- [ ] No desplegar el almacenamiento nuevo si la licencia no permite este uso. El camino alternativo es ingreso manual de metadata propia/autorizada y mantener la búsqueda TV completamente sobre PostgreSQL.

### Tarea 1: Contrato de búsqueda/filtrado seguro en Go

**Archivos a modificar:** `backend/internal/catalog/application/movies.go`, `backend/internal/catalog/application/series.go`, `backend/internal/catalog/adapters/http/movie_handler.go`, `backend/internal/catalog/adapters/http/series_handler.go`, `backend/internal/catalog/adapters/postgres/movie_repository.go`, `backend/internal/catalog/adapters/postgres/series_repository.go`, `backend/api/openapi.yaml`. **Pruebas:** `backend/internal/catalog/adapters/http/movie_handler_test.go`, `backend/internal/catalog/adapters/http/series_handler_test.go`, `backend/internal/catalog/adapters/postgres/repository_sql_test.go`.

**Interfaz esperada:** consultas de listado con `application.Query` existente más filtros opcionales `q`, `genre`, `limit`, `cursor`; `ListMovies` y `ListSeries` siguen devolviendo solo títulos elegibles para el perfil. El contrato no modifica `GET /v1/movies/{movie_id}` ni la ficha de serie.

- [ ] Escribir pruebas de handler: `q` vacío conserva compatibilidad; `q=spider` devuelve coincidencias, `genre=Acción` restringe, límite/cursor paginan sin repetir IDs, parámetros inválidos producen 400. Probar que `available_genres` solo usa títulos autorizados.
- [ ] Escribir pruebas de consulta/SQL: perfil A y B con madureces distintas; unpublished/archived/sin source válido/18+ sin grant no aparecen ni en resultados ni en facetas; todas las condiciones quedan dentro de la consulta autorizada. No aceptar concatenación de `q`/`genre` en SQL.
- [ ] Implementar parsing, filtros, orden estable y facetas en repositorios/handlers, manteniendo la respuesta existente cuando no hay filtros. Si la consulta inicial completa y la paginada requieren dos métodos, elegir nombres explícitos y pruebas de ambos; evitar cambiar Home silenciosamente.
- [ ] Ejecutar `go test ./internal/catalog/... ./api/...` desde `backend`, corregir solo fallos relacionados, y verificar OpenAPI. Criterio: pruebas pasan y un perfil KIDS no obtiene nombres/posters/géneros adultos buscando directamente.

### Tarea 2: Cliente remoto y estado de búsqueda desacoplado por perfil

**Archivos a modificar:** `app/src/main/java/com/tecnocable/go/data/remote/tv/TecnocableGoTvApi.kt`, `TvRemoteDataSource.kt`, `TvDtos.kt`, `RemoteMovieRepository.kt`, `RemoteSeriesRepository.kt`, `app/src/main/java/com/tecnocable/go/domain/repository/MovieRepository.kt`, `SeriesRepository.kt`. **Archivos a crear:** `app/src/main/java/com/tecnocable/go/presentation/screens/search/SearchViewModel.kt`, `app/src/test/java/com/tecnocable/go/presentation/screens/search/SearchViewModelTest.kt`.

**Interfaz esperada:** un método de búsqueda por tipo que recibe `profileId`, consulta normalizada, género opcional y cursor; retorna resultados y `nextCursor`. `SearchViewModel` expone consulta, tipo, páginas, loading/error/empty y resultados, sin cachear datos entre perfiles.

- [ ] Escribir pruebas de estado: consulta de menos de 2 caracteres no llama a red; consultas rápidas cancelan la anterior; cambiar tipo o perfil vacía resultados/cursor y no publica respuesta tardía; 401 no muestra datos cacheados; página 2 no duplica IDs. Para una búsqueda de `Todo`, probar dos llamadas autorizadas concurrentes y estados independientes.
- [ ] Implementar en Retrofit y repositorios usando los headers existentes. El campo de texto actualiza el estado local inmediatamente; la solicitud se lanza con debounce de 250–350 ms y `collectLatest`/cancelación. La app nunca envía playback URLs al buscador.
- [ ] Ejecutar `./gradlew :app:testDebugUnitTest --tests '*SearchViewModelTest'` y pruebas de repositorios remotos afectados. Criterio: ningún resultado del perfil anterior queda al cambiar A→B.

### Tarea 3: Géneros y filas dinámicas en las pestañas existentes

**Archivos a modificar:** `app/src/main/java/com/tecnocable/go/presentation/screens/home/HomeViewModel.kt`, `HomeScreen.kt`, `components/TvTopNavigation.kt` solo para la acción Buscar, recursos de texto en `app/src/main/res/values/strings.xml`. **Archivo a crear si la lógica crece:** `app/src/main/java/com/tecnocable/go/presentation/screens/home/GenreCatalogPolicy.kt`. **Pruebas:** `app/src/test/java/com/tecnocable/go/presentation/screens/home/HomeViewModelTest.kt`, `app/src/androidTest/java/com/tecnocable/go/HomeScreenTest.kt`.

- [ ] Probar extracción de géneros autorizados y orden estable; `Todos` restaura películas/series; elegir género no mezcla tipos ni resucita elementos de otro perfil; Inicio no añade filas vacías ni mueve Continuar viendo. Probar que al refrescar catálogo se mantiene el filtro solo si aún existe.
- [ ] Implementar barra secundaria con chips TV focusables y botón Buscar; filtrar en el ViewModel usando listas de la sesión actual. Foco de un chip no aplica filtro hasta OK; la fila filtrada conserva la interacción de tarjetas, favoritos y detalles. Limitar las filas de Inicio para no cargar decenas de posters simultáneamente.
- [ ] Probar con D-pad: navbar→géneros→tarjetas→navbar, Back, cambio Películas↔Series, catálogo vacío y TV compacto; foco cyan visible y sin salto a reproductor al filtrar. Ejecutar la prueba unitaria de Home y `HomeScreenTest` instrumentada en emulador/dispositivo TV.

### Tarea 4: Pantalla de búsqueda global y fichas abiertas desde resultados

**Archivos a crear:** `app/src/main/java/com/tecnocable/go/presentation/screens/search/SearchScreen.kt`; si se requiere resolver ficha por ID, `app/src/main/java/com/tecnocable/go/presentation/screens/home/ContentDetailViewModel.kt`. **Archivos a modificar:** `app/src/main/java/com/tecnocable/go/presentation/navigation/AppRoute.kt`, `TecnocableNavHost.kt`, `app/src/main/java/com/tecnocable/go/presentation/screens/home/ContentDetailScreen.kt`, `TvTopNavigation.kt`, `TecnocableGoTvApi.kt`, `TvRemoteDataSource.kt`, `RemoteMovieRepository.kt`, recursos `strings.xml`. **Pruebas:** nuevo `app/src/androidTest/java/com/tecnocable/go/SearchScreenTest.kt`, pruebas unitarias de la resolución de detalle.

- [ ] Probar entrada desde icono general (Todo) y desde pestañas (tipo prefijado), foco inicial en búsqueda, IME del sistema, selector Todo/Películas/Series, sin resultados/error/reintento, y Back que restaura foco de origen. No esconder el control de búsqueda en anchos compactos.
- [ ] Implementar ruta `Search` con argumento opcional de tipo, UI de resultados con tarjetas reutilizando estilo del catálogo y foco cyan. Una selección abre ficha sin iniciar reproducción automática.
- [ ] Corregir `Detail` para que resuelva un ID de película autorizado aunque no esté en `HomeUiState.sections`: usar `GET /v1/movies/{movie_id}` ya existente, propagar `profileId` y 404, no reutilizar contenido de otro perfil. Para Series, seguir `SeriesRoute`, que ya carga por ID. El detalle mantiene Mi lista/favoritos del perfil actual.
- [ ] Ejecutar pruebas unitarias específicas, `SearchScreenTest` y flujo búsqueda→ficha→playback normal→Back. Criterio: una película encontrada que no aparece en las primeras filas de Home abre ficha completa; ni el buscador ni el detalle saltan autorización del backend.

### Tarea 5: Curaduría de Inicio y calidad del catálogo administrado

**Archivos a modificar:** `app/src/main/java/com/tecnocable/go/presentation/screens/home/HomeViewModel.kt`, `app/src/test/java/com/tecnocable/go/presentation/screens/home/HomeViewModelTest.kt`. **Solo si hay inconsistencias verificadas en datos reales:** `admin/src/main.tsx` y `admin/src/main.test.tsx` para normalizar la entrada de géneros, sin rediseñar el panel.

- [ ] Probar con catálogo de 0, 1 y muchos títulos; orden: Continuar viendo del perfil, destacados, novedades ordenadas por publicación/fecha disponible, filas por género, y sin duplicados excesivos en la misma fila. Si no hay fecha de publicación utilizable en el DTO, llamar la fila `Para ver` y usar el orden actual; no etiquetarla falsamente `Recién añadidos`.
- [ ] Construir secciones con IDs estables, límite por fila y prioridad editorial. Hero solo de títulos elegibles; si se adopta rotación diaria, probar que permanece igual durante la sesión y cambia de forma determinista con la fecha/perfil, nunca por recomposición.
- [ ] Verificar que `featured` y `priority` del panel se reflejan después de la invalidación de catálogo existente. Si hay géneros duplicados por variaciones de captura, añadir normalización de formulario y prueba; no crear administración nueva de géneros.
- [ ] Ejecutar `./gradlew :app:testDebugUnitTest --tests '*HomeViewModelTest'` y, si se toca React, `npm test -- --run` desde `admin` con filtro de pruebas correspondiente.

### Tarea 6: Regresión y despliegue controlado

**Archivos de prueba relevantes:** `app/src/androidTest/java/com/tecnocable/go/HomeScreenTest.kt`, `SearchScreenTest.kt`, `app/src/test/java/com/tecnocable/go/presentation/screens/home/HomeViewModelTest.kt`, `backend/internal/catalog/adapters/http/*_test.go`, `backend/internal/catalog/adapters/postgres/repository_sql_test.go`, pruebas de metadata admin de 0A/0B. **Migraciones:** clasificación y función de madurez en 0A; caché PostgreSQL en 0B si la licencia lo permite; índice de búsqueda solo si se demuestra con `EXPLAIN`. Revisar la numeración al implementar: este estado contiene migraciones hasta `000032`.

- [ ] E2E con cuenta y perfiles ADULT/KIDS: buscar título normal en ambos; buscar título +18 sin grant en ambos; confirmar que KIDS no recibe resultado ni género derivado; activar grant Adulto, buscar, revocar/cambiar perfil y confirmar que desaparece tras refrescar. No mostrar HLS desde búsqueda.
- [ ] E2E con películas y series publicadas y no publicadas; categorías normales de Canales no cambian; Continuar viendo, Mi lista, heartbeat y Media3 permanecen iguales; detalle y Back conservan foco.
- [ ] E2E de edades: película TMDB certificada +13 visible para TEEN 13/16 y ADULT, invisible para KIDS 7; título +18 ordinario visible solo para ADULT 18 sin exigir PIN sexual; título `is_adult=true` requiere permiso separado; certificación desconocida no se publica por defecto.
- [ ] E2E de ahorro externo: búsqueda en TV produce **cero** llamadas a TMDB/OMDb; primera búsqueda administrativa usa proveedor, repetición vigente usa PostgreSQL, y guardar el título seleccionado no repite el detalle. Verificar que no se publica automáticamente un resultado de TMDB.
- [ ] Medir tiempo de primera búsqueda y carga de Home con catálogo pequeño/mediano/grande; si supera objetivo acordado, perfilar SQL y carga de imágenes antes de ampliar índices o cachés. Objetivo inicial sugerido: respuesta de búsqueda p95 < 500 ms en entorno de prueba representativo, sin congelar UI al escribir.
- [ ] Registrar resultado de pruebas y diferencia de contrato en OpenAPI; no desplegar hasta que el backend y el cliente compatibles estén listos.

## Criterios de aceptación finales

- [ ] El navbar conserva exactamente sus cinco secciones; Buscar es una acción accesible desde cualquier pestaña.
- [ ] Películas y Series muestran géneros reales del catálogo autorizado y buscan dentro de su tipo.
- [ ] Búsqueda global encuentra películas y series por título; orden, paginación, estados vacíos y reintento son coherentes.
- [ ] Seleccionar un resultado abre una ficha completa aunque el título no estuviera en una fila de Inicio.
- [ ] Inicio presenta filas útiles y estables, sin contenido aleatorio que salte al navegar, y respeta `featured`/`priority` existentes.
- [ ] Perfil B no ve resultados/caché/favoritos/progreso de A; un KIDS/TEEN no descubre VOD adulto por filtros, géneros, búsqueda directa ni detalle.
- [ ] D-pad, foco cyan, Back, teclado TV, Canales, HLS/Media3, playback y Continue Watching no sufren regresiones.
- [ ] La edad mostrada proviene de certificación válida o revisión manual; ninguna importación TMDB/OMDb desconocida se anuncia como `ATP`; se aceptan `+13` y `13+` con el mismo significado interno.
- [ ] La TV solo busca títulos de `movies`/`series` publicados en PostgreSQL. El panel reutiliza metadata temporal desde PostgreSQL cuando la licencia lo autoriza; búsquedas del cliente nunca consumen cuota TMDB.
- [ ] Los tres tipos de perfil respetan su nivel permitido en listados, géneros, búsqueda, detalle y reproducción; el PIN adulto sigue separado de la clasificación 18+ ordinaria.

## Orden recomendado

Primero 0A (evitar clasificaciones inseguras), después 1 (búsqueda del catálogo PostgreSQL). La tarea 0B de caché externa puede ejecutarse en paralelo **solo después** de confirmar contrato/licencia; no bloquea la búsqueda TV. Luego 2, 3 y 4; curaduría de Inicio (5) después de búsqueda funcional; cerrar con E2E (6). Cada tarea se prueba y revisa antes de pasar a la siguiente. Este documento no autoriza cambios de código por sí mismo.

## Fuentes externas que condicionan este plan

- TMDB publica certificaciones de películas en [Release Dates](https://developer.themoviedb.org/reference/movie-release-dates) y de series en [TV Series Content Ratings](https://developer.themoviedb.org/reference/tv-series-content-ratings). Los detalles admiten [Append To Response](https://developer.themoviedb.org/reference/movie-details), sujeto a probar su respuesta real con las credenciales disponibles.
- Las [condiciones de la API de TMDB](https://www.themoviedb.org/api-terms-of-use?language=en-CA) describen restricciones de uso comercial, atribución y retención de caché; validar contrato vigente con el proveedor antes de desplegar la persistencia propuesta. No asumir que una caché de duración inferior a seis meses autoriza por sí sola el uso comercial.
