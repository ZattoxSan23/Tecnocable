# Banner de borde a borde y recorte previo en Anuncios Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** que el banner llene de extremo a extremo la franja inferior de 1/8 sin deformarse, y que el panel permita anticipar y ajustar exactamente el encuadre antes de subir o reemplazar la imagen.

**Architecture:** conservar React → `POST /admin/ad-assets` → API Go → MinIO/S3 → `GET /v1/ads/active` → Coil/Compose. Normalizar en el navegador un archivo elegido a una imagen opaca de 1920×135 mediante Canvas; la TV y el simulador deben usar la misma política de encuadre para campañas antiguas y nuevas. No tocar playback, selección de campañas, horarios, tablas ni contratos API.

**Tech Stack:** React/Vite/TypeScript, Canvas 2D del navegador, Vitest, Go, Kotlin/Compose TV y Coil.

## Global Constraints

- No deformar textos ni logos para hacerlos llegar a las esquinas. La política predeterminada es `cover`: llena todo el ancho y puede recortar arriba/abajo o los lados.
- La franja sigue midiendo como máximo 12,5 % del alto del reproductor; la imagen no debe redimensionar video, HLS, controles o heartbeat.
- Para 16:9, la proporción objetivo exacta es `(16/9) / (1/8) = 128:9`, es decir, 1920×135, 1280×90 o 3840×270. 1920×135 es el formato de exportación recomendado, no un tamaño fijo en TV.
- Un creativo arbitrario no puede estar simultáneamente **completo**, **sin deformar** y **sin márgenes**. El panel debe mostrar el área que se recortará; el operador la acepta o cambia el encuadre antes de subir.
- Preservar cambios actuales del árbol de trabajo. No reescribir `admin/main.tsx` completo ni añadir biblioteca de recorte mientras Canvas nativo cubra la interacción.

---

## Diagnóstico comprobado en el repositorio

| Antes | Después previsto | Por qué |
| --- | --- | --- |
| `BottomBannerAd.kt` usa `ContentScale.Fit` y un fondo oscuro semitransparente en el `AsyncImage`. | Contenedor de ancho completo y `ContentScale.Crop` como compatibilidad para assets existentes; los nuevos assets saldrán con proporción exacta. | `Fit` deja áreas del contenedor sin imagen cuando la proporción difiere. |
| `.ad-player-preview__banner img` usa `object-fit: contain` sobre una franja de altura `12.5%` y fondo oscuro. | Simulador con `object-fit: cover`, mismo posicionamiento que TV y guías de recorte visibles en la edición. | La vista previa hoy reproduce el mismo margen azul/oscuro. |
| La web y `Handler.Upload` aceptan proporciones de 10:1 a 16:1 y sugieren 1920×135. | El editor acepta una fuente razonable, la recorta/exporta a 1920×135 y solo entonces envía el archivo validable por el endpoint actual. | 10:1 y 16:1 no coinciden con 14,22:1; validar rango no garantiza borde a borde. |
| `Advertising.upload()` envía inmediatamente el original y `beginBannerReplacement()` borra el asset del borrador al seleccionar archivo. | Selección → recorte/previsualización → confirmación → subida → reemplazo del asset_id únicamente tras 201. | Cancelar o fallar no debe perder la imagen de una campaña editada. |
| `AdPlayerPreview` dice «aproximada» y no deja alternar encuadre/TV. | Vista del archivo final y simulación 16:9 de 720p, 1080p y 4K, más una advertencia de corte y zona segura. | El operador debe poder comparar exactamente lo que se publicará. |

**Causa raíz comprobada:** el escalado `Fit`/`contain` muestra todo el creativo dentro de una franja cuya relación de aspecto puede ser distinta a la del asset. El color que se ve en los huecos corresponde al fondo configurado detrás de la imagen. **No verificado:** si la campaña concreta del usuario también contiene esquinas transparentes o márgenes pintados dentro del PNG; no se inspeccionó ese archivo. `Crop` por sí solo no elimina píxeles transparentes ni márgenes dibujados dentro de la fuente.

