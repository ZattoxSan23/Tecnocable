# Rediseño TV-first del cliente Tecnocable GO — plan de implementación

> Documento de planificación. No autoriza cambios de código ni despliegues. Implementar una fase por vez, con pruebas antes de pasar a la siguiente.

**Objetivo:** Unificar la experiencia visual y de navegación de Android TV; corregir la presentación de perfiles; mostrar arte adulto difuminado sin filtrar material original; y ofrecer vista previa de canales normales al enfocarlos, contabilizada como una pantalla concurrente.

**Arquitectura:** Conservar Compose TV → API Go → PostgreSQL/Redis → playback Media3. Reutilizar autorización, permisos, sesiones y contratos actuales. No crear un segundo reproductor simultáneo ni reproducir HLS directamente desde el catálogo.

**Stack:** Kotlin/Compose, Media3, Go, PostgreSQL, Redis, MinIO/S3. Sin dependencias visuales nuevas por defecto.

## Alcance y decisiones cerradas

- Rediseñar **solo el cliente Android TV** en lo visual. Cambios mínimos de Go/almacenamiento son admisibles únicamente para producir arte adulto seguro o preservar la contabilidad de playback.
- Conservar el navbar `Inicio | Películas | Series | Canales | Mi lista`. Adultos 18+ vive únicamente dentro de Canales y solo para perfil adulto.
- Mantener identidad oscura/cinematográfica y foco cyan reconocible; subir coherencia visual, no reemplazar la marca ni las rutas. Intensidad visual media, movimiento discreto, densidad TV media.
- Una **vista previa LIVE enfocada cuenta como una pantalla** del plan desde que el backend concede su sesión hasta su liberación/expiración. No usar URL HLS pública ni omitir `/v1/playbacks`.
- La vista previa enfocada será silenciosa inicialmente, comenzará tras una permanencia breve y solo en canales normales. Enter abre pantalla completa; no inicia reproducción adulta automáticamente, incluso si hay permiso adulto.
- Arte adulto antes del PIN: versión **difuminada y sanitizada en servidor**. Si falta, tarjeta neutral con candado; nunca aplicar un blur local a una URL original accesible públicamente.
- No cambiar lógica de PIN de perfil/PIN adulto, Continue Watching, favoritos, Mi lista ni heartbeat salvo ajustes de limpieza que exija la nueva vista previa.
- No tocar los cambios preexistentes del árbol de trabajo: actualmente hay numerosos archivos modificados y no rastreados. Revisar el diff de cada archivo antes de editarlo.

## Evidencia del código actual

| Punto | Estado verificado | Implicación |
|---|---|---|
| Avatar de perfil | `ProfilesScreen.kt` usa `Box(contentAlignment = Alignment.Center)` y `displayLarge`; `ProfileManagementScreen.kt` y `AccountScreen.kt` pasan modificadores altos y anchos, no cuadrados | La falta de centro geométrico en el selector **no está demostrada**; sí hay tamaños/formas inconsistentes. Validar con captura y bounds antes de ajustar tipografía/offset óptico. |
| Prueba de inicial | `ProfileAvatarTest.kt` comprueba presencia de `A`, no centrado | Agregar comprobación de geometría y captura TV. |
| Categorías y canales | `HomeViewModel.kt` deja Adultos al final y `HomeScreen.kt`/`CenteredHorizontalPager.kt` dibujan rails | Se puede rediseñar sin nueva navegación. |
| Preview actual | `HomeContentItem.Live.previewUrl = null`; `PosterPreviewPlayer.kt` reproduce tráilers VOD con URL directa y `PreviewSlotManager` | No existe preview de canales; el slot local no contabiliza una pantalla de cuenta. |
| Arte adulto | `catalog/adapters/http/handler.go` devuelve etiqueta neutral y `locked_artwork_url` antes del permiso; `thumbnail/capture.go` ya sabe generar variante difuminada | Reutilizar esa ruta. El canal adulto observado en la base local tiene arte original, pero carece de `locked_artwork_url` y captura exitosa: hoy requiere fallback neutral. |
| Contabilidad | `playback/application/service.go` adquiere lease Redis sujeto a `MaxConcurrentStreams`; Android `RemotePlaybackRepository.kt` ya ofrece crear/heartbeat/liberar | Preview LIVE debe usar el mismo contrato de reproducción autorizado. |
| Player | `PlayerViewModel.kt` y `PlayerScreen.kt` ya gestionan sesión/heartbeat/release | Evitar dos leases al pasar de preview a pantalla completa. |

