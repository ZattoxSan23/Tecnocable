# Anuncios inferiores en reproductor TV y administración — plan de implementación

> **Para la ejecución posterior a la aprobación:** aplicar las tareas en orden, con pruebas específicas antes de cada cambio. No ejecutar este plan ni publicar campañas durante la fase de planificación.

**Objetivo:** que una campaña configurada en Anuncios del panel aparezca en el reproductor Android TV como una franja horizontal que entra desde abajo, ocupa como máximo el 12,5 % de la pantalla, se oculta sin interferir con controles ni reproducción y refleja cambios administrativos durante una sesión larga.

**Arquitectura:** conservar el flujo React → API Go → PostgreSQL/MinIO → `GET /v1/ads/active` → Android TV. Reutilizar los contratos, la selección por perfil/contexto, el `AdvertisingViewModel` y `BottomBannerAd` existentes. No introducir tablas, colas, WebSockets ni endpoints nuevos salvo que una prueba demuestre que el contrato actual no alcanza.

**Tecnologías:** React/Vite/TypeScript, Go, PostgreSQL, MinIO/S3, Kotlin/Compose TV, Coil y Media3.

## 1. Alcance y hallazgos comprobados

| Pieza | Estado observado | Consecuencia para el plan |
| --- | --- | --- |
| Campañas | `admin/src/main.tsx`, función `Advertising`: alta/edición, carga PNG/JPEG, destinos global/sección/canal/película/serie/temporada/episodio, horario de Lima, publicación | Mejorar la experiencia existente, sin crear otra administración. |
| Previsualización web | `.ad-tv-preview` en `admin/src/styles.css` es una tira `16/1`, con `object-fit: fill` | No permite juzgar cuánto video quedará visible y deforma el creativo; se necesita una maqueta 16:9 del reproductor. |
| Selección API | `backend/internal/advertising/application/service.go`, `Service.Active`: filtra por perfil, madurez, ubicación, calendario, destino y prioridad; devuelve una campaña | Conservar selección; comprobar cambios de vigencia y prioridad con pruebas. No prometer rotación de múltiples campañas: hoy solo se entrega una. |
| Imagen servida | `backend/internal/advertising/adapters/postgres/repository.go` y `.../http/handler.go`: `asset_url` se construye como `/assets/...` | El origen es relativo. `RemoteAdvertisingRepository.kt` lo pasa a Coil sin resolverlo contra `BuildConfig.API_BASE_URL`; verificar con test y resolver en Android si se confirma. |
| Carga en TV | `PlayerScreen.kt`, `PlayerReady`: consulta una vez al entrar con contexto de canal/película/episodio | Una publicación o archivo posterior no llega al reproductor ya abierto; falta refresco acotado y cancelación de respuestas obsoletas. |
| Banner TV | `BottomBannerAd.kt`: `AnimatedVisibility`, slide/fade, `fillMaxHeight(.125f)`, `ContentScale.FillBounds`, temporizador interno | La altura ya apunta al 1/8, pero no hay prueba de límites en pantalla, estado de carga/error ni adaptación sin deformar. |
| Interferencia | `PlayerScreen.kt` oculta el banner cuando hay controles o scrubbing; dispone de estados `Preparing`, `Buffering`, `Playing`, `PlaybackError` y tarjeta de siguiente episodio | Completar una política explícita para pausa, buffering, errores y overlays; el banner nunca debe tomar foco ni redimensionar `AspectRatioPlayerSurface`. |
| Catálogo | `HomeScreen.kt` reutiliza `BottomBannerAd` | Cualquier cambio del componente compartido requiere prueba de regresión en Inicio; la política estricta del reproductor debe quedar en `PlayerScreen`. |
| Pruebas existentes | `admin/src/advertising.test.ts`, `admin/src/main.test.tsx`, `backend/internal/advertising/.../*_test.go`, `app/src/test/.../player/*` | Ampliar estas suites; añadir pruebas nuevas solo donde hoy no existe cobertura del comportamiento. |

El estado funcional en dispositivo y la capacidad de Coil de cargar esa ruta relativa están **NO VERIFICADOS EN EJECUCIÓN**. Lo anterior describe el código, no una prueba end-to-end exitosa.

## 2. Diseño visual y comportamiento acordado

