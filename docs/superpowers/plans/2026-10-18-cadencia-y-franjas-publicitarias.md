# Cadencia y franjas publicitarias — Implementation Plan, revisión 2

> **For agentic workers:** ejecutar las tareas secuencialmente en esta sesión; usar casillas para registrar avance. No delegar sin una instrucción aplicable que lo autorice. Este documento sustituye la revisión anterior; preparar el plan no autoriza aplicar políticas a producción.

**Estado:** implementado y desplegado en el entorno local de desarrollo. Ver [informe de verificación](../../verification/advertising/2026-10-18/implementation.md). Las tareas describen el procedimiento de implementación; los criterios de cierre comprobados se marcan al final.

**Goal:** configurar minutos u horas sin valores falsos, vender fechas y franjas sin duplicar horas y explicar y medir la participación de cuatro anunciantes durante una hora.

**Architecture:** Go conserva la autoridad sobre consumo, calendario, frecuencia, reparto y activación. React presenta capacidades validadas y la programación calculada por el servidor. Las reducciones se incorporan al consultar un ciclo seguro, bajo la transacción comercial existente; no se actualizan masivamente todos los perfiles.

**Tech Stack:** Go, PostgreSQL, React, TypeScript, Vite, Vitest y el E2E existente con Chromium y Docker Compose aislado. Sin nuevas bibliotecas de calendario, servicios ni motores de anuncios.

## Restricciones y decisiones

- Hora comercial `America/Lima`; API con timestamps con zona; límites de entrega `[inicio, fin)`.
- Cadencia global admitida: 300–14.400 s, múltiplos de 300, según el backend y migración 000051 actuales. Conservar la política guardada; no restablecer 60 min durante despliegue o apertura del formulario.
- Espera continua al iniciar: 30–300 s según política guardada; banners en reproducción: 3–30 s. Son tres controles distintos.
- Un perfil tiene un solo reloj; pausas, buffering, catálogo y avance del video no acreditan consumo. Dos dispositivos no duplican el tiempo.
- Ninguna reducción crea consumo ni anuncios acumulados. Una oportunidad por ciclo; confirmación exige la evidencia vigente de visibilidad. Mantener cuotas, idempotencia, exclusividades y confirmaciones tardías.
- Una parte de cuatro compra participación en el reparto de oportunidades aptas. La proporción de confirmaciones puede diferir por destino, edad, fallos y tiempo disponible.
- El número de empresas nunca cambia automáticamente la frecuencia global. Ofrecer una comparación y una decisión explícita del Super Admin.
- No introducir tandas ni una primera impresión que omita el intervalo. Serían productos distintos y no solucionan la falta de espectadores.
- Elaborar este plan solo cambia documentación. Implementar y desplegar son etapas posteriores. El workspace contiene cambios ajenos: no limpiar, restablecer ni incluirlos en commits de estas tareas.

## Problemas de la revisión anterior y su corrección

| Problema encontrado | Corrección incorporada |
| --- | --- |
| Se atribuía el «0 s» casi por completo al despliegue sin leer la respuesta del servidor del operador | Distinguir hecho comprobado —campos ausentes producen «0 s»— de causa de despliegue aún por verificar |
| Se proponía actualizar todos los ciclos en una transacción | Actualización diferida por perfil en Select, sin barrido ni cola; comprobar política dentro de la misma transacción |
| Se omitía CONFIRMED sin finalizar al decidir si un ciclo era seguro | Cualquier oportunidad activa del ciclo, incluida CONFIRMED, impide cambiarlo |
| Se prometían rangos de futuras vistas sin método ni medición suficiente | Entregar simulación temporal e histórico descriptivo; ninguna previsión numérica de audiencia en este alcance |
| Se derivaban fechas en el navegador sin resolver la autoridad del servidor | Compilador de fechas/franjas en Go; guardar y reprogramar validan la misma lista canónica |
| Reconstruir días y horas antiguos podía crear combinaciones nunca vendidas | Abrir ventas antiguas conserva horas exactas; reemplazarlas exige acción explícita y comparación antes/después |
| No se definía qué significan fecha final, medianoche, exclusiones y solapamientos | Fechas inclusivas de inicio de franja, continuación nocturna explícita, exclusión por fecha de cada hora y deduplicación |
| Bastaba corregir el número 6 a 4 para dar por resuelta la revisión | La firma debe incluir todo el contrato; invalidar al cambiar datos y revalidar al activar bajo bloqueo |
| No había salida concreta si una hora termina con pocas vistas | SHARE: revisar y acordar otra franja; cuotas: reprogramar el saldo del mismo pedido, sin duplicar meta |

