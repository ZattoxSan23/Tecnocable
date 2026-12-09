# Samsung Tizen y paridad de los tres clientes — Implementation Plan

**Fecha:** 2026-10-13.
**Estado:** implementación iniciada. El código, pruebas locales y pendientes de certificación se registran en `docs/verification/samsung-tizen/progress.md`; todavía no hay WGT firmado ni TV Samsung validada.
**Goal:** construir el tercer cliente Tecnocable GO para Samsung Tizen con React, TypeScript y AVPlay, manteniendo el diseño y los flujos de Android TV y LG webOS.
**Architecture:** Android conserva Compose y su reproductor nativo. LG y Samsung comparten pantallas, estilos y lógica de producto en un paquete React; cada plataforma proporciona sus adaptadores de reproducción, teclas, almacenamiento y ciclo de vida. El backend Go y los contratos de perfiles, catálogo, progreso y reproducción siguen siendo comunes.
**Tech Stack:** React y TypeScript con las versiones fijadas por el cliente LG, Vite, Vitest, API Samsung AVPlay, herramientas Samsung/Tizen para firma y empaquetado WGT, Kotlin/Compose para la referencia visual Android.

> Ejecutar las tareas en orden y dentro de la sesión autorizada. Las casillas indican trabajo pendiente, no funcionalidad entregada. No borrar ni sobrescribir cambios ajenos del repositorio. No crear commits que incluyan todo el árbol: hay abundantes archivos modificados y sin seguimiento previos a este plan.

## 1. Requisitos y decisiones

