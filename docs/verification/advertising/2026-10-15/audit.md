# Auditoría de ventas publicitarias, consumo y franjas

Fecha: 15 de octubre de 2026. Alcance: análisis y pruebas para preparar un plan; no se modificó la lógica comercial ni la interfaz de producción durante esta auditoría.

## Resultado principal

La frecuencia por consumo y la franja comercial son dos relojes independientes. Con intervalo de 3.600 segundos, 20 minutos previamente acumulados y regreso a las 19:40, el perfil llega al umbral aproximadamente a las 20:20. Una venta limitada a 19:00–20:00 no debe entregarse entonces. Esta ausencia está permitida por el producto SHARE actual, pero la web no la explica mediante un ejemplo ni puede simularla.

El motor no promete que cada TV vea cada empresa. Cuatro ventas de una parte cada una reparten las oportunidades de selección. En condiciones homogéneas, 40 oportunidades se asignaron 10/10/10/10; cada perfil recibió una sola empresa por ciclo. Asignación no equivale a impresión confirmada.

## Entorno y evidencia

- PostgreSQL 17 desechable `tcgo-ads-plan-audit-20261015`, puerto local 15437, datos en tmpfs. Las pruebas crearon y eliminaron esquemas propios.
- Web, API, PostgreSQL, Redis y MinIO bajo el proyecto Docker aislado `tcgo-ads-e2e`, puerto local 18088. Credenciales exclusivas de pruebas.
- El test de escenarios se añadió mediante `go test -overlay`; su fuente está en [window_audit_test.go.txt](window_audit_test.go.txt). No se añadió un test de caracterización al paquete productivo.
- Los tiempos se simularon con el reloj inyectable del motor y acumulados acreditados en las tablas desechables; no se esperaron horas reales ni se validó una TV física.

| Verificación | Resultado |
| --- | --- |
| Unitarias de `admin/src` | 230 aprobadas, 29 archivos |
| Go: `./internal/advertising/... ./internal/audience/...` con PostgreSQL real | 167 nodos aprobados; dos pruebas opcionales omitidas inicialmente |
| Opcionales ejecutadas después | Mixta de 4.000 perfiles y programación anual: ambas aprobadas |
| Escenarios dirigidos de esta auditoría | 9 casos aprobados como caracterización del comportamiento actual |
| Navegador: cinco archivos E2E existentes | 25 pruebas aprobadas, cero fallos y cero omitidas |
| Capturas escritorio/móvil | Sin excepciones JS; ancho del documento 390 px para viewport móvil de 390 px |

Las 25 pruebas de navegador incluyen creación/recuperación de venta, reintentos idempotentes, reserva/exclusividad, edición, sesión vencida, resultados/CSV, subida/recorte y GIF. Que pasen no demuestra la corrección de las reglas nuevas propuestas; son la línea base.

Evidencia: [resumen Go por paquete](baseline-summary.json) y [salida de las pruebas de navegador](browser-tests.txt).

## Escenarios reproducidos

Espera de entrada usada por las pruebas: 120 segundos de reproducción continua. Franja: 19:00–20:00 en Lima. Intervalo: 60 minutos acreditados desde el inicio del ciclo.

| Consumo previo | Reanuda | Primer umbral posible si continúa reproduciendo | Anuncio de la franja 19–20 |
| --- | --- | --- | --- |
| 0 min | 19:40 | 20:40 | No |
| 20 min | 19:40 | 20:20 | No |
| 40 min | 19:40 | 20:00 | No: fin exclusivo |
| 50 min | 19:40 | 19:50 | Una empresa puede ser seleccionada |
| 60 min | 19:40 | 19:42, por espera de entrada | Una empresa puede ser seleccionada |

El umbral es una posibilidad lógica, no una hora exacta garantizada en pantalla. Los heartbeats y la consulta publicitaria de 30 segundos, la carga de la imagen y la autorización pueden retrasarlo. En los casos sin anuncio se comprobó que el baseline no se consumiera.

Otros resultados:

1. **Cuatro empresas, 40 perfiles aptos y destinos iguales:** asignaciones 10/10/10/10; ninguna confirmación inventada.
2. **Una empresa apunta a otra película:** A=0, B=10, C=10, D=10 y diez selecciones vacías. No se cede a otro anunciante la participación reservada de A.
3. **Un perfil con cuatro empresas compradoras:** después de mostrar/confirmar/cerrar un anuncio, no aparece inmediatamente el siguiente. El ciclo exige otro intervalo.
4. **19:59:45, banner de 10 segundos:** `Select` devuelve una reserva, `Authorize` rechaza porque necesita margen de autorización más duración y `Diagnostics` aún devuelve `READY`. Es una inconsistencia confirmada.

Salida exacta: [scenarios.txt](scenarios.txt).

