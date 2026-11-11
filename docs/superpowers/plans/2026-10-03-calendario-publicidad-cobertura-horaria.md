# Calendario de publicidad y cobertura horaria: plan de corrección

**Actualización:** este diagnóstico fue ampliado tras las pruebas de edición y la aclaración del comportamiento esperado. Para ejecutar la corrección completa, usar [Reprogramación de anuncios y reporte en vivo](2026-10-03-reprogramacion-anuncios-y-reporte-en-vivo.md). Ese plan traslada también las participaciones de la hora en curso cuando es seguro y retira del inventario operativo las asignaciones anteriores, conservando la auditoría.

> **Para la ejecución:** seguir este plan en orden. Cada tarea produce un cambio revisable. No modificar manualmente las reservas de Vunnetfat ni borrar reservas históricas.

**Objetivo:** que una venta por participaciones solo prometa horas realmente reservadas y que el calendario distinga contrato, reservas, horas transcurridas y apariciones confirmadas.

**Arquitectura:** PostgreSQL conserva el historial de horas transcurridas. Go valida el horario efectivo y calcula la cobertura con un reloj del servidor. React presenta primero la agenda de la publicación seleccionada y deja el inventario general en una vista secundaria. Las operaciones de cambio de horario siguen siendo transaccionales e idempotentes.

**Tecnologías:** Go, pgx, PostgreSQL, React, TypeScript y CSS del panel existente.

## Diagnóstico verificado, 3 de octubre de 2026

Publicación `vunnet`, empresa `Vunnetfat`, ID `0fb0bd9c-de9e-40f6-a4ae-9f8ba80314b8`:

| Hora de Perú | Horario contratado ahora | Partes propias | Interpretación |
| --- | --- | ---: | --- |
| 16:00–17:00 | No | 4/4 | Reserva histórica del horario anterior. |
| 17:00–18:00 | No | 4/4 | Reserva histórica del horario anterior. |
| 18:00–19:00 | Sí | 0/4 | Hora sin cobertura; ya estaba en curso al cambiar el horario. |
| 19:00–20:00 | Sí | 4/4 | Hora contratada y reservada; hay exclusividad del inventario publicitario. |
| 20:00–21:00 | No | 0/4 | Hora libre, fuera del contrato. |

La auditoría registra una reserva de 16:00 y 17:00 a las 14:43 y una reprogramación a 18:00–20:00 a las 18:34. El reloj de la base marcaba 18:42 durante la revisión. `allowed_hours` contiene exclusivamente 18:00 y 19:00. Las cuatro partes de 16:00 y 17:00 se conservan porque la reprogramación solo libera horas futuras desde la siguiente hora completa. La hora de 18:00 no pudo reservarse retroactivamente. El material está publicado para reproducción y había cero apariciones confirmadas al consultar.

**Conclusión:** existe una brecha real de cobertura a las 18:00 y una presentación engañosa del calendario. Las cuatro partes significan el 100 % de los espacios publicitarios de esa hora; no significan cuatro reproducciones garantizadas. Una aparición depende de que ocurra una oportunidad elegible durante la reproducción.

## Reglas de producto que debe expresar la interfaz

1. Cada fila representa una franja de una hora: `18:00–19:00`, no un instante aislado.
2. El fin del contrato es exclusivo: `18:00–20:00` incluye las franjas 18:00–19:00 y 19:00–20:00.
3. `4/4` se rotula `4 de 4 espacios reservados · exclusividad de inventario`; las apariciones confirmadas se muestran por separado.
4. Una hora iniciada sin reserva no se puede prometer ni reservar con efecto retroactivo. El primer inicio reservable es la próxima hora completa del servidor.
5. Las reservas de horas transcurridas permanecen como evidencia, aunque el contrato actual haya cambiado. Se etiquetan como `Horario anterior`, no como cobertura actual.
6. Una hora del contrato sin partes propias se etiqueta `Sin cobertura`. El sistema no debe mostrarla como si estuviera contratada y lista para entregar.
7. Una hora no incluida en el contrato se etiqueta `Fuera del horario`; `Sin reservas` solo describe inventario y nunca sustituye el estado contractual.
8. Al activar una venta `SHARE`, todas las horas futuras seleccionadas que se prometen con una cantidad concreta deben tener esa cantidad reservada. Las horas anteriores y la hora en curso se informan aparte.

## Mapa de archivos

| Archivo | Responsabilidad prevista |
| --- | --- |
| `backend/internal/advertising/delivery/schedule_preview.go` | Estado de cobertura por hora y horas que ya empezaron. |
| `backend/internal/advertising/delivery/schedule_store.go` | Rechazar una ampliación imposible y conservar atomicidad. |
| `backend/internal/advertising/delivery/store.go` | Impedir reservas nuevas en horas iniciadas y restringir cambios de horario por la ruta antigua. |
| `backend/internal/advertising/delivery/readiness.go` | Comprobar cobertura de horas futuras para activación. |
| `backend/internal/advertising/delivery/http.go` y `backend/api/openapi.yaml` | Contrato y mensajes de errores estructurados. |
| `admin/src/components/AdInventoryCalendar.tsx` | Agenda enfocada en la venta seleccionada, estados y acciones. |
| `admin/src/components/AdSaleWizard.tsx` | Advertencia al editar y resumen antes de activar. |
| `admin/src/components/AdDeliveryStatus.tsx` | Resumen coherente de cobertura y entrega. |
| `admin/src/adSaleSummary.ts` y `admin/src/operations.css` | Etiquetas de hora, resumen y diseño adaptativo. |

