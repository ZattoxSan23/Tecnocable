# Ventas publicitarias, franjas y consumo Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking. Este documento es un plan: su elaboración no autoriza cambiar las reglas comerciales sin comunicar la decisión descrita abajo. La ejecución ordinaria puede realizarse en esta sesión sin delegación.

**Goal:** Vender publicidad con una promesa comprensible y verificable, resolver el cruce entre consumo acumulado y horario contratado, y reorganizar la web para crear, seguir y recuperar ventas sin confundir reservas con apariciones.

**Architecture:** Conservar la API Go como autoridad de frecuencia, horario, reparto y confirmación; compartir una evaluación temporal entre selección, autorización, revisión, diagnóstico y simulación. Mantener una sola cadencia por perfil en Android, LG y Samsung, con pruebas de concurrencia e idempotencia y cambios aditivos del contrato HTTP.

**Tech Stack:** Go, PostgreSQL, Redis, React, TypeScript, Vite, Vitest y el ejecutor E2E existente con Chromium/CDP y Docker Compose aislado. No incorporar motores de anuncios, librerías de calendario ni herramientas de automatización nuevas para resolver este alcance.

## Global Constraints

- Este encargo solicita auditoría, pruebas y plan. No implementar las correcciones productivas como parte de la generación del documento.
- Toda hora que ve el operador se expresa en `America/Lima`; la base y los contratos HTTP conservan timestamps con zona. Las franjas son `[inicio, fin)`.
- La frecuencia vigente admite 3.600, 7.200, 10.800 o 14.400 segundos. No reducir silenciosamente el mínimo de una hora de consumo.
- Contar solo reproducción acreditada por servidor, en primer plano y con lease válido; pausa, buffering, apagado, catálogo y avance de fotogramas no generan minutos de consumo.
- Mantener el acumulado al cambiar de video, canal o dispositivo dentro del mismo perfil; deduplicar reproducciones simultáneas de ese perfil. No trasladar el acumulado entre perfiles.
- La espera continua al iniciar/reanudar sigue siendo configurable entre 30 y 300 segundos. En los escenarios auditados se usaron 120 segundos.
- No entregar fuera del horario vendido ni recuperar anuncios vencidos a costa de una empresa que compró la hora siguiente.
- Una parte reservada no equivale a una aparición, un perfil no equivale a una persona y estar conectado no equivale a estar apto para recibir un anuncio.
- Conservar la confirmación actual: dos segundos continuos con al menos la mitad del banner visible; exposición autorizada o imagen descargada no son resultados facturables.
- No cobrar, facturar, devolver dinero ni modificar acuerdos automáticamente. El importe actual es un registro del acuerdo comercial.
- Mantener idempotencia de guardado/reservas, versiones concurrentes, exclusividades y evidencia tardía. No borrar resultados históricos ni reiniciar contadores al reprogramar.
- Las pruebas deben ejecutarse con datos desechables. No usar cuentas, ventas ni perfiles del hogar para fabricar resultados.
- El workspace contiene cambios anteriores extensos. No hacer `reset`, limpiezas ni commits que incluyan trabajo ajeno al alcance.

## 1. Decisión de producto que guía el plan

### Significado recomendado de «un espacio»

Un espacio será una **participación de las oportunidades aptas de una franja**. Cuatro anunciantes A/B/C/D que compran una parte de cuatro no obtienen cuatro anuncios por TV: se turnan las oportunidades disponibles. Con cuatro oportunidades homogéneas, el reparto puede ser A, B, C, D en cuatro perfiles; con una oportunidad solo hay una empresa seleccionada; con cero oportunidades puede haber cero apariciones para todas.

El 25 % describe la participación reservada en el reparto, no un porcentaje garantizado de TVs conectados ni de impresiones confirmadas. Diferencias de destino, restricciones de edad, fallos de carga y poco volumen pueden separar los resultados reales de ese porcentaje.

Para quien compra una cantidad concreta se usará **Apariciones confirmadas** o **Perfiles alcanzados**, con una fecha límite y una gestión explícita de entrega parcial. SHARE se ofrecerá como **Participación en una franja** y su ausencia de garantía numérica será visible antes de activar.

### El caso solicitado, sin ambigüedad

```text
Consumo acreditado antes de apagar:           20 min
Regreso a reproducción:                      19:40
Consumo pendiente para el siguiente ciclo:    40 min
Primer umbral si continúa reproduciendo:     20:20
Franja comprada por A/B/C/D:                  19:00–20:00
Resultado para ese perfil y esas ventas:     no corresponde entregarles a las 20:20
```

El consumo permanece; al alcanzar el umbral puede recibir una venta apta de la hora vigente. No se conserva una deuda publicitaria con una venta vencida. Tampoco se acumulan tres anuncios pendientes porque el perfil estuvo tres horas sin una campaña apta: se entrega uno y comienza otro ciclo.

Si la intención comercial fuese que **ese mismo TV vea algo antes de las 20:00**, debe elegirse otra regla: permitir una primera exposición tras la espera de entrada aunque no cumpla el intervalo, o vender una franja más amplia. Si la intención fuese que vea **las cuatro empresas**, se necesita un producto de tanda y sus propios límites de duración y frecuencia. Ambas opciones cambian la promesa actual; no se introducirán como un arreglo oculto.

Se consultó esta distinción al usuario durante la auditoría. Hasta recibir una preferencia distinta, este plan usa la interpretación de participación y mantiene una hora mínima de consumo.

## 2. Evidencia y problemas a resolver

Auditoría completa: [informe, capturas y escenarios](../../verification/advertising/2026-10-15/audit.md).

