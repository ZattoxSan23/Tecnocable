# Capacidad para 10 000 usuarios simultáneos: medición inicial

**Fecha:** 28 de octubre de 2026. **Estado:** evaluación inicial en la máquina local, no certificación de capacidad de producción.

## Respuesta corta

**Todavía no se puede afirmar que 10 000 personas puedan ver video simultáneamente.** La API pasó pruebas parciales de miles de señales de audiencia, pero no existe una prueba extremo a extremo de 10 000 cuentas, sesiones, autorizaciones, conexiones SSE y flujos de video. Además, con VOD preparado, los bytes del video pasan por Go y MinIO, una ruta que puede saturar la red y el servidor antes que las consultas JSON.

10 000 personas **registradas**, **con la app abierta** y **viendo video al mismo tiempo** son tres cargas diferentes. La última es la más exigente y debe dimensionarse por bitrate, origen/CDN, conexiones, solicitudes por segundo y base de datos.

## Entorno y pruebas realizadas

Máquina local observada: 16 CPU lógicas, 31 GiB RAM; Docker Compose con Go API, Nginx, PostgreSQL, Redis y MinIO. No es una especificación del futuro servidor. Las pruebas se hicieron contra servicios locales ya encendidos; la prueba SQL crea y elimina un esquema temporal propio. No se usaron videos reales ni 10 000 clientes TV.

| Prueba | Resultado observado | Qué demuestra | Qué no demuestra |
|---|---:|---|---|
| `GET /health/ready` vía Nginx, 300 solicitudes, 10 trabajadores | 3 910 req/s, 0 errores, p95 3,7 ms | Proxy, Go y verificación de PostgreSQL/Redis/MinIO responden a una llamada pequeña. | Catálogo, login, reproducción o tráfico de video. |
| Igual, 600 solicitudes, 40 trabajadores | 4 196 req/s, 0 errores, p95 14,7 ms | Respuesta breve concurrente. | Carga sostenida por horas. |
| Igual, 1 000 solicitudes, 100 trabajadores | 3 962 req/s, 0 errores, p95 27,2 ms | Respuesta breve concurrente. | 100 usuarios reales o 10 000 sesiones. |
| Prueba de integración `TestAudience8000ProfilesBurst` | 8 000 señales en 13,40 s, 597/s, p95 121 ms; pasó | Ruta de escritura de audiencia con 40 trabajadores y PostgreSQL real, en esquema aislado. | 8 000 reproducciones concurrentes; una señal por perfil no es un televisor mirando durante una hora. |
| `TestMixed4000ProfilesNeverOverbillsGoal400` | 4 000 perfiles, 600 elegibles, meta 400; 13,40 s, p95 de primera fase 186 ms; pasó | Escritura de audiencia + selección/autorización de publicidad bajo ráfaga. | Capacidad total de API/TV. Registró **27 982 esperas** del pool PostgreSQL y 5 min 19 s acumulados de espera entre operaciones concurrentes: señal de contención a investigar. |

La prueba de salud fue deliberadamente corta y de solo lectura. Los `req/s` son tasas observadas en esos lotes, **no** una cifra sostenible garantizada. Los p95 de integración corresponden a operaciones de esas pruebas, no a la latencia de `POST /v1/playbacks` en producción.

## Cálculo de carga para 10 000 espectadores activos

En el reproductor web compartido se guarda progreso cada **10 s**, se renueva la reproducción según el intervalo que devuelve la API (por defecto **30 s**) y se manda una señal de audiencia cada **30 s**. Android también guarda progreso aproximadamente cada 10 s de avance y usa el heartbeat configurado. A ritmo uniforme:

| Operación | Cálculo | Promedio aproximado |
|---|---:|---:|
| Guardar progreso | 10 000 / 10 s | **1 000 escrituras/s** |
| Heartbeat de reproducción | 10 000 / 30 s | **333 solicitudes/s** |
| Señal de audiencia | 10 000 / 30 s | **333 escrituras/s** |
| **Subtotal de la sesión activa** | Sin incluir catálogo, anuncios, login, imágenes, SSE ni video | **≈1 666 solicitudes/s** |

Son promedios: si todos abren la aplicación o reintentan a la vez, la ráfaga puede ser mucho mayor. Cada cliente con la pantalla de catálogo abierta puede mantener una conexión SSE; **10 000 pantallas pueden significar cerca de 10 000 conexiones SSE persistentes**, además de conexiones de video y solicitudes normales.

El tráfico de **video** domina si se sirve desde infraestructura propia:

| Bitrate medio supuesto por pantalla | Tráfico de salida con 10 000 espectadores | Datos transferidos en una hora |
|---|---:|---:|
| 3 Mbit/s | 30 Gbit/s | 13,5 TB |
| 5 Mbit/s | 50 Gbit/s | 22,5 TB |
| 8 Mbit/s | 80 Gbit/s | 36 TB |