## Tarea 1. Fijar la regresión de Vunnetfat

**Archivos:** `backend/internal/advertising/delivery/schedule_store_test.go`, `backend/internal/advertising/delivery/schedule_preview.go` y sus pruebas; `admin/src/adSaleSummary.test.ts`.

- [ ] Crear un fixture aislado con reloj `18:34 America/Lima`, venta `SHARE` con 4/4 en 16:00 y 17:00 y cambio solicitado a 18:00–20:00.
- [ ] Comprobar que la vista previa informa `18:00–19:00: hora iniciada, sin cobertura` y `19:00–20:00: 4/4 reservables`; no presenta 16:00 y 17:00 como cobertura vigente.
- [ ] Comprobar que una operación rechazada no altera ni el pedido ni sus partes; verificar versión, `allowed_hours` y filas de `ad_inventory_slots` antes y después.
- [ ] Añadir casos con una hora actual que ya tenía 4/4 propios, con una hora futura nueva y con la capacidad restante ocupada por otra venta.

**Resultado:** el defecto queda reproducible sin tocar la base activa.

## Tarea 2. Definir un estado horario único en el servidor

**Archivos:** `backend/internal/advertising/delivery/schedule_preview.go`, `backend/internal/advertising/delivery/http.go`, `backend/api/openapi.yaml`.

- [ ] Usar `as_of` del servidor y `start_of_current_hour := as_of.Truncate(time.Hour)`, `next_hour := start_of_current_hour.Add(time.Hour)` para clasificar horas.
- [ ] Ampliar cada hora de la vista previa con `selected`, `owned_parts`, `requested_parts`, `capacity_parts`, `free_parts`, `phase` (`PAST`, `IN_PROGRESS`, `FUTURE`) y `coverage` (`COVERED`, `UNCOVERED`, `OUTSIDE_CURRENT_SCHEDULE`, `HISTORICAL`). Mantener los campos existentes para compatibilidad.
- [ ] Incluir `unbookable_hours` con código `HOUR_ALREADY_STARTED` y hora de Perú para toda hora nueva o ampliada que esté en curso o haya terminado.
- [ ] Distinguir `added_parts`, `released_parts` y `historical_parts_kept`. Ninguna reserva histórica debe aparecer en el total de cobertura futura.
- [ ] Devolver información de cobertura incluso si hay una hora iniciada, para que el usuario vea cómo corregirla; la mutación sí debe rechazarla con un error estructurado.

**Resultado:** el servidor y la interfaz calculan el mismo estado de cada franja.

## Tarea 3. Evitar contratos nuevos sin cobertura

**Archivos:** `backend/internal/advertising/delivery/schedule_store.go`, `backend/internal/advertising/delivery/store.go`, `backend/internal/advertising/delivery/readiness.go`.

- [ ] En `ReprogramOrder`, rechazar horas añadidas que empezaron y no tenían una reserva propia; responder `HOUR_ALREADY_STARTED`, la primera hora afectada y `next_bookable_hour`.
- [ ] Mantener una hora en curso que ya tenía partes propias, sin quitar ni aumentar sus partes durante esa hora. Conservar el historial de 16:00 y 17:00 cuando se cambie a un horario posterior.
- [ ] Para `SHARE` activa, impedir que un horario futuro se guarde como cubierto si falta la cantidad solicitada en alguna hora. Mantener la operación atómica y el `request_id` idempotente.
- [ ] En `Book`, rechazar horas cuya franja ya empezó. La comprobación debe hacerse dentro de la transacción, con reloj del servidor; el bloqueo de la casilla en React no basta.
- [ ] En `SaveOrder` (`PATCH`), impedir que una venta `SHARE` activa cambie `allowed_hours` o `schedule_rule` por fuera de `ReprogramOrder`. Los cambios de nombre/precio siguen por esa ruta si cumplen las reglas actuales.
- [ ] En activación, revisar cada hora futura prometida; listar las horas sin partes propias en lugar de aceptar solo porque exista una hora cubierta.

**Resultado:** el estado `ACTIVA` y el horario mostrado no prometen participaciones que no se compraron.

## Tarea 4. Hacer legible el editor de horario

**Archivos:** `admin/src/components/AdSaleWizard.tsx`, `admin/src/adSaleSummary.ts`, `admin/src/components/AdDeliveryStatus.tsx`.

