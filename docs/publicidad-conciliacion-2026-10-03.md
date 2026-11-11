# Conciliación del horario de Vunnetfat

Fecha local: 3 de octubre de 2026, 19:30 (Perú).

Venta: `0fb0bd9c-de9e-40f6-a4ae-9f8ba80314b8` (`vunnet`, empresa `Vunnetfat`).

## Antes

El informe de solo lectura `backend/scripts/ad_schedule_audit.sql` encontró ocho partes operativas fuera del horario final: cuatro a las 16:00 y cuatro a las 17:00 del 3 de octubre. Ambas horas ya habían terminado y no tenían oportunidades `RESERVED` pendientes. No se detectaron horas futuras contratadas sin partes.

## Acción

Se ejecutó `backend/scripts/ad_schedule_reconcile.sql` solo para esta venta bajo el bloqueo comercial. Liberó las ocho filas obsoletas y registró `ORDER_SCHEDULE_RECONCILE` en `ad_commercial_audit`, asiento 55. No modificó oportunidades, apariciones ni confirmaciones.

## Después

La transacción terminó con `remaining_stale_parts = 0`. El informe de solo lectura devolvió cero reservas fuera de contrato y cero horas futuras contratadas sin reserva. La migración de visibilidad 48 estaba aplicada y la API y el panel locales respondían tras el despliegue.

Las horas pasadas de 18:00–19:00 no pueden recuperarse retroactivamente. Los resultados históricos permanecen en oportunidades y auditoría.
