# Plan de correcciones para lanzar Tecnocable Go a producción

**Estado:** pendiente de ejecución. **Fecha:** 12 de noviembre de 2026. **Alcance:** API Go, panel admin, PostgreSQL, Redis, almacenamiento, proxy, medios y operación del primer lanzamiento. Este documento es una lista de trabajo y criterios de salida; no certifica el sistema actual.

## Bloqueo actual y orden

La API **no arranca** con la configuración productiva existente: `deploy/compose.production.yaml` fija `CUSTOMER_PROVIDER=php` y `backend/cmd/api/main.go` termina con `PHP customer provider is required but not implemented yet`. Corregir esto es la primera puerta. Las fases siguientes se pueden preparar en paralelo, pero el lanzamiento requiere completar todas las puertas P0.

| Orden | Prioridad | Entrega | Puerta de salida |
| --- | --- | --- | --- |
| 1 | P0 | Integración PHP de clientes y autenticación | La API inicia en modo `production` y el flujo real de cliente funciona |
| 2 | P0 | Configuración y secretos productivos | Ningún valor de desarrollo ni puerto interno expuesto |
| 3 | P0 | Dominio, TLS, medios y clientes TV | Activación y reproducción funcionan desde redes externas y equipos reales |
| 4 | P0 | Datos, migraciones, copias y reversión | Restauración ensayada y despliegue repetible |
| 5 | P0 | Verificación funcional y seguridad | Recorridos críticos aprobados en preproducción |
| 6 | P0 | Monitoreo y operación | Alertas, responsables y procedimientos activos |
| 7 | Condicional | Capacidad para la concurrencia contratada | Carga y video certificados para el objetivo acordado |

## 1. Integración de clientes PHP y arranque productivo

**Código:** `backend/cmd/api/main.go`, `backend/internal/auth/adapters/customer/`, `backend/internal/platform/config/config.go`, `backend/api/openapi.yaml`.

- [ ] Definir con el sistema PHP el contrato de consulta de cliente: identidad estable, estado de suscripción, plan, límites de pantallas, vigencia, errores, timeouts y autenticación entre servicios. Documentar ejemplos reales sin datos personales.
- [ ] Implementar el adaptador PHP del puerto de clientes y conectarlo al caso `CUSTOMER_PROVIDER=php` en `main.go`. Tratar explícitamente rechazo, cliente suspendido, respuesta inválida, caída y timeout; no aceptar acceso por error del proveedor.
- [ ] Dar al servicio PHP una URL accesible desde la red de contenedores, TLS válido y credenciales de servicio; no usar una IP de desarrollo ni un `localhost` ambiguo.
- [ ] Ejecutar el recorrido completo de activación, renovación, perfiles, autorización y revocación con PHP de preproducción.

**Aceptación:** `APP_ENV=production` inicia y `/health/ready` responde 200; clientes activos entran y suspendidos no; una caída del PHP no otorga acceso ni bloquea indefinidamente las solicitudes.

## 2. Configuración, secretos y superficie de red

**Archivos:** `deploy/compose.yaml`, `deploy/compose.production.yaml`, `deploy/.env.example`, `backend/internal/platform/config/config.go`.

- [ ] Crear una plantilla productiva sin secretos que enumere todas las variables obligatorias. Guardar los valores reales en un gestor de secretos o un archivo del servidor con permisos restringidos; no copiarlos al repositorio ni publicarlos en logs.
- [ ] Exigir secretos aleatorios y únicos para PostgreSQL, MinIO, firma de tokens, cifrado de fuentes y bootstrap admin. Rechazar valores conocidos de desarrollo como `change-me`, `tecnocable-development` y `tecnocable-admin`. Definir rotación y custodia de claves; preservar las claves de cifrado durante restauraciones.
- [ ] Revisar el Compose **combinado**: producción hereda `local-media` con puerto de host `8081`, montaje por defecto `/home/zattoxsan/Descargas`, `extra_hosts` de desarrollo y valores por defecto de servicios auxiliares. Retirar ese servicio si no se usa; si se usa, definir ruta real, permisos y acceso privado. Exponer públicamente solo 80/443.
- [ ] Propagar explícitamente `APP_ENV=production`, la URL de base de datos y el secreto de cifrado al `media-analyzer`; evitar que herede valores de desarrollo del Compose base. Revisar si necesita `DEV_PLAYBACK_SOURCE_ALIAS` y enlaces a `host-gateway`.
- [ ] Endurecer validación de configuración para que producción falle al inicio si falta un secreto, hay un valor inseguro, una URL pública usa HTTP o se habilita una función solo de desarrollo. Revisar CORS de Tizen/webOS y limitarlo a los orígenes necesarios.
- [ ] Definir el usuario administrador inicial y el procedimiento para cambiar su contraseña después del primer acceso; limitar quién puede alcanzar `/admin/`.