**Límite de verificación:** no se confirmó visualmente el desplazamiento de la letra en el selector con una captura reproducible. La inspección de UI del emulador mostró navegación del Home, pero no una pantalla de perfiles con medición de bounds. Tampoco se ha comprobado que el stream del canal adulto actual permita recaptura; si no, se mantiene tarjeta neutral. No atribuir el problema a `contentAlignment` sin esa prueba.

## Dirección de diseño

- Fondo oscuro uniforme; un solo nivel de foco cyan con borde nítido, ligera elevación y escala moderada. Evitar que la escala recorte la letra o tape elementos adyacentes.
- Tipografía legible a distancia, jerarquía consistente (título de página, sección, tarjeta, metadatos). Revisar truncado/contraste en 720p y 1080p. Nada de emojis en interfaz.
- Tarjetas con proporciones coherentes según tipo: avatar circular/cuadrado; póster VOD vertical; canal 16:9. Mantener región de arte estable para evitar salto al cargar imágenes.
- Animaciones breves y cancelables; reducción de movimiento si el sistema lo solicita; nunca iniciar varias previews por scroll rápido.
- Estados diseñados para cada superficie: normal, foco, loading, error, vacío, bloqueado, permiso caducado y sin cupo de pantallas.
- Cada diálogo (PIN, error, reintento) tiene foco inicial, retorno de foco al elemento que lo abrió y acción Back predecible.

### Canales propuestos

```text
Canales                  [categoría actual]                   [perfil]
Noticias / Deportes / ...
[tarjeta]  [tarjeta EN FOCO]  [tarjeta]
           └ vista previa LIVE tras pausa de foco, silenciada
             · ocupa 1 pantalla autorizada · Enter: abrir · Back: salir

Adultos 18+ (solo Adulto)
[arte ya difuminado + candado] [arte ya difuminado + candado]
Seleccionar → diálogo PIN adulto → backend concede permiso → abrir
```

La vista previa no debe añadir historial, progreso ni Continue Watching; esas acciones siguen siendo del reproductor completo. No disparar anuncios de playback solo por navegar con el D-pad. Si producto decide que el preview debe llevar audio o anuncios, tratarlo como otro requisito y medir impacto primero.

## Fase 0 — Línea base y prototipo visual verificable

**Objetivo:** Documentar medidas reales y bloquear regresiones antes de tocar diseños. **Dependencias:** emulador/TV y cuentas de prueba con perfil Adulto y Niño.

**Archivos a inspeccionar, sin editarlos aún:** `app/src/main/java/com/tecnocable/go/presentation/theme/{Theme.kt,Dimensions.kt}`, `presentation/screens/profiles/{ProfilesScreen.kt,ProfileManagementScreen.kt}`, `presentation/screens/account/AccountScreen.kt`, `presentation/screens/home/{HomeScreen.kt,HomeViewModel.kt}`, `presentation/screens/home/components/{ChannelPosterCard.kt,CenteredHorizontalPager.kt}`, `presentation/screens/player/{PlayerScreen.kt,PlayerViewModel.kt}`.

