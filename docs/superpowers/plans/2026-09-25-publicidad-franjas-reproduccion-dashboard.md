# Audiencia en vivo y publicidad configurable — especificación revisada y plan

**Implementación posterior:** consulta [el registro de entrega y verificación](2026-09-26-implementation-progress.md). El texto siguiente conserva la especificación original.

**Estado:** propuesta funcional y técnica, revisión 2 del 25 de septiembre de 2026. Este documento reemplaza la primera versión del plan. No se ha implementado software ni modificado configuración de producción.

**Objetivo:** conocer cuántos perfiles consumen televisión, dónde y cuándo lo hacen; convertir esa información en decisiones comerciales; vender anuncios por participación horaria, impresiones o alcance único, con límites de frecuencia y cierre automático de cuotas.

**Base existente:** Go/PostgreSQL/Redis, Android TV con Media3/Compose y panel React. Reutilizar campañas, banners, destinos, clasificación por edad y sesiones de reproducción. La navegación del panel incorporará una sección propia **Audiencia y consumo**, además de **Anuncios**.

## 1. Revisión del plan anterior: errores y correcciones

| Problema detectado | Corrección adoptada |
| --- | --- |
| Solo existía un dashboard ligado a campañas; no explicaba el comportamiento general del público. | Sección independiente de audiencia en vivo, consumo histórico, secciones, títulos y análisis de horarios. |
| “Televidentes”, conexiones, perfiles y personas podían confundirse. | La cifra principal cuenta perfiles únicos reproduciendo. Cuentas y sesiones/dispositivos se muestran aparte. No se deduce cuántas personas físicas están frente al televisor. |
| Un heartbeat mantenía la sesión activa, pero no demostraba video avanzando. | Señales de estado del reproductor y de navegación, autenticadas y con caducidad; separar reproduciendo, pausado, buffering y navegando. |
| El reparto 25 % podía normalizarse entre campañas elegibles y prometer capacidad incompatible con otras ventas. | Primero asignar una de cuatro participaciones; después comprobar aptitud. Documentar el denominador de la cuota y el destino del inventario libre. |
| La venta por cantidad aparecía como una posibilidad futura sin cierre exacto. | Tres productos explícitos: participación horaria, N impresiones válidas y N perfiles únicos. Reservas de cuota atómicas y cierre al objetivo. |
| Contar impresiones después de mostrarlas permitiría exceder la meta por concurrencia. | Reservar cupo antes de autorizar presentación y contabilizar reservas en curso, reintentos y reportes tardíos. |
| Descartar el umbral por cambiar de contenido hacía perder tiempo acumulado. | Conservar progreso y una sola oportunidad pendiente; aplicar una espera breve de reproducción tras una nueva entrada para evitar publicidad inmediata. |
| Reiniciar el intervalo al crear la oportunidad podía juntar dos anuncios si el primero se demoraba. | Congelar el contador al quedar listo; empezar el siguiente ciclo al terminar/cancelar la presentación autorizada. |
| Guardar cada señal de reproducción indefinidamente crecería sin necesidad. | Presencia efímera y acumulación incremental; eventos comerciales durables y agregados para histórico. |
| Dos segundos visibles se presentaban casi como definición final. | Mantenerlo como regla comercial propuesta, versionada y visible en el contrato; la plataforma no acredita atención humana. |

Hallazgo confirmado en el código actual: `BottomBannerAd.runBannerCycle` muestra al cargar y luego espera para repetir; `advertising.Service.Active` elige por especificidad/prioridad; el heartbeat de `playback` solo renueva la sesión. No existen todavía el motor de audiencia ni la contabilidad de cuotas descritos aquí.

## 2. Organización de la web

**Dashboard general:** resumen con “Perfiles viendo ahora”, “Pico de hoy”, “Horas vistas hoy” y acceso a la sección completa. Mostrar hora de actualización y estado de calidad de datos.

**Audiencia y consumo**, sección propia del menú, con cinco vistas:

1. **En vivo:** perfiles reproduciendo, cuentas únicas, sesiones/dispositivos, navegando, pausados y con buffering; evolución reciente y reparto por tipo de contenido.
2. **Horarios y picos:** mapa de calor día de semana × hora peruana, curvas por minuto/hora, picos y comparación entre periodos.
3. **Secciones y contenidos:** permanencia en Inicio/Películas/Series/Canales/Mi lista/Búsqueda, consumo real de Películas/Series/Canales y títulos/canales con mayor tiempo visto.
4. **Análisis y recomendaciones:** tendencias explicadas, cambios de demanda, previsión de oportunidades publicitarias y alertas de calidad.
5. **Reportes:** filtros, comparación, CSV y reportes guardados con sus definiciones y fecha de corte.

**Anuncios**, con vistas de campañas, calendario de cuatro participaciones, pedidos por vistas, resultados y configuración. Audiencia comercial proyectada puede enlazar al análisis general, pero las métricas y permisos siguen siendo claros.

## 3. Contrato de medición de audiencia

### 3.1 Qué representa cada cifra

