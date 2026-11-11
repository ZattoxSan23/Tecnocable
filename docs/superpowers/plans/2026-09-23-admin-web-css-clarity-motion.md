# Panel administrativo: claridad visual y movimiento discreto

> **Para implementación posterior:** ejecutar por tareas pequeñas y validar cada una antes de continuar. Este documento es solo un plan; no autoriza cambios de lógica.

**Objetivo:** hacer que el panel de Tecnocable GO sea más fácil de recorrer y entender, con una apariencia profesional y coherente, modificando únicamente CSS y animaciones.

**Arquitectura:** conservar el React/Vite y el marcado actuales. Reutilizar las clases y variables de `admin/src/styles.css`; mantener `admin/src/logo.css` para sus reglas existentes. No agregar paquetes, componentes, iconos, rutas ni comportamiento de formularios.

**Tecnología:** CSS nativo; estados HTML existentes (`:focus-visible`, `:hover`, `:disabled`, clases `active`/`selected` y `aria-pressed`).

## Restricciones y línea base

- Árbol de trabajo ya modificado: preservar todos los cambios previos. No editar `main.tsx`, tests, `dist`, backend, app TV ni configuración durante esta implementación.
- Sin emojis nuevos, ilustraciones decorativas, gradientes brillantes, glassmorphism, animación continua ni librerías de movimiento.
- Mantener el azul cyan y la base azul-negro actuales, el logo, el contraste de estados y los controles nativos.
- Priorizar legibilidad y jerarquía en un panel operativo: variación visual 3/10, movimiento 2/10, densidad 6/10.
- Preservar el contrato visual de `AdPlayerPreview`: marco 16:9, banner del 12,5 % inferior, imagen `object-fit: contain` y entrada lenta de 800 ms. No aplicar reglas globales que alteren esa simulación.
- Todo movimiento nuevo debe respetar `prefers-reduced-motion: reduce`. No animar apertura de formularios, escritura, navegación por teclado ni cambios frecuentes de estado.

## Lectura del diseño actual, comprobada en código

El panel tiene un shell con sidebar, cabecera y secciones en `admin/src/main.tsx:83-138`. `admin/src/styles.css:1-245` ya define paleta, tipografía, botones y foco visible. Las listas de contenido, formularios, diálogos y responsive están en `styles.css:247-910`; flujos guiados y publicidad en `styles.css:1034-1194`; editor de marcadores y estados de preparación en `styles.css:1198-1540`. `admin/src/logo.css` agrega solo reglas de marca, prioridad, fila compacta y texto para lectores de pantalla.

| Antes, evidencia | Después propuesto | Por qué |
| --- | --- | --- |
| `.guided-steps small` usa 10 px (`styles.css:1073`); varios metadatos y estados usan 11 px. | Ayuda y metadatos secundarios de 12–13 px; texto operativo de 14 px o más. | Reduce esfuerzo de lectura sin agrandar todo el panel. |
| Campañas renderiza `.table-list` y `.list-row` (`main.tsx:4367`), pero no hay reglas para esas clases en los CSS cargados. | Reglas de lista y fila propias, con columnas, separadores, jerarquía de título/estado y acciones. | Las campañas quedan escaneables como el resto del catálogo. |
| Cinco pasos de anuncios comparten `.ad-steps` y `.ad-step` (`styles.css:1140-1141`); a menos de 840 px los pasos pasan a una sola columna. | Pasos compactos en desktop; dos columnas o scroll horizontal legible en anchos medios; una columna solo en móvil estrecho. | Se entiende el progreso sin una columna vertical excesiva. |
| Estados de preparación usan `var(--sky-400)` (`styles.css:1238,1261,1271,1278`), pero esa variable no está definida en `:root`. | Sustituir por `var(--accent)` o declarar un alias único justificado. | Evita propiedades de color ignoradas por el navegador. |
| `.ad-player-preview__banner` ya tiene transición de 800 ms, y las pruebas la fijan (`advertising.test.ts:127-134`). | Conservarla; las demás transiciones nuevas serán cortas, de 120–220 ms. | La vista previa representa el movimiento real del anuncio; el resto del admin debe sentirse ágil. |
| El sidebar y varios controles comparten hover y activo, pero acciones de fila, chips y elección de anuncios tienen tratamientos distintos. | Sistema de estados consistente: reposo, hover, foco visible, seleccionado, deshabilitado y error. | Menos ambigüedad entre “seleccionado” y “solo bajo el puntero”. |

### Límite explícito del alcance “solo CSS”

