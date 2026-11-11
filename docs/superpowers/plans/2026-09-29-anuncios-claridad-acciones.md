# Anuncios comprensibles y acciones explicadas Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

Las tareas requieren pruebas primero y revisión de cada entrega. Ninguna tarea autoriza modificar ventas reales para probar la interfaz.

**Objetivo:** que una persona que administra publicidad entienda qué está viendo, qué hará cada control y qué cambió después de usarlo, sin conocer términos técnicos.

**Arquitectura:** conservar la API comercial y organizar la explicación en una capa de textos compartidos, una ayuda contextual persistente y resúmenes de consecuencias junto a las acciones. Los componentes actuales seguirán siendo responsables de ejecutar las operaciones; la ayuda describirá su comportamiento real y recibirá los datos necesarios de cada pantalla. Evitar diálogos para cada clic: la navegación y los campos mostrarán ayuda contextual, mientras que las decisiones con impacto comercial tendrán una revisión previa explícita.

**Tecnología:** React, TypeScript, CSS existente, Vitest y las pruebas de navegador aisladas en `admin/e2e`.

## Restricciones globales

- Escribir para operadores sin formación técnica. Usar español y hora de Perú; mostrar el rango exacto, incluida la hora final excluida.
- Mantener la diferencia entre imagen del anuncio, venta comercial y reserva de capacidad. No prometer espectadores, vistas ni cobros automáticos.
- Una selección en un formulario no guarda nada. Una reserva no activa la venta. Publicar la imagen no equivale a activar una venta.
- Mantener los reintentos con identificador original y las protecciones por versión. No duplicar reservas ni ventas cuando se pierde una respuesta.
- Una venta con reservas o reproducciones registradas no puede cambiar retrospectivamente su modalidad; ofrecer crear otra con los datos de la primera.
- Las pruebas de extremo a extremo usan `admin/e2e/compose.yaml`, nunca la base de datos de trabajo. Conservar ventas, materiales, perfiles y volúmenes locales.
- Los textos deben funcionar con ratón, teclado y lector de pantalla. Ninguna información esencial debe existir solo en `title` o al pasar el cursor.

## Lectura de diseño

Panel operativo de ventas para una persona que necesita tomar decisiones rápidas con información verificable. Mantener el lenguaje visual existente; intensidad visual 3/10, movimiento 2/10, densidad 5/10. Una ayuda breve debe aparecer junto a la tarea actual, sin tapar formularios ni interrumpir cada clic.

## Diagnóstico observado

| Lugar | Situación actual | Corrección de producto |
|---|---|---|
| Navegación | «Crear publicidad» abre una venta, pero dentro se edita un material llamado «campaña»; «Calendario» no anuncia que administra reservas. | Introducción de una frase por sección y vocabulario consistente: **material** (imagen y destino), **venta** (acuerdo, meta y precio), **reserva** (partes por hora). |
| Asistente | Los seis pasos tienen explicación dispersa; «Siguiente» no anticipa el paso ni explica por qué está bloqueado. | Objetivo y resultado esperado de cada paso, ayuda al enfocar campos y navegación con nombre del paso siguiente. |
| Paso 3 | Una modalidad representa horas, otra apariciones y otra perfiles; cambiar una venta usada tiene límites comerciales. | Comparación corta de las tres opciones, ejemplo con datos actuales y aviso de cuándo es necesario iniciar otra venta. |
| Paso 4 | Fechas del material, fechas de la venta, días, franjas y reservas aparecen juntos. | Mostrar tres bloques secuenciales y su relación: **material disponible**, **venta programada**, **capacidad reservada**. Resumen de horas resultantes antes de reservar. |
| Ventas | «Pausar», «Cancelar» y «Editar» no exponen todos sus efectos en la fila. | Describir si se detiene entrega, si se conservan/liberan reservas y si permanecen vistas confirmadas. |
| Calendario | Capacidad, partes, reservas propias y ajenas requieren interpretación. | Leyenda y cálculo de la selección: horas, partes por hora, porcentaje variable y qué se liberará/reservará. |
| Configuración | «Guardar reglas» afecta a todas las ventas; «Guardar plantillas» solo propone valores futuros. | Separar visualmente alcance global y sugerencias comerciales; mostrar cambios antes de guardarlos. |
| Resultados | Las métricas, el corte y el CSV pueden confundirse con cifras definitivas o personas físicas. | Definiciones en contexto, estado provisional visible y exportación identificada con el corte realmente consultado. |