| Métrica | Definición y uso |
| --- | --- |
| Viendo ahora | Perfiles distintos con reproducción principal activa, aplicación en primer plano, sesión vigente y señal reciente. Un mismo perfil en dos TV cuenta uno. |
| Cuentas viendo ahora | Cuentas distintas de esos perfiles. Dos perfiles de una cuenta cuentan dos perfiles y una cuenta. |
| Sesiones reproduciendo | Reproducciones activas por aparato/sesión. Permite entender por qué hay más sesiones que perfiles. |
| Navegando ahora | Perfil activo en una pantalla del catálogo, sin reproducción principal en ese dispositivo; las previsualizaciones no lo convierten en espectador de TV. |
| Pausados / buffering | Estados separados; no suman a “viendo ahora” mientras se informa ese estado. |
| Alcance de audiencia | Perfiles distintos que reprodujeron contenido durante el periodo elegido. No es la suma de usuarios por hora. |
| Horas vistas | Unión de intervalos válidos por perfil, dividida entre 3600; dos dispositivos simultáneos del mismo perfil no duplican tiempo en la métrica principal. |
| Concurrencia media | Integral de perfiles reproduciendo sobre el periodo / segundos con datos válidos. No promediar promedios de intervalos de distinta duración sin ponderar. |
| Pico observado | Máximo de la serie muestreada, con fecha/hora, intervalo de muestreo y duración. No llamarlo máximo instantáneo exacto. |
| Permanencia de navegación | Tiempo en primer plano dentro de una sección, con presencia vigente; describe pantalla abierta, no atención humana. |
| Conversión a reproducción | Visitas de sección que iniciaron una reproducción principal dentro de esa visita / visitas válidas de esa sección. |
| Cobertura de datos | Parte de sesiones/versiones compatibles que reportan telemetría, huecos detectados y retraso del procesamiento. Una caída de datos no se presenta como cero espectadores. |

La TV no puede verificar cuántas personas están mirando físicamente ni si alguien se quedó dormido. La etiqueta será **“Televidentes en vivo · perfiles reproduciendo”**, con explicación accesible del método.

### 3.2 Señales y frescura propuestas

- Reutilizar el heartbeat de reproducción cada **30 segundos** y emitir cambios de estado relevantes (inicio, pausa, buffering, fin, cambio de perfil/contenido, entrada/salida de primer plano). La navegación usa una señal de presencia semejante mientras está en primer plano.
- La web consulta presencia agregada cada **10 segundos**; una sesión deja de contarse al llevar **90 segundos** sin señal. Cerrar/apagar normalmente envía fin inmediato; un corte eléctrico puede tardar hasta ese límite en reflejarse.
- Mostrar “Actualizado hace X s”, cantidad de señales pendientes y “datos incompletos” si falla la ingestión. En vivo es una estimación reciente, con latencia explícita.
- Identificar sesión, dispositivo, perfil, secuencia y versión del evento. El servidor valida propiedad de cuenta/perfil y usa tiempo de recepción más duración monotónica acotada. Eventos antiguos no resucitan presencia.
- Los fallos de telemetría jamás detienen la reproducción. Limitar tamaño/reintentos y enviar en lotes breves; no disparar una petición por cada segundo.
- El umbral se evalúa con segundos acreditados: nunca antes de 3600 s, aunque la autorización pueda llegar después por el siguiente heartbeat o por red. Mostrar esa precisión operativa en las pruebas; no prometer presentación al segundo exacto con señales cada 30 s.
- No usar el avance de posición como tiempo visto: adelantar una hora no acredita una hora. A velocidad 2×, treinta minutos reales reproducidos acreditan treinta minutos; se puede informar duración de contenido recorrida en otra métrica.

### 3.3 Atribución a secciones y contenidos

Guardar dos dimensiones independientes:

- **Origen de navegación:** sección desde la que se abrió el contenido, como Búsqueda o Mi lista.
- **Consumo principal:** película, episodio/serie o canal, con ID estable y clasificación aplicable.

Ver una película abierta desde Búsqueda suma consumo a **Películas** y atribuye su inicio a **Búsqueda**. No se registra una hora de navegación en Búsqueda mientras se ve esa película. En televisión en directo el intervalo de reproducción cuenta como consumo de **Canales**.

Al cambiar de sección/contenido se cierra el tramo previo. Una sesión que cruza las 21:00 se reparte entre 20:00–21:00 y 21:00–22:00; no se asigna entera a la hora de inicio. Los intervalos son [inicio, fin), en UTC, presentados en `America/Lima`.

Un perfil en dos dispositivos cuenta una vez en el total global. Para las gráficas cuya suma debe coincidir con ese total se asigna a una sesión principal: reproducción sobre navegación y, entre reproducciones, sesión de inicio más reciente, conservándola hasta fin/caducidad. Otras vistas pueden mostrar alcance no excluyente por categoría, señalando que **no se suma** para obtener el total. Mantener tiempo técnico por dispositivo por separado para diagnosticar concurrencia.

## 4. Análisis inteligente de consumo

El análisis debe explicar cada resultado con periodo, muestra y métrica. Primera versión basada en reglas y estadísticas sobre datos propios; no requiere un servicio de IA para contar o facturar.

### 4.1 Informes y visualizaciones

- Mapa de calor por día/hora con selector de concurrencia media, pico observado, perfiles únicos y minutos vistos.
- Ranking de franjas por consumo real y por oportunidades publicitarias previstas, incluyendo participación de Películas, Series y Canales.
- Curvas comparadas de hoy/ayer y mismo día de semanas anteriores; comparación de la hora actual solo contra el mismo tramo transcurrido.
- Evolución de permanencia, inicios y abandonos por sección; duración media/mediana de reproducción por contenido, sin confundir un cambio de canal con fallo.
- Top de títulos y canales por horas vistas, perfiles únicos e inicios. En episodios mostrar además serie/temporada.
- Relación entre buffering/errores y caída de audiencia. Mostrar correlación observada, no afirmar que una campaña o título causó el cambio.
- Picos de al menos varios minutos frente a subidas aisladas. Alerta de mayor demanda o descenso inusual comparando contra días/horas equivalentes.

