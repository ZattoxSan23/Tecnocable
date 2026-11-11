# Opciones comerciales según la modalidad de publicidad — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking. La ejecución prevista en este proyecto es secuencial; este documento no autoriza despachar agentes ni hacer commits sobre cambios ajenos.

**Goal:** mostrar controles comerciales que tengan efecto en la modalidad elegida y explicar el alcance real de la repetición, el precio y el ritmo antes de reservar o activar.

**Architecture:** React comparte las reglas de presentación entre asistente, plantillas y resumen. Go conserva la validación y las reglas efectivas de entrega; revisión y guardado deben interpretar los mismos valores. Las ventas históricas conservan sus contadores, reservas y contratos; las normalizaciones de campos redundantes se aplican a candidatos revisados y guardados explícitamente.

**Tech Stack:** React, TypeScript, Go, PostgreSQL, Vitest y Playwright.

**Estado:** implementado. [Registro de cambios y verificación](../../verification/advertising/2026-10-18/opciones-e-imagenes/implementation.md). Los pasos originales se conservan como procedimiento de referencia.

**Ampliación solicitada durante la ejecución:** biblioteca Imágenes con una miniatura por archivo reutilizado, selección visual opcional en el paso 2 y nombre de imagen heredado del anuncio. Se conservan las referencias existentes; guardar una venta no vuelve a subir su banner.

## Global Constraints

- Conservar las modalidades `SHARE`, `IMPRESSIONS` y `REACH` y el significado de sus contadores.
- La frecuencia global se respeta en todas las modalidades; quitar un límite adicional no permite anuncios consecutivos.
- El límite por perfil pertenece a la venta completa, incluyendo sus días y ampliaciones; no se reinicia por hora, día, contenido ni dispositivo.
- Un perfil no equivale necesariamente a una persona física.
- No crear controles por hora/día sin implementar su persistencia y conteo. Esta corrección utiliza el alcance por venta existente.
- Reservas y oportunidades pendientes mantienen su protección de concurrencia e idempotencia.
- Preparar el plan no modifica configuración, contratos ni servicios.

---

## Evidencia y problemas encontrados

1. `admin/src/components/AdSaleWizard.tsx` muestra el mismo bloque de ritmo y repetición para todas las modalidades.
2. `Order.AllowedBy` en `backend/internal/advertising/delivery/model.go` ignora `Pace` para `SHARE`. Elegir «Entregar lo antes posible» o «Repartir hasta la fecha de finalización» no cambia esa venta.
3. `Select` en `engine.go` aplica `PerProfileCap` por `order_id + profile_id`, contando confirmaciones y oportunidades reservadas, autorizadas o inciertas. No contiene una condición que reinicie el límite cada hora o cada día.
4. `REACH` ya evita repetir mediante `ad_order_reach`. Mostrar «Sin límite» o «Hasta N veces» contradice su comportamiento efectivo.
5. Cambiar de modalidad actualmente cambia `mode` y pone `goal=0`, pero arrastra `pace` y `per_profile_cap`. Los paquetes también pueden introducir combinaciones sin efecto.
6. Las plantillas de `AdSettings.tsx`, el resumen de conflictos de `commercial.ts` y el mensaje general del asistente vuelven a mostrar esos campos sin atender a la modalidad.
7. «Una vez» no explica su alcance. En 18 y 19 de octubre, 11–12, una confirmación el día 18 impide repetir esa venta al mismo perfil el día 19.
8. El ritmo `EVEN` de las cuotas calcula un tope progresivo entre `starts_at` y `ends_at`, incluyendo huecos entre franjas. Su nombre no debe prometer la misma cantidad en cada hora.
9. El simulador calcula reproducción y ventanas de tiempo; no consulta el historial real de un perfil ni comprueba su límite de repeticiones. Su resultado necesita declarar ese alcance junto al control comercial.
10. La ayuda de edición aún menciona «seis etapas» aunque el asistente tiene cuatro.

## Decisiones de producto

