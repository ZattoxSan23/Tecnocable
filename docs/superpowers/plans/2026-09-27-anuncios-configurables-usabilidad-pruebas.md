# Plan de mejora de anuncios: configuración, operación y pruebas

> Ejecución: implementar por tareas con una prueba de aceptación para cada entrega. Este documento es un plan; la revisión actual ejecutó pruebas existentes y no modificó campañas ni contratos.

**Objetivo:** que un administrador sin conocimientos técnicos pueda preparar una publicidad, venderla, programarla, entender por qué se entrega o se detiene y demostrar sus resultados.

**Arquitectura:** conservar los módulos actuales de campañas, ventas, reservas, audiencia y entrega. El servidor será la autoridad de reglas, límites, versiones, disponibilidad y métricas; la web usará esos datos para construir formularios y explicaciones. Android seguirá consultando oportunidades autorizadas y confirmando exposiciones válidas.

**Tecnología actual:** React/TypeScript/Vite, Go/PostgreSQL y Android/Kotlin. No se necesita introducir otro sistema de anuncios para esta mejora.

## 1. Revisión realizada y evidencia

Se revisaron las cinco pestañas del panel desplegado mediante un navegador: Pedidos y ventas, Calendario, Resultados, Creatividades y campañas, Frecuencia y control. Se abrió una venta nueva sin guardarla. No hubo errores JavaScript en ese recorrido.

Pruebas ejecutadas el 27/09/2026:

| Área | Resultado | Alcance real |
| --- | --- | --- |
| Web | 159 pruebas aprobadas | Suite completa de la web, incluye anuncios; no son 159 pruebas exclusivamente publicitarias |
| Backend publicidad y audiencia | 81 casos y subcasos aprobados, sin omitidos en la ejecución con BD | PostgreSQL temporal independiente; reservas concurrentes, cuota final, idempotencia de entrega, exclusividad, ventanas y audiencia |
| Android | 15 pruebas aprobadas | AdvertisingViewModel, RemoteAdvertisingRepository, BannerCycle, PlaybackSignalState y PlayerBannerPolicy |
| Ráfaga sintética 4.000 perfiles | 8,56 s; 467 señales/s; p95 165 ms | Escritura de señales de audiencia en la máquina local |
| Ráfaga sintética 8.000 perfiles | 17,10 s; 468 señales/s; p95 163 ms | Misma ruta de audiencia; no mide reproducción ni 8.000 TVs conectadas |
| Navegador | Cinco pestañas y formulario abren | Lectura y navegación con Super Admin; no certifica todos los roles ni contratos completos |

La primera ejecución de Go omitió 26 casos/subcasos por falta de `TEST_DATABASE_URL`; se repitió con PostgreSQL temporal y todos se ejecutaron. Los escenarios nuevos descritos abajo todavía no están implementados ni certificados. No se afirma cobertura total, ausencia de errores ni capacidad de producción a partir de estas pruebas.

Comandos usados:

```sh
cd admin
npm test -- --run
```

```sh
cd backend
TEST_DATABASE_URL='postgres://postgres@127.0.0.1:55439/ads_review?sslmode=disable' \
  go test -count=1 -json ./internal/advertising/... ./internal/audience/...
```

```sh
./gradlew :app:testLanDebugUnitTest \
  --tests '*AdvertisingViewModelTest' \
  --tests '*RemoteAdvertisingRepositoryTest' \
  --tests '*BannerCycleTest' \
  --tests '*PlaybackSignalStateTest' \
  --tests '*PlayerBannerPolicyTest'
```

## 2. Hallazgos que motivan los cambios