**Tareas:** registrar capturas y árbol semántico en 720p/1080p; medir posición de letra, foco y recorte; enumerar pantallas/estados (login, selector, configuración, Home, Películas, Series, Canales, Mi lista, detalle, reproductor); medir tiempo de navegación/cambio rápido de foco y límite de pantallas con dos dispositivos. Registrar colores/espaciados existentes; confirmar variante de build de pruebas.

**Pruebas:** ejecutar `ProfileAvatarTest`, `ProfilesAccountScreenTest`, `HomeScreenTest` y `PlayerScreenTest` como baseline, sin aceptar fallos nuevos. **Salida:** capturas y checklist aprobado, sin implementación funcional.

## Fase 1 — Fundamentos visuales y perfiles

**Objetivo:** inicial centrada de forma perceptible, avatares y foco coherentes en todas las pantallas de perfil.

**Archivos de producción previstos:** `app/src/main/java/com/tecnocable/go/presentation/screens/profiles/{ProfilesScreen.kt,ProfileManagementScreen.kt}` (`ProfileAvatar`, `ProfileCard`, `profileInitial`), `presentation/screens/account/AccountScreen.kt`, `presentation/screens/home/components/TvTopNavigation.kt` (solo avatar del perfil si aplica), `presentation/theme/{Theme.kt,Dimensions.kt}`.

**Secuencia de cambios pequeños:**

1. Añadir test que compare centro de bounds de inicial/avatar en selector y gestión; incluir nombre con espacio inicial, acento y sin nombre. La inicial debe seguir siendo una letra, no un emoji ni imagen personalizada.
2. Usar tamaño cuadrado consistente del avatar en selector, gestión y cuenta; centrar la caja, no estirarla con `height().fillMaxWidth()`. Mantener círculo o forma de avatar definida por la UI actual.
3. Ajustar métricas del texto (line-height/padding) solo si la medición demuestra desalineación óptica, sin offset arbitrario para una sola letra. Probar varias letras (`A`, `I`, `M`, `Á`).
4. Unificar grosor del borde cyan, foco, estados PIN y botones para selector/administración. No alterar verificación de PIN.

**Pruebas:** `ProfileAvatarTest.kt`, `ProfilesAccountScreenTest.kt`, `ProfileManagementScreenTest.kt`; capturas 720p/1080p; recorrido D-pad desde cada tarjeta, PIN y Back. **Aceptación:** letra visualmente centrada y no recortada; ningún perfil abre sin PIN cuando lo requiere; mismo foco en todas las vistas.

## Fase 2 — Catálogo, navegación y fichas de contenido

**Objetivo:** mejorar claridad y continuidad de Inicio, Películas, Series, Canales y Mi lista sin rehacer ViewModels ni rutas.

**Archivos previstos:** `app/src/main/java/com/tecnocable/go/presentation/screens/home/{HomeScreen.kt,HomeViewModel.kt}`, `presentation/screens/home/components/{ChannelPosterCard.kt,CenteredHorizontalPager.kt,ChannelArtGenerator.kt,TvTopNavigation.kt}`; pantallas de detalle/Mi lista solo después de localizar sus archivos reales en fase 0.

**Tareas:** jerarquía y espaciados de rails/hero; etiquetas de contenido y estados de carga/ausencia/error; foco recordado al volver de detalle/player; categoría Adultos al final, fuera del navbar; separar claramente tarjeta normal y tarjeta bloqueada; mantener tamaño de póster y canal estable durante carga. Revisar truncado de metadatos y contraste sobre arte. No duplicar estado de favoritos/Mi lista.

**Pruebas:** `HomeScreenTest.kt`, `HeroPreviewTest.kt`, pruebas de foco/Back y screenshots por pestaña; confirmar que perfiles KIDS/TEEN no ven Adultos y que cambiar perfil recarga datos del `profile_id` nuevo. **Aceptación:** ninguna categoría ni tarjeta cambia su permisos/orden por un ajuste visual; todos los elementos son alcanzables con D-pad.

## Fase 3 — Arte adulto seguro y difuminado

