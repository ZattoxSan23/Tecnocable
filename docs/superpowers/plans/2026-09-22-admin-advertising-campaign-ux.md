# Campañas de anuncios: asistente dinámico y segmentación por episodio

> Alcance: hacer más clara y dinámica la administración de campañas. Conserva el modelo de campañas, MinIO, la API Go y el banner TV ya incorporados. No incluye anuncios de video, clics ni cambios al navbar de Android TV.

## Resumen

La pantalla de anuncios existe, pero hoy es un formulario compacto de una sola vista: pide un `ID o sección` manual, acepta una sola ubicación, muestra duraciones únicamente en segundos y no expone el horario semanal que ya soporta el backend. Esto vuelve fácil configurar una campaña que no coincide con ningún contenido.

Se reemplazará solo ese formulario por un asistente de cinco pasos, dentro de la misma página **Anuncios**:

1. Nombre y banner con prevalidación, vista previa y mensajes específicos.
2. Dónde aparece: Catálogo, Reproducción o ambos.
3. A qué contenido aplica: general, sección, canal, película, serie, temporada o episodio, mediante selectores legibles; nunca UUIDs en el flujo normal.
4. Cuándo y cuánto aparece: fechas, días, horas, duración e intervalo con unidades de segundos, minutos u horas.
5. Resumen visual, estado y guardado como borrador o publicación explícita.

También se añadirá una campaña de demostración segura: solo Dev/Staging, identificada como prueba, creada inicialmente como borrador y sin publicación automática.

## Estado comprobado

| Área | Estado actual | Consecuencia |
| --- | --- | --- |
| Formulario web | `Advertising` en `admin/src/main.tsx` usa un formulario de una línea con un único objetivo. | El administrador escribe IDs manualmente y no ve el efecto final antes de guardar. |
| Carga de imagen | `POST /v1/admin/ad-assets` acepta PNG/JPEG, máximo 5 MB, mínimo 1280×90 y ratio 10:1–16:1. | La web solo informa el error después de subir y no muestra vista previa. |
| Segmentación | El dominio y PostgreSQL ya distinguen `GLOBAL`, `SECTION`, `CHANNEL`, `MOVIE`, `SERIES`, `SEASON`, `EPISODE`. | La UI no usa esa capacidad correctamente. |
| Catálogo para selectores | Ya existen `GET /v1/admin/channels`, `/movies`, `/series`, `/series/{id}/seasons`, `/seasons/{id}/episodes`. | No se requieren endpoints nuevos para elegir serie, temporada o episodio. |
| Calendario | La campaña ya tiene fechas, zona horaria, días activos y una franja diaria. | La web solo expone inicio y fin; días y horas diarias quedan inutilizados. |
| Duración | Se guarda en segundos. Validación actual: visible 3–60 s; repetición 60–86 400 s. | No se pueden usar minutos/horas de forma entendible; una duración visible de más de 60 s sería rechazada. |
| Resolución TV | Home solicita anuncios por sección. Player envía únicamente `context_type` + `context_id`; para un episodio no comunica serie ni temporada. | Las campañas `EPISODE` sí pueden coincidir en playback; `SERIES` y `SEASON` no coinciden allí aunque se configuren en web. |
| Demostración | No hay campaña ni endpoint de ejemplo. | No existe una prueba visible y segura para validar el flujo en TV. |

## Experiencia final del administrador

### Página Anuncios

La cabecera mostrará tres contadores derivados en cliente: **Activas ahora**, **Borradores** y **Finalizadas**. Debajo se mantendrá la lista de campañas, con búsqueda por nombre y filtros por estado y ubicación. Cada fila mostrará:

- Miniatura del banner y nombre.
- Estado legible: `Borrador`, `Programada`, `Activa ahora`, `Finalizada` o `Pausada` (publicada desactivada).
- Dónde se muestra y el destino en texto, por ejemplo `Reproducción · La casa del dragón › T2 › E3`.
- Calendario humano: `Lun–Vie, 18:00–22:00 · 10 s cada 5 min`.
- Acciones: editar, duplicar, archivar. La duplicación crea un borrador para impedir una publicación accidental.

El botón primario será **Nueva campaña**. En Dev/Staging aparecerá además **Crear campaña de prueba** con etiqueta `SOLO PRUEBA`.

