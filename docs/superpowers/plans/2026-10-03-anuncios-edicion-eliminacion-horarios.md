# Corrección de anuncios: edición, eliminación y horarios comprensibles

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking. Aplicar las instrucciones de la sesión sobre herramientas disponibles y delegación; este documento no inicia su ejecución.

**Goal:** Permitir editar y retirar publicaciones, ampliar fechas sin conflictos con sus propias reservas y explicar claramente los días, las horas y las condiciones de aparición.

**Architecture:** Conservar React/TypeScript, Go y PostgreSQL. Añadir una operación transaccional de reprogramación que reciba el estado deseado y calcule la diferencia respecto a las reservas actuales. Separar la publicación comercial de la imagen compartida y conservar las evidencias de entrega al retirar una publicación.

**Tech Stack:** React 19, TypeScript, Vite, Vitest, Go, pgx, PostgreSQL y el ejecutor E2E con Chrome existente.

## Restricciones globales

- Esta entrega es un plan. No modifica la aplicación, datos, reservas ni despliegues.
- Zona visible: `America/Lima`, identificada como «Hora de Perú (UTC−5)». Persistencia de instantes en UTC.
- Una reserva propia se identifica por `order_id`, nunca por nombre, anunciante ni `campaign_id`. Dos publicaciones que usan la misma imagen son publicaciones distintas.
- Conservar cambios locales existentes. Hay modificaciones previas en archivos afectados; no reemplazarlos por versiones antiguas ni efectuar limpiezas generales.
- Mantener los permisos de administración existentes; el servidor valida cada operación.
- Usar capacidades del servidor: actualmente 366 días y 8784 horas por publicación; las operaciones antiguas de inventario admiten 31 días y 744 horas por lote.
- No agregar una biblioteca de calendario, formularios o estado global para esta corrección.
- No prometer apariciones exactas a cada hora: en reproducción, el horario habilita oportunidades según actividad del perfil, frecuencia, destino, capacidad y estado del material.
- La publicación pausada conserva sus reservas. La publicación retirada libera sus reservas futuras y conserva resultados.
- Guardar cambios no debe activar una publicación pausada ni crear una segunda publicación.

## 1. Diagnóstico basado en el código actual

Revisión estática realizada el 3 de octubre de 2026. No se ha reproducido todavía el problema en navegador ni ejecutado pruebas. Los siguientes hallazgos describen el código local; la reproducción con API y base aislada será el primer paso de implementación.

| Lugar | Hallazgo | Consecuencia |
|---|---|---|
| `backend/internal/advertising/delivery/store.go`, `Book` | Para reserva normal usa `toAdd = requested`; únicamente en exclusividad descuenta `owned`. | Reenviar las mismas horas puede intentar sumar reservas propias y producir un conflicto, o duplicarlas cuando quedan espacios libres. |
| `admin/src/components/AdSaleWizard.tsx`, acción `book` | Guarda la venta y después reserva todas las horas del lote seleccionado. | Las horas ya reservadas vuelven a enviarse como una adquisición adicional. El guardado de fechas y reservas son peticiones independientes. |
| Mismo archivo, `resolveBookingConflict` | Libera reservas propias mediante DELETE y luego vuelve a reservar. | Si falla una petición posterior, las reservas originales ya pueden haberse perdido. |
| Mismo archivo, `releaseConflictingBookings` | Consulta únicamente el rango nuevo y compara cadenas ISO con `includes`. | Puede omitir reservas fuera del rango nuevo; dos representaciones del mismo instante pueden parecer distintas. |
| Mismo archivo, `changeDates` y carga de `request` | Reinicia los días a toda la semana y las franjas iniciales a 00:00–24:00. | Al reconstruir un horario existente, una ampliación puede incorporar días u horas no deseados. |
| `backend/internal/advertising/delivery/store.go`, `SaveOrder` | Rechaza horarios que dejan reservas futuras fuera de la selección. | Protege la integridad, pero obliga al cliente actual a realizar liberaciones separadas. |
| `CommercialAds.tsx` y `DeleteOrder` | La interfaz anuncia eliminación conservando apariciones, pero el servidor bloquea si `confirmed > 0`. | «Eliminar publicidad» no cumple la expectativa en publicaciones que ya tuvieron actividad. |
| `admin/src/adSaleWindow.ts` | Detecta periodos sin intersección; no representa por sí solo todas las limitaciones del material. | La ampliación debe validar también cobertura parcial, días y franjas del material, utilizando las comprobaciones del servidor. |

**Causa principal que debe cubrir la regresión:** se mezclan dos intenciones diferentes: «añadir partes» y «dejar esta publicación con un total de partes por hora». El editor debe expresar la segunda.

