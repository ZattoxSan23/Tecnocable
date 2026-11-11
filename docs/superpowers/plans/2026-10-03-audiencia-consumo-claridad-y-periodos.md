# Audiencia y consumo: plan de corrección

> **Para agentes que implementen este plan:** seguir el flujo de implementación por tareas, con pruebas antes del cambio y revisión al terminar cada entrega.

**Objetivo:** hacer confiables y fáciles de entender las cifras de audiencia, corregir el caso en que «Últimas 24 horas» aparece vacío y explicar con ejemplos qué miden minutos, perfiles, visitas y consumo.

**Arquitectura:** mantener el cálculo de señales en el backend y hacer explícitos en la API/UI los límites efectivos y la cobertura de cada rango. Separar el estado de carga y error de las secciones independientes para que el fallo de una consulta no oculte las demás; añadir pruebas con datos horarios controlados en cambios de fecha peruana y en límites de hora.

**Tecnologías:** React, TypeScript, Vitest, Go, PostgreSQL, `America/Lima`.

## Restricciones globales

- Mostrar fechas y horas en la zona `America/Lima`.
- No sumar los perfiles únicos de cada hora para obtener el total de perfiles del periodo; calcular distintos sobre el periodo completo.
- No convertir datos faltantes o archivados en cero ni presentar señales observadas como personas físicas.
- Mantener separadas la permanencia de navegación y la reproducción de contenido.
- Conservar el límite actual de 31 días por consulta y la disponibilidad de perfiles únicos de los últimos 90 días.
- Los tiempos de reproducción y navegación se almacenan por hora; indicar claramente si una hora está completa o es parcial.

## Hallazgos y pruebas de partida

- `admin/src/analytics.ts`, `periodRange("1")` toma las 24 horas cerradas anteriores: termina al inicio de la hora actual UTC y comienza 24 horas antes. `periodRange("today")` comienza a medianoche peruana y termina en el momento actual. Son ventanas distintas y no es esperable que sus totales coincidan.
- `backend/internal/audience/http/admin.go`, `parseRange`, redondea los límites a buckets horarios; para un final no alineado puede incorporar el bucket parcial actual y corta el final en `now`.
- La pantalla actualmente llama con `Promise.all` a cinco consultas (serie, secciones, contenidos, resumen del periodo y periodo anterior). Si falla cualquiera, el bloque completo no actualiza ninguna cifra y solo muestra el error general. Esta es una causa plausible de una vista que parece vacía; falta probar qué endpoint falla cuando se reproduce el incidente.
- La tabla de contenidos usa `filteredContents`, que se consulta al abrir «Secciones y contenidos», separada de la consulta principal. Se debe verificar cambio de periodo, búsqueda y tipo sin mostrar filas antiguas como si fueran del periodo nuevo.
- La interfaz explica «Permanencia navegando» como tiempo en primer plano, pero no explica que los 194 minutos son acumulados entre perfiles ni que 31 visitas no son 31 perfiles.
- La integración de Go existente prueba que los endpoints responden con datos sembrados, pero no compara aún los mismos datos bajo «Hoy en Perú» y «Últimas 24 horas».
- Auditoría de lectura ejecutada sobre el conjunto disponible: para la fecha de ejecución se encontraron datos recientes en ambos rangos. En el corte observado, contenidos devolvió 810.743 s para hoy y 640.438 s para las 24 horas cerradas; navegación devolvió 4.492 s y 1 visita en ambos. Esto confirma que había filas consultables, pero no reproduce por sí solo el estado de la sesión del usuario ni descarta fallos de una de las cinco peticiones del panel.
- Pruebas ejecutadas: `npm test -- --run` en `admin` (24 archivos, 202 pruebas aprobadas); `go test ./internal/audience/...` (aprobado); PostgreSQL aislado con `go test ./internal/audience/http -run TestAdminQueriesAgainstPostgres -count=1 -v` (aprobado para timeseries, sections, contents, insights, export CSV y live).
- La prueba PostgreSQL necesitó permiso para conectar a `127.0.0.1:15432`; la base usada fue el contenedor aislado del proyecto, no producción.

## Significado de las métricas que debe comunicar la interfaz

Para el ejemplo mostrado por la persona usuaria:

- **194 min**: suma del tiempo de navegación en primer plano registrado para Inicio dentro del rango elegido, entre todos los perfiles. Equivale a 3 h 14 min acumulados. No significa que cada uno de los tres perfiles navegó 194 minutos ni que transcurrieron 194 minutos de reloj.
- **3 perfiles únicos**: tres perfiles distintos con al menos una señal contabilizada en Inicio durante el rango. Un perfil es una cuenta/perfil configurado en la TV; no identifica personas físicas.
- **31 visitas**: 31 entradas o nuevas sesiones de navegación atribuidas a Inicio. Los avisos periódicos de actividad (cada 30 s) acumulan minutos, pero no suman una visita cada vez.
- La división orientativa es 64.7 min por perfil y 6.3 min por visita en promedio simple. Si se muestran estos promedios, deben ser secundarios, llamarse «promedio simple» y no implicar que todos tuvieron el mismo comportamiento.
- La reproducción se cuenta en «Tiempo realmente reproducido» y en «Contenidos más vistos», aunque el usuario haya llegado a la película desde Búsqueda. No se debe sumar ese tiempo a «Permanencia navegando».
- «Sin datos», «cero» y «no disponible» deben tener estados distintos. Por ejemplo: `0` solo cuando la consulta se completó y no halló actividad; «Sin datos de muestreo» cuando falta cobertura; mensaje de error cuando el endpoint no respondió.

## Archivos a revisar o modificar

- `admin/src/analytics.ts`: cálculo de ventanas de periodos y conversión de fechas Lima.
- `admin/src/analytics.test.ts`: límites horarios, medianoche peruana, fechas UTC/Lima y rango móvil.
- `admin/src/components/AudiencePage.tsx`: estados de carga/error por panel, textos, vacíos y explicación de métricas.
- `admin/src/components/AudiencePage.test.tsx` (crear si las pruebas existentes no ofrecen un render de esta pantalla): cambio de periodo, carga de secciones, mensaje explicativo y errores parciales.
- `backend/internal/audience/http/admin.go`: política de rangos efectivos y metadatos de calidad; tocar solo si las pruebas detectan discrepancia entre periodo enviado y periodo aplicado.
- `backend/internal/audience/http/admin_integration_test.go`: datos sembrados para comparar `today` y últimas 24 horas alrededor de medianoche y de una hora parcial.
- `backend/internal/audience/postgres/repository.go` y sus pruebas: solo si el caso controlado demuestra que una visita o los segundos de permanencia se acumulan incorrectamente.
- `app/src/main/java/com/tecnocable/go/presentation/advertising/NavigationAudience.kt`: revisar señales del cliente solo si el backend no recibe los límites/entradas esperados; no cambiar el cliente preventivamente.
- `backend/scripts/audience_period_audit.sql`: consulta de auditoría de solo lectura ya preparada para cotejar buckets por rango durante una reproducción autorizada.

## Plan de trabajo

### Tarea 1: hacer reproducible la diferencia entre rangos

**Archivos:** `admin/src/analytics.test.ts`, `backend/internal/audience/http/admin_integration_test.go`.

- [ ] Escribir prueba frontend con `now = 2026-10-04T01:03:00Z` (20:03 del 3 de octubre en Perú): «Hoy» empieza `2026-10-03T05:00:00Z`; «Últimas 24 horas completas» termina en `2026-10-04T01:00:00Z` y comienza 24 horas antes.
- [ ] Añadir variación con `now` exactamente al inicio de hora para evitar un bucket de diferencia por redondeo.
- [ ] En integración PostgreSQL, sembrar filas identificables en: una hora cerrada común a ambos rangos; una hora del día peruano anterior a la ventana móvil; y la hora incompleta actual. Consultar `sections`, `contents` e `insights` con cada rango y comprobar los límites inclusivos/exclusivos, segundos, inicios, visitas y perfiles únicos.
- [ ] Verificar que «hoy» incluye actividad desde las 00:00 de Perú hasta el instante de corte (bucket actual marcado provisional), mientras «24 horas completas» excluye la hora actual parcial y muestra las 24 horas cerradas anteriores.
- [ ] Correr `npm test -- --run` desde `admin` y `GOCACHE=/tmp/tcgo-go-cache TEST_DATABASE_URL='<URL de la base aislada>' go test ./internal/audience/http -run TestAdminQueriesAgainstPostgres -count=1 -v` desde `backend`.

**Criterio de salida:** ambas ventanas devuelven los datos sembrados que caen dentro de ellas y excluyen los datos fuera del límite, con fecha efectiva visible en hora peruana. Si backend y frontend no coinciden, corregir la conversión en `periodRange` o `parseRange` y mantener estas pruebas como regresión.

### Tarea 2: encontrar exactamente por qué el panel queda vacío

**Archivos:** `admin/src/components/AudiencePage.tsx`, `admin/src/components/AudiencePage.test.tsx`, `backend/internal/audience/http/admin_integration_test.go`.