### Asistente de cinco pasos

Se reutilizarán las clases existentes `guided-steps`, `form-panel`, `form-grid`, `Field` y el patrón de estados accesibles del panel. No se introducirán librerías de formularios ni componentes de diseño externos.

#### 1. Banner

- Nombre de campaña y texto alternativo.
- Zona de arrastre y botón “Elegir imagen”; mantiene el `input[type=file]` accesible como alternativa.
- Prevalidación local antes de subir: PNG/JPEG, máximo 5 MB, ancho mínimo 1280, alto mínimo 90, y proporción entre 10:1 y 16:1. El servidor sigue siendo la autoridad final.
- Vista previa dentro de un marco 16:1 situado en el octavo inferior de una TV 16:9. El texto explica: “En TV ocupa el 12,5 % inferior; no recibe foco ni tapa los controles del reproductor”.
- Errores concretos junto al campo: formato, peso, ancho, alto, proporción o fallo de almacenamiento. No usar el mensaje genérico “No se pudo cargar”.
- Mientras se carga: indicador de progreso indeterminado, botón de guardado deshabilitado y preservación de la vista previa anterior hasta que la nueva carga finalice.

#### 2. Ubicación

Seleccionador por tarjetas con casilla, no un único `select`:

- **Catálogo**: banner en el octavo inferior de Inicio, Películas, Series, Canales o Mi lista.
- **Reproducción**: banner en el octavo inferior del reproductor cuando los controles están ocultos.
- Se pueden marcar ambos. Se serializa como `placements: ["CATALOG", "PLAYBACK"]`, que ya soportan dominio y PostgreSQL.

#### 3. Destino de la campaña

Primero se elige una opción visual:

- **General**: todos los contenidos compatibles con la ubicación elegida.
- **Sección**: Inicio, Películas, Series, Canales o Mi lista.
- **Canal**: buscador y selector de canales publicados/no publicados, mostrando nombre y categoría.
- **Película**: buscador y selector por título.
- **Serie completa**: buscador y selector de serie.
- **Temporada completa**: selector de serie y, después, selector de temporada.
- **Episodio específico**: selector encadenado de serie, temporada y episodio.

El orden para seleccionar un episodio será explícito y visible:

```
Serie:     [La casa del dragón                  v]
Temporada: [Temporada 2                         v]
Episodio:  [Episodio 3 · La muerte del heredero v]
Destino:   La casa del dragón › Temporada 2 › Episodio 3
```

Al cambiar serie se borran temporada y episodio; al cambiar temporada se borra episodio. Se reutilizará el patrón de contador de solicitudes de `SeriesAdmin` para ignorar respuestas tardías y no presentar temporadas de una serie anterior.

No se mostrará un campo UUID normal. Como alternativa de soporte se puede dejar una acción secundaria **Usar ID técnico** cerrada por defecto, solo para `SUPER_ADMIN`, con validación de UUID y una advertencia; no será necesaria para el flujo habitual.

Una campaña puede tener uno o más destinos gracias a `ad_campaign_targets`. El flujo inicial muestra un destino y un botón **Añadir otro destino**. Cada destino se representa como una ficha resumida eliminable. Las coincidencias siguen usando la precedencia ya implementada: episodio > canal/película > temporada > serie > sección > general.

#### 4. Calendario, horas y duración

Todos los valores siguen viajando y persistiendo en segundos/minutos UTC ya definidos por el contrato; las unidades son una capa de presentación, no duplican columnas.

- **Periodo de campaña**: “Empezar ahora” o fecha/hora de inicio; “Sin fecha de fin” o fecha/hora final. Etiqueta fija: `Hora de Perú (America/Lima, UTC−05:00)`.
- La conversión desde `datetime-local` construirá un RFC3339 con `-05:00`, sin depender de la zona horaria del navegador. Al editar, se formatea nuevamente para Lima.
- **Días**: `Todos los días` o selector Lun–Dom mediante botones con estado seleccionado. Se serializa en `active_days` con los valores `time.Weekday` ya usados por Go.
- **Horario diario**: `Todo el día` o inicio/fin `HH:mm`. El panel bloquea fin menor o igual al inicio con “El horario debe terminar el mismo día”. No se fingirá soporte de horarios que cruzan medianoche mientras el dominio actual exige `daily_end_minute > daily_start_minute`.
- **Tiempo visible**: número y unidad `segundos`, `minutos`, `horas`; atajos 10 s, 30 s, 1 min, 5 min, 15 min. Se normaliza a `display_seconds`.
- **Volver a mostrar cada**: número y unidad `segundos`, `minutos`, `horas`; atajos 1 min, 5 min, 15 min, 1 h, 24 h. Se normaliza a `repeat_after_seconds`.
- Un resumen reactivo explica el resultado: “Visible 1 min cada 15 min, de lunes a viernes entre 18:00 y 22:00”.
- Si el banner queda visible más de 60 segundos, se muestra una advertencia no bloqueante de experiencia TV: “Una duración larga puede ocultar contenido; revísala en TV”.