No basta con esconder los días propios en el calendario. La API debe reconocerlos, evitar duplicados y proteger el inventario frente a dos administradores concurrentes.

## 2. Comportamiento esperado, con ejemplos

### Ampliar fechas

Publicación A: del 5 al 10 de octubre de 2026, todos los días de 18:00 a 21:00, una participación por hora. El administrador cambia la fecha final al 15 de octubre.

Resultado:

1. Se conserva el ID de A y sus datos comerciales.
2. Las 18 horas del 5 al 10 siguen siendo reservas de A.
3. Se verifican las 15 horas adicionales del 11 al 15.
4. Si hay capacidad suficiente, se guarda todo en una operación.
5. El resumen confirma «6 días conservados, 5 días añadidos, 11 días programados, 33 horas seleccionadas».
6. Si una hora añadida está ocupada por otros anuncios sin capacidad suficiente, se explica cuál y no se modifica la programación original.

### Ampliar participación

Capacidad de una hora: cuatro partes. A tiene una, B tiene dos y queda una libre.

- A solicita un total de dos: necesita una adicional; se permite.
- A solicita un total de tres: necesita dos adicionales; se rechaza porque solo queda una libre.
- A mantiene una: no necesita capacidad adicional; se permite aunque no quede ninguna libre.
- B comparte la misma imagen que A: sus partes siguen siendo ajenas a A.

### Reducir o desplazar fechas

Si se cambia del 5–15 al 8–12, el servidor obtiene las reservas actuales directamente por `order_id`, incluyendo las que quedan fuera del rango nuevo. Conserva las coincidentes y libera las futuras retiradas dentro de la misma transacción.

Las horas ya terminadas se conservan como historial. La hora en curso conserva sus asignaciones hasta su final; la interfaz lo explica. Los cambios de reservas ordinarios se aplican desde la siguiente hora completa. Retirar una publicación impide nuevas autorizaciones desde el momento de confirmación del retiro, aunque una imagen ya visible puede terminar su duración.

### Editar datos sin cambiar horario

Cambiar nombre, empresa o precio no vuelve a reservar horas ni reinicia estado, días, franjas o resultados. El guardado muestra únicamente los cambios efectivos.

### Publicaciones terminadas

- Pausada: editable; permanece pausada.
- Activa o programada: editable; conserva su estado administrativo y recalcula el estado visible por fechas.
- Vencida con estado administrativo ACTIVE: puede ampliarse si las reglas actuales permiten recuperar vigencia; debe advertirse «Al guardar volverá a estar habilitada».
- Completada o cancelada: historial de solo lectura, con acción explícita «Crear otra publicación con estos datos».
- Retirada: fuera del listado normal, consultable en historial, sin nuevas entregas.

## 3. Regla de disponibilidad y guardado

Para cada hora `h`:

```text
capacidad = partes totales de h
propias = partes cuyo order_id es el de la publicación editada
ajenas = partes asignadas a otras publicaciones
libres = capacidad - propias - ajenas
deseadas = total final solicitado; para exclusividad, capacidad de h
adicionales = max(0, deseadas - propias)
sobrantes = max(0, propias - deseadas)
conflicto = adicionales > libres
```

Para horas futuras que desaparecen de la selección, `deseadas = 0`. Para horas históricas o en curso, conservar asignaciones según la política anterior. Nunca usar la capacidad de la primera hora para resumir un rango con capacidades diferentes.

La operación debe ser declarativa e idempotente: guardar dos veces el mismo estado no suma reservas. Una petición repetida con el mismo identificador y el mismo contenido devuelve su resultado confirmado; el mismo identificador con otro contenido devuelve conflicto de idempotencia.

**Compatibilidad:** conservar `POST /ads/bookings` como operación aditiva del calendario avanzado mientras existan consumidores que dependan de ello. El editor pasa a usar la nueva operación de reprogramación. Etiquetar la acción avanzada como «Añadir participaciones», indicando que suma a las actuales.

## 4. Contrato propuesto de reprogramación

Rutas nuevas bajo `/v1/admin/ads/orders/{order_id}`:

- `POST /schedule/preview`: calcula diferencias, cobertura de material y conflictos, sin reservar.
- `PUT /schedule`: vuelve a validar y aplica la programación completa de forma transaccional.
- `POST /withdraw`: retira la publicación conservando historial.

El preview y el guardado consumen la misma estructura. `request_id` es obligatorio para la mutación; el preview no consume esa clave. Fechas y horas del ejemplo corresponden a Perú:

```json
{
  "request_id": "57f46b89-34b7-4dd6-a2ca-59159951c331",
  "expected_version": 7,
  "starts_at": "2026-10-05T00:00:00-05:00",
  "ends_at": "2026-10-16T00:00:00-05:00",
  "schedule": {
    "kind": "weekly",
    "timezone": "America/Lima",
    "days": [0, 1, 2, 3, 4, 5, 6],
    "windows": [{ "start": 18, "end": 21 }],
    "exceptions": []
  },
  "allocation": { "kind": "fixed", "parts": 1 }
}
```

Tipos de horario: `weekly`, con reglas explícitas; `explicit`, con `hours` de instantes únicos y ordenados para programaciones antiguas o irregulares. Días numerados de domingo=0 a sábado=6, igual que el frontend actual. Fin de franja exclusivo. En horario nocturno 22:00–02:00, el día seleccionado identifica el inicio de la franja.

Tipos de participación:

- `fixed`: total final por hora, entre 1 y el máximo permitido.
- `exclusive`: todas las partes de cada hora, aunque varíe su capacidad.
- `preserve`: conserva las cantidades existentes; `new_hour_parts` establece el total para horas nuevas. Evita uniformar silenciosamente una publicación antigua con participaciones variables.
- `none`: para IMPRESSIONS y REACH; no crea reservas SHARE.

El servidor expande reglas y genera `allowed_hours`; el cliente no es la autoridad sobre ellas. `starts_at` es inclusivo y `ends_at` exclusivo. Si la UI dice «último día: 15 de octubre», el límite general se guarda al comienzo del 16, con las horas seleccionadas del día 15. En horarios nocturnos, muestra además «termina el día siguiente» y calcula el final real de la última franja.

Respuesta del preview y del guardado:

```text
order_id, version, timezone, as_of, can_save
schedule: starts_at, ends_at, allowed_hours, rule
summary: scheduled_days, selected_hours, kept_hours, added_hours,
         removed_hours, added_parts, released_parts
hours[]: hour, capacity_parts, owned_parts, other_parts,
         free_parts, desired_parts, add_parts, release_parts, state
conflicts[]: hour, capacity_parts, owned_parts, free_parts,
             requested_parts, missing_parts
material_blockers[]: code, message, affected_hours
```

Los conteos de horas y participaciones son distintos: añadir dos partes en tres horas equivale a tres horas y seis participaciones. El listado completo se presenta paginado o agrupado por días en la UI.

Errores estructurados:

| Código | Resultado visible |
|---|---|
| `AD_CONFLICT` | Fechas y horas concretas sin capacidad suficiente, propias, libres y faltantes. |
| `AD_VERSION_CONFLICT` | Otro administrador cambió la publicación; conservar el borrador y mostrar comparación con datos actuales. |
| `AD_SCHEDULE_INVALID` | Campo y motivo: fin anterior al inicio, selección vacía, franja inválida o límite superado. |
| `AD_MATERIAL_SCHEDULE_CONFLICT` | El material no cubre las horas indicadas; enlazar a su configuración y explicar si está compartido. |
| `AD_IDEMPOTENCY_CONFLICT` | Solicitud reutilizada con contenido distinto; recuperar primero el resultado original. |
| `AD_ORDER_WITHDRAWN` | La publicación fue retirada; ofrecer regresar al listado. |

No detectar errores con `message.includes(...)`; usar `error.code`. Con respuesta perdida, conservar el cuerpo exacto y la clave original para reintentar.

## 5. Transacción y concurrencia

Secuencia del guardado:

1. Validar permisos, ID, tamaño del cuerpo y estructura.
2. Abrir transacción con `Store.begin`, reutilizando el bloqueo asesor existente.
3. Resolver idempotencia antes de comprobar versión, para reconocer una respuesta perdida después de commit.
4. Cargar publicación, versión, material y reservas actuales por `order_id`.
5. Expandir reglas y validar límites, material y estado de publicación.
6. Construir unión de horas actuales y solicitadas; separar historial, hora en curso y futuro.
7. Calcular propias, libres y necesarias para cada hora. Reunir todos los conflictos.
8. Si hay cualquier conflicto, rollback sin modificar fechas ni reservas.
9. Liberar únicamente excedentes propios y reservar únicamente diferencias positivas dentro de la transacción.
10. Actualizar fechas, reglas, `allowed_hours`, configuración de participación y versión.
11. Registrar auditoría con valores anteriores/nuevos, reservas conservadas, añadidas y liberadas.
12. Persistir respuesta idempotente y hacer commit.

No invocar `SaveOrder` y `Book` desde esta operación si abren transacciones independientes. Extraer solo las validaciones y consultas necesarias para compartir la misma `pgx.Tx`.

El preview es orientativo: al confirmar se recalcula todo con datos actuales. Ningún éxito del preview autoriza a ignorar cambios de capacidad posteriores.

