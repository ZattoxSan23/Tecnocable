# Reprogramación de anuncios y reporte en vivo: plan de corrección

> **Ejecución:** implementar por fases en una base aislada antes de actualizar el panel local. No cambiar manualmente las ventas existentes durante el diagnóstico. Este plan reemplaza la propuesta de conservar en el inventario activo las reservas de horas anteriores cuando se edita una publicación.

**Objetivo:** al editar días, fechas u horas de una publicidad, trasladar sus participaciones al horario nuevo en un único guardado; presentar con precisión si está lista, si hay una presentación observada y cuántas apariciones se confirmaron.

**Arquitectura:** Go calcula un plan final de horas y participaciones y lo aplica en una transacción bajo el bloqueo comercial existente. PostgreSQL conserva oportunidades y auditoría, mientras `ad_inventory_slots` representa únicamente la asignación operativa vigente. El panel usa la misma vista previa para guardar y para explicar el cambio. El reporte separa reservas, autorizaciones, visibilidad observada y confirmaciones.

**Tecnologías:** Go, pgx, PostgreSQL, React, TypeScript, Vitest, cliente Android TV y Compose.

## Hallazgos comprobados

La venta `vunnet` (`Vunnetfat`) reservó cuatro partes a las 16:00 y 17:00 del 3 de octubre. Se cambió a 18:00–20:00 a las 18:34. El registro final quedó con 16:00 = 4/4, 17:00 = 4/4, 18:00 = 0/4 y 19:00 = 4/4. El servidor usa como límite la siguiente hora completa, así que no cambió las partes de 16:00, 17:00 ni de la hora en curso. El diagnóstico `Sin capacidad` describe la hora actual sin partes, pero omite que la siguiente sí tiene 4/4.

En `admin/src/components/AdSaleWizard.tsx`, `persist()` envía `preserve: true, new_hour_parts: 0` para una venta `SHARE` existente. Ese guardado modifica las horas permitidas sin reservar automáticamente horas nuevas. La acción separada de reservar sí envía `new_hour_parts`. Por eso el flujo de edición no cumple la expectativa de que guardar mueva lo contratado.

### Pruebas ejecutadas en PostgreSQL aislado

| Caso probado | Resultado actual | Resolución del plan |
| --- | --- | --- |
| Mover dos horas futuras de A a B | A queda en 0/4 y B en 4/4. | Conservar la transacción y usarla también al pulsar Guardar edición. |
| Añadir otro día | Las horas originales y las nuevas quedan en 4/4 cuando se envía cantidad explícita. | Inferir o pedir la cantidad de las horas añadidas antes de guardar. |
| Quitar el primer día | Sus horas futuras pasan a 0/4; el día restante conserva 4/4. | Mostrar la liberación en la vista previa y en el reporte. |
| Mover con una hora solapada | La hora común conserva 4/4; la antigua se libera y la nueva recibe 4/4. | Conservar las partes propias sin recomprarlas. |
| Mover dos veces | Cada movimiento futuro libera el horario anterior y reserva el nuevo. | Mantener idempotencia y versión en cada guardado. |
| Cambiar cuando la nueva primera hora ya empezó | Las horas anteriores quedan 4/4, la hora iniciada queda 0/4 y la siguiente obtiene 4/4. | Aplicar el cambio vigente al resto de la hora si es seguro; explicar que no cubre el tiempo transcurrido. |
| Guardar solo con `new_hour_parts: 0` | La nueva hora queda sin partes. | Eliminar ese valor por defecto del flujo normal de edición. |
| Conflicto de capacidad | La transacción actual revierte el cambio completo. | Conservar el rollback y mostrar la hora exacta afectada. |
| Cambiar de lunes a martes, 18:00–20:00, en el generador del panel | Devuelve solo las dos franjas del martes; no quedan horas del lunes. | Usar esas horas como estado final del contrato y de la reserva. |

Se ejecutaron seis escenarios exploratorios de integración en esquemas desechables, cuatro pruebas de regresión existentes y doce pruebas de generación/resumen de horario en Vitest. Los archivos exploratorios temporales se retiraron después de obtener los resultados. No se alteraron publicidades reales. Las pruebas de navegador no se ejecutaron porque este entorno no tiene `CHROME_BIN`.

### Qué significan las cifras

- `4/4 partes` significa el 100 % de la capacidad publicitaria de esa hora para la venta, no cuatro reproducciones ni cuatro personas.
- `En horario` significa que la franja está permitida. `Con reserva` significa que hay partes asignadas. Ambas condiciones deben cumplirse para poder seleccionar una oportunidad `SHARE`.
- `Autorizada` indica que el servidor permitió presentar una oportunidad. `Visible confirmada` requiere la señal del cliente tras al menos dos segundos con la imagen visible. Ninguna de estas cifras revela cuántas personas físicas hay frente a un televisor; el sistema cuenta perfiles.
- El informe existente agrupa por hora de asignación y admite confirmaciones tardías. Su intervalo `Hasta` queda fijado al abrir la página; el refresco cada 15 segundos no incluye datos posteriores a ese límite. Esto debe corregirse.