| Prioridad | Evidencia | Consecuencia | Mejora |
| --- | --- | --- | --- |
| Alta | `CommercialAds.tsx` inicia en pedidos; crear publicidad exige saltar a campañas, volver a ventas y luego calendario | Un operador puede publicar la imagen y creer que ya vende/entrega | Un asistente continuo y un resumen de estado por venta |
| Alta | La pantalla usa “creatividades”, “impresiones”, “gracia”, “conciliación” y “0 = sin tope adicional” | Requiere vocabulario técnico/comercial previo | Lenguaje cotidiano, ejemplos junto al campo y opciones explícitas |
| Alta | Cupos `1..4`, porcentajes `n*25`, intervalos `[1,2,3,4]` y límites están repetidos en React/Go/SQL | Cambiar una pantalla no cambia necesariamente la regla real | Configuración del servidor, versionada y con fecha de vigencia |
| Alta | `Store.SetPolicy` bloquea la fila, pero no compara la versión recibida con la vigente | Dos operadores pueden sobrescribir cambios sin enterarse | Control de versión esperado y conflicto explicado |
| Alta | Las reservas son aditivas; `Book` recibe pedido, rango y cantidad, sin identificador de operación | Reintentar tras una respuesta perdida puede reservar nuevamente | Identificador único por operación y repetición idempotente |
| Media | El guardado de cualquier pedido borrador dice “Reserva capacidad en Calendario” | Confunde las ventas por cantidad, que pueden usar capacidad libre | Mensaje condicionado al tipo de venta |
| Media | Resultados ofrece únicamente 24 h, 7 y 28 días y refresca cada 60 s | No permite revisar cómodamente una noche, contrato o rango exacto | Fechas personalizadas, actualización visible y filtros por venta/anunciante |
| Media | “Activa” expresa estado del contrato, sin diagnóstico continuo de por qué no entrega | Cero vistas puede parecer una avería o una campaña bien configurada sin audiencia | Estado comercial y estado de entrega separados, con explicación y siguiente acción |
| Media | La forma de una venta concentra muchos campos; el formulario aparece debajo del buscador | La siguiente acción queda fuera de la primera pantalla | Pasos cortos, resumen fijo, foco en el primer error y opciones avanzadas plegadas |
| Media | El panel permite “Crear 2 campañas de prueba” cuando la configuración demo está habilitada | Se pueden confundir datos de ensayo con ventas reales | Modo de prueba claramente marcado y excluido de métricas comerciales |

Fuentes revisadas: `admin/src/components/CommercialAds.tsx`, `admin/src/main.tsx` (Advertising), `admin/src/advertising.ts`, `admin/src/commercial.ts`, `backend/internal/advertising/delivery/{model,store,readiness,engine}.go`, documentación de operación y pruebas relacionadas.

## 3. Reglas de negocio que debe explicar la web

1. **Una aparición**: una exposición confirmada de un banner; exige dos segundos continuos con al menos la mitad visible mientras el video reproduce. Descargar la imagen, reservarla o tener un perfil conectado no cuenta como vista.
2. **Un perfil alcanzado**: un perfil distinto dentro de esa venta. Tres apariciones al mismo perfil son tres apariciones y un perfil alcanzado. Un perfil no demuestra cuántas personas están frente al televisor.
3. **Cuatro participaciones horarias**: inicialmente hay cuatro partes de las oportunidades de una hora. Una parte corresponde aproximadamente a 25 % del reparto apto. No garantiza 1.000 vistas por tener 4.000 perfiles conectados.
4. **Exclusividad**: comprar las cuatro partes evita anuncios competidores dentro del inventario y horario contratados. Solo reciben anuncios los perfiles que cumplen tiempo, contenido, edad y demás condiciones. No elimina el mínimo de reproducción.
5. **Tiempo acumulado**: pertenece al perfil, se conserva al cambiar entre películas, series y canales. Pausa, buffering, avance del video y navegación no suman tiempo de contenido. Si el video continúa debajo del banner, ese tiempo cuenta una sola vez; mostrar el anuncio no añade crédito adicional. Dos dispositivos del mismo perfil no duplican un segundo real.
6. **Primera aparición**: nunca antes de consumir al menos una hora. Cambiar de video no reinicia el acumulado ni habilita un anuncio inmediato; también se respeta la espera inicial configurada en la nueva reproducción.
7. **Meta por cantidad**: se cierra al confirmar la cantidad vendida, aunque ocurra en la primera tanda. En un objetivo de 400 con 397 confirmadas y tres en proceso no se autorizan otras 20 facturables.
8. **Fechas**: pantalla siempre en hora peruana, zona `America/Lima`. Una franja 20:00–21:00 termina a las 21:00, sin incluir esa siguiente hora. Se valida que toda presentación pueda terminar dentro de su ventana.
9. **Precio**: el importe es el acuerdo comercial; guardar una venta no cobra ni factura automáticamente.
10. **Formato actual**: publicidad de imagen PNG/JPEG. Agregar anuncios de video exigiría otro alcance de reproducción, sonido, interrupción y medición; no se ofrecerá como si ya existiera.