## Contrato de interacción para toda la sección

1. **Antes de usar un control:** texto cercano con «Qué hará» en una frase. Al enfocarlo con teclado o pulsarlo, el panel lateral o inferior de ayuda muestra el mismo significado. La ayuda no modifica datos ni desplaza el foco.
2. **Al elegir una opción:** mostrar «Selección preparada; aún no guardada» cuando corresponda. Explicar la consecuencia calculada con los valores actuales, por ejemplo «3 horas completas de martes 16:00 a 19:00».
3. **Antes de un cambio comercial:** presentar los datos afectados en la pantalla. Requerir confirmación solo para cancelar, cambiar una regla global o liberar capacidad/evidencia con consecuencias difíciles de revertir.
4. **Mientras se procesa:** indicar qué operación está en curso y bloquear su repetición. Si se pierde la respuesta, ofrecer recuperar la misma solicitud.
5. **Después:** mensaje de éxito con estado confirmado por servidor y siguiente acción. En un rechazo, explicar causa, dato afectado y control que permite corregirlo. No sustituir un error de red por «cero resultados».
6. **Controles deshabilitados:** explicar la condición concreta: falta material, falta una hora completa, rol insuficiente, reserva pendiente, plazo vencido o respuesta pendiente. Evitar botones mudos.

## Textos modelo de acciones críticas

| Control | Texto previo breve | Resultado que debe confirmarse |
|---|---|---|
| Guardar borrador | «Guarda esta venta para retomarla. No publica la imagen ni muestra anuncios». | «Borrador guardado; puedes volver desde Ventas». |
| Reservar horas | «Ocupa las partes seleccionadas. Aún no activa la entrega». | Horas, partes y porcentaje confirmados por el servidor. |
| Publicar material | «Hace disponible la imagen en sus destinos y fechas. La venta se activa por separado». | Material publicado y ventas vinculadas que podrían quedar habilitadas. |
| Activar venta | «Comienza a buscar oportunidades aptas desde el horario contratado; no garantiza vistas inmediatas». | Venta activa o lista de condiciones que faltan. |
| Pausar venta | «Detiene nuevas entregas. Conserva reservas y vistas registradas». | Venta pausada y acceso a reactivación. |
| Cancelar venta | «Termina esta venta y libera sus reservas futuras. Conserva los resultados históricos». | Nombre, cantidad de reservas futuras y estado cancelado. |
| Liberar partes | «Devuelve las partes de estas horas al inventario. La venta no se cancela». | Horas y partes realmente liberadas. |
| Guardar reglas | «Aplica la frecuencia o pausa global a toda la plataforma; afecta ventas activas». | Valores anteriores/nuevos y cantidad de ventas afectadas, si se puede consultar. |
| Guardar plantillas | «Guarda sugerencias para ventas futuras; no altera contratos existentes». | Plantillas guardadas y versión vigente. |
| Exportar CSV | «Descarga el último resultado consultado con estos filtros y este corte». | Nombre de archivo que incluya fecha de corte y estado provisional. |

## Mapa de archivos

- Crear `admin/src/adActionHelp.ts`: diccionario tipado de acciones, textos antes/después y categoría de impacto. Las variantes dinámicas reciben fechas, partes, estado y cantidad afectada; no interpolar HTML.
- Crear `admin/src/components/AdActionGuide.tsx`: ayuda persistente reutilizable con título, descripción y enlace o siguiente paso opcional. Asociar controles mediante `aria-describedby`; actualizar con clic y foco, sin anunciar continuamente el paso del ratón.
- Modificar `admin/src/components/CommercialAds.tsx`: introducción por pestaña, nombres de navegación, explicación de filas y resultados de pausar/cancelar.
- Modificar `admin/src/components/AdSaleWizard.tsx` y `admin/src/components/AdMaterialSchedule.tsx`: guía de los seis pasos, resúmenes del acuerdo y acciones de guardar, reservar, publicar y activar.
- Modificar `admin/src/components/AdInventoryCalendar.tsx`: leyenda, vista previa de reserva/liberación y motivos de controles inactivos.
- Modificar `admin/src/components/AdSettings.tsx`, `admin/src/components/AdResults.tsx` y `admin/src/components/AdDeliveryStatus.tsx`: alcance de reglas, métricas y diagnóstico con corrección accionable.
- Modificar el editor de materiales en `admin/src/main.tsx`: distinguir guardar, publicar, duplicar y archivar; revisar dependencias con ventas existentes.
- Modificar `admin/src/operations.css` y, solo donde sea necesario, `admin/src/styles.css`: panel de ayuda adaptable a escritorio y pantalla estrecha, estados de foco/error/carga.
- Ampliar `admin/src/*.test.ts` y `admin/e2e/*.spec.ts`; actualizar `docs/operacion-publicidad.md` con el vocabulario y flujos finales.