#### 5. Revisión y publicación

Un panel lateral/resumen final muestra banner, ubicación, destinatarios, calendario, duración y audiencia. El administrador puede volver a cualquier paso sin perder datos.

- **Guardar borrador** siempre está disponible cuando los datos son válidos.
- **Publicar campaña** exige una confirmación que resume exactamente cuándo y dónde saldrá.
- Una simulación local indica si la campaña aplicaría “ahora” para la zona Lima. Es informativa: la selección efectiva continúa siendo responsabilidad del backend mediante `GET /v1/ads/active`.
- Errores devueltos por API se asocian al paso y al campo correspondiente, además de anunciarse mediante `aria-live`.

## Campaña de prueba Dev/Staging

Se implementará como una ruta protegida por servidor, no como un simple botón oculto en React. Así nadie puede crear una demostración accidental en producción alterando el frontend.

1. Nueva bandera de configuración del backend: `TECNOCABLE_ADVERTISING_DEMO_ENABLED=false` por defecto. Solo se activa en Dev/Staging.
2. Nuevo `POST /v1/admin/ads/demo`, con `PermissionManageCatalog`; responde 404 cuando la bandera está apagada.
3. El handler genera un PNG horizontal neutral de 1920×135, lo guarda mediante el `assetStore` existente, registra el asset y crea `[PRUEBA] Banner de verificación TV` como **borrador** global de catálogo y reproducción, visible 10 s cada 5 min.
4. El asset y el nombre muestran claramente `PRUEBA · DEV/STAGING`; el endpoint nunca publica por sí mismo.
5. La web muestra el botón solo si un endpoint administrativo de capacidades indica que está habilitado. Para no introducir un endpoint de configuración genérico, `GET /v1/admin/ads` incluirá un campo de capacidad acotado: `{ "items": [...], "demo_enabled": true|false }`.
6. Después de crearla, el panel abre el borrador; el administrador el publica explícitamente y puede limitarlo, por ejemplo, a 30 minutos con el asistente.

## Cambios técnicos por fase

### Fase A — Contrato y validación legible

**Objetivo:** permitir unidades cómodas, destinos válidos y errores que la UI pueda explicar.

**Archivos a modificar**

- `backend/internal/advertising/application/service.go`
  - Sustituir el error genérico por un error tipado de validación con `field`, `code` y mensaje seguro para administrador.
  - Elevar `DisplaySeconds` de 60 a 3600; conservar `RepeatAfterSeconds` entre 60 y 86400.
  - Validar valores permitidos de ubicación, tipo de destino, sección, duplicados, fechas y horario.
  - Ampliar `AdminRepository` con una comprobación de existencia del contenido destino antes de guardar (`TargetExists` o equivalente); la implementación PostgreSQL consulta la tabla que corresponda al tipo.
- `backend/internal/advertising/adapters/postgres/repository.go`
  - Implementar la comprobación de destino y mantener la persistencia de múltiples objetivos.
- `backend/internal/advertising/adapters/http/handler.go`
  - Convertir el error tipado a `400 INVALID_CAMPAIGN` con `field`, `code` y mensaje preciso.
  - Extender la respuesta de listado con `demo_enabled` en la fase de prueba.
- `backend/migrations/000027_advertising_display_duration.sql`
  - Reemplazar el `CHECK` de `display_seconds` por `BETWEEN 3 AND 3600`.
- `backend/internal/advertising/application/service_test.go`
- `backend/internal/advertising/adapters/http/handler_test.go` o un nuevo test acotado de advertising HTTP.