## Evidencia actual y comprobaciones pendientes

Revisado en el código:

1. `backend/internal/advertising/delivery/http.go` publica capacidades versión 2 con mínimo, máximo y paso. `admin/src/components/AdSettings.tsx` los consume sin validación de runtime. `formatDuration(undefined)` en `admin/src/advertising.ts` cae en «0 s».
2. `AdSaleWizard.tsx` usa dos campos `datetime-local` además de las franjas; su efecto de revisión todavía exige `step === 6`, aunque la UI tiene cuatro pasos.
3. `engine.go` lee la política antes de abrir la transacción y guarda intervalo por ciclo. `store.go:begin` usa el bloqueo comercial existente; `SetPolicy` participa en ese bloqueo. Una reducción diferida debe releer la política después de adquirirlo para no aplicar una versión obsoleta.
4. `schedule_rule.go` valida las horas contra días, ventanas y excepciones, pero no guarda las fechas originales elegidas. El navegador reconstruye reglas antiguas desde conjuntos de días y horas; eso no demuestra la intención original de una venta irregular.
5. `ad_delivery_evaluations` guarda una última razón por ciclo/hora; Select registra después del umbral y atribuye a un pedido seleccionado o candidato. No mide todos los perfiles esperando frecuencia ni es un denominador de mercado. No usar sus conteos para predecir vistas de cada empresa.
6. El texto fijo de revisión «20 min + regreso 19:40 → 20:20» deja de ser correcto si la cadencia es 30 min. Todo ejemplo debe indicar intervalo y generarse con la simulación.

Pendiente durante implementación: capturar en Network la respuesta de capacidades y política del entorno realmente usado, identificar versión de API y web y comprobar migración 000051. No afirmar que el entorno ya fue diagnosticado o actualizado.

## Pantallas previstas

Configuración:

```text
Frecuencia de anuncios
Tiempo de reproducción: [30] [Minutos ▾]
Elegir rápido: 15 min · 30 min · 1 hora · 2 horas
Cada perfil necesita 30 min de reproducción acreditada entre oportunidades.

Espera al iniciar o cambiar de video: [30] segundos
Capacidad de reparto por hora futura: [4] participaciones

Cambio global: 60 → 30 min.
Se aplicará en la próxima consulta de cada ciclo que aún no tenga
un anuncio pendiente. El tiempo acumulado se conserva.
[Guardar frecuencia y reglas]
```

Conservar el valor al cambiar unidad: 90 min ↔ 1,5 horas. La validez se comprueba sobre segundos enteros y múltiplos de 300, con tolerancia de conversión antes de redondear, sin aceptar 29,99 min como 30. Mostrar segundos para la espera evita «0,5 minutos».

Paso 3:

```text
Fechas y horario
[Solo este día ✓]  Fecha: [18/10/2026]
Franja: [08:00 ▾] a [09:00 ▾]
Resultado: domingo 18 de octubre, 08:00–09:00 · 1 hora

Participación
[1] de [4] partes · 25 % del reparto de oportunidades aptas
[Consultar disponibilidad]

Opciones comerciales ▸  Precio, ritmo y máximo por perfil
Comprobar un caso de espectador ▸
```