`admin/src/main.tsx:770` contiene un emoji de confirmación dentro del texto del estado "Listo". CSS no puede reemplazar únicamente ese carácter de un nodo de texto de manera fiable y accesible. Este plan no tocará TSX ni ocultará el estado. Para eliminar **todos** los emojis del panel se necesitaría una autorización separada para un cambio de texto puntual en `main.tsx`; hasta entonces, no añadir más emojis ni declarar el criterio totalmente cumplido. Los signos de verificación tipográficos de otros estados no son emojis y pueden conservarse si resultan claros.

## Dirección visual concreta

- Base: conservar `--bg`, `--surface`, `--surface-2`, `--line`, `--accent`; reducir hexadecimales repetidos solo cuando corresponda a esas variables. No introducir otra paleta.
- Jerarquía: título de página claramente dominante; subtítulo descriptivo; cabeceras de sección y nombres de elementos; metadatos por debajo. Evitar mayúsculas diminutas como único indicador.
- Ritmo: escala de espacios 4/8 px, con separación clara entre encabezado, acción primaria, formulario y listado. No meter tarjetas dentro de tarjetas si una línea divisoria basta.
- Controles: primario cyan solo para la acción principal del contexto; secundario con borde sobrio; destructivo rojo. Los estados `selected` y `active` deben seguir viéndose sin hover.
- Tipografía: familia del sistema existente; números de métricas tabulares si comparten fila; ayudas y resultados no menores de 12 px; textos largos con interlineado cercano a 1,5.
- Anuncios: vista previa 16:9 visible pero no dominante; pasos y formulario a la izquierda del flujo visual, resumen/estado de publicación fáciles de reconocer; campaña guardada con nombre, estado, destino y acciones separables.
- Sin nuevos iconos ni emojis. CSS solo puede mejorar información que ya existe en el DOM; no debe simular etiquetas, errores ni datos mediante `::before`/`::after`.

## Tareas de implementación posterior

### Tarea 1. Tokens, tipografía y estados compartidos

**Archivo a modificar:** `admin/src/styles.css`, zonas `:root`, tipografía, `.field`, `.form-help`, `.guided-steps`, `.metadata-summary`, `.processing-status`, `.marker-audit` y controles compartidos. **Dependencias:** ninguna. **Archivos que no cambian:** `main.tsx`, `logo.css` y tests.

- [ ] Revisar la cascada actual y definir una escala mínima de texto mediante los selectores existentes. No modificar el tamaño del texto dentro de la simulación TV, porque su escala corresponde a esa vista previa.
- [ ] Resolver las referencias a `--sky-400` sin introducir un segundo acento visual; verificar en estilos calculados que ningún color quede inválido.
- [ ] Unificar borde, fondo y foco de botones, inputs, checks, enlaces y filas seleccionables. Conservar `*:focus-visible` y comprobar que el foco no se basa solo en color.
- [ ] Validar con zoom de navegador al 200 %, teclado Tab/Shift+Tab y contraste: texto normal ≥4,5:1; texto grande/controles ≥3:1.

**Gate:** login, dashboard, canal y anuncios legibles sin alterar tamaño/orden funcional de campos.

### Tarea 2. Shell, listados y formularios

**Archivo a modificar:** `admin/src/styles.css`, selectores `.shell`, `aside`, `nav`, `main`, `header`, `.page-intro`, `.content-row`, `.row-actions`, `.form-panel`, `.form-grid`, `.modal`, `.modal-actions` y media queries existentes. **Dependencia:** Tarea 1.

- [ ] Mantener sidebar fijo en desktop, con activo claro y foco visible; a 760 px o menos, conservar navegación accesible sin cortes de etiquetas ni scroll horizontal del documento.
- [ ] Clarificar el orden visual título → explicación → acción principal → formulario o listado. Ajustar anchuras y espaciado sin mover nodos del DOM.
- [ ] Resolver filas de catálogo densas: miniatura alineada, título legible, estado cerca del título y acciones con separación suficiente. Al colapsar, acciones debajo de la información, nunca superpuestas.
- [ ] Mantener diálogos con alto máximo en `dvh` y scroll interno; probar el caso “Editar campaña → Destino → Horario” para evitar bloqueos visuales o que un overlay cubra el formulario.

**Gate:** 1440, 1024, 768 y 390 px sin contenido cortado, doble scrollbar inesperado ni controles ocultos.

### Tarea 3. Anuncios y flujos guiados

**Archivo a modificar:** `admin/src/styles.css`, selectores `.guided-*`, `.ad-*`, y nuevas reglas **solo CSS** para las clases ya presentes `.table-list` y `.list-row`. **Dependencia:** Tarea 2. **No modificar:** `admin/src/components/AdPlayerPreview.tsx` ni la transición existente del banner.

