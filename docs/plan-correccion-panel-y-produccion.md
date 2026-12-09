# Plan de corrección del panel y transición real a producción

**Fecha:** 13 de noviembre de 2026. **Estado:** pendiente de implementación. **Objetivo:** que crear y editar contenido sea rápido y claro, y que el servicio pueda operar con clientes reales y recuperación de datos. Este plan complementa [el plan de lanzamiento](plan-lanzamiento-produccion.md).

## Estado comprobado y decisión de alcance

El servidor en `192.168.6.39:8088` ejecuta `deploy/compose.staging.yaml`: `APP_ENV=staging`, `CUSTOMER_PROVIDER=simulated`, catálogo de demostración y HTTP por IP. La API y el panel responden, pero **ese despliegue no cumple los requisitos del perfil `production`**. `deploy/compose.production.yaml` exige PHP, y `backend/cmd/api/main.go` aún termina si se selecciona ese proveedor. El hecho de probar desde una TV o guardar películas no cambia este estado.

La prioridad inmediata de producto es simplificar el panel **sin relajar** el control de edad, el registro de decisiones ni la obligación de validar la fuente antes de publicar. En paralelo se prepara el entorno productivo real.

| Prioridad | Trabajo | Dependencia | Entrega verificable |
| --- | --- | --- | --- |
| P0 | Resumir clasificaciones y corregir el flujo de creación | Ninguna | Una pantalla compacta que conserva todas las evidencias |
| P0 | Aclarar estados de guardar, preparar y publicar | Ninguna | No se confunde un borrador guardado con una fuente fallida |
| P0 | Copias y observabilidad del servidor actual | Acceso al host | Restauración ensayada y alertas básicas |
| P0 para producción | PHP real, HTTPS, dominio y secretos | Contrato y acceso PHP | Inicio de sesión real en `APP_ENV=production` |
| P1 | Mejoras de búsqueda, tráileres y edición repetitiva | P0 del panel | Menos pasos y menos desplazamiento |
| P1 | Compatibilidad TV y carga real | Entorno productivo | Recorridos y capacidad documentados |

## 1. Clasificación por edades: reducir el espacio sin perder evidencia

**Hallazgo:** `admin/src/components/RatingReview.tsx` dibuja **todos** los candidatos de TMDB/OMDb como botones, cada uno con proveedor, país, sistema, etiqueta, edición, referencia, versión de mapeo y fecha. Los datos de varios países pueden producir una sección más alta que el resto de la ficha. El componente se usa en creación y edición de películas y series (`admin/src/main.tsx`), por lo que el cambio debe ser compartido.

### Comportamiento propuesto

1. Mostrar por defecto una sola tarjeta compacta con la **edad propuesta para Tecnocable**, su estado (`confirmada`, `pendiente` o `conflicto`) y la evidencia principal: Perú si existe y es interpretable; en otro caso, el origen de la equivalencia extranjera o la revisión editorial necesaria. No inferir una edad segura cuando falte evidencia.
2. Añadir `Ver todas las clasificaciones (N)` como sección desplegable. Dentro, agrupar por país y ordenar Perú primero; después, solo las etiquetas distintas y las ediciones relevantes. Repeticiones idénticas del mismo país/etiqueta/edición se compactan visualmente, pero la evidencia original sigue almacenada.
3. Mostrar detalles técnicos —sistema, versión de mapeo, fecha, enlace y edición— dentro de cada fila expandida. Mantener la selección explícita y la indicación de qué decisión se guardará.
4. Si hay conflicto de Perú, etiqueta sin equivalencia, cambio frente a la edad vigente o clasificación `UNRATED`, abrir el resumen con aviso visible y ofrecer `Revisar evidencia`; no esconder el motivo que bloquea publicar.
5. Colocar el campo de motivo editorial solo cuando el backend lo exige. Explicar con una línea por qué se pide y conservar el texto al expandir o cerrar detalles.
6. Mostrar la clasificación vigente separada de la propuesta al editar. Al cambiar otra cosa de la película, no sugerir que se está reemplazando la decisión de edad.

**Archivos:** `admin/src/components/RatingReview.tsx`, `admin/src/styles.css`, usos en `admin/src/main.tsx`; revisar `RatingReviewBatch.tsx` para mantener la lista de pendientes compacta.

