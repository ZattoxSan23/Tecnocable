# Despliegue seguro en staging: username por servicio

**Estado al 15 de noviembre de 2026:** la migración 000056 y la API están desplegadas en staging. Se probaron primero en PostgreSQL 17 aislado y luego sobre una copia restaurada de la base de staging. El despliegue de staging conserva un dump privado previo y la imagen anterior. No ejecutar en producción sin su propia validación, respaldo y transporte seguro.

1. Guardar copia de seguridad de la base de staging y comprobar que se puede restaurar. No editar `.env` ni secretos existentes.
2. En una copia aislada de PostgreSQL 17, ejecutar todas las migraciones con el contenedor `migrate` y correr las pruebas con `TEST_DATABASE_URL` apuntando exclusivamente a esa base. Las pruebas crean y eliminan esquemas temporales. Verificar `SELECT version_id FROM goose_db_version ORDER BY id DESC LIMIT 1` y que 000056 aparece aplicada.
3. Antes de migrar staging, revisar las referencias históricas reservadas:

   ```sql
   SELECT customer_ref, dni FROM local_customers
   WHERE customer_ref LIKE 'local-customer-%'
     AND customer_ref IN (SELECT customer_ref FROM customer_service_state);
   ```

   Esas referencias se tratan como cuentas locales y conservan su vencimiento. Si alguna fue creada por PHP, detener el despliegue y decidir su clasificación antes de migrar.

4. Revisar conflictos potenciales de usernames existentes: la migración asigna `username = dni` a cada cuenta anterior. Frank debe asignar usernames nuevos distintos de esos valores. Las cuentas anteriores mantienen su `customer_ref`, hash, perfiles, tokens y pantallas.
5. Construir las imágenes del código actualizado y ejecutar `migrate` en staging con los archivos `deploy/compose.yaml` y `deploy/compose.staging.yaml` y el `.env` de staging ya existente. Revisar logs y la versión de migración. Después reiniciar únicamente la API con la nueva imagen. No usar `down -v`.
6. Probar dos altas ficticias con el mismo DNI y usernames diferentes; verificar login por cada username, suspensión de una sola cuenta, reactivación, 204 por revisión repetida, vencimiento de extras y lote con resultado por elemento. Probar una cuenta local anterior por su username original (`dni`) y su vencimiento.
7. Confirmar `GET /health/ready`, errores 4xx/5xx, tiempo de respuesta y registros de `customer_service_sync_audit`. Hacer la primera importación real solo después de estas pruebas. Entregar a Frank el contrato [php-customer-service-webhook.md](../php-customer-service-webhook.md).

La migración cambia la clave primaria de `local_customers` de DNI a `customer_ref`, añade `username` único y `managed_by_php`, y permite `expires_at` nulo. No borra el vencimiento histórico existente. El rollback automático está bloqueado porque, tras crear varios servicios con un DNI, reconstruir la clave primaria anterior causaría pérdida o fusión de cuentas. Recuperar desde copia de seguridad o diseñar una migración de reversión específica tras auditar esos datos.