Ejemplo de texto generado con datos reales: “Durante los últimos 4 viernes, 20:00–22:00 concentró X % del tiempo visto; Canales representó Y %. La mediana de oportunidades publicitarias fue Z”. Si falta muestra se muestra “Aún no hay histórico suficiente”.

### 4.2 Pronóstico comercial y límites

- Base configurable: últimas **4–8 semanas**, comparando el mismo día de semana y hora. Mostrar número de observaciones y rango histórico bajo/central/alto; no presentar ese rango como garantía o intervalo de confianza estadística sin validarlo.
- Separar fechas atípicas, eventos especiales y caídas conocidas; cualquier exclusión queda visible. No inventar automáticamente calendarios deportivos o feriados.
- Pronosticar **oportunidades válidas**, usando distribución del progreso hacia el umbral, cadencia configurada, perfiles repetidos, edad, destino, límites por perfil e inventario ya comprometido. “4 000 conectados” no equivale a “4 000 anuncios disponibles”.
- Para pedidos de alcance único, descontar perfiles ya alcanzados o reservados en ese pedido. Si la audiencia se repite, las impresiones pueden crecer y el alcance no.
- Mostrar escenario conservador/base/alto y fecha probable de terminación de una cuota. Con poco histórico permitir publicar sin garantía automática, mostrando estimación insuficiente.
- Las recomendaciones no cambian tarifas, contratos ni cadencia por sí solas. El administrador puede simular “1 h frente a 2 h” antes de aplicarlo; el pronóstico se etiqueta como simulación.
- Descontar también la demanda de los demás pedidos por cantidad activos y programados. Dos propuestas comerciales no pueden usar cada una el mismo pronóstico libre como si la otra no existiera. Una venta con fecha garantizada requiere reservar capacidad en una operación atómica; las ventas sin reserva se rotulan como entrega según disponibilidad.

## 5. Tres modalidades de venta

| Modalidad | Qué compra la empresa | Cuándo termina |
| --- | --- | --- |
| Participación por franja | 1–4 partes de una franja horaria, con cuota objetivo de 25/50/75/100 % del inventario común. | Al acabar las franjas contratadas, o por cancelación explícita. |
| Cantidad de impresiones | N exposiciones válidas; un perfil puede aportar varias respetando cadencia y topes. | Cuando se confirman N impresiones. |
| Cantidad de perfiles únicos | Llegar a N perfiles distintos con exposición válida. Recomendación para “quiero que me vean 400 perfiles”. | Cuando se confirman N perfiles únicos del pedido. |

El formulario obliga a elegir **impresiones** o **perfiles únicos**; la palabra “vistas” sola no identifica la unidad de venta. Una campaña puede tener varios banners, pero el objetivo pertenece al pedido/campaña y no se reinicia por editar una imagen. Compras posteriores generan un pedido nuevo o una ampliación versionada.

### 5.1 Pedido por cantidad

Campos: anunciante, unidad, objetivo, precio acordado, fecha de inicio, fecha límite, franjas permitidas, destinos, clasificación, banners, máximo por perfil, ritmo y estado.

- Ritmo **lo antes posible**: consume inventario disponible tan pronto haya oportunidades aptas. Si alcanza la meta en la primera tanda, termina en esa tanda; no espera otra hora o día.
- Ritmo **distribuido**: reparte la meta entre las ventanas hasta la fecha límite, acelera solo dentro de la capacidad disponible si va retrasado.
- Ejemplo: pedido de 400 perfiles únicos con 1 000 oportunidades aptas libres después de descontar contratos ajenos. Reserva y autoriza como máximo 400 cupos de perfiles nuevos simultáneamente; al confirmarse la meta se cierra. Las incidencias de red siguen la conciliación de la sección 6.3. El mismo perfil en dos televisores no consume dos cupos.
- Ejemplo: pedido de 400 impresiones. Si 200 perfiles lo ven dos veces, en ciclos separados, se completa; el reporte muestra 400 impresiones y 200 perfiles únicos.
- Meta parcialmente cumplida al vencer: estado **Vencida con entrega parcial**, con entregado/faltante y política pactada de extensión, compensación o cierre. No extender ventanas ni cobrar el total automáticamente.
- Si se pide reducir la meta por debajo de entregado + reservado, la web bloquea la edición directa y propone cierre/ampliación según corresponda. No borrar ni reescribir entregas históricas.

### 5.2 Convivencia con las cuatro participaciones

1. Cada oportunidad se asigna de forma equilibrada a una de las cuatro participaciones de esa hora. Si A compra una, su participación objetivo se calcula sobre todas las oportunidades del inventario común; segmentar solo a una película reduce su entrega posible y debe reflejarse en el pronóstico.
2. Participación reservada: entregar a su campaña si es apta. Una campaña exclusiva con cuatro bloquea toda la franja incluso para pedidos por cantidad.
3. Participación **sin reserva comercial**: puede alimentar pedidos por cantidad. Los pedidos por cantidad no consumen las partes vendidas a otra empresa.
4. Una participación reservada con audiencia incompatible queda sin entrega por defecto. Su cesión como entrega adicional requiere configuración explícita del contrato. Una pausa conserva la reserva hasta liberación; no se da por libre silenciosamente.
5. Entre pedidos por cantidad que comparten inventario libre, usar distribución según meta pendiente y ventanas restantes, con prioridad contractual explícita y límite de concentración. Un pedido grande no debe monopolizar indefinidamente los pequeños. “Lo antes posible” no garantiza monopolio ni plazo.
6. Para garantizar capacidad a un pedido por cantidad se reservan participaciones horarias explícitas a su favor, con los mismos controles de sobreventa. La interfaz puede cotizar esas ventanas como paquete.
7. Al completarse un pedido por cantidad que tenía capacidad reservada, se liberan las oportunidades futuras no consumidas de sus ventanas. El calendario conserva historial de lo reservado/liberado; ninguna cuota restante se entrega a una campaña terminada.