Estos bitrates son **escenarios para calcular**, no mediciones de los archivos del proyecto. Son cifras decimales y no incluyen overhead de red, audio adicional, imágenes ni picos. A 5 Mbit/s, una salida de 1 Gbit/s solo alcanza teóricamente para unas 200 pantallas; una de 10 Gbit/s para unas 2 000, antes de descontar overhead y margen. Un «servidor decente» por sí solo no resuelve 50 Gbit/s de distribución.

Cuando el contenido es una fuente externa, la ruta de video puede ir del cliente a esa fuente; **hay que verificar contrato, límites y capacidad del proveedor**. Cuando se usa VOD preparado, [`vodstore/handler.go`](../backend/internal/platform/vodstore/handler.go) abre el objeto en MinIO y `http.ServeContent` lo transmite a través de Go y Nginx; esa ruta sí consume capacidad de salida y conexiones propias. La guía de [CloudFront para VOD/HLS](https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/on-demand-streaming-video.html) describe la entrega de medios desde un origen HTTP mediante CDN; usar un CDN o una arquitectura de distribución equivalente es una decisión de infraestructura que debe probarse con las restricciones de autorización de este proyecto.

## Riesgos concretos hallados en el código actual

1. **VOD privado atraviesa Go.** El código valida un ticket y una sesión viva, abre el objeto MinIO y transmite el MP4 desde el proceso API. Para 10 000 espectadores se debe medir esta ruta con archivos reales y decidir una entrega distribuida que conserve la autorización.
2. **Nginx usa `worker_connections 1024` en el contenedor local.** Cada conexión hacia un cliente y hacia el upstream consume recursos; las conexiones SSE son largas. No se ha validado que la configuración actual admita 10 000 SSE más 10 000 flujos de video. Se debe dimensionar `worker_connections`, límites de archivos, CPU y balanceadores con una prueba real.
3. **El aviso SSE usa un broker en memoria.** [`catalog/adapters/http/events.go`](../backend/internal/catalog/adapters/http/events.go) guarda suscriptores dentro de un proceso Go. Si se agregan varias réplicas API sin un bus compartido, un cambio de catálogo puede avisar solo a los clientes conectados a la réplica que recibió la mutación. Esto es una inferencia directa de la implementación actual.
4. **Pool y escrituras PostgreSQL.** La prueba mixta registró muchas esperas del pool. El tamaño del pool, índices, contención y conexiones de todas las réplicas deben ajustarse bajo carga representativa; subir el pool a ciegas también puede saturar PostgreSQL.
5. **Arranque productivo pendiente.** [`backend/cmd/api/main.go`](../backend/cmd/api/main.go) termina si `CUSTOMER_PROVIDER=php`, y [`deploy/compose.production.yaml`](../deploy/compose.production.yaml) exige ese proveedor. La configuración de producción descrita en el repositorio todavía no arranca tal como está.

## Qué prueba permitiría afirmar «aguanta 10 000»

Usar un **entorno de preproducción aislado** con tamaño de servidor, red, base, Redis, MinIO/origen y CDN previstos para producción; generar 10 000 cuentas y perfiles de prueba; instrumentar errores, p95/p99, CPU, RAM, conexiones, pool SQL, Redis, ancho de banda, inicios de video fallidos y buffering. Probar por separado y luego juntos:

1. 10 000 sesiones conectadas con SSE durante al menos 30–60 min.
2. Navegación y búsqueda con una mezcla realista de usuarios.
3. 10 000 reproducciones activas: autorización inicial, video real, heartbeats, progreso, audiencia, anuncios, pausa y salida.
4. Ráfagas de inicio/reconexión, un nodo caído y recuperación, con carga sostenida.

Definir antes criterios de aceptación, por ejemplo **menos de 1 % de errores API y p95 < 500 ms para las rutas de control**, además de una meta de tiempo de inicio y buffering de video. Estos son **objetivos propuestos**, no resultados medidos. La [documentación de k6 sobre umbrales](https://grafana.com/docs/k6/latest/using-k6/thresholds/) explica cómo expresar esos criterios; la [guía de pruebas grandes](https://grafana.com/docs/k6/latest/testing-guides/running-large-tests/) recuerda que el generador de carga también necesita recursos y puede falsear el resultado si se satura.

## Conclusión práctica

**Para 10 000 usuarios registrados:** el número por sí solo no plantea una carga simultánea específica. **Para 10 000 usuarios con la app abierta:** es plausible con dimensionamiento y pruebas de conexiones/SSE, pero no está verificado. **Para 10 000 reproducciones simultáneas:** la arquitectura actual no está certificada y el camino de VOD propio probablemente exigiría distribución de video fuera del único servidor API, además de probar y ajustar las rutas de datos. La decisión de compra del servidor debe venir **después** de medir bitrate real, mezcla de uso y capacidad del origen/CDN.

El [plan de escalado](../tasks/plan.md) convierte estos hallazgos en fases, criterios de aceptación y decisiones de arquitectura.