El endpoint nuevo admite una programación completa dentro del límite de publicaciones de capabilities. Procesa SQL por conjuntos o bloques internos en la misma transacción; no divide el guardado en peticiones independientes de 31 días. Los endpoints antiguos conservan sus límites. Medir duración de la transacción con el máximo admitido antes de habilitar este flujo.

### Reglas persistidas y publicaciones antiguas

Añadir una migración para guardar `schedule_rule`, `allocation_rule` y los campos de retiro. La siguiente numeración libre en el árbol revisado es `000047`; comprobarla antes de crearla.

- Nuevas publicaciones: persistir la regla explícita además de las horas calculadas.
- Publicación antigua sin regla: mostrar sus horas exactas; no inferir automáticamente «todos los días» ni 24 horas.
- Al ampliar una publicación antigua: ofrecer «Conservar horarios guardados y elegir horario para los días nuevos», mostrando las nuevas franjas antes de guardar. Representar el resultado como horario explícito si no tiene una regla semanal única.
- Un cambio de fechas no resetea selección de días, ventanas o excepciones.
- Diferenciar borrar una excepción de cambiar el límite de fechas.

## 6. Eliminar y retirar publicaciones

**Decisión de producto propuesta:** «Eliminar publicación» significa retirarla de la operación diaria y detener nuevas entregas. Conservar el registro y sus resultados permite cumplir la acción incluso cuando ya hay apariciones confirmadas.

Implementación:

- `POST /withdraw` recibe `request_id` y `expected_version`.
- Persistir `withdrawn_at` y `withdrawn_by`; el actor se obtiene de la sesión.
- Para publicaciones no terminales, establecer `CANCELED`; para las ya completadas o canceladas, conservar su estado histórico y marcar retiro.
- Liberar asignaciones desde la hora actual mediante `UPDATE ... SET order_id=NULL`; conservar la configuración de capacidad.
- Impedir nuevas selecciones y autorizaciones; revisar también oportunidades ya reservadas y sus reintentos.
- Mantener oportunidades confirmadas, inciertas y autorizadas para reconciliación. Una confirmación tardía válida debe seguir pudiendo registrarse.
- Filtrar retiradas del listado normal y de las búsquedas operativas. Permitir «Mostrar retiradas» e identificarlas en reportes.
- No despublicar ni borrar la imagen compartida: podría servir a otras publicaciones o al catálogo.
- Mantener la eliminación física existente restringida a registros realmente sin actividad. Revisar cualquier evidencia de entrega, no solo el contador `confirmed`, antes de permitirla.

Diálogo:

```text
Eliminar publicación «Promoción octubre»

Dejará de generar nuevas apariciones y saldrá de Mis publicaciones.
Se liberarán 15 horas futuras, con 1 participación por hora.
Se conservarán sus resultados en el historial.
La imagen seguirá disponible en la biblioteca.

[Volver]                         [Eliminar publicación]
```

Las cantidades deben proceder del servidor. Si no se pueden consultar, mostrar «No pudimos calcular las reservas afectadas» y permitir reintentar; no inventar cero.

Después: «Publicación eliminada del listado. Resultados disponibles en el historial». No prometer deshacer si no existe una operación que recupere reservas de forma segura.

## 7. Diseño de la sección

Lectura de diseño: herramienta administrativa para personal comercial; lenguaje directo, poca decoración y prioridad a fechas, estado y acciones. Variación visual 2/10, movimiento 1/10, densidad 4/10. Reutilizar tema, tipografía y tokens existentes para mantener familiaridad durante el trabajo diario.

### Listado «Mis publicaciones»

Cabecera con búsqueda y botón «Crear publicación». Filtros: estado, empresa y periodo. La fila debe responder sin abrir el editor:

- Qué anuncio es: miniatura, nombre y empresa.
- Dónde aparece: catálogo, reproducción y destino concreto.
- Cuándo: primera y última fecha, días de semana y franjas.
- Qué estado tiene: borrador, programada, habilitada, pausada, vencida o retirada.
- Cuál es la siguiente franja habilitada, si existe.
- Qué puede hacer: «Editar», «Ver horario», menú «Más acciones» con pausar, resultados y eliminar.

Usar «Habilitada para aparecer» cuando corresponda; no confundir estado ACTIVE con una impresión ocurriendo ahora.

### Editor

En edición, abrir directamente en un resumen editable con secciones visibles. Mantener el asistente de creación existente; no exigir recorrer seis pasos para ampliar una fecha.