- [ ] Dar a `.table-list` y `.list-row` un layout responsive real: miniatura, texto principal, estado y acciones; separar campañas con línea o espacio, no con tarjetas anidadas.
- [ ] Destacar el paso activo y el completado mediante borde/fondo/texto ya existentes, sin usar color como única señal. Optimizar cinco pasos para desktop y móvil.
- [ ] Hacer visualmente inequívocos los bloques Banner, Ubicación, Destino, Horario y Revisar: alineación de campos, ayudas cercanas, resumen de destino, selección de días y botones de publicación.
- [ ] Mantener `.ad-player-preview__screen` 16:9, `.ad-player-preview__banner` a 12,5 %, `object-fit: contain`, entrada de 800 ms y fallback de movimiento reducido. No aplicar `overflow: hidden` en contenedores que corten los pasos o el calendario.
- [ ] Comprobar guardado, edición, duplicación, archivado y eliminación visualmente sin tocar sus handlers.

**Gate:** una persona puede encontrar estado, destino, frecuencia y acción principal de cada campaña de un vistazo; la vista previa conserva sus contratos probados.

### Tarea 4. Movimiento sobrio y revisión final

**Archivo a modificar:** `admin/src/styles.css`, transiciones y `@media (prefers-reduced-motion: reduce)` ya existentes. **Dependencias:** Tareas 1–3.

- [ ] Añadir solo feedback útil: hover de botón/fila ≤160 ms; press ≤120 ms; entrada o salida ocasional de aviso/diálogo ≤220 ms si el CSS actual permite animarlo sin bloquear interacción.
- [ ] Animar preferentemente `transform` y `opacity`; usar cambios de color o borde discretos cuando el estado deba ser inmediato. No usar `transition: all`, parallax, loops ni animación para navegación por teclado.
- [ ] Mantener sin cambios la entrada lenta del banner de la vista previa; no convertirla en una regla global.
- [ ] Verificar reducción de movimiento, zoom 200 %, contraste, teclado, estados de error/éxito/loading/deshabilitado y ausencia de CLS perceptible.
- [ ] Ejecutar `npm test` desde `admin` **solo durante la implementación**, después de las comprobaciones visuales; confirmar que los tests existentes de CSS, especialmente `advertising.test.ts`, siguen pasando. No editar tests si el objetivo continúa limitado a CSS. No ejecutar `npm run build` en este árbol sucio: reescribiría `admin/dist` y `admin/tsconfig.tsbuildinfo`, que ya tienen cambios ajenos.
- [ ] Revisar `git diff --check` y `git diff -- admin/src/styles.css`; asegurar que no aparezcan cambios en TSX, dist, backend o TV.

**Gate:** interfaz estable, sin regresión en la vista previa, legible con teclado y móvil, y movimiento reducido correcto.

## Riesgos y decisiones pendientes

1. **Alcance:** CSS no puede corregir texto confuso, reordenar pasos semánticamente ni quitar el emoji existente del texto de estado. Eso queda explícitamente fuera de esta entrega CSS-only.
2. **Cascada:** `styles.css` tiene reglas base y anexos al final; editar el selector original o consolidar reglas relacionadas, sin sumar una capa final de overrides difíciles de seguir.
3. **Pruebas acopladas:** `advertising.test.ts` inspecciona selectores y valores CSS concretos. Preservar los cuatro contratos de la vista previa antes de cualquier limpieza estilística.
4. **Responsive real:** el CSS actual baja los cinco pasos a una columna bajo 840 px; la solución debe probarse visualmente en 768 px para no cambiar un apilamiento legible por uno comprimido.
5. **Rendimiento:** sombras y transiciones nuevas deben ser discretas; evitar filtros animados, blur y cambios de layout que aumenten repintado.

## Criterios de aceptación

- Jerarquía consistente en login, dashboard, películas, series, canales, categorías, perfiles predefinidos y anuncios.
- Campañas guardadas con filas realmente estilizadas y estados reconocibles.
- Pasos de anuncios, formulario y horario completamente visibles en escritorio, tablet y móvil.
- Ningún texto de ayuda operativo a 10 px; contraste y foco visibles.
- Sin nuevas dependencias, emojis, cambios de lógica o alteración de la vista previa TV.
- `prefers-reduced-motion` elimina el movimiento no esencial.
- Tests existentes pasan y `git diff --check` está limpio; el build se verifica solo con salida aislada o en un árbol limpio.
- El emoji existente de `main.tsx:770` queda documentado como excepción que requiere autorización fuera del alcance CSS.

**Orden recomendado:** tokens y legibilidad → shell y formularios → anuncios y campañas → movimiento y regresión. Detenerse tras cada gate para revisar antes de la siguiente tarea.