Se comprueba disponibilidad en una transacción, bloqueando filas de inventario por franja; la suma de participaciones comprometidas nunca supera cuatro. La condición no se implementa solo en React ni como comprobación aislada antes de insertar.

Las cuatro participaciones limitan la capacidad comercial simultánea. Si varios pedidos por cantidad terminan sucesivamente dentro de la misma hora, pueden haber aparecido más de cuatro anunciantes distintos durante esa hora, siempre dentro del inventario libre y de la cadencia de cada perfil. Si gerencia quiere limitar además a cuatro empresas distintas por hora, será una política adicional explícita de admisión, con menor capacidad de rotación; no confundir ambos límites.

## 6. Cuotas sin duplicaciones y cierre automático

### 6.1 Estado comercial y estado de entrega

Estado comercial: borrador → reservado/programado → activo → pausado/finalizado/cancelado/vencido. Un borrador no ocupa inventario; reservar sí.

Estado de un pedido por cantidad: **Pendiente → Entregando → Confirmando últimas vistas → Completado**. Puede pasar a pausado, cancelado o vencido parcial. “Confirmando” significa que toda la cuota restante está reservada en dispositivos; no significa que ya se haya visto.

Cada oportunidad atraviesa: disponible → cupo reservado → presentación autorizada → impresión confirmada, o fallida/cancelada/en conciliación. Las transiciones son idempotentes y conservan auditoría.

### 6.2 Regla de reserva

Invariante por pedido: **confirmadas + reservas vigentes o inciertas ≤ objetivo**.

- La selección y reserva de un cupo ocurren atómicamente en el servidor. Con 399 confirmadas de 400, un solo televisor obtiene el último cupo aunque haya 100 solicitudes simultáneas.
- Para alcance único, reservar también el par pedido/perfil con unicidad. Un perfil ya confirmado queda excluido del pedido; cambiar dispositivo o banner no lo convierte en nuevo.
- Antes de mostrar, el TV confirma que el cupo sigue vigente. Un banner precargado no es autorización permanente. La autorización contiene oportunidad, perfil/sesión, campaña, versión y plazo corto de presentación.
- La confirmación valida esas referencias y se acepta una vez. La respuesta puede perderse y reintentarse sin incrementar el contador.
- Al confirmar el objetivo se cierra el pedido en la misma operación durable y se invalidan asignaciones futuras. El cambio se propaga al panel y a los selectores.
- Una impresión reportada tarde se valida contra la autorización histórica, no solo contra que la sesión siga conectada al llegar el reporte.
- Al vencer el contrato se bloquean nuevas autorizaciones. Una exposición acreditada dentro de su ventana puede confirmarse durante conciliación; el reporte pasa de provisional a cerrado y cualquier ajuste posterior conserva la versión anterior. Una exposición iniciada fuera de su autorización no acredita la meta.

### 6.3 Cortes de red y límite real de precisión

No se puede garantizar simultáneamente “exactamente N exposiciones físicas” y reutilizar inmediatamente cupos de televisores que dejaron de responder: alguno pudo mostrar el anuncio antes de desconectarse. El producto garantiza **no facturar más de N unidades** y controla la sobreentrega física con este protocolo:

- Descargar la imagen antes de solicitar autorización final. Si no hay autorización online, el TV no inicia el anuncio.
- Reserva inicial sugerida: 60 s; autorización de inicio: 15 s; reserva confirmada como iniciada permanece ocupada durante presentación y conciliación.
- Si hay cancelación antes de autorizar, el cupo se libera. Si pudo mostrarse pero falta confirmación, pasa a **incierto** y no se ofrece inmediatamente a otro televisor.
- Esperar una ventana de conciliación propuesta de **24 h**, con eventos persistidos en el cliente y reintentos limitados. Es una configuración operativa que debe validarse en pruebas de red.
- Pasada la ventana, la política comercial elige mantener el cupo en revisión o liberarlo. Si se libera y luego llega una evidencia válida, registrar exposición tardía adicional **sin cobro**, sin ocultarla ni aumentar la meta facturada.
- El panel muestra confirmadas, pendientes, inciertas, liberadas y extras sin cobro. Un pedido detenido por incertidumbre explica el motivo.
- Un apagado/pausa de campaña bloquea nuevas autorizaciones; una presentación ya autorizada puede terminar dentro de su validez. No prometer apagado instantáneo de televisores sin conexión.

## 7. Frecuencia y experiencia de reproducción

### 7.1 Reglas configurables