```text
Editar publicación · Promoción octubre                     Programada

Imagen y destino        Fechas y horarios        Participación

FECHAS Y HORARIOS
Primer día              Último día
[05/10/2026]            [15/10/2026]
Hora de Perú (UTC−5)

Días: [Lu ✓] [Ma ✓] [Mi ✓] [Ju ✓] [Vi ✓] [Sá ✓] [Do ✓]
Horario: [18:00] hasta [21:00]       [+ Añadir otro horario]
No se publicará en: [Añadir fecha excluida]

CAMBIOS EN LA PROGRAMACIÓN
6 días conservados · 5 días añadidos · 0 días retirados
33 horas seleccionadas · 1 participación por hora
Tus reservas actuales se conservarán.

DETALLE POR DÍA
05 oct   18:00–21:00   Ya reservado por esta publicación
...
11 oct   18:00–21:00   Disponible para ampliar
...
15 oct   18:00–21:00   Disponible para ampliar

[Cancelar edición]                             [Guardar cambios]
```

El bloque de resumen permanece visible en escritorio. En pantallas estrechas aparece debajo del horario; la barra de acciones no tapa inputs, errores ni contenido enfocado.

### Calendario y disponibilidad

Una leyenda con texto e iconos distingue:

| Estado | Etiqueta | Tratamiento |
|---|---|---|
| Reserva propia conservada | «Ya reservado por esta publicación» | Seleccionable y válida; nunca se pinta como conflicto. |
| Hora nueva con capacidad | «Disponible para ampliar» | Indica partes adicionales necesarias. |
| Hora compartida compatible | «Comparte horario; hay capacidad» | Muestra cantidad propia, ajena y libre. |
| Capacidad insuficiente | «Falta 1 participación» | Explica fecha y franja; enlace «Cambiar horario». |
| Reserva propia retirada | «Se liberará al guardar» | Muestra impacto antes de confirmar. |
| Consulta pendiente | «Comprobando disponibilidad…» | No sustituir por disponible ni por ocupado. |

Evitar una matriz anual gigantesca: calendario mensual para orientación y agenda diaria para detalle, con rango completo consultable. Mostrar «Ver los 11 días» y agrupar horas consecutivas, conservando franjas separadas cuando hay huecos.

### Resumen en lenguaje cotidiano

Ejemplo, con valores reales de configuración:

> Podrá aparecer del 5 al 15 de octubre de 2026, todos los días entre las 18:00 y las 21:00, hora de Perú. Son 11 días y 33 horas programadas. Cada aparición durará hasta 10 segundos. Durante la reproducción, cada perfil debe cumplir la frecuencia y las condiciones indicadas abajo.

Debajo, separar «Duración de cada aparición», «Frecuencia por espectador», «Participación reservada» y «Lugar donde aparece». Para catálogo, describir su repetición propia; no usar la frecuencia de reproducción. No llamar «11 días continuos» a once días con franjas de tres horas.

Conflicto concreto:

> No hay capacidad suficiente el 12 de octubre, de 19:00 a 20:00. Esta publicación ya tiene 1 participación, solicita un total de 3 y solo queda 1 libre. Elige otro horario o reduce el total a 2. Tu programación anterior sigue guardada.

### Accesibilidad y estados

- Labels sobre cada campo y ayudas permanentes para zona horaria y fin de periodo.
- Tipografía base 16 px; texto auxiliar legible, objetivo mínimo 14 px; escala de espacios de 4/8 px.
- Controles táctiles de al menos 44×44 px y foco visible.
- Errores junto al campo con `aria-describedby`; resumen de errores enfocable al guardar.
- Calendario operable por teclado; alternativa de fechas e inputs nativos para no depender de una cuadrícula.
- No depender solo del color; verificar contraste en el tema actual.
- `aria-live="polite"` para disponibilidad y resultado, sin anunciar cada celda al actualizar.
- Estados normal, hover, foco, presionado, deshabilitado con motivo, cargando, error y éxito.
- Modal con foco contenido, retorno al botón invocador y cancelación por teclado.
- Al perder conexión, conservar borrador y explicar si el resultado está pendiente de recuperación.
- Al cambiar de publicación o rango, cancelar consultas previas y descartar respuestas tardías.

## 8. Mapa de archivos y tareas de implementación

Los archivos nuevos son propuestas de este plan. Mantener módulos pequeños para no seguir ampliando el asistente de más de 1600 líneas.

### Tarea 1. Reproducir el conflicto y fijar el contrato

**Archivos:** `backend/internal/advertising/delivery/store_test.go`, `admin/e2e/advertising.spec.ts`, `backend/api/audience-advertising.md`.

- [ ] Crear A con una parte propia, reservar la capacidad restante con B y repetir la reserva de A mediante el flujo actual.
- [ ] Documentar que el endpoint aditivo cumple su contrato, pero no sirve como guardado final del editor.
- [ ] Crear regresión E2E de ampliación del 5–10 al 5–15, con reloj/fechas de fixture que no caduquen durante la prueba.
- [ ] Capturar payload, respuesta y estado anterior/posterior de reservas en base aislada.
- [ ] Añadir casos en que hay espacio libre y la repetición duplica reservas, además del rechazo por inventario lleno.

