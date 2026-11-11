# Contrato de audiencia v1 (2026-09-26)

Autenticación: Bearer cliente + acceso al perfil para escritura; Bearer administrador para lectura. Fechas UTC RFC3339; gráficas etiquetadas `America/Lima`. Todos los contadores representan perfiles, no personas físicas. Heartbeat recomendado cada 30 s; presencia vigente 90 s.

## Registro de reproducción

`POST /v1/playbacks` conserva su solicitud y respuesta. Tras creación exitosa, el backend registra `playback_id`, `customer_ref`, `profile_id`, `content_type` (`CHANNEL|MOVIE|EPISODE`) y `content_id` validados. El cliente nunca envía ID de contenido en telemetría. El registro de audiencia es oportunista: un fallo de telemetría no bloquea video. `DELETE /v1/playbacks/{playback_id}` cierra la presencia.

## Señal

`POST /v1/audience/events`, JSON máximo 8 KiB:
```json
{"profile_id":"uuid","session_id":"uuid","sequence":12,"elapsed_realtime_ms":321000,"state":"PLAYING","foreground":true,"section":"MOVIES"}
```
`session_id` debe ser `playback_id` para estados de reproducción; para navegación es un UUID generado por instalación/sesión. `sequence` comienza en 1 y crece estrictamente por sesión. `elapsed_realtime_ms` es reloj monotónico desde arranque del dispositivo; el servidor limita el delta al tiempo real transcurrido desde la señal anterior, a 90 s y al tiempo de presencia. Estados: `PLAYING|PAUSED|BUFFERING|BROWSING|STOPPED|BACKGROUND`. Sección opcional en reproducción (origen), obligatoria en navegación: `HOME|MOVIES|SERIES|CHANNELS|MY_LIST|SEARCH`. `foreground=false` implica que la señal no acredita tiempo. Se rechaza estado `PLAYING` sin reproducción registrada y vinculada al perfil/cuenta. Posición del video y seek no se aceptan como crédito.

`200 OK`:
```json
{"accepted":true,"duplicate":false,"server_time":"2026-09-26T20:00:30Z","watched_seconds":125.4,"session_watched_seconds":30.0,"continuous_playing_seconds":30.0,"session_state":"PLAYING","session_started_at":"2026-09-26T19:58:25Z","heartbeat_interval_seconds":30,"presence_ttl_seconds":90}
```
`watched_seconds`: reloj acumulativo persistente del perfil, unido entre dispositivos, máximo 1 s por segundo real. `session_watched_seconds`: reproducción válida de esta sesión desde su creación; puede exceder el incremento del reloj global si dos dispositivos del perfil coinciden. `continuous_playing_seconds`: tramo continuo PLAYING en primer plano; se reinicia al pausar, buffering, salir de primer plano o caducar la presencia. Publicidad usa este valor para la gracia de entrada. Duplicados/secuencias antiguas devuelven `accepted=false`, `duplicate=true`, sin crédito. Primera señal no acredita tiempo. `400 INVALID_REQUEST`, `403 PROFILE_FORBIDDEN`, `404 SESSION_NOT_FOUND` y `503 AUDIENCE_UNAVAILABLE` usan `{"error":{"code":"...","message":"..."}}`. El cliente continúa video y reintenta sin bloquearlo.

`audience_sessions` deja disponibles `session_id`, `customer_ref`, `profile_id`, `content_type`, `content_id`, `state`, `foreground`, `closed`, `updated_at`, `started_at`, `watched_seconds`, `continuous_playing_seconds`, `lease_expires_at` para publicidad. En Go, `audience/postgres.Repository.PlaybackContext(ctx,customerRef,profileID,playbackID)` devuelve ese contexto. Una sesión es apta para publicidad solo con PLAYING, foreground, closed=false, updated_at con antigüedad estrictamente menor a 90 s y lease de playback presente y estrictamente posterior a la hora actual; `PlaybackSession.FreshPlaying(now)` verifica estos criterios. El heartbeat de `/v1/playbacks/{id}/heartbeat` renueva la lease en audiencia. El módulo de anuncios aplica además su propia gracia, madurez y política. `audience_profile_clock(profile_id,customer_ref,watched_seconds,updated_at)` es el reloj acumulativo de franjas.

## Consultas administrativas