| Hallazgo comprobado | Implicación | Corrección prevista |
| --- | --- | --- |
| 20 minutos previos + regreso 19:40 → umbral 20:20 | La franja puede vencer sin anuncio para ese perfil | Explicación contractual y simulador dentro de la venta; seguimiento de entrega parcial |
| 40 oportunidades homogéneas → 10 selecciones para cada una de cuatro empresas | Los espacios reparten audiencia, no crean una tanda | Etiquetas y revisión con ejemplo de reparto |
| Un destino incompatible deja vacía su parte reservada | No es correcto mostrar «25 % de los espectadores» | Advertencia de destino, razones medibles y protección de reservas |
| A las 19:59:45 se selecciona un banner de 10 s, se rechaza al autorizar y se informa `READY` | Estados contradictorios y reservas inútiles | Evaluación temporal compartida y estado «No alcanza el tiempo» |
| El simulador solo recibe minutos, pausa y partes | No modela el caso planteado | Simulación de consumo anterior, sesiones, franjas y tiempos de espera |
| 19 filas de ventas generan 19 diagnósticos cada 15 s | Tabla extensa y hasta 76 consultas por minuto | Resumen por lote y diagnóstico detallado en una sola venta |
| Encabezado, buscador de catálogo y ayuda extensa preceden a la tarea | En móvil el formulario queda fuera de la primera pantalla | Jerarquía compacta, ayuda al lado del campo y navegación de anuncios clara |

La línea base pasó 230 pruebas unitarias web, 25 E2E de navegador y las suites Go de publicidad/audiencia con PostgreSQL real. También pasaron 4.000/8.000 señales, la competencia de 4.000 perfiles por una meta de 400 y una programación de 8.784 horas. Estos resultados no validan todavía las modificaciones de este plan.

## 3. Reglas de entrega que se conservarán y se harán visibles

1. **Reloj de consumo:** `watched_seconds - baseline` determina si el ciclo llegó al intervalo guardado. No usar hora de pared, posición del video ni un contador JavaScript local como autoridad.
2. **Reloj de venta:** seleccionar y autorizar solo en la intersección de fechas del pedido, horas seleccionadas, límites del material y días locales.
3. **Espera de entrada:** incluso con deuda de consumo cumplida, el video actual debe acreditar la espera continua. Cambiar de canal mantiene el acumulado pero puede reiniciar esta espera; la web debe explicarlo.
4. **Cierre seguro:** deben caber el margen actual de autorización de 15 segundos y `display_seconds` antes del fin efectivo. Mantener el criterio estricto actual: si la presentación terminaría exactamente en el límite, no autorizar. Simulador, reservas y diagnóstico deben usar el mismo criterio.
5. **Consulta y evidencia:** heartbeats y selección de 30 s producen latencia. La simulación mostrará el umbral lógico y un margen de consulta de hasta un ciclo de heartbeat más un ciclo de consulta; carga/red pueden añadir demora y no tienen una garantía absoluta.
6. **Reparto:** reservar una parte de cuatro no crea tiempo de pantalla ni espectadores. No prestar una reserva exclusiva incompatible a otra empresa sin un producto contractual de inventario compartido definido por separado.
7. **Cuotas:** `confirmed + reserved` no puede superar la meta. Las inciertas forman parte de `reserved`; no restarlas dos veces. REACH cuenta cada perfil una sola vez en el contrato.
8. **Fallos:** antes de autorizar, una carga fallida libera la reserva y conserva el consumo. Después de autorizar puede existir una exposición incierta; cerrar el ciclo protege la frecuencia del espectador y no inventa una impresión.
9. **Vencimiento:** ningún nuevo anuncio empieza después del horario. Una evidencia válida de una exposición anterior puede confirmarse tarde conservando la atribución y sin duplicar cobros.
10. **Recuperación:** continuar una cuota vencida requiere una reprogramación auditada del mismo pedido, conservando meta, precio y contadores. SHARE no tiene «vistas adeudadas» si no se vendió una cantidad de vistas.

## 4. Organización propuesta de Anuncios

La navegación será `Resumen · Ventas · Calendario · Materiales · Resultados · Configuración`. **Nueva venta** será el botón principal, no una pestaña permanente adicional. Se conservarán enlaces directos a una venta y la protección de borradores.

| Vista | Contenido principal | Acción principal |
| --- | --- | --- |
| Resumen | En curso, próximas franjas, ventas con entrega parcial, material bloqueado y exposiciones inciertas | Nueva venta |
| Ventas | Empresa, nombre, producto, horario, avance, estado comercial y estado de entrega resumido | Abrir detalle |
| Calendario | Horas Lima, capacidad por hora, partes propias/ajenas/libres y cobertura parcial de la hora actual | Reservar o reprogramar según contexto |
| Materiales | Imagen/GIF, versión y ventas que la usan; no repetir calendario comercial | Crear o elegir material |
| Resultados | Confirmadas, perfiles únicos, pendientes, inciertas, extras y razones observadas | Consultar y exportar el mismo corte |
| Configuración | Cadencia global, espera de entrada y capacidad futura; edición solo Super Admin | Revisar impacto y guardar |

El detalle de una venta tendrá `Acuerdo · Horario y reservas · Entrega · Resultados · Historial`. Una única sección Entrega mostrará el diagnóstico amplio. La lista mostrará una frase por estado y una acción principal; las acciones secundarias irán en un menú accesible.

### Asistente de nueva venta en cuatro pasos