## 4. Organización propuesta

Menú de Anuncios:

- **Resumen:** ventas en entrega, próximas, detenidas, metas pendientes, última actualización y acciones necesarias.
- **Crear publicidad:** asistente con todos los pasos de imagen, venta, horario y revisión.
- **Mis publicidades:** búsqueda por nombre/empresa; lista con imagen, tipo de venta, avance, causa de espera y acciones.
- **Calendario:** disponibilidad real, reservas y exclusividades por hora peruana.
- **Resultados:** apariciones válidas, perfiles distintos, repetición media y avance contratado.
- **Configuración:** reglas comunes y opciones avanzadas según permisos.

Cada venta deberá poder abrir sus materiales, horarios y resultados desde su ficha, sin buscar manualmente otro registro. Mantener búsqueda y paginación para miles de registros. Los filtros activos deben verse y tener “Limpiar filtros”; no confundir una búsqueda sin resultados con un sistema sin campañas.

## 5. Asistente para un operador sin conocimientos técnicos

### Paso 1: empresa y nombre

Campos “Empresa anunciante” y “Nombre de esta publicidad”. Buscar anunciantes existentes o registrar uno; prevenir duplicados accidentales. Ejemplo de nombre: “Panadería Sol — promoción de octubre”.

### Paso 2: imagen y lugar de aparición

Subir imagen, recortar y comprobar la vista previa en una TV simulada. Opciones “Mientras mira un video” y “Mientras navega por el catálogo”. Mostrar únicamente campos aplicables. Tamaño con selector visual y medidas exactas en opciones avanzadas. Explicar si un recorte elimina texto y mostrar zona segura.

Una campaña con ambas ubicaciones tendrá resúmenes separados; la repetición del catálogo jamás controla el intervalo durante reproducción ni se suma al contrato de vistas del reproductor.

### Paso 3: qué se vende

Tres tarjetas, cada una con ejemplo y explicación:

| Opción visible | Ejemplo que se muestra |
| --- | --- |
| Apariciones del anuncio | “Vender 1.000 apariciones. El mismo perfil puede verlo más de una vez si cumple el intervalo.” |
| Perfiles diferentes | “Llegar a 400 perfiles distintos. Cada perfil cuenta una sola vez para esta meta.” |
| Participación en un horario | “Reservar 1 de 4 partes de 20:00 a 21:00. Reparto aproximado: 25 % de oportunidades aptas.” |

No preseleccionar silenciosamente una meta comercial de 400 para todos. Los valores de una plantilla deben aparecer como sugerencias editables. Para exclusividad, acción explícita “Reservar todas las partes disponibles” y resumen del alcance.

### Paso 4: cuándo y en qué contenido

Fechas, días de la semana, franjas diarias y contenidos por nombre. Atajos editables “Mañana”, “Tarde” y “Noche”; son plantillas configuradas por el negocio, no horarios codificados en la interfaz. Soportar cruces de medianoche y excepciones por fecha. El calendario indica capacidad libre antes de intentar reservar.

### Paso 5: ritmo, repetición y precio

Opciones “Entregar lo antes posible” o “Repartir hasta la fecha de finalización”. Explicar que distribuir no garantiza llegar a la meta. Máximo por perfil con opciones “Una vez”, “Hasta N veces” y “Sin límite adicional”, manteniendo siempre el intervalo mínimo.

Precio en soles, resumen del acuerdo y cálculo orientativo por mil apariciones/perfil. Una meta vencida sin completar se muestra como entrega parcial; no se amplía ni cobra automáticamente.

### Paso 6: revisión antes de activar

Texto generado con los valores reales:

> “Panadería Sol comprará 400 perfiles distintos entre el 1 y el 7 de octubre, de 20:00 a 22:00 en Perú. Su imagen aparecerá hasta 15 segundos durante películas y canales. Cada perfil debe acumular 2 horas de reproducción. La venta terminará al confirmar 400 perfiles o al vencer el plazo. Importe acordado: S/ 200.”

Debajo: imagen, reservas, condiciones pendientes y enlaces “Corregir imagen”, “Corregir horario”, “Cambiar meta”. Botones “Guardar borrador” y “Activar publicidad”. La activación vuelve a validar en el servidor la configuración actual; un resumen anterior no autoriza vender capacidad que ya se ocupó.

## 6. Qué significa configurable y dinámico

“Dinámico” significa que listas, límites, resúmenes, porcentajes y validaciones se calculan desde la configuración vigente y los datos reales. No significa permitir combinaciones imposibles ni cambiar contratos ya vendidos sin revisión.

| Ajuste | Alcance | Regla propuesta |
| --- | --- | --- |
| Tiempo visible | Material/campaña | 3–30 segundos para reproducción en esta etapa; límites enviados por el servidor |
| Tiempo entre oportunidades | Global por perfil | 1, 2, 3 o 4 horas inicialmente; mínimo de una hora obligatorio; ciclos iniciados conservan su versión |
| Espera al iniciar reproducción | Global | 30–300 segundos; etiqueta “Espera mínima después de comenzar un video” |
| Objetivo y ritmo | Venta | Meta positiva, plazo, perfiles únicos o apariciones, distribución inmediata o gradual |
| Máximo por perfil | Venta | Explicación visible; en perfiles únicos no se cuenta dos veces para la meta |
| Participaciones por hora | Inventario futuro | Cuatro por defecto. Ampliación a 1–8 como opción avanzada, con versión por hora y solo para horas futuras sin compromisos incompatibles |
| Porcentajes | Derivado | partes compradas / partes de esa hora; nunca `partes × 25` fijo cuando la capacidad cambia |
| Horarios y plantillas | Negocio/venta | Días, varias franjas, fechas excepcionales y cruce de medianoche |
| Destinos y edad | Campaña | Películas, series, canales o contenidos concretos por nombre; respeta restricciones de perfil |
| Precios y paquetes | Negocio/venta | Plantillas editables con confirmación del importe contratado; sin cobro automático |
| Informes | Consulta | Rango personalizado dentro del límite admitido por API, con fecha de corte y zona visibles |
| Pausa global | Super Admin | Mostrar cuántas ventas afecta; las exposiciones ya iniciadas y evidencia pendiente se resuelven con reglas explícitas |

Primer contrato propuesto de capacidades para la web:

```json
{
  "version": 1,
  "timezone": "America/Lima",
  "playback": {"min_interval_seconds": 3600, "interval_options_seconds": [3600,7200,10800,14400], "display_seconds": {"min": 3, "max": 30}},
  "inventory": {"default_parts": 4, "min_parts": 1, "max_parts": 8},
  "report_max_days": 31
}
```

Proponer `GET /v1/admin/ads/capabilities`. El backend valida siempre; la web no podrá ampliar estos límites por su cuenta. La capacidad por hora requerirá migración y adaptación conjunta de reserva, selección y calendario antes de mostrar la opción al usuario.

## 7. Diagnóstico comprensible y resultados

Cada ficha distingue estado comercial (borrador, programada, activa, pausada, completada, vencida o cancelada) del estado de entrega. Mostrar una o varias causas, con fecha de comprobación:

- “Empieza mañana a las 20:00”. Acción: ver calendario.
- “La imagen todavía no está publicada”. Acción: revisar imagen.
- “La publicidad está pausada para toda la plataforma”. Acción: abrir configuración si tiene permiso.
- “No quedan participaciones libres en esta franja”. Acción: elegir otra hora.
- “No se registran oportunidades aptas recientes”. Mostrar cobertura de medición; no afirmar que nadie está conectado.
- “Esperando que los perfiles acumulen el tiempo mínimo”. Solo cuando la telemetría disponible soporte esa explicación.
- “La meta está cubierta por vistas confirmadas y otras pendientes de confirmación”. Evitar entregar de más.
- “Terminó el plazo: 320 de 400 perfiles alcanzados”. Acciones: revisar resultados y preparar extensión con acuerdo nuevo.
- “Algunos televisores aún no han confirmado la vista”. Ayuda con plazo y consecuencias de liberar el cupo.