- [ ] Bajo las fechas mostrar `Horario elegido: sábado 18:00–20:00, dos franjas de una hora`; indicar que 20:00 es el fin y no una tercera franja.
- [ ] Mostrar por separado `2 horas del contrato`, `1 cubierta con 4/4` y `1 sin cobertura` cuando corresponda. Mostrar `0 apariciones confirmadas` en otra línea.
- [ ] Si el usuario selecciona una hora iniciada, mostrar antes de guardar: `18:00–19:00 ya empezó; la primera franja que puedes reservar es 19:00–20:00`. Ofrecer una acción explícita `Ajustar inicio a 19:00` que no cambie el fin sin avisar.
- [ ] Deshabilitar `Activar publicidad` hasta resolver las horas futuras sin cobertura. Conservar el borrador y los cambios del formulario al recibir conflicto de capacidad o versión.
- [ ] Después de guardar, recargar la venta y su cobertura desde el servidor; no inferir éxito solo por el estado local del formulario.

**Resultado:** antes de confirmar se entiende qué horas aparecerían y cuáles no.

## Tarea 5. Rediseñar el calendario alrededor de la venta

**Archivos:** `admin/src/components/AdInventoryCalendar.tsx`, `admin/src/operations.css`, `admin/src/components/CommercialAds.tsx`.

- [ ] Al entrar desde `Ver horarios`, mostrar `Agenda de vunnet · sábado 3 oct. · hora de Perú`, con botones `Día anterior`, `Hoy`, `Día siguiente` y selector de fecha. Conservar la venta seleccionada al cambiar de día.
- [ ] Vista inicial `Horario de esta publicidad`: únicamente franjas incluidas en el contrato actual, con barra de ocupación y textos claros. Añadir `Inventario completo` para administrar las 24 horas.
- [ ] En un bloque plegable `Horario anterior` mostrar reservas históricas como 16:00 y 17:00, con fecha del cambio y aclaración de que no cubren el contrato actual.
- [ ] Cada franja muestra inicio y fin, `Reservadas 4/4`, `Libres 0/4`, `Estado: cubierta/sin cobertura/en curso/pasada` y `Apariciones confirmadas` si existen. El porcentaje lleva la etiqueta `inventario reservado`; no se presenta como porcentaje de reproducciones.
- [ ] Usar texto, icono y color para el estado; barras con `aria-label`. Mantener tabla accesible como vista detallada o alternativa para lectores de pantalla.
- [ ] Cambiar `Seleccionar` y las acciones genéricas por `Reservar esta franja` o `Liberar partes` solo en horas futuras válidas. Mantener confirmación e idempotencia existentes.
- [ ] Actualizar el calendario tras una operación y al volver a la pestaña. Añadir `Actualizado a las HH:MM` y botón de recarga visible. Evitar refrescos continuos si la pestaña no está visible.
- [ ] Revisar 360, 768 y 1280 px: a 360 px cada franja es un bloque de dos líneas con acciones debajo; a 768 px se ven varias franjas; a 1280 px agenda e inventario pueden verse lado a lado.

**Resultado:** el caso observado se ve como `16–18 horario anterior`, `18–19 sin cobertura` y `19–20 4/4 cubiertas`, sin obligar a leer 24 filas iguales.

## Tarea 6. Revisar datos anteriores sin reescribir historia

**Archivos:** `backend/internal/advertising/delivery/reporting.go` o consulta administrativa existente, documentación operativa de publicidad.

- [ ] Obtener en modo lectura ventas activas `SHARE` con horas futuras seleccionadas sin partes propias y reservas futuras fuera de `allowed_hours`.
- [ ] Registrar cantidad de ventas y horas afectadas. No borrar reservas transcurridas ni inventar apariciones confirmadas.
- [ ] Para reservas futuras fuera del contrato, preparar reparación explícita con vista previa, transacción y auditoría; aplicarla solo después de validar que no hay oportunidades en curso.
- [ ] Mantener las reservas pasadas de Vunnetfat como evidencia. Informar que 18:00–19:00 no quedó cubierta y que 19:00–20:00 sí tenía 4/4; no atribuir reproducciones a esas cuatro partes.

**Resultado:** los casos heredados se identifican y se corrigen sin perder trazabilidad.

## Verificación de aceptación durante la implementación

- [ ] El escenario de las 18:34 no puede terminar con `18:00–20:00` mostrado como totalmente cubierto si 18:00 tiene 0/4.
- [ ] Reprogramar antes de que empiece la primera franja sí libera horas futuras antiguas y reserva las nuevas en una transacción.
- [ ] Reprogramar después de iniciada una franja no crea una reserva retroactiva; la vista previa explica por qué.
- [ ] Una reserva de 4/4 no se describe como cuatro reproducciones ni se suma al contador de apariciones.
- [ ] La selección de otra publicación cambia de inmediato etiquetas, partes propias y horas contratadas.
- [ ] La vista general y la enfocada coinciden en el número de partes; ninguna oculta conflictos reales.
- [ ] El calendario sigue usable con teclado, lector de pantalla y tamaños de 360, 768 y 1280 px.

**Orden recomendado:** tareas 1–3 primero para corregir la promesa comercial; tareas 4–5 para la comprensión; tarea 6 para auditoría de datos anteriores. No modificar la publicación observada como parte de este plan.