Pantalla de referencia 1920×1080: el contenedor del banner mide **1920×135 px como máximo** (12,5 % de alto); el video conserva su tamaño y relación de aspecto. En otras resoluciones se usa la misma fracción, no un alto fijo en píxeles. La franja se superpone al borde inferior y no modifica los constraints ni el tamaño del `PlayerView`/`AspectRatioPlayerSurface`. El creativo se muestra completo, centrado y sin estiramiento; el espacio sobrante se rellena con un fondo oscuro discreto. Si la imagen no carga, no queda una banda vacía visible.

La entrada es una traslación vertical desde fuera de la pantalla más un fade suave, de unos **250 ms**; la salida invierte el movimiento en **200–250 ms**. Sin rebotes, zoom, sonido ni elementos que parezcan controles. Respetar la preferencia de movimiento reducido: sin desplazamiento cuando las animaciones del sistema estén deshabilitadas. El banner no puede recibir foco D-pad, interceptar OK/Back ni ocultar controles. Solo aparece durante reproducción activa y chrome del player cerrado; se oculta al abrir controles, scrubbing, ajustes, detalles, error/buffering prolongado o al salir del player. Decidir por prueba si los marcadores de «siguiente episodio» o créditos también lo suprimen para evitar solapamientos; la recomendación es que sí.

Semántica temporal: `display_seconds` = tiempo visible **completo**; `repeat_after_seconds` = espera **después** de que desaparece, no intervalo entre comienzos. Al ocultarse por controles/pausa se cancela la impresión actual; al reanudar se reinicia el ciclo de forma predecible, sin cola de apariciones acumuladas. Una campaña reemplazada no corta la imagen a mitad de una impresión salvo que ya no sea elegible; un archivo o cambio de perfil debe retirar el anuncio al siguiente refresco, sin esperar la repetición de varios minutos.

### Vista de diseño: antes / después / motivo

| Antes | Después propuesto | Motivo |
| --- | --- | --- |
| Vista previa de una tira 16:1 | Simulación 16:9 del reproductor con zona inferior marcada al 12,5 % y creativo real | El administrador ve el efecto real antes de publicar. |
| Imagen `fill` en web y TV | Contención proporcional, fondo neutro y advertencia si la relación no coincide | Evita deformación y crecimiento visual. |
| «Visible X cada Y» | «Aparece X; espera Y después de ocultarse» con ejemplo de secuencia | Aclara el contrato temporal actual. |
| Estado «Activa ahora» depende solo de fecha/publicación | Estado distinguible: borrador, programada, fuera de horario, activa, finalizada; objetivo/ubicación visibles | Reduce falsas expectativas cuando no aparece en TV. |
| Campaña obtenida solo al entrar | Refresco moderado mientras hay reproducción y al volver a primer plano | Los cambios del panel llegan sin cerrar el canal. |

## 3. Contratos que se conservan

- `GET /v1/ads/active?placement=PLAYBACK&channel_id=...` o `movie_id=...`, `series_id=...&season_id=...&episode_id=...`, con `Authorization` y `X-Profile-ID` (`TecnocableGoTvApi.kt`, `Handler.Active`). Respuesta actual `{item: null}` o campaña con `asset_url`, `display_seconds`, `repeat_after_seconds`.
- Panel: `GET/POST/PATCH/DELETE /v1/admin/ads...` y `POST /v1/admin/ad-assets` según las rutas reales de `backend/cmd/api/main.go` y el helper `request` del panel. No extender el contrato salvo necesidad probada.
- Los dos ejemplos creados por `CreateDemo` son **borradores**. No aparecen en TV hasta publicarse, coincidir en destino/horario y superar el filtro de madurez del perfil.
- La prioridad y especificidad ya se deciden en Go (`Service.Active`); no repetir esa lógica en la TV o la web.
- No insertar publicidad dentro del stream HLS, no cambiar Media3 ni alterar playback heartbeat. Este alcance es un overlay visual no interactivo.

## 4. Plan ejecutable por tareas pequeñas

### Tarea 0 — Línea base y pruebas de diagnóstico (solo al aprobar)

- [ ] Confirmar `git status --short` y preservar todos los cambios actuales; los archivos de anuncios y sus tests aparecen modificados o sin seguimiento en esta copia.
- [ ] Ejecutar únicamente pruebas específicas existentes: `cd admin && npm test -- --run src/advertising.test.ts src/main.test.tsx`, `cd backend && go test ./internal/advertising/...`, `./gradlew :app:testDebugUnitTest --tests '*PlayerPresentationPolicyTest'` (ajustar variante/nombre según Gradle real). Registrar resultados breves, sin logs completos.
- [ ] Levantar una campaña publicada controlada y consultar `GET /v1/ads/active` con un perfil válido; comprobar `asset_url`, `item:null` para borrador/fuera de horario y acceso real a `/assets/...`. No tocar producción ni publicar ejemplos sin autorización específica.
- [ ] Si hay un emulador TV disponible, observar foco, tamaño, ciclo y carga de imagen en un video normal y un canal HLS. Si no, dejar la validación instrumentada marcada como pendiente; no sustituirla por una suposición.

