# Tráileres, formatos y clasificación — plan de implementación

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Admitir tráileres YouTube y fuentes de películas/episodios en MP4, HLS, MKV, WebM, AVI y DASH, resolviendo su compatibilidad; separar edad de catálogo adulto explícito y mejorar la obtención verificable de clasificaciones.

**Architecture:** Tres entregas independientes: autorización/clasificación, tráileres y preparación de fuentes. El servidor conserva la autoridad sobre acceso, publicación y versiones de fuentes; Android recibe campos explícitos. YouTube utiliza su reproductor oficial; la película y los episodios usan Media3 y una fuente compatible validada.

**Tech Stack:** React/TypeScript, Go, PostgreSQL, Android TV/Kotlin/Media3, YouTube IFrame, FFprobe/FFmpeg y almacenamiento de medios existente.

## Alcance y restricciones

Plan solicitado el 27/09/2026. Se inspeccionó código y documentación; no se modificó la aplicación ni se desplegaron cambios en esta etapa. La entrada de películas/episodios se plantea mediante enlaces HTTPS, que es el flujo actual. La transferencia de archivos desde el PC requeriría además carga reanudable directa al almacenamiento y límites de tamaño; no se presupone que ya existe.

- Admitir un formato como entrada no significa enviarlo sin comprobación a cualquier televisor.
- Mantener separados `age_rating`, `is_adult` y los avisos de contenido. Una escena sexual o desnudez no convierte automáticamente una obra cinematográfica en catálogo adulto explícito.
- El tipo de perfil ADULT tiene un límite de madurez configurable: el nombre o tipo del perfil no sustituye ese límite. Un ADULT configurado hasta 16 no obtiene acceso a 18.
- Conservar PIN de entrada al perfil, PIN de catálogo adulto y preferencias de cuenta como controles diferentes.
- No cambiar clasificaciones existentes, marcar contenido explícito o republicar títulos en bloque por inferencia.
- Conservar cambios preexistentes del repositorio. Cada entrega tiene pruebas y revisión propias; no hacer commits generales del árbol sucio.
- Ningún proveedor garantiza disponibilidad permanente. La publicación y reproducción deben fallar de forma explicable y recuperable. El objetivo es impedir fallos conocidos y medir los restantes, no prometer cero errores externos.

## 1. Hallazgos comprobados

### Bloqueo incorrecto de +18

1. `backend/internal/playback/application/service.go`, alrededor de línea 118: el bloque que consulta habilitación de contenido adulto, PIN y permiso se ejecuta cuando `content.MaturityLevel == Maturity18`, aunque `content.Adult` sea falso.
2. `app/src/main/java/com/tecnocable/go/data/remote/tv/RemoteMovieRepository.kt` y `RemoteTopMoviesRepository.kt` calculan `isAdult = ageRating.contains("18")`.
3. `RemoteSeriesRepository.kt` fija `isAdult = false`. Películas y series presentan criterios diferentes.
4. Los modelos públicos `backend/internal/catalog/domain/movie.go` y `series.go` no incluyen la marca Adult, aunque la base y las consultas ya manejan `is_adult`. Hace falta llevar ese dato completo por repositorio, modelo, respuesta HTTP, DTO y mapper.
5. Las pruebas actuales `TestCreateRequiresPINSetupForMaturity18Content` y `TestCreateRejectsDisabledAdultContentDespiteValidGrant` pasan incluso con contenido cuyo campo Adult es falso: reproducen la regla equivocada actual. Se ejecutaron durante el diagnóstico, sin cambiar código.

Esto demuestra mecanismos que explican el síntoma. La revisión posterior debe comprobar además los valores reales de un título afectado y del perfil; no se ha atribuido cada película concreta a una causa sin revisar su registro.

### TMDB y otras fuentes

