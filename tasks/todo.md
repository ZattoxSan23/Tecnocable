# Seguimiento: escalado a 10 000 espectadores

Plan detallado: [plan.md](plan.md). Este checklist registra el trabajo pendiente; los criterios de aceptación y archivos están en cada tarea del plan.

**Avance del 28/10/2026:** ya existen métricas HTTP/pool, un escenario k6 de control, Redis Pub/Sub para SSE, límites iniciales de Nginx y migraciones separadas de las réplicas API. Las tareas T1–T13 siguen abiertas porque sus criterios completos incluyen datos reales, video distribuido y pruebas de capacidad en preproducción. [Evidencia y límites](../docs/capacidad/ejecucion.md).

**Continuación:** prueba k6 de MP4 con `Range` y captura SQL para comparar PostgreSQL antes/después de carga; corregida la reactivación de leases Redis vencidos y probado el límite de dos pantallas con 64 solicitudes concurrentes. Estas pruebas no cierran T3, T9 ni T11 por sí solas.

## Fase 0: medición

- [ ] T1 — Definir escenarios reales, bitrate, mezcla de uso y SLO.
- [ ] T2 — Instrumentar rutas API, pools, SSE y video.
- [ ] T3 — Crear carga reproducible y aislada de control API y video.
- [ ] Puerta A — Identificar primer cuello medido antes de optimizar.

## Fase 1: entrega multimedia

- [ ] T4 — Probar autorización y reproducción en Android, Samsung y LG.
- [ ] T5a — Emitir credenciales y preparar entrega de video fuera de Go.
- [ ] T5b — Adaptar y probar los tres reproductores con la entrega distribuida.
- [ ] Puerta B — Validar seguridad, compatibilidad, hit ratio y coste por TB.

## Fase 2: API replicable

- [ ] T6 — Compartir invalidaciones SSE entre réplicas y revalidar al reconectar.
- [ ] T7 — Dimensionar Nginx, descriptores y 10 000 conexiones SSE.
- [ ] T8 — Replicar API y probar despliegues sin cortar reproducción.
- [ ] Puerta C — Repetir carga y decidir sobre módulos solo con evidencia.

## Fase 3: datos y producción

- [ ] T9 — Medir y optimizar escrituras/pool PostgreSQL y publicidad.
- [ ] T10 — Implementar y probar el proveedor PHP productivo.
  **Bloqueado por dependencia externa (Frank, 28/10/2026):** esperamos los endpoints y el contrato oficial de la API PHP de Tecnocable para validar clientes y límites de pantallas. No se implementará una integración productiva supuesta ni se dará T10 por terminada. Al recibir la documentación, revisar el contrato antes de implementar y validar. Las pruebas de autenticación independientes usarán solo mocks o fixtures identificados como pruebas.
- [ ] T11 — Probar leases Redis, sobrecarga y fallos de dependencias.

## Fase 4: certificación

- [ ] T12 — Ensayar 10 000 sesiones durante 60 min y margen a 12 000.
- [ ] T13 — Piloto gradual, alertas, runbook y operación.
- [ ] Puerta final — Publicar resultado apto/no apto con evidencia reproducible.