**Aceptación:** con 20 o más candidatos la vista inicial ocupa una tarjeta breve y un botón; se puede consultar y seleccionar cada evidencia; teclado y lector de pantalla anuncian estado, expansión y selección; Perú/conflicto/edad desconocida conservan las mismas reglas de publicación actuales. Verificar películas y series, creación y edición.

## 2. Creación de películas y series: una acción por etapa

**Hallazgos:** `MovieForm` en `admin/src/main.tsx` coloca búsqueda, resultados, metadatos, clasificación, tráiler y video en una página larga. El guardado crea el borrador y luego programa la preparación (`saveVodDraft`); si la programación falla, el borrador ya existe. El error anterior `VOD_PREPARATION_DISABLED` se veía como si la película no se hubiera guardado. `TrailerEditor.tsx` presenta todos los candidatos de TMDB como botones y puede crecer de forma similar a las clasificaciones.

- [ ] Dividir visualmente en pasos claros: **buscar o crear ficha → revisar datos y edad → elegir tráiler y fuente → guardar borrador**. Mantener resumen fijo del título, estado de guardado y acción principal; no obligar a recorrer todo para ver qué falta.
- [ ] Mostrar búsqueda con resultados acotados y datos mínimos (título, año, proveedor, imagen); indicar si el título ya existe en el catálogo antes de crear un duplicado. Al seleccionar resultado, cargar detalle sin borrar las correcciones del usuario cuando la respuesta llegue tarde.
- [ ] Mostrar solo campos frecuentes al principio. Sinopsis, reparto, arte, datos técnicos y referencias quedan en secciones plegables con un resumen de contenido. No ocultar errores o campos obligatorios dentro de un bloque cerrado.
- [ ] Tráiler: mostrar el candidato preferido y `Ver otros (N)`; indicar idioma, oficialidad y origen. Distinguir **enlace YouTube**, **clip directo autorizado** y **video principal**. No prometer que un enlace YouTube se descargó ni que funcionará como miniatura TV.
- [ ] Fuente: detectar HLS/MP4 por URL, mostrar el formato antes de guardar y presentar `Guardar borrador` separado de `Preparar video`. Indicar límites de tamaño/duración y que la preparación puede tardar. El enlace HLS de prueba no debe publicarse bajo una película real.
- [ ] Tras `POST /admin/movies`, conservar ID, pasar a la ficha ya creada y mostrar tres estados independientes: `Ficha guardada`, `Fuente en cola/preparación/lista/fallida`, `Publicación pendiente/publicada`. Si falla preparar, ofrecer `Reintentar esta fuente` sobre la **misma** ficha.
- [ ] Bloquear doble envío y duplicación al refrescar, cerrar o reabrir. Permitir corregir la URL de la fuente sin perder metadata ni revisión de edad. Dar mensajes accionables según códigos de backend, no un error genérico.
- [ ] Aplicar el mismo patrón a series/episodios donde hay búsqueda, clasificación y preparación de video. Revisar también edición de películas y series para que el estado vigente sea distinguible del candidato.

**Archivos:** `admin/src/main.tsx`, `admin/src/vodSource.ts`, `admin/src/components/TrailerEditor.tsx`, `admin/src/components/SourceVideo.tsx`, `admin/src/styles.css`; ajustar API solo si faltan estados o un endpoint de consulta por ID.

**Aceptación:** un operador puede guardar una película como borrador con la preparación deshabilitada o fallida, retomar exactamente esa ficha, reintentar y publicar solo después de tener fuente válida y edad aprobada. Sin duplicados por doble clic o reintento.

## 3. Consistencia del panel: mensajes, densidad y navegación

- [ ] Auditar formularios de películas, series, episodios, canales, categorías y publicidad con la misma pauta: título, estado, campos esenciales, detalles avanzados, acción principal y retroalimentación cerca de la acción. Registrar cada pantalla auditada en una tabla de seguimiento.
- [ ] Reemplazar cadenas largas y códigos técnicos de éxito/error por mensajes cortos con causa y siguiente acción. Mantener los códigos en un detalle diagnóstico para soporte. Un éxito parcial debe decir qué se guardó y qué falta.
- [ ] Revisar cuadros de diálogo en anchuras 360, 768 y 1280 px: altura máxima, scroll interno, foco inicial/retorno, botones visibles y textos sin desbordar. Probar teclado, D-pad si el panel se usa en TV, contraste y estados de carga.
- [ ] Reducir las filas de operaciones y auditorías a un resumen y detalles expandibles. No ocultar errores, conflictos, permisos ni acciones destructivas detrás de una expansión.
- [ ] Confirmar que la vista de lista muestra estado de publicación, preparación, clasificación y tráiler en una línea legible. Enlazar cada estado con la corrección correspondiente.

