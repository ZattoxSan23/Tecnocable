# Corrección de anuncios y búsqueda administrativa — plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [x]`) syntax for tracking.

**Goal:** Eliminar instrucciones contradictorias de publicidad y permitir gestionar miles de contenidos mediante búsquedas completas y paginadas.

**Architecture:** Mantener el motor comercial y el reloj por perfil como autoridades de reproducción. Separar la presentación y configuración de catálogo de las reglas comerciales; incorporar consultas paginadas administrativas sin alterar silenciosamente los consumidores actuales de listas completas.

**Tech Stack:** React/TypeScript, Go, PostgreSQL y Android TV/Kotlin.

## Estado y restricciones

Implementado por autorización del usuario el 27 de septiembre de 2026. Ver [verificación y alcance](2026-09-27-correction-progress.md). Se preservaron los cambios preexistentes. No se activaron ventas ni se convirtieron campañas antiguas automáticamente.

- Mínimo una hora de reproducción efectiva por perfil; opciones actuales 1/2/3/4 horas.
- Hora comercial America/Lima; intervalos horarios con inicio incluido y fin excluido.
- Cuatro participaciones por hora; no equivalen a cuatro anuncios por persona.
- Los perfiles contabilizados no certifican personas físicas ni atención humana.
- Las cantidades contratadas se controlan en el servidor; el navegador nunca decide cuotas.
- No activar ventas ni convertir campañas antiguas automáticamente.

## 1. Hallazgos comprobados

1. `admin/src/main.tsx`, editor de anuncios y tarjetas: presenta `display_seconds` y `repeat_after_seconds` con el mismo resumen para CATALOG y PLAYBACK. Muestra «aparece…, espera… y vuelve a aparecer» incluso en reproducción.
2. Ese editor admite tiempo visible de 3 a 3600 segundos. `backend/internal/advertising/delivery/engine.go` y `admin/src/components/CommercialAds.tsx` solo admiten campañas de reproducción de 3 a 30 segundos para entrega comercial. Una campaña puede guardarse y después quedar excluida del selector sin explicación suficiente.
3. La frecuencia efectiva de reproducción está en `/admin/ads/delivery-policy`. No se corrige cambiando simplemente el texto a «una hora»: debe mostrarse el valor vigente, que puede ser 2/3/4 horas, y advertir que los ciclos iniciados conservan su versión.
4. Los métodos administrativos `ListMovies`, `ListChannels`, `ListSeries` devuelven listas completas. Sus consumidores incluyen dashboard, editores, categorías/destacados y selectores de destinos publicitarios. Introducir un límite sin migrarlos produciría contenidos desaparecidos y totales falsos.
5. Campañas tiene búsqueda local por nombre; pedidos filtra localmente por anunciante. Estas búsquedas no son suficientes para crecimiento sostenido ni cubren los selectores.

## 2. Modelo de publicidad que verá el administrador

### Tres conceptos explícitos

- **Material publicitario:** imagen, nombre, texto alternativo, duración visible y vista previa. El formato implementado es banner superpuesto; no convertirlo implícitamente en un spot de video.
- **Campaña:** dónde y cuándo puede utilizarse el material, contenidos permitidos, clasificación y estado de publicación.
- **Pedido/venta:** anunciante, campaña, modalidad, meta, periodo, capacidad reservada, precio acordado, límite por perfil y ritmo.

Conservar pestañas y cambiar el nombre de «Banners y campañas» a «Creatividades y campañas». Añadir acceso «Crear venta» desde una campaña compatible, llevando la campaña preseleccionada. Mostrar campaña y pedido vinculados en ambos sentidos. No exigir una nueva entidad de base de datos de creatividades para esta corrección.

### Separación por ubicación

| Configuración | Durante reproducción | En catálogo/navegación |
|---|---|---|
| Tiempo visible | 3–30 s, validado también por servidor | Duración propia de catálogo |
| Momento de primera aparición | Después del umbral acumulado y la gracia de entrada | Regla propia de catálogo, indicada expresamente |
| Repetición | Política global del perfil 1/2/3/4 h | Espera después de ocultarse |
| Venta comercial actual | Pedido activo y compatible | No se suma a la cuota comercial de reproducción |