---

### Tarea 1: vocabulario y catálogo de consecuencias

**Entrega comprobable:** cada acción de Anuncios tiene una ficha de «qué hace», «qué cambia» y «qué hacer después» coherente con el servidor.

- [ ] Inventariar controles de pestañas, material, asistente, ventas, calendario, reglas, resultados y conciliación; registrar en una tabla su efecto real, persistencia, permisos y posible reversión.
- [ ] Crear pruebas de `adActionHelp.ts` para acciones como `saveDraft`, `bookHours`, `activateSale`, `pauseSale`, `cancelSale`, `savePolicy`, `saveTemplates` y `exportResults`; comprobar que nunca describen reservas como vistas confirmadas.
- [ ] Implementar el catálogo tipado. Ejemplo de interfaz: `describeAdAction(key: AdActionKey, facts: AdActionFacts): { title: string; before: string; after?: string; next?: string; impact: 'read' | 'write' | 'critical' }`.
- [ ] Revisar con los textos de `docs/operacion-publicidad.md`, especialmente tiempo mínimo, participación, exclusividad, perfiles, cobros y cancelación. Corregir contradicciones en la misma tarea.
- [ ] Ejecutar `cd admin && npm test -- src/adActionHelp.test.ts`; debe pasar sin cambiar reglas de entrega.

### Tarea 2: ayuda contextual que responde al clic y al foco

**Entrega comprobable:** cualquier control visible de Anuncios tiene explicación accesible sin abrir diálogos repetitivos.

- [ ] Escribir pruebas de `AdActionGuide` para ratón y teclado: enfocar «Reservar» muestra la consecuencia; enfocar «Cancelar» explica liberación futura; al cambiar de pestaña se actualiza la ayuda; el foco permanece en el control.
- [ ] Implementar la ayuda persistente compartida y conectar sus descripciones con `aria-describedby` en acciones. Dar al panel un estado inicial «Selecciona un control para saber qué hará» y mantener la última explicación visible.
- [ ] Usar `role="status"` solo para resultados de operaciones; las explicaciones por foco deben poder leerse sin producir anuncios repetidos o molestos al lector de pantalla.
- [ ] Añadir estados visibles: normal, foco, inactivo con motivo, procesando, error y éxito; contrastes legibles y pantalla estrecha sin tapar el formulario.
- [ ] Ejecutar pruebas del componente y `npm run build`.

### Tarea 3: creación guiada y material publicitario

**Entrega comprobable:** un operador puede completar el asistente y explicar qué se venderá, cuándo podrá aparecer y qué acciones ya se aplicaron.

- [ ] Probar en E2E la secuencia nueva: elegir modalidad, cambiar fecha de un día, ver horas reales, guardar borrador, reservar y activar. En cada transición, comprobar el texto de ayuda y el estado guardado en servidor.
- [ ] Renombrar etiquetas ambiguas y añadir un resumen de «Material / Venta / Reserva» en pasos 2, 4 y 6. «Siguiente» debe anunciar el nombre del paso al que lleva; si está bloqueado, mostrar debajo qué falta y dónde arreglarlo.
- [ ] Para cada modalidad, mostrar un ejemplo variable con la meta y límites actuales: partes/porcentaje sujeto a capacidad, apariciones repetibles o perfiles únicos. Explicar por qué un contrato con historial requiere otra venta para cambiar modalidad.
- [ ] Antes de `Guardar borrador`, `Reservar` y `Activar`, mostrar consecuencias concretas; después, leer el estado confirmado por el servidor. Conservar las rutas actuales de recuperación de respuestas perdidas.
- [ ] En el editor del material, mostrar que una imagen puede ser usada por varias ventas y que cambiar fecha/destino no mueve reservas. Distinguir `Guardar borrador`, `Publicar material`, `Duplicar material` y `Archivar`.
- [ ] Desde `admin`, ejecutar `npm test`, `npm run build` y `CHROME_BIN=/home/zattoxsan/.cache/ms-playwright/chromium-1234/chrome-linux64/chrome npm run test:e2e -- wizard.spec.ts campaign-edit.spec.ts` en el entorno aislado.

