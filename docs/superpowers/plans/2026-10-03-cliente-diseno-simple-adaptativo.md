# Cliente Tecnocable GO: diseño simple y adaptable Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking. Aplicar cada tarea sobre los cambios existentes del proyecto y revisar su resultado antes de avanzar.

**Goal:** facilitar que el cliente encuentre contenido, comprenda qué va a reproducir y maneje su cuenta, con una interfaz sencilla, agradable y adaptable que conserve la identidad de Tecnocable.

**Architecture:** reutilizar las pantallas Compose, navegación y datos actuales; establecer reglas compartidas de color, tamaño, espaciado e interacción y aplicarlas pantalla por pantalla. Separar tamaño disponible de modo de entrada: una TV requiere foco y lectura a distancia; una pantalla táctil requiere controles y navegación accesibles con el dedo. La adaptación del diseño se implementa con las restricciones reales del contenedor.

**Tech Stack:** Kotlin, Jetpack Compose, Material para TV, Media3, navegación Compose existente, recursos Android y pruebas de interacción donde cambie el comportamiento.

## Alcance y límites

- El cliente analizado es la aplicación Android en `app/`. El panel comercial de administración pertenece a otro producto.
- La revisión realizada es del código y sus reglas de diseño. Los desbordamientos señalados son riesgos identificables; deben confirmarse mediante capturas y recorridos antes/después en dispositivos.
- `AndroidManifest.xml` exige `android.software.leanback`, utiliza `LEANBACK_LAUNCHER` y fija `landscape`. Por ello, adaptar tamaños no equivale a publicar automáticamente una app para teléfonos. La habilitación móvil se trata como una fase explícita.
- Conservar logo, azules, cian y fondos oscuros actuales; mantener funciones, perfiles, PIN, catálogo, subtítulos, anuncios y continuidad de reproducción.
- Dirección visual: sobria y cómoda para entretenimiento; composición ordenada, imágenes protagonistas, un acento para acciones y foco, movimiento discreto. Variación 3/10, movimiento 2/10 y densidad 4/10.
- Preservar modificaciones existentes. Evitar una migración de navegación o incorporación de APIs experimentales como requisito del rediseño.

## Hallazgos y cambios propuestos

| Evidencia actual | Acomodar | Motivo |
| --- | --- | --- |
| `Theme.kt` define una única tipografía TV de 18–52 sp. | Escalas distintas para TV y uso táctil; preservar el tamaño legible a distancia. | Reducir desproporción en ventanas pequeñas sin encoger la TV. |
| `TvTopNavigation.kt` mantiene cinco destinos, búsqueda y perfil en una fila; los tabs miden 40 dp y el perfil 32/36 dp. | Navegación según espacio y entrada; objetivos de interacción de al menos 48 dp. | Evitar saturación y facilitar foco o toque. |
| `HomeScreen.kt` usa márgenes de 32/48 dp según ancho global. | Márgenes derivados del contenedor y una única política compartida. | Alinear pantallas y aprovechar mejor ventanas pequeñas. |
| `HeroSection.kt` calcula 58 % de altura, con mínimo 220 dp, y admite sinopsis y dos acciones. | Presupuesto vertical según altura útil; texto corto; menos información en ventanas bajas. | Permitir ver el comienzo del catálogo sin que la cabecera monopolice la pantalla. |
| `SeriesScreen.kt` tiene cabecera, tráiler y temporadas fuera de la lista de episodios con `weight(1f)`. | Cabecera compacta o desplazable con episodios; garantizar área útil de lista. | Los episodios deben ser la acción fácil de encontrar. |
| `SearchScreen.kt` fija márgenes 48/24 dp, campo de 54 dp y tarjetas de 160×230 dp. | Resultados ajustados al ancho, campo con altura mínima y espacio para teclado. | Evitar recortes y aprovechar más pantallas. |
| `ProfilesScreen.kt`, `AccountScreen.kt` y `LoginScreen.kt` conservan márgenes exteriores de 64/48 dp en varias rutas. | Márgenes adaptativos, ancho máximo y distribución por tamaño. | Reducir espacio perdido y mantener formularios accesibles. |
| `ContentDetailScreen.kt` compone créditos en varios lugares, incluyendo reparto. | Una sección única de créditos; verificar y eliminar presentación duplicada. | Evitar información repetida y una ficha visualmente pesada. |
| La capa completa de carga del player fue corregida para los saltos. | Mantener esa distinción entre inicio, pausa y espera posterior. | El rediseño debe conservar la mejora de reproducción ya implementada. |

