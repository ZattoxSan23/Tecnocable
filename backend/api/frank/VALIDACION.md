# Validación de integración — 15 de noviembre de 2026

## Actualización: identidad por servicio

Staging ya ejecuta la migración 000056 y la nueva imagen API `tecnocable-api:identity-20261115` (etiquetada también como `deploy-api:latest`). Antes del despliegue, la migración pasó con el migrador real en PostgreSQL 17 vacío y en una copia restaurada del staging existente. Las pruebas de integración con PostgreSQL pasaron: dos servicios con un DNI, usernames arbitrarios, aislamiento al suspender, idempotencia, bcrypt, sesiones, extras y conservación de cuentas antiguas. La prueba de heartbeat para suspensión también pasó.

Después del despliegue: `GET /health/ready` devolvió 200; la base llegó a versión 56 y conservó las cuatro cuentas previas. Una prueba HTTP creó dos servicios sintéticos con el mismo DNI, suspendió solo uno, comprobó el login del otro y reactivó el primero aunque se enviara un `expires_at` histórico. Ambos servicios sintéticos quedaron `CANCELLED`. El dump anterior está en `/home/sanmejia/identity-staging-before-56.dump` con permisos 600; la fuente e imagen anteriores están en `/home/sanmejia/identity-backend-before-56-20261115` y `deploy-api:before-identity-20261115`.

La reconciliación diaria y los reintentos deben implementarse en la cola/outbox del PHP de Frank. El backend no puede cortar un servicio si nunca recibe la suspensión. La comunicación de clientes reales requiere HTTPS o VPN segura.

## Historial anterior (migración 000055)

Desplegado en staging: `http://192.168.6.39:8088`.
Imagen API actual: `dea3bed24f14`. Migración aplicada: 000055 (versión de credenciales).
Solo se recreó el contenedor API; PostgreSQL, Redis y Nginx permanecieron activos.
Readiness después del despliegue: HTTP 200.

## Pruebas aprobadas

- Protección de sesiones desplegada: cambiar un hash con revisión mayor incrementa
  la versión de credenciales y revoca los refresh tokens en una sola transacción.
  Los access tokens anteriores fallan en su siguiente validación. El mismo hash
  exacto, un hash omitido o una revisión antigua no invalidan sesiones.
- Suite completa normal con PostgreSQL: `go test -count=1 -timeout 120s -p 2 ./...`,
  50 paquetes aprobados tras el cambio de seguridad; compilación de API aprobada.
- Regresiones nuevas: dos sesiones previas invalidadas, cambio durante login,
  cambio durante renovación, actualizaciones concurrentes fuera de orden y rollback
  del hash/revisión si falla la revocación. También se conserva la versión en las
  autorizaciones de dispositivos y se rechazan aprobaciones anteriores al cambio.
- Smoke real con bcrypt PHP: individual y lote revocan access/refresh (HTTP 401),
  la contraseña nueva permite login, la antigua falla y una revisión antigua no
  restaura acceso. Cuenta sintética TC-SECURITY-SMOKE quedó CANCELLED al finalizar.
- Configuración Nginx de producción: validación de sintaxis aprobada; prueba TLS
  aislada con certificado temporal de api.tecnocable.test dio readiness 200 y HTTP
  sin TLS para integración dio 426. Ese certificado no se instaló en staging.
  HTTPS público sigue pendiente de dominio/ruta y certificado válido.

- `go test -timeout 90s -p 2 ./...` sin TEST_DATABASE_URL: aprobado; las pruebas
  que exigen PostgreSQL se omiten en esta ejecución.
- Pruebas nuevas de customer sync con TEST_DATABASE_URL y esquemas aislados:
  altas, perfil principal único, credenciales PHP bcrypt, contraseña incorrecta,
  actualización de contraseña, preservación de contraseña al omitir hash,
  revisiones antiguas/repetidas, conflicto de identidad, suspensión, expiración,
  expiración de extras y resultados parciales por lote: aprobadas.