### Tarea 1 — Imagen utilizable y selección segura en Android

**Archivos existentes:** `app/src/main/java/com/tecnocable/go/data/remote/tv/RemoteAdvertisingRepository.kt`, `app/src/main/java/com/tecnocable/go/data/remote/tv/TvDtos.kt` solo si hiciera falta; nuevo test junto a `app/src/test/java/com/tecnocable/go/data/remote/`.

- [ ] Escribir prueba que reciba `asset_url=/assets/archivo.png` y exija URL absoluta con el origen de `BuildConfig.API_BASE_URL`; probar también URL `https://...` sin modificación y URL inválida con fallo controlado.
- [ ] Reutilizar la resolución HTTP ya empleada por `PreviewManifestLoader.kt` (OkHttp `HttpUrl.resolve`), sin crear otra capa de networking. Mantener el mismo backend/origen para evitar carga desde destinos no esperados.
- [ ] Probar que `item:null` produce `banner=null` y que un fallo de imagen/anuncio no detiene ni cambia la reproducción.

**Aceptación:** Coil recibe una URL válida para el banner servido por Go; una campaña sin asset accesible no muestra un rectángulo vacío ni afecta Media3.

### Tarea 2 — Contenedor y ciclo visual del banner TV

**Archivos existentes:** `app/src/main/java/com/tecnocable/go/presentation/advertising/BottomBannerAd.kt`; pruebas nuevas en `app/src/test/java/com/tecnocable/go/presentation/advertising/` y, si el runner Compose TV está configurado, en `app/src/androidTest/java/com/tecnocable/go/`.

- [ ] Añadir pruebas de estado para duración visible, espera posterior, cambio de `ad.id`, `enabled=false`, pausa y cancelación al desmontar. Fijar comportamiento con reloj de prueba; no depender de sleeps reales.
- [ ] Limitar el contenedor a la franja inferior del **12,5 % máximo** dentro del overlay del reproductor. Verificar con medición Compose a 1920×1080 y 1280×720 (135 y 90 px lógicos de referencia), y que el `AspectRatioPlayerSurface` no cambie de tamaño al mostrarlo.
- [ ] Cambiar el render a escala proporcional sin recortar texto ni logos; usar estado de carga/éxito/error de Coil para mostrar el banner solo cuando esté listo. Definir placeholder neutro durante carga, sin publicidad fantasma; al fallar, ocultarlo.
- [ ] Aplicar entrada/salida de 200–250 ms y respetar movimiento reducido. No añadir `clickable`, `focusable` ni semántica de botón; la descripción alternativa solo describe la imagen.
- [ ] Comprobar regreso a Home: el `BottomBannerAd` compartido no debe bloquear navegación ni sobreponerse a elementos críticos del catálogo.

**Aceptación:** ninguna imagen ocupa más de 1/8 de alto, se desliza desde abajo, no se deforma y no roba foco; el video no hace zoom ni pierde audio por el overlay.

### Tarea 3 — Elegibilidad, refresco y obsolescencia del anuncio

**Archivos existentes:** `app/src/main/java/com/tecnocable/go/presentation/advertising/AdvertisingViewModel.kt`, `app/src/main/java/com/tecnocable/go/presentation/screens/player/PlayerScreen.kt`, `app/src/main/java/com/tecnocable/go/domain/model/BannerAd.kt` solo si el estado de presentación lo necesita; tests de VM/player junto a los actuales.

