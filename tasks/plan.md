# Plan de escalado para 10 000 espectadores simultáneos

**Fecha:** 28 de octubre de 2026. **Estado:** plan para ejecutar por fases; todavía no es una certificación de capacidad. **Base:** [medición inicial](../docs/estimacion-capacidad-10000-usuarios.md) y código actual.

## 1. Decisión arquitectónica

**Recomendación:** conservar la API Go como **monolito modular** para autenticación, catálogo, perfiles, autorización de reproducción, progreso, audiencia y administración. No hay evidencia de que el límite de 10 000 espectadores venga de que esos módulos vivan en el mismo ejecutable. Se puede replicar horizontalmente si el estado compartido permanece en PostgreSQL/Redis y los avisos SSE dejan de depender solo de memoria local.

**Separar la entrega de video sí es prioritario.** Hoy el VOD privado entra por `GET /v1/vod/file`, Go valida un ticket/lease y transmite bytes desde MinIO con `http.ServeContent` ([código](../backend/internal/platform/vodstore/handler.go)). A 10 000 espectadores, un bitrate supuesto de 5 Mbit/s implica aproximadamente **50 Gbit/s** de salida y **22,5 TB/h**. La API debe seguir decidiendo *quién puede reproducir*; un servicio de distribución/CDN debe entregar *los bytes*. Esto requiere preservar la restricción de contenido privado, el límite de pantallas y una caducidad/revocación aceptable.

```mermaid
flowchart LR
  TV[Android / Tizen / webOS] --> LB[Balanceador HTTPS]
  LB --> API1[API Go réplica 1]
  LB --> API2[API Go réplica 2+]
  API1 & API2 --> PG[(PostgreSQL)]
  API1 & API2 --> R[(Redis: leases y aviso de catálogo)]
  TV -->|URL/cookie autorizado| CDN[CDN o entrega multimedia distribuida]
  CDN -->|fallo de caché| ORIGIN[(Origen privado de medios)]
  ADMIN[Panel admin] --> LB
```

El dibujo es un **objetivo propuesto**, no una topología ya desplegada. Un CDN comercial es una opción; un origen y capa de caché propios son otra si la operación y ancho de banda lo justifican. La [guía de CloudFront para contenido privado](https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/PrivateContent.html) y la [comparación oficial de URL y cookies firmadas](https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/private-content-choosing-signed-urls-cookies.html) orientan el prototipo. En HLS, una cookie puede cubrir múltiples segmentos, pero Samsung AVPlay, LG y Android deben demostrar que la envían correctamente; una URL firmada por objeto/segmento puede resultar más compatible. **La compatibilidad real decide el mecanismo.**

### Alternativas evaluadas

| Opción | Ventaja | Problema para este caso | Decisión |
|---|---|---|---|
| Mantener un solo Go/Nginx/MinIO y comprar una máquina mayor | Cambio mínimo | No elimina los 30–80 Gbit/s potenciales ni el punto único de fallo; `worker_connections 1024` y 10 000 SSE exigen ajuste | Solo sirve como etapa pequeña o prueba, no como respuesta final a 10 000 videos |
| Monolito Go replicado + entrega multimedia distribuida | Conserva contratos y reglas; escala API y video por separado | Requiere resolver sesiones compartidas, SSE, despliegue y firmas | **Camino recomendado** |
| Reescribir todo en microservicios/Kubernetes/otro lenguaje | Aislamiento por servicio posible | Coste y riesgo altos; no resuelve por sí mismo el ancho de banda ni PostgreSQL | **No planificar migración total sin un cuello medido** |

La frontera entre módulos Go puede mantenerse mediante `domain/`, `application/` y adaptadores. Extraer un módulo a otro proceso solo si una prueba demuestra necesidad de escalado, aislamiento de fallos o ritmo de despliegue independiente. En ese caso, definir propiedad de datos y contratos; no hacer que varios servicios escriban libremente las mismas tablas.

## 2. Objetivo, supuestos y criterios de salida

**Objetivo de capacidad:** 10 000 sesiones de reproducción activas durante al menos 60 minutos, con navegación, anuncios, progreso y heartbeats, sobre infraestructura de preproducción equivalente a la productiva. Aceptar aparte 10 000 pantallas navegando con SSE; no confundir con usuarios registrados.