**Aceptación:** sin contenido fuera de pantalla ni acciones inaccesibles; las tareas frecuentes se completan sin abrir detalles técnicos; una persona puede explicar qué se guardó y qué falta tras cada acción.

## 4. Datos de TMDB, catálogo y archivos

**Hallazgo:** `metadata_search_items` conserva resultados de búsqueda por proveedor/ID y se consulta antes de TMDB. `metadata_response_cache` guarda respuestas HTTP durante 24 horas. Guardar una película en `movies` es distinto de almacenar un resultado de búsqueda. Los videos y activos viven fuera de las migraciones SQL.

- [ ] Mostrar en el panel la diferencia entre `resultado TMDB guardado`, `ficha de catálogo creada` y `video preparado`. No prometer que toda búsqueda crea automáticamente una película publicable.
- [ ] Mantener identificadores de proveedor al crear/editar, evitar duplicados y definir cómo se actualizan metadatos sin sobrescribir cambios editoriales.
- [ ] Respaldar PostgreSQL y objetos de almacenamiento, probar restauración y verificar que se conserva `PLAYBACK_SOURCE_ENCRYPTION_SECRET`. Medir crecimiento de `metadata_search_items`, caché y VOD.
- [ ] Definir política de actualización y uso de datos de TMDB, incluyendo atribución y vigencia según el contrato de la cuenta. No convertir resultados de búsqueda en una migración SQL automática.
- [ ] Para tráiler MP4 propio, exigir un origen autorizado, límites de descarga y almacenamiento, y estado visible. Los candidatos de TMDB son enlaces a YouTube; no descargar ni republicar esos archivos sin autorización correspondiente.

**Aceptación:** un reinicio o nueva imagen conserva catálogo, búsquedas y medios; una restauración ensayada recupera una película con arte y reproducción; el panel describe con precisión lo que está guardado.

## 5. Puertas de producción real

El servidor actual es útil para pruebas internas. Antes de llamarlo producción pública:

1. **Autenticación real:** implementar el adaptador PHP; probar alta, suspensión, plan, límite de pantallas y caída del proveedor. Retirar las cuentas simuladas y las semillas de demostración del perfil público.
2. **Red:** dominio estable, HTTPS válido en Nginx, URLs públicas HTTPS de activación y VOD; compilar los tres clientes con ese dominio y validar sus restricciones de red en hardware real. Limitar acceso de administración.
3. **Datos:** copias automáticas de PostgreSQL y objetos fuera del servidor, restauración ensayada, retención y procedimiento de reversión. No usar una migración SQL como copia de las películas existentes.
4. **Operación:** supervisar salud, espacio, errores de preparación, duración de trabajos, TMDB, SSE, sesiones y reproducción. Alertar antes de saturar disco por MP4/4K.
5. **Capacidad:** acordar concurrencia del lanzamiento y probar API + video con formatos y bitrates reales. Para 10 000 espectadores seguir el [plan específico](../tasks/plan.md); el servidor actual no está certificado para ese volumen.

**Puerta final:** `APP_ENV=production` arranca con clientes reales, TLS, datos recuperables, rutas críticas verificadas y capacidad medida. Registrar versión, fecha, responsables y resultado antes de abrir acceso público.

## Orden de ejecución sugerido

1. Implementar tarjeta compacta de edad y su expansión compartida; revisar creación y edición de película/serie.
2. Separar visualmente guardar borrador de preparar fuente y corregir mensajes de éxito parcial; compactar tráileres y metadatos.
3. Ensayar en staging con varias fichas y estados (TMDB sin edad PE, conflicto PE, URL HLS fallida, preparación lenta, borrador ya guardado). Desplegar el panel sin tocar las tablas de catálogo.
4. Instalar copias y supervisión del servidor de staging y ensayar una restauración aislada.
5. Completar PHP, HTTPS, dominio y clientes; hacer prueba de carga según la meta comercial; abrir producción gradualmente.

**Regla de despliegue:** antes de cambiar API, panel o esquema, tomar copia y comprobar la versión desplegada. Si una mejora de interfaz falla, volver a la imagen anterior del panel; si una migración modifica datos, usar un procedimiento de restauración específico y no ejecutar `Down` a ciegas.