Para PLAYBACK, ocultar «Espera después de ocultarse» y sustituirlo por un resumen de solo lectura enlazado a Frecuencia y control. Para CATALOG conservar el campo con etiqueta «Repetición en catálogo». Si la campaña tiene ambas ubicaciones, mostrar dos bloques separados; la duración compartida debe respetar el máximo de 30 segundos porque incluye reproducción. No cambiar la frecuencia de catálogo por un cambio de política del reproductor.

Texto propuesto para reproducción: «Visible hasta 30 segundos. Disponible después de 2 horas acumuladas de reproducción por perfil, según la política vigente. Requiere un pedido activo y capacidad disponible». Utilizar la duración y política reales, no números fijos. Si no se pudo cargar la política, mostrar «No se pudo consultar la frecuencia» y permitir reintentar.

Eliminar «Activa ahora» como sinónimo de publicación. Distinguir «Borrador», «Publicada», «Programada», «Vencida» y «Con pedidos habilitados». Ofrecer motivos concretos de no entrega: sin pedido, sin reserva en modalidad horaria, duración incompatible, fechas sin intersección, campaña pausada/no publicada, cuota completa, política pausada o sin audiencia apta. No prometer que estar habilitada implica entrega inmediata.

### Campañas existentes

- `repeat_after_seconds` existente se conserva para compatibilidad/catálogo y no gobierna PLAYBACK.
- Campañas de reproducción mayores a 30 s aparecen como «Requiere ajustar duración»; no ocultarlas ni recortarlas silenciosamente.
- Permitir guardar borradores incompatibles con diagnóstico; bloquear su publicación para reproducción o la activación de nuevos pedidos hasta corregirlos.
- Aplicar los mismos límites en API y web. Revisar edición de campañas con pedidos activos para que no invalide contratos sin avisar: rechazar cambios incompatibles y explicar qué pedidos deben pausarse/corregirse.

## 3. Modalidades de venta

### A. Participación horaria

Una empresa compra 1, 2, 3 o 4 partes de las oportunidades aptas de una franja. Una parte representa aproximadamente 25 % del reparto, dos 50 %, tres 75 % y cuatro exclusividad. No garantizar exactamente esos porcentajes de vistas confirmadas: influyen muestreo, afinidad de contenido, abandono, topes y fallos.

Ejemplo didáctico: 20:00–21:00, cuatro anunciantes con una parte. Si ocurren 800 oportunidades aptas comparables, el reparto esperado es cercano a 200 por anunciante; no son 200 garantizados. Tener 4000 perfiles conectados no implica tener 4000 oportunidades.

Cuatro partes impiden entregar a otros anunciantes en esa capacidad, pero siguen respetando el reloj, clasificación, destino y máximo por perfil. Una compra limitada a películas no se presenta como exclusividad garantizada sobre canales. El resumen de venta debe expresar su alcance real.

### B. Impresiones válidas

Ejemplo: 1000 exposiciones confirmadas antes de una fecha. Un perfil puede contar varias veces en ciclos diferentes si el máximo por perfil lo permite. Si se desea repetición, advertir que un tope de uno fuerza, en la práctica, a buscar perfiles distintos.

### C. Perfiles únicos

Ejemplo: llegar a 400 perfiles diferentes. El mismo perfil no vuelve a sumar a esa meta. La deduplicación es por pedido; dos pedidos distintos pueden alcanzar al mismo perfil y no se deben sumar como alcance único conjunto sin deduplicar.

Para ambas modalidades por cantidad: detener nuevas autorizaciones cuando lo confirmado más lo reservado cubra la meta; pasar a «Confirmando últimas vistas» mientras existe evidencia pendiente, y a «Completado» al confirmarse el objetivo. Si se alcanza en la primera tanda, finaliza ahí. Capacidad libre permite operar sin reservas; reservas propias priorizan capacidad pero no crean audiencia ni anulan exclusividades ajenas.