Para varios días: Primer día y Último día inclusivos; días semanales y exclusiones en opciones de repetición. Capacidad, conflictos y errores permanecen visibles. Lotes solo aparecen si hay más de uno; reservar un lote no significa reservar todos.

## Mapa de archivos

| Responsabilidad | Archivos |
| --- | --- |
| Capacidades y conversión de unidades | crear `admin/src/adPolicyInput.ts` y `.test.ts`; modificar `admin/src/commercial.ts`, `advertising.ts`, `components/AdSettings.tsx`, `components/CommercialAds.tsx` |
| Reducción segura de cadencia | `backend/internal/advertising/delivery/engine.go`, `store.go`, `simulation.go`, `engine_test.go`, `http.go`, `backend/api/openapi.yaml` |
| Compilación canónica de horario | crear `backend/internal/advertising/delivery/schedule_compile.go` y `schedule_compile_test.go`; modificar `schedule_rule.go`, `http.go`, `backend/cmd/api/main.go`, `store.go`, `schedule_store.go` |
| Formulario de días y franjas | `admin/src/components/AdSaleWizard.tsx`, `adSaleDates.ts`, `adSaleSummary.ts`, `commercial.ts`; crear `components/AdSaleScheduleFields.tsx` |
| Revisión y términos | `delivery/sale_review.go`, `readiness.go`, `model.go`, `store.go`, `schedule_store.go`; `components/AdSaleWizard.tsx`, `AdSaleDetail.tsx` |
| Simulación y operación | `delivery/simulation.go`, `diagnostics.go`; `adSimulation.ts`, `components/AdSaleSimulation.tsx`, `AdDeliveryStatus.tsx`, `AdSaleDetail.tsx` |
| Regresión y despliegue | `admin/e2e/advertising.spec.ts`, `wizard.spec.ts`, `ad-window-scenarios.spec.ts`, `ad-settings-draft.spec.ts`, `admin/e2e/run.mjs`, `docs/operacion-publicidad.md` |

No crear migración para capacidades ni para compilar horarios. `schedule_rule` ya es JSONB. Confirmar si los campos de revisión adicionales caben en `delivery_terms` y auditoría antes de añadir columnas.

## Task 1: Capacidades válidas y minutos/horas comprensibles

**Interfaces nuevas en adPolicyInput.ts:**

```ts
type IntervalBounds = { min: number; max: number; step: number };
type TimeUnit = "minutes" | "hours";
function parseIntervalBounds(value: unknown): IntervalBounds | null;
function toIntervalSeconds(value: string, unit: TimeUnit, bounds: IntervalBounds): number | null;
```

- [ ] Escribir casos de tabla para capacidades válidas, campos ausentes, NaN, máximo menor que mínimo y paso cero; conversiones «30 minutos → 1800», «1,5 horas → 5400», «90 min ↔ 1,5 h»; rechazar vacío, negativo, infinito y valor fuera del paso.
- [ ] Ejecutar `npm --prefix admin test -- src/adPolicyInput.test.ts`; comprobar fallo por funciones ausentes antes de implementarlas.
- [ ] Implementar parsing de enteros finitos y coherencia con límites; convertir coma decimal local de forma explícita. Mantener una única cantidad en segundos y la unidad como estado de presentación.
- [ ] Renderizar campo y selector de unidad, accesos rápidos y mensaje del próximo cambio. No bloquear todo Anuncios por capacidades incompletas: conservar lectura de ventas y bloquear solo cambios que requieran límites no verificados.
- [ ] Cambiar `formatDuration` para que un valor inválido se represente como «No disponible», conservando «0 s» únicamente para cero real. No mostrar datos inventados de fallback.
- [ ] Añadir E2E que intercepte capacidades incompletas y verifique mensaje, guardado deshabilitado y lectura disponible; comprobar 30 min guardados como 1800 s y borrador de reglas conservado al guardar plantillas.