- El tercer cliente es para **Samsung Smart TV Tizen**, escrito en **React + TypeScript**, con **AVPlay** como motor de reproducción Samsung.
- Misma identidad visual, estructura de pantallas, contenido, colores de perfiles, foco, textos y comportamiento de negocio en los tres clientes.
- Compartir componentes entre LG y Samsung; las correcciones comunes deben llegar a ambos mediante el mismo código.
- Android es la referencia de diseño, contrastada con el LG corregido. Las discrepancias se registran y resuelven antes de aprobar capturas de referencia.
- Base provisional: Samsung de 2021 en adelante, Tizen 6.0 o superior. El usuario aún no ha confirmado años/modelos. No declarar soporte de un modelo hasta probarlo.
- El motor de Samsung 2021 es Chromium M76; el build LG actual apunta a Chrome 79. El build Samsung debe apuntar a `chrome76` y revisar APIs y CSS además de la sintaxis JavaScript. Transpilar no incorpora automáticamente APIs ni corrige CSS no soportado. [Matriz oficial de motores](https://developer.samsung.com/smarttv/develop/specifications/web-engine-specifications.html).
- La reproducción inicial cubre los formatos reales del catálogo actual, HLS y MP4. DRM, DASH y otros formatos se habilitan únicamente con contrato backend, contenido de prueba y modelos verificados.
- Configuración de entorno: API accesible desde la LAN o DNS estable; ninguna URL de emulador Android ni IP privada fija dentro del código fuente.
- Tráilers de YouTube: conservar su comportamiento y limitaciones actuales. Una página de YouTube no es una fuente AVPlay. La futura descarga/conversión de tráilers no forma parte de este cliente.

## 2. Diagnóstico comprobado del repositorio

| Área | Evidencia actual | Trabajo necesario |
|---|---|---|
| Pantallas | `webos/src/app/App.tsx` y `webos/src/features/` | Extraer código compartido manteniendo el comportamiento |
| Reproductor | `webos/src/media/Player.tsx` usa `HTMLVideoElement`, eventos DOM y HLS.js | Separar controles y sesión del motor de reproducción |
| Vistas previas | `PreviewHost.tsx` y `LiveChannelPreviewVideo.tsx` crean elementos video | Usar un coordinador común y superficie AVPlay en Samsung |
| Tráilers | `TrailerScreen.tsx` también depende del video HTML | Pasar los tráilers directos por el adaptador de plataforma |
| Emparejamiento | `App.tsx` envía `WEBOS_TV`; `device_handler.go` solo admite Android/LG | Incorporar `TIZEN_TV` sin alterar las plataformas existentes |
| CORS | `WebOSCORS` y `WEBOS_ALLOWED_ORIGINS` | Configuración común con compatibilidad de la variable antigua |
| Persistencia | IndexedDB `tecnocable-go-webos` | Proveedor de almacenamiento con nombre específico de Samsung |
| Remoto | `focus/keys.ts`: Back 8/461 | Adaptador Samsung y tecla Back 10009 |
| Colores | `styles.css` contiene los gradientes corregidos de perfiles | Convertirlos en estilos compartidos, sin limitar selector a una pantalla |
| Herramientas | `tizen` y `sdb` no estaban disponibles en PATH durante esta revisión | Localizar o instalar el SDK oficial antes de firmar/instalar |
| Documentación | `webos/README.md` todavía enumera como pendientes funciones existentes | Actualizar con evidencia, no usar ese listado como inventario de funcionalidades |

## 3. Estructura objetivo

```text
package.json                         # workspaces: webos, tizen, packages/tv-client
package-lock.json                    # versiones reproducibles del conjunto web TV
design/tv/tokens.json                 # colores, espacios, tipografía, foco y medidas
design/tv/parity.md                   # contrato visual y escenarios por pantalla
scripts/generate-tv-tokens.mjs        # salida CSS y Kotlin verificable
packages/tv-client/
  package.json
  src/app/App.tsx                     # pantallas y composición compartidas
  src/api/                           # API, tipos y eventos del catálogo
  src/auth/                          # DNI/clave y emparejamiento
  src/features/                      # inicio, catálogo, perfiles, cuenta, búsqueda
  src/focus/                         # navegación espacial independiente del SO
  src/media/MediaEngine.ts            # contrato único de reproducción
  src/media/PlaybackSession.ts        # leases, heartbeat, progreso y recuperación
  src/media/MediaCoordinator.ts       # propietario exclusivo del motor
  src/media/Player.tsx                # controles y presentación comunes
  src/media/html/HtmlMediaEngine.ts   # implementación actual LG extraída
  src/platform/TvPlatform.ts          # capacidades, teclas, ciclo de vida y storage
  src/advertising/                    # contratos existentes y visibilidad
  src/audience/                      # señales de reproducción reales
  src/styles.css
  src/theme/tokens.css               # generado
webos/                               # entrada y empaquetado LG existentes
tizen/
  package.json
  tsconfig.json
  vite.config.ts
  index.html
  .env.example
  public/config.xml
  public/icon.png
  src/main.tsx
  src/platform/tizen.ts
  src/platform/storage.ts
  src/platform/samsung.d.ts
  src/media/AvPlayEngine.ts
  src/media/AvPlaySurface.tsx
  src/media/AvPlayEngine.test.ts
  scripts/check-bundle.mjs
  scripts/package.mjs
  scripts/install.mjs
  README.md
docs/verification/samsung-tizen/
  progress.md
  device-matrix.md
  media-matrix.md
  release-checklist.md
  captures/
```

Mover también las pruebas con sus módulos. Mantener `admin/` fuera de los workspaces nuevos. Conservar el nombre y los comandos del workspace LG; documentar que la instalación reproducible pasa a ejecutarse desde la raíz con `npm ci`. Generar el nuevo lockfile a partir de las versiones existentes; no actualizar React o HLS.js como efecto secundario.

## 4. Contratos de reproducción y plataforma

Crear `packages/tv-client/src/media/MediaEngine.ts` con este contrato mínimo:

```ts
export type MediaState = 'idle' | 'preparing' | 'ready' | 'playing' | 'paused' | 'ended' | 'error';
export type MediaRect = { x: number; y: number; width: number; height: number };
export type MediaTrack = { id: string; type: 'audio' | 'subtitle'; label: string; selected: boolean };
export type MediaSource = { url: string; protocol: 'HLS' | 'MP4'; live: boolean };
export type MediaSnapshot = {
  state: MediaState; positionSeconds: number; durationSeconds: number;
  buffering: boolean; tracks: MediaTrack[]; error: string | null;
};
export interface MediaEngine {
  open(source: MediaSource, rect: MediaRect, startSeconds: number): Promise<void>;
  play(): Promise<void>;
  pause(): Promise<void>;
  seek(seconds: number): Promise<void>;
  setRect(rect: MediaRect): void;
  setMuted(muted: boolean): void;
  selectTrack(type: 'audio' | 'subtitle', id: string | null): Promise<void>;
  subscribe(listener: (value: MediaSnapshot) => void): () => void;
  close(): Promise<void>;
}
```

Todos los tiempos públicos son segundos; AVPlay recibe y entrega milisegundos en sus operaciones temporales. La conversión pertenece exclusivamente a `AvPlayEngine`. La aplicación no simula un `HTMLVideoElement` para esconder AVPlay.

Crear `packages/tv-client/src/platform/TvPlatform.ts`:

```ts
import type { MediaEngine } from '../media/MediaEngine';
export type TvAction = 'up' | 'down' | 'left' | 'right' | 'enter' | 'back' |
  'play' | 'pause' | 'togglePlay' | 'rewind' | 'forward' | 'stop';
export interface TvPlatform {
  id: 'WEBOS_TV' | 'TIZEN_TV';
  deviceName: string;
  storageNamespace: string;
  initialize(): () => void;
  decodeKey(event: KeyboardEvent): TvAction | null;
  exit(): void;
  createMediaEngine(): MediaEngine;
}
```

`App` recibe el adaptador mediante un contexto creado al arrancar. `ApiClient` ya admite un proveedor de almacenamiento: aprovechar esa interfaz para el refresh token. Adaptar `readSetting`/`saveSetting` para el mismo namespace; conservar la base LG existente para no cerrar las sesiones instaladas.

## 5. Contrato visual de las tres plataformas

| Pantalla/componente | Criterio de igualdad |
|---|---|
| Acceso | QR, DNI/clave, logo, columnas, textos, errores y vencimiento del código |
| Selección de perfiles | Nombre, inicial, color guardado, orden, tamaño y foco |
| Administrar perfiles | Credenciales antes de las opciones; edición, límite, PIN y recuperación |
| Inicio | Cabecera, hero, filas, orden, separación, títulos y tarjetas |
| Películas/series | Póster al reposo, expansión horizontal al foco, información y barra de avance |
| Canales | Tarjetas horizontales y miniatura en vivo del canal enfocado |
| Buscar | Tipos de contenido, géneros, resultados, teclado y estados vacíos |
| Detalle | Imagen, datos, acciones, temporadas, episodios y continuar viendo |
| Reproductor | Controles, progreso, tiempos, sprites, audio, subtítulos y mensajes |
| Mi cuenta | Servicio, perfiles, controles parentales y cierre de sesión |
| Publicidad | Posición, proporción, tiempos y ocultamiento según las mismas reglas |

Tokens iniciales tomados de Android: fondo `#03070F`, superficie `#0A1320`, superficie elevada `#10243B`, primario `#06B6D4`, foco `#67E8F9`, texto `#F8FAFC`, secundario `#CBD5E1`. Gradientes de avatar: cian `#06B6D4 → #0284C7`, azul `#0284C7 → #0A1B2E`, violeta `#8B5CF6 → #4C1D95`, naranja `#F59E0B → #9A3412`, verde `#22C55E → #166534`.

Fijar capturas a 1920×1080 y 1280×720 con la misma cuenta de pruebas, catálogo y estado de foco. Calibrar las medidas Compose dp contra píxeles de captura: no asumir que 1 dp equivale a 1 CSS px en todas las pantallas. Registrar fuente real y escala de texto; permitir diferencias de rasterización, no diferencias de distribución, colores o acciones. No aplicar escalado CSS global que descoordine los rectángulos AVPlay.

## 6. Tareas de construcción y aceptación

### Tarea 1 — Congelar referencia y preparar el entorno

**Archivos:** crear `design/tv/parity.md` y `docs/verification/samsung-tizen/{progress,device-matrix,media-matrix,release-checklist}.md`.

- [ ] Registrar modelo, año, firmware, resolución y motor web de cada Samsung disponible; marcar el resto como no probado.
- [ ] Capturar las once pantallas de la tabla anterior en Android y LG, incluyendo foco, carga, error y vacío cuando correspondan.
- [ ] Registrar discrepancias existentes y fijar una referencia por pantalla antes de propagarla a Samsung.
- [ ] Localizar SDK, TV Extension, CLI, SDB y herramientas de certificados. Anotar rutas y versiones; instalar únicamente herramientas oficiales necesarias.
- [ ] Ejecutar base actual: `npm --prefix webos test`, `npm --prefix webos run build`, y `./gradlew :app:testDebugUnitTest`.
- [ ] Guardar resultado y hash/identificación de la base. Las 171 pruebas web pasaron en la sesión previa; volver a medir la base real al ejecutar.

**Salida:** referencia visual reproducible y herramientas identificadas. No exigir credenciales Samsung para preparar código o ejecutar pruebas unitarias.

### Tarea 2 — Admitir Samsung en el backend

**Modificar:** `backend/internal/auth/adapters/http/device_handler.go`, `device_handler_test.go`, `backend/internal/platform/httpapi/cors.go`, `cors_test.go`, `backend/cmd/api/main.go`, `deploy/compose.yaml`.

- [ ] Añadir primero `{"TIZEN_TV", http.StatusCreated}` a la tabla del test de plataformas; comprobar que falla.
- [ ] Añadir `TIZEN_TV` a la validación y probar que `UNKNOWN` continúa rechazado.
- [ ] Introducir `TV_ALLOWED_ORIGINS` y unir sus valores con `WEBOS_ALLOWED_ORIGINS` para compatibilidad. Renombrar el middleware a `TVClientCORS` y actualizar usos/pruebas.
- [ ] Probar preflight con `X-Profile-Management`, `X-Parental-Grant`, `X-Profile-ID` y `X-Profile-Unlock`; mantener excluido `/v1/admin/`.
- [ ] Medir el origen real de la aplicación Samsung empaquetada antes de configurar su allowlist. No asumir que será el mismo que LG ni habilitar `*`.
- [ ] Buscar restricciones adicionales de plataforma en persistencia, logs y contratos; agregar migración solo si existe una restricción que lo requiera.

**Verificación:** desde `backend`, `go test ./internal/auth/adapters/http ./internal/platform/httpapi`. Resultado: tres plataformas aceptadas y preflight limitado a orígenes explícitos.

### Tarea 3 — Crear el paquete compartido sin cambiar la apariencia LG

**Crear:** raíz `package.json`, `packages/tv-client/package.json`, `packages/tv-client/src/platform/TvPlatform.ts`.
**Mover:** módulos comunes de `webos/src/` a `packages/tv-client/src/`, junto a sus pruebas.
**Modificar:** `webos/package.json`, `webos/src/main.tsx`, `webos/vite.config.ts`, `webos/README.md`.

- [ ] Crear workspaces para `webos`, `tizen` y `packages/tv-client`; mantener dependencias y lockfile reproducibles.
- [ ] Mover primero tipos, API, auth, foco, favoritos, estilos y componentes visuales. No modificar simultáneamente el motor LG.
- [ ] Inyectar identidad, storage, salida y teclado de plataforma. Sustituir `LG webOS`/`WEBOS_TV` fijos en emparejamiento.
- [ ] Mantener en LG el adaptador de `webOS.platformBack()` y el namespace IndexedDB anterior.
- [ ] Hacer que todas las pantallas importen el mismo CSS de avatares, incluyendo selección, cuenta y administración.
- [ ] Ejecutar `npm run test --workspace=@tecnocable/tv-client` y `npm run build --workspace=tecnocable-go-webos` tras cada grupo movido.

**Salida:** LG funciona igual usando el paquete compartido; no queda una copia paralela de las pantallas en Samsung.

### Tarea 4 — Centralizar el diseño y la escala

**Crear:** `design/tv/tokens.json`, `scripts/generate-tv-tokens.mjs`, `packages/tv-client/src/theme/tokens.css` y `app/src/main/java/com/tecnocable/go/presentation/theme/TvDesignTokens.kt`.
**Modificar:** estilos comunes y archivos Android `Color.kt`, `Spacing.kt`, `Dimensions.kt`, `ClientLayout.kt` en cambios revisables.

- [ ] Volcar la paleta, los cinco avatares, bordes, espacios y medidas comprobadas a JSON.
- [ ] Generar variables CSS y constantes Kotlin; incluir modo `--check` que falle si las salidas no coinciden.
- [ ] Reemplazar valores duplicados por tokens manteniendo los valores visuales aprobados.
- [ ] Resolver compatibilidad de flex-gap, `min()`, `:focus-visible` y APIs modernas con Chromium 76: preferir márgenes compatibles y un atributo explícito de foco donde sea necesario.
- [ ] Revisar a 720p y 1080p las capturas de perfiles y credenciales; comprobar colores por estilo calculado además del atributo `avatar_key`.

**Verificación:** `node scripts/generate-tv-tokens.mjs --check`, pruebas web y pruebas Android de tema/perfiles. Comparar capturas antes/después de LG y Android.

### Tarea 5 — Arranque y paquete Samsung

**Crear:** `tizen/package.json`, `tsconfig.json`, `vite.config.ts`, `index.html`, `.env.example`, `public/config.xml`, `src/main.tsx`, `src/platform/{tizen,storage}.ts`, `samsung.d.ts`, `scripts/check-bundle.mjs`.

- [ ] Crear entrada React que monte el `App` compartido con el adaptador `TIZEN_TV` y nombre `Samsung Tizen`.
- [ ] Configurar Vite con rutas relativas, `target` y `cssTarget` `chrome76`, y bundle clásico local. Comprobar dependencias que exijan APIs posteriores.
- [ ] Cargar `$WEBAPIS/webapis/webapis.js` desde la plataforma, antes de usar AVPlay. El modo navegador usa un adaptador de desarrollo explícito; no debe aparentar certificación AVPlay.
- [ ] Configurar perfil TV, landscape, versión mínima provisional 6.0, identificador estable, icono, contenido y acceso de red en `config.xml`.
- [ ] Declarar privilegios para APIs utilizadas: internet y entrada del control; revisar adicionales al incorporar APIs específicas. No copiar permisos de plantillas sin uso.
- [ ] Hacer fallar build si falta `VITE_API_BASE_URL`, hay recursos ausentes o se incluyen rutas locales Android. No almacenar certificados, claves ni `.env.local` en Git.
- [ ] Scripts: `dev`, `typecheck`, `test`, `build`, `package:tizen`, `install:tizen`. Build genera `dist/`; package valida herramientas/perfil antes de firmar.

**Verificación:** `npm run build --workspace=tecnocable-go-tizen`; abrir en navegador de desarrollo y comprobar que empaquetado distingue modo desarrollo de dispositivo Samsung. La configuración de aplicaciones y privilegios está descrita en [la guía oficial](https://developer.samsung.com/smarttv/develop/guides/fundamentals/configuring-tv-applications.html).

### Tarea 6 — Teclado, foco y ciclo de navegación

**Crear:** `tizen/src/platform/tizen.test.ts`.
**Modificar:** `packages/tv-client/src/focus/keys.ts`, `src/app/App.tsx` y pantallas con captura directa de teclas.

- [ ] Test inicial: `decodeKey(new KeyboardEvent('keydown', { keyCode: 10009 }))` produce `back`; LG 461 continúa funcionando en su adaptador.
- [ ] Registrar teclas multimedia soportadas y traducir PlayPause a `togglePlay`. Evitar capturar volumen/sistema para navegación propia.
- [ ] Aplicar Back en orden: teclado/modal → panel/opciones → detalle/editor → pantalla anterior → salida de aplicación en raíz.
- [ ] Conservar flechas nativas dentro de inputs y selectores cuando corresponda; no ejecutar además navegación espacial.
- [ ] Restaurar foco al elemento que abrió detalle, player, editor y diálogo; enfocar una alternativa visible si el elemento desapareció.
- [ ] Navegar las once pantallas únicamente con D-pad, Enter y Return en dispositivo/emulador.

**Salida:** recorrido completo sin ratón, sin foco perdido ni Back duplicado. Samsung documenta Return como 10009 y el registro de teclas multimedia en [Remote Control](https://developer.samsung.com/smarttv/develop/guides/user-interaction/remote-control.html).

### Tarea 7 — Separar el reproductor actual de HTMLVideoElement

**Crear:** `packages/tv-client/src/media/{MediaEngine,PlaybackSession,MediaCoordinator}.ts`, `html/HtmlMediaEngine.ts` y pruebas de contrato.
**Modificar:** `Player.tsx`, `App.tsx`, `tracks.ts`, `TrailerScreen.tsx`, `PreviewHost.tsx`, `LiveChannelPreviewVideo.tsx` en el paquete común.

- [ ] Implementar `MediaEngine` y adaptar el comportamiento HTML/HLS.js existente para LG.
- [ ] Reemplazar lecturas de `currentTime`, `duration`, `paused`, DOM queries y escrituras en `<video>` por snapshots y comandos del motor.
- [ ] Mover solicitud/liberación de reproducción, heartbeat y progreso a `PlaybackSession`; conservar formato de endpoints y reglas de la aplicación actual.
- [ ] Mantener el mismo markup de controles y CSS aprobado. Adaptar tests existentes al contrato sin eliminar escenarios de regresión.
- [ ] Definir un único propietario: reproducción principal tiene prioridad sobre tráiler y preview; cerrar al anterior antes de abrir al siguiente.
- [ ] Probar cierre repetido, respuesta tardía de autorización, cambio rápido de episodio, fallo de heartbeat y regreso de pantalla oculta.

**Criterio:** todas las pruebas LG pasan y las capturas del reproductor se conservan antes de conectar AVPlay.

### Tarea 8 — Implementar AVPlay con estados y cancelación

**Crear:** `tizen/src/media/AvPlayEngine.ts`, `AvPlaySurface.tsx`, `AvPlayEngine.test.ts` y un fake de AVPlay usado solo en pruebas.

- [ ] Test de orden: `open → setListener → setDisplayRect → prepareAsync → ready`; `play` solo después de preparación válida.
- [ ] Test temporal: 12.5 segundos en `seek` envía 12500 milisegundos; `oncurrentplaytime(12500)` publica 12.5 segundos.
- [ ] Test de cancelación: `close` durante preparación invalida el callback tardío; este no inicia video ni modifica la nueva sesión.
- [ ] Serializar `open`, `prepare`, `seek`, `stop` y `close`; un fallo no deja la cola bloqueada. Usar identificador de generación por reproducción.
- [ ] Implementar listener de buffering, error, finalización, tiempo y subtítulos. Evitar interpretar el éxito de `open` como reproducción efectiva.
- [ ] Implementar superficie `<object type="application/avplayer">` y rectángulo de video. Comprobar el plano de video con overlays y fondos transparentes en Samsung real.
- [ ] Mapear rectángulo DOM a coordenadas del plano AVPlay según el viewport probado; recalcular en cambio de tamaño, desplazamiento y transición de tarjeta.
- [ ] Implementar pistas y subtítulos con índices devueltos por AVPlay; opción de desactivar subtítulos y selección permitida según estado/formato.
- [ ] En ausencia de AVPlay dentro del paquete Samsung, mostrar error recuperable y liberar la sesión; no cambiar silenciosamente a HLS.js.

**Verificación:** `npm run test --workspace=tecnocable-go-tizen -- src/media/AvPlayEngine.test.ts`. Validar estados permitidos contra [AVPlay API](https://developer.samsung.com/smarttv/develop/api-references/samsung-product-api-references/avplay-api.html); la guía [Playback Using AVPlay](https://developer.samsung.com/smarttv/develop/guides/multimedia/media-playback/using-avplay.html) documenta preparación y reproducción asíncronas. No declarar un privilegio AVPlay antiguo: Samsung señala que dejó de usarse para TV Web desde modelos 2015.

### Tarea 9 — Integrar reproducción, progreso y recuperación

**Modificar:** `PlaybackSession.ts`, `Player.tsx`, `tizen/src/platform/tizen.ts`, pruebas de sesiones y progreso.

- [ ] Obtener `/v1/progress/{perfil}/{tipo}/{id}` antes de reanudar VOD. Aplicar las reglas actuales de contenido completado y final cercano.
- [ ] Crear `/v1/playbacks`, abrir la URL autorizada, usar el intervalo de heartbeat entregado y liberar por DELETE al terminar/salir.
- [ ] Guardar progreso cada 10 segundos y en pausa, salida, cambio de contenido y paso a segundo plano; no guardar canales como películas.
- [ ] Mantener una instantánea antes del cierre: el callback de guardado no debe leer un motor ya destruido ni otro perfil.
- [ ] En suspensión, cancelar preview y conservar posición/intención de pausa. Política inicial: cerrar y liberar; al volver renovar autorización y abrir desde progreso. Usar suspend/restore solo si se conserva una sesión válida y se prueba esa política por modelo.
- [ ] En URL vencida, obtener URL nueva con sesión nueva y posición anterior. No repetir indefinidamente 401/403/429 ni ocultar errores de PIN o límite de pantallas.
- [ ] Probar desconexión durante preparación, seek y reproducción; recuperación tras red, salida antes de respuesta y cambio de perfil mientras llega una petición.

**Criterio:** continuar donde quedó funciona entre Android, LG y Samsung usando el mismo perfil; las tres tarjetas muestran el avance obtenido del servidor.

### Tarea 10 — Preview de foco y tráilers

**Modificar:** `MediaCoordinator.ts`, `features/preview/`, `features/home/ChannelCardArtwork.tsx`, `VideoCardArtwork.tsx`, `features/trailer/TrailerScreen.tsx`.

- [ ] Mantener el retraso de preview de canales actual de 1000 ms y los tiempos de preview VOD vigentes; usar la misma política en LG y Samsung.
- [ ] Al enfocar canal autorizado, pedir lease y abrir preview con audio silenciado; perder foco cancela preparación, cierra motor y libera lease.
- [ ] Pasar a reproducción principal cerrando/liberando primero preview. No asumir dos decodificadores simultáneos ni dos instancias AVPlay independientes.
- [ ] Mostrar imagen hasta reproducción confirmada. Canales bloqueados conservan protección; no abrir preview para saltarse PIN adulto.
- [ ] Probar el plano AVPlay dentro de la tarjeta ampliada. No asumir que `border-radius`, `overflow:hidden` o transformaciones CSS recortarán el video nativo.
- [ ] Si el modelo no permite recorte, diseñar máscara de overlay coherente y verificarla en hardware antes de aprobar la paridad. Si no es viable, registrar limitación de ese modelo, no declarar preview terminado.
- [ ] Tráilers directos MP4/HLS usan el mismo motor. YouTube mantiene imagen/acción compatible hasta disponer de URL directa autorizada.

**Pruebas:** cambiar foco rápidamente por 20 tarjetas, abrir/cerrar player repetidamente, pérdida de red y ocultamiento de app; comprobar ausencia de audio residual, callbacks tardíos y sesiones simultáneas acumuladas.

### Tarea 11 — Perfiles, cuenta, publicidad y audiencia

**Archivos:** módulos comunes de `features/profiles/`, `features/account/`, `advertising/`, `audience/` y sus pruebas.

- [ ] Reusar login DNI/clave, QR, restauración, refresh serializado y logout sin dejar datos del perfil anterior.
- [ ] Verificar colores, crear/editar perfiles, plantillas, límite, PIN de entrada, recuperación y PIN adulto; mantener credenciales de administración al entrar.
- [ ] Conservar grants en memoria, expiración y reautenticación. Nunca persistir DNI/clave de reautenticación ni PIN.
- [ ] Separar favoritos por cuenta/perfil y mantener su alcance local actual; la sincronización entre dispositivos solo se implementa si existe un endpoint para ello.
- [ ] Integrar publicidad con las mismas dimensiones, visibilidad y eventos; probar que el plano AVPlay no tapa banners ni controles.
- [ ] Traducir eventos reales del motor a señales PLAYING/PAUSED/BUFFERING/BACKGROUND. No emitir reproducción o impresión solo por montar React o abrir una URL.
- [ ] Revisar que cancelar un anuncio, cambiar episodio o salir restaure la fuente y el foco correctos cuando el contrato publicitario lo requiera.

**Criterio:** mismas operaciones y mensajes en los tres clientes con cuenta de prueba; backend confirma progreso y liberación sin datos sensibles en logs.

### Tarea 12 — Certificación visual, medios y entrega

**Crear:** scripts `tizen/scripts/{package,install}.mjs`, `tizen/README.md`; completar `docs/verification/samsung-tizen/`.

- [ ] Comparar capturas Android/LG/Samsung con mismo contenido y foco; registrar diferencias por elemento. Excluir solo reloj, QR dinámico y fotogramas de video en comparaciones automatizadas.
- [ ] Medir rectángulos de elementos en LG/Samsung; objetivo de diferencia geométrica máximo 2 CSS px al mismo viewport. Android se compara después de calibrar su densidad.
- [ ] Probar HLS en vivo, HLS VOD, MP4, audio alternativo, subtítulos, seek/sprites, cambio de episodios, errores, QR, perfiles y retorno desde segundo plano.
- [ ] Registrar por muestra protocolo, codecs, contenedor, resolución, audio, origen, modelo, firmware y resultado; no publicar URLs firmadas ni tokens en la matriz.
- [ ] Ejecutar sesión de estabilidad de 60 minutos y 30 cambios de canal; medir memoria, primera imagen, navegación y liberación de sesiones. Comparar contra la base del mismo dispositivo.
- [ ] Ejecutar todas las pruebas web, Go afectadas y Android afectadas; verificar build LG e instalación de su IPK para detectar regresiones del paquete común.
- [ ] Crear perfil de firma Samsung y firmar WGT. Certificados privados quedan fuera del repositorio. Registrar el DUID del dispositivo cuando el certificado de distribución de prueba lo requiera.
- [ ] Probar instalación limpia, actualización conservando sesión, arranque desde Smart Hub y salida. Entregar WGT, versión, hash y matriz de modelos realmente probados.

Samsung describe el perfil de firma y los certificados de dispositivo en [Creating Certificates](https://developer.samsung.com/smarttv/develop/tools/additional-tools/vscode/creating-certificates.html), y los comandos de empaquetado/instalación en [Command Line Interface](https://developer.samsung.com/smarttv/develop/getting-started/using-sdk/command-line-interface.html).

## 7. Hitos y orden obligatorio

| Hito | Tareas | Resultado verificable |
|---|---|---|
| H0 | 1–2 | Referencias y backend que admite Samsung |
| H1 | 3–6 | LG conserva comportamiento; Samsung abre UI común, login y catálogo |
| H2 | 7–9 | Reproducción AVPlay, progreso, cierre y recuperación |
| H3 | 10–11 | Preview, tráilers directos, perfiles, cuenta, anuncios y audiencia |
| H4 | 12 | Paridad documentada y WGT instalado en Samsung real |

H1 no constituye un cliente completo. H2 no basta si el preview invade otras tarjetas o bloquea el reproductor. H4 requiere evidencia en TV real; navegador y emulador sirven para interfaz y pruebas parciales, no para certificar decodificación, codecs, plano de video o firmware.

## 8. Riesgos concretos y resolución

| Riesgo | Cómo se resuelve | Evidencia de cierre |
|---|---|---|
| Diferencias de diseño al copiar LG | Un único paquete React y tokens compartidos con Android | Capturas y dimensiones por pantalla |
| Regresión LG al extraer módulos | Migración por grupos; motor HTML conservado primero | Tests existentes y prueba IPK |
| APIs/CSS incompatibles con M76 | Auditoría de APIs y estilos; fallbacks puntuales | Ejecución en mínimo objetivo |
| Pantalla negra por overlay | Prototipo temprano de AVPlaySurface | Video visible con controles/banners |
| Dos reproducciones compitiendo | Coordinador exclusivo y cierre serializado | Cambios rápidos sin audio/leases residuales |
| Progreso incorrecto por ms/segundos | Conversión solo dentro del adaptador | Tests y reanudación entre clientes |
| URLs/CORS de LAN | URL por entorno y origen medido | API y streams desde TV real |
| Certificado/TV no disponibles | Completar build/pruebas; marcar firma/hardware pendiente | No declarar WGT instalable sin firma verificada |

## 9. Definición de terminado

- [ ] Samsung usa React/TypeScript y AVPlay para las fuentes directas autorizadas.
- [ ] Login, perfiles, catálogo, búsqueda, cuenta y reproducción completos con backend real.
- [ ] Diseño aprobado para las tres plataformas y colores de perfil correctos en todas las superficies.
- [ ] Control remoto permite completar todos los flujos sin ratón.
- [ ] Progreso y reanudación compartidos por perfil; logout y cambio de perfil eliminan contexto anterior.
- [ ] Preview de canal al foco y tráilers directos probados sin interferir con reproducción principal.
- [ ] LG y Android conservan sus funciones después de compartir UI y tokens.
- [ ] WGT firmado e instalado; modelos/firmware y limitaciones documentados.

## 10. Estado al entregar este plan

Se revisaron los módulos de LG, la referencia de perfiles/tema Android, los endpoints de plataforma y CORS, y la documentación Samsung. Este cambio entrega el plan detallado. Las tareas de construcción están pendientes; no se ha creado todavía un WGT Samsung ni se ha modificado el cliente LG o el backend como parte de este documento.