**Aceptación:** la configuración resuelta no publica 8080, 8081, 9000, 9001, 5432, 6379 ni 9090; todos los procesos arrancan con configuración productiva; los secretos no aparecen en repositorio ni registros.

## 3. Dominio, HTTPS, activos y reproducción

**Archivos:** `deploy/nginx/nginx.production.conf`, `deploy/tls/`, `deploy/compose.production.yaml`, configuración de clientes Android/Tizen/webOS.

- [ ] Asignar DNS estable al dominio de API/admin y configurar `TECNOCABLE_GO_HOST` y `DEVICE_AUTH_VERIFICATION_URL=https://.../activate`. Compilar cada cliente TV con la URL pública final.
- [ ] Instalar `fullchain.pem` y `privkey.pem` válidos en el servidor y automatizar renovación y recarga de Nginx; comprobar cadena TLS desde Android, LG y Samsung. La carpeta `deploy/tls` solo contiene `.gitkeep`.
- [ ] Definir URL pública HTTPS para imágenes y VOD (`ASSET_PUBLIC_BASE_URL`, `VOD_PUBLIC_BASE_URL` cuando corresponda); comprobar `Range`, `Content-Type`, CORS y caducidad de tickets en los reproductores reales.
- [ ] Elegir dónde vivirán los medios y cómo llegarán a las TV. Verificar que una fuente externa o privada no depende de IP LAN, ruta de escritorio o `local-media` expuesto al público. Confirmar derechos, disponibilidad y capacidad del origen.
- [ ] Revisar límites de subida, tiempos de espera y cabeceras de Nginx para cargas, SSE y video; ensayar reconexión tras reiniciar API/proxy.

**Aceptación:** activación, panel, imágenes y una película/episodio/canal representativos funcionan por HTTPS desde una red ajena a la LAN en los tres clientes objetivo.

## 4. Persistencia, migraciones, copias y reversión

**Archivos:** `deploy/compose.yaml`, `deploy/compose.production.yaml`, `backend/migrations/` y un manual operativo nuevo en `docs/`.

- [ ] Definir volúmenes persistentes y capacidad para PostgreSQL, Redis y MinIO; decidir ubicación, cifrado, crecimiento y quién administra el almacenamiento. Confirmar que los datos sobreviven a recreación de contenedores y reinicio del host.
- [ ] Programar copias verificables de PostgreSQL y objetos MinIO, con retención y copia fuera del servidor. Redis AOF no sustituye copias de los datos principales. Fijar RPO/RTO con el negocio.
- [ ] Ensayar restauración completa en un entorno aislado, incluyendo permisos, claves de cifrado, usuarios, medios, progreso y anuncios. Registrar tiempo real de recuperación.
- [ ] Aplicar migraciones con el servicio `migrate` antes de la API y hacer copia previa. Revisar cada migración no compatible con versiones anteriores; preparar despliegue por etapas cuando API y panel cambien contratos.
- [ ] Redactar un procedimiento de reversión que distinga imagen/versión de aplicación de reversión de esquema o datos. No ejecutar automáticamente migraciones `Down` sobre datos productivos sin un análisis específico.

**Aceptación:** instalación limpia y actualización desde una copia representativa terminan correctamente; una restauración ensayada cumple RPO/RTO; existe una versión anterior recuperable.

## 5. Preproducción, seguridad y recorridos críticos