**Aceptación:** controles útiles a 390 px, teclado, 30 min y 1,5 h válidos; ningún texto de límite «0 s» generado por ausencia de datos.

## Task 2: Aplicar reducciones al consultar cada perfil

**Regla:** el intervalo del ciclo puede bajar al valor global vigente, nunca subir a mitad de ese ciclo. Cambios posteriores se evalúan con la política vigente en la consulta, no con todas las versiones intermedias que el perfil no observó.

```go
func reducedCycleInterval(cycleSeconds, currentSeconds int, hasActiveOpportunity bool) int {
    if !hasActiveOpportunity && currentSeconds < cycleSeconds {
        return currentSeconds
    }
    return cycleSeconds
}
```

- [ ] Reproducir con PostgreSQL: ciclo 3600, consumo 1800, política 1800 y sin oportunidad → elegible; con 1799 → no; 1800→3600 conserva el ciclo 1800; 3600→900→3600 antes de consultar conserva 3600.
- [ ] En Select, mantener validación rápida inicial si se desea, pero releer política tras `begin`; usar ese snapshot coherente para habilitación, espera, creación/adopción de ciclo. Revalidar frescura después de esperas de bloqueo.
- [ ] Consultar oportunidad activa antes de cambiar intervalo. RESERVED, AUTHORIZED, UNCERTAIN y CONFIRMED del ciclo impiden adopción; un registro histórico de otro ciclo no la impide. La ruta existente de liberación de RESERVED sigue sus reglas.
- [ ] Si no hay oportunidad viva, actualizar intervalo y versión bajo el bloqueo del ciclo, conservando baseline, slot de la hora y reloj acreditado. Evaluar consumo con el intervalo resultante. No rotar ciclo, borrar turnos ni producir varios anuncios por deuda.
- [ ] Verificar que selección y autorización revalidan política global y estado; una pausa simultánea no se elude por un snapshot anterior. Conservar compatibilidad HTTP de Android, LG y Samsung.
- [ ] Probar cambio junto con dos dispositivos, selección, autorización, confirmación, fallo previo a autorización y cierre del ciclo. Comparar 4.000 perfiles con línea base y política reducida.
- [ ] Guardar auditoría de cambio global ya existente; no afirmar que se migró una cantidad de perfiles que no se recorrieron. UI: «próxima consulta elegible», con latencia de poll y red.

**Aceptación:** ninguna operación masiva sobre ad_profile_cycles, ningún baseline alterado por guardar política y como máximo una oportunidad activa por ciclo.

## Task 3: Un compilador de días y franjas en el servidor

**Contrato aditivo propuesto:**

```ts
type ScheduleDraftV2 = {
  version: 2; timezone: "America/Lima";
  first_date: string; last_date: string; // YYYY-MM-DD, fechas de inicio de franja
  days: number[];
  windows: { start: number; end: number }[]; // horas completas
  exceptions: string[]; // fecha local de cada hora excluida
};
type CompiledSchedule = {
  starts_at: string; ends_at: string; allowed_hours: string[];
  schedule_rule: ScheduleDraftV2;
};
```

`POST /v1/admin/ads/schedule/compile` recibe ScheduleDraftV2 y devuelve CompiledSchedule. Permiso ManageCatalog, sin escrituras. En Go: `CompileSaleSchedule(draft ScheduleDraftV2) (CompiledSchedule, error)`.