1. **Empresa y compra:** anunciante, nombre, producto y meta si corresponde. Tres opciones con ejemplos concretos; no seleccionar una meta numérica por defecto.
2. **Anuncio y destino:** elegir/subir imagen, duración visible, reproducción/catálogo y contenido. Mostrar si el destino limita la audiencia; copiar material compartido al cambiar reglas que afectan otras ventas.
3. **Fechas, participaciones y viabilidad:** calendario, partes/exclusividad para SHARE, disponibilidad y simulación del espectador. Precio y máximo por perfil en una sección comercial compacta, con opciones avanzadas plegadas.
4. **Revisión y activación:** términos exactos, porcentaje reservado por hora, política vigente, resultados no garantizados, bloqueos/advertencias y resumen del caso tardío. Botones claros: Guardar borrador y Activar venta.

El resumen lateral mostrará solo empresa, producto, material, fechas, partes/meta y precio. En móvil se reducirá a un resumen desplegable. La ayuda se colocará junto a los campos; se retirará el bloque global «¿Qué hará este control?» de la cabecera de Anuncios y se conservará ayuda accesible sin repetir párrafos.

### Textos que deben verse antes de activar

- «1 de 4 participaciones: 25 % del reparto de oportunidades aptas de esta hora. Puede haber cero apariciones si no hay oportunidades.»
- «Una hora de consumo puede completarse después de tu franja. Ejemplo: 20 min acumulados + regreso a las 19:40 → umbral a las 20:20.»
- «La capacidad reservada asegura participación en el reparto; la audiencia y las confirmaciones se miden durante la entrega.»
- «Meta: 400 apariciones confirmadas hasta el … . Si vence con saldo, revisa los resultados y acuerda una reprogramación.»
- «Regla de espectadores: una oportunidad por cada 60 min de reproducción acreditada y al menos 2 min continuos al iniciar el video», sustituyendo ambos valores por la política actual.

## 5. Mapa de archivos y responsabilidades

| Área | Archivos existentes a modificar | Archivos nuevos previstos |
| --- | --- | --- |
| Evaluación temporal | `backend/internal/advertising/delivery/engine.go`, `diagnostics.go`, `readiness.go`, `schedule_preview.go`; `domain/playback_window.go` | `delivery/window.go`, `delivery/window_test.go` |
| Simulación | `delivery/http.go`, `backend/cmd/api/main.go`, `backend/api/openapi.yaml` | `delivery/simulation.go`, `simulation_test.go`, `simulation_http_test.go` |
| Observabilidad | `delivery/engine.go`, `diagnostics.go`, `reporting.go` | `delivery/decisions.go`, `decisions_test.go`; `migrations/000050_ad_delivery_review_and_diagnostics.sql` |
| Revisión comercial | `delivery/model.go`, `store.go`, `readiness.go`, `http.go` | `delivery/sale_review.go`, `sale_review_test.go` |
| Reprogramación | `delivery/schedule_store.go`, `schedule_preview.go`, `schedule_history.go`; `admin/src/adScheduleChange.ts` | Pruebas de reprogramación de cuota en `schedule_store_test.go` |
| Estructura web | `admin/src/components/CommercialAds.tsx`, `AdSaleWizard.tsx`, `AdDeliveryStatus.tsx`, `AdSettings.tsx`, `AdResults.tsx`, `AdInventoryCalendar.tsx`; `admin/src/main.tsx`, `operations.css`, `commercial.ts`, `adSaleSummary.ts`, `adActionHelp.ts` | `components/AdSaleDetail.tsx`, `AdSaleSimulation.tsx`, `AdSaleReview.tsx`, `adSimulation.ts` y sus pruebas |
| Regresión | `admin/e2e/wizard.spec.ts`, `advertising.spec.ts`, `campaign-edit.spec.ts`; `.dockerignore` | `admin/e2e/ad-window-scenarios.spec.ts` |

El número 000050 es el siguiente disponible al preparar este plan; comprobarlo otra vez antes de ejecutar la migración. No crear nuevas capas, colas ni servicios para esta funcionalidad.

## 6. Tareas de implementación y verificación

### Task 1: Unificar la decisión temporal y corregir el falso «lista»

**Files:** crear `delivery/window.go` y `window_test.go`; modificar `engine.go`, `diagnostics.go`, `readiness.go`, `schedule_preview.go` y `domain/playback_window.go` en las rutas del mapa anterior.

**Interfaces:** consume `Order`, `domain.Campaign`, hora y madurez; produce `WindowDecision` usado por los cuatro recorridos. El resultado no cuenta audiencia ni confirma impresiones.

```go
type WindowDecision struct {
    Allowed bool
    Reason string
    EndsAt time.Time
}

func AssessWindow(now time.Time, order Order, campaign domain.Campaign, maturity int) WindowDecision {
    end := now.Truncate(time.Hour).Add(time.Hour)
    if order.EndsAt.Before(end) { end = order.EndsAt }
    if !campaign.EndsAt.IsZero() && campaign.EndsAt.Before(end) { end = campaign.EndsAt }
    allowedHour := len(order.AllowedHours) == 0
    for _, hour := range order.AllowedHours {
        if hour.Equal(now.Truncate(time.Hour)) { allowedHour = true; break }
    }
    if now.Before(order.StartsAt) || !now.Before(order.EndsAt) || !allowedHour {
        return WindowDecision{Reason:"OUTSIDE_WINDOW", EndsAt:end}
    }
    if campaign.DisplaySeconds < 3 || campaign.DisplaySeconds > 30 {
        return WindowDecision{Reason:"INVALID_MATERIAL", EndsAt:end}
    }
    if !campaign.Matches(now, domain.PlacementPlayback, maturity) {
        return WindowDecision{Reason:"CAMPAIGN_NOT_ELIGIBLE", EndsAt:end}
    }
    latestEnd := now.Add(time.Duration(15+campaign.DisplaySeconds)*time.Second)
    if !latestEnd.Before(end) || !campaign.Matches(latestEnd, domain.PlacementPlayback, maturity) {
        return WindowDecision{Reason:"INSUFFICIENT_WINDOW_TIME", EndsAt:end}
    }
    return WindowDecision{Allowed:true, Reason:"WINDOW_OPEN", EndsAt:end}
}
```

