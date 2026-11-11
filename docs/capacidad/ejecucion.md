# Ejecución y lectura de métricas de capacidad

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