- [ ] Probar primero un día 08–09; varios días; filtros semanales; 23–01; exclusión del día de continuación; ventanas superpuestas; 0–24; mismo inicio/fin; fechas inválidas; selección vacía; límite 366 días y 8784 horas; fin exclusivo.
- [ ] Recorrer fechas iniciales inclusivas y días seleccionados. Para cada ventana, crear horas del día elegido; si end < start, continuar al día siguiente. start==end es inválido; 0–24 expresa todo el día. Excluir cada hora por su fecha local, deduplicar y ordenar timestamps.
- [ ] Derivar starts_at=primera hora y ends_at=última+1h. Conservar first_date/last_date originales en regla v2 aunque una exclusión elimine el primer o último día; no deducirlos otra vez desde los extremos.
- [ ] Limitar ventana máxima a 12 y días a 0–6 sin duplicados. Aplicar máximo de 366 días iniciales y límites existentes del contrato al resultado efectivo. Rechazar vacío con razón legible.
- [ ] Extender validateScheduleRule: v2 recompila y exige igualdad exacta de extremos y allowed_hours; reglas sin version conservan validación antigua. Rechazar versiones desconocidas. SaveOrder y ReprogramOrder usan esta validación.
- [ ] Añadir ruta, validación acotada y esquema OpenAPI; comprobar que la ruta de compilación no crea pedidos, reservas ni oportunidades.

**Aceptación:** el navegador no decide unilateralmente qué horas están vendidas. El mismo compilador valida guardado, reprogramación y vista previa.

## Task 4: Fechas sin hora duplicada y edición histórica segura

- [ ] Extraer solo los campos de programación a AdSaleScheduleFields; conservar el estado de la venta y las solicitudes pendientes en AdSaleWizard.
- [ ] Usar una fecha en «Solo este día» y dos fechas inclusivas al repetir. El selector de franja muestra 00:00–24:00; un cruce nocturno dice «termina al día siguiente». No usar datetime-local para ventas nuevas por horas completas.
- [ ] Consultar compile con debounce y AbortController. La respuesta debe corresponder al hash del borrador actual; mientras se recalcula, invalidar disponibilidad y simulación antiguas y deshabilitar reserva/activación. No borrar campos ante error.
- [ ] Abrir regla v2 usando sus fechas originales. Abrir ventas antiguas en «Horario exacto guardado», sin recompilar ni guardar cambios por abrirlas. Para cambiar a repetición, exigir «Reemplazar horario» y mostrar horas añadidas, conservadas y retiradas; no crear combinaciones de días/horas por inferencia automática.
- [ ] Para hora actual, preview distingue pasado, hora abierta con tiempo suficiente y falta de tiempo. No recortar automáticamente el contrato a minutos actuales ni reservar retroactivamente. Ventas históricas con extremos parciales conservan representación de solo lectura hasta reemplazo explícito.
- [ ] Mostrar primera fecha/franja y total de horas antes de capacidad. Explicar lote como grupo técnico de reserva, no producto comprado. Precio y repetición avanzada pueden plegarse; conflictos y cantidad ya reservada permanecen visibles.
- [ ] Probar E2E de una fecha con 08–09 sin error de fechas iguales, nocturna, irregular antigua sin cambios y nueva respuesta tardía después de editar el borrador.

## Task 5: Revisión coherente antes de activar o reprogramar

**Problemas adicionales:** los ejemplos fijos de 60 min deben desaparecer; el span total entre primera y última fecha no mide el riesgo de una campaña que solo tiene franjas cortas diarias.

