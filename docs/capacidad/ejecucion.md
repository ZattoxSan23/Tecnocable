# Ejecución y lectura de métricas de capacidad

**Mejoras de backend desplegadas en staging (15 de noviembre de 2026):** el muestreo y archivado de audiencia ahora usa una transacción con un bloqueo consultivo de PostgreSQL; si otra réplica lo está ejecutando, la siguiente omite ese ciclo. Las tareas de retención de tráiler y audiencia tienen límites de 15 y 45 s, respectivamente. La limpieza de sesiones de tráiler y evaluaciones publicitarias procesa hasta 10.000 filas por ciclo para evitar borrados masivos. Se activaron métricas de memoria, goroutines y ciclos de GC de Go en el endpoint interno `/metrics`. La suite `go test ./...` pasó en una copia temporal del backend y una prueba de integración confirmó el comportamiento del bloqueo contra un esquema aislado en PostgreSQL de staging. Se respaldaron los cuatro archivos originales en `/home/sanmejia/tecnocable-backups/backend-capacity-before-20261115.tar` y se desplegó la imagen `sha256:4e6e23a334e4b48dc3ab0b55b572a7d8081a6cb440b9b0eb3cecc82df34b2e9d`. Durante el reinicio hubo una respuesta 502 transitoria; luego Nginx y la API respondieron `200`, y se observaron solicitudes reales de catálogo y reproducción correctas. Esto no certifica 1.000 espectadores simultáneos.

**Reproducción de espectadores en staging (15 de noviembre de 2026):** se prepararon perfiles sintéticos aislados y se ejecutaron corridas graduales de 5, 10 y 25 VUs con `scripts/load/control.k6.js`. Cada VU inició un playback, actualizó progreso y heartbeat, emitió audiencia como `PLAYING` y cerró la sesión; las de 10 y 25 VUs duraron 60 s, con rampa aleatoria de hasta 5 s. El generador k6 corrió en el mismo host con límites de 1 CPU y 512 MiB. A 10 VUs hubo 100 solicitudes, 0 errores y p95 de 8,82 ms. A 25 VUs hubo 250 solicitudes, 0 errores, p95 de 8,93 ms y una latencia máxima aislada de 521,95 ms; se detuvo el aumento en ese punto por cautela. Las comprobaciones de catálogo, creación de playback, progreso, heartbeat y audiencia pasaron. Tras la corrida, las 45 filas creadas por las tres corridas quedaron cerradas, no hubo sesiones activas y `/health/ready` respondió `200`; CPU y memoria de API/PostgreSQL regresaron a niveles bajos.

Esta prueba valida el plano de control de reproducción y no descargó segmentos MP4/HLS ni bytes del origen de video. No demuestra capacidad para 1 000 espectadores ni mide ancho de banda, CDN, buffering o rendimiento sostenido. k6 reportó iteraciones interrumpidas al terminar el executor de duración, aunque registró los checks y solicitudes anteriores; para repetirla conviene usar un executor de una iteración por VU.

## Ajustes del backend del 14 de noviembre de 2026

**Smoke test k6 en staging (15 de noviembre de 2026):** se descargó `grafana/k6:1.8.2` en el servidor y se ejecutó un generador temporal limitado a 1 CPU y 512 MiB. Escalones de 5, 10, 25, 50 y 100 VUs durante 30 s por escalón consultaron únicamente `GET /health/ready`; el mayor produjo 6 000 respuestas `200`, aproximadamente 198 solicitudes/s, p95 9,02 ms y cero errores. Después, `/health/ready` siguió en `200`; la API mostró 22,97 MiB de memoria y regresó prácticamente a reposo. El generador corrió en el mismo host, así que esto solo es un smoke test del endpoint de salud, **no** una prueba de espectadores ni una medición de capacidad sostenible. No se continuó a 500/1 000 VUs hasta disponer de fixtures de playback, porque cargar más el endpoint de salud no representaría sesiones de TV. El script reproducible está en [`scripts/load/readiness-smoke.k6.js`](../../scripts/load/readiness-smoke.k6.js).