Precio: registrar importe acordado en soles y modalidad. Diferenciar «importe contratado», «entrega confirmada» y cualquier cálculo orientativo; no afirmar que se ha cobrado ni emitido comprobante. Para impresiones puede mostrarse el CPM equivalente calculado desde importe/meta; para únicos, precio por perfil objetivo. La tarifa nocturna se decide comercialmente usando demanda histórica, no una predicción garantizada.

## 4. Flujo propuesto de publicación y venta

1. Consultar Audiencia: horario, sección, perfiles reproduciendo y consumo histórico; explicar que no equivale a inventario publicitario disponible.
2. Crear campaña: nombre, imagen, texto alternativo, ubicación, duración, clasificación, destinos buscables y días/horas.
3. Crear pedido desde la campaña: anunciante, modalidad, meta cuando corresponda, fechas, precio, máximo por perfil y ritmo.
4. Reservar capacidad en el calendario para participación horaria o cuando se acuerde para una venta por cantidad. Mostrar ocupación actual y capacidad pendiente; no sobrescribir reservas ajenas.
5. Mostrar una revisión legible antes de activar: material, cliente, franja Perú, ubicaciones, cuota/participaciones, topes, frecuencia efectiva, total acordado y condiciones que impiden entregar.
6. Publicar campaña y activar pedido solo si la configuración es compatible. Mantener validaciones autoritativas de concurrencia al reservar/activar aunque la revisión previa haya sido correcta.
7. Consultar resultados: impresiones válidas, alcance único, porcentaje de meta, pendientes, extras, errores y motivo de pausa/finalización. Filtrar por nombre de pedido, campaña y anunciante.

### Ejemplo del reloj

Con intervalo de una hora: 20 minutos de película más 40 minutos de canal hacen apto al perfil. El banner se entrega en una oportunidad posterior compatible, tras validaciones y con precisión de las señales de reproducción; no prometer el segundo exacto. Si la app se cierra al minuto 55, al regresar conserva esos 55: necesita los cinco restantes y respetar la gracia de entrada. Si ya había cumplido el umbral, no aparece al abrir inmediatamente; espera la gracia y condiciones aptas. El tiempo es por perfil y la superposición del mismo perfil en dos equipos no lo duplica.

Pausa, buffering, navegación y adelantar el video no añaden tiempo reproducido. Una oportunidad sin campaña apta no genera una deuda de múltiples anuncios. Una presentación interrumpida no debe desencadenar una cascada de reemplazos. Una exposición comercial válida requiere 2 segundos continuos con al menos 50 % del banner visible; duración de 30 s no significa visualización completa de 30 s.

## 5. Búsqueda en toda la administración

La búsqueda debe responder al objeto de cada sección. En toda pantalla que liste o seleccione películas, series, episodios o canales debe poder encontrarse el contenido por nombre, incluso si nunca fue cargado en el navegador.

| Sección | Búsqueda y filtros |
|---|---|
| Películas | Título, título original cuando exista; publicación, categoría, clasificación y procesamiento |
| Series | Título; publicación, género/categoría; episodios por título y número dentro de la serie/temporada |
| Canales | Nombre y número; categoría y estado |
| Categorías y destacados | Nombre de categoría y búsqueda de títulos al asignar contenido |
| Campañas | Nombre y estado; destinos con película/serie/temporada/episodio/canal buscables |
| Pedidos | Nombre de pedido, anunciante y campaña; modalidad y estado |
| Calendario/resultados | Selector de pedidos y campañas buscable conservando filtros de fecha |
| Audiencia/contenidos | Nombre y tipo de contenido, manteniendo rango temporal; buscar antes de limitar al top 100 |
| Otras listas administrativas | Nombre de su entidad; usuarios/clientes/perfiles según permisos existentes |

Añadir acceso global «Buscar contenido» en la cabecera, con resultados agrupados y enlace al editor correcto. Los ajustes sin listas no necesitan un filtro de películas artificial. Distinguir «Buscar en mi catálogo» de la búsqueda externa para importar metadatos.