- [ ] Escribir pruebas de política para `Playing` + controles cerrados frente a pausa/buffering/error, settings, scrubbing, next-episode, salida y cambio de contenido. Confirmar la política de marcadores que ocupen la misma esquina inferior.
- [ ] Sustituir la consulta única por refresco acotado **cada 60 s mientras el player esté activo** y al retornar a primer plano. El refresco se cancela al salir; no hacer polling por frame ni por recomposición. Las campañas recién publicadas deben aparecer en ≤60 s aproximadamente; las archivadas o fuera de horario deben desaparecer en el mismo plazo.
- [ ] Asociar cada solicitud al par **perfil + ubicación + contexto de contenido**; cancelar/ignorar respuestas tardías de un canal anterior o perfil anterior. `clear()` debe retirar inmediatamente banner y temporizador al salir o cambiar de perfil. Una respuesta vieja nunca puede reinstalar el banner.
- [ ] Cuando el servidor devuelva la misma campaña y los mismos tiempos, no reiniciar cada 60 s el ciclo visible/oculto; solo reiniciar si cambian ID o configuración temporal. Al recibir `item:null`, apagar la visualización.
- [ ] Elegibilidad explícita en `PlayerScreen.kt`: mostrar únicamente cuando `playbackState == Playing`, controles/scrub/ajustes/detalles cerrados y sin overlay conflictivo; verificar D-pad, pausas y retorno de background. No modificar ExoPlayer ni su surface.

**Aceptación:** publicar/archivar desde web se refleja durante una reproducción larga sin reiniciar el canal; pasar de LATINA a otro canal no deja el banner anterior; los controles siempre quedan utilizables.

### Tarea 4 — Panel más claro y vista previa fiel

**Archivos existentes:** `admin/src/main.tsx` (`Advertising`, `AdDurationField`, `AdvertisingTargetPicker`), `admin/src/styles.css`, `admin/src/advertising.ts`, `admin/src/advertising.test.ts`, `admin/src/main.test.tsx`. Si separar un componente de preview simplifica los tests, crear solo `admin/src/components/AdPlayerPreview.tsx` y su test; no refactorizar todo `main.tsx`.

- [ ] TDD de la previsualización: frame 16:9 responsive, zona segura inferior del 12,5 %, banner proporcional, estado sin imagen/error y opción «Simular entrada» que ejecuta la misma dirección y duración visual que TV. Añadir estado «Mostrar controles» para comprobar que la publicidad se oculta. La simulación no llama a reproducción real ni publica la campaña.
- [ ] En pasos Banner y Revisar, sustituir la tira actual por la simulación del player cuando la ubicación incluya `PLAYBACK`. Mantener una vista de catálogo si también se seleccionó `CATALOG`. Etiquetar claramente «Vista previa aproximada; la TV aplica su propio escalado».
- [ ] Mostrar proporción y dimensiones del archivo subido, con recomendación **1920×135** y advertencia de bandas laterales si la imagen no coincide; conservar la validación PNG/JPEG, 5 MB y rango permitido por la API. No estirar la imagen en CSS.
- [ ] Aclarar controles de tiempo con segundos/minutos/horas existentes: texto «Tiempo visible» y «Espera después de ocultarse»; ejemplo derivado del formulario: «Aparece 10 s, se oculta 5 min y vuelve a aparecer». Validar límites en línea sin borrar el trabajo del usuario.
- [ ] Revisar feedback de formulario: mensajes específicos por campo, foco visible, pasos que no queden tapados en pantallas pequeñas, preview contenida en su panel, scroll natural y estado de guardado. Evitar un overlay azul a pantalla completa como respuesta normal a validación/edición.
- [ ] En lista, hacer legible por qué una campaña no se verá: borrador, programada, fuera de hora/día, finalizada, sin destino compatible; distinguir estado visual de la vigencia real evaluada por Go. Mantener «Publicar» como acción explícita.
- [ ] Cubrir con tests cambio de destino serie→temporada→episodio, edición de horario, cambio de unidad, preview de 1/8, publicación y mensajes de error; añadir `prefers-reduced-motion` y navegación por teclado para el panel.

**Aceptación:** el administrador puede anticipar dónde, cuándo y por cuánto tiempo verá el cliente el anuncio; la vista no deforma el creativo ni impide editar una campaña existente.

### Tarea 5 — Contrato y pruebas end-to-end, solo si la evidencia lo pide

**Archivos de verificación:** `backend/internal/advertising/application/service_test.go`, `backend/internal/advertising/domain/campaign_test.go`, `backend/internal/advertising/adapters/http/handler_test.go`, `backend/internal/advertising/adapters/postgres/repository.go`, `backend/cmd/api/main.go`. Modificar Go únicamente si una prueba demuestra un fallo real en elegibilidad, asset o contrato.