### Tarea 4: ventas, reservas y estados

**Entrega comprobable:** cada fila y cada hora del calendario indica qué está contratado, qué está disponible y qué cambiaría una acción.

- [ ] Crear pruebas de pantalla para venta activa, pausada, borrador, meta cumplida y plazo vencido. Comprobar que no se muestran acciones imposibles sin un motivo explicativo.
- [ ] En «Ventas», sustituir etiquetas genéricas por verbos concretos y una línea de estado con causa y próxima acción: `Pausar entregas`, `Cancelar venta y liberar reservas`, `Editar acuerdo`, `Ver material`, `Ver reservas`, `Ver resultados`.
- [ ] Antes de pausar/cancelar, mostrar qué reservas y vistas se conservan o liberan. La confirmación de cancelación debe nombrar la venta y las reservas futuras afectadas; si el dato no está disponible, decir que no se pudo calcular.
- [ ] En el calendario, mostrar una leyenda, la suma de horas seleccionadas y el cálculo de partes por hora. Al liberar, enumerar exactamente las horas y partes; después, refrescar inventario desde el servidor.
- [ ] Probar respuestas perdidas, falta de capacidad, reservas ajenas, hora pasada, venta fuera de horario y permisos insuficientes. Conservar operaciones idempotentes y evitar resultados parcialmente aplicados.
- [ ] Ejecutar `npm test` y los escenarios de `admin/e2e/wizard.spec.ts` y `admin/e2e/advertising.spec.ts`.

### Tarea 5: reglas globales y resultados fáciles de interpretar

**Entrega comprobable:** la configuración declara a quién afecta y el informe separa apariciones, perfiles, cupos pendientes y datos inciertos.

- [ ] Probar que `Guardar reglas` enseña valores anteriores/nuevos y efecto global, mientras `Guardar plantillas` indica que solo influye en formularios futuros.
- [ ] Mostrar las cifras de ventas activas afectadas antes de cambiar una pausa global. Una simulación siempre debe decir «solo ensayo; no guarda ni reserva».
- [ ] En resultados, hacer visible el rango consultado, empresa, venta, corte y estado provisional antes de exportar. Explicar «un perfil no es una persona» junto a perfiles únicos; pendientes e inciertas no son vistas confirmadas.
- [ ] Mejorar diagnósticos con causa y botón que lleve a material, horario, reservas o reglas según el caso. Si la medición no alcanza, mostrar «no sabemos aún» en lugar de inferir ausencia de audiencia.
- [ ] Probar filtros, exportación del último corte válido y errores de red; el CSV y la pantalla deben usar el mismo corte.

### Tarea 6: validación con operadores y salida segura

**Entrega comprobable:** interfaz comprensible y publicada sin alterar contratos existentes.

- [ ] Ejecutar tres recorridos en el navegador con datos aislados: vender 400 perfiles, reservar 1 de 4 partes de una hora, y corregir una venta ya activa con material vencido. Pedir al probador que diga qué ocurrirá antes de pulsar cada botón.
- [ ] Criterio de aceptación: para cada control visible, la persona puede identificar destino, si guarda o no, alcance y posibilidad de deshacer; ningún botón de escritura carece de estado de carga, resultado o recuperación.
- [ ] Revisar a 200 % de zoom, 320 px de ancho y solo teclado. Enfocar cada acción debe mantener una descripción disponible y un foco visible. Revisar contrastes y `prefers-reduced-motion`.
- [ ] Ejecutar `cd admin && npm test && npm run build` y la suite E2E completa en `admin/e2e/compose.yaml`. Si falla un flujo, corregirlo antes de publicar.
- [ ] Documentar el recorrido final en `docs/operacion-publicidad.md`. Antes y después de actualizar API/web locales, comprobar que los conteos de ventas, materiales y perfiles no cambian por el despliegue; verificar `/health/ready` y el panel web.

## Criterio de cierre

Una persona puede abrir Anuncios por primera vez y responder, usando solo la interfaz: «¿Qué compro?», «¿Dónde aparecerá?», «¿Desde cuándo?», «¿Qué cambia este botón?», «¿Qué todavía no se ha guardado?», «¿Cuánto se entregó realmente?» y «¿Qué debo corregir si no se activa?». Todas esas respuestas deben coincidir con el estado devuelto por el servidor.