- Prueba de heartbeat para cliente suspendido/cancelado/vencido: aprobada.
- Compilación estática del API: aprobada. Se instaló ese binario en una imagen
  basada en el runtime anterior para evitar recompilar dependencias otra vez.
- Cliente adjunto ejecutado con PHP 8.3 y curl: sintaxis válida y alta HTTP 200.
- Login real con hash `$2y$` generado por PHP: HTTP 200, perfil Principal y 2 pantallas.
- Password incorrecta: 401. Firma incorrecta: 401. Revisión repetida: 204.
- Suspensión y expiración: login 403. Reactivación con extra: login 200, límite 3.
- Lote real mixto: HTTP 200 con resultados individuales 200 y 400.
- Estado final de cuenta sintética: ACTIVE, 2 pantallas, revisión 5.

Cuenta disponible para Frank:

```text
customer_ref: TC-FRANK-DEMO-001
dni: 99004001
contraseña de prueba: Prueba-Frank-2026!
siguiente revision para modificarla: 6
```

La clave HMAC se entrega aparte en `.env.local`, nunca en este documento.
No usar esta cuenta ni su contraseña como cuenta real de producción.

## Incidencias corregidas y verificación posterior

La ejecución inicial con TEST_DATABASE_URL detectó problemas de las pruebas.
Se corrigieron y se ejecutó de nuevo la suite normal con PostgreSQL habilitado:
`go test -count=1 -timeout 120s -p 2 ./...`, aprobada.

- `internal/auth/adapters/postgres`: el fixture ahora aplica la migración 000049
  que añade session_id. Pasaron el consumo concurrente de tokens y el rechazo
  de tokens vencidos, revocados y desconocidos.
- `internal/advertising/delivery`: la limpieza usa un contexto independiente con
  límite de 10 segundos y reporta fallos. También se verifica el error al configurar
  la conexión y se cierra el pool si falla la creación del esquema.
  Las ráfagas de 4.000/8.000 perfiles ahora requieren RUN_AD_LOAD_TESTS=1, como
  la prueba de carga mixta. Se mantiene una ráfaga automática de 100 perfiles.
  La suite normal de publicidad pasó tanto aislada como junto con todo el backend.
- La copia remota tenía pruebas de configuración antiguas que aún esperaban el
  proveedor php. Se sincronizaron con la versión local que espera synced;
  la ejecución general sin PostgreSQL pasó después de esta actualización.

El nuevo resultado cubre la suite normal con base de datos, no las pruebas con
build tags adicionales ni las cargas optativas. Durante el diagnóstico, una ráfaga
aislada de 4.000 perfiles pasó; la ejecución que incluía 8.000 alcanzó el límite de
45 segundos del comando. Esto no certifica capacidad de espectadores reproduciendo
video. Los cambios posteriores afectan solo a pruebas: no requieren reiniciar la API.

Log de verificación posterior: `/tmp/tecnocable-full-db-fixed.log`.

## Recuperación

Respaldo previo al cambio de credenciales:
`deploy-api:before-credential-version-20261115` y fuentes en
`/home/sanmejia/tecnocable-backups/before-credential-version-20261115.tgz`.
Dump privado de las tablas de autenticación en el mismo directorio, permisos 600.
No revertir a un binario que omita la versión de credenciales después de procesar
restablecimientos: podría volver a aceptar tokens revocados. Una recuperación
debe conservar esta validación o invalidar previamente los tokens de clientes.
Logs nuevos: `/tmp/tecnocable-security-full.log`,
`/tmp/tecnocable-security-migrate.log`, `/tmp/tecnocable-security-deploy.log`.

Respaldo histórico de la integración inicial: `deploy-api:before-frank-sync-20261115`.
Fuentes anteriores: `/home/sanmejia/tecnocable-backups/before-frank-sync-20261115.tgz`.
El test de configuración anterior también tiene copia separada en ese directorio.
Logs técnicos en servidor: `/tmp/tecnocable-php-tests.log`,
`/tmp/tecnocable-php-unit.log`, `/tmp/tecnocable-php-image.log`.