- [ ] Crear una preproducción aislada con la misma topología, variables y versiones de producción, usando datos sintéticos y proveedor PHP de pruebas. Validar la configuración Compose combinada sin imprimir secretos.
- [ ] Ejecutar verificación de compilación, migraciones, salud, API y panel; comprobar permisos de administración, aislamiento de perfiles, PIN adulto, límites de pantallas, cierre/revocación, tickets de medios y ausencia de fugas de secretos en respuestas y logs.
- [ ] Recorrer en Android, Tizen y webOS: vinculación QR, login/renovación, catálogo, búsqueda, detalle, inicio de video, pausa/progreso, anuncios, SSE, reconexión y vencimiento de sesión.
- [ ] Revisar dependencias e imágenes fijadas, escanear vulnerabilidades, evaluar hallazgos aplicables y confirmar que TLS, firewall y cuentas de servicio están configurados. Registrar excepciones aceptadas con fecha y responsable.

**Aceptación:** ningún fallo crítico o alto sin resolver; evidencias de recorridos en las tres plataformas y de una actualización en preproducción.

## 6. Operación y observabilidad

- [ ] Añadir comprobaciones de salud de API, admin, Nginx y `media-analyzer` a la supervisión del servidor; distinguir proceso vivo de servicio preparado. Redis, PostgreSQL y MinIO ya tienen `healthcheck` en Compose.
- [ ] Recolectar métricas `/metrics` desde red interna; medir latencia/error por ruta, pool SQL, Redis, SSE, uso de CPU/RAM/disco, almacenamiento y fallos de reproducción. Definir alertas y un responsable de respuesta.
- [ ] Centralizar logs con retención y control de acceso. Evitar tokens, tickets, URLs firmadas, contraseñas y datos de clientes en logs; confirmar que los logs de Nginx no capturan credenciales de consulta en rutas sensibles.
- [ ] Documentar lanzamiento, diagnóstico, renovación TLS, rotación de secretos, restauración, reversión y respuesta a incidentes. Crear una ventana de lanzamiento con responsables y criterio para detener el despliegue.

**Aceptación:** un operador detecta una API caída, base llena, certificado próximo a vencer o reproducción fallida y puede ejecutar el procedimiento documentado.

## 7. Capacidad y escala según la meta comercial

Antes de prometer concurrencia, acordar usuarios simultáneos y bitrate. La [evaluación inicial](estimacion-capacidad-10000-usuarios.md) indica que **10 000 reproducciones simultáneas no están certificadas**; el [plan de escalado](../tasks/plan.md) cubre distribución de video, réplica de API y pruebas de carga. Para un piloto menor, medir igualmente la carga máxima acordada y dejar margen operativo.

- [ ] Medir sesiones, SSE, inicios de reproducción, anuncios, progreso, tráfico de video y percentiles bajo una carga que represente el lanzamiento.
- [ ] Si el objetivo es 10 000 espectadores simultáneos, completar las fases y criterios de `tasks/plan.md`, incluida la entrega de video distribuida y la prueba sostenida con clientes y medios representativos.
- [ ] No escalar API a varias réplicas hasta verificar que eventos SSE y demás estado en memoria se comparten correctamente entre ellas.

**Aceptación:** informe de capacidad reproducible para el volumen aprobado, con límites conocidos y acciones ante saturación.

## Secuencia de lanzamiento

1. Cerrar las puertas P0 en preproducción y registrar versión, configuración, resultados y responsables.
2. Tomar copia de datos, comprobar restaurabilidad y preparar versión anterior y procedimiento de reversión.
3. Desplegar migraciones, luego API/analizador, panel y proxy; verificar salud y recorridos con un grupo interno.
4. Abrir acceso gradual, vigilar errores, reproducción, recursos y datos; ampliar solo si se cumplen los umbrales acordados.
5. Si falla un criterio crítico, detener ampliación y ejecutar la reversión aplicable; preservar copia y registros para diagnóstico.

**Decisiones externas pendientes:** dominio, servidor y proveedor de almacenamiento, contrato PHP, certificados, origen de video, objetivo de concurrencia, RPO/RTO y responsables operativos. Se pueden implementar las correcciones de código y despliegue mientras se cierran esas decisiones.