**Verificación**

- 3 s, 60 s, 5 min y 1 h son válidos; 2 s y 3601 s fallan con el campo `display_seconds`.
- Destinos global/sección/contenido correctos se aceptan; UUID inexistente, sección desconocida y destino incompleto devuelven su causa específica.
- El contrato vigente de campañas existentes continúa deserializando sin cambios.

### Fase B — Selector guiado y carga de banner en React

**Objetivo:** eliminar entrada manual de IDs y reducir errores antes de llamar a API.

**Archivos a modificar**

- `admin/src/main.tsx`
  - Extraer solo el bloque `Advertising` y sus tipos a `admin/src/features/advertising/` para que el archivo principal no siga creciendo; no refactorizar los demás módulos del panel.
  - Reemplazar la implementación actual por `AdvertisingPage`, `CampaignWizard`, `CampaignTargetPicker`, `DurationInput`, `CampaignSchedule`, `CampaignSummary` y `CampaignList`.
  - Reutilizar `request`, `Field`, sesión y los endpoints de catálogo existentes.
- `admin/src/styles.css`
  - Añadir estilos limitados con prefijo `ad-` para las etapas, tarjetas seleccionables, drop zone, vista previa 16:1, fichas de destino, unidades, resumen y respuestas móviles.
- `admin/src/main.test.tsx` o `admin/src/features/advertising/*.test.tsx`
  - Añadir pruebas específicas de la campaña sin reescribir pruebas ajenas.

**Carga y selección**

- `GET /admin/channels`, `GET /admin/movies` y `GET /admin/series` cargan al abrir el tipo correspondiente; no se descargará el catálogo completo al entrar en Anuncios.
- `GET /admin/series/{series_id}/seasons` se carga solo después de elegir una serie.
- `GET /admin/seasons/{season_id}/episodes` se carga solo después de elegir una temporada.
- El filtrado de texto ocurre en memoria sobre el conjunto cargado y conserva nombre, temporada y número de episodio visibles.
- Las respuestas tardías se ignoran con el patrón de `selection.current.*Request` existente en `SeriesAdmin`.

**Verificación**

- Seleccionar una serie, cambiarla rápidamente y luego elegir temporada nunca conserva datos de la serie anterior.
- Elegir “Episodio” obliga a elegir serie, temporada y episodio; el JSON final contiene `{"type":"EPISODE","id":"…"}`.
- PNG/JPEG correctos muestran previsualización; formatos, tamaño y proporción incorrectos explican el motivo antes de subir.

### Fase C — Duración, calendario y lista administrable

**Objetivo:** hacer configuración horaria comprensible sin cambiar el almacenamiento existente.

**Archivos a modificar**

- `admin/src/features/advertising/CampaignSchedule.tsx`
  - Conversiones puras entre segundos y unidades, `HH:mm` y minutos, y `datetime-local` de Lima / RFC3339 `-05:00`.
- `admin/src/features/advertising/CampaignList.tsx`
  - Estado derivado, filtro, búsqueda, resumen legible, edición, duplicación y archivado confirmado.
- `admin/src/features/advertising/advertising.ts`
  - Tipos de DTO, validaciones de cliente y función compartida de serialización.
- `admin/src/features/advertising/*.test.tsx`
  - Pruebas de conversiones, límite de una hora, zona Lima, borrado de dependencias y textos de resumen.

**Verificación**

- `1.5 minutos` se guarda como 90 segundos; `2 horas` de repetición se guarda como 7200 segundos.
- La fecha configurada como 18:00 Lima se envía como RFC3339 `-05:00`, aunque el navegador use otra zona.
- Los días y la franja horaria son visibles en la campaña recargada.
- Un borrador no es seleccionado por `GET /v1/ads/active`.

### Fase D — Contexto completo en Android TV para serie, temporada y episodio

**Objetivo:** que el destino seleccionado en web coincida realmente durante reproducción.

**Archivos a modificar**

- `app/src/main/java/com/tecnocable/go/domain/model/BannerAd.kt`
  - Reemplazar el contexto de un solo `contentType/contentId` por campos opcionales por entidad: canal, película, serie, temporada y episodio.