- `backend/internal/admin/adapters/metadata/provider.go` ya consulta `release_dates` para películas y `content_ratings` para series. Las funciones `peruMovieAgeRating` y `peruSeriesAgeRating` descartan países distintos de PE y reconocen una lista limitada de etiquetas.
- Las búsquedas de títulos producen inicialmente UNRATED; la clasificación se obtiene al consultar el detalle. La interfaz debe distinguir «consultando detalle» de «no hay dato».
- `omdb_provider.go` no lee `Rated` y devuelve UNRATED; activar OMDb, por sí solo, no resuelve hoy este problema.
- `ratingProvenance` en `application/service.go` asigna EDITORIAL/PE a valores ingresados; al incorporar países adicionales hay que preservar la procedencia auténtica.
- La migración 33 dejó determinados títulos antiguos sin publicar hasta revisión por posible clasificación ATP no verificada. Este plan no elimina esa protección ni ejecuta nuevamente una despublicación masiva.

### Reproducción

- La aplicación incluye Media3 y el módulo HLS; no incluye el módulo DASH.
- `validatePlayback` acepta HLS/MP4 y exige extensiones en la ruta. La validación de MP4 comprueba Range; la de HLS comprueba la cabecera del manifiesto. Eso no certifica códecs, duración, pistas ni segmentos completos.
- La restricción inicial de la base admite HLS/MP4/AVI, pero eso no significa que AVI tenga un flujo funcional: validación/API/cliente aún deben concordar.
- `PosterPreviewPlayer.kt` recibe URLs mediante `MediaItem.fromUri`. Una página de YouTube no es un medio directo para ese reproductor.
- La cola existente prepara imágenes y miniaturas; no se debe presentar como una conversión de películas ya implementada.

## 2. Política de edad y catálogo explícito

### Decisión de acceso

| Contenido | Perfil | Resultado propuesto |
|---|---|---|
| Película/serie 18+, `is_adult=false` | ADULT, límite 18 | Reproducción sin PIN adicional de catálogo explícito |
| Película/serie 18+, `is_adult=false` | ADULT, límite 16 | Denegado por límite de edad, con explicación |
| Película/serie 18+ | KIDS/TEEN | Denegado; un PIN explícito no eleva el límite del perfil |
| Catálogo explícito, `is_adult=true` | ADULT, límite 18, habilitado y permiso PIN válido | Permitido |
| Catálogo explícito | Sin habilitación/PIN/permiso vigente | Oculto o protegido según superficie; no reproducir |
| Clasificación desconocida | Cualquier perfil | Nueva publicación pendiente de revisión; nunca convertir desconocido en ATP |

La regla autoritativa debe comprobar primero una clasificación conocida y el perfil/edad, después el permiso explícito únicamente cuando `content.Adult` sea verdadero. Exponer internamente `rating_known` desde la fuente de catálogo: UNRATED/desconocido no debe confundirse con una obra verificada 18+ solo porque la función SQL los convierte hoy al mismo nivel. Un título legado publicado con clasificación desconocida requiere revisión antes de reproducir; registrar el motivo, sin inventar su edad ni modificar masivamente filas. Mantener defensa ante datos inconsistentes: Adult=true requiere perfil ADULT/18 incluso si la edad almacenada fuese menor. No basta con sustituir una comparación dejando otro camino abierto.

**Presentación:** «Edad mínima: 18+», «Contenido sexual / violencia / lenguaje» como avisos, y un control independiente «Pertenece al catálogo adulto explícito — requiere PIN». Explicar el efecto antes de marcarlo. No modificar `is_adult` por recibir 18+, R, TV-MA, NC-17, una palabra en el argumento o un aviso de desnudez.

**Contrato:** añadir `adult:boolean` a películas, series y episodios cuando corresponda; episodios heredan la protección explícita efectiva de la serie. Conservar `age_rating` y `content_advisories`. Android utiliza el booleano recibido; no deduce permisos leyendo textos. Si una API antigua no incluye el campo, mantener una política conservadora para la presentación sin inferir «18 = explícito»; el servidor sigue autorizando la reproducción.

**Auditoría de datos:** listado de títulos con edad/flag/procedencia, revisión manual de errores históricos, previa y registro de cada cambio. No limpiar automáticamente todas las marcas actuales. Revisar catálogo, detalle, búsqueda, destacados, Mi lista, siguiente episodio, previsualizaciones, inicio y renovación de reproducción.

## 3. Obtener clasificaciones cuando falta Perú en TMDB

### Orden propuesto

