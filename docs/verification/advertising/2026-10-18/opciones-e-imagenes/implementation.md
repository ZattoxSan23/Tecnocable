# Opciones comerciales e imágenes publicitarias

Corrección del formulario y de las reglas efectivas por modalidad. Se conserva la estructura de ventas, campañas y archivos existente, sin crear un segundo sistema de biblioteca.

## Comportamiento

- Participaciones: precio total y máximo por perfil; el ritmo se explica como reparto por partes de cada hora y su selector se oculta.
- Apariciones: máximo por perfil y entrega de la meta inmediata o progresiva.
- Perfiles diferentes: una vez por perfil en toda la venta, con entrega de la meta configurable.
- Precio y repetición aparecen antes de reservar. El importe no se multiplica al elegir más días.
- El límite se explica por venta completa, incluidos los días posteriores y dispositivos del mismo perfil. Pendientes e inciertas conservan su protección.
- Plantillas y cambios de modalidad usan las mismas reglas. Cambios comerciales invalidan la revisión.
- Go valida antes de normalizar campos redundantes; firmas de revisión y guardado interpretan los mismos valores. La huella de idempotencia conserva los datos de la solicitud original.
- El ritmo progresivo de las cuotas conserva su cálculo entre primera y última fecha; se explica que no garantiza cantidades iguales por franja.
- El simulador declara que no consulta el historial de repeticiones de un perfil real.

## Imágenes

- Nueva pestaña Imágenes con miniaturas, búsqueda por los nombres asociados, ampliación y reutilización.
- Una miniatura por `asset_id`, con respaldo por URL para respuestas antiguas. Varias configuraciones que utilizan el mismo archivo se agrupan, sin borrar datos históricos.
- El paso 2 ofrece subir/reemplazar o elegir una imagen guardada; desaparece la lista genérica de configuraciones como selector principal.
- Una imagen nueva hereda el nombre del anuncio; no pide otro nombre obligatorio. Se conserva el recorte y la confirmación de guardar imagen y volver.
- La biblioteca se alimenta de las imágenes guardadas durante el flujo. Reutilizar una referencia no sube ni duplica el archivo. Una subida nueva o un recorte diferente sí pueden crear otro archivo.
- La configuración vinculada a una venta se conserva para proteger su historial. La biblioteca agrupa los archivos, sin fusionar ni borrar contratos.

## Verificación

| Prueba | Resultado |
|---|---|
| Vitest | 251 pruebas, 36 archivos, sin fallos |
| TypeScript y Vite | Compilación correcta; continúa el aviso previo de bundle superior a 500 kB |
| E2E Chromium y servicios aislados | 33 pruebas, 0 fallos, 0 omitidas |
| PostgreSQL: límite SHARE 0/1/2 a través de tres días | Correcto; confirmaciones reenviadas no duplican conteo |
| PostgreSQL: revisión de REACH histórico con cap=0 | Activa con cap efectivo=1; precio modificado rechaza firma anterior |
| PostgreSQL: reintento de creación SHARE/EVEN | Misma venta; se conserva la solicitud y se guarda ritmo efectivo ASAP |
| Go completo: publicidad y audiencia con PostgreSQL temporal | Todas las suites pasaron, incluida entrega en 60,93 s |
| E2E: reutilización en biblioteca | Dos configuraciones del mismo archivo producen una miniatura; cantidad de archivos permanece igual |
| E2E: reserva de dos días | Precio total S/ 200, cap=1, pace=ASAP y dos participaciones persistidas |
| Tamaños | Galería comprobada a 390, 1024 y 1440 px, sin desbordamiento del documento |

Las pruebas E2E se ejecutaron en el proyecto Docker aislado `tcgo-ads-e2e`, que destruye únicamente su propia base temporal al terminar. Las pruebas Go utilizan otra base PostgreSQL temporal en el puerto local 15438.

## Actualización local

API y panel del entorno `development` actualizados conjuntamente con `docker compose -f deploy/compose.yaml up -d --no-deps --build api admin`. Los datos del negocio se conservaron; no se crearon ventas de prueba en ese entorno.

Comprobación autenticada posterior: API de capacidades v3, revisión requerida, compilación de una fecha/franja con una hora exacta y panel servido con `/admin/assets/index-g5spuJ93.js`. La política global sigue en 3600 segundos y `/health/ready` respondió `ready`. Esta corrección no necesita nuevas migraciones.

## Evidencia

- [Participaciones, precio y repetición antes de reservar](participaciones.png).
- Biblioteca a [390 px](imagenes-390.png), [1024 px](imagenes-1024.png) y [1440 px](imagenes-1440.png).
- [Registro completo E2E](e2e.log).