- `app/src/main/java/com/tecnocable/go/presentation/screens/player/PlayerViewModel.kt`
  - Añadir `seasonId` a `PlayerContent` y propagar `Episode.seasonId` al abrir un episodio.
- `app/src/main/java/com/tecnocable/go/presentation/screens/player/PlayerScreen.kt`
  - Construir el contexto completo de playback: episodio + temporada + serie, o canal, o película.
- `app/src/main/java/com/tecnocable/go/data/remote/tv/TecnocableGoTvApi.kt`
- `app/src/main/java/com/tecnocable/go/data/remote/tv/TvRemoteDataSource.kt`
- `app/src/main/java/com/tecnocable/go/data/remote/tv/RemoteAdvertisingRepository.kt`
  - Transportar los identificadores explícitos sin cambiar la lógica de ciclo del banner.
- `backend/internal/advertising/adapters/http/handler.go`
  - Aceptar `channel_id`, `movie_id`, `series_id`, `season_id`, `episode_id` además del par legado `context_type/context_id` durante transición.
- `backend/api/openapi.yaml`
  - Documentar los parámetros nuevos y marcar la pareja antigua como compatible/transitoria.
- Tests Android remotos y tests HTTP de advertising.

**Compatibilidad**

- La pareja `context_type/context_id` se mantiene para clientes TV ya instalados.
- Para un episodio nuevo, el backend recibe los tres IDs y aplica la especificidad existente: episodio > temporada > serie.
- Para Home se conserva `section`; no se modifica la navegación, foco D-pad ni el layout 1/8 de pantalla.

**Verificación**

- Una campaña de serie aparece durante la reproducción de cualquier episodio de esa serie.
- Una campaña de temporada gana sobre la de serie para un episodio de esa temporada.
- Una campaña de episodio gana sobre ambas.
- Canal y película conservan su comportamiento actual.

### Fase E — Campaña de prueba controlada

**Objetivo:** ofrecer una prueba reproducible sin exponerla a producción ni publicarla por accidente.

**Archivos a modificar**

- `backend/internal/platform/config/config.go`
  - Leer `TECNOCABLE_ADVERTISING_DEMO_ENABLED`, con valor por defecto `false`.
- `backend/internal/advertising/application/service.go`
  - Caso de uso de creación de demostración, únicamente invocable cuando el flag está activo.
- `backend/internal/advertising/adapters/http/handler.go`
  - Handler `CreateDemo`, con permiso de catálogo y estado de borrador.
- `backend/cmd/api/main.go`
  - Registrar `POST /v1/admin/ads/demo` bajo autenticación/mutación administrativa.
- `backend/internal/advertising/..._test.go`
  - Probar 404 con bandera apagada, 403 sin permiso, creación de borrador con bandera encendida y no publicación automática.
- `admin/src/features/advertising/AdvertisingPage.tsx`
  - Mostrar el botón solo con `demo_enabled`; después de crear, abrir el borrador y mostrar el aviso `Campaña de prueba: revisa y publica manualmente`.
- Configuraciones Dev/Staging de despliegue, no Android ni React con valores duros.

**Verificación**

- Producción con flag apagado no lista botón ni permite crear campaña demo.
- Dev/Staging crea un asset horizontal de prueba y un borrador claramente etiquetado.
- La campaña demo no se devuelve a TVs hasta que un operador la publica de forma explícita.

## Contratos API

### Reutilizados sin cambios de ruta

- `POST /v1/admin/ad-assets`
- `GET|POST /v1/admin/ads`
- `PATCH|DELETE /v1/admin/ads/{ad_id}`
- `GET /v1/admin/channels`
- `GET /v1/admin/movies`
- `GET /v1/admin/series`
- `GET /v1/admin/series/{series_id}/seasons`
- `GET /v1/admin/seasons/{season_id}/episodes`
- `GET /v1/ads/active`

### Cambios mínimos de contrato

```json
// Error de validación administrable
{
  "error": {
    "code": "INVALID_CAMPAIGN",
    "field": "display_seconds",
    "reason": "OUT_OF_RANGE",
    "message": "El tiempo visible debe estar entre 3 segundos y 1 hora."
  }
}

// Listado de anuncios con capacidad explícita
{
  "items": [],
  "demo_enabled": false
}
```

```text
GET /v1/ads/active?placement=PLAYBACK
    &episode_id={id}&season_id={id}&series_id={id}
```