**Despliegue de staging (15 de noviembre de 2026):** los cinco archivos modificados de `backend/internal/playback/` se copiaron al servidor `192.168.6.39` después de comparar ambos árboles; eran las únicas diferencias del backend. `docker compose -f compose.yaml -f compose.staging.yaml build api` terminó correctamente y `up -d --no-deps api` recreó solo `deploy-api-1`. La imagen anterior quedó etiquetada como `deploy-api:before-progress-20261115` y el respaldo de los cuatro archivos originales quedó en `/home/sanmejia/tecnocable-backups/backend-progress-before-20261115.tar`. La imagen activa y el contenedor coinciden (`sha256:6ae8551a97adb27244463fac0e06b2e375c14929eefe711ebcff6a70c542033b`). `/health/ready` devolvió `200` desde el servidor y desde la LAN tras el cambio; el registro de arranque no mostró errores. No se ejecutó una prueba de carga de 10 000 sesiones ni se modificó la base de datos durante el despliegue.

- El guardado de progreso de películas obtiene duración y clasificación en una sola consulta autorizada, en vez de consultar dos veces la misma película. Esto elimina una ida a PostgreSQL por guardado de película.
- El `UPSERT` de progreso rechaza escrituras con `updated_at` anterior al registro persistido. La calificación de vistas usa ahora una sola sentencia SQL atómica: solo cuenta la vista si el progreso se guardó y aún no existía la vista para ese perfil y película. Se añadió una prueba de integración con dos señales fuera de orden y el conteo idempotente.
- **Verificación realizada el 15 de noviembre de 2026:** Docker local no fue necesario. Se copió el backend actualizado a una carpeta temporal del servidor de staging (`192.168.6.39`) y se ejecutó `go test ./...` con la imagen `golang:1.27-alpine`: pasó. También pasó `TestProgressDoesNotRegressWhenWritesArriveOutOfOrder` contra el PostgreSQL de staging, usando un esquema temporal creado y eliminado por la prueba. `/health/ready` respondió `200` antes de la prueba. Los contenedores desplegados no se modificaron; esta verificación demuestra el código probado, no una nueva versión desplegada ni capacidad para 10 000 usuarios.

Estos ajustes reducen trabajo de la ruta caliente y corrigen una carrera, pero no certifican 10 000 usuarios simultáneos. Siguen faltando una prueba sostenida con infraestructura equivalente a producción, la integración del proveedor PHP y una ruta de entrega de VOD que no haga pasar todos los bytes por la API Go.

## Dependencia externa: API PHP

**T10 sigue pendiente.** Frank aún no ha entregado los endpoints ni el contrato oficial de la API PHP de Tecnocable para validar clientes y límites de pantallas. No hay base para definir rutas, respuestas, credenciales ni reglas de negocio de ese proveedor. `CUSTOMER_PROVIDER=php` continúa sin integración productiva; cualquier mock o fixture de autenticación se identifica y utiliza exclusivamente en pruebas. Cuando llegue la documentación, primero revisaremos el contrato y después implementaremos y validaremos el adaptador. Este bloqueo no detiene la distribución de video, observabilidad, pruebas de carga, PostgreSQL, Redis, Nginx ni la preparación de réplicas.

## Lo implementado en el entorno local

El proceso API expone `/metrics` en `METRICS_ADDR=:9090` **dentro de la red Docker**. Compose no publica ese puerto al host ni lo pasa por Nginx. Para revisar una muestra:

```bash
docker exec deploy-api-1 wget -qO- http://127.0.0.1:9090/metrics
```

La respuesta contiene contadores HTTP por **patrón de ruta** y estado, duración en buckets, solicitudes activas y estadísticas del pool pgx: conexiones ocupadas, libres, totales, máximo, adquisiciones cuando el pool estaba vacío y tiempo de espera acumulado. No usa IDs de clientes, rutas con UUID reales, tokens ni tickets como etiquetas.

`tcgo_http_duration_seconds_*` mide el tiempo **hasta terminar la respuesta**. Para SSE y descargas de video, puede medir minutos u horas de conexión: no se debe interpretar como latencia de una petición JSON. `tcgo_http_inflight{route="GET /v1/catalog/events"}` sirve para contar conexiones SSE abiertas. Para video hacen falta métricas del CDN/origen y de los reproductores, pendientes en T2/T4.

La configuración Nginx global en [`deploy/nginx/nginx-global.conf`](../../deploy/nginx/nginx-global.conf) sube el techo inicial de conexiones por worker y el límite de descriptores. **16384 no es una capacidad certificada**; requiere la prueba de 10 000 SSE y video definida en el [plan](../../tasks/plan.md). El ajuste se aplicó localmente y `nginx -t` pasó.

## Pruebas ya realizadas