**Flujo actual:** `admin/src/main.tsx` (`Advertising.upload`) valida tipo, 5 MB y 10:1–16:1 → `POST /admin/ad-assets` en `backend/internal/advertising/adapters/http/handler.go` comprueba PNG/JPEG y guarda los bytes sin procesarlos → campaña conserva `asset_id`/`asset_url` → `app/src/main/java/com/tecnocable/go/presentation/advertising/BottomBannerAd.kt` dibuja la imagen; `PlayerScreen.kt` y `HomeScreen.kt` comparten ese componente. `admin/src/components/AdPlayerPreview.tsx` reproduce la franja con CSS. No hace falta migración ni endpoint nuevo.

## Decisión de producto y UX

1. En el paso **Banner** se conserva nombre y texto alternativo. Al elegir archivo, aparece un editor de recorte dentro del formulario, no un modal de pantalla completa que tape el flujo.
2. La imagen ocupa un marco con relación 128:9. Arrastrar desplaza el encuadre y un control «Zoom» permite acercar; también hay controles numéricos o teclas para mover X/Y sin ratón. «Restablecer» vuelve a centrado. Se muestra una guía de **zona segura central** para que texto/logos importantes no queden demasiado cerca de los lados que pueden recortarse en un TV 4:3 o con overscan.
3. Dos vistas enlazadas: «Fuente y recorte» muestra qué se perderá; «Así se verá en TV» muestra el archivo resultante dentro de un reproductor 16:9. Botones para 720p, 1080p y 4K cambian el tamaño de simulación y los rótulos, no generan tres archivos distintos. Una vista 4:3 opcional muestra el recorte adicional lateral de TVs no 16:9.
4. La web indica dimensiones de origen, proporción, factor de ampliación y si habrá pérdida de calidad. El botón dice «Aplicar recorte y subir banner». Hasta pulsarlo, no se reemplaza el asset de la campaña.
5. Se exporta 1920×135, siempre opaco. PNG con transparencia: detectar el borde visible, ofrecer «Ajustar al contenido visible» y mostrar advertencia; componer el resultado sobre un fondo elegible si aún hay transparencias internas. No prometer que el color de fondo sea parte de la imagen original. Si el archivo ya incluye franjas pintadas, el usuario las recorta manualmente.
6. Fuente pequeña: permitir ampliación con aviso claro de pixelación; exigir confirmación si la escala efectiva supera 2×. No bajar la validación del backend, porque el archivo exportado sí cumplirá 1920×135. Fuente corrupta, Canvas sin memoria o exportación >5 MB: error específico y campaña anterior intacta.
7. La vista del paso **Revisar** usa el asset final que se subirá o se subió. Si se edita una campaña antigua, se ve su preview; para reencuadrarla se selecciona un archivo fuente de nuevo. No leer un asset remoto en Canvas sin verificar CORS, para evitar canvas contaminado.

## Plan por tareas, con pruebas primero

### Tarea 0: reproducir el fallo y fijar contrato visual

**Archivos:** solo lectura de `admin/src/styles.css:1182`, `admin/src/components/AdPlayerPreview.tsx`, `app/src/main/java/com/tecnocable/go/presentation/advertising/BottomBannerAd.kt`, `admin/src/main.tsx:4291`, `backend/internal/advertising/adapters/http/handler.go:249`.

- [ ] Revisar `git status --short` y conservar el trabajo previo.
- [ ] Guardar una captura de una campaña con proporción 10:1 y otra con 16:1 en la vista previa, sin publicar ni modificar producción. Medir que aparecen huecos arriba/abajo o a los lados según el caso.
- [ ] Si se dispone del PNG problemático, inspeccionar dimensiones, canal alfa y posibles márgenes internos. Separar en el informe «hueco por Fit» de «transparencia en el propio archivo».
- [ ] Fijar con producto la prioridad ya expresada por el usuario: borde a borde, sin deformación, aceptando recorte explícito. No cambiar la animación de entrada ni la altura 1/8.

### Tarea 1: geometría de recorte y exportación de navegador

**Crear:** `admin/src/bannerCrop.ts`, `admin/src/bannerCrop.test.ts`.

**Interfaz propuesta:** `computeCrop(sourceWidth, sourceHeight, focalX, focalY, zoom): { sx, sy, sw, sh }`, con focal X/Y en `[0,1]` y zoom `>=1`; `exportBanner(source: HTMLImageElement, crop, format): Promise<Blob>` produce exactamente 1920×135. Para 16:9 el área destino es 128:9.