Todas: `GET /v1/admin/audience/{live|timeseries|sections|contents|insights|export.csv}`; scope: rol administrador válido conforme a `/v1/admin/*` (todos los roles administrativos actuales tienen lectura). No exponen IDs de cuenta, perfil ni sesión. Históricos aceptan `from` y `to` RFC3339 UTC, `to` exclusivo, hasta 31 días, no futuros; por defecto últimas 24 h. `timeseries` y `export.csv` aceptan `step=minute|hour|day` (por defecto hour). El tiempo visto usa cubos horarios; en `step=minute`, `watched_seconds`, `unique_profiles` y `starts` son `null` para no fabricar resolución. `quality.bucket_precision=hourly_aggregate` lo advierte. Concurrencia se muestrea una vez por minuto; minutos sin muestra permanecen ausentes y se reportan en calidad.

`live` → `{"as_of":"...","presence_ttl_seconds":90,"playing_profiles":12,"playing_accounts":10,"playing_sessions":13,"browsing_profiles":4,"paused_sessions":2,"buffering_sessions":1,"breakdown":[{"content_type":"CHANNEL","playing_profiles":5},{"content_type":"MOVIE","playing_profiles":4},{"content_type":"EPISODE","playing_profiles":3}],"quality":{"sampled_at":"...","processing_lag_seconds":0,"coverage":"observed_signals"}}`. El reparto elige una sesión principal por perfil, dando prioridad a reproducción; suma `playing_profiles`.

`timeseries` → `{"timezone":"America/Lima","from":"...","to":"...","step":"hour","unique_profiles":20,"points":[{"start":"...","end":"...","watched_seconds":3600.0,"unique_profiles":20,"starts":24,"observed_peak_profiles":6,"average_playing_profiles":3.5,"sample_count":59}],"quality":{"sample_seconds":3600,"sample_count":59,"expected_samples":60,"missing_samples":1,"unique_method":"distinct_across_range_not_sum_of_buckets","coverage":"partial_samples","bucket_precision":"hourly_aggregate"}}`. El pico es el máximo de muestras observadas por minuto, no un máximo instantáneo. La media usa solo muestras recibidas. Únicos del periodo se consultan aparte; nunca se suman por hora. Sin muestras, pico y media son `null`, no cero.

`sections` → `{"from":"...","to":"...","sections":[{"section":"HOME","navigation_seconds":100.0,"unique_profiles":4,"visits":5}],"quality":{"coverage":"observed_signals"}}`.

`contents` → `{"from":"...","to":"...","contents":[{"content_type":"MOVIE","content_id":"uuid","title":"...","watched_seconds":240.0,"unique_profiles":3,"starts":3}],"quality":{"attribution":"validated_playback_source","coverage":"observed_signals"}}`. Sin datos personales.

`insights` → `{"from":"...","to":"...","sample_profiles":20,"watched_seconds":3600.0,"peak":{"profiles":6,"at":"...","sample_seconds":60},"average_playing_profiles":3.5,"forecast":{"status":"insufficient_history","reason":"Se requieren al menos 4 semanas comparables"},"quality":{"coverage":"partial_samples","sample_count":59,"expected_samples":60,"missing_samples":1}}`. Para ventanas de hasta 24 h, `forecast` compara la misma franja horaria y día de Lima en las 8 semanas previas; exige ≥4 semanas con ≥80 % de muestras. Entonces devuelve `status=historical_range`, `sample_weeks` y `low/central/high_watched_seconds`. Para ventanas mayores devuelve insuficiencia. Es un rango descriptivo, no garantía de oportunidades publicitarias.

`export.csv`: `text/csv`, encabezado `start,end,watched_seconds,unique_profiles,starts,observed_peak_profiles,average_playing_profiles,sample_count`. Celdas sin medición quedan vacías.

# Contrato de publicidad transaccional

Cliente requiere Bearer y X-Profile-ID. Selección y autorización exigen permiso de entrada vigente; confirmación y cierre de oportunidades ya emitidas verifican directamente propiedad de cuenta/perfil para permitir conciliación tras vencer el PIN.

POST /v1/ads/opportunities {playback_id: UUID} -> {item:null|Opportunity,server_time}. Backend solo entrega tras contador válido3600s (config1/2/3/4h), gracia continua60s y sesión PLAYING reciente. Consultar después de audiencia heartbeat, nunca bloquear playback.

Opportunity: {id,order_id,campaign_id,state,expires_at,authorized_at?,confirmed_at?,finished_at?,display_seconds,image_url,alt_text,height_fraction}. Imagen relative /assets como BannerAd viejo, resolver mismo base URL.

Cargar imagen primero. POST /v1/ads/opportunities/{id}/authorize {} -> {item:Opportunity,server_time,start_before}. Mostrar solo si sigue jugando foreground sin controles y antes de start_before; autorizado_at es tiempo servidor. Si authorize falla/no red no mostrar. Catálogo conserva GET /ads/active; PLAYBACK antiguo se deshabilita.