Datos mínimos en resultados: apariciones confirmadas, perfiles diferentes, avance de meta, pendientes, extras sin cobro, inicio/fin efectivo, última actualización y cobertura. Gráfica por hora con tabla accesible; filtros por empresa, venta y fecha. Totales calculados en servidor: nunca sumar perfiles únicos de distintas horas o pedidos para fabricar un total de personas.

Actualizar resultados cada 10–15 segundos con la pestaña visible; reducir consultas en segundo plano. Mostrar reintento y fecha de la última respuesta cuando falle la red. Una consulta fallida no debe parecer “0 vistas”. Exportar los mismos filtros y la misma fecha de corte que se muestran en pantalla.

Relacionar resultados con Audiencia y consumo: picos, secciones y horas vistas. Las recomendaciones deben explicar periodo y muestra, y expresar rangos. Audiencia conectada no equivale a inventario vendible: este depende también del tiempo acumulado, edad, destinos y reservas.

## 8. Problemas de producción y respuesta prevista

| Situación | Comportamiento obligatorio |
| --- | --- |
| Dos vendedores toman la última parte | Una reserva gana; la otra recibe disponibilidad actualizada y ninguna reserva parcial inesperada |
| Se pierde la respuesta de una reserva | Reintentar con el mismo identificador devuelve la misma operación, sin sumar otra parte |
| Otro administrador cambió las reglas | Rechazar la versión antigua y mostrar los valores actuales antes de guardar nuevamente |
| Cuatro empresas comparten una hora | Repartir oportunidades según partes; informar resultados reales y no prometer igualdad exacta de perfiles |
| Una empresa compra toda la hora | Excluir competidores del mismo inventario; no forzar anuncios a perfiles todavía no aptos |
| Cien TVs intentan cubrir las últimas tres vistas | Reservar como máximo tres unidades facturables, confirmar una vez por oportunidad |
| Perfil en dos televisores | Reloj sin duplicar tiempo, deduplicación por perfil y control de oportunidad concurrente |
| Imagen falla o usuario abandona antes de mostrar | Liberar reserva según estado; no inventar una impresión |
| Red falla después de mostrar | Persistir evidencia y reintentar; distinguir incertidumbre y extra tardío sin cobro |
| Cambia la hora del televisor | Decidir ventanas con tiempo del servidor y duración con reloj monotónico |
| Pausa/controles/buffering durante un banner | Terminar o suspender conforme al contrato de visualización; no contar tiempo oculto ni estorbar el video |
| Se edita una campaña con venta activa | Mostrar impacto; rechazar incompatibilidades o aplicar una nueva versión futura |
| Se cancela una venta | Liberar capacidad futura, preservar resultados e historial |
| Expira la sesión administrativa | Volver al acceso con explicación; la descarga o entrega ya programada continúa en servidor |
| Cliente alterado falsifica visibilidad | No tratar telemetría como prueba infalible; validar oportunidad, propiedad, tiempos, duplicados y anomalías |

## 9. Tareas de implementación y pruebas de aceptación

### Tarea 1 — Reglas y cambios concurrentes

Archivos: `backend/internal/advertising/delivery/{model,store,http}.go`, `admin/src/components/CommercialAds.tsx`; pruebas `backend/internal/advertising/delivery/store_test.go`.

- [x] Añadir prueba que obtiene versión V, guarda un cambio, intenta guardar de nuevo V y exige conflicto sin modificar lo primero.
- [x] Añadir prueba de reserva repetida con igual identificador: mismo resultado y una sola ocupación; distinto cuerpo con el mismo identificador: conflicto.
- [x] Implementar versión esperada, registro de operaciones idempotentes y mensajes de conflicto. La web conserva el identificador durante reintentos de la misma acción.
- [x] Exponer capacidades del servidor; usar esos límites para duración, intervalos y reportes.
- [x] Ejecutar `go test ./internal/advertising/delivery/...` con PostgreSQL temporal y verificar los casos existentes de última cuota y sobreventa.

