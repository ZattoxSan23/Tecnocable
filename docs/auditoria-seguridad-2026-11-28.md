# Revisión de seguridad — 28 de noviembre de 2026

## Cambios realizados

| Área | Hallazgo | Corrección | Estado |
| --- | --- | --- | --- |
| Autenticación administrativa | Un token de acceso conservaba el rol anterior hasta vencer aunque se desactivara al administrador o cambiara su rol. | La capa `RequireAdmin` consulta el registro actual y rechaza cuentas inactivas o roles distintos. | Desplegado en staging el 29-11-2026. |
| Intentos de inicio de sesión | El límite de Go usaba la IP del contenedor Nginx; todos los usuarios compartían el mismo contador. El login administrativo carecía de límite. | Go limita por cuenta (10 intentos/10 minutos) y Nginx limita por IP (6 solicitudes/minuto con ráfaga de 10). | Desplegado en staging; prueba con 15 usuarios ficticios: 11 respuestas `401` y 4 `429`. |
| Caché de respuestas | Respuestas JSON de autenticación y administración podían quedar en cachés. | `Cache-Control: no-store` en esos adaptadores. | Desplegado y comprobado en staging. |
| Registro de acceso | Nginx registraba la URL y el Referer completos, que pueden contener códigos o tickets temporales. | El formato registra el path sin consulta y omite Referer. | Desplegado en staging. |
| Cabeceras | Faltaban cabeceras básicas de aislamiento en staging. | `nosniff`, denegación de marcos y política de Referer; producción recibe la misma política. | Staging desplegado y comprobado; producción pendiente. |
| Construcción Docker | Archivos `.env` creados en `backend` podían entrar al contexto de construcción. | Exclusión en `.dockerignore`. | Archivo copiado a staging; aplica al siguiente build. |

## Comprobaciones realizadas

- El proveedor sincronizado guarda `ACTIVE`, `SUSPENDED` y `CANCELLED`; el login y la verificación de tokens de cliente comprueban que el servicio siga activo. La protección depende de que el sistema de Frank envíe el estado actualizado.
- Las compilaciones de publicación de Android TV, webOS y Tizen exigen URL HTTPS; las variantes LAN admiten HTTP para pruebas.
- La app Android desactiva copias de seguridad y tráfico claro en su manifiesto principal. Los clientes TV cifran el token de renovación en almacenamiento local; el cliente administrador usa una cookie HttpOnly para renovación y `sessionStorage` para el token de acceso.
- La configuración de Nginx desplegada antes de los cambios recientes pasó `nginx -t`, devolvió `/health/ready` con HTTP 200 y dejó de registrar la consulta de una URL de prueba.

## Pendientes antes de afirmar que está listo para publicación

1. Verificar con dos IP distintas que los límites de login sean adecuados para hogares detrás de una misma IP pública. La prueba de staging confirmó `429` desde una IP.
2. Probar en la interfaz de los tres clientes el login, renovación y reproducción tras el despliegue. Las pruebas automáticas completas del backend y `go vet` pasaron en una copia aislada en el servidor.
3. Habilitar HTTPS con certificado válido en el dominio de publicación. El servidor staging accesible por `http://192.168.6.39:8088` transmite credenciales y sesiones sin cifrado de transporte.
4. Ejecutar auditoría de dependencias de Go, npm y Gradle y pruebas dinámicas de los paquetes finales. Esta sesión no las cubrió.
5. Confirmar con Frank que los eventos de suspensión/cancelación llegan al proveedor sincronizado y que los permisos de contenido audiovisual están documentados.

Despliegue de staging: se guardó copia de los archivos previos en `/home/sanmejia/tecnocable-security-rollback-20261129.tar.gz`; se reconstruyó solo `api`, se validó `nginx -t` antes de recargar y `/health/ready` devolvió `200`. No se modificaron datos de clientes ni el entorno de producción.

Esta revisión es una inspección dirigida de rutas sensibles y configuración. No equivale a una auditoría exhaustiva ni a una certificación de tienda.