El formato actual `context_type/context_id` se acepta mientras haya clientes Android anteriores.

### Endpoint nuevo indispensable

```text
POST /v1/admin/ads/demo
```

Solo existe funcionalmente con `TECNOCABLE_ADVERTISING_DEMO_ENABLED=true`, requiere permiso de administración de catálogo y crea un borrador. No recibe datos arbitrarios ni permite publicar por omisión.

## Base de datos

Se conserva `ad_campaigns` y `ad_campaign_targets`. La única migración funcional propuesta es:

- `000027_advertising_display_duration.sql`: ampliar el `CHECK` de `display_seconds` a 3–3600.

No se crearán tablas de episodios, públicos, calendarios ni campañas adicionales. Los días, franja y destinos múltiples ya están representados en las tablas existentes.

## Pruebas de aceptación

### Go

- Servicio: validaciones detalladas, prioridad y especificidad.
- HTTP: errores con campo, pluralidad de ubicaciones/destinos, demo con flag apagado/encendido y parámetros de contexto nuevo + legado.
- PostgreSQL: persistencia y lectura de varios destinos, duración de una hora, existencia de contenido destino.

### React

- Selector `serie → temporada → episodio`, incluidos cambios rápidos y reinicio de selectores descendientes.
- Conversión de segundos/minutos/horas y textos humanos.
- Prevalidación de archivo y presentación de cada error de carga.
- Borrador, publicar tras confirmación, duplicar y estado derivado.
- Botón demo presente/ausente según `demo_enabled`.

### Android TV

- Petición de anuncio para episodio envía `episode_id`, `season_id` y `series_id`.
- Selección del backend prioriza episodio sobre temporada y serie.
- El banner mantiene su tamaño de 1/8 inferior, no toma foco D-pad y se oculta al abrir controles/scrubbing.
- Se conserva reproducción HLS/Media3, heartbeat y perfiles independientes.

### Manual end-to-end

1. En Dev/Staging, crear el borrador de prueba y confirmar que no aparece en TV.
2. Publicarlo para Catálogo y Reproducción con ventana de 30 minutos.
3. Abrir Inicio, Canales y una reproducción: aparece conforme a ubicación e intervalo configurados.
4. Crear una campaña para `Serie A > Temporada 2 > Episodio 3` y otra general.
5. Reproducir E3: gana la de episodio; reproducir E4 T2: gana la de temporada; reproducir T1: gana la de serie o general según configuración.
6. Cambiar a un perfil de menor madurez si la campaña tiene restricción: no debe aparecer si el perfil no cumple el nivel.
7. Dejar expirar el fin de campaña: deja de aparecer sin reiniciar la aplicación.

## Riesgos y controles

| Riesgo | Control |
| --- | --- |
| Publicar un banner inválido o deformado | Validación local explicativa y validación server existente como autoridad. |
| Campaña configurada para contenido inexistente | Selector en UI y comprobación de existencia en backend. |
| Cambio de serie produce temporada/episodio incorrectos | Restablecer descendientes e ignorar respuestas de solicitudes obsoletas. |
| Hora distinta entre máquina admin y backend | Etiqueta Lima y serialización RFC3339 `-05:00`. |
| Banner excesivamente invasivo | Tope de una hora, advertencia UX desde 60 s y prueba TV obligatoria. |
| Demo visible en producción | Doble protección: endpoint condicionado por configuración server y UI condicionada por capacidad devuelta por servidor. |
| Romper clientes TV existentes | Mantener parámetros `context_type/context_id` mientras se añade el contexto enriquecido. |
| Crecimiento de `main.tsx` | Extraer únicamente el módulo Advertising; no reestructurar el resto del panel. |

## Orden de ejecución recomendado

1. Fase A: límites y validaciones explícitas; primero las pruebas Go.
2. Fase B: asistente, previsualización y selector por contenido; pruebas React.
3. Fase C: calendario, unidades, lista y simulador local.
4. Fase D: contexto enriquecido de Android y compatibilidad API; pruebas Go + Kotlin.
5. Fase E: demo Dev/Staging y prueba end-to-end TV.

Cada fase se valida antes de comenzar la siguiente. La campaña de prueba se implementa al final porque depende de una creación y publicación de campaña ya seguras y comprensibles.