Cuando imagen tenga>=50% visible por2segundos continuos de playback sin controles: POST /v1/ads/opportunities/{id}/confirm {visible_ms:2000,observed_at:RFC3339}. Calcular observed_at desde server_time de authorize más delta monotónico local, no reloj de pared del dispositivo. Persistir confirmación antes de enviarla para reintentos con mismo id; El cliente usa el tiempo del servidor al recibir la autorización como cota inferior para evidencia y suma el RTT completo como cota superior para comprobar vencimientos. Una impresión por id. Si se interrumpe una presentación iniciada, finalizarla; otra oportunidad requiere un nuevo ciclo. Banner dura display_seconds reales visibles como máximo30s. El servidor rechaza autorizaciones que pudieran terminar fuera de la hora o ventana de campaña/pedido. Persistir POST /.../{id}/finish {} al final/salida: después de confirm en la cola, puede enviarse luego de fallo transitorio con misma oportunidad; backend idempotente. finish de reserva sin authorize cancela cupo (imagenfalló/salió de pantalla). Una presentación autorizada se muestra una sola vez en app, no hacer bucle de repetición local. El servidor determina próxima.

Admin endpoints (Bearer admin):
- GET/PUT /v1/admin/ads/delivery-policy: {version,interval_seconds:3600|7200|10800|14400,entry_grace_seconds:30..300,enabled}. PUT solo SUPER_ADMIN; GET manage catalog.
- GET /v1/admin/ads/orders -> {items:Order[],as_of,timezone}; POST mismo URL, PATCH /{order_id} cuerpo Order. Campos: id, campaign_id,name,advertiser,mode:SHARE|IMPRESSIONS|REACH,goal(0 paraSHARE),status:DRAFT|ACTIVE|PAUSED|CANCELED,starts_at,ends_at,pace:ASAP|EVEN,per_profile_cap:0(sin extra cap)..100,price_minor,currency:PEN. Respuesta listado añade confirmed,reserved,uncertain,extra,impressions,reach,effective_status(SCHEDULED/CONFIRMING/EXPIRED/COMPLETED además estados). Save puede recibir computed campos por compat pero no confiar servidor en ellos. Campaña asociada debe tener PLAYBACK y display_seconds3..30.
- POST /v1/admin/ads/bookings {order_id,from,to,slots:1..4}, fechas en horas exactas UTC (Lima -05); rango<=31dias. Orden puede estar DRAFT, ACTIVE o PAUSED; reservar un borrador no lo activa. Se reserva additivamente capacidad disponible, 409 si insuficiente. DELETE mismo URL {order_id,from,to,slots:1} libera exactamente slots participaciones por hora, con error409 si no existen suficientes.
- GET /v1/admin/ads/inventory?from=&to= -> {items:[{hour,slot,order_id:null|uuid,name:null|string}],timezone}; 4 por hora incluso sinreservas.
- GET /v1/admin/ads/analytics?from=&to=&order_id=&advertiser= -> {from,to,as_of,timezone:"America/Lima",provisional:true,coverage:"observed_opportunities_only",hour_basis:"assignment_created_at",filters:{from,to,order_id,advertiser},unique_profiles,totals:{assigned,reserved,uncertain,impressions,billable_confirmed,extra,unique_profiles},points:[{hour,assigned,reserved,impressions,billable_confirmed,reach,extra,uncertain}]}. Advertiser es nombre exacto normalizado por espacios y mayúsculas. Hasta 31 días; fechas futuras explícitas se rechazan. Cada lectura es repeatable read; `as_of` es instante de lectura y no reconstrucción histórica. `created_at` es hora de asignación, aun si la evidencia llega después. `impressions` incluye todos los confirmados observados; `billable_confirmed` excluye extras y `extra` no se cobra. `unique_profiles` es DISTINCT global; `reach` horario no es sumable. La cobertura solo refleja oportunidades observadas, sin denominador de audiencia elegible. `format=csv` sigue disponible como consulta nueva; para coincidencia exacta de pantalla y CSV, exportar el JSON ya cargado.
- GET /v1/admin/ads/overview -> {as_of,timezone,orders_by_status:{ACTIVE,PAUSED,DRAFT,CANCELED,COMPLETED,SCHEDULED,EXPIRED,CONFIRMING},affected_active_orders}. Cuenta todas las órdenes en servidor; estados efectivos de ACTIVE siguen la misma prioridad del listado: vencida, futura, cuota llena, activa. `affected_active_orders` cuenta las ACTIVE efectivas que se pausarían ahora.
- GET/PUT /v1/admin/ads/business-settings -> {version,dayparts:[{id,name,start_hour,end_hour}],suggested_packages:[{name,mode,goal,price_minor,per_profile_cap,pace}],updated_at}. PUT requiere `expected_version`; versión obsoleta devuelve 409 VERSION_CONFLICT con `current`. GET permite CONTENT_MANAGER; PUT solo SUPER_ADMIN. Una franja puede cruzar medianoche (`end_hour<=start_hour`). Editar plantillas no cambia pedidos existentes.
- GET /v1/admin/ads/advertisers?q=&limit= -> {items:[name]}; búsqueda literal parcial, nombres distintos por espacios/case, máximo 25, sin reescribir nombres históricos. Capabilities incluye los límites de campos de plantillas y paquetes.
- GET /v1/admin/ads/uncertain -> {items:[{id,order_id,created_at,release_after}]}; POST /v1/admin/ads/uncertain/{opportunity_id}/release {} libera incierto después24h y mantiene evidencia tardía sinfacturar. SOLO SUPER_ADMIN, explicar consecuencia al usuario.

