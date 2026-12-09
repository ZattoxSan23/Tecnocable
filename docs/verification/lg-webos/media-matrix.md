# Matriz de media LG webOS

Estado: sin pruebas físicas. Ninguna fila se considera certificada por pasar en Chromium de escritorio, en el simulador o en el emulador Android.

| Fixture QA | Protocolo / pista | Modelo / webOS / firmware | Motor | Primer frame y audio | Seek / ABR / subtítulos | Resultado |
| --- | --- | --- | --- | --- | --- | --- |
| MP4 H.264/AAC con Range | video/audio | pendiente | native | pendiente | pendiente | no medido |
| HLS VOD multivariante | video/audio | pendiente | MSE / native por medir | pendiente | pendiente | no medido |
| HLS live | video/audio | pendiente | MSE / native por medir | pendiente | pendiente | no medido |
| HLS audio alternativo | audio | pendiente | por medir | pendiente | pendiente | no medido |
| HLS subtítulos | subtítulo | pendiente | por medir | pendiente | pendiente | no medido |
| 403 / segmento 404 / CORS denegado | fallos | pendiente | por medir | no aplica | recuperación por medir | no medido |

Para cada prueba registrar fecha, modelo, versión webOS, firmware, fuente de QA no sensible, motor elegido, diez arranques y diez saltos, imagen y audio percibidos, latencias p95 y errores. No registrar tickets, URLs firmadas ni credenciales. Después probar 30 cambios preview→playback y 30 cambios de fuente verificando un solo decoder activo.

La política de engine actual es provisional: MP4 nativo y HLS por hls.js/MSE si el runtime lo soporta, o HLS nativo si está disponible. La selección definitiva requiere esta matriz física.