**Carga base calculada:** 10 000/10 s ≈ **1 000** guardados de progreso/s; 10 000/30 s ≈ **333** heartbeats/s; 10 000/30 s ≈ **333** señales de audiencia/s. Más inicios, anuncios, catálogo, imágenes y video. Son promedios, no picos. En las pruebas, introducir aleatoriedad de inicio y también una ráfaga sincronizada de reconexión.

**Criterios provisionales de aceptación** (deben validarse con producto y operación antes de comprar infraestructura):

- API de control: error inesperado < **1 %**; p95 < **500 ms** y p99 < **1 s** por ruta crítica (`playbacks`, `heartbeat`, `progress`, catálogo), medidos bajo carga completa. Los 4xx esperados por falta de permiso se contabilizan aparte.
- Video: ≥ **99 %** de inicios autorizados completan la primera imagen en un límite acordado por plataforma; porcentaje de tiempo en buffering, reintentos y bitrate efectivo medidos en Android, Tizen y webOS. El umbral exacto de experiencia debe fijarse en la fase 0, no inventarse aquí.
- Sin sobrepasar el máximo de reproducciones por plan ni perder progreso confirmado. Cerrar/revocar una sesión debe impedir nuevos accesos al medio dentro de la ventana acordada de revocación.
- Tras caída de una réplica API o de un nodo de entrega, recuperación automática sin corrupción ni facturación/publicidad duplicada. Ensayo de 60 min sostenidos y ráfaga de reconexión de 10 000 clientes.
- Margen operativo: prueba de **12 000 sesiones** al final para no depender de operar exactamente en el límite. Es un objetivo de prueba propuesto, no un compromiso de producción.