Contrato de concurrencia: enviar `expected_version` en cambios de configuración y un `request_id` UUID en reservas. Una actualización obsoleta devuelve HTTP 409 con código distinguible y datos actuales; no reutilizar “No se pudo guardar” para todos los casos.

### Tarea 2 — Asistente y lenguaje

Crear `admin/src/components/AdSaleWizard.tsx` y `admin/src/adSaleSummary.ts`; modificar `CommercialAds.tsx`, `main.tsx`, `commercial.ts`, `operations.css` y textos relacionados.

- [x] Probar un resumen comercial generado desde los datos, por ejemplo:

```ts
expect(adSaleSummary({ advertiser: 'Panadería Sol', mode: 'REACH', goal: 400,
  intervalSeconds: 7200, displaySeconds: 15 }))
  .toContain('400 perfiles diferentes');
```

- [x] Implementar pasos 1–6 con resumen siempre visible, ayuda contextual y validación antes de avanzar.
- [x] Guardar borradores explícitamente en servidor; recuperar su estado al reingresar. Una subida fallida conserva los campos del formulario.
- [x] Sustituir mensajes por tipo de venta: una venta por cantidad no ordena reservar si no es requisito.
- [x] Probar ida y vuelta entre imagen, calendario y venta sin pérdida del borrador; teclado, foco, móvil y 200 % de zoom.
- [x] Probar creación con doble clic, respuesta perdida, sesión vencida y error de imagen; ninguna duplica una venta.

### Tarea 3 — Calendario configurable

Modificar `delivery/{store,model,engine}.go`, `CommercialAds.tsx` y añadir `AdInventoryCalendar.tsx`. Crear una migración con el siguiente número libre al implementar; no reutilizar migraciones ya aplicadas.

- [x] Probar horas futuras con 4 y 6 partes: el calendario y el motor calculan el mismo porcentaje.
- [x] Registrar la capacidad en cada hora; sustituir `%4`, `generate_series(1,4)` y límites fijos solo cuando exista la nueva fuente de capacidad.
- [x] Probar que cambiar el valor por defecto no reescribe horas vendidas ni invalida contratos anteriores.
- [x] Añadir selección por días/franjas, cruces de medianoche y excepciones; previsualizar el conjunto de horas afectadas antes de reservar.
- [x] Rechazar de forma atómica reservas que no caben; mostrar las horas en conflicto y alternativas.
- [x] Verificar que 100 % se calcula con la capacidad de esa hora y conserva exclusividad.

### Tarea 4 — Estado y diagnóstico de entrega

Crear `backend/internal/advertising/delivery/diagnostics.go` y `admin/src/components/AdDeliveryStatus.tsx`; ampliar `readiness.go`/`http.go`.

- [x] Definir `GET /v1/admin/ads/orders/{id}/diagnostics` con `as_of`, `commercial_status`, `delivery_status`, `reasons` y `suggested_actions`.
- [x] Causas con códigos estables: `CAMPAIGN_UNPUBLISHED`, `GLOBAL_PAUSE`, `OUTSIDE_WINDOW`, `NO_CAPACITY`, `GOAL_RESERVED`, `GOAL_COMPLETE`, `NO_RECENT_ELIGIBLE_OPPORTUNITY`, `MEASUREMENT_UNAVAILABLE`.
- [x] Probar que sin telemetría suficiente se devuelve incertidumbre, no una causa inventada.
- [x] Mostrar estado y acción en lista y ficha; el backend sigue siendo autoridad de activación.
- [x] Probar cada estado con datos aislados y horario controlado, incluidos vencida parcial y confirmaciones pendientes.

### Tarea 5 — Resultados y simulación

Crear `admin/src/components/AdResults.tsx`; modificar `delivery/http.go`, `admin/src/analytics.ts` y `AudiencePage.tsx` donde se vinculan métricas.

