# Guía paso a paso para Frank

La guía completa para Frank, con conexión, JSON, firma, todas las operaciones y código PHP, está en [GUIA-COMPLETA-PARA-FRANK.md](frank/GUIA-COMPLETA-PARA-FRANK.md). El contrato técnico resumido está en [php-customer-service-webhook.md](php-customer-service-webhook.md).

1. Asignar un `customer_ref` inmutable y un `username` único a cada servicio. Varios servicios pueden compartir DNI.
2. Configurar `TECNOCABLE_API_BASE` y `PHP_SYNC_SECRET` en el servidor PHP. Usar HTTPS o VPN para clientes reales. La IP `192.168.6.39:8088` es staging en la LAN.
3. La migración 000056 y el backend actualizado ya están en staging. Verificar `GET /health/ready`; la raíz `/` puede responder `NOT_FOUND`.
4. Crear un cliente ficticio en `POST /v1/integrations/php/customer-service` y probar `POST /v1/auth/login` con `username`. Repetir la misma revisión debe dar 204.
5. Probar suspensión, reactivación, cambio de contraseña y pantallas adicionales. Cada cambio usa una revisión mayor y estado completo.
6. Importar el padrón en `POST /v1/integrations/php/customer-batch`, máximo 100 por lote. Revisar `results[i].status` para cada elemento.
7. Mantener cola persistente con reintentos y reconciliación diaria. Frank decide ACTIVE/SUSPENDED/CANCELLED; un pago mensual normal no exige enviar fecha de vencimiento.