**Entregable:** reproducción verificable del error y contrato esperado; sin alterar anuncios reales.

### Tarea 2. Regla persistida y cálculo de diferencias

**Crear:** `backend/migrations/000047_ad_order_schedule_and_withdrawal.sql`, `backend/internal/advertising/delivery/schedule.go`, `backend/internal/advertising/delivery/schedule_test.go`.

**Modificar:** `backend/internal/advertising/delivery/model.go`, `backend/internal/advertising/delivery/store_test.go` para aplicar la nueva migración al fixture.

- [ ] Añadir columnas opcionales de reglas y retiro, compatibles con filas antiguas.
- [ ] Implementar expansión semanal/horas explícitas con límites, exclusiones y cruce de medianoche.
- [ ] Implementar cálculo puro de partes, usando el total deseado.
- [ ] Probar cantidades propias, ajenas, exclusividad y capacidades variables antes de conectar SQL.

Contrato mínimo del cálculo y prueba ejecutable prevista:

```go
func allocationDelta(owned, free, desired int) (add, release int, conflict bool) {
    add = max(0, desired-owned)
    release = max(0, owned-desired)
    return add, release, add > free
}

func TestAllocationDeltaPreservesOwnReservation(t *testing.T) {
    add, release, conflict := allocationDelta(1, 0, 1)
    if add != 0 || release != 0 || conflict {
        t.Fatalf("unexpected delta: %d %d %v", add, release, conflict)
    }
}

func TestAllocationDeltaOnlyNeedsAdditionalCapacity(t *testing.T) {
    add, release, conflict := allocationDelta(1, 1, 2)
    if add != 1 || release != 0 || conflict {
        t.Fatalf("unexpected delta: %d %d %v", add, release, conflict)
    }
}
```

La entrada se valida antes de llamar a este cálculo: valores no negativos, capacidad coherente y total deseado dentro de límites. No reutilizarlo para convertir datos corruptos en disponibilidad aparente.

### Tarea 3. Guardado transaccional y preview

**Crear:** `backend/internal/advertising/delivery/schedule_store.go`, `backend/internal/advertising/delivery/schedule_store_test.go`, `backend/internal/advertising/delivery/schedule_http.go`.

**Modificar:** `backend/internal/advertising/delivery/store.go`, `backend/internal/advertising/delivery/http_contract_test.go`, `backend/cmd/api/main.go`, `backend/api/openapi.yaml`.

**Interfaces:** rutas, entradas y respuestas definidas en la sección 4; preview y mutación comparten validación y cálculo, pero solo la mutación cambia inventario.

- [ ] Implementar preview a partir de todas las reservas de la publicación y de la selección solicitada.
- [ ] Implementar la secuencia transaccional de la sección 5, incluyendo auditoría e idempotencia.
- [ ] Validar material y permisos dentro del servidor; cubrir restricciones de fecha y franjas.
- [ ] Añadir errores estructurados con horas conflictivas y versión actual cuando corresponda.
- [ ] Probar rollback cuando una hora de una programación extensa está ocupada.
- [ ] Probar dos guardados concurrentes compitiendo por la última parte.
- [ ] Probar respuesta perdida tras commit y recuperación sin duplicar reservas.
- [ ] Medir máximo de 8784 horas con capacidad máxima; registrar duración y filas afectadas.

**Entregable:** editar horario y reservas en una operación indivisible; endpoints antiguos siguen siendo compatibles.

### Tarea 4. Edición de fechas sin pérdida de intención

**Crear:** `admin/src/adScheduleEdit.ts`, `admin/src/adScheduleEdit.test.ts`, `admin/src/components/AdPublicationSchedule.tsx`.

**Modificar:** `admin/src/components/AdSaleWizard.tsx`, `admin/src/commercial.ts`, `admin/src/operationsApi.ts`, `admin/src/adDraftState.ts`, `admin/src/adSaleDates.ts`, `admin/src/adSaleWindow.ts`.

- [ ] Definir tipos TypeScript equivalentes al contrato de programación.
- [ ] Conservar regla original al cargar y ampliar fechas; soportar horarios antiguos explícitos.
- [ ] Mantener cantidades existentes con `preserve`; solicitar cantidad para horas nuevas si no existe una regla persistida.
- [ ] Normalizar instantes con `Date.parse` para comparar; nunca comparar cadenas de formatos diferentes.
- [ ] Sustituir la secuencia guardar/liberar/reservar por el endpoint atómico para edición.
- [ ] Retirar los caminos `releaseConflictingBookings` y `resolveBookingConflict` del editor al migrar todos sus consumidores.
- [ ] Guardar solicitud pendiente completa para reintentos; no reemplazarla con una solicitud nueva hasta conocer el resultado.
- [ ] Incluir ID, versión, horario, cantidad y exclusividad en la invalidación de disponibilidad.
- [ ] Conservar borrador ante conflicto de versión y permitir comparación antes de reintentar.