**Objetivo:** mostrar imagen borrosa para +18 sin exponer el arte original antes de autorización.

**Archivos previstos:** `backend/internal/admin/adapters/thumbnail/capture.go`, `backend/internal/admin/adapters/postgres/repository.go` (en especial `MarkThumbnailSuccess` y `UpdateArtworkURL`), `backend/internal/catalog/adapters/http/handler.go`, `app/src/main/java/com/tecnocable/go/presentation/screens/home/components/{ChannelPosterCard.kt,ChannelArtGenerator.kt}`. Usar el flujo existente de recaptura (`backend/internal/admin/application/service.go:RecaptureThumbnail`) para el canal de prueba.

**Tareas:**

1. Prueba de contrato: antes del grant, JSON no contiene URL de arte original ni preview/HLS; `locked_artwork_url` solo apunta a objeto generado y existente. Si falta, etiqueta neutra y placeholder.
2. Corregir, si se confirma, cualquier ruta administrativa que registre una URL difuminada antes de crear el objeto real. Al cambiar arte de un canal adulto, regenerar arte seguro; si falla, borrar/rechazar referencia bloqueada y mostrar neutral.
3. Ejecutar recaptura del canal adulto en entorno de prueba y verificar objeto MinIO, dimensiones/calidad de blur y ausencia de detalles reconocibles en 720p/1080p. **No** publicar la imagen original como paso intermedio.
4. En Compose, tarjeta con imagen devuelta por catálogo, candado/etiqueta legible y tratamiento de foco. Android no recibe la URL original antes del permiso; un efecto `blur` de Compose puede reforzar estética, pero no es la barrera de seguridad.

**Persistencia/contratos:** reutilizar `locked_artwork_url` y campos `is_locked`/`requires_adult_pin`; no migración ni endpoint nuevo previstos. **Pruebas:** `backend/internal/catalog/adapters/http/handler_test.go`, `backend/internal/admin/adapters/thumbnail/capture_test.go`, pruebas del repositorio admin y `RemoteChannelRepositoryAdultTest.kt`; inspección de red sin grant. **Aceptación:** el canal adulto existente muestra blur seguro si hay arte generado y neutral si no; nunca original antes del PIN; perfiles menores no reciben ni categoría ni URL.

## Fase 4 — Vista previa LIVE enfocada, contabilizada como pantalla

**Objetivo:** una sola preview de canal normal tras foco estable, con sesión real, heartbeat y liberación correcta.

**Archivos previstos:** `app/src/main/java/com/tecnocable/go/presentation/screens/home/{HomeScreen.kt,HomeViewModel.kt}`, `presentation/screens/home/components/{ChannelPosterCard.kt,CenteredHorizontalPager.kt,PreviewPlaybackPolicy.kt,PosterPreviewPlayer.kt}`, `data/remote/tv/RemotePlaybackRepository.kt`, `domain/usecase/RequestPlaybackUseCase.kt`, `presentation/screens/player/{PlayerScreen.kt,PlayerViewModel.kt,TvPlayerConfig.kt}` (`PreviewSlotManager`). Añadir componente/coordinador de preview solo si no cabe con el estado actual; no mezclar la sesión LIVE con el tráiler VOD directo.

**Máquina de estados mínima:** `IDLE → DWELL → AUTHORIZING → PLAYING → RELEASING → IDLE`, con `NO_CAPACITY` y `ERROR`. Una generación/ID de solicitud invalida respuestas tardías; toda sesión autorizada que llegue tarde se libera inmediatamente. Un solo player y lease LIVE por app; los tráilers VOD se pausan mientras haya preview LIVE.