- [ ] Escribir primero tests de geometría: 1920×135 queda intacta; 1600×160 (10:1) corta altura; 1600×100 (16:1) corta lados; focal 0/1 no sale del bitmap; zoom aumenta recorte sin dimensiones negativas.
- [ ] Ejecutar `cd admin && npm test -- src/bannerCrop.test.ts`; esperar fallos de las funciones aún no implementadas.
- [ ] Implementar en Canvas nativo: para `sourceRatio > 128/9`, `sw = sourceHeight * 128/9`; de lo contrario, `sh = sourceWidth / (128/9)`; aplicar zoom dividiendo `sw/sh`, desplazar con focal X/Y y acotar `sx/sy`. Exportar con `canvas.toBlob`, comprobar dimensiones, MIME y tamaño final <=5 MB. Revocar URLs temporales al confirmar, cancelar y desmontar.
- [ ] Testear fondo opaco y detección de alfa sin recortar contenido útil; un PNG transparente que no se pueda llenar solo con recorte debe generar aviso y usar el color/fondo aprobado en la vista previa, no dejar el color azul implícito de TV.
- [ ] Repetir Vitest; esperado: geometría y exportación pasan, incluso el caso 10:1, 16:1 y fuente pequeña. Para `toBlob`, probar en navegador real además del test de lógica pura, ya que Vitest actual no trae jsdom/canvas.

### Tarea 2: editor integrado y reemplazo seguro

**Crear:** `admin/src/components/AdBannerCropEditor.tsx`, `admin/src/components/AdBannerCropEditor.css` solo si las reglas no caben limpiamente junto a anuncios en `styles.css`.
**Modificar:** `admin/src/main.tsx` (`Advertising.upload`, paso 1, paso 5), `admin/src/advertising.ts` solo si se actualiza la función `beginBannerReplacement`.
**Pruebas:** `admin/src/bannerCrop.test.ts`, `admin/src/advertising.test.ts`, `admin/src/main.test.tsx`.

- [ ] Escribir tests de estado/transición: seleccionar archivo no borra `asset_id` actual; cancelar conserva imagen/asset; confirmar exporta y sube **el Blob transformado** bajo campo `banner`; solo el 201 cambia `draft.asset_id` y `draft.asset_url`; error de upload deja visible el asset anterior.
- [ ] Ejecutar `cd admin && npm test -- src/bannerCrop.test.ts src/advertising.test.ts src/main.test.tsx`; esperar fallos del nuevo flujo.
- [ ] Sustituir la validación anticipada 10:1–16:1 del **origen** por validación del archivo procesado. Para origen, comprobar tipo PNG/JPEG, decode y resolución mínima razonable; indicar si se ampliará más de 2×. El backend conserva el filtro actual.
- [ ] Montar el editor con arrastre, zoom y focal X/Y editables por teclado; foco visible, rótulos legibles, botones «Restablecer», «Cancelar recorte» y «Aplicar recorte y subir». Mostrar mensajes junto al editor y `aria-live` para errores/éxito. No reiniciar otros campos del borrador al elegir una nueva imagen.
- [ ] Al editar, no cambiar `editing` ni `draft.asset_id` hasta upload exitoso. Si la red falla, conservar asset previo y permitir reintentar con la misma selección sin tener que cargarla de nuevo.
- [ ] Repetir pruebas; esperado: ningún test del flujo de campañas existente falla. Revisar manualmente en navegador desktop angosto que el editor no tape «Destino», «Horario» ni acciones inferiores.

### Tarea 3: vista previa fiel y render TV compatible

**Modificar:** `admin/src/components/AdPlayerPreview.tsx`, `admin/src/styles.css:1180-1201`, `app/src/main/java/com/tecnocable/go/presentation/advertising/BottomBannerAd.kt`.
**Pruebas:** `admin/src/advertising.test.ts`, `app/src/androidTest/java/com/tecnocable/go/BottomBannerAdTest.kt`.