- [ ] Escribir primero pruebas para 19:59:34/35/45 con banner de 10 s, fin exactamente 20:00, material con fin anterior y franja no seleccionada. El caso de 19:59:45 debe fallar hoy si se espera que Select no reserve y que diagnóstico no diga READY.
- [ ] Ejecutar `go -C backend test ./internal/advertising/delivery -run 'TestWindow|TestDiagnostics|TestAuthorizationCannotRunPastContractHour' -count=1` con base de pruebas y comprobar el fallo esperado.
- [ ] Integrar `AssessWindow` antes de reservar y antes de marcar READY; mantener revalidación bajo bloqueo en Authorize. Usar una única función de criterio estricto en preview y disponibilidad de material. No sustituir las comprobaciones de destino, cuota, estado, ownership o publicación.
- [ ] Exponer `INSUFFICIENT_WINDOW_TIME` en la web como «No alcanza el tiempo restante de esta franja»; mantener «Disponible para recibir oportunidades» distinto de «En pantalla».
- [ ] Repetir las pruebas anteriores y el caso de auditoría; revisar que no se cree una reserva nueva sin posibilidad temporal de autorización.

### Task 2: Simular consumo, sesiones y horario con las reglas reales

**Files:** crear `delivery/simulation.go`, `simulation_test.go`, `simulation_http_test.go`; modificar `delivery/http.go`, `backend/cmd/api/main.go`, `backend/api/openapi.yaml`.

**Interfaces:** endpoint administrativo de solo cálculo `POST /v1/admin/ads/simulate`; permiso existente de gestión de catálogo. Consume un pedido propuesto, una campaña existente y segmentos hipotéticos; produce una explicación sin escribir inventario, ciclos, audiencia ni resultados.

```go
type SimulationSegment struct {
    PlaybackKey string `json:"playback_key"`
    StartsAt time.Time `json:"starts_at"`
    EndsAt time.Time `json:"ends_at"`
    State string `json:"state"`
    Foreground bool `json:"foreground"`
}
type SimulationRequest struct {
    Order Order `json:"order"`
    PriorCycleSeconds int `json:"prior_cycle_seconds"`
    CycleIntervalSeconds int `json:"cycle_interval_seconds,omitempty"`
    Segments []SimulationSegment `json:"segments"`
}
type SimulationResult struct {
    PolicyVersion int `json:"policy_version"`
    IntervalSeconds int `json:"interval_seconds"`
    EntryGraceSeconds int `json:"entry_grace_seconds"`
    FrequencyDueAt *time.Time `json:"frequency_due_at"`
    EarliestPresentationAt *time.Time `json:"earliest_presentation_at"`
    WithinSoldWindow bool `json:"within_sold_window"`
    Reason string `json:"reason"`
    PollBudgetSeconds int `json:"poll_budget_seconds"`
    GuaranteedPerProfile bool `json:"guaranteed_per_profile"`
}
```

Reglas del cálculo: ordenar y validar hasta 100 segmentos no solapados y un horizonte máximo de siete días; sumar únicamente PLAYING/foreground; reiniciar continuidad en pausa/buffering/background/cambio de `playback_key`; mantener la deuda de consumo. `playback_key` identifica sesiones hipotéticas, no un lease real. `cycle_interval_seconds=0` usa la política actual; si se indica otro valor, solo admitir las cuatro duraciones existentes y etiquetar el resultado como un supuesto del ciclo anterior. Ese valor nunca cambia la política de entrega real.

El primer candidato exige simultáneamente frecuencia y continuidad. Aplicar `AssessWindow` y las horas del pedido al candidato; si cae en una hora excluida, buscar la siguiente ventana dentro de los segmentos declarados sin borrar la deuda. Si vence la venta antes de esa ventana, devolver `earliest_presentation_at=null`. `poll_budget_seconds=60` expresa el margen nominal de dos consultas de 30 s, no un límite de red. Esta simulación es temporal: no pronostica selección de empresa, compatibilidad de un perfil real ni alcance. La revisión comprueba destino y restricciones por separado.

Ejemplo del contrato para el caso central:

```json
{
  "policy_version": 1,
  "interval_seconds": 3600,
  "entry_grace_seconds": 120,
  "frequency_due_at": "2026-10-17T01:20:00Z",
  "earliest_presentation_at": null,
  "within_sold_window": false,
  "reason": "FREQUENCY_AFTER_SOLD_WINDOW",
  "poll_budget_seconds": 60,
  "guaranteed_per_profile": false
}
```

- [ ] Crear pruebas con los cinco consumos previos del informe, pausas, dos sesiones, cambio de canal, fin exclusivo y segmento que se interrumpe antes del umbral. Verificar que la simulación no altera el número de pedidos, oportunidades ni reservas.
- [ ] Ejecutar `go -C backend test ./internal/advertising/delivery -run TestSimulation -count=1`; verificar fallos por endpoint/cálculo ausente.
- [ ] Implementar un recorrido de segmentos en Go y reutilizar la evaluación de Task 1; validar límites/timestamps y devolver 400 legible para intervalos solapados o negativos.
- [ ] Comparar la respuesta con `Store.Select` sobre los mismos relojes en PostgreSQL desechable; ninguna diferencia de decisión temporal permitida.
- [ ] Publicar el contrato OpenAPI y conservar los endpoints TV actuales. No calcular una «previsión de vistas» multiplicando TVs conectados por partes: no existe ese denominador fiable.

