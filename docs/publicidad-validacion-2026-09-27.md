# Validación de publicidad — 27 de septiembre de 2026

Este registro distingue pruebas ejecutadas de validaciones pendientes. Los ensayos de ventas se realizan con bases desechables; no se usan las campañas comerciales locales.

## Evidencia ejecutada durante implementación

| Comprobación | Resultado |
|---|---|
| Web antes de integrar el asistente | 159 pruebas unitarias pasan |
| Web integrada | 182 pruebas unitarias pasan; compilación de producción correcta |
| Android: persistencia de confirmación, reloj visible y política del banner | 11 pruebas pasan; incluye reinicio tras respuesta perdida |
| Emulador Android TV 11: tamaño del banner y navegación del reproductor | 8 pruebas instrumentadas pasan |
| Primer recorrido HTTP real + navegador | Carga PNG, ventas por cantidad/alcance/horario, reservas, reintentos, permisos, activación y cierre de meta pasan |
| Recorrido HTTP tras correcciones y migración 46 | 6 pruebas pasan en 5,94 s; incluye configuración versionada, capacidad de 6 partes, conflictos detallados y perfiles únicos con nombres pegados que contienen espacios Unicode. La navegación usa aún la interfaz anterior; no valida el asistente nuevo |
| Límite de reproducción | 59:59 no entrega; al llegar a 1 h permite oportunidad si cumple las demás condiciones |
| Carga mixta | 4.000 perfiles, 600 aptos, meta 400:400 confirmadas, 0 reservadas al terminar, sin duplicación por reintentos |
| Recorrido final desde una base limpia | 18 pruebas pasan en 14,91 s, salida 0 y limpieza correcta de contenedores. Incluye carga/recorte y fallo de imagen, borrador recuperable, doble clic y respuesta perdida, reservas exclusivas 4+6, activación explícita, CSV del mismo corte, consulta anterior lenta, pérdida de red, configuración concurrente, conservación entre formularios y precio S/ 19,99. Incluye reserva/liberación con respuesta perdida y cambio de pestaña, rechazo 409 que permite corregir y sesión vencida durante edición con regreso al borrador guardado |
| Pantalla y teclado | Recorrido a 390 px y reflujo equivalente a 200 % (720 px a escala 2); sin desbordamiento global, foco de pasos y navegación Tab. Capturas revisadas |

## Condiciones del ensayo de carga

- Equipo local Intel Core i7-11800H, 8 núcleos/16 hilos, 31 GiB de RAM; Linux amd64.
- PostgreSQL 17 en contenedor, esquema temporal por prueba, 40 trabajadores concurrentes.
- Señales de audiencia, selección, autorización y confirmaciones repetidas. Reloj controlado solo en la prueba; mínimo comercial sin cambios.
- Duración del ensayo mixto 18,27 s. Percentil 95 de la primera fase 679 ms. La primera fase incluye señal y selección, más autorización cuando corresponde.
- Hubo 27.982 esperas de conexión al pool; tiempo agregado de adquisición 7 m 16 s entre tareas concurrentes. El pool terminó con 0 conexiones adquiridas. Son métricas del cliente de prueba, no de una cola de mensajes.
- Memoria del contenedor después del ensayo 42,84 MiB; no se midió el pico de memoria.

Estos números describen este equipo y este ensayo. No constituyen una garantía de capacidad en producción ni miden latencia completa de una TV por internet.

Repetición tras corregir el backend: PASS en 12,73 s; fase mixta 12,46 s, percentil 95 de la primera fase 196,62 ms, 27.982 esperas de conexión y 4 m 56,79 s de adquisición agregada. Terminó con 0 conexiones adquiridas, 400 confirmaciones únicas, 0 cupos reservados y venta completada. No se interpreta la diferencia de tiempos como mejora demostrada: son ejecuciones locales individuales, con estado de caché y carga del equipo variables.

## Puertas de salida

- Revisión de contratos, concurrencia, calendario y diagnósticos: aprobada tras corregir hallazgos.
- Revisión del asistente, resultados y exportación: aprobada; recorrido final integrado pasa.
- Revisión general: aprobada tras cerrar recuperación de reservas, rechazo definitivo, expiración de sesión y actualización de ventas afectadas.
- Actualización local: API lista y ambas webs verificadas en Chromium, sin excepciones JavaScript. `http://localhost:5174/` y `http://localhost:8088/admin/`; bundle desplegado `index-ClSuQBIg.js`. Se conservaron 1 venta, 2 materiales y 5 perfiles.
- Prueba con tres operadores sin conocimientos técnicos: requiere participantes reales; registrar tiempo, errores y tareas que precisan ayuda.
- Televisores físicos: requiere modelos disponibles para el piloto. El emulador no sustituye esa validación.


## Observaciones de cierre

- Al liberar reservas, el servidor puede comunicar un conflicto general sin detalle por hora; la operación sigue siendo atómica. Mejora menor pendiente: detallar también esos conflictos de DELETE.
- La instrumentación del emulador desinstaló el paquete al terminar. Se reinstaló y abrió el cliente, conectado al servidor local; se necesita volver a iniciar sesión en la app. Las cuentas y perfiles del servidor se conservaron.
- Entorno E2E eliminado al terminar; PostgreSQL temporal de pruebas detenido. No se crearon ventas de ensayo en la base comercial.

## Revisión de edición — 28 de septiembre de 2026

- Se añadió un recorrido integrado con PostgreSQL/Redis/MinIO aislados y Chromium: editar nombre, texto alternativo, ubicación, destino, fechas, días, horario diario, duración y repetición; reabrir la campaña y comparar lo guardado; sustituir el banner sin perder el horario; volver al asistente y retomar cambios aún sin guardar; rechazar una edición que deja sin ventana compatible a una venta activa; corregir el horario y guardar. Pasó 1/1.
- La revisión general posterior pasó 19/19 pruebas integradas en 17,17 s, 182/182 unitarias web y las pruebas Go de publicidad en adaptadores HTTP, aplicación y PostgreSQL. El entorno integrado se eliminó al finalizar.
- Una edición incompatible ahora devuelve HTTP 409 `CAMPAIGN_HAS_ORDERS` y la web explica el conflicto sin presentar el identificador técnico de la venta. Una operación rechazada mantiene la campaña anterior.
- Web y API locales actualizadas; API disponible, `localhost:5174` y `localhost:8088/admin/` abren en Chromium sin errores JavaScript. Antes y después había 2 ventas, 3 campañas y 5 perfiles. No se editaron campañas comerciales durante las pruebas.
- Queda pendiente el piloto en televisores físicos y con operadores reales mencionado arriba.