- [ ] Añadir pruebas de componente con respuestas controladas para las cinco consultas principales y para la consulta filtrada de contenido.
- [ ] Cambiar el periodo de 7 días a hoy, a 24 horas y de vuelta; confirmar que la tabla de secciones y contenidos deja de mostrar filas del rango anterior durante la carga.
- [ ] Rechazar cada endpoint principal por separado en la prueba (timeseries, sections, contents, insights actual, insights anterior). Registrar qué sección del panel queda disponible y qué error se comunica.
- [ ] Separar la carga/error de cada panel o manejar resultados parciales. Un fallo en comparación histórica no debe ocultar las métricas actuales de secciones/contenidos. Errores visibles deben nombrar el dato que no pudo cargarse y ofrecer «Reintentar».
- [ ] Asegurar que `filteredContents` se vacía o se invalida al cambiar rango/tipo/búsqueda y que una respuesta abortada no pisa los resultados de la selección nueva.
- [ ] Repetir la secuencia en PostgreSQL aislado con horas Lima/UTC cruzando medianoche. Guardar en el reporte de prueba el query efectivo (`from`, `to`, zona horaria), status y cantidad de filas por endpoint; nunca registrar tokens.

**Criterio de salida:** con todas las consultas correctas, las tablas muestran resultados; si una consulta falla, el resto se conserva y el panel afectado explica el problema. Ningún cambio de periodo deja datos antiguos bajo una fecha nueva.

### Tarea 3: decidir y explicar la semántica del selector

**Archivos:** `admin/src/components/AudiencePage.tsx`, `admin/src/analytics.ts`, `admin/src/analytics.test.ts`.

- [ ] Mantener por ahora «Últimas 24 horas completas» como nombre si la ventana conserva buckets cerrados, y mostrar explícitamente la hora de inicio y fin aplicada. No abreviar el nombre a «Últimas 24 horas» mientras excluya el bucket actual.
- [ ] Para el texto de ayuda, incluir una frase sencilla: «Compara las 24 horas cerradas anteriores; no incluye la hora que aún está transcurriendo. Hoy en Perú empieza a las 00:00 y la hora actual es provisional».
- [ ] Si el producto requiere una ventana rodante real desde el momento actual, tratarla como decisión funcional separada: medir con segundos/buckets parciales en backend y agregar las pruebas de atribución parcial antes de cambiar el nombre a «Últimas 24 horas».
- [ ] Para periodo personalizado, mostrar ambos límites convertidos a hora peruana y errores de fechas invertidas, futuras o mayores a 31 días junto al selector.
- [ ] Añadir pruebas para el cambio de fecha UTC mientras Perú aún mantiene el día anterior; comprobar que no se desplaza medianoche al día siguiente.

**Criterio de salida:** al elegir un periodo, una persona puede saber qué fechas/hora incluye, y «Hoy» no se confunde con las últimas 24 horas.

### Tarea 4: hacer entendible «Permanencia navegando»

**Archivos:** `admin/src/components/AudiencePage.tsx`, `admin/src/components/AudiencePage.test.tsx`.

- [ ] Cambiar el título de ayuda a una explicación directa: «Minutos acumulados con esta sección abierta en primer plano, sumados entre todos los perfiles. La reproducción de una película se cuenta aparte en consumo».
- [ ] Debajo de las columnas, explicar: minutos = suma; perfiles únicos = perfiles distintos; visitas = entradas/sesiones registradas. Añadir que una visita puede repetirse para el mismo perfil y que los reportes son señales de perfiles, no conteo de personas.
- [ ] Poner nombres autoexplicativos y unidades (`Tiempo de navegación · min`, `Perfiles distintos`, `Entradas a la sección`) o conservar columnas y añadir descripciones accesibles con `aria-describedby`/`title`.
- [ ] Mostrar un ejemplo dinámico o una nota estática comprensible: «194 min entre 3 perfiles y 31 entradas = 3 h 14 min acumulados; no 194 min por perfil». No calcular promedio por persona como si describiera a cada perfil.
- [ ] Separar con encabezados visuales la permanencia navegando, el tiempo reproducido y el contenido visto; explicar que una película reproducida desde Búsqueda aparece en consumo, no como navegación de Búsqueda.
- [ ] Probar que un valor `null` se presenta como «Sin datos» o «No disponible», no como 0, y que una respuesta vacía exitosa sí se presenta como «No hubo actividad en este periodo».

**Criterio de salida:** alguien puede explicar correctamente el renglón Inicio de `194 / 3 / 31` sin apoyo del equipo técnico y no confunde acumulado con tiempo por persona.

### Tarea 5: comprobar que la captura de visitas y tiempo corresponde a la definición

**Archivos:** `backend/internal/audience/postgres/repository.go`, pruebas en `backend/internal/audience/postgres`, `app/src/main/java/com/tecnocable/go/presentation/advertising/NavigationAudience.kt`.