### Task 3: Explicar por qué una venta no está apareciendo

**Files:** crear `delivery/decisions.go`, `decisions_test.go` y migración `000050_ad_delivery_review_and_diagnostics.sql`; modificar `engine.go`, `diagnostics.go`, `reporting.go`, `http.go`.

**Interfaces:** conservar `{item, server_time}` para clientes TV. Añadir medición administrativa con `observed_at`, `coverage` y razones; nunca presentar una falta de datos como cero oportunidades probado.

La migración agregará una tabla de muestras de decisiones posteriores al umbral, con una fila por ciclo/hora. No registrar cada poll como una oportunidad diferente:

```sql
CREATE TABLE ad_delivery_evaluations (
    cycle_id uuid NOT NULL,
    hour timestamptz NOT NULL,
    order_id uuid REFERENCES ad_orders(id),
    slot_number smallint,
    reason text NOT NULL,
    first_evaluated_at timestamptz NOT NULL,
    last_evaluated_at timestamptz NOT NULL,
    PRIMARY KEY (cycle_id, hour)
);
CREATE INDEX ad_delivery_evaluations_order_hour
ON ad_delivery_evaluations(order_id, hour);
```

Para el mismo ciclo/hora, actualizar la última razón conservando `first_evaluated_at`. Mostrar estas cifras como «ciclos observados», no personas ni solicitudes brutas. Conservar las muestras siete días y purgar en el mantenimiento existente; no guardar PIN, tokens, URL de media ni datos del anunciante duplicados. Datos históricos anteriores a la instrumentación: `coverage=not_instrumented`, no fabricar retrospectivamente causas.

Diagnóstico actual: derivar perfiles PLAYING frescos de `audience_sessions`, deduplicados por perfil, junto con su reloj/ciclo para distinguir espera de frecuencia y espera de entrada. Resolver destinos con el contexto autorizado existente. Agregar por una venta abierta o por lote de IDs de una página; no una consulta extensa por fila cada 15 s.

Razones mínimas: `WAITING_PLAYBACK_INTERVAL`, `WAITING_ENTRY_GRACE`, `NO_FRESH_PLAYBACK`, `TARGET_MISMATCH`, `NO_RESERVED_PART`, `OTHER_RESERVED_PART`, `GOAL_RESERVED`, `PROFILE_CAP`, `OUTSIDE_WINDOW`, `INSUFFICIENT_WINDOW_TIME`, `GLOBAL_PAUSE`, `MATERIAL_UNAVAILABLE`. Una razón de espera de consumo es una condición del perfil observado, no un defecto de la venta.

- [ ] Probar que 20 consultas del mismo ciclo/hora producen una muestra; un segundo ciclo produce otra; sin reloj nuevo no inventa audiencia apta.
- [ ] Probar falta de destino, parte ajena, cuota reservada e instrumento no disponible. La suma de motivos no debe mostrarse como usuarios únicos si las categorías se solapan.
- [ ] Implementar escritura acotada y lectura agregada, sin añadir un bloqueo global de métricas. Mantener los locks comerciales actuales para la asignación.
- [ ] Verificar `go -C backend test ./internal/advertising/delivery -run 'TestDecision|TestDiagnostics|TestAnalytics' -count=1` y repetir carga mixta para medir el costo real.
- [ ] Añadir al informe web el período de cobertura de estas causas y mantener separado el histórico de impresiones confirmadas.

### Task 4: Guardar una promesa comercial explícita antes de activar

**Files:** modificar `delivery/model.go`, `store.go`, `readiness.go`, `http.go`; crear `sale_review.go` y `sale_review_test.go`; ampliar la misma migración aditiva y OpenAPI.

**Interfaces:** la revisión previa existente devolverá además `risk_codes`, `policy_version`, `interval_seconds`, `entry_grace_seconds` y `promise`. Activación/reprogramación reciben la versión revisada y los códigos reconocidos. El servidor genera la copia de términos y valida los códigos; no confiar en un texto de garantía enviado por el navegador.

Campos guardados de auditoría:

```sql
ALTER TABLE ad_orders
    ADD COLUMN delivery_terms jsonb,
    ADD COLUMN delivery_terms_reviewed_at timestamptz,
    ADD COLUMN delivery_terms_reviewed_by text;
```

Ejemplo de términos generado por servidor:

```json
{"version":1,"mode":"SHARE","promise":"ELIGIBLE_OPPORTUNITY_SHARE","guaranteed_per_profile":false,"policy_version":3,"interval_seconds":3600,"entry_grace_seconds":120,"acknowledged_risks":["NARROW_WINDOW","NO_IMPRESSION_GUARANTEE"]}
```