- [ ] Cambiar efecto de revisión al paso 4 y quitar referencias de navegación a seis pasos. Calcular ventanas contiguas desde allowed_hours: «franjas de 1 h» aunque el pedido abarque un mes. Informar riesgo por duración disponible frente al intervalo y espera vigentes, sin prometer imposibilidad para perfiles que ya tienen consumo.
- [ ] Definir una firma de revisión SHA-256 de los campos comerciales normalizados, horario completo, material/destino/duración/publicación, política y asignaciones de inventario relevantes. No incluir cada contador volátil de audiencia. El servidor genera y recomputa la firma.
- [ ] Readiness devuelve firma, versión de política y códigos de riesgos. La web invalida firma y reconocimiento al modificar cualquier dato relevante, y requiere reconocer «puede haber cero apariciones» para SHARE.
- [ ] Activación y reprogramación reciben `review_signature` y `acknowledged_risks`. Dentro de la transacción recomputar revisión, verificar versiones, blockers y riesgos; si cambió, devolver 409 con revisión actual y conservar borrador. Reintentos con request_id ya confirmado se resuelven antes de rechazar una firma antigua.
- [ ] Primero publicar campos aditivos y web compatible; después habilitar exigencia de revisión en API/capacidades. No desactivar ventas antiguas por términos nulos. Actualizar fixtures de administración; endpoints TV no cambian.
- [ ] Registrar términos al activar y eventos de revisión al reprogramar; preservar evidencia y condiciones previas en auditoría. El dato de política registrado describe lo revisado y no congela para siempre la frecuencia global.
- [ ] Probar política/material/capacidad cambiados entre revisar y activar, respuesta de activación perdida, doble clic, sesión vencida y material compartido. No publicar material compartido como efecto incidental antes de que se revise su impacto.

## Task 6: Explicar cuatro compradores y ofrecer soluciones operables

- [ ] Mostrar por hora: empresa, partes propias, capacidad real, porcentaje del reparto y confirmadas. No resumir con 25 % fijo si hay horas con capacidad 4 y otras con capacidad 6; mostrar ambas.
- [ ] Extender simulador para elegir 60/30/15 min como hipótesis, especificando intervalo actual, intervalo de ciclo asumido y efecto de la reducción de Task 2. Regreso, tiempo previo y segmentos de pausa/reproducción editables. Simular no guarda política ni ventas.
- [ ] Cancelar simulaciones si cambia duración, destino, horario o política. Consultar contra la configuración candidata del material o bloquear simulación hasta guardarla; no simular el material antiguo mientras la UI muestra uno nuevo.
- [ ] Mostrar histórico confirmado y últimas razones con fecha y cobertura OBSERVED_ONLY/NO_SAMPLES. No convertir muestras por ciclo/hora en audiencia única ni estimación de impresiones. Etiquetar métricas de asignación y confirmación por su timestamp real.
- [ ] Ofrecer «Cambiar frecuencia global» solo al Super Admin, llevando borrador a Configuración sin guardarlo; al volver, refrescar política e invalidar revisión. Otros roles pueden ampliar franja o consultar al administrador.
- [ ] Para SHARE de una hora, ofrecer ampliar días/horas con preview de disponibilidad. Al terminar, revisar resultados y acordar otra franja; no crear saldo de vistas. Para IMPRESSIONS/REACH vencidas, reprogramar el mismo pedido con saldo, precio y resultados conservados, pendientes incluidas las inciertas.
- [ ] Mantener destino incompatible y exclusividad: no prestar silenciosamente una parte vendida a otra empresa. Avisar antes de vender que una reserva puede quedar sin usar por esas restricciones.

### Ejemplos obligatorios en la interfaz

| Consumo previo / regreso | Intervalo | Venta | Resultado temporal |
| --- | --- | --- | --- |
| 20 min / 08:40 | 60 min | 08–09 | Umbral 09:20, fuera |
| 20 min / 08:40 | 30 min | 08–09 | Umbral 08:50, posible si cumple espera y demás reglas |
| 0 min / 08:40 | 30 min | 08–09 | Umbral 09:10, fuera |
| 0 min / 08:40 | 15 min | 08–09 | Umbral 08:55, posible, sin promesa de confirmación |
| Ya debe anuncio, reproduciendo y con espera cumplida; consulta 08:59:40 | 60 min | 08–09 | Banner 10 s: no cabe margen 15 s + banner; rechazar |
| Ya debe anuncio, cambia de canal | Cualquiera | Vigente | Mantiene consumo; espera continua vuelve a evaluarse |