### Contrato de consulta propuesto

- Parámetros: `q`, `limit`, `cursor` y filtros explícitos por endpoint. `q` vacío lista la primera página; máximo 120 caracteres. Búsqueda parcial desde 2 caracteres; para número de canal aceptar 1 carácter numérico.
- Respuesta paginada: `items`, `next_cursor`, `has_more`, `total_matching`; selectores omiten el total cuando no es necesario y lo documentan.
- 25 elementos por defecto; listas permiten 25/50/100, máximo 100; selectores 20. Orden estable por nombre normalizado e ID o por orden explícito de la sección.
- Mayúsculas, tildes y espacios no deben impedir coincidencias: «pelicula» encuentra «Película». Mantener consultas parametrizadas y tratar `%`/`_` como caracteres, no comodines del usuario.
- Usar PostgreSQL con índices compatibles con búsqueda parcial y normalización; verificar disponibilidad de `pg_trgm` antes de elegir la migración. Sin Elasticsearch para este volumen.
- Debounce 300 ms, cancelar solicitudes anteriores y descartar respuestas tardías; conservar consulta/filtros al editar y volver.
- Separar estado sin resultados, error y carga. Accesible por teclado; selección por ID, títulos duplicados distinguidos por año/tipo/número.
- Los resúmenes globales usan consultas agregadas: nunca contar la primera página como si fuera el catálogo completo.
- Aplicar filtros a todo el conjunto antes de paginar y antes de limitar rankings; exportaciones deben indicar si incluyen todos los resultados filtrados.

Compatibilidad: introducir consultas paginadas optativas o rutas dedicadas, migrar y verificar todos los consumidores web y retirar la carga masiva solo cuando dejen de depender de ella. Las APIs públicas del cliente TV tienen un contrato independiente y no deben cambiar por accidente.

## 6. Tareas de implementación y aceptación

### A1. Unificar las reglas visibles de publicidad

Archivos: `admin/src/main.tsx`, `admin/src/components/CommercialAds.tsx`, `admin/src/advertising.ts`, `admin/src/main.test.tsx`; validación en `backend/internal/advertising/domain/` y `backend/internal/advertising/adapters/http/`.

- [x] Agregar casos de regresión PLAYBACK, CATALOG y campaña mixta: el resumen de reproducción nunca promete repetir en un minuto.
- [x] Cargar la política real y separar duración, frecuencia y horario en editor, revisión y tarjetas.
- [x] Validar 3–30 s en reproducción, explicar campañas antiguas incompatibles y mantener comportamiento de catálogo.
- [x] Comprobar que cambiar la política a 2 h se refleja en las pantallas sin alterar ciclos existentes ni repetición de catálogo.

### A2. Completar el flujo comercial y sus diagnósticos

Archivos: `admin/src/components/CommercialAds.tsx`, `admin/src/operationsApi.ts`, `backend/internal/advertising/delivery/http.go`, `store.go`, `model.go`; pruebas junto a esos módulos.

- [x] Agregar pruebas de campaña publicada sin pedido, pedido horario sin reserva, fechas incompatibles y edición inválida con pedidos activos.
- [x] Incorporar «Crear venta» preseleccionada, enlaces entre campaña/pedido y resumen previo a activación.
- [x] Mostrar porcentaje de capacidad y exclusividad con sus condiciones; distinguir capacidad, conectados, impresiones y únicos.
- [x] Validar en backend conflictos y conservar bloqueo atómico de último cupo/cuarta participación.
- [x] Verificar que campaña por cantidad se detiene en la meta y la pantalla distingue reservado, confirmado y completado.

### B1. Consultas paginadas e índices

Archivos: `backend/internal/admin/adapters/http/handler.go`, `backend/internal/admin/application/service.go`, `backend/internal/admin/adapters/postgres/repository.go` y sus pruebas; nueva migración con el siguiente número disponible.