**Reglas de foco:** después de ~1 segundo de foco estable y tarjeta visible, con perfil/canal vigentes y app `RESUMED`, solicitar `POST /v1/playbacks` con `profile_id` activo. No iniciar al pasar por una tarjeta, mover un rail o mostrar la pestaña. Reproducir solo la URL autorizada, inicialmente sin sonido y sin progreso/Continue Watching. `Heartbeat` con el intervalo devuelto por servidor. En pérdida de foco, tab, Back, app `STOP`, cambio de perfil o error de Media3: detener y `DELETE /v1/playbacks`; no esperar al TTL como limpieza normal. Al reanudar, esperar nuevo foco estable.

**Transición a pantalla completa:** con Enter, congelar foco, detener preview, solicitar liberación del lease y **esperar confirmación** antes de que `PlayerViewModel` pida una nueva sesión; así un plan de una pantalla no se rechaza por solapamiento. Si falla la liberación, no abrir otra sesión a ciegas: reintento acotado y estado claro; la alternativa de transferir el mismo lease requeriría contrato/estado más amplio y queda fuera del primer incremento. Si otra TV ocupa el único cupo, mantener imagen estática y mostrar aviso discreto, sin HLS directo.

**Servidor:** mantener validaciones existentes en `backend/internal/playback/application/service.go` y `backend/internal/playback/adapters/redis/leases.go`. No nuevo endpoint ni tabla. Las sesiones preview deben usar el mismo perfil/cuenta y límite Redis que pantalla completa. Si hay carrera real de liberación/adquisición en backend, reproducirla primero y ajustar solo ese caso con prueba.

**Pruebas primero:** unitarias de dwell/cancelación/respuesta tardía/perfil cambiado en `PreviewPlaybackPolicyTest.kt` y nueva prueba del coordinador si se crea; `RemotePlaybackRepositoryTest.kt` para create/heartbeat/delete; `backend/internal/playback/application/service_test.go` para `MaxConcurrentStreams=1`, rechazo de segundo stream y liberación; instrumentadas `HomeScreenTest.kt`/`PlayerScreenTest.kt` para D-pad y pantalla completa. Probar HLS normal, error 403, timeout, app a background, scroll rápido, dos dispositivos, perfiles distintos y canal adulto (nunca preview). **Aceptación:** como máximo una lease por TV, ningún stream sin lease, Enter funciona con cupo 1, y el cupo vuelve al salir.

## Fase 5 — Pulido de player y regresión completa

**Objetivo:** integrar el lenguaje visual en controles, estados y mensajes sin introducir fallos de reproducción.

**Archivos previstos:** `app/src/main/java/com/tecnocable/go/presentation/screens/player/{PlayerScreen.kt,PlayerViewModel.kt}` y sus componentes localizados en fase 0; tests `PlayerScreenTest.kt`, `PlayerControlsOverlayTest.kt`, `PlayerOptionsSheetTest.kt`. Go solo si las pruebas de lease/autorización detectan defecto.

**Tareas:** coherencia de botones/foco cyan y Back; overlays que no bloqueen D-pad ni tapen subtítulos/anuncios; indicadores de buffering/error legibles; restauración de foco tras opciones/episodios; revisar contraste/recorte a 720p/1080p. No cambiar codecs ni lógica de aspecto de canales sin reproducir y medir el defecto. Conservar Media3/ExoPlayer, HLS, VOD, heartbeat, anuncios y Continue Watching por perfil.

**Pruebas:** unitarias e instrumentadas indicadas; recorrido E2E en emulador y preferiblemente TV física con Adulto/KIDS, normal/adulto, cupo 1 y 2, entrada/salida repetida, app en background, cambio de perfil y cierre de sesión. Medir crashes, memoria, sesiones Redis huérfanas, tiempo hasta primer frame y ausencia de progreso creado por preview.

## Matriz de aceptación final

