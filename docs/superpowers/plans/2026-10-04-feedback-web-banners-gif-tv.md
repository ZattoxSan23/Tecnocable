# Respuestas visibles en la web y banners GIF en TV — Plan de implementación

> **Para la implementación:** ejecutar cada tarea en orden, revisar el resultado visible y marcar sus casillas. La web, la API y la TV deben quedar compatibles antes de habilitar GIF en producción.

**Objetivo:** que cada acción de la administración web indique claramente qué ocurrió y que los banners puedan ser estáticos o GIF animados, con una presentación atractiva y comprensible en la TV.

**Arquitectura:** un componente compartido de avisos para acciones de la web, acompañado de mensajes junto al control que originó el cambio. Los GIF se suben como archivo original validado; el recortador Canvas sigue dedicado a PNG/JPEG para evitar que convierta la animación en JPEG. La API conserva el tipo MIME real y Coil reproduce el GIF en catálogo y reproducción. La entrada visual del banner se implementa una sola vez o con parámetros compartidos por las dos superficies de Android, y se replica en la vista previa web.

**Tecnologías:** React/TypeScript/Vite, Go, MinIO/S3, Kotlin/Compose para TV, Coil 3.5.0.

## Hallazgos actuales

- La web muestra mensajes con `setMessage` en varias páginas, pero su posición y estilo cambian; algunos quedan fuera de la vista tras guardar o cambiar de sección. Hay confirmaciones con `window.confirm` y resultados de procesos largos sin un patrón único.
- `admin/src/main.tsx` acepta solo `image/png,image/jpeg` en la carga del banner. `admin/src/bannerCrop.ts` y `AdBannerCropEditor.tsx` exportan JPEG; introducir allí un GIF lo dejaría estático.
- `backend/internal/advertising/adapters/http/handler.go` admite solo PNG/JPEG y limita el multipart a 5 MB. El almacén sirve el `Content-Type` guardado, por lo que `image/gif` puede llegar al cliente sin cambiar la URL pública.
- `BottomBannerAd.kt` y `AuthorizedPlaybackAd.kt` usan `AsyncImage`; la app tiene `coil-compose` y `coil-network-okhttp`, pero no `coil-gif`. La entrada actual desplaza el banner desde abajo durante 800 ms.
- La vista previa de `AdPlayerPreview.tsx` ya simula entrada y controles, pero debe representar el nuevo movimiento, el tiempo real y el GIF tal como aparecerán en la TV.

## Reglas de producto y aceptación

1. Al pulsar una acción, indicar **en curso**, luego **éxito**, **advertencia** o **error**, con objeto y resultado concretos: «Banner “Promo” guardado como borrador» o «No se guardó; el banner anterior sigue activo». Nunca mostrar «Guardado» antes de recibir confirmación del servidor.
2. Las acciones que cambian de vista muestran la nueva vista y un título/estado visible. Los filtros muestran el conteo actualizado. No generar avisos por cada tecla escrita ni duplicar un aviso con otro modal.
3. Los errores de campo se presentan junto al campo, enlazados con `aria-describedby`; los errores de operación permanecen visibles hasta corregirlos o descartarlos. Los avisos usan `role="status"` para progreso/éxito y `role="alert"` para error, sin desplazar el foco al éxito.
4. PNG/JPEG mantienen el editor de recorte. GIF conserva todos sus fotogramas, se muestra animado en vista previa y TV, y tiene un flujo de carga directa: máximo 5 MB, 1280–1920 px de ancho, franja entre 8 % y 25 % de pantalla, 60 fotogramas, 10 segundos y 96 MiB estimados de píxeles decodificados. Al editar un GIF, ofrecer reemplazarlo, no un botón «Recortar» que destruya la animación.
5. El GIF y la entrada visual no deben tapar controles o información crítica, emitir sonido, parpadear, alterar el horario contratado ni producir confirmaciones de entrega antes de mostrarse realmente. Si la imagen no carga, se informa y no se contabiliza como visible.
6. La app conserva el comportamiento de PNG/JPEG y campañas ya guardadas. El GIF se habilita solo cuando API y cliente TV compatibles estén desplegados.

## Tarea 1. Contrato de respuestas para toda la web

**Archivos:** crear `admin/src/feedback/ActionFeedback.tsx` y `admin/src/feedback/ActionFeedback.test.tsx`; modificar `admin/src/main.tsx` y `admin/src/styles.css`.

**Interfaz propuesta:**