## Comportamiento decidido para editar

1. **Un botón principal:** `Guardar nuevo horario y mover reservas`. Debe mostrar antes de confirmar las horas anteriores, las nuevas, las partes que se trasladan, las que permanecen y las liberadas. No debe requerir un segundo clic en Reservar para completar una edición normal.
2. **Estado final declarativo:** el servidor recibe la lista exacta de horas y partes deseadas. Una hora futura que ya no está en la lista libera todas las partes de esa venta. Una hora común conserva las suyas y ajusta solo la diferencia. Una hora nueva obtiene la cantidad acordada.
3. **Cantidad al mover:** si todas las horas antiguas tienen la misma cantidad, trasladarla automáticamente. Si varía por hora, asociar cantidades por franja local equivalente (p. ej. 18:00 de lunes a 18:00 de martes). Cuando no haya correspondencia única, exigir elección visible por nueva franja antes de guardar. Nunca usar cero silenciosamente.
4. **Ampliar días:** conservar las horas comunes y copiar la cantidad elegida a cada hora añadida. Mostrar el total de participaciones hora antes y después; el precio no cambia automáticamente sin una regla comercial definida.
5. **Horas anteriores:** quitar de `ad_inventory_slots` toda asignación que quede fuera del horario final, incluso si la franja ya pasó, para que no aparezca como reserva activa de la publicidad. Conservar el evento de asignación/liberación en auditoría y todas las oportunidades, apariciones y confirmaciones históricas. El calendario histórico usa esos eventos, no las filas operativas liberadas.
6. **Hora en curso:** si todavía queda tiempo suficiente para autorizar y mostrar el material, permitir asignar o trasladar partes con efecto `effective_at = ahora`. Indicar `Cobertura parcial desde HH:MM`; no presentar 18:00–19:00 como una hora completa vendida si se editó a las 18:34. Si el minuto restante no alcanza o hay conflicto, ofrecer la próxima hora completa.
7. **Oportunidades en curso:** dejar terminar las ya `AUTHORIZED`; pueden confirmarse más tarde con atribución al horario anterior. Cancelar las `RESERVED` aún no autorizadas de una hora retirada, liberar su cupo y bloquear nuevas autorizaciones de ese horario. Conservar `UNCERTAIN` para conciliación. Ninguna de esas operaciones puede interrumpir la reproducción TV.
8. **Conflicto:** si una hora nueva no tiene capacidad, no cambiar ni la venta ni sus partes. Mostrar ocupación propia, ajena y libre por hora. Reintentar con el mismo `request_id` no duplica reservas.
9. **Publicaciones cerradas:** una venta cancelada, completada o retirada no se reprograma; se ofrece copiarla a una venta nueva con un resumen explícito.

## Fase 1. Contrato y pruebas de regresión

**Archivos:** `backend/internal/advertising/delivery/schedule_store_test.go`, `backend/internal/advertising/delivery/http_contract_test.go`, `admin/src/adSaleSummary.test.ts`, `admin/src/adSaleDates.test.ts`.

- [ ] Convertir la matriz anterior en pruebas permanentes con reloj inyectado. Para cada caso comprobar `allowed_hours`, partes por hora, versión, auditoría y estado de las oportunidades.
- [ ] Añadir escenarios que aún requieren ejecución: edición a las 18:00 exactas; 18:34 con oportunidad `RESERVED`; 18:34 con `AUTHORIZED`; minuto 59 sin tiempo para mostrar; otro anunciante con 2/4 o 4/4; capacidad distinta entre horas; regla semanal que cruza medianoche; excepción de fecha; cambio de zona local; doble clic; respuesta perdida tras commit; dos ediciones concurrentes.
- [ ] Crear caso de interfaz que abra una venta con 4/4, cambie de 16:00–18:00 a 18:00–20:00, pulse **Guardar** una sola vez y compruebe que se envía la cantidad 4 para las horas nuevas. Registrar la petición y el resumen antes/después.
- [ ] Probar la misma matriz con una venta de 1/4 y otra con cantidades mixtas; verificar que la interfaz pregunta solo cuando no puede inferir la cantidad.

**Criterio:** una prueba debe fallar con el `persist()` actual de `new_hour_parts: 0` y pasar al corregirlo. Las pruebas de horas futuras que ya pasan no se deben romper.

## Fase 2. Reprogramación atómica completa

**Archivos:** `backend/internal/advertising/delivery/schedule_store.go`, `schedule_preview.go`, `store.go`, `engine.go`, `backend/api/openapi.yaml`, `backend/api/audience-advertising.md`.