- Ámbito inicial: **perfil**. Intervalo global de **1, 2, 3 o 4 horas** de reproducción válida; mínimo obligatorio 3600 segundos, aplicado también por el servidor. Las campañas pueden tener topes que reduzcan su frecuencia, nunca saltarse ese mínimo.
- Conservar progreso entre contenido, dispositivo y reinicio de app. La unión de intervalos por perfil evita duplicarlo por dos aparatos. No contar pausas, buffering, pantalla en segundo plano, vistas previas ni adelantos.
- Al alcanzar el umbral, mantener **una** oportunidad lista y congelar acumulación publicitaria. No acumular una cola de anuncios cuando faltan campañas.
- Elegir la campaña de la franja **en que se va a autorizar la presentación**, no de la hora en que comenzó la película. Validar también su vigencia al empezar.
- Si hay controles, diálogo, pausa o no hay campaña apta, posponer sin borrar tiempo. Reintentar de forma acotada al reanudarse reproducción/cambiar elegibilidad; no bloquear video.
- Al abrir un nuevo reproductor o volver del segundo plano, exigir además **60 segundos de reproducción continua** antes de presentar una oportunidad ya pendiente. Es una gracia de entrada propuesta configurable; reiniciar la app no debe disparar un banner al instante.
- Durante presentación y mientras haya un resultado incierto de esa oportunidad no crear otra oportunidad para ese perfil. Al terminar/cancelarse la presentación autorizada se inicia el siguiente ciclo; si hubo cualquier exposición, el siguiente anuncio requerirá el intervalo completo otra vez. Así una demora del primero no junta dos banners.
- Una carga fallida antes de presentar no reinicia la hora acumulada; se puede intentar otra campaña, conservando la misma oportunidad y liberando el cupo fallido de forma segura.
- Por defecto, banner de 10 segundos. Para reproducción se propone rango operativo de **3–30 s**; duraciones mayores quedan fuera del producto inicial hasta acordarlas. Tamaño, ubicación y ocultamiento siguen la política TV. El tiempo del banner se excluye del contador publicitario, aunque la audiencia general sigue consumiendo contenido si el video continúa.
- Al cambiar el intervalo global, el ciclo en curso conserva su versión; el nuevo intervalo rige en el siguiente. Los topes comerciales por campaña se validan en cada autorización.

### 7.2 Ejemplos

| Situación | Resultado |
| --- | --- |
| Nuevo perfil reproduce 59 min. | Ningún anuncio. |
| Ve 35 min de una película y 25 min de un canal. | Completa una oportunidad; muestra si es apta y terminó la gracia de entrada. |
| Cumple la hora a las 21:03 aunque empezó a las 20:03. | Usa campañas autorizadas a las 21:03. |
| Cumple la hora, abre el menú y cambia película. | Conserva oportunidad; espera 60 s de reproducción en la nueva entrada antes de mostrar. |
| No hay campañas durante tres horas. | Mantiene una oportunidad pendiente; no crea tres anuncios consecutivos. |
| Banner retrasado se muestra a las 21:20. | El siguiente requiere el intervalo completo de reproducción después de acabar esa presentación. |
| App se cierra al llevar 40 min y se abre al día siguiente. | Conserva 40 min; necesita 20 min adicionales con intervalo de una hora. |
| Dos dispositivos usan un perfil durante 30 min simultáneos. | Cuenta como máximo 30 min para ese perfil y autoriza una sola oportunidad. |

## 8. Definición de vista y resultados de anuncios

Propuesta inicial de impresión válida: banner cargado, al menos **50 % visible durante 2 segundos continuos**, reproducción activa y autorización vigente. El periodo de 2 s empieza después de alcanzar esa visibilidad en la animación. Pausa/ocultamiento antes del umbral reinicia el tramo continuo; no convierte dos fragmentos de 1 s en una vista. Es una definición interna propuesta para banners, no una afirmación de certificación externa.

Una oportunidad permite una sola impresión válida, aunque el banner reaparezca tras cerrar controles. Una campaña por alcance único acredita un perfil una vez por pedido completo, incluyendo todos sus banners y ventanas. La impresión válida es requisito para sumar alcance.

Dashboard comercial:

- Objetivo y unidad, confirmadas, reservadas, inciertas, faltantes, extras sin cobro y estado.
- Alcance único, impresiones, frecuencia media, reproducciones completas del banner y fallos de carga.
- Entrega por hora/día, participación contratada frente a real, inventario libre y causas de no entrega.
- Proyección de fin, riesgo de incumplimiento y ventanas recomendadas compatibles con contratos existentes.
- Filtros por anunciante, pedido, campaña, ubicación, contenido y periodo; exportación con unidad, zona horaria y versión de la regla.
- Reporte provisional mientras llegan eventos; fecha de cierre y ajustes trazables después. Alcance total recalculado con perfiles distintos; no sumar alcances por hora/campaña.
- Evitar porcentajes con denominador ambiguo: cobertura = oportunidades con impresión / oportunidades listas; entrega de cuota = unidades confirmadas / objetivo; proporción horaria = asignaciones a participación / oportunidades del inventario común. Mostrar extras aparte.

Catálogo mantiene inventario y métricas propios. Primera versión de pedidos por cantidad: ubicación **Reproducción**. Si luego se permite vender catálogo o mezclar ubicaciones, cada contrato debe especificar qué exposiciones acreditan la meta; no sumar catálogo silenciosamente para cumplir una venta de TV.

## 9. Configuración y límites