```ts
type ActionState = "pending" | "success" | "warning" | "error";
type ActionFeedback = {
  id: string;
  scope: string;
  state: ActionState;
  title: string;
  detail?: string;
  retry?: { label: string; run: () => void };
};
type ActionFeedbackApi = {
  show: (feedback: ActionFeedback) => void;
  clear: (scope: string) => void;
};
```

- [ ] Crear un proveedor único en `App` que muestre un aviso compacto y visible en el área de trabajo, con el resultado específico y sin ocultar el formulario. Cada `scope` sustituye su estado anterior: un guardado pendiente pasa a guardado o error; no apilar veinte avisos.
- [ ] Usar tokens actuales de `styles.css` para fondo, texto y foco. Éxito y error necesitan texto además de color. En móvil, el aviso cabe en el ancho disponible; en escritorio no tapa acciones.
- [ ] Enlazar `pending` a `aria-busy`, `success/warning` a `role="status"` y `error` a `role="alert"`. Permitir cerrar un resultado, mantener errores hasta que el usuario actúe, y evitar mensajes repetidos al volver a renderizar.
- [ ] Pruebas del componente: pendiente→éxito, pendiente→error, reemplazo por `scope`, cierre, lectura accesible y acción «Reintentar».
- [ ] Verificar con `cd admin && npm test -- src/feedback/ActionFeedback.test.tsx` y `npx tsc --noEmit`.

## Tarea 2. Aplicar el contrato a las acciones existentes

**Archivos:** `admin/src/main.tsx`, `admin/src/components/AdSaleWizard.tsx`, `admin/src/components/CommercialAds.tsx`, `admin/src/components/AdSettings.tsx`, `admin/src/components/AudiencePage.tsx`, `admin/src/components/AdMaterialLibrary.tsx`, `admin/src/components/Dialogs.tsx`; pruebas existentes en `admin/src/*.test.tsx` y `admin/e2e/*.spec.ts`.

- [ ] Levantar una matriz por página de botones con efecto: iniciar sesión, crear, guardar, publicar, pausar, cancelar, eliminar, subir, generar, analizar, reintentar y cambiar configuraciones. Para cada uno anotar estado inicial, resultado confirmado, error y ubicación del aviso. Navegar, abrir pestañas y filtrar se confirma con estado visual del destino/conteo, sin aviso extra innecesario.
- [ ] Migrar publicidad primero: material, asistente, publicaciones y configuración. Al guardar una venta mostrar publicación, horario Perú y estado; al fallar preservar formulario, imagen y reservas; al eliminar mostrar qué se eliminó y actualizar la lista. Los procesos pendientes muestran progreso y resultado del servidor.
- [ ] Migrar películas, series, canales, categorías, destacados, administradores y audiencia. Reemplazar mensajes ambiguos por texto con entidad y acción; mantener los mensajes de validación junto al campo. El resultado de tareas asíncronas (preparación/validación) informa «solicitada», «en curso», «lista» o «falló», según el estado real.
- [ ] Revisar `window.confirm`: conservar confirmación solo para operaciones destructivas y usar los diálogos ya existentes donde se necesite contexto. El resultado aparece tras confirmar la respuesta del servidor.
- [ ] Pruebas de integración y E2E por familia: éxito, error 4xx/5xx, doble clic, red lenta, navegación mientras corre una tarea y foco/lectura de alertas. Auditoría final: todo botón que produzca un cambio debe tener una confirmación visible o un estado de destino inequívoco.

## Tarea 3. GIF como material de banner en la web

**Archivos:** `admin/src/main.tsx` (componente `Advertising`), `admin/src/bannerCrop.ts`, `admin/src/components/AdBannerCropEditor.tsx`, `admin/src/components/AdPlayerPreview.tsx`, `admin/src/styles.css`; pruebas `admin/src/bannerCrop.test.ts`, `admin/src/components/AdBannerCropEditor.test.tsx`, `admin/src/advertising.test.ts`, `admin/e2e/material-simple.spec.ts`.

```ts
const STATIC_BANNER_TYPES = ["image/png", "image/jpeg"] as const;
const ANIMATED_BANNER_TYPE = "image/gif";
// PNG/JPEG -> recortador y exportación JPEG.
// GIF -> comprobación y subida del archivo original, sin pasar por Canvas.
```