- [ ] Introducir en `ScheduleChange` un mapa explícito `desired_parts_by_hour` para cantidades mixtas, manteniendo compatibilidad con `parts`, `preserve` y `new_hour_parts` de clientes anteriores.
- [ ] Capturar una sola vez `effective_at` del reloj del servidor dentro de la transacción. Calcular `before` y `after` por hora, incluyendo la hora en curso, con el mismo algoritmo para preview y mutación.
- [ ] Bloquear la venta, inventario y oportunidades afectadas con el bloqueo comercial existente; comprobar versión y capacidad antes de liberar nada. Aplicar liberación y asignación en la misma transacción; contar filas realmente actualizadas.
- [ ] Para las horas retiradas, limpiar `ad_inventory_slots` sin límite de fecha. Guardar en `ad_commercial_audit` el instante efectivo, cantidades por hora antes/después y la razón de liberación; conservar las oportunidades y sus estados.
- [ ] En la hora en curso, impedir autorizar reservas antiguas aún no iniciadas y permitir que las autorizadas terminen. Una nueva asignación solo produce oportunidades después de `effective_at`; no altera métricas previas.
- [ ] Rechazar una hora pasada añadida y explicar `No se puede mostrar retroactivamente`; ofrecer la próxima franja disponible. Rechazar una hora actual con duración restante insuficiente para `15 s de autorización + display_seconds`.
- [ ] Endurecer `PATCH /orders/{id}` para que no cambie horario de ventas `SHARE` activas fuera de la operación atómica. Endurecer `POST /bookings` para que no reproduzca asignaciones incompatibles con el estado final.
- [ ] Devolver preview con `hours_released`, `hours_kept`, `hours_added`, `partial_current_hour`, `effective_at`, `confirmed_historical` y conflictos por hora. Ningún total debe contar una parte pasada como capacidad futura.

**Criterio:** al mover una venta 4/4 en una sola edición, las horas retiradas muestran 0/4 en el inventario operativo y las nuevas 4/4 o un error sin cambio parcial.

## Fase 3. Guardado y calendario comprensibles

**Archivos:** `admin/src/components/AdSaleWizard.tsx`, `AdInventoryCalendar.tsx`, `CommercialAds.tsx`, `admin/src/adSaleSummary.ts`, `admin/src/operations.css`.

- [ ] Sustituir el `persist()` de venta existente que envía `new_hour_parts: 0` por la operación final calculada desde las reservas actuales. Usar el mismo cuerpo en preview y guardado; guardar el cuerpo completo para reintentos idempotentes.
- [ ] Mostrar un resumen de revisión: `Antes: 16:00–18:00, 4/4 en cada hora`; `Ahora: 18:00–20:00, 4/4 en cada hora`; `Se liberan 8 partes hora`, `Se asignan 8 partes hora`. Si el cambio ocurre a las 18:34, indicar `18:00–19:00 solo desde 18:34`.
- [ ] Si no hay capacidad en una hora, mantener el borrador y mostrar el bloque específico; permitir cambiar día, hora o cantidad y recalcular sin duplicar otra reserva.
- [ ] Vista inicial del calendario enfocada en la publicidad: franja completa, estado del contrato, propias/libres/ajenas, cobertura completa o parcial, y apariciones confirmadas por separado. `Inventario general` conserva la vista de 24 horas.
- [ ] Mover reservas antiguas liberadas a una sección `Cambios anteriores`, obtenida de auditoría, con fecha, horario anterior, motivo y resultado. No rotularlas como `4/4 propias` actuales.
- [ ] Añadir día anterior/siguiente, ir a hoy, actualización al volver a la pestaña y marca `Datos actualizados a las HH:MM`. Usar estados textuales además de color y controles accesibles a 360, 768 y 1280 px.

**Criterio:** una persona puede ver de inmediato si 18:00–19:00 está cubierta y cuándo empezó realmente esa cobertura.

## Fase 4. Estado de entrega y reporte de la publicidad

**Archivos:** `backend/internal/advertising/delivery/diagnostics.go`, `reporting.go`, `http.go`, `backend/cmd/api/main.go`, `admin/src/components/AdDeliveryStatus.tsx`, `AdResults.tsx`, `CommercialAds.tsx`.