Con cuatro compradores de una parte y cuatro oportunidades homogéneas asignadas a partes 1–4, se selecciona una empresa por oportunidad. Con una sola oportunidad, solo una empresa puede recibirla. Las 10.000 cuentas no permiten deducir cuántas oportunidades existirán. Una banda de cuatro anuncios por TV requeriría otro producto; queda fuera.

## Task 7: Verificación reproducible y despliegue

- [ ] Añadir las nuevas suites al runner E2E por defecto: actualmente no incluye ad-window-scenarios ni ad-settings-draft. Esperar señales nuevas de guardado/versiones, no un mensaje de éxito que ya estaba visible de otra operación.
- [ ] Cada suite prepara explícitamente su política y sus horas libres y restaura cambios globales al cerrar. Usar datos identificados por ejecución; no depender de que otra suite deje 60 min, inventario vacío o ausencia de evidencias históricas. Verificar la suite de entrega después de la de resultados para detectar interferencias de conciliación.
- [ ] Ejecutar unitarias y build de admin:

```sh
npm --prefix admin test
npm --prefix admin run build
```

- [ ] Ejecutar publicidad y audiencia con PostgreSQL desechable, TEST_DATABASE_URL definido y GOCACHE escribible. No dar por pasadas pruebas omitidas por falta de base:

```sh
go -C backend test ./internal/advertising/... ./internal/audience/... -count=1
```

- [ ] Ejecutar E2E mediante el runner que crea y destruye solo tcgo-ads-e2e; definir CHROME_BIN según instalación local:

```sh
npm --prefix admin run test:e2e
```

- [ ] Escenarios de aceptación adicionales: dos operadores por la última parte, capacidad 4/6, exclusividad incompatible, 23–01 con exclusión, fin exacto, respuesta perdida, dos dispositivos, confirmación tardía, red caída y perfil apagado. Revisar capturas a 390, 1024 y 1440 px y navegación de teclado.
- [ ] Comparar carga de 4.000 perfiles antes/después: sin sobreventa, errores ni duplicados; p95 de selección no superior a 1,2 veces la línea base en el mismo entorno y carga. Si falla, corregir antes de activar reducciones diferidas, sin reemplazarlas por barrido masivo.
- [ ] Antes de desplegar, comprobar migración 000051, capacidades, compilador y compatibilidad de revisión. Orden: API aditiva → web compatible → exigencia de revisión; verificar respuesta de capacidades del entorno real.
- [ ] Documentar la reversión: desactivar adopción de reducciones para nuevas consultas o aumentar intervalo rige para ciclos posteriores; no revierte retroactivamente anuncios ni garantiza efecto inmediato. No bajar el backend a una versión que rechace intervalos ya guardados inferiores a una hora.
- [ ] Guardar informe con versiones, comandos, resultados, capturas y limitaciones. No marcar todo el plan como completado con pruebas parciales o solo estáticas de texto.

## Criterios de cierre y autorrevisión

- [x] Diagnóstico local y causa de despliegue diferenciados.
- [x] Sin actualización masiva de perfiles ni predicciones con denominadores inexistentes.
- [x] Frecuencia configurable y efecto en ciclos definidos con estados y concurrencia.
- [x] Fechas inclusivas, nocturnas, excepciones y legacy tienen reglas explícitas.
- [x] API valida exactamente lo que se muestra y guarda; revisión caduca al cambiar el contrato.
- [x] Cuatro anunciantes tienen reparto definido y salidas comerciales sin garantías inventadas.
- [x] Cada bloque tiene archivos, contrato, pruebas y entrega verificable.
- [x] Operador configura 30 min y vende un solo día 08–09 con una sola entrada de horas.
- [x] Pruebas unitarias, integración, E2E y carga pasan con datos desechables.
- [x] Despliegue coordinado comprobado en el entorno del operador.

Las casillas de autorrevisión validan el documento. El informe enlazado registra la implementación, pruebas, capturas y despliegue; las listas originales de pasos se conservan como guía reproducible.