- [ ] Cambiar selector y texto a «PNG, JPEG o GIF animado». Mostrar requisitos antes de elegir archivo: dimensiones de franja, peso máximo real de la API y que el GIF se cargará sin recorte. El usuario puede ajustar la altura de presentación sin modificar fotogramas.
- [ ] En `chooseBanner`, separar `cropFile` estático de `animatedFile`. Antes de subir GIF, obtener dimensiones y duración/fotogramas para mostrar advertencia si es excesivo; la API sigue siendo la validación definitiva.
- [ ] Subir GIF como `FormData` con nombre `.gif`, `image/gif` y archivo original. Mostrar progreso, éxito y error visible. Solo cambiar `draft.asset_id` y URL tras respuesta 201; al cancelar/fallar, conservar el material anterior. Liberar `blob:` con `URL.revokeObjectURL`.
- [ ] Detectar GIF guardado por extensión `.gif` de la URL generada por el servidor. Mostrar «GIF animado» en biblioteca y edición, vista previa en movimiento y acción «Reemplazar GIF»; no ofrecer «Recortar banner actual» para ese tipo.
- [ ] Mantener la vista previa de 720p/1080p/4K y un botón «Reproducir entrada». Indicar cuánto tiempo permanecerá visible y cómo se repetirá. Respetar `prefers-reduced-motion` para la animación de entrada; ofrecer previsualización estática del GIF a quien reduzca movimiento.
- [ ] Probar GIF real de varios fotogramas, GIF inválido, archivo demasiado grande, cancelación y reemplazo. Confirmar con inspección de red que no se envía JPEG cuando se eligió GIF.

## Tarea 4. Validación y entrega del GIF en la API

**Archivos:** `backend/internal/advertising/adapters/http/handler.go`, `backend/internal/advertising/adapters/http/handler_test.go`, `backend/internal/platform/s3store/handler_test.go`.

- [ ] Aceptar `image/gif` real por cabecera, no solo por extensión o MIME declarado. Aplicar límite de 5 MB antes de decodificar; para GIF, limitar ancho a 1280–1920 px, alto según franja de 8 %–25 %, máximo 60 fotogramas, 10 segundos de duración y 96 MiB estimados de píxeles decodificados. Inspeccionar bloques y tiempos antes de crear todas las imágenes en memoria; rechazar al superar cualquier límite. Mantener límites PNG/JPEG actuales.
- [ ] Rechazar GIF corrupto, sin fotogramas útiles, dimensiones fuera de rango o duración extrema con errores específicos. Registrar el asset con clave `.gif` y `media_type=image/gif`; no convertirlo a PNG/JPEG. Si falla el registro, borrar el objeto como ya se hace para imágenes.
- [ ] Confirmar que `/assets/{key...}` devuelve `Content-Type: image/gif` y que la campaña entrega URL terminada en `.gif`. Generar esa extensión a partir del formato validado, sin confiar en el nombre enviado; mantener compatibilidad con campañas antiguas.
- [ ] Pruebas Go: GIF animado válido conserva bytes y MIME, PNG/JPEG siguen válidos, GIF corrupto/abusivo devuelve 400 sin crear asset, y descarga pública conserva el tipo. Ejecutar `cd backend && go test ./internal/advertising/... ./internal/platform/s3store/...`.

## Tarea 5. Reproducción y presentación en TV

**Archivos:** `gradle/libs.versions.toml`, `app/build.gradle.kts`, `app/src/main/java/com/tecnocable/go/TecnocableGoApp.kt`, `app/src/main/java/com/tecnocable/go/presentation/advertising/BottomBannerAd.kt`, `app/src/main/java/com/tecnocable/go/presentation/advertising/AuthorizedPlaybackAd.kt`, `app/src/androidTest/java/com/tecnocable/go/BottomBannerAdTest.kt` y pruebas de entrega de reproducción existentes.