- `go test ./...` desde `backend/`: pasó tras los cambios de métricas, Redis SSE y migrador.
- Prueba de integración Redis de dos instancias lógicas del broker: pasó con `TEST_REDIS_ADDR` contra Redis local.
- Pruebas de leases Redis: se reprodujo y corrigió un heartbeat que reactivaba un lease vencido; 64 adquisiciones concurrentes para un plan de dos pantallas dejaron exactamente dos leases. Ambas pruebas pasaron contra Redis local. Son pruebas funcionales, no mediciones de 10 000 sesiones.
- `docker compose -f deploy/compose.yaml config --quiet`: pasó.
- `docker compose` con el overlay de producción y valores de prueba para sus variables obligatorias: `config --quiet` pasó. Se verificó también `nginx -t` de su plantilla con un certificado temporal.
- `docker run --network deploy_default ... nginx -t` y `docker exec deploy-nginx-1 nginx -t`: pasaron.
- Contenedores locales API y Nginx reconstruidos; `GET /health/ready` respondió `200` y `/metrics` mostró la petición y el pool de PostgreSQL.
- El primer intento de Compose reveló que `admin/Dockerfile` no copiaba el CSS compartido; se corrigió y `docker compose build admin` pasó.
- `docker compose build migrate` y `docker compose run --rm --no-deps migrate` pasaron; la base local quedó en migración 51. La API local arranca con `MIGRATIONS_MODE=job` después de que el servicio `migrate` termina.
- Tras corregir los leases, se reconstruyó la API local; `/health/ready` por Nginx devolvió `200` y `/metrics` interno respondió. La suite Go completa pasó. `node --check` validó `control.k6.js` y `video-range.k6.js`; k6 aún no se ejecutó porque falta instalarlo y preparar fixtures/preproducción.

Al recrear la API, la configuración anterior de Nginx conservó temporalmente su IP y devolvió 502 aunque `/health/ready` directo respondía. Se sustituyó por un upstream con `server api:8080 resolve`, `zone` y DNS Docker, conforme a la [documentación de Nginx](https://nginx.org/en/docs/http/ngx_http_upstream_module.html). La configuración local y productiva pasó `nginx -t`; una recreación posterior de API respondió 200 sin recargar Nginx. Docker reutilizó la misma IP en esa prueba, así que aún falta comprobar un cambio de IP y dos réplicas. La base PostgreSQL del contenedor ahora solo expone el puerto dentro de Docker; el puerto 5432 del host ya lo ocupa otro PostgreSQL.

Comparación adicional de la prueba mixta aislada de 4 000 perfiles: con el pool predeterminado se observaron 13,40 s, p95 de primera fase 186 ms y 27 982 esperas de conexión; con `pool_max_conns=40` se observaron 12,42 s, p95 **214 ms** y 40 esperas. Son ejecuciones separadas, no una medición controlada suficiente para elegir el tamaño final. La desaparición de esperas del pool **no mejoró el p95**; hay que examinar trabajo SQL, locks y recursos de PostgreSQL antes de subir conexiones en producción.

Para comparar PostgreSQL antes y después de una corrida aislada, ejecutar [`postgres-snapshot.sql`](../../scripts/load/postgres-snapshot.sql) en la misma instancia y guardar ambas salidas. Contiene únicamente consultas de lectura a `pg_stat_database`, `pg_stat_wal`, actividad, locks y tablas críticas. Los contadores son acumulados: calcular sus diferencias entre capturas; una captura aislada no revela por sí sola p95, causa de locks ni throughput sostenido. La consulta pasó en el PostgreSQL local 17.11.

```bash
docker exec -i deploy-postgres-1 psql -U tecnocable -d tecnocable_go -v ON_ERROR_STOP=1 < scripts/load/postgres-snapshot.sql
```

## Próxima prueba representativa

Preparar una preproducción aislada con perfiles distintos y usar [`scripts/load/control.k6.js`](../../scripts/load/control.k6.js) para control API. Generar carga SSE y video por separado antes de combinar las tres. Guardar para cada corrida: revisión de código, hardware, configuración, bitrate, duración, número de VU, p95/p99 por ruta, errores, conexiones SSE, pool SQL, CPU, memoria, red, hit ratio de caché y buffering real por plataforma. La [evaluación inicial](../estimacion-capacidad-10000-usuarios.md) no basta para declarar 10 000 espectadores aptos.