- [ ] Pruebas: una venta SHARE de una sola hora exige reconocer que puede entregar cero; IMPRESSIONS sin capacidad reservada advierte que depende de inventario libre; cambio de política/versiones invalida una revisión desactualizada; precios y métricas no pueden falsificarse con `delivery_terms`.
- [ ] Añadir advertencias concretas: `NARROW_WINDOW`, `NO_IMPRESSION_GUARANTEE`, `UNRESERVED_VOLUME`, `NARROW_TARGET`, `NO_AUDIENCE_EVIDENCE`, `POLICY_CHANGED`. No bloquear toda venta corta por definición; bloquear solo errores imposibles y exigir revisión explícita del riesgo comercial.
- [ ] Guardar términos al activar y registrar revisiones posteriores sin cambiar impresiones anteriores. Las ventas antiguas quedan con términos nulos y etiqueta «Acuerdo anterior: revisar condiciones»; no inventar aceptación histórica.
- [ ] Ejecutar `go -C backend test ./internal/advertising/delivery -run 'TestSaleReview|TestActivation|TestOrder' -count=1`.
- [ ] Mantener una transición compatible: desplegar primero campos/advertencias aditivos; exigir el reconocimiento nuevo solo al habilitar la web actualizada. Ningún pedido activo se desactiva por faltar el campo antiguo.

### Task 5: Recuperar una cuota vencida sin duplicar la venta

**Files:** `delivery/schedule_store.go`, `schedule_preview.go`, `schedule_history.go`, sus pruebas; `admin/src/adScheduleChange.ts`, `commercial.ts` y sus pruebas.

**Interfaces:** reutilizar `PreviewSchedule` y `ReprogramOrder` sobre el mismo `order_id`; no crear una segunda meta para el mismo saldo. El validador actual ya contempla modos diferentes de SHARE con partes cero: completar ese recorrido también en la web.

```ts
export function quotaBalance(sale: {
  goal: number; confirmed?: number; reserved?: number; uncertain?: number;
}) {
  const confirmed = sale.confirmed ?? 0;
  const reserved = sale.reserved ?? 0;
  return {
    remaining: Math.max(0, sale.goal - confirmed),
    availableToAssign: Math.max(0, sale.goal - confirmed - reserved),
    pending: reserved,
    uncertain: sale.uncertain ?? 0,
  };
}
```

- [ ] Probar meta 100, confirmadas 70, reservadas 10 de las cuales 3 inciertas: saldo 30, asignable 20; no 17. Probar confirmación tardía mientras se reprograma, cambio concurrente de versión y conflicto de capacidad con rollback completo.
- [ ] Añadir «Reprogramar entrega pendiente» para cuotas vencidas/no completadas. Mostrar viejo/nuevo horario, saldo y exposición incierta; confirmar el acuerdo sin cobro automático ni cambio de precio implícito.
- [ ] Conservar evidencias autorizadas, liberar reservas aún no iniciadas que salen del horario y registrar modificación. No alterar el timestamp original de impresiones anteriores.
- [ ] Para SHARE ofrecer «Reservar otra franja» como acuerdo nuevo o cambio deliberado de horario, sin llamar «saldo» a impresiones nunca contratadas.
- [ ] Ejecutar `go -C backend test ./internal/advertising/delivery -run 'TestReprogram|TestSchedule|TestAnalytics' -count=1` y `npm --prefix admin test -- src/adScheduleChange.test.ts`.

### Task 6: Reorganizar navegación, ventas y detalle

**Files:** `admin/src/components/CommercialAds.tsx`, `AdDeliveryStatus.tsx`, `admin/src/main.tsx`, `operations.css`; crear `AdSaleDetail.tsx` y pruebas de componentes.

**Interfaces:** mantener el borrador del asistente al navegar y los filtros actuales; el detalle consume el `Sale` seleccionado y las respuestas administrativas de Tasks 3–5. URLs o estado de navegación deben permitir volver a la lista conservando filtros y página.

```ts
type AdvertisingView = "overview" | "orders" | "inventory" | "materials" | "results" | "settings";
type SaleDetailTab = "agreement" | "schedule" | "delivery" | "results" | "history";
const advertisingNavigation = [
  ["overview", "Resumen"], ["orders", "Ventas"],
  ["inventory", "Calendario"], ["materials", "Materiales"],
  ["results", "Resultados"], ["settings", "Configuración"],
] as const;
```

- [ ] Probar navegación por teclado, retorno a filtros/página, venta inexistente, sesión vencida, lectura sin permiso de escritura y borrador sin guardar.
- [ ] Implementar lista compacta: empresa/nombre, producto, franja próxima/actual, avance y dos estados breves. Una llamada por lote para estado visible, pausada cuando la pestaña está oculta; un solo diagnóstico extenso en el detalle abierto.
- [ ] Quitar el buscador global de catálogo de la cabecera cuando la ruta activa sea Anuncios; mantener selección de contenido en el paso de destino. Sustituir la caja de ayuda global por ayudas locales identificadas con `aria-describedby`.
- [ ] Establecer una acción principal Nueva venta; acciones de fila Abrir detalle y menú secundario accesible. Separar Pausar, Cancelar y Retirar con consecuencias y confirmaciones ya existentes.
- [ ] Comprobar 1440×1000, 1024×768 y 390×844. En escritorio la primera fila debe estar visible sin desplazar; en móvil el primer campo útil de creación debe aparecer dentro de la primera pantalla tras el encabezado compacto. Sin scroll horizontal del documento, foco visible ni estados dependientes solo de color.
- [ ] Ejecutar `npm --prefix admin test` y `npm --prefix admin run build`; revisar capturas antes/después con los mismos datos de pruebas.

### Task 7: Integrar simulación y revisión en el asistente de venta

**Files:** `AdSaleWizard.tsx`, `commercial.ts`, `adSaleSummary.ts`, `adActionHelp.ts`; crear `AdSaleSimulation.tsx`, `AdSaleReview.tsx`, `adSimulation.ts` y pruebas.

**Interfaces:** `adSimulation.ts` tipa Task 2; los componentes muestran respuestas del servidor y cancelan la consulta anterior con `AbortController`. No reimplementar en TypeScript una segunda versión del motor temporal.