- [ ] Verificar campañas globales y específicas con dos perfiles de madurez distinta, un canal HLS y un episodio; publicación, prioridad, ventana diaria Lima, inicio/fin, borrador y archivado.
- [ ] Verificar que `asset_url` de `GET /v1/ads/active` resuelve a un archivo servido por `GET /assets/{key...}` y que una imagen faltante no rompe el endpoint.
- [ ] Probar en dispositivo o emulador TV: iniciar canal, esperar aparición, abrir controles con D-pad, cerrar controles, pausar/reanudar, cambiar canal, dejarlo 2+ min y editar/publicar/archivar una campaña de prueba. Medir que el alto nunca supere 12,5 %, que el video preserve su aspecto, y que HLS/audio/heartbeat no cambien.
- [ ] Cerrar con `npm test` específico, `npm run build` del panel, `go test ./internal/advertising/...`, pruebas unitarias Android afectadas y prueba instrumentada TV si está disponible. Resumir fallos, no logs íntegros. Ejecutar `git diff --check` y revisar que no se hayan alterado archivos ajenos.

**Aceptación:** web y TV coinciden en destino, horario y tiempo; no hay anuncio en borrador ni perfil no elegible; la publicación llega al player abierto; stream, D-pad y controles siguen normales.

## 5. Secuencia funcional esperada

1. En la web se sube una imagen, se elige `PLAYBACK`, destino y horario, se inspecciona la simulación 16:9 y se guarda como borrador o se publica.
2. Go guarda la campaña/asset existentes; `Service.Active` filtra por `X-Profile-ID`, madurez, publicación, hora de Lima, placement y contexto, y selecciona una campaña.
3. Android solicita `GET /v1/ads/active`, resuelve la URL de `/assets/...` contra su API base y precarga la imagen.
4. Durante reproducción activa y sin controles, la franja de 1/8 entra desde abajo, permanece `display_seconds`, sale, espera `repeat_after_seconds` y repite mientras siga elegible.
5. Abrir controles, pausar, entrar en ajustes, cambiar canal/perfil o salir cancela/oculta el overlay. El video y la URL HLS no se tocan.
6. El refresco periódico consulta la misma API y aplica publicaciones/archivos/cambios de horario sin reiniciar playback. No hay carrusel de múltiples campañas en esta etapa: el backend sigue eligiendo una.

## 6. Riesgos, límites y decisiones de producto

- **Ruta relativa del asset:** es el principal riesgo observable de «campaña activa pero banner invisible». Su corrección exige una prueba de URL y carga real; no asumir que Coil resuelve `/assets/...` automáticamente.
- **Altura vs creatividad:** la API permite proporciones 10:1–16:1, mientras una franja completa 1920×135 es 14,22:1. La vista previa debe mostrar posibles márgenes, no recortar información comercial ni estirarla.
- **Frecuencia y refresco son cosas distintas:** el refresco de 60 s consulta el servidor, pero no debe reiniciar cada vez el temporizador de una campaña idéntica.
- **Un solo ganador:** no hay contrato de rotación, impresiones, clics ni facturación. Esos productos quedan fuera del plan. «Dinámico» aquí significa animación, segmentación/horario y actualización durante una sesión viva.
- **Disponibilidad:** si falla MinIO o la API, se omite el anuncio y la película/canal continúa. No bloquear el player por publicidad.
- **Cambios sucios existentes:** el árbol de trabajo tiene cambios previos en web, Android, backend y `dist`; conservarlos. No ejecutar builds que sobrescriban `admin/dist` sin revisar antes su estado y el mecanismo de entrega.
- **Sin migraciones previstas:** `ad_campaigns`, `ad_campaign_targets`, assets y duraciones ya existen. Solo reabrir este punto si una prueba de requisitos revela un dato faltante.

## 7. Criterios finales de aceptación

- Banner horizontal de hasta **12,5 %** del alto, entra/sale desde abajo y conserva proporción; nunca ocupa toda la pantalla.
- No cambia relación de aspecto, zoom, superficie de video, audio, HLS ni heartbeat.
- No roba foco; D-pad, Back, pausa, scrubbing y controles tienen prioridad.
- Imágenes de `/assets/...` se cargan realmente en Android TV; error de imagen no bloquea reproducción.
- Campañas se configuran y previsualizan en el panel con destino, horario, duración y explicación temporal comprensibles.
- Borrador o campaña fuera de vigencia no aparece; publicar/archivar se refleja en reproducción larga sin reiniciar el canal.
- Cambio de canal/perfil/actividad no deja anuncios obsoletos.
- Pruebas web, Go y Android afectadas pasan; validación visual en TV queda documentada con resultado real, no supuesto.

**Punto de parada:** este documento es solo un plan. Esperar aprobación antes de modificar código, campañas, base de datos o despliegue.