- [ ] Test web primero: el marco sigue siendo 16:9, la franja es 12,5 %, el `img` usa `object-fit: cover` y `object-position` coincide con el encuadre editado; el paso Revisar muestra el blob/export final, no el original. Reemplazar el test existente que exige `contain` por esta nueva política de producto.
- [ ] Test Compose primero: a 800×450 el banner mantiene alto 56,25 dp y ancho 800 dp; con imagen 10:1 o 16:1 se dibuja sin espacio vacío ni deformación. Mantener la prueba de límites y sumar una comprobación visual/screenshot, porque los bounds del contenedor no prueban los píxeles de las esquinas.
- [ ] Cambiar web a `object-fit: cover`; mantener el `background` únicamente para error/carga y verificar que no sea visible en los extremos cuando la imagen cargó. Mantener animación y `prefers-reduced-motion`. Cambiar TV a `ContentScale.Crop` con `AsyncImage` de tamaño completo; no modificar `fillMaxHeight(.125f)`, `graphicsLayer`, temporizador, foco ni `PlayerScreen`.
- [ ] Probar campañas antiguas 10:1/16:1: se mostrarán de borde a borde pero pueden recortar parte del arte. Mostrar en web «Reencuadrar/reemplazar» para las campañas con proporción antigua; **no** alterar automáticamente assets en MinIO ni reescribir campañas publicadas.
- [ ] Si el asset antiguo tiene transparencia, documentar que el renderer `cover` no la elimina. Solo el reencuadre/export opaco de Tarea 1 garantiza esquinas sin fondo. No declarar corregida esa variante sin un test de píxeles.

### Tarea 4: contrato Go, regresión y aceptación en TV

**Modificar solo si la prueba lo exige:** `backend/internal/advertising/adapters/http/handler_test.go`, `backend/internal/advertising/adapters/http/handler.go`. **Sin migración prevista.**

- [ ] Añadir prueba Go que suba el archivo exportado 1920×135 como `banner`, confirme `201`, MIME correcto y bytes recuperables. Probar rechazo de archivo falso o >5 MB. No cambiar `Handler.Upload` si pasa.
- [ ] Ejecutar `cd backend && go test ./internal/advertising/...`; esperado: PASS. Ejecutar `cd admin && npm test -- src/bannerCrop.test.ts src/advertising.test.ts src/main.test.tsx` y `npm run build`; esperado: PASS. Antes del build revisar `admin/dist`, porque ya tiene cambios ajenos y el build puede regenerarlo.
- [ ] Ejecutar prueba instrumentada `./gradlew :app:connectedStagingDebugAndroidTest -Pandroid.testInstrumentationRunnerArguments.class=com.tecnocable.go.BottomBannerAdTest --quiet`. Probar visualmente 1280×720 y 1920×1080, plus 4K si hay dispositivo: banner toca izquierda, derecha y borde inferior; ocupa 1/8; controles D-pad, reproducción, sonido y HLS no cambian.
- [ ] E2E con borrador y campaña de prueba publicada: seleccionar PNG corto y PNG ancho, recortar en web, comparar preview/TV, editar y reemplazar, cancelar recorte, simular error de red. Verificar que la campaña vieja continúa hasta guardar y publicar la nueva.
- [ ] Cerrar con `git diff --check`, lista exacta de archivos y evidencia de capturas antes/después. No publicar una campaña real ni modificar producción solo para probar.

## Criterios de aceptación

- El creativo publicado llega a los cuatro extremos de la franja inferior sin barras azules/oscuras causadas por escalado; no se estira.
- El administrador ve de forma explícita qué se recorta y cómo se verá antes de subir, guardar o publicar. El paso Revisar usa el resultado final.
- Imágenes de proporciones distintas se ajustan mediante recorte con zoom/posición; una fuente pequeña muestra aviso de calidad y una fuente transparente avisa/requiere exportación opaca.
- Reemplazar una imagen no pierde la anterior si el recorte se cancela o falla el upload.
- Campañas antiguas siguen funcionando con `cover`; si contienen alfa o márgenes incorporados, requieren reencuadre y el panel lo comunica.
- Se mantiene la altura máxima 12,5 %, la animación actual, las reglas de elegibilidad, catálogo/reproductor, D-pad, Media3 y el resto del flujo de campañas.
- No hay endpoint, tabla, proveedor ni dependencia nuevos para resolver un problema de composición y preparación de imagen.

**Punto de parada:** este documento es únicamente un plan. No modifica la web, TV, API, campañas ni assets existentes. Esperar aprobación antes de codificar.