Prueba unitaria del principio de identidad temporal, en `adScheduleEdit.test.ts`:

```ts
import { expect, it } from "vitest";
import { hourKey } from "./adScheduleEdit";

it("reconoce la misma hora con distintos offsets", () => {
  expect(hourKey("2026-10-05T18:00:00-05:00"))
    .toBe(hourKey("2026-10-05T23:00:00.000Z"));
});
```

Implementación de esa función pura:

```ts
export function hourKey(value: string): number {
  const instant = Date.parse(value);
  if (!Number.isFinite(instant)) throw new Error("Hora inválida");
  return instant;
}
```

### Tarea 5. Retiro con historial y permisos coherentes

**Crear:** `backend/internal/advertising/delivery/withdrawal.go`, `backend/internal/advertising/delivery/withdrawal_test.go`, `admin/src/components/AdPublicationDeleteDialog.tsx`.

**Modificar:** `backend/internal/advertising/delivery/http.go`, `backend/internal/advertising/delivery/store.go`, `backend/internal/advertising/delivery/engine.go`, `backend/internal/advertising/delivery/reporting.go`, `backend/cmd/api/main.go`, `admin/src/components/CommercialAds.tsx`.

- [ ] Implementar retiro transaccional con versión, idempotencia, actor y auditoría.
- [ ] Incorporar el filtro de retiradas a consultas de listado y a cualquier búsqueda administrativa de publicaciones que se localice por `ad_orders`.
- [ ] Revisar selección, autorización y reintentos para impedir nuevas entregas después del retiro.
- [ ] Conservar confirmaciones tardías y evidencias de oportunidades anteriores.
- [ ] Diferenciar permisos de retiro y eliminación física del material según las reglas existentes.
- [ ] Mostrar diálogo con nombre, impacto real y conservación del historial.
- [ ] Probar una publicación sin actividad, otra con confirmaciones y otra con oportunidad en curso.
- [ ] Verificar que otra publicación con la misma imagen continúa intacta.

### Tarea 6. Listado, agenda y resumen comprensibles

**Crear:** `admin/src/components/AdScheduleSummary.tsx`, `admin/src/components/AdScheduleAvailability.tsx`.

**Modificar:** `admin/src/components/CommercialAds.tsx`, `admin/src/components/AdInventoryCalendar.tsx`, `admin/src/adSaleSummary.ts`, `admin/src/adSaleSummary.test.ts`, `admin/src/styles.css`, `admin/src/operations.css`.

- [ ] Aplicar el listado y editor especificados en la sección 7.
- [ ] Agrupar horas consecutivas por día y respetar franjas separadas.
- [ ] Calcular días efectivos con horas seleccionadas, distintos de días del periodo general.
- [ ] Mostrar conservación, ampliación, liberación y conflictos con texto visible.
- [ ] Mostrar porcentajes por hora cuando las capacidades varían; no usar un porcentaje global falso.
- [ ] Derivar próxima franja de fechas y horas reales, con estado del material y publicación.
- [ ] Añadir estados de carga, error, pendiente de recuperación y éxito confirmado.
- [ ] Revisar teclado, contraste y reflujo a 360, 768 y 1280 px.

### Tarea 7. Regresión completa y documentación

**Crear:** `admin/e2e/publication-schedule-edit.spec.ts`, `admin/e2e/publication-withdrawal.spec.ts`.

**Modificar:** `admin/e2e/run.mjs`, `admin/e2e/README.md`, `backend/api/audience-advertising.md`, `backend/api/openapi.yaml`.

- [ ] Añadir ambos archivos al listado predeterminado del ejecutor E2E; actualmente este usa una lista explícita.
- [ ] Ejecutar matriz de la sección 9 y registrar evidencia de interfaz, API y base aislada.
- [ ] Actualizar documentación de reserva aditiva frente a programación declarativa.
- [ ] Documentar la hora en curso, fin exclusivo, retiro y conservación de resultados.
- [ ] Construir frontend y verificar compatibilidad de API antes de preparar despliegue.

## 9. Matriz de aceptación