Error {error:{code,message}}. 409 AD_CONFLICT explica reserva/meta comprometida. Tiempo Lima en UI, UTC en transporte. Errores reales no inventar métricas demo. El frontend puede agrupar series horarios y mostrar ratio de metas sin prometerforecast si falta fuente. Estas rutas están registradas en la API.


## Confianza de medición

La confirmación usa evidencia de la aplicación autenticada, ligada a oportunidad y autorización única, con tiempos acotados y deduplicación. No constituye una prueba física de atención o de pantalla certificada. El servidor rechaza duraciones declaradas mayores que el banner o imposibles respecto de la autorización. Las exposiciones inciertas permanecen reservadas hasta conciliación; toda exposición tardía tras liberar cupo se registra sin cobro adicional.

## Operación del cliente

La cola `confirm` → `finish` se escribe de forma síncrona antes de devolver control al reproductor. El envío de red es posterior y puede cancelarse sin perder eventos. Reintenta con la cuenta/perfil de origen. Errores 400/404/410/422 quedan apartados con su estado HTTP (últimos 100 diagnósticos locales); no bloquean eventos válidos siguientes. Errores transitorios conservan la acción y el orden por oportunidad. La protección de pantalla del reproductor existente puede producir capturas negras; no es evidencia de fallo de reproducción.

El crédito de reproducción es conservador: exige PLAYING en ambos extremos del intervalo. Un cambio a pausa/buffering puede omitir la fracción desde el último heartbeat; nunca atribuye tiempo en pausa. La precisión temporal normal es de hasta un heartbeat de 30 s.

## Precisión de rangos y retención

Las consultas de consumo devuelven su rango efectivo: inicio redondeado hacia la hora anterior y fin hacia la siguiente, limitado al tiempo actual. La hora actual es provisional. La web compara periodos de horas completas; no compara el día parcial con un día entero.

El detalle deduplicable por perfil se conserva 90 días y la metadata de sesión 7 días. Los totales horarios globales, las muestras de concurrencia y los archivos anónimos de secciones/contenidos se conservan 24 meses. La limpieza migra detalle a agregados anónimos de forma atómica en lotes. Los periodos sin detalle suficiente devuelven únicos `null`, nunca cero ni una suma de únicos horarios. El reloj acumulativo del perfil y la evidencia de pedidos activos no se eliminan con esta limpieza.

`contents` incorpora `totals_by_type` con `content_type`, `watched_seconds`, `starts` y `unique_profiles`. Este reparto abarca todo el periodo, incluso si el ranking de títulos se limita a 100 resultados.

## Renovación de sesiones largas

`POST /v1/auth/refresh` recibe `{ "refresh_token": "token opaco" }` y devuelve `access_token`, `refresh_token` rotado y `expires_in_seconds`. Reutiliza el servicio que consume el token de renovación una sola vez y verifica que el cliente continúe activo. Un token inválido devuelve 401; un cliente inactivo 403; un fallo transitorio 503.

Android renueva ante 401 del mismo origen de API y reintenta una sola vez; solicitudes concurrentes comparten la renovación. Nunca envía el token de renovación a servidores de contenido ni sigue redirecciones de ese endpoint. Se mantiene la invalidación existente de permisos de perfil/parentales ligados al JWT anterior; una renovación no concede permisos de PIN.