| Escenario | Resultado exigido |
|---|---|
| Avatar en selector, gestión y cuenta | Primera letra centrada, visible, proporción estable; PIN de perfil intacto. |
| Canal normal enfocado brevemente | No consume pantalla ni inicia stream antes del dwell. |
| Canal normal con foco sostenido | Inicia preview silenciada **solo** con `POST /v1/playbacks`; ocupa un cupo, mantiene heartbeat. |
| Plan de una pantalla, Enter desde preview | Lease anterior liberado antes de nuevo playback; pantalla completa abre o muestra error recuperable, nunca segundo stream oculto. |
| Mover foco/salir/cambiar perfil/cerrar app | Preview se detiene y libera lease; no queda imagen ni sesión del perfil anterior. |
| Dos TVs con cupo agotado | La segunda no recibe HLS por atajo; presenta tarjeta estática/mensaje. |
| Canal adulto en perfil Adulto | Categoría al final; blur seguro/candado o neutral; selección pide PIN; jamás autoplay por foco. |
| KIDS/TEEN | No reciben ni ven categoría/canales adultos; llamada directa a playback se rechaza. |
| PIN incorrecto/ausente | Sin permiso ni URL HLS adulta; sin poster original por catálogo público. |
| Películas, series y canales normales | D-pad, Media3, HLS, anuncios, heartbeat y Continue Watching se mantienen. |

## Riesgos y límites

- El canal adulto de la base local aún no tiene arte bloqueado generado. La recaptura puede fallar por fuente inaccesible: el fallback neutral es obligatorio y aceptable hasta generar un objeto seguro.
- `UpdateArtworkURL` parece asociar ruta de blur sin confirmar su existencia; verificarlo con prueba antes de corregirlo.
- La liberación de una preview puede sufrir timeout: evitar abrir otro playback con cupo 1 hasta confirmar o resolver el estado. Redis TTL solo es red de seguridad.
- Los tráilers VOD actuales usan preview directa y `PreviewSlotManager`; este plan contabiliza **preview LIVE** como pantalla. Si negocio exige contabilizar también tráilers, se requiere decisión y contrato propios, fuera de este alcance.
- El emulador puede producir artefactos de decodificación (pantalla verde/zoom) no atribuibles a UI; validar al menos un TV físico antes de concluir regresión Media3.
- No hay proveedor WhatsApp real ni API PHP de cliente disponible: el rediseño no altera esos flujos ni presupone envíos reales.

## Orden recomendado para la construcción

Fase 0 → Fase 1 → Fase 2 → Fase 3 → Fase 4 → Fase 5. Entregar cada fase con diff acotado, prueba específica primero y confirmación de criterios antes de seguir. La primera implementación debe ser el test visual y la corrección de avatares; la preview LIVE se aborda después de cerrar el contrato de seguridad del arte adulto y comprobar el conteo Redis.

## Estado de esta implementación (24-09-2026)

- Fase 1: avatares cuadrados en Cuenta y Administración; inicial centrada en navbar; rótulo Adolescente corregido. Pruebas de bounds y D-pad aprobadas.
- Fase 2: tarjeta de canal protegido con candado y mensajes de preview; se conserva el diseño existente de Inicio, Películas, Series y Mi lista. No se hizo un cambio visual masivo de esas pantallas.
- Fase 3: se corrigió el filtro FFmpeg que impedía generar arte difuminado. La API local de desarrollo se actualizó; el trabajador generó el `locked_artwork_url` del canal adulto observado y el JPEG seguro responde 200. Fallback neutral conservado.
- Fase 4: preview LIVE con dwell, sesión `/v1/playbacks`, heartbeat, liberación, límite de pantallas, manejo de respuestas tardías, timeout y errores Media3. Sin autoplay adulto ni progreso/Continue Watching.
- Fase 5: suites Go/Android unitarias e instrumentadas seleccionadas aprobadas. **Pendiente de verificar en TV con sesión de cliente:** navegación real hasta Canales, cupo de una pantalla con dos dispositivos, HLS en hardware físico y transición preview → player. El emulador quedó en login por QR y no se utilizaron credenciales de cliente para esta prueba.