- [x] Escribir pruebas de coincidencia parcial, tildes, parámetros inválidos, títulos duplicados, permisos y contenido fuera de la primera página.
- [x] Añadir consultas administrativas paginadas con filtros y orden estable; definir los DTO y cursores en el contrato antes de migrar consumidores.
- [x] Incorporar índices y revisar planes de consulta con 10000 películas, 2000 series y 1000 canales en datos aislados de prueba.
- [x] Medir y registrar latencia de búsqueda; objetivo orientativo p95 <300 ms en el entorno de prueba, sin convertirlo en garantía de producción.
- [x] Añadir agregados de conteo para dashboard y adaptar búsquedas publicitarias y de audiencia a filtrado previo a paginación/ranking.

### B2. Controles compartidos y listas principales

Crear: `admin/src/components/SearchToolbar.tsx`, `admin/src/components/ContentPicker.tsx` y pruebas. Modificar consumidores en `admin/src/main.tsx`, `admin/src/components/CommercialAds.tsx`, `admin/src/components/AudiencePage.tsx`.

- [x] Implementar barra de búsqueda y selector reutilizable con carga, error, teclado, debounce y cancelación.
- [x] Integrar películas, series, episodios, canales, categorías, destacados y destinos de campaña.
- [x] Migrar pedidos, campañas, calendario, resultados y audiencia; revisar las demás listas de entidades.
- [x] Añadir búsqueda global de contenidos enlazada a sus editores y mantener estado al volver.
- [x] Probar que una respuesta antigua no reemplaza una búsqueda nueva y que la selección se conserva al cambiar de página.

### C. Verificación final y documentación

- [x] Ejecutar pruebas Go de los paquetes modificados y pruebas de integración PostgreSQL para paginación, cuotas y reservas.
- [x] Ejecutar `npm test` y `npm run build` en `admin`; distinguir fallos previos de regresiones nuevas.
- [x] Si la revisión exige cambiar contratos del cliente TV, ejecutar `./gradlew :app:testLanDebugUnitTest :app:assembleLanDebug` y verificar en emulador; los cambios puramente web no requieren reinstalar Android.
- [x] Recorrer venta horaria, impresiones, alcance, campaña mixta e incompatibilidad antigua en navegador, sin activar contratos reales como pruebas.
- [x] Actualizar `docs/publicidad-y-audiencia-operacion.md` y `backend/api/audience-advertising.md` con reglas de repetición, búsquedas y ejemplos de venta.

## 7. Escenarios de producción que deben quedar resueltos

| Situación | Resultado requerido |
|---|---|
| 4000 conectados, pocos cumplen el reloj | Mostrar oportunidades/entrega reales; no prometer 4000 vistas |
| Compra de cuatro participaciones | Exclusividad sobre oportunidades compatibles, sin saltarse reloj ni clasificación |
| Meta casi completa y muchos televisores solicitan | Reservas atómicas; no autorizar por encima del cupo |
| Imagen falla o no llega a evidencia válida | No contar impresión; evitar reintentos visibles en cascada |
| Red cae después de mostrarse | Retener evidencia pendiente, reconciliar sin duplicar; extras tardíos identificados |
| Termina el horario mientras se autoriza | Respetar validación de ventana completa de presentación |
| Campaña vence antes de alcanzar meta | Informar entrega parcial; no extender ni facturar automáticamente |
| Un perfil usa dos equipos | No acelerar su reloj ni duplicar alcance |
| Catálogo y reproducción en la misma campaña | Reglas separadas y resultados comerciales de reproducción claramente identificados |
| Título buscado no está en página 1 | Encontrarlo mediante consulta al servidor |
| Cambia el catálogo mientras se pagina | Orden/cursor coherentes; refrescar resultados sin duplicar selección |
| Se elimina un destino seleccionado | Informar destino no disponible al guardar; no sustituir por otro título |
| Campaña no se entrega | Mostrar causas configuracionales y métricas; no afirmar una causa de audiencia sin datos |

## Orden recomendado

Primero A1 para corregir la contradicción que afecta a las ventas; después B1/B2 para hacer utilizable el catálogo grande; continuar A2 con selectores buscables y cerrar C. La aprobación de este documento define el alcance de implementación, no activa ninguna campaña.