1. **TMDB PE**, cuando exista un valor reconocido para la obra y edición correctas.
2. **Otras certificaciones de TMDB**: orden inicial configurable PE, MX, AR, ES, US, GB. Recoger todas las candidatas y conservar país, sistema, etiqueta original, medio/edición y fecha. El idioma es independiente del país de certificación.
3. **OMDb por IMDb ID**, si hay acceso autorizado para el uso comercial y devuelve un dato útil. Ampliar lectura de `Rated`, películas/series y manejo de N/A. No asociar obras solo por similitud del título.
4. **Distribuidor o catálogo de clasificación verificado**, con referencia de la edición. MPA/FilmRatings y BBFC son fuentes para contraste editorial; no se presupone una API pública gratuita ni se plantea scraping como integración de producción.
5. **Revisión editorial** con motivo, fuente, responsable y fecha cuando no haya evidencia suficiente o haya contradicciones.

TMDB dispone de endpoints distintos para [películas](https://developer.themoviedb.org/reference/movie-release-dates) y [series](https://developer.themoviedb.org/reference/tv-series-content-ratings), además del [catálogo de certificaciones](https://developer.themoviedb.org/reference/certification-movie-list). [OMDb](https://www.omdbapi.com/) permite consultas por IMDb ID y distingue movie/series/episode; su página declara licencia no comercial, por lo que debe resolverse el permiso de uso antes de adoptarlo comercialmente. [MPA](https://www.filmratings.com/) ofrece búsqueda de clasificaciones; [BBFC](https://www.bbfc.co.uk/using-a-bbfc-age-rating/vod-and-streaming-services) describe sus servicios de clasificación para plataformas.

### Normalización sin inventar certificaciones

- Conservar el valor extranjero original y mostrar «Clasificación orientativa de Tecnocable», nunca «clasificación oficial de Perú» si la fuente es extranjera.
- Tabla versionada por país+sistema+etiqueta+tipo de obra. Para edades numéricas verificadas, propuesta interna conservadora: 12→13, 15→16 y 18→18 dentro de los niveles actuales 0/7/13/16/18.
- Etiquetas como PG, R o TV-MA necesitan una regla editorial documentada; no extraer números ni asumir equivalencias legales. Ejemplo propuesto: R/TV-MA pueden sugerir nivel interno 18 para revisión, manteniendo `is_adult=false` salvo clasificación explícita independiente.
- Primera entrega: candidatas extranjeras requieren confirmación editorial, individual o por lote revisable; PE reconocido puede seguir automático. Así se mejora la cobertura sin esconder decisiones.
- Estado `UNVERIFIED`, `PROVIDER_VERIFIED` o `EDITORIAL_VERIFIED`; conservar fuente, país, etiqueta original, versión de mapeo, consulta y aprobación. Reutilizar campos actuales y añadir los ausentes en una nueva migración, sin reescribir migraciones aplicadas.
- Al reconsultar, no sobrescribir una decisión editorial. Un conflicto abre revisión. Un 429/timeout no borra datos buenos; usar caché, reintentos limitados y mostrar motivo.
- Mostrar en la web «TMDB no tiene clasificación para Perú; hay estas alternativas», «Proveedor temporalmente no disponible» o «Pendiente de decisión». La puntuación 8/10 de una película nunca participa en el control de edad.

## 4. Tráileres de YouTube

### Flujo administrativo y contrato

Campo «Enlace del tráiler» para película y serie, con proveedor detectado y comprobación previa. Aceptar watch?v=ID, youtu.be/ID, embed/ID y shorts/ID válidos; rechazar listas sin un video, dominios imitadores e IDs inválidos. Eliminar parámetros de seguimiento, conservar inicio válido si se ofrece esa opción. Mantener MP4/HLS y las fuentes directas validadas.

Respuesta nueva compatible: `trailer:{provider:YOUTUBE|DIRECT,video_id?,url?,status,checked_at?}`. Conservar temporalmente `trailer_url` para clientes actuales. YouTube devuelve ID/URL canónica, nunca una URL extraída de sus streams. No llenar `trailer_url` con YouTube para clientes antiguos que lo enviarían a ExoPlayer; durante la transición ese campo solo expone fuentes directas y los nuevos clientes leen `trailer`.

TMDB puede aportar candidatos mediante [movie/videos](https://developer.themoviedb.org/reference/movie-videos) y [tv/videos](https://developer.themoviedb.org/reference/tv-series-videos). Priorizar candidato oficial de tipo Trailer, español y luego idioma alternativo explícito; mostrar nombre, canal/idioma y vista previa para confirmar, sin guardar un teaser cualquiera como tráiler definitivo.

### Android TV y web

[Media3 indica que una URL de YouTube no puede reproducirse directamente con ExoPlayer](https://developer.android.com/media/media3/exoplayer/troubleshooting). Integrar el reproductor oficial IFrame en una pantalla de tráiler, accesible mediante «Ver tráiler»; la vista administrativa también utiliza ese reproductor.

- Arranque por acción del usuario como valor inicial; no crear WebViews en cada tarjeta ni introducir YouTube en la previsualización automática existente. Mantener póster hasta abrir.
- Verificar disponibilidad real de WebView en el dispositivo, D-pad, Volver, foco restaurado, sonido y liberación al salir. En equipos sin soporte, ofrecer «Abrir en YouTube» solo si existe una aplicación compatible, con aviso de que se sale de Tecnocable.
- Identificar correctamente la aplicación mediante Referer/baseURL y el origen conforme a las [instrucciones de YouTube](https://developers.google.com/youtube/terms/required-minimum-functionality). No ocultar controles, marcas o publicidad propia del proveedor ni superponer los anuncios de Tecnocable.
- Tratar privado/eliminado (100), inserción prohibida (101/150), identidad ausente (153), restricciones territoriales/edad y timeout con un mensaje y salida recuperable. La comprobación previa no asegura que el video siga disponible al reproducirlo. Véase [eventos del IFrame](https://developers.google.com/youtube/iframe_api_reference).
- La edad y visibilidad del contenido padre se comprueban antes de mostrar o abrir el tráiler. El permiso de Tecnocable no elimina restricciones de YouTube.
- Tiempo de tráiler separado: no suma a las horas de películas/canales, al reloj de anuncios comerciales ni al progreso de la película. Métricas propias: apertura, inicio, fin y error de tráiler.

## 5. Películas y episodios: todos los formatos solicitados

| Entrada HTTPS | Tratamiento propuesto | Publicación |
|---|---|---|
| MP4 | Directo si contenedor, pistas, códecs, Range y reproducción cumplen; perfil base H.264/AAC | Listo tras validación |
| HLS VOD .m3u8 | Validar manifiesto, variantes, pistas y acceso a segmentos; MPEG-TS/fMP4 compatibles | Listo tras validación |
| MKV | Probar códecs y búsqueda; remultiplexar a MP4 si las pistas sirven, transcodificar si no | Fuente compatible terminada |
| WebM | Directo solo para capacidad probada; preparar alternativa H.264/AAC para equipos que lo requieren | Sin prometer compatibilidad universal |
| AVI | Aceptar como entrada de preparación y convertir/remultiplexar según pistas | Nunca anunciar AVI original como reproducción TV garantizada |
| DASH .mpd | Añadir módulo Media3 DASH, validación de MPD/segmentos y fuente MIME correcta | Activar tras pruebas; manifiestos DRM requieren integración específica |

[Media3 documenta MP4, Matroska y WebM, y condiciona su reproducción a los decodificadores disponibles](https://developer.android.com/media/media3/exoplayer/supported-formats). [DASH necesita su módulo](https://developer.android.com/media/media3/exoplayer/dash). Esta tabla es una política de Tecnocable para distribuir fuentes, no una garantía de que todo contenido dentro del contenedor funciona sin preparación.

### Preparación y publicación

`Borrador → Comprobando enlace → Analizando pistas → Preparando compatibilidad si hace falta → Verificación final → Listo para publicar`.

1. Separar `input_format` de `playback_format`; guardar original protegido y versión de fuente. Detectar por contenido/sondeo; extensión y Content-Type son indicios. Admitir enlaces firmados con query y rutas sin extensión tras detección fiable.
2. Validar TLS, redirecciones y destinos permitidos; conservar excepciones LAN únicamente en desarrollo. El sondeo/FFmpeg y los segmentos HLS/DASH deben compartir restricciones de red para evitar que manifiestos accedan a redes internas. No registrar tokens de URL.
3. FFprobe limitado por tiempo, bytes y recursos: contenedor, duración, streams, códec/perfil/nivel, resolución, profundidad, HDR y audio. Verificar lectura/seek real, no solo HTTP 200. HTML disfrazado de video se rechaza.
4. Fuente base SDR H.264/AAC cuando haga falta. No convertir HDR a SDR sin transformación de color validada. Preservar idiomas/subtítulos útiles; notificar las pistas incompatibles. Remultiplexar evita recodificar cuando las pistas ya cumplen.
5. Trabajo asíncrono reutilizando colas/leases existentes, extendidas con análisis y preparación VOD; comenzar con una conversión simultánea configurable por servidor. Límites configurados de tamaño, duración, disco y timeout; exigir valores válidos antes de habilitar conversión. Cancelación y reintentos acotados, deduplicación por revisión de fuente y progreso real.
6. Escribir resultados temporales; publicar referencia de forma atómica solo tras validación completa. Si cambia el enlace durante el trabajo, descartar el resultado obsoleto. Un reemplazo fallido mantiene la fuente publicada anterior.
7. Variantes compatibles y MIME explícito para Media3. Fallback una vez y solo por error de formato/decodificador compatible con recuperación; no alternar fuentes sin fin por red lenta. Mantener posición cuando el nuevo medio lo permita.
8. Película o episodio nuevo se publica solo con clasificación válida y fuente lista. Tráiler opcional roto no bloquea la película. La clasificación de la serie se hereda en episodios; una excepción más restrictiva debe poder revisarse, nunca rebajar la serie silenciosamente.
9. Una película/episodio no se reproduce con enlace de página YouTube en el campo de fuente principal. Ofrecer mover ese enlace a «Tráiler». Un enlace que vence antes de terminar la película necesita renovación del proveedor o ingestión a almacenamiento autorizado.

La prioridad MP4/HLS define facilidad de ingreso; HLS adaptativo puede resultar preferible para redes variables. No convertir todo a un único MP4 grande por sistema ni transcodificar una película en el proceso HTTP que atiende usuarios.

## 6. Entregas ejecutables

### A. Corregir autorización +18 y contratos explícitos — primera prioridad

**Modificar:** `backend/internal/playback/application/service.go`, `service_test.go`, `backend/internal/catalog/domain/movie.go`, `series.go`, repositorios y handlers correspondientes; `app/src/main/java/com/tecnocable/go/data/remote/tv/TvDtos.kt`, `RemoteMovieRepository.kt`, `RemoteTopMoviesRepository.kt`, `RemoteSeriesRepository.kt` y pruebas de mapeo. Auditar `backend/internal/audience/postgres/` y renovación de leases para la misma regla.

**Interfaz:** campos actuales edad + nuevo `adult:boolean` efectivo; permiso explícito se exige por Adult, nunca por la cadena 18.

- [x] Crear regresión con contenido Maturity18/Adult=false, perfil ADULT/18 y acceso explícito deshabilitado: debe permitir reproducción. La prueba actual la rechaza.
- [x] Reescribir casos de PIN para que indiquen Adult=true; conservar rechazo a menor, otro perfil, permiso vencido y catálogo deshabilitado. Añadir Adult=true/edad0 para probar defensa ante datos inconsistentes, y UNRATED/Adult=false para impedir que el arreglo lo trate como 18+ verificado.
- [x] Propagar booleano a todos los DTO y eliminar ambas inferencias Android y el false fijo de series.
- [x] Probar tabla de acceso en catálogo, detalle, reproducción directa, siguiente episodio y renovación; confirmar que +18 no aparece como explícito y explícito conserva protección.
- [x] Ejecutar `cd backend && go test ./internal/playback/... ./internal/catalog/... ./internal/profile/... ./internal/audience/...` y `./gradlew :app:testLanDebugUnitTest`. La suite debe reflejar la nueva política sin debilitar PIN de perfil.

### B. Certificaciones con procedencia y revisión

**Modificar:** `backend/internal/admin/adapters/metadata/provider.go`, `omdb_provider.go`, pruebas asociadas, `backend/internal/admin/application/service.go`, repositorio administrativo, `admin/src/main.tsx`. **Crear:** `backend/internal/admin/application/rating_resolution.go`, sus pruebas, `admin/src/components/RatingReview.tsx`, y migración con el siguiente número libre después de comprobar migraciones existentes.

**Interfaz:** candidatos `{provider,country,system,raw_rating,suggested_level,mapping_version,media_type,reference}`, selección confirmada y provenance; fuente editorial existente tiene precedencia ante sincronización.

- [x] Casos de fixture: PE disponible; PE vacío/US presente; etiqueta desconocida; película/serie homónimas; conflicto entre ediciones; OMDb N/A; timeout/429; editorial ya confirmada.
- [x] Implementar obtención y tabla versionada editable en DB; normalización extranjera propone nivel y requiere confirmación inicial. No enviar sugerencias como certificaciones PE.
- [x] Añadir panel con candidatas, fuente, motivo y revisión por lote; pendiente no bloquea guardar borrador y sí publicar. La selección por lote usa la página visible y cada título conserva revisión individual.
- [x] Añadir reconsulta asíncrona bajo demanda con caché PostgreSQL/reintentos acotados; conservar decisiones editoriales y registrar conflictos sin cambiar edad ni publicación automáticamente.
- [x] Ejecutar `cd backend && go test ./internal/admin/adapters/metadata ./internal/admin/application ./internal/admin/adapters/postgres` y `cd admin && npm test`. Verificar preservación editorial y rechazo de publicación sin decisión válida. **Resultado final:** Go y PostgreSQL aislado pasan; 156 pruebas web pasan y el panel compila.

### C. Tráileres tipados y reproductor YouTube

**Modificar:** DTO/handlers de películas y series, `admin/src/main.tsx`, `TvDtos.kt`, modelos `Movie.kt` y `Series.kt`, pantallas de detalle y rutas de navegación. **Crear:** `backend/internal/admin/application/trailer.go`, pruebas de parser/contrato; `admin/src/components/TrailerEditor.tsx`; `app/src/main/java/com/tecnocable/go/presentation/screens/trailer/TrailerScreen.kt` y prueba del enrutamiento del proveedor.

**Interfaz:** objeto `trailer` descrito en §4; legacy `trailer_url` conserva solo fuentes directas para clientes antiguos.

- [x] Probar formas válidas de URL, ID inválido, dominio imitador, playlist sin video, MP4/HLS firmado y migración de URL existente.
- [x] Añadir selección manual y candidatos TMDB con confirmación, preview y estado de disponibilidad.
- [x] Enrutar DIRECT a Media3 y YOUTUBE a IFrame; comprobar WebView y ofrecer salida a la app YouTube cuando esté instalada.
- [ ] Verificar D-pad/Volver/foco, eventos 100/101/150/153, doble reproductor, salir durante carga, restricción del perfil y separación de métricas publicitarias.
- [ ] Ejecutar pruebas web, backend de metadatos/catálogo y `./gradlew :app:testLanDebugUnitTest :app:assembleLanDebug`; probar una TV real y emulador. Un fallo del tráiler no afecta la película.

### D. Ingestión, preparación y selección de fuente

**Modificar:** `backend/internal/admin/application/service.go`, `processing.go`, `media_processing.go`, `backend/internal/admin/adapters/source/validator.go`, repositorio de fuentes, `backend/internal/playback/adapters/source/resolver.go`, `backend/cmd/media-analyzer/main.go`, formulario de películas/episodios, `gradle/libs.versions.toml`, `app/build.gradle.kts`. **Crear:** `backend/internal/admin/adapters/source/media_probe.go`, `backend/internal/admin/application/vod_preparation.go`, adaptador de conversión FFmpeg y pruebas; migración de formatos y estado de preparación. Confirmar punto de ejecución existente antes de conectar el worker.

**Interfaz:** revisión de fuente, formato de entrada/salida, estado/progreso/error y variante publicada. Extender la cola existente y mantener credenciales del enlace fuera de respuestas públicas.

- [x] Preparar fixtures pequeños: MP4 H.264/AAC, HLS TS y fMP4, MKV compatible/incompatible, WebM VP9/Opus, AVI legado y DASH claro. Incluir sin extensión/query, HTML, sin Range, manifiesto roto y pistas no compatibles.
- [x] Ampliar restricciones y validación en DB/API/UI; el parser usa URL.pathname y sondeo, no endsWith sobre URL completa.
- [x] Añadir análisis y preparación acotada, idempotencia, recuperación de worker, escasez de disco, cancelación y rechazo de resultados de revisiones antiguas.
- [ ] Añadir DASH y MIME; seleccionar variante compatible y probar conservación de posición, subtítulos, audios y retorno controlado ante decoder no soportado.
- [x] Comprobar reemplazo atómico, conservación de fuente anterior y bloqueo de publicación durante conversión; batch de episodios informa errores por archivo sin perder los correctos.
- [ ] Ejecutar Go/Android y reproducción real con los seis formatos; la vista web puede mostrar «preview no compatible con este navegador» para una fuente que sí funciona en TV, sin confundirlo con una fuente inválida.

### E. Puesta en producción por etapas

- [ ] Informe previo de ratings/flags y respaldo de filas a modificar. No corregir datos por semejanza de títulos.
- [ ] Desplegar contratos nuevos compatibles, luego Android, después habilitar YouTube y formatos por capacidad/versiones comprobadas. Clientes antiguos reciben variantes conocidas; no entregarles DASH antes del soporte.
- [ ] Primera etapa con catálogo de prueba y grupo pequeño de dispositivos; conservar versión anterior de fuente y bandera para suspender YouTube/conversión por separado.
- [ ] Matriz real: TV de gama baja, otra con códecs diferentes y emulador; inicio, pausa, seek, audio, subtítulos, cortes de red, enlace vencido, cierre/reapertura, cambio de perfil y video de duración larga.
- [ ] Métricas: error por formato/modelo/decodificador, tiempo de inicio, buffering, fallo de tráiler por código, cola/tiempo/disco de conversión y porcentaje de clasificaciones pendientes/conflictivas. URLs con credenciales redactadas.
- [ ] Criterio de salida: todas las regresiones críticas y matriz admitida aprobadas, cero bypass de edad/PIN detectado y cero publicación de variantes incompletas; problemas externos visibles y recuperables. Documentar equipos/formatos todavía no certificados.

## Orden recomendado

A (bloqueo +18) → B (clasificación/procedencia) → C (YouTube) → D (formatos/preparación) → E (habilitación gradual). Cada entrega deja un resultado utilizable y comprobable; convertir archivos y ampliar compatibilidad no debe retrasar la corrección de acceso +18.

## Estado verificado el 27/09/2026

- A, B y los contratos C/D se implementaron. La política de edades distingue `18+` normal de `is_adult`; la política de equivalencias está versionada en DB y la revisión de conflictos queda persistida. Las migraciones locales llegaron a 000042 con respaldo previo verificado.
- Un AVI de 30 segundos pasó `PENDING → READY`, salió como MP4 privado y se reprodujo hasta `0:30 / 0:30` en `emulator-5554`. Las pruebas integradas de backend cubren los otros formatos de entrada. El título temporal y su contenedor de fixtures se retiraron después de QA.
- El tráiler DIRECT HLS de Snoopy abrió en Media3 y registró `START`/`EXIT`. YouTube abrió mediante IFrame y registró `START`, pero el emulador AOSP TV x86 mostró negro con error de decodificador AV1; la app YouTube instalada se abre desde el botón visible, aunque esa app informa que el emulador no cumple sus requisitos. Se verificó el evento `EXTERNAL` y el retorno a Tecnocable. No hay certificación de video/audio YouTube en ese emulador.
- `go test ./...`, `npm test`, build web y `:app:testLanDebugUnitTest :app:assembleLanDebug` pasan en el árbol combinado. Las cuatro pruebas instrumentadas del fallback TV pasan usando D-pad. `YOUTUBE_TRAILERS_ENABLED` permanece desactivado por defecto en configuración; se activó solo en el despliegue local de QA.
- Quedan pruebas de matriz en televisores físicos, archivos largos, redes/enlaces vencidos y WebView/YouTube por modelo. La guía de activación y reversión está en `docs/trailers-formatos-clasificacion-operacion.md`. No se desplegó en producción ni se modificaron títulos de clientes en bloque.