Al vencer el permiso PIN durante reproducción, Android muestra de nuevo la entrada de PIN de perfil y reautoriza la reproducción conservando posición local y reloj de audiencia. Cancelar una lease propia solo exige Bearer del propietario; no concede acceso nuevo a contenido.


## Revisión comercial y búsqueda administrativa (2026-09-27)

### Edición y retiro de publicaciones (2026-10-03)

`POST /v1/admin/ads/orders/{order_id}/schedule/preview` recibe el mismo cuerpo del guardado sin `request_id` y devuelve `hours`, `conflicts`, `added_parts` y `released_parts` con el inventario actual. No cambia reservas. El guardado repite la validación dentro de una transacción.

`PUT /v1/admin/ads/orders/{order_id}/schedule` recibe `{ "order": <pedido completo>, "parts": 1, "exclusive": false, "preserve": false, "request_id": "uuid" }`. `order.allowed_hours` contiene las horas finales, ordenadas en UTC; `order.schedule_rule` guarda los días (domingo=0), franjas con fin exclusivo y excepciones locales de Perú. El servidor valida que la regla y las horas coincidan. `order.expected_version` protege contra ediciones concurrentes.

`parts` representa el **total final por hora**, incluyendo las reservas que ya pertenecen al pedido. El servidor conserva las propias, suma solo la diferencia y libera futuras retiradas en la misma transacción. Para conservar cantidades existentes se usa `preserve: true`, `parts: 0`, `exclusive: false`; `new_hour_parts` indica cuántas partes reservar en horas que aún no pertenecen a este pedido (cero al guardar solo los datos). Para exclusividad se usa `exclusive: true`, `parts: 0`. Una repetición de `request_id` con el mismo contenido devuelve el pedido confirmado. Un identificador reutilizado para otro contenido devuelve `IDEMPOTENCY_CONFLICT`.

Si falta capacidad, la API devuelve 409 `AD_CONFLICT` con `conflicts: [{hour,capacity_parts,free_parts,owned_parts,requested_parts}]`; el pedido y sus reservas siguen intactos. Las horas anteriores y la hora en curso conservan su evidencia. El cambio de partes afecta las siguientes horas completas. Las reservas del mismo material en otros pedidos cuentan como ajenas.

`GET /v1/admin/ads/orders/{order_id}/withdraw-preview` devuelve `{hours,parts,confirmed}` con el impacto futuro vigente. `POST /v1/admin/ads/orders/{order_id}/withdraw` recibe `{ "expected_version": 7 }`: retira el pedido del trabajo diario, cancela nuevas entregas y libera partes futuras, conservando apariciones y resultados. Repetir el retiro de un pedido ya retirado es seguro. La búsqueda de pedidos omite retirados por defecto; `GET /v1/admin/search/orders?withdrawn=true` permite consultar su historial.

- `POST /v1/admin/ads/orders/check`: recibe los campos editables de un pedido y devuelve `can_activate`, `blockers`, `warnings`, `campaign_name`, `policy`, `reserved_hours`, `reservations:[{hour,slots,compatible}]` y `as_of`. Requiere MANAGE_CATALOG. Es una consulta sin reserva ni activación; el servidor repite las comprobaciones dentro del bloqueo comercial al guardar ACTIVE.
- Activación: campaña publicada, duración de reproducción 3–30 segundos, ventana futura compatible; SHARE además requiere una reserva futura compatible. Pausar/cancelar continúa permitido para poder detener una venta cuya campaña quedó incompatible.
- Reserva: cada hora tiene cuatro participaciones. El resumen informa cuántas posee el pedido y el porcentaje aproximado; cuatro ofrecen exclusividad solo sobre oportunidades aptas.
- Campañas: los cambios que invalidan pedidos ACTIVE/PAUSED y el archivado con esos vínculos devuelven conflicto y el pedido afectado. No se recortan duraciones antiguas automáticamente.
- La frecuencia de reproducción deriva de delivery-policy por perfil, no de repeat_after_seconds. Este último mantiene la repetición propia del catálogo.
- Consultas nuevas paginadas: véase [admin-search.md](admin-search.md). Los contratos anteriores de lista y las rutas públicas TV permanecen disponibles.
- `GET /v1/admin/audience/contents` admite `q` (2–120 caracteres) y `content_type=MOVIE|EPISODE|CHANNEL`, además de fechas. Filtra antes del ranking máximo de 100; los totales por tipo siguen abarcando todo el rango. El informe guardado/exportado de audiencia conserva el alcance global indicado en la web.