- [ ] Añadir `io.coil-kt.coil3:coil-gif` con la misma versión `coil = "3.5.0"`. Verificar en TV que el `ImageLoader` actual detecta el decoder; si no, registrar `AnimatedImageDecoder.Factory()` desde API 28 y `GifDecoder.Factory()` en API anteriores. [La documentación oficial de Coil explica ambos decoders y su registro](https://github.com/coil-kt/coil/blob/main/coil-gif/README.md).
- [ ] Garantizar que el GIF empieza al mostrarse, se detiene al ocultarse o cambiar de anuncio y se libera al salir de la pantalla; evitar que siga gastando CPU debajo de controles o cuando la reproducción no es elegible. Si el dispositivo falla al decodificar, ocultar el anuncio y comunicar el error al flujo de entrega.
- [ ] Sustituir la entrada de 800 ms por una aparición breve y legible: desplazamiento vertical pequeño (16–24 dp), opacidad de 0 a 1 en 240–320 ms con salida más rápida, sombra superior suave y borde/acento discreto. Mantener el banner a todo el ancho sin deformar el contenido ni agregar destellos, sonido o movimiento continuo del contenedor.
- [ ] Aplicar la misma entrada a catálogo y reproducción, sin tapar controles/subtítulos. Con movimiento reducido, mostrar/ocultar sin desplazamiento. Replicar tiempos y geometría en `AdPlayerPreview.tsx` para que el operador vea lo que recibirá el cliente.
- [ ] Preservar las reglas de autorización y cómputo: `onImageReady`, `onVisibleTick`, tiempo visible, pausa de controles y reservas solo se activan cuando el anuncio realmente está en pantalla. Probar imagen estática, GIF, error de carga, cambio de anuncio, controles abiertos y retorno a la app.
- [ ] Compilar `./gradlew :app:compileStagingDebugKotlin --offline` y ejecutar las pruebas de UI/entrega disponibles en emulador TV.

## Tarea 6. Validación de extremo a extremo y lanzamiento

- [ ] Crear un GIF de prueba corto con texto en zona segura y una campaña de borrador; comprobar web, API, asset y TV en catálogo y en reproducción. Verificar que la vista previa y la TV coinciden en recorte, altura y entrada.
- [ ] Probar pantalla grande, portátil y móvil en la web, teclado y lector de pantalla; en TV probar mando, 720p/1080p/4K y un dispositivo con recursos limitados.
- [ ] Confirmar que materiales PNG/JPEG, campañas antiguas y horarios siguen funcionando. Comprobar registros de impresión solo tras visibilidad real y ningún cambio en reglas comerciales.
- [ ] Desplegar primero API, después app TV con decoder y finalmente habilitar selector GIF en web. Antes del último paso, la web mantiene PNG/JPEG para impedir campañas GIF que una TV antigua mostraría inmóviles.

## Criterios de cierre

- Cada operación importante de la web tiene progreso y resultado visible y específico; error y reintento quedan a la vista del usuario.
- Un GIF subido conserva movimiento de extremo a extremo y se distingue de un banner estático al editarlo.
- La entrada del banner se ve igual en la vista previa y la TV, y respeta controles, accesibilidad y contabilidad de apariciones.
- Las pruebas de web, API y TV cubren éxito, fallos, regresión PNG/JPEG y compatibilidad de campañas existentes.

## Verificación realizada el 4 de octubre de 2026

- La suite web unitaria pasó: 226 pruebas en 28 archivos. TypeScript (`npx tsc --noEmit`) y `git diff --check` pasaron.
- `npm run build` del panel pasó y las pruebas Go de publicidad y almacenamiento (`go test ./internal/advertising/... ./internal/platform/s3store/...`) pasaron.
- La suite E2E del panel pasó completa: 25 pruebas sobre un Docker aislado. Incluye selección de GIF válido e inválido, carga por la interfaz, igualdad exacta de bytes del asset, MIME `image/gif`, vista con movimiento reducido y ancho móvil. Las pruebas existentes de ventas, reservas y resultados también pasaron.
- `BottomBannerAdTest` pasó 7 de 7 pruebas en emuladores TV de 720p, 1080p y 4K. Cubre decoder animado, detención al ocultar, autorización, error de imagen, visibilidad y dimensiones del banner. No equivale a una revisión visual en un televisor físico.
- `./gradlew :app:assembleProdRelease --offline` terminó correctamente. El archivo resultante es `app/build/outputs/apk/prod/release/app-prod-release-unsigned.apk` (SHA-256 `f1cb946cdb4eb2085433ea983f97925e3907ec5152a602a0cf4f5bb417e43eb0`). Es un artefacto **sin firma** y la variante `prod` usa `https://go.invalid/` si no se configura `TECNOCABLE_GO_API_BASE_URL`; no es un paquete distribuible a clientes tal como está.

## Pendiente para publicación a clientes

1. Identificar el servidor de producción y la URL HTTPS accesible desde TV. El `deploy/.env` de esta copia indica `APP_ENV=development`; no demuestra que sea el servidor de clientes.
2. Configurar la URL de la variante `prod`, firmar el APK con la clave de distribución y determinar el canal de actualización de televisores. En esta sesión solo hay un emulador ADB conectado.
3. Publicar API, actualizar primero los televisores compatibles y habilitar después la web con carga GIF. Hacer la comprobación visual de catálogo y reproducción en al menos un TV físico antes de dar por cerrada la entrega.