## Sistema visual propuesto

### Colores y uso

| Función | Color existente | Aplicación |
| --- | --- | --- |
| Fondo principal | `#03070F` | Base de catálogo y reproducción. |
| Superficie | `#0A1320` | Formularios, episodios, paneles y fondos de imagen ausente. |
| Superficie resaltada | `#10243B` | Selección, hover o foco con borde; evitar llenar toda la pantalla con ella. |
| Azul de marca | `#165390` | Avatar y acciones secundarias justificadas. |
| Acento principal | `#06B6D4` | Acción principal, progreso y señales breves. Texto sobre este fondo en `#03070F`. |
| Foco TV | `#67E8F9` | Contorno claramente visible, sin resplandor decorativo. |
| Texto principal | `#F8FAFC` | Títulos y contenido importante. |
| Texto secundario | `#CBD5E1` | Sinopsis, etiquetas y ayuda. |
| Texto discreto | `#94A3B8` | Metadatos de menor prioridad, sujeto al contraste de su fondo. |
| Éxito / advertencia / error | Colores semánticos existentes | Acompañados siempre de texto o icono; comprobar contraste antes de usarlos como texto. |

- [ ] Unificar colores duplicados mediante funciones semánticas del tema; mantener alias necesarios para no romper componentes existentes.
- [ ] Medir contraste de las combinaciones reales, incluyendo imágenes y transparencias. Objetivo del diseño: 4.5:1 para texto normal, 3:1 para texto grande y bordes informativos. No aprobar un botón solo porque usa colores de marca.
- [ ] Mantener degradados únicamente cuando permiten leer sobre fotografías. Superficies simples para formularios y cuenta; evitar brillos permanentes o fondos que compitan con las portadas.

### Tamaños, texto y espaciado

- Escala de separación: 4, 8, 12, 16, 24, 32 y 48 dp. Usar 64 dp solo cuando exista espacio suficiente y una función clara.
- Márgenes táctiles propuestos: 16 dp en compacto, 24 dp en mediano y 32 dp en amplio; TV: 32–48 dp según ventana, con revisión de área segura.
- Radios: 6 dp para campos/chips, 8–10 dp para tarjetas y paneles. Evitar formas distintas para componentes equivalentes.
- Tipografía TV: título principal 40–52 sp, sección 24–28 sp, cuerpo 18–20 sp, etiquetas 16–18 sp. Escala táctil propuesta: título 28–32 sp, sección 20–24 sp, cuerpo 16 sp y etiquetas 14–16 sp. Las alturas de texto deben crecer con la preferencia del usuario.
- Botones y campos: altura mínima 48 dp; TV normalmente 48–56 dp. No fijar una altura que corte texto a escala 1.3 o 1.5.
- Una acción principal por bloque. Etiquetas concretas: «Reproducir», «Continuar episodio», «Ver episodios», «Agregar a Mi lista», «Guardar cambios».
- Títulos de tarjeta hasta dos líneas cuando sea necesario. Sinopsis resumida en catálogo y completa mediante «Ver más» en la ficha.

## Adaptación por tamaño e interacción

Los rangos siguientes son propuestas iniciales en dp útiles del contenedor, sujetos a capturas y contenido real.