La [documentación de k6 sobre umbrales](https://grafana.com/docs/k6/latest/using-k6/thresholds/) respalda el uso de criterios p95/error; la [guía para pruebas grandes](https://grafana.com/docs/k6/latest/testing-guides/running-large-tests/) advierte que el generador de carga puede ser también el cuello de botella.

## 3. Orden de ejecución y entregables

**Dependencia principal:** medir → validar compatibilidad/seguridad de entrega → sacar bytes de Go → replicar API y compartir eventos → ajustar datos → certificar. La integración PHP puede avanzarse en paralelo, pero es obligatoria antes del piloto productivo.

### Fase 0 — Datos de carga, límites y observabilidad

#### T1. Definir escenarios reales y contrato de capacidad

**Archivos:** crear `docs/capacidad/escenarios.md`; actualizar este plan con los umbrales confirmados. **Dependencias:** ninguna.

- [ ] Medir bitrate p50/p95 y formatos de una muestra de películas, episodios y canales; clasificar qué fuentes son externas, cuáles son VOD preparado y qué volumen puede distribuir cada proveedor.
- [ ] Especificar proporción Android/Tizen/webOS, VOD/en vivo, pantallas navegando, inicios por minuto, duración, anuncios, perfiles adultos y distribución geográfica.
- [ ] Confirmar con negocio la ventana máxima tolerable entre revocar una sesión y bloquear un nuevo acceso a segmentos/MP4; definir si la autorización inmediata por cada segmento es requisito duro.

**Verificación/salida:** un cuadro de escenarios bajo/nominal/pico y SLO firmados por producto/operaciones. Sin estos datos, cualquier tamaño de servidor es una conjetura.

#### T2. Instrumentar la ruta crítica

**Archivos probables:** `backend/cmd/api/main.go`, `backend/internal/platform/httpapi/`, `backend/internal/playback/adapters/http/`, `deploy/`; panel de métricas nuevo en `docs/capacidad/` o configuración de monitoreo. **Dependencias:** T1.

- [ ] Medir por ruta y código HTTP: tasa, p50/p95/p99, errores, tamaño de respuesta y solicitudes activas; no registrar tokens, tickets ni identificadores sensibles en métricas de alta cardinalidad.
- [ ] Exponer y graficar: conexiones SSE, leases Redis, pool pgx (`in_use`, `idle`, `wait_count`, `wait_duration`), CPU/RAM, latencia PostgreSQL/Redis/MinIO, tráfico de origen/CDN y éxitos/fallos de inicio de video.
- [ ] Añadir alertas para error/latencia, saturación de conexiones, vencimiento de leases, fallos de origen y picos de buffering.

**Verificación/salida:** un recorrido de prueba se correlaciona desde `POST /v1/playbacks` hasta progreso y entrega de video; dashboards distinguen cliente, API y medio.

#### T3. Crear una prueba de carga reproducible, aislada y con datos representativos

**Archivos:** crear `scripts/load/` (escenarios y datos sintéticos), `docs/capacidad/ejecucion.md`; adaptar semillas de prueba solo si hace falta. **Dependencias:** T1–T2.

- [ ] Generar cuentas/perfiles/contenido de prueba en una base **aislada**. Modelar login/renovación, catálogo, SSE, `POST /v1/playbacks`, heartbeat, progreso, audiencia, anuncios y cierre. Nunca cargar la base operativa ni compartir una sola cuenta para simular 10 000 personas.
- [ ] Separar generadores de **control API** y **video** para no confundir una máquina de carga saturada con el servidor; usar varios generadores si es necesario.
- [ ] Ejecutar escalones 500 → 2 000 → 5 000 → 10 000, luego 60 min sostenidos y ráfaga de reconexión. Guardar configuración, versión, percentiles, tasa y recursos de cada corrida.

**Verificación/salida:** cualquier desarrollador puede repetir la prueba y comparar dos versiones; los generadores conservan margen de CPU/red durante la medición. Primera comparación contra los resultados parciales de la [evaluación inicial](../docs/estimacion-capacidad-10000-usuarios.md).

**Puerta A:** no optimizar a ciegas. Identificar el primer cuello con perfiles, métricas y una ruta concreta. Si el video propio ya domina, pasar a la fase 1 antes de aumentar instancias API.

### Fase 1 — Entrega multimedia que escale

#### T4. Probar alternativas de autorización y reproducción en las tres plataformas

**Archivos probables:** prototipo en `backend/internal/platform/vodstore/`, `packages/tv-client/src/media/`, `tizen/src/media/`, `app/src/main/java/com/tecnocable/go/data/remote/tv/`; notas en `docs/capacidad/medio.md`. **Dependencias:** T1–T3.

- [ ] Probar MP4 con `Range`, HLS con segmentos, redirecciones, expiración y renovación en Media3, AVPlay y webOS. Comparar URL firmada, cookie firmada y autorización en borde para un origen privado.
- [ ] Verificar que dos usuarios autorizados descargan un objeto cacheable **sin crear una copia de caché por token**; confirmar que el origen no es accesible directamente y que una URL/cookie vencida se rechaza.
- [ ] Documentar qué pasa si se revoca el lease durante un MP4 largo: una firma corta detiene solicitudes nuevas, pero una conexión ya abierta puede continuar hasta cerrarse. Si el negocio exige revocación instantánea, diseñar mecanismo de cierre/borde y medir su coste.

**Verificación/salida:** matriz de compatibilidad con pruebas reales de los tres clientes, propiedad de autorización demostrada y decisión de entrega aprobada. No escoger CDN/cookies por conveniencia sin pasar esta matriz.

#### T5a. Implementar la emisión de credenciales de medio y la infraestructura de entrega

**Archivos probables:** `backend/internal/playback/application/service.go` (puerto de URL de medio), `backend/internal/platform/vodstore/` (adaptador de entrega), `deploy/` (origen/CDN), contrato en `backend/api/openapi.yaml`. **Dependencias:** T4.

- [ ] Mantener en Go las reglas actuales de cliente, perfil, PIN, contenido, límite de pantallas y lease. Tras autorizar, entregar credencial breve para el medio seleccionado; evitar que el token único de usuario cambie la clave de caché del objeto.
- [ ] Conservar `GET /v1/vod/file` como ruta de compatibilidad/desarrollo durante la migración y activar la nueva por configuración/porcentaje; registrar ambas rutas por separado.
- [ ] Bloquear acceso directo al origen; probar firmas inválidas, expiradas y revocadas, hit ratio de caché y fallo del origen con pruebas automatizadas de backend/infraestructura.

**Verificación/salida:** una reproducción autorizada recibe una credencial válida para el origen distribuido, una no autorizada no; los bytes no atraviesan Go. El contrato de `POST /v1/playbacks` mantiene los campos que ya consumen los clientes. **Rollback:** cambiar la ruta de entrega por bandera a la implementación anterior para una cohorte pequeña.

#### T5b. Adaptar los tres reproductores a la entrega distribuida

**Archivos probables:** `packages/tv-client/src/media/Player.tsx`, `tizen/src/media/AvPlayEngine.ts`, `app/src/main/java/com/tecnocable/go/presentation/screens/player/PlayerScreen.kt`, pruebas de cada cliente. **Dependencias:** T5a.

- [ ] Aplicar el mecanismo seleccionado en T4 sin duplicar reglas de negocio en clientes; renovar credencial de medio si expira durante una sesión larga.
- [ ] Probar reproducción, pausa, seek/Range, subtítulos, expiración, reintento y revocación en Android/Tizen/webOS.
- [ ] Comparar durante una cohorte pequeña la ruta anterior y la nueva: inicios correctos, buffering, fallos de autorización y bytes que llegan al servidor Go.

**Verificación/salida:** los tres clientes reproducen la misma prueba sin enviar video por Go; el máximo de pantallas y los permisos se conservan.

**Puerta B:** calcular coste por TB, distribución de bitrate y tasa de fallos del origen con tráfico realista antes de contratar capacidad de forma permanente.

### Fase 2 — API replicable y conexiones largas

#### T6. Compartir invalidaciones de catálogo entre réplicas

**Archivos probables:** `backend/internal/catalog/adapters/http/events.go`, adaptador nuevo `backend/internal/catalog/adapters/redis/` o equivalente, `backend/cmd/api/main.go`, pruebas de dos procesos. **Dependencias:** T2; se puede preparar mientras se hace T4.

- [ ] Publicar una invalidación común al mutar catálogo y que cada réplica despierte sus clientes SSE locales. Redis Pub/Sub es suficiente **solo como aviso efímero** si al reconectar el cliente vuelve a consultar el catálogo; no usarlo como registro durable de cambios. [Redis documenta su entrega at-most-once](https://redis.io/docs/latest/develop/pubsub/).
- [ ] Mantener la fuente de verdad en PostgreSQL; añadir versión/revalidación al reconectar para cubrir avisos perdidos. Considerar outbox en PostgreSQL si en el futuro un evento produce efectos obligatorios y no puede perderse.
- [ ] Abrir SSE en dos réplicas, publicar desde una y comprobar que clientes de ambas recargan el catálogo; probar caída/reconexión de Redis.

**Verificación/salida:** no se pierden cambios visibles por conectarse a otra réplica; las reglas de acceso por perfil siguen aplicándose al reconsultar. **Rollback:** una sola réplica mientras se corrige el bus, con alerta de degradación.

#### T7. Dimensionar entrada HTTP, SSE y límites del sistema operativo

**Archivos:** crear `deploy/nginx/nginx-global.conf` para el bloque `events`, ajustar `deploy/compose.yaml` para montarlo y `deploy/nginx/nginx.production.conf` para rutas/tiempos; documentar la prueba en `docs/capacidad/ejecucion.md`. **Dependencias:** T2–T3.

- [ ] Ajustar `worker_connections`, `worker_rlimit_nofile`/`ulimit`, backlog y timeouts medidos; la configuración local actual muestra **1024 conexiones por worker** en `/etc/nginx/nginx.conf`. `worker_connections` pertenece al bloque global `events`, **no** al archivo `conf.d` que hoy monta el repositorio. Nginx cuenta también conexiones hacia servidores proxy, según [su documentación](https://nginx.org/en/docs/ngx_core_module.html).
- [ ] Separar métricas de conexiones SSE, API normales y video; mantener buffering SSE desactivado y evitar que un límite de conexiones deje sin servicio al panel o API.
- [ ] Probar 10 000 SSE durante 60 min, reconexión masiva, una réplica caída y cierre limpio de conexiones.

**Verificación/salida:** 10 000 conexiones SSE más tráfico de control dentro de SLO, sin errores de descriptor, `502/503` ni crecimiento continuo de memoria. No fijar un número final de workers por extrapolación; medirlo en el hardware elegido.

#### T8. Replicar API y hacer despliegues sin cortar reproducción

**Archivos probables:** `deploy/compose.production.yaml` o nuevo manifiesto de producción, `deploy/nginx/nginx.production.conf`, `backend/cmd/api/main.go`, scripts de despliegue. **Dependencias:** T6–T7. El piloto productivo además depende de T10.

- [ ] Ejecutar al menos dos réplicas API detrás del balanceador con salud, drenaje y apagado gradual; comprobar que tokens, leases y progreso funcionan al cambiar de réplica sin afinidad de sesión.
- [ ] Hacer migraciones SQL **una vez por despliegue**, compatibles hacia delante/atrás; no dejar que varias réplicas compitan por migrar al mismo tiempo sin coordinación.
- [ ] Probar rolling deploy con 10 000 sesiones: ninguna sesión se duplica, se revoca indebidamente ni pierde su progreso confirmado.

**Verificación/salida:** en preproducción se puede retirar una réplica y mantener servicio dentro del SLO; con proveedor PHP real se repite antes del piloto. **Rollback:** imagen anterior compatible con la migración actual; no revertir una migración destructiva en caliente.

**Puerta C:** la topología replicada debe superar el mismo escenario de T3. Si la API sigue saturada, medir cuál módulo/ruta causa el límite antes de extraer servicios.

### Fase 3 — Datos y reglas de reproducción bajo carga

#### T9. Optimizar progreso, audiencia y publicidad con evidencia

**Archivos probables:** `backend/internal/playback/application/progress.go`, `backend/internal/playback/adapters/postgres/repository.go`, `backend/internal/audience/postgres/`, `backend/internal/advertising/delivery/`, migraciones SQL específicas. **Dependencias:** T2–T3.

- [ ] Medir tiempos de consulta, locks, WAL, p95/p99 y espera del pool con **≈1 000 guardados de progreso/s + 333 eventos de audiencia/s** y carga de anuncios. La prueba mixta previa registró **27 982 esperas del pool**; determinar si su causa es tamaño del pool, transacción/lock, índice o CPU/I/O de PostgreSQL.
- [ ] Aplicar solo el cambio justificado por la medida: índice, consulta, límite de pool, batch/coalescing por perfil, separación de escrituras calientes o cola. Mantener idempotencia y orden para que un progreso antiguo no reemplace uno nuevo y la publicidad no cobre dos veces.
- [ ] Repetir pruebas aisladas y carga mixta; comparar p95/p99, CPU, WAL, pool y exactitud de progreso/cobros.

**Verificación/salida:** tasas objetivo sostenidas y correctas, sin esperas crecientes ni pérdida de eventos. No «arreglar» la prueba elevando `max_connections`: [PostgreSQL explica el coste de demasiadas conexiones](https://wiki.postgresql.org/wiki/Number_Of_Database_Connections).

#### T10. Resolver el proveedor de clientes productivo

**Archivos probables:** `backend/internal/auth/adapters/customer/`, `backend/internal/auth/application/`, `backend/cmd/api/main.go`, `backend/internal/platform/config/`; pruebas de contrato con el sistema PHP. **Dependencias:** contrato de PHP y T2; obligatorio antes de T8/piloto.

- [ ] Implementar el adaptador PHP tras obtener contrato real: identidad, estado activo, plan y límite de pantallas, errores, timeout y política de fallos. No inventar respuestas de producción a partir del proveedor simulado.
- [ ] Probar credenciales, cliente inactivo, cambio de plan, caída/latencia PHP y renovación de sesión con el proveedor de preproducción.
- [ ] Confirmar que `CUSTOMER_PROVIDER=php` arranca y que el mismo usuario puede iniciar, reproducir y liberar en réplicas distintas.

**Verificación/salida:** `deploy/compose.production.yaml` inicia sin el error actual `PHP customer provider is required but not implemented yet`; prueba de contrato y carga de PHP incluida. **Rollback:** no activar producción si el proveedor no pasa; el modo simulado sigue solo para desarrollo.

#### T11. Proteger y observar la capacidad compartida

**Archivos probables:** `backend/internal/playback/adapters/redis/leases.go`, `backend/internal/auth/adapters/redis/`, `backend/internal/platform/httpapi/`, configuración Redis/PostgreSQL; pruebas de concurrencia. **Dependencias:** T2–T3, T9–T10.

- [ ] Probar 10 000 leases de clientes distintos, planes con varias pantallas, heartbeats simultáneos y expiración; verificar atomicidad y que el fallo de Redis no permita más reproducciones de las autorizadas.
- [ ] Definir límites por ruta/actor y una respuesta controlada bajo sobrecarga, sin bloquear usuarios legítimos por un límite global demasiado bajo. Medir memoria Redis, latencia y persistencia/recuperación.
- [ ] Probar comportamiento con PostgreSQL o Redis lento/caído y restaurado; registrar qué funciones se degradan y cuánto tardan en volver.
- [ ] Elegir topología de alta disponibilidad, copias y restauración para PostgreSQL/Redis según RPO/RTO acordados; ensayar una conmutación y una restauración. Dos réplicas API no eliminan el punto único de fallo de los almacenes.

**Verificación/salida:** no se supera el límite por plan ni hay crecimiento sin límite de estado temporal; las fallas producen errores controlados observables.

### Fase 4 — Certificación, piloto y expansión

#### T12. Ensayo completo de 10 000 y prueba de margen

**Archivos:** escenarios `scripts/load/`, informes versionados `docs/capacidad/resultados/`, configuración de preproducción. **Dependencias:** T5a–T11.

- [ ] Ejecutar 500 → 2 000 → 5 000 → 10 000 sesiones con mezcla de plataformas y contenido, 60 min a 10 000 y una prueba separada a 12 000 para margen.
- [ ] Incluir 10 000 SSE, HLS/MP4 reales, CDN/origen, panel operativo, publicidad, pausas, reconexiones y caída de una réplica. Validar también el coste de salida por TB.
- [ ] Publicar un informe de «apto / no apto» con p95/p99 por ruta, errores, inicio/buffering de video, hit ratio, ancho de banda, pool SQL, Redis, recursos y exactitud de límites/progreso. Si falla, volver al cuello medido y repetir; no extrapolar de `/health/ready`.

**Verificación/salida:** criterios de la sección 2 cumplidos en la infraestructura final y resultados reproducibles. Si una fuente externa aloja el video, incluir su autorización/capacidad contractual y medición del proveedor.

#### T13. Piloto gradual y operación

**Archivos:** `docs/capacidad/runbook.md`, alertas/despliegue de producción, banderas de entrega de medios. **Dependencias:** T12.

- [ ] Desplegar por cohortes pequeñas, observar SLO y coste; aumentar solo si la cohorte anterior se mantiene estable.
- [ ] Preparar procedimientos para origen/CDN degradado, Redis o PostgreSQL saturado, expiración de firmas, exceso de SSE y rollback de la ruta de medios.
- [ ] Repetir una prueba menor tras cambios de reproductor, consultas SQL, bitrate o proveedor de video; repetir la prueba completa antes de prometer una capacidad mayor.

**Verificación/salida:** métricas y alarmas operables, responsable de guardia, capacidad y coste actualizados según tráfico real.

## 4. Puertas de decisión para una migración mayor

Una extracción de servicios se **considera** solo si T3/T12 muestran que un módulo requiere escalado o aislamiento propio y optimizarlo dentro del monolito no alcanza. Ejemplos: procesamiento de medios consume CPU/I/O y desplaza peticiones de control; audiencia requiere un pipeline independiente de alto volumen; administración pesada afecta latencia de reproducción. Ya existe `cmd/media-analyzer` como proceso separado; se puede evolucionar esa frontera antes que dividir auth/catálogo/playback.

Para aprobar una extracción, exigir: métrica del cuello, propietario de datos, contrato/API o evento versionado, estrategia de consistencia, plan de migración y rollback, y prueba de que mejora p95/coste/disponibilidad. Mantener reglas de autorización en una fuente clara. Evitar duplicar lógica de permisos entre microservicios y clientes.

## 5. Riesgos y asuntos por decidir

| Riesgo/pregunta | Consecuencia | Resolución dentro del plan |
|---|---|---|
| Bitrate y mezcla de contenido desconocidos | Comprar red/caché insuficiente o de más | T1 y T4; medir catálogo real |
| Compatibilidad de cookies/redirecciones en AVPlay, webOS y Media3 | CDN privado elegido no reproduce en una plataforma | T4 antes de T5 |
| Revocación inmediata vs caché | Seguridad o coste excesivo | T1 define ventana; T4 prueba mecanismo |
| Fuente externa con límites no documentados | 10 000 viewers fallan aunque API esté sana | T1 y T12 incluyen proveedor |
| PostgreSQL/Redis como dependencia única | Réplicas API no bastan para disponibilidad | T9–T12 miden, prueban fallos y dimensionan |
| Coste de 13,5–36 TB/h en origen propio según bitrate supuesto | Crecimiento financieramente inviable | Puerta B calcula coste real de CDN/egreso |
| Reescritura total prematura | Retraso sin resolver bytes de video | Puerta de decisión de esta sección |

## 6. Secuencia compacta para dirección

1. **Medir el uso real y preparar pruebas repetibles.** La prueba anterior solo validó partes del backend.
2. **Sacar el video masivo del servidor Go** preservando autorización y compatibilidad en las tres TV.
3. **Hacer replicable la API**: SSE compartido, Nginx/conexiones ajustados, despliegue gradual y proveedor PHP funcional.
4. **Optimizar PostgreSQL/Redis donde los datos muestren saturación.**
5. **Certificar 10 000 sesiones durante 60 min** y pilotear por cohortes. La capacidad solo se declara tras pasar esa prueba.
