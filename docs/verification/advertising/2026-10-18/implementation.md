# Anuncios: implementación y verificación, 18 de octubre de 2026

Implementado el plan revisado de cadencia y franjas. API y panel actualizados conjuntamente en el despliegue local `development`; se conservaron los volúmenes de datos. La política local observada quedó en 3600 segundos: el operador puede elegir 30 min desde Configuración sin una modificación automática del acuerdo comercial.

## Cambios visibles

- Duración numérica con selector Minutos/Horas, accesos 15/30/60/120 min y límites validados de 5 min a 4 h en pasos de 5 min. Una API incompleta produce un mensaje legible y bloquea solo el guardado correspondiente.
- Fecha única o rango inclusivo y una sola entrada de horas en las franjas. Compilación en Go, solapamientos deduplicados, continuidad nocturna explícita y exclusión por fecha peruana.
- Horarios anteriores conservados al abrir; reemplazo explícito y comparación de horas. Calendario y reserva usan exactamente las horas compiladas.
- Asistente de cuatro pasos, opciones comerciales plegables y resumen adaptable. La fecha queda visible en la primera pantalla a 390, 1024 y 1440 px.
- Simulación editable de consumo previo, regreso, reproducción y pausa, con hipótesis de frecuencia. No guarda política, pedidos ni reservas.
- Revisión firmada del contrato, material, destinos, política y capacidad. Activación exige reconocimiento de riesgos. Reprogramación activa firma también las participaciones previstas y conserva resultados.
- Mensajes de cálculos y simulaciones junto al formulario; las consultas automáticas no anuncian una venta confirmada.

## Comportamiento de entrega

Una reducción se adopta al consultar un ciclo sin oportunidad activa, bajo el bloqueo existente, sin cambiar baseline ni crear deuda de varios anuncios. Los aumentos mantienen el intervalo del ciclo iniciado. Se preservan las condiciones de entrada, deduplicación por perfil y cuotas.

Se corrigió además el fin exacto de una hora al previsualizar y reprogramar: deben caber estrictamente el margen de 15 s y el banner, igual que en selección y autorización. Un banner de 10 s a las 08:59:35 ya no permite contratar esa hora como disponible para iniciar la presentación.

La participación de una empresa representa oportunidades aptas del reparto. No se pronostican futuras vistas a partir de abonados o de muestras parciales de decisiones.

## Verificación

| Comprobación | Resultado |
| --- | --- |
| Vitest de admin | 239 pruebas, 32 archivos, sin fallos |
| Build TypeScript y Vite | Correcto; persiste el aviso previo de bundle mayor a 500 kB |
| Go publicidad y audiencia, PostgreSQL desechable | Todas las suites pasaron |
| E2E completo con Chromium y servicios aislados | 30 pruebas pasaron, 0 fallos |
| Capturas y campo inicial visible | 390×844, 1024×768 y 1440×1000 |
| Reducción y aumento de intervalos | Consumo conservado; sin reemplazar una oportunidad pendiente |
| Horario anual | 8784 horas válidas; 367 días rechazados |
| Revisión caducada y cambio de participaciones | Rechazados; revisión nueva permite confirmar |
| Arranque local | Health ready; capacidades v3; migraciones 50 y 51 aplicadas |
| Prueba local de compilación autenticada | Una fecha y franja 08–09 devolvieron exactamente una hora |

El E2E completo comprueba guardados con respuesta perdida, doble clic, reservas de cuatro empresas, exclusividad de capacidad 4/6, reprogramación, sesión vencida, exportación del mismo corte, fallos de red, materiales y GIF.

### Carga de 4.000 perfiles

Comparación en la misma máquina y PostgreSQL desechable. La línea base es una copia temporal del backend actual sin la nueva relectura/adopción de frecuencia en Select; el workspace no se revirtió.

| Variante | Tiempo del escenario | p95 de primera fase |
| --- | --- | --- |
| Base sin adopción | 4,64 s | 101,64 ms |
| Motor actualizado, intervalo sin cambios | 4,54 s | 91,87 ms |
| Motor actualizado, ciclos 60→30 min | 4,47 s | 98,73 ms |

En cada caso: 4.000 perfiles, 600 aptos, exactamente 400 apariciones confirmadas para una meta de 400, sin duplicados ni sobreventa. Es una ejecución por variante y una comparación local; no constituye una garantía de latencia en producción.

## Evidencia

- [Frecuencia y unidades](frecuencia.png).
- Horario a [390 px](horario-390.png), [1024 px](horario-1024.png) y [1440 px](horario-1440.png).
- [Salida del E2E completo](e2e.log).
- [Guía operativa actualizada](../../../operacion-publicidad.md).

El runner E2E destruye únicamente su entorno desechable al finalizar. No se fabricaron impresiones ni ventas de prueba en la base local del negocio.

## Operación y reversión

Abrir `http://localhost:8088/admin/` y recargar para tomar los archivos nuevos. Anuncios → Configuración permite seleccionar 30 min y revisar el impacto global antes de guardar.

Para reducir frecuencia se conserva el consumo de los ciclos seguros; para aumentarla se espera al siguiente ciclo. No retroceder a una API que rechace los intervalos inferiores a una hora ya guardados. Las metas, importes, reservas e impresiones requieren sus operaciones auditadas, no una limpieza de tablas.