```ts
export const saleSteps = [
  "Empresa y compra", "Anuncio y destino",
  "Fechas y viabilidad", "Revisión y activación",
] as const;
export type SimulationStatus =
  | "idle" | "loading" | "ready" | "error";
export type SaleSimulationResult = {
  policy_version: number;
  interval_seconds: number;
  entry_grace_seconds: number;
  frequency_due_at: string | null;
  earliest_presentation_at: string | null;
  within_sold_window: boolean;
  reason: string;
  poll_budget_seconds: number;
  guaranteed_per_profile: false;
};
```

- [ ] Primero probar: previo 20 min, regreso 19:40, venta hasta20:00 muestra «El umbral cae a las20:20; esta franja no puede entregarle a ese espectador». El caso previo50 min muestra una posibilidad a las19:50, sin prometer selección ni confirmación.
- [ ] Mostrar una línea de tiempo con consumo previo, apagado/pausa, regreso, espera, umbral y fin vendido; alternativa textual accesible con los mismos valores. Añadir presets «Regresa tarde», «Ya cumplió la hora», «Se desconecta antes» y formulario editable.
- [ ] Ofrecer acción «Ampliar o elegir otra franja» que solo prepara el formulario; no reservar automáticamente. Mostrar comparación de partes por hora si varía la capacidad.
- [ ] Reducir a los cuatro pasos definidos y conservar recuperación de solicitudes/idempotencia. Mensajes de errores al lado de cada campo y resumen de errores enlazado al primer campo inválido.
- [ ] La revisión debe mostrar exactamente los términos que se guardarán: empresa, material, destino, duración, meta/participación, fechas Lima, precio y riesgos reconocidos. Si cambia política, material o horario después de simular, invalidar la simulación/revisión anterior.
- [ ] Ejecutar las pruebas de componentes y adaptar el E2E del asistente a cuatro pasos; comprobar que una respuesta tardía de simulación no reemplace un borrador nuevo.

### Task 8: Resultados, alertas y configuración coherentes

**Files:** `AdResults.tsx`, `AdDeliveryStatus.tsx`, `AdSettings.tsx`, `adSaleSummary.ts`, `commercial.ts`, `delivery/reporting.go` y pruebas.

**Interfaces:** mostrar las cifras del mismo `as_of` y filtros. Reporte histórico por hora de asignación actual, identificado como tal; no renombrarlo «hora vista» si no se cambia explícitamente la base temporal.

- [ ] Probar que la lista de ventas puede decir comercialmente Activa y en entrega Esperando perfiles aptos, sin contradecirse; sin datos usar «Sin medición suficiente», sin afirmar cero audiencia.
- [ ] Mostrar confirmadas, perfiles distintos, pendientes e inciertas como subconjunto de pendientes, extras sin cobro y saldo. CSV y pantalla deben conservar mismo corte y definiciones.
- [ ] En Resumen mostrar acciones concretas: cuota vencida parcial → reprogramar; material incompatible → revisar destino; no cabe presentación → próxima franja; pausa global → configuración; inciertas → resolver con evidencia.
- [ ] En Configuración distinguir intervalo de consumo, espera de entrada, segundos visibles y capacidad de reparto. Al cambiar política, mostrar ventas afectadas y que ciclos existentes conservan su intervalo hasta cerrarse; la simulación debe poder indicar ese intervalo anterior en sesiones ya iniciadas.
- [ ] Mantener precio comercial y facturación automática fuera de este flujo; no mostrar impresiones inciertas como facturadas.
- [ ] Ejecutar `npm --prefix admin test -- src/adSaleSummary.test.ts src/commercial.test.ts src/components/AdSettings.test.ts` y pruebas Go de reporting/diagnóstico.

### Task 9: Pruebas completas, despliegue y comprobación con los tres clientes

**Files:** nuevos casos en `delivery/engine_test.go`, `diagnostics_test.go`, `simulation_test.go`, `admin/e2e/ad-window-scenarios.spec.ts`; ampliar `admin/e2e/README.md` y `.dockerignore`.

**Interfaces:** conservar rutas y campos requeridos por Android/webOS/Tizen. Nuevos campos de diagnóstico y simulación son aditivos; ninguna app TV decide por su cuenta saltarse el intervalo.

- [ ] Incorporar los casos de la matriz siguiente como regresiones del comportamiento aprobado; convertir la caracterización de READY en un test de estado corregido.
- [ ] Agregar `.tools`, `webos/.simulator`, paquetes generados y capturas ajenas al build a `.dockerignore`, conservando los archivos que necesitan los Dockerfile del proyecto. Verificar que construir admin no envíe el SDK Samsung.
- [ ] Ejecutar las suites Go con PostgreSQL desechable y las 230 unitarias actuales más las nuevas; no aceptar como éxito una suite de integración omitida por faltar `TEST_DATABASE_URL`.
- [ ] Ejecutar E2E aislado con Chromium: crear cuatro empresas de una parte, revisar simulación, reservar, activar, observar resultados y recuperar entrega parcial. Probar 390/1024/1440 px y teclado.
- [ ] Ejecutar carga mixta de 4.000 perfiles, meta400, y ráfagas4.000/8.000. Comparar latencia con la línea base de la auditoría; investigar una regresión superior al20 % antes de habilitar telemetría sin límites. Este umbral es una comparación local, no un SLA.
- [ ] En Android, LG y Samsung: pausar/apagar/cambiar canal, volver con20 min acumulados y confirmar que el servidor conserva el reloj, no cuenta el apagado y no muestra un anuncio fuera de horario. Usar un reloj/fixture de staging o prueba aislada; no alterar la hora o los contadores de producción.
- [ ] Desplegar primero migración y API aditivas; después web; activar exigencia de revisión nueva tras comprobar compatibilidad. Hacer backup/rollback según el entorno real de despliegue; una reversión no elimina evidencia ni ventas.
- [ ] Entregar informe con pruebas ejecutadas, omitidas, capturas y límites conocidos. Revisar los cambios preexistentes antes de preparar cualquier commit o publicación.