| Contexto | Navegación | Catálogo / ficha | Reglas importantes |
| --- | --- | --- | --- |
| Táctil compacto, ancho <600 dp | Barra inferior: Inicio, Buscar, Mi lista, Cuenta; películas, series y canales dentro de Inicio. | Una columna en ficha; rejilla de catálogo con ancho mínimo de tarjeta. | Teclado no tapa campo ni enviar; márgenes 16 dp; acciones alcanzables. |
| Táctil mediano, 600–839 dp | Rail lateral si deja ancho útil; alternativamente barra inferior. | Ficha con imagen y texto lado a lado solo si ambos caben. | Márgenes 24 dp; no reducir texto para forzar dos columnas. |
| Táctil amplio, ≥840 dp | Rail o barra superior estable. | Mayor número de columnas con ancho máximo de contenido. | Evitar estirar formularios o crear enormes espacios vacíos. |
| TV con mando, cualquier resolución | Mantener barra superior si cabe; menú lateral enfocable cuando no cabe. | Filas de catálogo y fichas legibles a distancia. | Foco independiente de selección; márgenes seguros; nunca usar barra móvil solo por ancho pequeño. |
| Ventana baja, altura útil <500 dp | Cabecera compacta. | Ficha desplazable; episodios y acciones visibles sin altura mínima excesiva. | Usar altura del contenedor, descontando navegación e insets. |

- [ ] Crear una política de layout compartida que reciba ancho/alto disponibles y modo de entrada; no distribuir comparaciones con `LocalConfiguration.screenWidthDp` por cada pantalla.
- [ ] Reservar un tamaño mínimo útil de tarjeta y calcular cuántas caben; el zoom de foco debe caber dentro del margen de la fila.
- [ ] Mantener posición y foco al volver de una ficha, al rotar o al redimensionar. No volver al principio del catálogo por una recomposición.
- [ ] Ajustar insets y teclado en layouts táctiles; player y tráiler conservan presentación de video en pantalla completa.

## Cambios por pantalla

### Inicio, películas, series y Mi lista

- [ ] Ordenar Inicio con cabecera destacada corta, «Continuar viendo» cuando exista progreso, selección de contenido y secciones disponibles. No mostrar filas vacías ni inventar recomendaciones.
- [ ] Alinear navegación, títulos de sección y tarjetas con el mismo margen. Mostrar parte de la tarjeta siguiente para comunicar desplazamiento horizontal en TV.
- [ ] En películas y series, usar filtros de género compactos con selección evidente y acción para volver a «Todos». Mantener el filtro al regresar desde una ficha.
- [ ] Diferenciar selección de pestaña (marca persistente) y foco del mando (contorno). El cliente debe identificar ambos sin depender únicamente del color.
- [ ] Simplificar tarjetas: imagen, título y, si aporta información, progreso o distintivo breve. Mantener detalles completos en ficha.
- [ ] Mantener previews sujetos a foco y permanencia; no iniciar varios videos ni audio al mover el mando. Probar regreso de la app y desplazamiento rápido.
- [ ] Mi lista vacía debe explicar «Agrega películas o series desde su ficha» y ofrecer ir al catálogo.

### Ficha de película y detalle de serie

- [ ] Mostrar título, clasificación, año/duración disponibles y sinopsis en orden claro. No dibujar puntos separadores cuando falta un dato.
- [ ] Principal: «Continuar» si hay progreso válido, «Reproducir» para película nueva, «Ver episodios» o continuar el episodio para series según estado real.
- [ ] Secundarias: Mi lista y tráiler si existe. Reparto y dirección se presentan una sola vez más abajo.
- [ ] En compacto, imagen arriba y texto debajo; en TV/amplio, texto legible sobre imagen protegida o en una columna lateral. Hacer desplazable el contenido largo.
- [ ] Series: mostrar temporada elegida, número/título del episodio, duración, sinopsis breve y progreso disponible. La primera pantalla debe permitir llegar a episodios con una acción clara.
- [ ] Reducir o desplazar la cabecera de Series en ventanas bajas; evitar que la lista reciba una altura residual insuficiente. Conservar temporada, posición y episodio al volver del player.

### Canales