| Área | Configurable | Restricción |
| --- | --- | --- |
| Audiencia | Periodo, granularidad, secciones, contenido, comparación, umbrales de alerta, retención. | Identificadores y fórmulas consistentes; no cambiar históricos de modo silencioso. |
| Frescura | Heartbeat, caducidad, refresco web. | Defaults 30/90/10 s; validación de relaciones y capacidad antes de cambios. |
| Frecuencia | 1/2/3/4 h, gracia de entrada, topes por perfil/campaña/día. | Mínimo 1 h y una oportunidad por ciclo; topes no aumentan frecuencia. |
| Venta horaria | Fechas/días, participaciones 1–4, tarifa, segmento, cesión de sobrantes. | Cuatro es el límite del producto inicial; cambiar capacidad requiere versionar inventario futuro sin alterar reservas. |
| Venta por cantidad | Impresiones o perfiles únicos, meta, fechas, ritmo, franjas, precio. | Meta positiva, deduplicación y reservas; ningún pedido invade exclusividad ajena. |
| Banner | Imagen, texto, duración, dimensiones permitidas. | Límites de reproducción y clasificación por edad; variantes comparten objetivo. |
| Medición | Regla de exposición y conciliación. | Versionada por contrato; no reinterpretar impresiones anteriores. |
| Operación | Pausa global de anuncios, bloqueos por versión de app, pruebas, retención. | La pausa no interrumpe video; pruebas excluidas de reportes comerciales. |

Todo cambio relevante registra quién, cuándo, valor anterior/nuevo y fecha de aplicación. Permisos diferenciados para ver audiencia, gestionar campañas, reservar inventario, modificar medición y exportar datos. En cuentas infantiles se mantiene clasificación y segmentación permitida; nunca relajar restricciones para completar una cuota.

## 10. Situaciones de producción y respuesta prevista

| Situación | Riesgo | Solución y verificación |
| --- | --- | --- |
| Apagado de TV sin evento final. | Espectador fantasma. | Caducar presencia en 90 s; no acreditar reproducción futura por silencio. Probar cierre abrupto. |
| Pausa larga o video congelado con sesión viva. | Inflar audiencia/tiempo. | Estado + progreso monotónico acotado; registrar buffering aparte. No inferir reproducción de sesión abierta. |
| Petición/evento duplicado o fuera de orden. | Doble tiempo/impresión. | Secuencia por sesión e idempotencia durable por oportunidad; rechazar retrocesos sin revivir presencia. |
| Dos servidores procesan el último cupo. | Meta excedida. | Reserva y confirmación transaccionales, unicidad por oportunidad y pedido/perfil si es alcance. Prueba con alta concurrencia. |
| Mismo perfil ve dos contenidos en dos TV. | Doble audiencia o doble cupo. | Unión temporal y sesión principal para desglose exclusivo; una oportunidad por ciclo. |
| Reloj del aparato incorrecto o modificado. | Horarios y crédito falsos. | Servidor define franjas; monotónico y límites de delta; no aceptar fechas arbitrarias del TV. |
| Streaming a 2×, seek o reconexión. | Posición confundida con tiempo visto. | Medir duración real válida; nunca diferencia bruta de posición. |
| Red cae después de mostrar el anuncio. | Reutilizar cuota ya consumida. | Reserva incierta y conciliación; eventos locales durables; extras tardíos visibles y sin cobro. |
| Imagen falla o se abre un diálogo. | Cobrar anuncio no visto. | No confirmar antes del umbral visible; liberar/reconciliar cupo según haya iniciado. |
| Pedido alcanza meta en la primera tanda. | Seguir mostrándolo durante la hora. | Cierre atómico al alcanzar meta y exclusión inmediata de nuevas reservas; últimos cupos ya controlados. |
| Se venden cuatro participaciones y entra pedido de 400 vistas. | Doble venta de capacidad. | Ese pedido espera otras franjas o compra capacidad libre futura; nunca desplaza la exclusividad. |
| Audiencia restringida o muy baja. | Meta imposible. | Previsión y fecha límite; estado parcial y compensación pactada. No reducir mínimo de una hora. |
| Campaña pausada/cancelada con banners precargados. | Exposiciones posteriores. | Revalidar antes de presentar, autorización corta y reportar las ya iniciadas. |
| Edición de meta, banner o ventana durante entrega. | Reinicio de contadores o facturación confusa. | Versionar condiciones; nuevos pedidos para compras nuevas; mantener histórico de cada impresión. |
| Venta o presentación cruza medianoche. | Doble reserva o día equivocado. | Generar intervalos UTC disjuntos a partir de Lima; probar 23:00–01:00 y fin de mes. |
| Redis se reinicia. | Contadores comerciales perdidos. | PostgreSQL como autoridad de cuotas/eventos; presencia se reconstruye con nuevas señales y se marca calentamiento. |
| PostgreSQL o autorizador no disponible. | Exposiciones no registrables. | Omitir anuncios nuevos, conservar video y reintentar con límites; no autorizar con datos locales obsoletos. |
| Caída del procesador de estadísticas. | Dashboard muestra cero o pierde eventos. | Último valor con estado “desactualizado”; recuperar desde entradas durables/checkpoints; reconciliar agregados. |
| App antigua sin telemetría. | Subcontar audiencia y mostrar anuncio inmediato. | Mostrar cobertura por versión; bloquear entrega pagada nueva a versiones incompatibles y deshabilitar su ruta de anuncios de reproducción al migrar. |
| Usuario borra/recrea perfil o usa automatización. | Falsa audiencia nueva o fraude. | IDs inmutables, límites por cuenta y detección de actividad anómala; revisión sin borrar historial comercial. Medición de cliente tiene límites, no certifica presencia humana. |
| Exportaciones grandes o demasiados dashboards. | Sobrecargar base usada por video. | Rangos/paginación, caché compartida, agregados, exportación en segundo plano si excede el límite operativo. |
| Minuto/hora incompleto o evento tardío. | Comparación engañosa. | Etiquetar provisional, comparar igual tramo y recalcular la franja afectada con idempotencia. |
| Segmentos con pocos perfiles. | Exponer hábitos individuales. | Agregados, control de acceso y umbral mínimo propuesto de 10 perfiles para desglose exportable; registrar acceso. |