- [ ] Sembrar/reproducir una sesión con: inicio en Inicio, tres señales de 30 segundos, cambio a Búsqueda, señal, salida a segundo plano y retorno a Inicio.
- [ ] Comprobar que los heartbeats suman segundos, no entradas; que el cambio de sección cierra/acredita la sección previa y crea una entrada para la nueva; que el tiempo en segundo plano no se carga como primer plano; que no se duplican segundos por reintentos.
- [ ] Repetir con dos perfiles y sesiones simultáneas: los minutos son suma acumulada de ambos y los perfiles únicos cuentan cada perfil una sola vez en el total del rango.
- [ ] Verificar por separado la reproducción iniciada desde Búsqueda: su tiempo aparece en contenido consumido y no se suma a navegación de la sección.
- [ ] Cambiar el productor Android o su lógica solo si la reproducción evidencia eventos incorrectos; no arreglar el reporte maquillando una señal errónea.

**Criterio de salida:** una visita equivale al evento de entrada definido por el backend y las señales periódicas solo acumulan permanencia; los conteos de perfil conservan unicidad por rango.

### Tarea 6: validar la experiencia completa y cerrar la causa raíz

**Archivos:** los archivos anteriores y este informe de plan actualizado con resultados.

- [ ] Correr `npm test -- --run` en `admin`, `npm run build` en `admin`, `go test ./internal/audience/...` y el test de integración con PostgreSQL aislado.
- [ ] Repetir manualmente en el panel: «Hoy en Perú» → «Últimas 24 horas completas» → «Hoy en Perú», en pestaña Secciones y contenidos, con búsqueda activa, cambio de tipo y sin búsqueda.
- [ ] Repetir con rango vacío, rango con navegación sin reproducción, reproducción sin navegación, una consulta fallida y fecha que cruza medianoche peruana.
- [ ] Comparar el número mostrado contra respuesta API y sumas de buckets SQL; anotar si el fallo original era rango vacío, ausencia de datos en horas cerradas, endpoint fallido o estado UI retenido.
- [ ] Confirmar accesibilidad de unidades y descripciones desde teclado/lector de pantalla y revisar en ancho móvil/tablet que las columnas no escondan las unidades.

**Criterio final:** no hay discrepancia entre rango elegido, `from/to` efectivo, datos del endpoint y tabla; todas las cifras se interpretan con las definiciones de arriba; la prueba de regresión falla si vuelve el vacío para datos controlados que sí caen en el rango.

## Supuestos pendientes de confirmar mediante reproducción

- No se pudo replicar la sesión exacta del usuario desde los registros disponibles; la auditoría solo encontró datos en ambos rangos en otro corte.
- El panel acopla cinco peticiones con `Promise.all`, lo cual puede ocultar resultados completos cuando solo falla una. Se debe confirmar con prueba de componente/network antes de cerrar la causa raíz.
- «Últimas 24 horas completas» excluye deliberadamente la hora que aún transcurre. Si se desea incluir actividad hasta este instante, debe cambiar el cálculo y declararse como ventana rodante con cobertura parcial, no tratar el comportamiento actual como equivalencia de «Hoy».

## Resultado de la implementación

- La API devolvió correctamente filas de `sections`, `contents` e `insights` tanto para hoy como para las 24 horas cerradas en la base aislada. Las pruebas también comprobaron el cruce de medianoche peruana. No se necesitó modificar sus consultas.
- La carga del panel ahora conserva por separado las respuestas correctas aunque falle cualquiera de las cinco consultas. Cada bloque afectado muestra un error específico y permite reintentar. El botón de actualización vuelve a consultar incluso cuando el rango de 24 horas cerradas aún tiene los mismos límites.
- La búsqueda de contenidos invalida los resultados del filtro anterior al cambiar periodo, tipo o texto y descarta respuestas canceladas. Los errores ya no se muestran como periodos sin actividad.
- El selector muestra el periodo aplicado en hora peruana, explica la exclusión de la hora actual para las 24 horas completas y valida los rangos personalizados antes de consultar.
- Navegación distingue tiempo acumulado, perfiles distintos y entradas, con un ejemplo calculado desde la primera fila visible. Los valores menores de un minuto se muestran como tales. La reproducción utiliza minutos para duraciones cortas y horas para duraciones largas.
- Las pruebas PostgreSQL verificaron dos perfiles, entradas repetidas, señales cada 30 segundos, segundo plano, reintentos duplicados y película abierta desde Búsqueda. No se detectó un defecto en la captura del backend ni se cambió el cliente Android.
- Validación automática: 214 pruebas del panel aprobadas, compilación de producción aprobada y suite Go `./internal/audience/...` aprobada contra PostgreSQL aislado; después se añadió y aprobó la prueba específica de película abierta desde Búsqueda.
- La sesión exacta en la que se observó el vacío no estaba disponible para una prueba de navegador. La causa confirmada en el código era el acoplamiento de las cinco peticiones con `Promise.all`; la nueva prueba cubre el fallo individual de cada una. Una ventana realmente móvil hasta el minuto actual sigue siendo una decisión funcional distinta de las «24 horas completas» actuales.