## Carga y calendario

- Ráfaga de 4.000 señales: aproximadamente 4,51 s; p95 de 96 ms en esta ejecución local.
- Ráfaga de 8.000 señales: aproximadamente 7,59 s; p95 de 80 ms.
- Mixta: 4.000 perfiles, 600 aptos, meta de 400; no superó la meta; aproximadamente 5,02 s y p95 de primera fase de 95 ms.
- Reprogramación de 8.784 horas: aproximadamente 1,23 s.

Estas cifras dependen de este equipo y de la base temporal; no son un SLA ni acreditan capacidad de producción. Evidencia adicional: [load-tests.txt](load-tests.txt).

## Hallazgos priorizados

### P0: corregir antes de cambiar la promesa comercial

- **Promesa interpretable de dos maneras.** SHARE es participación en oportunidades aptas y puede entregar cero. No es una tanda ni un número de impresiones garantizado. El asistente lo explica en texto auxiliar, pero no modela el caso de entrada tardía.
- **Estado de entrega contradictorio.** Una reserva SHARE hace que el diagnóstico anuncie `READY` antes de comprobar que todavía quepa una presentación. El cierre horario se valida en varias funciones con comparaciones diferentes.
- **Simulador insuficiente.** `simulateDelivery` solo conoce minutos, pausa y partes. No recibe hora de regreso, consumo previo separado, segmentos continuos, fin contratado o destino; no puede responder la pregunta del usuario.

### P1: operación y organización

- **Sin explicación medible de ausencia.** La API no conserva un denominador completo de decisiones rechazadas. No puede asegurar si cero anuncios se debe a falta de audiencia apta, espera de consumo, destino o capacidad. El diagnóstico reconoce parte de esa incertidumbre, pero la web necesita mostrarla con precisión.
- **Lista demasiado extensa por fila.** En la captura con 19 ventas había 19 componentes de diagnóstico, cada uno con refresco de 15 segundos. Eso supone hasta 76 peticiones por minuto solo para esos diagnósticos y genera celdas de varios párrafos.
- **Mucho contenido antes del trabajo.** Buscador global de catálogo y ayuda contextual extensa ocupan la parte superior de Anuncios. En móvil el formulario útil empieza fuera de la primera pantalla.
- **Terminología variable.** Publicidad, publicación, material, venta, partes y espacios aparecen en el mismo recorrido. Deben diferenciarse con nombres estables y ejemplos.
- **Recuperación de entrega parcial poco guiada.** Existe reprogramación y se conserva el historial, pero la acción comercial para continuar una cuota pendiente debe explicar confirmadas, reservadas y vencidas sin crear otra meta duplicada.

### P2: ejecución de pruebas

- El contexto Docker de `admin/Dockerfile` parte de la raíz y `.dockerignore` no excluye `.tools` ni el simulador LG. En este equipo `.tools` ocupa 18 GB. Se interrumpió ese primer intento y se usó una copia temporal solo de `admin/` para ejecutar las pruebas sin cambiar `.dockerignore`.
- La navegación móvil no desborda el documento en la captura, pero el encabezado, ayuda y pasos desplazan el formulario hacia abajo. No es un fallo de overflow; es un problema de jerarquía y densidad.

## Capturas revisadas

- [Ventas en escritorio](orders-desktop.png).
- [Edición de horario en escritorio](schedule-desktop.png).
- [Edición de horario en móvil](schedule-mobile.png).

## Reproducción de las pruebas

La base debe ser exclusivamente de pruebas. El comando habitual crea esquemas temporales, pero no debe apuntarse a una base de negocio.

```sh
npm --prefix admin test
```

```sh
TEST_DATABASE_URL=postgres://ads_audit:ads_audit_test@127.0.0.1:15437/ads_audit?sslmode=disable \
go -C backend test ./internal/advertising/... ./internal/audience/...
```

Para los escenarios dirigidos, crear `/tmp/tcgo-ads-plan-overlay.json` con `Replace` desde la ruta absoluta virtual `backend/internal/advertising/delivery/zz_plan_window_audit_test.go` hacia la ruta absoluta de `window_audit_test.go.txt`, y ejecutar:

```sh
TEST_DATABASE_URL=postgres://ads_audit:ads_audit_test@127.0.0.1:15437/ads_audit?sslmode=disable \
go -C backend test -overlay=/tmp/tcgo-ads-plan-overlay.json -v ./internal/advertising/delivery -run TestPlanAudit -count=1
```

Los casos de caracterización muestran lo que hace el sistema de esta auditoría; el caso `READY` deberá convertirse en una prueba del comportamiento corregido al ejecutar el plan.

Plan derivado: [ventas, franjas y consumo](../../../superpowers/plans/2026-10-15-ventas-anuncios-franjas-consumo.md).