Esta matriz cubre riesgos identificados; no garantiza ausencia de incidentes. Los objetivos operativos se validan con pruebas de carga, concurrencia, reinicio y red antes de vender capacidad garantizada.

## 11. Diseño técnico propuesto, sin implementación

### 11.1 Responsabilidades

- **Playback/presencia:** verificar sesión/perfil, recibir estados, acreditar intervalos y actualizar presencia. No convertir publicidad en dependencia del arranque del video.
- **Audiencia:** deduplicar intervalos, atribuir secciones/contenidos y construir series, alcance y comparaciones.
- **Advertising:** política de frecuencia, inventario, pedidos, selección, reservas de cupo, autorizaciones y confirmaciones.
- **Admin:** mostrar definiciones, contratos, conflictos, datos y recomendaciones; el servidor aplica invariantes.
- Mantener módulos dentro del backend existente. No crear microservicios, Kafka ni dependencias de IA antes de medir necesidad.

### 11.2 Persistencia mínima

| Datos | Persistencia y autoridad |
| --- | --- |
| Presencia actual | Redis con TTL, solo datos recientes; una pérdida implica reconstrucción y calidad degradada temporal. |
| Estado de reproducción acreditado | Estado/checkpoints durables por perfil y sesión, con secuencias para deduplicar. La política de una hora no puede depender solo de memoria de app. |
| Navegación y consumo histórico | Tramos cerrados compactados y contribuciones por perfil/periodo durante retención; agregados por minuto/hora/día. |
| Política publicitaria | Versión, intervalo, gracia, vigencia y auditoría. |
| Inventario/reservas | Filas por franja y reservas con participaciones, contrato, estado y liberaciones; operación atómica en PostgreSQL. |
| Pedidos | Tipo de venta, unidad, meta, condiciones, ritmo, contadores confirmados/reservados e historial. |
| Oportunidades/autorizaciones | Perfil, ciclo, sesión, franja, campaña, vencimientos, versión y estado. |
| Impresiones | Evidencia mínima, oportunidad única, perfil seudónimo, instante observado/recibido, condición facturable y ajustes. |
| Alcance por pedido | Unicidad pedido/perfil, incluyendo reserva en curso y confirmación. |
| Agregados comerciales | Derivados de eventos durables; recomputables y conciliables contra el libro de impresiones. |

El alcance exacto para rangos arbitrarios requiere mantener pertenencia deduplicable por perfil/periodo; un contador diario no basta. Propuesta inicial de retención configurable: señales de diagnóstico 7 días, tramos/datos seudónimos consultables 90 días, agregados históricos 24 meses. Evidencia comercial y alcance exacto de pedidos se conservan durante toda su vigencia y el periodo de conciliación acordado; nunca purgar la deduplicación de una campaña aún activa. Más allá del rango exacto disponible, la UI limita esa métrica o muestra estimación explícita. No definir aquí plazos legales: validar la política de datos antes del lanzamiento.

El diagnóstico de 7 días se limita a errores y muestreo de señales; no significa almacenar cada heartbeat bruto. La ingestión debe acreditar/compactar de forma idempotente antes de confirmar recepción o usar un registro durable acotado para recuperación. Cualquier tramo perdido por caída se declara en cobertura; no se reconstruye inventando minutos vistos.

### 11.3 Contratos orientativos

- Presencia/navegación: evento autenticado de sección/estado y heartbeat; ampliar contrato existente cuando represente reproducción. IDs de sesión y secuencia obligatorios.
- Audiencia: consultas administrativas de `live`, `timeseries`, `sections`, `contents`, `insights` y exportación con rango/granularidad.
- Anuncios: administración de política, inventario, reservas y pedidos; oportunidad → autorización de presentación → confirmación idempotente.
- Respuesta del dashboard incluye `as_of`, zona, unidad, cobertura, estado provisional/cerrado y definición/versionado de métricas.
- Catálogo puede conservar `GET /v1/ads/active`; reproducción debe migrar a oportunidades autorizadas. Mantener API documentada y versiones de cliente compatibles.

### 11.4 Capacidad y observabilidad

Con 4 000 sesiones y heartbeat de 30 s, la base es aproximadamente **133 señales/s**, más cambios de estado. Si se guardara cada señal durante 24 h continuas serían **11,52 millones/día**; ese cálculo justifica compactar estado e intervalos. Diseñar prueba a 4 000 sesiones y ráfagas de reconexión de al menos 2×, verificando también más de una instancia de API.

Objetivos iniciales a validar: autorización p95 menor de 300 ms en carga nominal, errores internos menores de 0,1 %, estadísticas históricas con retraso habitual menor de 2 min y presencia con la frescura declarada. Una indisponibilidad comercial no debe producir fallos de reproducción. Añadir dispersión a heartbeats/reintentos para que 4 000 dispositivos no llamen al mismo segundo.

Medir latencia, duplicados descartados, retraso de datos, señales incompatibles, cupos inciertos, discrepancias de conciliación y pedidos en riesgo. Cachear agregados compartidos para que diez administradores no ejecuten diez consultas históricas costosas cada 10 s. Alarmas basadas en datos reales y explicadas en panel.