- [ ] Unificar tamaño y fondo de logos; conservar proporción sin recortarlos. Mostrar nombre completo en detalle o foco.
- [ ] Marcar «En vivo» y categoría de forma consistente. La selección de canal debe ser clara antes de reproducir.
- [ ] Mostrar programa u horario únicamente si los datos existen; usar hora de Perú claramente indicada cuando se presenten horarios.
- [ ] Separar visualmente restricción por PIN de fallo de reproducción. La vista previa debe liberar sus recursos antes de abrir el player.

### Búsqueda

- [ ] Etiqueta visible «Buscar películas o series», campo editable, acción de borrar y filtros entendibles. Ajustar resultados al ancho disponible.
- [ ] Mostrar estado inicial con instrucción breve; carga discreta; sin resultados con consulta y sugerencia de modificarla; error con «Reintentar».
- [ ] Mantener resultados previos mientras llega una nueva consulta cuando sea coherente; no confundir error con ausencia de coincidencias.
- [ ] En móvil, teclado y resultados conviven sin tapar controles. En TV, foco inicial en campo y recorrido natural hacia filtros/resultados; volver restaura consulta y posición.

### Acceso, perfiles, cuenta y PIN

- [ ] TV: QR/código con instrucciones de tres pasos y acceso manual secundario. En compacto, un método principal visible y el alternativo mediante acción explícita.
- [ ] Formularios con etiquetas permanentes, ayuda breve, errores junto al campo y estado de envío sin cambiar bruscamente el tamaño del botón.
- [ ] Perfiles: avatar, nombre y señal de PIN en un bloque sencillo; tamaños adaptativos y nombres largos sin recorte innecesario. Gestión de perfiles separada de elegir perfil.
- [ ] Cuenta: identidad del perfil, datos disponibles, cambiar perfil, administrar y cerrar sesión en grupos claros. Acciones destructivas con explicación específica.
- [ ] PIN: nombre del perfil, motivo del bloqueo, teclado claro, borrar/entrar/cancelar. Conservar privacidad de los dígitos y área desplazable si la altura es baja.

### Reproductor y tráiler

- [ ] Mantener el video como protagonista; arriba título y volver, centro transporte cuando se solicita, abajo progreso y acciones esenciales. Opciones menos frecuentes dentro de un panel.
- [ ] Tiempo legible: posición/duración en VOD; señal de directo en canales. No ofrecer avance o progreso que la fuente no soporta.
- [ ] Conservar el arreglo de pausa/búsqueda: «Preparando reproducción» corresponde al inicio; esperas posteriores discretas y errores accionables.
- [ ] Evitar solapamiento de subtítulos, anuncios, vista previa de búsqueda, barra de progreso y tarjeta de siguiente episodio. Priorizar el video y la acción que el usuario está realizando.
- [ ] En ventanas pequeñas, mover controles secundarios al panel; no encoger todos los botones. Tráiler con volver, estado de carga y fallo comprensibles.

## Estados comunes y movimiento

- [ ] Definir aspecto de reposo, selección, foco, pulsación, deshabilitado, carga, error y éxito para botones, tarjetas y campos.
- [ ] Foco TV inmediato, contorno cian visible y escala pequeña que no recorte vecinos. Al cerrar un panel, devolver foco al control que lo abrió.
- [ ] Back cierra primero la capa activa, después vuelve a la pantalla anterior. Un panel visible bloquea interacción con elementos detrás.
- [ ] Transiciones breves de 120–200 ms para cambios de capa; respetar reducción de movimiento y evitar movimiento ornamental al navegar repetidamente.
- [ ] Imágenes ausentes con fondo de marca y título; no cajas rotas ni spinner eterno. Estados vacíos con explicación y una siguiente acción real.

## Orden de implementación y archivos