## 7. Matriz de aceptación y casos límite

| Caso | Resultado requerido |
| --- | --- |
| 20 min previos, vuelta19:40, venta19–20 | Simulación explica20:20; no entrega tardía ni descuenta una vista a A/B/C/D |
| 40 min previos, umbral20:00 | Fuera de horario por fin exclusivo |
| 50 min previos, umbral19:50 | Puede seleccionar una empresa si hay reproducción fresca, espera cumplida y destino compatible |
| Ya cumplió60 min, reinicia19:40 | Esperar entrada continua configurada; no anuncio instantáneo |
| Pausa o TV apagada | Cero crédito durante ese tiempo, deuda conservada |
| Buffering prolongado | No adelantar frecuencia ni continuidad |
| Adelantar película40 min | No sumar40 min de consumo |
| Dos videos del mismo perfil a la vez | Contar unión temporal, no duplicar consumo ni ads del mismo ciclo |
| Otro perfil del hogar | Reloj independiente; REACH cuenta perfiles y se etiqueta así |
| Cambio canal/video | Mantener reloj; explicar espera de entrada del nuevo playback |
| Cuatro empresas, un espectador apto | Un anuncio; no cuatro ni cuatro confirmaciones |
| Cuatro empresas,40 oportunidades homogéneas | Reparto nominal10/10/10/10 antes de fallos; confirmación por separado |
| Cuatro empresas, cero oportunidades | Cero apariciones posibles; no reportar entrega ni garantía cumplida |
| Destino de una empresa no coincide | No mostrar anuncio en contenido ajeno; registrar la razón y conservar su reserva |
| Todas las partes vendidas a SHARE | Cuota de volumen sin reserva no invade esas partes |
| Exclusividad4/4 o6/6 | Porcentaje de la capacidad real de cada hora; no número de TVs garantizado |
| Banner10 s a19:59:45 | No reserva nueva/autorización; diagnóstico indica falta de tiempo |
| Presentación termina exactamente20:00 | Rechazo coherente con criterio estricto actual en todos los recorridos |
| Ya visible antes del fin y confirmación llega después | Evaluar evidencia original; no tratar como nueva exposición fuera de horario |
| Imagen falla antes de autorizar | Liberar reserva, conservar consumo, no facturar |
| Pierde red después de autorizar | Marcar pendiente/incierta y reintentar evidencia idempotente; no inventar vista ni bombardear al perfil |
| Cuota100, confirmadas70, reservadas10, inciertas3 | Saldo30, nuevas asignables20; inciertas ya incluidas en10 |
| Reprogramación tras vencer | Mismo pedido/meta/resultados; nueva franja explícita y reservas atómicas |
| Cambio de precio/meta con exposición registrada | Preservar significado histórico, validar cuota comprometida y auditar |
| Cambio de política60→120 min | Ciclo iniciado conserva condición; siguiente usa nueva versión; revisión comercial muestra impacto |
| 23:00–01:00, excepción y día semanal | Horas Lima correctas, fin exclusivo y sin duplicados |
| Respuesta de guardado perdida/doble clic | Un pedido o reserva, request_id estable |
| Dos operadores ocupan última parte | Uno gana; el otro ve conflicto por hora y conserva borrador |
| Venta pausada/cancelada/material retirado | No nuevas autorizaciones incompatibles; conservar evidencia anterior válida |
| Usuario sin permisos de configuración | Consulta/simulación permitidas según rol; escritura rechazada por API |
| Móvil390 px y teclado | Sin desborde de documento, trabajo principal visible y foco recuperado al cerrar diálogos |
| Filtrar mientras llega respuesta antigua | Solo muestra el resultado del filtro/borrador actual |

## 8. Orden de ejecución y cierre

Prioridad P0: Tasks1–2 y definición comercial visible. Prioridad P1: Tasks3–8 para explicar y operar las ventas. Task9 acompaña cada entrega y cierra la validación. La migración se prepara una vez con los cambios aditivos acordados y se prueba antes de usar datos reales.

El éxito no es que todos los TVs vean todos los anunciantes a cualquier hora. El éxito medible es que la plataforma cumpla la frecuencia aprobada, entregue solo en ventanas válidas, registre lo que realmente se vio y explique antes de vender y durante la operación qué resultado se está comprando y por qué puede quedar pendiente.

## Autorrevisión del plan

- [x] Ejemplo20 min/19:40 cubierto con evidencia reproducida y tarea de simulación.
- [x] Diferencia entre participación, cuota y tanda definida sin prometer cuatro anuncios por TV.
- [x] Límite horario, carga/red, entrada, pausas, múltiples sesiones, cuotas, reprogramación y concurrencia incluidos.
- [x] Hallazgo READY respaldado por un test del motor real; corrección prevista sin cambiar frecuencia.
- [x] Archivos, contratos, códigos de motivo, comandos y resultados esperados indicados.
- [x] Organización web, móvil, accesibilidad, rendimiento y recuperación de borradores cubiertos.
- [x] No hay promesas de audiencia, cobros ni garantías inventadas; las incertidumbres se muestran.
- [x] No se implementaron cambios productivos durante esta fase de plan.