## 12. Plan de trabajo futuro y pruebas de aceptación

Implementar por entregables después de acordar esta especificación. Ninguna casilla implica trabajo de software realizado.

### A. Contrato de audiencia y telemetría

- [ ] Definir eventos, estados, fórmulas, privacidad/retención y compatibilidad en la documentación de API.
- [ ] Extender `backend/internal/playback/` y los DTO/repositorios de reproducción Android para progreso válido e idempotencia.
- [ ] Instrumentar navegación TV y estado de Media3 en `app/src/main/java/com/tecnocable/go/presentation/`, sin contar previews.
- [ ] Verificar pausa, seek, 2×, cierre abrupto, dos aparatos, cambio de sección y cruce horario con un conjunto de sesiones de resultado conocido.

### B. Sección Audiencia y consumo

- [ ] Añadir módulo de audiencia dentro del backend y consultas/agregados con estado de calidad.
- [ ] Incorporar sección de menú y resumen en `admin/src/main.tsx`; extraer la nueva funcionalidad a archivos propios.
- [ ] Construir en vivo, mapa de calor, secciones/contenidos, comparación y CSV.
- [ ] Conciliar resultados de la UI contra sesiones de prueba: un perfil duplicado cuenta uno global; tiempos por hora y categoría coinciden con sus reglas.
- [ ] Añadir recomendaciones descriptivas y pronóstico cuando haya histórico suficiente; verificar que con datos ausentes no invente conclusiones.

### C. Cadencia de publicidad

- [ ] Incorporar política versionada, contador durable, oportunidad pendiente y gracia de entrada.
- [ ] Cambiar `BottomBannerAd.kt`, integración de `PlayerScreen.kt` y repositorios de publicidad para presentación autorizada.
- [ ] Verificar 3599 s sin anuncio; 3600 s crea elegibilidad; cambio de contenido conserva tiempo y no muestra al entrar; retraso del anuncio no adelanta el siguiente ciclo.
- [ ] Deshabilitar la entrega antigua de reproducción durante la transición de versiones.

### D. Venta horaria y por cantidad

- [ ] Extender `backend/internal/advertising/` con inventario, pedidos, reservas de cuota y eventos; nuevas migraciones posteriores a las existentes.
- [ ] Añadir calendario y asistente con selección de unidad, meta, ritmo, ventanas y simulación de capacidad.
- [ ] Probar dos vendedores reservando el cuarto espacio a la vez: solo uno lo obtiene.
- [ ] Probar 100 clientes compitiendo por el cupo 400: confirmadas + retenidas jamás superan 400.
- [ ] Probar alcance único con mismo perfil/dos dispositivos, variantes del banner y varios días; debe contar una sola vez por pedido.
- [ ] Verificar exclusividad: cuatro partes vendidas bloquean pedidos de volumen ajenos aunque estos estén retrasados.
- [ ] Verificar que una meta cumplida en la primera tanda termina sin segunda pasada.

### E. Resultados y resiliencia

- [ ] Construir métricas por pedido/campaña y libro de confirmadas, inciertas y extras sin cobro.
- [ ] Probar red caída después de presentación, confirmación duplicada, evento tardío tras liberar cuota, Redis reiniciado y PostgreSQL inaccesible.
- [ ] Comprobar que nunca se factura por encima de la meta y que la sobreentrega tardía, si existe, queda visible.
- [ ] Ejecutar carga nominal y ráfagas, observar impacto sobre reproducción y validar objetivos de latencia/frescura.
- [ ] Verificar permisos, retención sin romper alcance de campañas activas y exportaciones consistentes.

### F. Despliegue futuro

- [ ] Recoger audiencia primero en observación, con versiones compatibles y cobertura visible.
- [ ] Activar anuncios internos marcados como prueba y excluidos de ventas; validar ciclo y conciliación.
- [ ] Habilitar publicidad vendida gradualmente cuando cuotas, reservas y métricas concilien.
- [ ] Migrar campañas anteriores a condición comercial explícita; no inventar reservas ni objetivos.
- [ ] Ante regresión, apagar nuevas autorizaciones y conservar eventos en curso; nunca restaurar el banner inmediato como mecanismo de reversión.

## 13. Decisiones propuestas para cerrar con gerencia

1. Nombre de sección: **Audiencia y consumo**; cifra principal en vivo por perfil, con cuentas y dispositivos aparte.
2. Vender tres productos explícitos: participación horaria, N impresiones o N perfiles únicos. Recomendar alcance único cuando el cliente diga “quiero llegar a 400 espectadores”.
3. Cadencia global por perfil, mínimo una hora real; campañas de cantidad respetan el mismo límite.
4. Cantidad se cierra en cuanto se confirma la meta, incluso en la primera tanda. Estado de confirmación visible mientras hay cupos pendientes.
5. Inventario horario vendido tiene precedencia contractual; pedidos por cantidad usan capacidad libre o capacidad que se les reserve expresamente.
6. Meta comercial y facturación tienen tope estricto; la incertidumbre por red se concilia y cualquier exceso tardío se informa sin cobro.
7. Configuraciones sugeridas de gracia, visibilidad, conciliación, retención y duración de banner quedan identificadas como propuestas; tarifas, compensaciones y promesas de plazo se acuerdan antes de vender.

La aprobación de este documento definirá el alcance de implementación; en esta revisión solo se entrega planificación y análisis.