- [ ] Hacer que el diagnóstico devuelva `current_hour_start/end`, `own_parts`, `capacity_parts`, `effective_coverage_since`, `next_reserved_hour`, `material_published`, `global_enabled` y razón exacta. Cambiar `Sin capacidad` por `18:00–19:00 sin reserva; 19:00–20:00 lista con 4/4` cuando ese sea el caso.
- [ ] En el listado mostrar un estado principal claro: `Fuera de horario`, `En horario sin reserva`, `Lista para mostrarse`, `Presentación autorizada` o `Aparición visible confirmada`. `Activa` sigue siendo el estado comercial y no equivale a reproducción activa.
- [ ] Crear una vista de detalle por venta con `Horario contratado`, `Cobertura real`, `Presentaciones autorizadas ahora`, `Apariciones confirmadas hoy`, `Perfiles distintos confirmados`, `Pendientes`, `Sin confirmar` y `Última aparición confirmada`. Mostrar cero cuando es cero y `Sin medición` cuando no hay señal; nunca intercambiarlos.
- [ ] Corregir `AdResults`: la opción predeterminada `Hasta ahora` debe actualizar el límite en cada consulta con el reloj del servidor. Un rango manual permanece fijo. Conservar `as_of` visible, consulta consistente y CSV idéntico a la pantalla.
- [ ] Añadir un agregado de presentaciones autorizadas en ventana corta por pedido. Etiquetarlo `Autorizadas, pendiente de confirmar`, pues la autorización sola no demuestra visibilidad. Mostrar contadores sin datos personales.
- [ ] Agrupar resultados por la hora de asignación original y conservar confirmaciones tardías. Incluir la versión/instante efectivo del horario para explicar si una aparición pertenece al horario anterior o al nuevo.
- [ ] Actualizar panel visible cada 10–15 segundos, pausar consultas al ocultar pestaña, evitar respuestas fuera de orden y mostrar el instante de actualización. La falta de espectadores elegibles no debe confundirse con falta de reserva.

**Criterio:** el listado puede explicar `0 apariciones porque no hubo oportunidades observadas` sin afirmar que la publicidad se mostró ni inventar personas viendo TV.

## Fase 5. Visibilidad realmente observada en TV

**Archivos:** `app/src/main/java/com/tecnocable/go/presentation/advertising/AuthorizedPlaybackAd.kt`, `app/src/main/java/com/tecnocable/go/data/remote/tv/PlaybackSignalsApi.kt`, API de oportunidades y migración siguiente.

- [ ] Reutilizar la señal de visibilidad que ya produce `AuthorizedPlaybackAd`. Enviar, como máximo cada 5 segundos por oportunidad autorizada, una señal agregable de `visible` mientras la imagen esté cargada, el vídeo siga elegible y al menos 50 % del banner sea visible. Detener al salir o finalizar.
- [ ] Registrar `last_visible_at` con reloj del servidor, vinculada a la oportunidad autenticada y al perfil propietario. Expirar la condición `visible ahora` tras 10–15 segundos sin señal; no almacenar nombres, contenido personal ni exponer IDs en el panel.
- [ ] Distinguir `En pantalla ahora: N perfiles observados` de `Apariciones confirmadas: N` y de `Audiencia reproduciendo: N perfiles en toda la plataforma`. Si un cliente antiguo no emite señal, indicar `Medición en vivo no disponible` en vez de cero.
- [ ] Probar reconexión, pantalla en segundo plano, imagen que falla, pausa, cambio de perfil, pérdida de red y confirmación tardía. Una señal duplicada no suma dos espectadores.

**Criterio:** `se está mostrando ahora` se usa solo cuando existe una señal reciente del cliente, no por el simple hecho de tener 4/4 reservadas.

## Fase 6. Conciliación de datos existentes y despliegue

**Archivos:** script de diagnóstico de solo lectura en `backend/cmd/`, documentación operativa y, si se aprueba ejecutar sobre datos activos, comando de reparación auditada separado.

- [ ] Listar ventas activas con partes fuera del horario final o horas contratadas sin partes; incluir cantidad, estado de oportunidad y si la franja ya pasó. Guardar un reporte antes/después.
- [ ] Reparar únicamente en una transacción por venta y con vista previa: retirar asignaciones operativas sobrantes, reservar horas aún vigentes si hay capacidad y dejar intactas oportunidades y confirmaciones. No crear reservas ni reproducciones retroactivas.
- [ ] Para Vunnetfat, las 16:00 y 17:00 dejarán de figurar como reservas actuales después de la reparación, pero su contratación anterior seguirá en historial. La franja 18:00–19:00 ya transcurrida se mostrará como no cubierta; no puede recuperarse. La franja 19:00–20:00 conservará sus datos reales.
- [ ] Ejecutar la matriz de integración, Vitest y E2E de navegador con `CHROME_BIN` en 360, 768 y 1280 px. Registrar capturas y respuestas de API. Aplicar la migración y verificar estado de la API antes de mostrar el panel actualizado.

**Orden:** corregir primero Fases 1–2, después interfaz y reporte (3–4), luego visibilidad observada (5) y conciliación (6). La reparación de datos activos se revisa por separado con vista previa y auditoría; este plan no ejecuta cambios sobre Vunnetfat.
