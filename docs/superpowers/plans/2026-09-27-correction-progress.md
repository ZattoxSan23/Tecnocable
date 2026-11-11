# Corrección de anuncios y búsqueda — implementación

Fecha: 2026-09-27. Plan autorizado: [correccion-anuncios-busqueda](2026-09-27-correccion-anuncios-busqueda.md).

## Entregado

- **A1:** duración visible separada de frecuencia por perfil y horario comercial. La web lee la política real 1/2/3/4 h, actualiza el resumen al guardar una política y conserva el borrador al cambiar de pestaña. Catálogo mantiene su repetición propia. Reproducción publicada admite 3–30 s; campañas antiguas incompatibles siguen visibles con diagnóstico.
- **A2:** creación de venta desde campaña, enlaces en ambos sentidos, material previo y revisión antes de activar. Consulta de compatibilidad sin efectos; comprobación autoritativa al activar dentro del bloqueo comercial. Borradores pueden reservar capacidad. La revisión detalla por hora las participaciones N/4, porcentaje aproximado, exclusividad y compatibilidad. Campañas muestran pedidos activos vinculados.
- **B1:** 11 consultas administrativas paginadas, cursores ligados a filtros, búsqueda parcial normalizada y parámetros enlazados. Índices PostgreSQL pg_trgm/unaccent en migración 37. Agregados independientes para dashboard. Las rutas existentes y contratos TV siguen disponibles.
- **B2:** búsqueda/paginación en películas, series, temporadas, episodios, canales, categorías, destacados, campañas, pedidos, administradores y plantillas. Selectores remotos por nombre, global agrupado por tipo con acceso al editor. Audiencia filtra nombre/tipo antes del ranking de 100 y conserva totales globales. Clientes conserva su pantalla preexistente sin listado implementado; no se añadió un buscador ficticio.
- Búsquedas con espera de 300 ms, cancelación y resultados ligados a su consulta, filtros y página. Selección por ID conservada al paginar; temporadas verificadas contra su serie antes de crear episodios o iniciar análisis. Error de consulta de un destino distingue un fallo de red de una entidad inexistente, con reintento.
- Correcciones de presentación para tablet y botones de búsqueda. Exclusiones Docker evitan enviar dependencias y compilaciones generadas al construir el panel.

## Verificación

- Go: `go test ./...` con PostgreSQL local **aprobado**. Incluye pruebas aisladas de cuotas, reservas, activación, ventanas, edición y archivado de campañas, búsqueda y ranking de audiencia.
- Una primera ejecución de carga coincidió con compilaciones Docker y agotó 60 s. La repetición aislada de 8000 perfiles pasó en 14,25 s y posteriormente la suite completa pasó; el paquete de entrega terminó en 22,11 s. Estas medidas no constituyen capacidad garantizada de producción.
- Web: `npm test`: **124 aprobadas, 2 fallos preexistentes** de contratos estáticos de ProfileTemplates: restricción de madurez al cambiar a KIDS y ausencia de PIN en esa pantalla. Se contrastaron con los archivos de inicio; esa funcionalidad no se cambió como parte de esta corrección.
- `npm run build`: aprobado localmente y en Docker. Permanece la advertencia previa de paquete JavaScript mayor de 500 kB.
- `git diff --check`: aprobado.
- Navegador real: carga sin excepciones de las secciones principales; búsqueda vacía y conservación al navegar; editor desde búsqueda global; campaña preseleccionada al crear venta; revisión SHARE/IMPRESSIONS/REACH y bloqueo de SHARE sin reserva; cambio simulado de política a 2 h sin perder borrador; campaña mixta con reglas separadas; campaña antigua de 61 s visible y sin creación de venta; pantalla a 768 px sin desbordamiento horizontal.
- Respuestas demoradas simuladas: cambio de serie A a B oculta inmediatamente temporadas A; respuesta B muestra solo sus temporadas; cambiar texto conservando su normalización o A→B→A no deja búsquedas detenidas. Simulaciones limitadas al navegador, sin persistir campañas/pedidos/políticas.
- Revisiones independientes de A1, A2, B1 y revisión final de integración aprobadas tras corregir los hallazgos.
- Android no cambió en este plan; no fue necesario recompilar ni reinstalar el emulador.

## Medición de búsqueda

Datos sintéticos en esquema PostgreSQL desechable: 10000 películas, 2000 series y 1000 canales. Cien consultas completas de películas: p50 4,73 ms, p95 5,11 ms, máximo 7,08 ms. EXPLAIN confirmó Bitmap Index Scan del índice normalizado. Medición local, no garantía de latencia de producción. Consultas muy cortas y conteos exactos pueden costar más.

## Publicación local y límites

API y administrador reconstruidos y ejecutándose con Docker Compose. Migración 37 aplicada. Panel: http://localhost:8088/admin/. No se activaron contratos comerciales para probar ni se hicieron commits sobre los cambios preexistentes.

Los canales actualmente no tienen un campo independiente de número: se puede buscar un dígito cuando forma parte del nombre. Las categorías de películas/series se representan mediante géneros. Los cursores conservan orden coherente en datos sin cambios; inserciones y renombrados concurrentes pueden desplazar los límites de página. Los perfiles medidos no certifican personas físicas ni atención humana.

Guías: [operación de publicidad y audiencia](../../publicidad-y-audiencia-operacion.md), [API comercial](../../../backend/api/audience-advertising.md), [búsqueda administrativa](../../../backend/api/admin-search.md).