| Caso | Resultado obligatorio |
|---|---|
| Guardar exactamente el mismo horario | Cero nuevas reservas; mismo estado y cantidad. |
| Ampliar 5–10 a 5–15 | Conserva 5–10, reserva diferencias del 11–15. |
| Horas propias sin espacio libre | Se guardan sin falso conflicto si no aumenta la cantidad. |
| Dos anuncios con la misma imagen | Solo las reservas del mismo `order_id` cuentan como propias. |
| Una parte propia y espacio libre | Guardar no duplica la parte propia. |
| Aumentar de una a dos partes | Se agrega únicamente una por hora. |
| Disminuir de dos a una | Se libera únicamente el excedente futuro propio. |
| Exclusividad con capacidad variable | Cada hora usa su capacidad real. |
| Reducir o desplazar el periodo | Libera futuras fuera del nuevo rango, incluso si no aparecen en la consulta del calendario. |
| Conflicto en una hora añadida | Rollback total; horario anterior intacto. |
| Dos administradores | Nunca sobrevender; conflicto accionable para quien pierde la carrera. |
| Doble clic o respuesta perdida | Un solo efecto persistido. |
| Mismo request_id con otro contenido | Conflicto; no ejecutar otra mutación. |
| Lunes a viernes al ampliar | Mantiene lunes a viernes; no agrega fines de semana. |
| Publicación antigua irregular | Horas originales intactas; nuevas horas explícitas en el resumen. |
| Franja 22:00–02:00 | Indica inicio y fin en días distintos y respeta excepciones por fecha local. |
| Último día seleccionado | Incluido en agenda; final técnico exclusivo coherente. |
| Distintos formatos ISO | Se reconoce el mismo instante. |
| Material con fecha de vencimiento | Explica exactamente qué horas quedan fuera; no activa cobertura parcial silenciosa. |
| Cambiar nombre o precio | No altera inventario ni regla de horario. |
| Pausada editada | Sigue pausada. |
| Eliminar con apariciones | Retirada del listado, resultados intactos, sin nuevas autorizaciones. |
| Retirar con respuesta perdida | Reintento seguro y mismo resultado. |
| Imagen compartida | Otras publicaciones y destinos intactos. |
| Error de red al consultar | Muestra error; no disponibilidad ficticia. |
| Más de 31 días | Guardado atómico bajo límites del nuevo endpoint. |
| Teclado y pantalla estrecha | Todos los campos, errores y acciones alcanzables y legibles. |

## 10. Validación prevista y orden de entrega

Comandos a ejecutar durante la implementación, desde los directorios indicados:

```sh
# En backend/, con TEST_DATABASE_URL apuntando a PostgreSQL de pruebas:
go test ./internal/advertising/delivery/... ./internal/advertising/adapters/... ./api/...

# En admin/:
npm test
npm run build

# En admin/, con CHROME_BIN configurado:
npm run test:e2e -- publication-schedule-edit.spec.ts publication-withdrawal.spec.ts
npm run test:e2e
```

Esperado: pruebas aprobadas, frontend compilado y E2E sobre el proyecto aislado `tcgo-ads-e2e`. Si falta `TEST_DATABASE_URL`, las pruebas Go que necesitan base se omiten; esa salida no constituye validación de atomicidad ni concurrencia. El ejecutor E2E arranca su propio entorno y no debe sustituirse por la base real.

Orden de entrega: migración compatible y backend, luego editor, retiro, claridad visual y regresión completa. Separar commits por tarea cuando se ejecute el plan. No publicar frontend que invoque endpoints aún ausentes.

Ante problemas tras desplegar: volver al frontend anterior conservando las columnas nuevas y los datos. No ejecutar una migración destructiva de reversión sobre reglas o historial ya creados.

## 11. Definición de terminado

- [ ] El usuario puede editar una publicación y ampliar fechas sin competir con sus propias reservas.
- [ ] El servidor valida conflictos reales y nunca deja una reprogramación aplicada a medias.
- [ ] Días, franjas, excepciones y cantidades actuales sobreviven al abrir y guardar el editor.
- [ ] Se puede retirar una publicación con o sin apariciones previas y consultar su historial.
- [ ] La lista y el editor explican fechas, días, horas de Perú, duración de aparición, frecuencia y destino.
- [ ] El resumen diferencia horas conservadas, nuevas y retiradas antes de guardar.
- [ ] Los casos de prueba se ejecutan sin omisiones críticas y se documentan los resultados.
- [ ] El usuario puede contestar sin ayuda: «¿cuándo puede aparecer?», «¿qué estoy cambiando?» y «¿qué ocurrirá al eliminarla?».

**Estado de este documento (03/10/2026):** implementados la reprogramación transaccional, la vista previa de capacidad, la regla semanal persistida, el retiro con historial y las mejoras del editor y listado. Pasaron las pruebas de Go con PostgreSQL aislado, los 200 casos de Vitest, la compilación del panel y el caso de 8784 horas. La reproducción E2E en navegador y la revisión visual en varios anchos siguen pendientes porque el entorno no dispone de Chrome/Chromium.