| Prioridad / tarea | Archivos principales | Entregable y aceptación |
| --- | --- | --- |
| P0: referencias visuales | Pantallas actuales, capturas de dispositivos y este documento. | Capturas de inicio, ficha, series, búsqueda, perfiles, acceso, cuenta y player; problemas reproducibles registrados. |
| P1: reglas compartidas | `presentation/theme/Color.kt`, `Theme.kt`, `Spacing.kt`, `Dimensions.kt`; nuevo `LayoutPolicy.kt` en theme si hace falta. | Paleta preservada, contraste medido, política de tamaños coherente y sin valores dispersos. |
| P1: navegación e Inicio | `screens/home/HomeScreen.kt`, `components/TvTopNavigation.kt`, `HeroSection.kt`, `ChannelRail.kt`, `ChannelPosterCard.kt`, `ContinueWatchingRail.kt`. | Navegación cabe, catálogo visible, foco consistente y estado restaurado. |
| P1: ficha y episodios | `screens/home/ContentDetailScreen.kt`, `screens/series/SeriesScreen.kt`. | Acción principal clara, créditos únicos y episodios utilizables en ventana baja. |
| P2: buscar y canales | `screens/search/SearchScreen.kt` y componentes de canales en home. | Resultados ajustados y estados diferenciados; navegación con mando sin saltos de foco. |
| P2: acceso y cuenta | `screens/login/LoginScreen.kt`, `screens/profiles/ProfilesScreen.kt`, `ProfileManagementScreen.kt`, `screens/account/AccountScreen.kt`, diálogos PIN. | Formularios cómodos, perfiles claros y acciones visibles con texto grande. |
| P2: video y paneles | `screens/player/PlayerScreen.kt`, `components/PlayerControlsOverlay.kt`, `PlayerOptionsSheet.kt`, `PlayerExitDetails.kt`, `screens/trailer/TrailerScreen.kt`. | Controles alcanzables sin tapar contenido y sin regresión del avance ya corregido. |
| P3: soporte táctil publicado | `AndroidManifest.xml`, navegación y selección de componentes de entrada. | Solo si se incluye soporte móvil: launcher, orientación, insets y teclado validados en dispositivos reales. |

Para cada tarea: capturar estado previo, modificar su grupo de componentes, revisar apariencia y recorrido, compilar, realizar comprobaciones de interacción pertinentes y registrar resultado antes de pasar a la siguiente. No mezclar el rediseño con cambios de contratos comerciales o de consumo.

## Matriz de verificación propuesta

- [ ] TV 720p, 1080p y 4K: registrar dimensiones reales en dp; resolución física no determina sola el layout.
- [ ] Ventanas de referencia: 360×800, 600×960, 840×900 y 960×540 dp; agregar una ventana baja. Los tamaños táctiles requieren la fase de soporte correspondiente.
- [ ] Texto a 1.0, 1.3 y 1.5: ninguna acción esencial queda recortada, nombres largos legibles, formularios desplazables.
- [ ] Mando: todas las direcciones, OK y Back, cambio rápido de filas, apertura/cierre de paneles y regreso desde reproducción. Foco visible y sin destinos escondidos.
- [ ] Táctil/teclado cuando se habiliten: objetivos de toque, Tab, teclado virtual, rotación/redimensionado y navegación sin hover.
- [ ] Casos reales: catálogo vacío, una sola fila, títulos largos, sinopsis extensa, temporadas numerosas, perfil con PIN, imagen ausente, fuente lenta, error y sesión vencida.
- [ ] Flujos completos: acceder → elegir perfil → buscar → abrir serie → elegir episodio → adelantar → volver a la misma temporada; película → Mi lista → continuar; canal → PIN → reproducción → regreso.
- [ ] Rendimiento: desplazamiento fluido en TV objetivo; sin nuevos reproductores simultáneos por previews, animaciones o cambio de foco.

## Criterio final de aceptación

El cliente identifica dónde está, qué puede hacer y qué contenido reproduce sin explicaciones técnicas. La marca sigue reconocible; navegación y texto caben en cada tamaño admitido, la selección y el foco son distinguibles, y las funciones actuales conservan su comportamiento. La entrega incluye comparación visual antes/después por pantalla y el registro de los flujos comprobados.

## Implementación del 4 de octubre de 2026