- [x] Añadir rango personalizado, filtros, actualización visible y manejo de datos incompletos.
- [x] Probar perfil repetido en tres horas: tres apariciones, un único dentro del rango; totales de pantalla y CSV coinciden.
- [x] Agregar “Simular configuración”: una línea de tiempo con reproducción acumulada, elegibilidad y reparto estimado, sin crear impresiones reales.
- [x] Mantener los ensayos con reloj acelerado en entorno de pruebas y nunca cambiar el mínimo comercial de una hora para simular.
- [x] Probar pérdida de red, reingreso, resultados tardíos y cambio de filtros durante una consulta lenta; no mostrar resultados del filtro anterior como si fueran del actual.

### Tarea 6 — Pruebas completas de negocio y cliente

Crear pruebas de navegador en `admin/e2e/advertising.spec.ts` con un ejecutor de navegador y una base aislada, integrado en `admin/package.json`. Ampliar pruebas de `delivery/engine_test.go` y pruebas Android de publicidad donde corresponda.

- [x] Crear material, venta, reservar, revisar, activar, entregar y cerrar meta de principio a fin.
- [x] Probar por separado los tres modelos de venta y los permisos de Super Admin, administrador de contenido y lectura.
- [x] Probar cuatro empresas, exclusividad, franjas cruzando medianoche, pausa global y edición concurrente.
- [x] Probar tiempo: 59:59 no entrega; al cumplir el intervalo puede entregar si el resto de condiciones se cumple; pausas y seek no suman.
- [x] Probar meta 400 bajo concurrencia: sin sobreentrega facturable y una confirmación por oportunidad.
- [x] Probar reinicio de app, pérdida de red después de mostrar y confirmación tardía sin duplicar alcance ni cobro.
- [x] Repetir carga con tráfico mixto de audiencia, oportunidades, autorización y confirmación; documentar hardware, errores, latencias, cola y recuperación.
- [x] En emulador: comprobar posición, controles, lectura, interrupción y persistencia. Registrar como pendiente la validación física de modelos de TV disponibles.

## 10. Criterios para darlo por terminado

- Un operador nuevo completa una venta sin pedir explicación sobre IDs, códigos, segundos internos o estados técnicos.
- Puede explicar con sus palabras qué compra la empresa, cuánto dura el anuncio, cuándo aparece y cuándo termina la venta.
- Cada estado sin entrega muestra causa comprobada o incertidumbre explícita y siguiente acción.
- Configuración, calendario, simulador, servidor y TV usan reglas compatibles; ningún ajuste de UI cambia solo la apariencia.
- No hay duplicación por reintentos ni sobreventa bajo concurrencia; todos los escenarios críticos pasan en una base aislada.
- Los resultados se reconcilian con los eventos y el contrato; únicos, apariciones y pendientes están claramente separados.
- Ensayo de usabilidad con al menos tres personas sin conocimientos técnicos: crear venta por cantidad, reservar exclusividad, interpretar cero vistas y localizar resultados. Objetivo: completar esas tareas sin asistencia; registrar tiempo y errores, corregir y repetir las tareas fallidas.
- Despliegue primero en pruebas, luego validación local con emulador y finalmente piloto de televisores físicos. Monitorear entrega, errores y pérdida de confirmaciones antes de ampliar.

Orden recomendado: tareas 1 y 2 primero; después 3 y 4; finalmente 5 y 6. Las mejoras se consideran listas por evidencia observable, no por prometer “100 % sin errores”.


## Registro de implementación — 27 de septiembre de 2026

Tareas técnicas implementadas y revisadas. Evidencia y límites en `docs/publicidad-validacion-2026-09-27.md`; instrucciones para el operador en `docs/operacion-publicidad.md`. Web y API locales actualizadas; se conservaron los datos existentes.

Las marcas de la sección 9 reflejan implementación y pruebas automatizadas. La persistencia del cliente se verificó con prueba de reapertura de cola y las pruebas instrumentadas del emulador; no constituyen un piloto físico. El conflicto detallado por hora corresponde a la reserva POST; liberar devuelve un conflicto general y rollback completo.

Pendientes externos de la sección 10: ensayo con tres operadores reales y piloto en televisores físicos. No se declaran realizados ni se garantiza ausencia total de errores en producción.