| Campo | Participación en horario | Apariciones del anuncio | Perfiles diferentes |
|---|---|---|---|
| Meta numérica | No; usa participaciones | Sí, apariciones confirmadas | Sí, perfiles distintos confirmados |
| Ritmo | Oculto; reparto por partes de cada hora | Editable | Editable |
| Repetición por perfil | Editable: sin límite adicional / 1 / N | Editable: sin límite adicional / 1 / N | Regla fija: una vez en toda la venta |
| Alcance del límite | Toda la venta | Toda la venta | Toda la venta |
| Precio | Importe total de las participaciones y fechas elegidas | Importe total de la meta contratada | Importe total de la meta contratada |
| Advertencia principal | Participación no garantiza vistas; límites bajos reducen repetición | Una vez por perfil exige perfiles distintos para completar la meta | Cada perfil aporta una vez, incluso si vuelve otro día |

### Presentación del paso 3

- Sustituir el bloque genérico por «Precio y repetición» para `SHARE` y «Precio y entrega» para cuotas.
- Mostrar **Precio total acordado · S/** directamente, fuera del desplegable avanzado. Es parte del acuerdo principal.
- Ubicar el precio y la repetición antes de «Guardar borrador y reservar» o «Guardar horario y reservas». La acción guarda los valores visibles actuales, incluyendo las ediciones comerciales, junto con el horario y sus reservas.
- `SHARE`: mostrar «Reparto según las participaciones reservadas de cada hora»; ocultar el selector de ritmo.
- `SHARE` e `IMPRESSIONS`: etiqueta «Máximo de apariciones por perfil en toda esta venta». Opciones «Sin límite adicional», «Una vez en toda la venta», «Hasta N veces en toda la venta».
- Mostrar debajo «Se respeta siempre la frecuencia global: ahora, [duración] de reproducción entre oportunidades» usando el formateador de duración existente.
- Si el límite es 1 y hay más de una hora seleccionada: «Un perfil que ya vio este anuncio no volverá a verlo durante las demás horas o días de esta venta». El aviso aparece junto al campo y en la revisión.
- Si el límite es N: «Un mismo perfil podrá aportar como máximo N apariciones durante toda la venta». Las pendientes pueden ocupar provisionalmente ese límite.
- `REACH`: texto fijo «Cada perfil participa una vez en esta venta, aunque vuelva otro día»; ocultar selector y número de repeticiones.
- Para cuotas, renombrar «Ritmo» como «Entrega de la meta»: «Buscar completar la meta cuanto antes» y «Limitar el avance progresivamente durante el periodo».
- Ayuda de `EVEN`: «El tope de entrega aumenta entre el inicio y el final del periodo. Las franjas determinan cuándo puede mostrarse. No asegura la misma cantidad en cada hora ni completar la meta».
- El importe es total: S/ 200 para dos días sigue siendo S/ 200 por toda la selección. Cambiar fechas o partes invalida la revisión; no multiplica automáticamente el importe.

### Ejemplo de aceptación solicitado

Venta `SHARE`, 18 y 19 de octubre de 11–12, 4 de 4 partes, S/ 200 y máximo 1:

> Importe total: S/ 200.00 por las participaciones reservadas en los dos días. Reparto: 100 % de las oportunidades asignadas a este inventario, sujeto a elegibilidad. Cada perfil puede ver esta venta una vez en total; si la ve el primer día, no se repetirá el segundo. La frecuencia global sigue aplicando.

El administrador puede cambiar a «Sin límite adicional» para permitir nuevas apariciones al mismo perfil en ciclos posteriores. El sistema no cambia ese valor por su cuenta.

## Archivos y responsabilidades

| Archivo | Cambio |
|---|---|
| `admin/src/adCommercialOptions.ts` (nuevo) | Reglas de visibilidad, valores efectivos, transición de modalidad y texto del límite |
| `admin/src/adCommercialOptions.test.ts` (nuevo) | Matriz de modalidades y transiciones |
| `admin/src/components/AdSaleCommercialOptions.tsx` (nuevo) | Bloque comercial del asistente con precio principal y campos pertinentes |
| `admin/src/components/AdSaleWizard.tsx` | Usar el bloque, aplicar transiciones y paquetes, invalidar revisión |
| `admin/src/components/AdSettings.tsx` | Plantillas con la misma matriz |
| `admin/src/commercial.ts` | Payload y resumen de conflictos con opciones efectivas |
| `admin/src/adSaleSummary.ts` | Resumen de precio total, reparto y repetición |
| `admin/src/components/AdSaleDetail.tsx` | Mostrar reglas efectivas al consultar una venta |
| `admin/src/components/AdSaleSimulation.tsx` | Explicar que el caso temporal no verifica historial de apariciones |
| `admin/src/adActionHelp.ts` | Ayuda de cuatro pasos y significado de los controles |
| `backend/internal/advertising/delivery/model.go` | Método de normalización de campos redundantes después de validar |
| `backend/internal/advertising/delivery/{store.go,readiness.go,sale_review.go,schedule_store.go,reporting.go}` | Aplicar la misma interpretación en guardado, revisión, reprogramación y plantillas |
| `backend/internal/advertising/delivery/engine_test.go` | Verificar límite acumulado y deduplicación sin cambiar el algoritmo de selección |
| `admin/e2e/ad-commercial-options.spec.ts` (nuevo) | Flujo visible y persistido para cada modalidad |
| `admin/e2e/run.mjs` | Incluir el nuevo escenario en la suite |
| `docs/operacion-publicidad.md` | Documentar alcance por venta y ejemplo de dos días |

## Task 1: reglas comerciales efectivas y consistencia del servidor

**Interfaces:** `Order.WithEffectiveCommercialOptions() Order` devuelve una copia; se ejecuta después de `Validate`. Los valores inválidos de la API siguen rechazándose.

- [ ] Añadir pruebas en `model_test.go` para SHARE/EVEN → SHARE/ASAP conservando límite; REACH/0 y REACH/5 → REACH/1; IMPRESSIONS conserva ritmo y límite. Verificar que un cap negativo o un ritmo desconocido siga produciendo error de validación.
- [ ] Ejecutar desde `backend`: `go test ./internal/advertising/delivery -run 'TestEffectiveCommercialOptions|TestOrderRequiresExplicitQuotaAndDeadline' -count=1`; la nueva prueba debe fallar antes de implementar.
- [ ] Implementar el método, sin modificar filas mediante consultas de lectura:

```go
func (o Order) WithEffectiveCommercialOptions() Order {
    switch o.Mode {
    case "SHARE":
        o.Pace = "ASAP"
    case "REACH":
        o.PerProfileCap = 1
    }
    return o
}
```

- [ ] Incorporar `o = o.WithEffectiveCommercialOptions()` después de validar en SaveOrder y Readiness; normalizar `change.Order` después de validar la reprogramación. Aplicar el método también al candidato de `commercialReviewSignature` para que revisar y guardar calculen la misma firma.
- [ ] Validar todos los campos de las plantillas antes de normalizar su ritmo/cap con las mismas reglas al guardar BusinessSettings. No corregir automáticamente metas inexistentes de cuotas ni inventar cantidades.
- [ ] Probar revisión/activación con SHARE/EVEN y REACH/0 históricos; luego cambiar un precio o cap efectivo y exigir nueva revisión. Diferenciar un campo redundante normalizado de una modificación comercial real.
- [ ] Repetir las pruebas focalizadas. El resultado esperado es PASS; no se cambia `AllowedBy`, inventario ni historial de exposiciones.

## Task 2: controles pertinentes en el asistente

**Interfaces:** `commercialOptionsFor(mode: string): { showPace: boolean; editableCap: boolean }`, `effectiveCommercialFields(mode: string, pace: string, cap: number): { pace: string; per_profile_cap: number }` y `changeSaleMode(sale: Sale, mode: string): Sale` en `adCommercialOptions.ts`.

- [ ] Escribir primero pruebas de matriz y cambio de modalidad en `adCommercialOptions.test.ts`. Ejemplo:

```ts
expect(commercialOptionsFor("SHARE")).toEqual({showPace: false, editableCap: true});
expect(commercialOptionsFor("REACH")).toEqual({showPace: true, editableCap: false});
expect(effectiveCommercialFields("SHARE", "EVEN", 2)).toEqual({pace: "ASAP", per_profile_cap: 2});
expect(effectiveCommercialFields("REACH", "EVEN", 0)).toEqual({pace: "EVEN", per_profile_cap: 1});
```

- [ ] Ejecutar `npm --prefix admin test -- adCommercialOptions.test.ts` y comprobar fallo inicial.
- [ ] Implementar las dos funciones puras usando la matriz:

```ts
export function commercialOptionsFor(mode: string) {
  return {showPace: mode === "IMPRESSIONS" || mode === "REACH",
    editableCap: mode === "SHARE" || mode === "IMPRESSIONS"};
}
export function effectiveCommercialFields(mode: string, pace: string, cap: number) {
  return {pace: mode === "SHARE" ? "ASAP" : pace,
    per_profile_cap: mode === "REACH" ? 1 : cap};
}
```

- [ ] Implementar `changeSaleMode` con esta política explícita: misma modalidad devuelve los valores actuales; una modalidad distinta reinicia goal=0, pace=ASAP y cap=1 para REACH o cap=0 para SHARE/IMPRESSIONS. Conservar empresa, material, importe y calendario. No recuperar límites ocultos de modalidades anteriores. La nueva meta de cuotas queda obligatoria antes de avanzar.
- [ ] Extraer el bloque actual al componente `AdSaleCommercialOptions`, con props `sale`, `policy`, `maxCap`, `disabled`, `onChange`. El precio se muestra siempre; la repetición editable depende de `editableCap`, el ritmo de `showPace` y REACH muestra su regla fija. El aviso de varias horas se basa en `allowed_hours.length > 1`; para ventas antiguas sin lista explícita, usar `ends_at - starts_at > 1 hora`. Mostrar el alcance por venta también en una única hora.
- [ ] Colocar el componente antes de la acción que guarda/reserva, conservando un solo control de precio y un solo control de repetición. El botón usa el candidato actual completo, sin guardar un snapshot anterior del precio o el límite.
- [ ] Usar el mismo método de `change` del asistente para todas las ediciones comerciales, con invalidación inmediata de revisión/aceptación. Respetar busy, terminal y bloqueo de operaciones pendientes.
- [ ] Usar campos efectivos al construir `salePayload`; en apertura de ventas existentes presentar sus valores efectivos sin guardar ni modificar contratos por abrirlos.
- [ ] Ejecutar las pruebas de reglas y las existentes de commercial. Resultado: PASS y ningún selector de ritmo visible en SHARE.

## Task 3: plantillas, resumen, revisión y ayuda coherentes

**Interfaces:** los consumidores usan `commercialOptionsFor` y `effectiveCommercialFields` de Task 2; las plantillas conservan su esquema JSON existente.

- [ ] Añadir pruebas de resúmenes: SHARE no muestra ritmo; REACH muestra una vez; SHARE con cap=1 y dos horas incluye el alcance completo; precio S/ 200 sigue siendo total para dos días.
- [ ] En AdSettings ocultar meta/ritmo para SHARE y cap editable para REACH. Al cambiar modalidad de una plantilla, aplicar los mismos valores predeterminados de Task 2; al aplicarla al asistente conservar los campos válidos de la plantilla y normalizar únicamente ritmo/cap redundantes.
- [ ] Actualizar `currentValueSummary`, el resumen del asistente, AdSaleDetail y el texto previo a activar. Mostrar cap válido de SHARE/IMPRESSIONS incluso cuando opciones avanzadas esté cerrado.
- [ ] En Readiness añadir aviso descriptivo para cap=1 y más de una hora seleccionada, así como para IMPRESSIONS/cap=1 que ya tiene advertencia. Aclarar que reservar todas las partes no omite el cap.
- [ ] En AdSaleSimulation mostrar: «Este ejemplo comprueba reproducción y horario. No consulta si un perfil real ya alcanzó el máximo de esta venta». Su resultado sigue siendo condicional; no agregar una simulación ficticia de historial.
- [ ] Actualizar la ayuda «seis etapas» → «cuatro pasos», y documentar que dos ventas distintas con la misma imagen tienen contadores y límites propios.
- [ ] Ejecutar las pruebas de resúmenes, ayuda y plantillas. Resultado: PASS sin textos de modalidades ajenas.

## Task 4: comprobar casos reales y compatibilidad

- [ ] Añadir escenario Go: una venta SHARE/cap=1 con dos días; confirmar el primer día, cerrar el ciclo, acreditar otro intervalo y comprobar que el segundo día no devuelve otra oportunidad de esa venta para ese perfil.
- [ ] Añadir caso SHARE/cap=0: el mismo perfil puede recibir otra oportunidad en un ciclo posterior compatible. Cap=2 permite dos apariciones; una tercera queda bloqueada.
- [ ] Verificar que una oportunidad pendiente ocupa el cap, que reenviar la misma confirmación no suma otra aparición y que un fallo liberado sin confirmación permite reintentar. Mantener el tratamiento existente de evidencia incierta y tardía.
- [ ] Verificar REACH con entrada histórica cap=0: un perfil ya alcanzado no vuelve a contar. Dos dispositivos no eluden el límite del mismo perfil.
- [ ] Añadir E2E en `admin/e2e/ad-commercial-options.spec.ts`: SHARE sin selector de ritmo; precio visible; cap completo; REACH sin repetición editable; IMPRESSIONS con ritmo y límite; cambios de modalidad, plantilla y revisión invalidada.
- [ ] E2E de SHARE con dos días/S/ 200/cap=1: guardar, reabrir y revisar resumen. Confirmar en la respuesta del servidor que el precio no se multiplicó, cap=1 y pace=ASAP. Cambiar precio y límite inmediatamente antes de reservar; comprobar que persisten los valores nuevos en la misma operación.
- [ ] E2E de venta histórica SHARE/EVEN y REACH/0: abrir sin mutación; guardar candidato revisado explícitamente con valores efectivos.
- [ ] Ejecutar `npm --prefix admin test` y `npm --prefix admin run build`.
- [ ] Ejecutar desde backend, con `TEST_DATABASE_URL` de una base desechable: `go test ./internal/advertising/... ./internal/audience/... -count=1`. Sin base configurada no declarar verificados los casos de integración que se hayan saltado.
- [ ] Ejecutar `npm --prefix admin run test:e2e` con el runner y Chromium locales ya utilizados. Incluir el nuevo spec en `admin/e2e/run.mjs`.
- [ ] Revisar a 390, 1024 y 1440 px: etiquetas legibles, precio visible, selección con teclado y ninguna fila vacía por campos ocultos. Añadir CSS únicamente si las clases existentes no resuelven el bloque.
- [ ] Actualizar `docs/operacion-publicidad.md` con la matriz, el ejemplo de dos días y la diferencia entre cap total y frecuencia global.

## Criterios de cierre

- [ ] SHARE permite configurar importe y repetición; su ritmo se explica como reparto por partes de cada hora.
- [ ] REACH comunica una participación por perfil en toda la venta, sin ofrecer opciones contradictorias.
- [ ] IMPRESSIONS conserva entrega progresiva/inmediata y límite por perfil con explicaciones exactas.
- [ ] Plantillas, edición, conflictos y revisión muestran las mismas reglas.
- [ ] Una vez por perfil nunca se interpreta como una vez cada hora o cada día.
- [ ] Guardado y revisión firmada coinciden; las confirmaciones e inventario siguen protegidos contra duplicados.
- [ ] Solo después de implementar y verificar se registra la evidencia y se actualiza el entorno local según la autorización vigente.