Aplicada a la aplicación Android TV actual, con layouts compactos comprobados mediante ventanas de prueba. La publicación de una versión para teléfonos/tablets sigue siendo la fase condicional P3; no se modificaron los requisitos de distribución del manifiesto.

| Antes | Implementado | Resultado buscado |
| --- | --- | --- |
| Márgenes y títulos definidos independientemente por pantalla. | `ClientLayout.kt` y propagación desde `TecnocableTheme` según restricciones de ventana; márgenes y títulos adaptados. | Consistencia y espacio útil en ventanas pequeñas. |
| Tabs, Buscar y Perfil compartían una fila susceptible de desbordamiento. | Destinos desplazables, Buscar/Perfil accesibles y objetivos mínimos de 48 dp; destino de foco hacia contenido explícito. | Navegación con mando predecible. |
| Cabecera de hasta 640 dp y botones siempre en fila. | Cabecera limitada, texto reducido según altura y botones que se acomodan en filas cuando falta ancho. | Acciones legibles y mayor espacio para catálogo. |
| Top 10 antecedía al contenido con progreso. | La fila Continuar viendo precede al Top 10 cuando existe; etiqueta de acción basada en progreso disponible. | Retomar contenido con mayor facilidad. |
| Fichas con acciones después del texto y sin desplazamiento general. | Acciones antes de la sinopsis, contenido desplazable, volver visible y botones con etiquetas claras. | Contenido largo sin ocultar acciones. |
| Cabecera y temporadas consumían una parte fija de Series. | Una lista desplazable con cabecera, temporadas y episodios; título de serie estable y filas de episodio de altura flexible. | Acceso al último episodio incluso con ventana baja. |
| Resultados de búsqueda en filas de tarjetas de tamaño fijo. | Rejilla adaptable, títulos de dos líneas, borrar búsqueda, volver y espacio para teclado. | Uso del ancho disponible y resultados alcanzables. |
| Cuenta y formularios con filas y campos rígidos. | Bloques y acciones que pasan a otra fila, datos con etiqueta encima y campos de ancho máximo. | Menos recortes y separación clara de información. |
| Perfil y QR conservaban el mismo tamaño en ventanas bajas. | Avatares/QR más compactos, selección desplazable y retorno explícito al QR desde acceso manual. | Acceso más cómodo en TV de poca altura útil. |
| Controles secundarios del player podían exceder el ancho. | Márgenes compartidos, acciones y pestañas desplazables, panel limitado por altura disponible y título de tráiler acotado. | Opciones alcanzables con el mando. |

Contraste medido en colores sólidos: texto principal/fondo 19.28:1; secundario/superficie 12.55:1; texto discreto/superficie resaltada 6.12:1; texto oscuro/acción cian 8.31:1; texto oscuro/fondo de error 5.36:1. Se mantiene la paleta de marca y se corrige el texto del botón con fondo de error.

Validación: compilación Staging Debug y una ronda de 53 pruebas instrumentadas sin fallos (Inicio, acceso, perfiles, gestión, búsqueda, controles/opciones del player y layouts con texto ampliado). Después de los últimos ajustes se repitieron las 5 comprobaciones de búsqueda y layouts compactos, también sin fallos, incluyendo restauración del episodio tras reconstruir la pantalla. Las nuevas comprobaciones usan ventanas de 360×440 y 600×400 dp con escala de texto 1.3 y selección mediante mando. Las capturas usan contenido de prueba para revisar composición, no datos de clientes. No se declara validación en TV física, 4K ni reproducción prolongada de fuentes reales.


Capturas del resultado con datos de prueba y texto ampliado: [Inicio compacto](client-layout-2026-10-04/home-compact.png), [ficha desplazada hasta las acciones](client-layout-2026-10-04/detail-compact.png), [búsqueda en ventana baja](client-layout-2026-10-04/search-short.png) y [episodio restaurado al final de la lista](client-layout-2026-10-04/series-short.png). Las portadas de estas capturas son los estados de imagen ausente del cliente.
