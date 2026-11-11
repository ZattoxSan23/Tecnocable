# Cliente LG webOS — Implementation Plan

> **For agentic workers:** ejecutar tarea por tarea, comprobando cada entrega. Puede utilizarse `superpowers:executing-plans`; `superpowers:subagent-driven-development` únicamente cuando se autorice trabajo con agentes. Los pasos usan casillas para registrar avance.

**Goal:** construir Tecnocable GO para televisores LG webOS con React y TypeScript, conservando el diseño, contenidos, navegación y funcionalidades del cliente Android TV actual.

**Architecture:** cliente web independiente en `webos/`, conectado al mismo backend Go y al mismo catálogo del administrador. React/CSS reproduce las pantallas Compose; una capa pequeña de plataforma encapsula control remoto, ciclo de vida y almacenamiento. El reproductor usa un único HTMLVideoElement, MP4 nativo y HLS sobre MSE mediante hls.js, con ruta HLS nativa certificada por dispositivo.

**Tech Stack:** React, TypeScript estricto, Vite, CSS, HTML5 Video, MSE, hls.js, webOSTV.js, webOS CLI, Vitest, Testing Library y Playwright. DASH se incorpora con un adaptador específico si la auditoría de contratos confirma entrega DASH directa; no se confunde con archivos DASH que el backend convierte previamente.

**Fecha:** 2026-10-08. **Estado:** implementación iniciada. Existe un primer cliente en `webos/`, con build y pruebas unitarias. Las casillas siguientes permanecen abiertas hasta cumplir todos sus criterios; no hay certificación en hardware LG ni paridad completa.

## Restricciones globales

- Requisito del usuario: «MISMO DISEÑO TODO IGUAL», React, TypeScript y reproducción HTML5 Video/MSE.
- Referencia: código actual de `app/`, incluyendo modificaciones locales; HEAD observado `5d634ba` no identifica por sí solo todo el estado de trabajo.
- Conservar navegación TV, textos, colores, proporciones, capas, estados de foco, animaciones, acceso por perfiles y controles de reproducción.
- Reutilizar backend, identidad de clientes, perfiles, catálogo, progreso, límites de pantallas y publicidad. No clonar bases de datos de producción para crear un segundo sistema LG.
- Objetivo provisional: webOS TV 6.x y superiores. Falta identificar el modelo y versión del primer LG; comprobar ese dato antes de cerrar compatibilidad comercial.
- NetCast y webOS 1–5 quedan fuera del objetivo provisional. Incorporarlos requiere una ampliación concreta de la matriz, compilación y pruebas.
- UI horizontal con viewport de referencia 1920×1080. Probar también 1280×720 y panel UHD; resolución del panel y resolución CSS son conceptos distintos.
- Un solo propietario de reproducción: película, episodio, canal, tráiler o preview. Ningún cambio de pantalla puede dejar video/audio previo activo.
- Ninguna fuente se considera funcional solo por HTTP 200/206, manifiesto descargado o evento `playing`. Certificación exige imagen, audio, avance temporal y controles en hardware.
- No cambiar fuentes, publicaciones, PIN ni datos reales para hacer pasar pruebas. Usar cuenta y fixtures de QA separados.
- Los contratos nuevos deben ser aditivos y mantener Android operativo.
- El repositorio tiene numerosos cambios previos. Registrar solo los archivos de cada tarea; no hacer `git add .`, restauraciones globales ni commits de cambios ajenos.

## 1. Qué significa duplicar el cliente

Se duplica la experiencia y se comparten los servicios. Compose/Media3 no se ejecutan dentro de webOS: las vistas se portan a React/CSS y la reproducción a HTML5/MSE.

La aceptación se divide en tres dimensiones:

1. **Paridad visual:** mismas pantallas, jerarquía, contenido, proporciones, colores, foco y transiciones, usando un catálogo de prueba idéntico.
2. **Paridad funcional:** mismos resultados al iniciar sesión, cambiar perfil, buscar, guardar, reproducir, reanudar y regresar.
3. **Adaptación LG:** Magic Remote, teclado del sistema, Back y suspensión. Las limitaciones verificadas del hardware quedan registradas; no se declara una función equivalente si solo aparece el botón.

No se modifica el diseño para adoptar un tema de componentes webOS. Se utilizará React DOM con componentes propios que reproduzcan los existentes. Tampoco se reutiliza como interfaz el panel `admin/`: sus flujos son de administración, no de televisión.

### Matriz obligatoria de paridad

| Área | Referencia Android actual | Resultado LG exigido | Tareas |
| --- | --- | --- | --- |
| Splash y entrada | `screens/splash/`, `screens/login/` | Marca, estados iniciales, QR/código y DNI/contraseña | 1, 3, 7 |
| Sesión | `data/remote/auth/`, `SessionAuthenticator.kt` | Renovación coordinada, persistencia y logout | 4, 7 |
| Perfiles | `screens/profiles/`, `screens/account/` | Principal/adulto/infantil/adolescente, gestión, PIN y cuenta | 8 |
| Cabecera | `TvTopNavigation.kt`, `ClientLayout.kt` | Inicio, Películas, Series, Canales, Mi lista, Buscar y Perfil | 3, 6, 9 |
| Inicio | `HomeScreen.kt`, `HeroSection.kt`, `TopTenRail.kt` | Hero, top, carruseles, progreso y foco | 9 |
| Película | `ContentDetailScreen.kt` | Sinopsis, metadatos, reproducir, tráiler y favorito | 9, 13 |
| Series | `SeriesScreen.kt` | Temporadas, episodios, disponibilidad, siguiente y favorito | 10, 12 |
| Canales | `ChannelRail.kt`, `LivePreviewController.kt` | Categorías, logos, bloqueo adulto y directo | 10, 11, 13 |
| Búsqueda | `SearchScreen.kt`, `SearchViewModel.kt` | Texto, filtros, paginación, estados vacíos | 9 |
| Mi lista | `LocalFavoritesRepository.kt`, `PreferencesFavoritesStore.kt` | Persistencia por perfil, altas/bajas y disponibilidad | 9 |
| Player | `PlayerScreen.kt`, `PlayerControlsOverlay.kt` | Misma composición de controles y estados | 5, 11, 12 |
| Scrub | `PlayerControlState.kt`, `ScrubbingPreview.kt` | ±10 s, aceleración, confirmar/cancelar, sprites VTT | 12 |
| Opciones | `PlayerOptionsSheet.kt`, `TrackSelectionPanel.kt` | Audio, subtítulos, aspecto y capacidades disponibles | 12 |
| Salida del player | `PlayerExitDetails.kt`, `EpisodeExitRail.kt`, `SimilarTitlesRail.kt` | Regreso con contexto, episodios y sugerencias | 12 |
| Previews/tráilers | `HeroPreviewPlayer.kt`, `TrailerThumbnailPreview.kt`, `TrailerScreen.kt` | Prioridades actuales, poster de reserva y liberación | 13 |
| Actualización | `RemoteCatalogUpdatesRepository.kt` | Invalidación SSE autenticada sin perder foco | 9 |
| Publicidad/audiencia | `presentation/advertising/`, `PlaybackSignalsApi.kt` | Visibilidad real, secuencias y conciliación | 14 |
| Estabilidad | Políticas de sesión y player | Red intermitente, expiración, suspensión y recuperación | 7, 11, 15 |

Los archivos de presentación de esta tabla están bajo `app/src/main/java/com/tecnocable/go/presentation/`; los nombres abreviados se resuelven según las carpetas inspeccionadas. La tarea 1 genera un manifiesto con rutas completas y huellas del estado utilizado.

## 2. Hallazgos del repositorio que condicionan el trabajo

| Evidencia | Implicación concreta |
| --- | --- |
| `backend/internal/auth/adapters/http/device_handler.go` rechaza plataformas distintas de `ANDROID_TV`. | Añadir `WEBOS_TV` al validador, pruebas y OpenAPI; no simular que LG es Android. |
| `backend/api/openapi.yaml` anuncia HLS/MP4; `RemotePlaybackRepository.kt` y `StreamType` también contemplan DASH. | Verificar contratos reales y corregir la divergencia antes de generar tipos. |
| `backend/migrations/000039_vod_preparation.sql` admite MKV, WEBM, AVI y DASH como entradas. | Entrada al administrador no equivale al protocolo final recibido por el player. |
| `LocalFavoritesRepository` se enlaza también en el cliente remoto. | Mi lista es local por perfil; la copia LG no sincronizará automáticamente favoritos con Android. |
| `RemoteCatalogUpdatesRepository.kt` envía Authorization para SSE. | EventSource nativo no permite añadir ese encabezado; usar lectura de stream autenticada. |
| No apareció middleware CORS en las rutas y nginx inspeccionados. | Añadir prueba real de origen del paquete LG y, donde corresponda, política CORS acotada. |
| VOD preparado usa `/v1/vod/file?ticket=...` y valida lease/perfil. | Mantener tickets y Range; nunca sustituirlos por URLs públicas permanentes. |
| La paleta y geometría viven en `Color.kt`, `Theme.kt`, `Spacing.kt`, `Dimensions.kt` y `ClientLayout.kt`. | Extraer tokens y medir salida visual; no inventar tamaños a partir de una captura antigua. |
| Hay capturas y planes de cambios de octubre en `docs/superpowers/plans/`. | Son evidencia complementaria; una propuesta escrita no prueba que el cambio esté instalado. |

**Corrección sobre la revisión anterior:** las pruebas hechas en esta conversación leyeron respuestas y primeros bytes de algunas fuentes desde el equipo; no certificaron reproducción audiovisual en LG ni en todos los casos en Android. Tampoco un ping fallido demuestra por sí solo que el HTTP del video falle. La URL almacenada puede reescribirse con `LOCAL_MEDIA_PUBLIC_BASE_URL`: la validación nueva debe usar la URL que entrega `/v1/playbacks`, sin registrarla si contiene tickets.

## 3. Decisiones técnicas de partida

### 3.1 Plataforma, compilación y empaquetado

Se propone aplicación empaquetada `.ipk`, con HTML/JS/CSS y recursos propios dentro del paquete, y API/media remotos. Identificador provisional `com.tecnocable.go.webos`; verificar disponibilidad antes de publicación.

webOS 6.x usa Chromium 79 y webOS 22 usa Chromium 87; los años posteriores tienen otros motores. Esa diferencia obliga a fijar un objetivo explícito de compilación y probar APIs, no solo sintaxis. LG también indica que las aplicaciones empaquetadas con esquema file no admiten cookies como las alojadas por HTTP/HTTPS. El login usará los tokens del API de cliente, no las cookies del administrador. [LG: motores web](https://webostv.developer.lge.com/develop/specifications/web-api-and-web-engine).

Base propuesta: React 19/TypeScript 5/Vite 7 como familias ya presentes en `admin/package.json`, con versiones exactas y lockfile propios resueltos al comenzar. Esto no certifica compatibilidad en LG: el paquete completo y sus dependencias pasan primero por la tarea 2. Si una dependencia no ejecuta en Chromium 79, se fija una versión compatible o se ajusta su compilación antes de hacer pantallas.

Configuración inicial a concretar en `webos/vite.config.ts`:

```ts
import { defineConfig } from 'vite';
import react from '@vitejs/plugin-react';

export default defineConfig({
  plugins: [react()],
  base: './',
  build: {
    target: 'chrome79',
    cssTarget: 'chrome79',
    outDir: 'dist',
    sourcemap: false,
  },
});
```

Vite transforma sintaxis según `build.target`, pero esto no incorpora automáticamente todas las APIs necesarias. Revisar `AbortSignal.timeout`, `crypto.randomUUID`, streaming fetch y dependencias. Para CSS no depender de flex-gap, `:has`, container queries o color-mix en el objetivo mínimo; usar reglas compatibles. [Vite: build options](https://vite.dev/config/build-options).

El funcionamiento bajo file debe probar imports, chunks, fuentes, workers y rutas. Si el paquete no admite una ruta de carga concreta, producir bundle clásico sin imports dinámicos y chunks incompatibles. La entrega LG no dependerá de un servidor Vite encendido.

### 3.2 Motor de reproducción

| Fuente entregada | Ruta propuesta | Comprobación |
| --- | --- | --- |
| MP4 compatible | `video.src` | Metadata, Range, seek, audio e imagen |
| HLS | hls.js/MSE preferido en modelos certificados | MSE, codecs, worker, CORS, segmentos y estabilidad |
| HLS con MSE no disponible o no certificado | Player HLS nativo | Matriz concreta de pistas, subtítulos y comportamiento |
| DASH entregado directamente | dash.js/MSE si se confirma necesario | Contrato, MPD, segmentos, pistas y dispositivo |
| AVI/MKV/WEBM de entrada | Salida preparada por backend cuando proceda | Consumir protocolo final; no atribuir a MSE decodificación universal |
| DRM | Fuera de la primera entrega salvo fuente obligatoria identificada | Requiere contrato de licencia, EME/CDM y pruebas físicas propias |

hls.js utiliza HTMLVideoElement y MSE para HLS; no añade codecs que el equipo no pueda decodificar. Revisar CORS en manifiestos, variantes, segmentos y claves. [hls.js oficial](https://github.com/video-dev/hls.js). Si hay DASH directo, el adaptador utilizará la API oficial de dash.js y se cargará solo cuando haga falta, siempre que el formato de paquete lo permita. [dash.js](https://dashif.org/dash.js/pages/quickstart/).

LG no garantiza velocidad distinta de 1.0 en su especificación de reproducción. Mantener saltos de posición como operación de seek; no confundirlos con fast-forward de reproducción. El botón de velocidad del diseño Android se replica con capacidad deshabilitada/explicada cuando el LG no la soporte; solo se habilita con evidencia por modelo y motor. También hay diferencias del HLS nativo en tags, discontinuidades y pistas. [LG: streaming](https://webostv.developer.lge.com/develop/specifications/streaming-protocol-drm).

Un coordinador concede reproducción a un único propietario. Antes de pasar de preview a película: cancelar carga, destruir instancia MSE, limpiar src/recursos y después asignar el nuevo dueño. Para video a pantalla completa se evitan transformaciones CSS en el video o en sus ancestros; el escalado del diseño aplica al UI, no al plano de video. LG no soporta oficialmente dos videos simultáneos y documenta precauciones de geometría del video. [LG: FAQ](https://webostv.developer.lge.com/faq).

### 3.3 Backend y red

- Un único API para Android y LG. LG no lleva credenciales del administrador ni secretos de firma.
- `VITE_API_BASE_URL` identifica API LAN en desarrollo y HTTPS en producción; nunca usar `10.0.2.2` en un LG físico ni asumir vigente una IP de esta conversación.
- El origen del `.ipk` se mide en hardware. No adivinarlo ni reflejar cualquier Origin. Si resulta opaco/null, limitar la política a endpoints de cliente con bearer, sin cookies ni credenciales ambientales; CORS no identifica la aplicación.
- Autorizar en preflight los métodos y encabezados realmente usados, incluidos Authorization, X-Profile-ID, X-Profile-Unlock, X-Parental-Grant, X-Profile-Management, Content-Type y Range cuando aplique.
- Comprobar Content-Range/Accept-Ranges/Content-Type, redirecciones, TLS y certificados desde LG.
- CORS del API no arregla el de un CDN ajeno. Una fuente que solo funciona nativamente se marca como tal; una fuente obligatoria incompatible requiere entrega propia autorizada o corrección del origen. No añadir un proxy abierto de URLs.
- SSE usa fetch con bearer y lector de stream; reconecta con espera progresiva, invalida consultas y se cierra al suspender/cambiar cuenta. Si el runtime no soporta esa lectura, fallback temporal de refresco cada 30 s únicamente en foreground.

### 3.4 Foco, navegación y ciclo de vida

`focus/` mantiene regiones y vecinos explícitos para cabecera, carruseles y diálogos. Cada elemento tiene ID estable. Se recuerda tarjeta/fila al volver; un modal retiene foco y lo devuelve al cerrar. Las respuestas HTTP antiguas no pueden mover el foco del perfil nuevo.

Soportar D-pad y puntero/rueda del Magic Remote mediante las mismas acciones. Las flechas cambian a navegación por foco; el puntero no dispara dos veces una selección. LG requiere soporte de navegación de cinco vías. [LG: Magic Remote](https://webostv.developer.lge.com/develop/guides/magic-remote).

Elegir una sola política de Back: `disableBackHistoryAPI: true`, pila interna de rutas/capas y código 461 normalizado. Orden: teclado o modal → opciones/scrub/controles según estado → ruta previa → salida de plataforma en raíz. No hacer simultáneamente `history.back()` y Back manual. [LG: Back](https://webostv.developer.lge.com/develop/guides/back-button).

En hidden/suspensión: pausar, guardar progreso acotado, finalizar publicidad, detener previews/SSE y liberar lease si es posible. Los timers pueden detenerse y el proceso puede terminar: la liberación final depende también del TTL del servidor. Al volver, comprobar token, permisos y lease antes de reanudar. [LG: ciclo de vida](https://webostv.developer.lge.com/develop/getting-started/app-lifecycle).

### 3.5 Almacenamiento

Access token en memoria y refresh token mediante un único adaptador persistente con rotación atómica del registro. Verificar comportamiento al cerrar/reabrir/actualizar el paquete LG. IndexedDB es el candidato inicial para el registro; no afirmar equivalencia con Android Keystore ni cifrar con una clave incorporada al JavaScript.

PIN, contraseña y grants temporales no se persisten. Mi lista y preferencias se guardan con clave cuenta/perfil/tipo/id. Los tickets de video y URLs con credenciales no se guardan en favoritos, snapshots ni logs. Logout invalida sesión y cachés privadas, y conserva solo preferencias no sensibles según la política de cuenta elegida.

## 4. Mapa propuesto de archivos

Todos los archivos `webos/` son nuevos. Los módulos de features agrupan UI y reglas relacionadas; las carpetas compartidas solo contienen responsabilidades usadas por más de una pantalla.

```text
webos/
  package.json, package-lock.json, tsconfig.json, vite.config.ts
  vitest.config.ts, playwright.config.ts, index.html, .env.example
  public/appinfo.json, public/icon.png, public/largeIcon.png
  public/assets/logo.png, public/fonts/, public/webOSTVjs/
  scripts/package.mjs, scripts/check-bundle.mjs
  src/main.tsx
  src/app/App.tsx, routes.ts, navigation.ts, config.ts
  src/platform/webos.ts, lifecycle.ts, capabilities.ts, storage.ts
  src/api/http.ts, contracts.ts, auth.ts, profiles.ts, catalog.ts
  src/api/playbacks.ts, progress.ts, events.ts, ads.ts, audience.ts
  src/auth/session.ts, refresh.ts, grants.ts
  src/focus/keys.ts, FocusProvider.tsx, useFocusable.ts, focusMemory.ts
  src/ui/TvButton.tsx, TvDialog.tsx, TvInput.tsx, PosterCard.tsx
  src/ui/ContentRail.tsx, Feedback.tsx
  src/styles/tokens.css, typography.css, layout.css, motion.css
  src/features/login/LoginScreen.tsx, loginState.ts
  src/features/profiles/ProfilesScreen.tsx, ProfileManagementScreen.tsx
  src/features/profiles/ProfilePinDialog.tsx, AdultPinDialog.tsx
  src/features/account/AccountScreen.tsx
  src/features/home/HomeScreen.tsx, TopNavigation.tsx, Hero.tsx
  src/features/home/TopTenRail.tsx, ContinueWatchingRail.tsx
  src/features/catalog/MovieDetailScreen.tsx, catalogStore.ts
  src/features/search/SearchScreen.tsx, searchState.ts
  src/features/favorites/MyListScreen.tsx, favoritesStore.ts
  src/features/series/SeriesScreen.tsx, EpisodeRail.tsx
  src/features/channels/ChannelsScreen.tsx, ChannelCard.tsx
  src/features/preview/PreviewHost.tsx, previewPolicy.ts
  src/features/trailer/TrailerScreen.tsx, trailerState.ts
  src/player/types.ts, VideoHost.tsx, coordinator.ts, session.ts
  src/player/nativeEngine.ts, hlsEngine.ts, enginePolicy.ts
  src/player/PlayerScreen.tsx, Controls.tsx, Options.tsx, Tracks.tsx
  src/player/controlState.ts, markers.ts, progress.ts, lifecycle.ts
  src/player/ScrubPreview.tsx, previewManifest.ts, NextEpisode.tsx
  src/player/ExitDetails.tsx, trackPreferences.ts
  src/advertising/Banner.tsx, delivery.ts, visibility.ts, outbox.ts
  src/audience/playbackSignals.ts, navigationSignals.ts
  tests/fixtures/, tests/unit/, tests/contracts/, tests/e2e/, tests/visual/
docs/verification/lg-webos/
  reference-manifest.json, parity-matrix.md, media-matrix.md
  android-reference/, lg-results/, release-checklist.md
docs/cliente-lg-webos.md
```

`src/player/dashEngine.ts` se añade solo si la tarea 5 confirma esa salida. No crear SDK compartido, monorepo adicional o librería multiplataforma antes de que exista un segundo consumidor web con necesidades demostradas.

## 5. Contratos internos que fijan las fronteras

Son contratos propuestos para LG, no endpoints que ya existan. Los DTO HTTP se contrastan con backend y Android en la tarea 4.

```ts
// webos/src/player/types.ts
export type ContentRef = {
  type: 'MOVIE' | 'EPISODE' | 'CHANNEL';
  id: string;
};
export type MediaOwner = 'preview' | 'trailer' | 'playback';
export type EngineKind = 'native' | 'hls-mse' | 'dash-mse';
export type PlayerStatus =
  | 'idle' | 'authorizing' | 'loading' | 'playing'
  | 'paused' | 'buffering' | 'ended' | 'error';
export interface MediaSourceSpec {
  url: string;
  protocol: 'MP4' | 'HLS' | 'DASH';
  live: boolean;
  startSeconds: number;
}
export interface EngineCapabilities {
  seek: boolean;
  audioSelection: boolean;
  subtitleSelection: boolean;
  playbackRates: number[];
}
export interface MediaTrack {
  id: string;
  kind: 'audio' | 'subtitle';
  label: string;
  language?: string;
  selected: boolean;
}
export interface PlayerSnapshot {
  status: PlayerStatus;
  positionSeconds: number;
  durationSeconds: number | null;
  capabilities: EngineCapabilities;
  tracks: MediaTrack[];
  errorCode?: string;
}
export interface PlaybackEngine {
  load(video: HTMLVideoElement, source: MediaSourceSpec): Promise<void>;
  play(): Promise<void>;
  pause(): void;
  seek(seconds: number): void;
  setRate(rate: number): boolean;
  selectTrack(kind: MediaTrack['kind'], id: string | null): Promise<void>;
  snapshot(): PlayerSnapshot;
  subscribe(listener: (state: PlayerSnapshot) => void): () => void;
  destroy(): void;
}
```

`destroy()` es idempotente; cancela cargas/listeners y libera MediaSource. El engine no solicita tokens ni leases. `player/session.ts` coordina autorización HTTP y engine; `player/coordinator.ts` decide qué superficie puede reproducir. La UI consume snapshots, no internals de hls.js.

```ts
// webos/src/focus/keys.ts
export type TvAction =
  | 'up' | 'down' | 'left' | 'right' | 'select' | 'back'
  | 'play' | 'pause' | 'stop' | 'forward' | 'rewind';

export function actionForKeyCode(code: number): TvAction | null {
  const actions: Record<number, TvAction> = {
    37: 'left', 38: 'up', 39: 'right', 40: 'down',
    13: 'select', 461: 'back', 415: 'play', 19: 'pause',
    413: 'stop', 417: 'forward', 412: 'rewind',
  };
  return actions[code] ?? null;
}
```

El navegador de desarrollo puede mapear Escape a Back por separado. No interceptar volumen/Home ni romper edición de texto. La misma normalización se usa en tests, navegación y player.

## 6. Plan de ejecución

Cada tarea termina con un cambio revisable y pruebas específicas. Crear commits por entrega solamente durante la implementación, con staging explícito. Primero ejecutar las pruebas nuevas para observar el fallo esperado, después implementar y repetir las relacionadas; no ejecutar toda la infraestructura para un cambio meramente documental.

### Tarea 1 — Congelar la referencia visual y funcional

**Crear:** `docs/verification/lg-webos/reference-manifest.json`, `parity-matrix.md`, `android-reference/`.

**Leer:** `app/src/main/java/com/tecnocable/go/presentation/`, `app/src/main/java/com/tecnocable/go/data/remote/`, `docs/superpowers/plans/2026-10-04-cliente-mi-lista-cabecera-y-diseno.md`.

**Entrada:** árbol de trabajo Android y cuenta QA. **Salida:** conjunto reproducible de pantallas, acciones y respuestas, con hash de APK y archivos relevantes.

- [ ] Registrar commit y diff de referencia, flavor, API de QA, versión del APK, densidad Android, viewport y escala de fuente. Si la app instalada es antigua, construir el estado actual en el dispositivo de referencia antes de capturar.
- [ ] Capturar login QR/manual/error, perfiles, gestión/PIN, cuenta, home, películas, serie/episodios, canales, búsqueda, lista vacía/poblada, player VOD/live, scrub, pistas, siguiente episodio, salida y publicidad.
- [ ] Registrar foco inicial, tecla/acción y foco destino de cada recorrido. Incluir modal abierto/cerrado, error y contenido retirado.
- [ ] Exportar fixtures sanitizados del contrato, sin credenciales, tickets reales ni datos personales. Usar contenido sintético/controlado para video y anuncios.
- [ ] Completar matriz `pantalla → fuente Android → captura → recorrido → prueba LG → estado`. Estados permitidos: `not-started`, `in-progress`, `pass`, `blocked`, `approved-exception`.

**Validación:** cada fila de la matriz de paridad tiene evidencia o bloqueo identificado; cero pantallas omitidas por parecer secundarias. La captura antigua por sí sola no satisface el gate.

**Entrega:** referencia versionada. Commit sugerido: `docs(webos): capture Android parity baseline`.

### Tarea 2 — Proyecto base y primer paquete instalable

**Crear:** `webos/package.json`, `package-lock.json`, `tsconfig.json`, `vite.config.ts`, `index.html`, `src/main.tsx`, `src/app/App.tsx`, `src/app/config.ts`, `public/appinfo.json`, `scripts/package.mjs`, `scripts/check-bundle.mjs`, configuraciones de tests.

**Entrada:** objetivo provisional Chromium 79 y referencia. **Salida:** paquete LG autónomo con pantalla de marca y diagnóstico de capacidades separado del producto.

- [ ] Resolver versiones compatibles de dependencias y documentar Node de build. Separar entorno Node del motor Chromium del televisor.
- [ ] Configurar TypeScript estricto, rutas relativas, base `./`, objetivo de JS/CSS y entrada webOS. Eliminar llamadas a APIs modernas sin soporte o agregar una adaptación acotada.
- [ ] Incorporar metadata LG y recursos con tamaños válidos, derivados de la marca existente.

```json
{
  "id": "com.tecnocable.go.webos",
  "version": "0.1.0",
  "vendor": "Tecnocable",
  "type": "web",
  "main": "index.html",
  "title": "Tecnocable GO",
  "icon": "icon.png",
  "largeIcon": "largeIcon.png",
  "resolution": "1920x1080",
  "disableBackHistoryAPI": true
}
```

- [ ] Definir scripts `typecheck` (`tsc --noEmit`), `build` (`tsc --noEmit && vite build`), `test` (`vitest run`), `test:e2e` (`playwright test`), `test:visual` (`playwright test tests/visual`), `check:bundle` (`node scripts/check-bundle.mjs`) y `package:webos` (`node scripts/package.mjs`).
- [ ] `check-bundle` comprueba que main/icon existen, rutas locales se resuelven y no hay URLs de desarrollo/credenciales incrustadas. `package.mjs` llama a `ares-package` sobre dist y falla si el build no existe.
- [ ] Probar carga del build bajo el esquema del paquete, incluyendo fuentes, chunks y workers, antes de fijar lazy loading.

**Comandos previstos:**

```sh
npm --prefix webos ci
npm --prefix webos run typecheck
npm --prefix webos run build
npm --prefix webos run check:bundle
npm --prefix webos run package:webos
ares-setup-device --list
```

**Gate:** `.ipk` instalado arranca sin Vite, sin pantalla en blanco ni errores de sintaxis/imports. La prueba de Chromium moderno no reemplaza este gate. Metadata basada en [LG: appinfo.json](https://webostv.developer.lge.com/develop/references/appinfo-json).

Commit sugerido: `feat(webos): bootstrap packaged TV client`.

### Tarea 3 — Tokens y componentes visuales fieles a Android

**Crear:** `webos/src/styles/tokens.css`, `typography.css`, `layout.css`, `motion.css`; `src/ui/TvButton.tsx`, `TvDialog.tsx`, `TvInput.tsx`, `PosterCard.tsx`, `ContentRail.tsx`, `Feedback.tsx`; `public/assets/logo.png`, fuentes locales; `tests/visual/components.spec.ts`.

**Entrada:** capturas y medidas de tarea 1. **Salida:** piezas React con geometría y estados reutilizables.

- [ ] Convertir la paleta exacta; conservar opacidades, radios y jerarquía. Ejemplo inicial extraído de `Color.kt`:

```css
:root {
  --background: #03070f;
  --surface: #0a1320;
  --surface-raised: #10243b;
  --primary: #06b6d4;
  --focus: #22d3ee;
  --text-primary: #f8fafc;
  --text-secondary: #cbd5e1;
  --text-muted: #94a3b8;
  --error: #ef4444;
}
```

- [ ] Calibrar dp/sp a unidades CSS a partir de densidad y captura, no con regla fija `1dp = 1px`. Medir cabecera, bordes de foco, hero, tarjetas y líneas de texto normalizados al viewport.
- [ ] Identificar la tipografía efectiva SansSerif del Android de referencia y distribuir una fuente compatible con licencia, para no depender de la sans por defecto de LG.
- [ ] Implementar estados resting/selected/focused/disabled/loading/error; selección y foco deben seguir siendo estados distintos.
- [ ] Copiar recursos existentes; convertir vectores si hace falta y registrar origen. No generar una marca distinta.
- [ ] Separar el escalado de UI y la superficie de video; preservar zonas seguras y evitar clipping del foco.

**Prueba visual base:**

```ts
import { test, expect } from '@playwright/test';
test('componentes a escala de referencia', async ({ page }) => {
  await page.goto('/?qa=components');
  await page.getByRole('button', { name: 'Reproducir' }).focus();
  await expect(page).toHaveScreenshot('components-focused.png', {
    animations: 'disabled',
  });
});
```

La ruta QA solo existe en build de pruebas. Comparar contra Android por superposición de geometría, además del snapshot web. No regenerar goldens para ocultar desviaciones.

**Gate:** componentes aprobados con mismo contenido y foco a 1080p/720p; texto sin cortes. Commit: `feat(webos): port Android visual primitives`.

### Tarea 4 — Contratos API, QR LG y acceso cross-origin

**Crear:** `webos/src/api/http.ts`, `contracts.ts`, `auth.ts`, `profiles.ts`, `catalog.ts`, `playbacks.ts`, `progress.ts`, `ads.ts`, `audience.ts`; `webos/tests/contracts/api.test.ts`; `backend/internal/platform/httpapi/cors.go`, `cors_test.go` si las pruebas confirman la necesidad.

**Modificar:** `backend/internal/auth/adapters/http/device_handler.go`, `device_handler_test.go`, `backend/api/openapi.yaml`, `backend/api/openapi_test.go`, `backend/internal/platform/config/config.go`, `backend/cmd/api/main.go`, `deploy/compose.yaml` al configurar CORS. Verificar los nombres existentes antes de editar.

**Entrada:** DTO/rutas actuales. **Salida:** `apiRequest<T>(path, options): Promise<T>` con validación de respuestas, códigos de error y contexto de sesión/perfil; plataforma `WEBOS_TV` reconocida sin romper Android.

- [ ] Contrastar `TvDtos.kt`, `TecnocableGoTvApi.kt`, `PlaybackSignalsApi.kt` y handlers con OpenAPI. Cubrir campos opcionales, 204, subtítulos, presentación, siguiente episodio, grants y estados de preparación.
- [ ] Añadir caso de QR `WEBOS_TV → 201`, conservar `ANDROID_TV → 201` y plataforma desconocida `→ 400`; verificar conservación de plataforma en el store.
- [ ] Encapsular allowlist en el handler:

```go
func supportedDevicePlatform(platform string) bool {
    return platform == "ANDROID_TV" || platform == "WEBOS_TV"
}
```

- [ ] Medir origen del paquete y comprobar OPTIONS/login/catálogo/SSE/media. Configurar CORS en una sola capa; no duplicar encabezados en nginx y Go.
- [ ] Probar allowlist, origen no permitido, solicitudes sin Origin de Android, autorización bearer y exposición de Content-Range. Excluir endpoints administrativos de la política LG.
- [ ] Separar transportes API y media: Authorization del cliente nunca se adjunta automáticamente a cualquier URL de un CDN.

**Comandos:** `go -C backend test ./internal/auth/adapters/http ./internal/platform/httpapi ./api`; `npm --prefix webos test -- tests/contracts/api.test.ts`.

**Gate:** login/catálogo funcionan desde paquete real y la batería Android conserva contratos. Commit: `feat(api): support webOS client contracts`.

### Tarea 5 — Prueba temprana del player en LG

**Crear:** `webos/src/player/types.ts`, `nativeEngine.ts`, `hlsEngine.ts`, `enginePolicy.ts`, `coordinator.ts`, `VideoHost.tsx`; `src/platform/capabilities.ts`; `tests/unit/enginePolicy.test.ts`, `tests/e2e/media-probe.spec.ts`; `docs/verification/lg-webos/media-matrix.md`.

**Entrada:** fuentes QA entregadas por el API y contratos de la sección 5. **Salida:** elección de motor demostrada por versión/modelo y reproducción simple real.

- [ ] Preparar MP4 H.264/AAC con Range, HLS VOD multivariante y HLS live. Añadir audio alternativo y subtítulos. Incluir respuesta 403, segmento 404, CORS denegado y desconexión.
- [ ] Implementar MP4 nativo y HLS/MSE detrás de `PlaybackEngine`. Probar `Hls.isSupported`, `canPlayType` y `MediaSource.isTypeSupported`, sin confundir capacidad declarada con reproducción aprobada.
- [ ] Verificar si el backend entrega DASH directo. Si sí, reconciliar OpenAPI y crear `dashEngine.ts`; si solo entrega MP4 preparado, documentar ese recorrido y probarlo.
- [ ] Ensayar HLS nativo. Registrar por motor pistas, subtítulos, seek, ABR, primer frame, audio, TLS y CORS.
- [ ] La selección usa protocolo, capacidades y matriz certificada. No intentar fallback ante autorización denegada. Un fallback por error de decoder debe destruir el motor anterior y tiene un solo intento por carga.
- [ ] Medir 10 arranques y 10 saltos por fixture en TV; confirmar visualmente imagen y audio. Registrar modelo, firmware, fecha y engine, nunca ticket.
- [ ] Medir 30 cambios preview→playback y 30 cambios de fuente. Máximo un propietario/decoder activo; ninguna promesa antigua puede arrancar una fuente después de cancelación.

**Casos mínimos de enginePolicy:** MP4 soportado→native; HLS/MSE certificado→hls-mse; HLS sin MSE/nativo certificado→native; ninguno→error explícito; DASH sin adaptador→unsupported; 403→sin fallback.

**Gate:** MP4, HLS VOD y live reproducen imagen/audio en LG objetivo. Si falla una fuente requerida, resolver el recorrido de entrega antes de construir todas las pantallas. Commit: `feat(webos): certify initial media engines`.

### Tarea 6 — Control remoto, foco y rutas

**Crear:** `webos/src/focus/keys.ts`, `FocusProvider.tsx`, `useFocusable.ts`, `focusMemory.ts`; `src/app/routes.ts`, `navigation.ts`; `src/platform/webos.ts`; `tests/unit/keys.test.ts`, `tests/e2e/navigation.spec.ts`.

**Entrada:** TvAction y componentes UI. **Salida:** `useFocusable({ id, region, neighbors })` devuelve ref y focused; navegación guarda ruta, parámetros y foco de retorno.

- [ ] Implementar la normalización de teclas de la sección 5 y una pila de rutas equivalente a `AppRoute.kt`: splash, login, profiles, profile-management, home/tab, account, search/type, series/id, detail/id, trailer/type/id, player/type/id.
- [ ] Guardar foco con IDs estables y tipo de perfil; restaurarlo después de detalle/player. Si se retira una tarjeta, seleccionar vecina válida o acción del estado vacío.
- [ ] Dar a cada modal una región exclusiva. No montar listeners globales por tarjeta.
- [ ] Conectar puntero/rueda a las mismas acciones; usar el nodo DOM realmente enfocado y evitar doble activación keydown+click.
- [ ] Aplicar Back manual y `webOS.platformBack()` exclusivamente al llegar a raíz. Integrar teclado sin capturar flechas destinadas a edición.

```ts
import { describe, it, expect } from 'vitest';
import { actionForKeyCode } from '../../src/focus/keys';
describe('control LG', () => {
  it('normaliza Back y no captura volumen', () => {
    expect(actionForKeyCode(461)).toBe('back');
    expect(actionForKeyCode(447)).toBeNull();
  });
});
```

**Gate:** recorrer cabecera→carrusel→detalle→Back con solo mando devuelve al mismo título; modal, rueda e input no pierden foco. Commit: `feat(webos): add remote navigation and focus restoration`.

### Tarea 7 — Login y sesión persistente

**Crear:** `webos/src/features/login/LoginScreen.tsx`, `loginState.ts`; `src/auth/session.ts`, `refresh.ts`, `grants.ts`; `src/platform/storage.ts`; `tests/unit/refresh.test.ts`, `tests/e2e/login.spec.ts`.

**Entrada:** auth API y storage. **Salida:** sesión observable, principal de cuenta y refresh coordinado; UI fiel a Android.

- [ ] Implementar QR con `WEBOS_TV`, intervalo y expiración del servidor; tratar 428 como pendiente, 410 como vencido, 409 como consumido y 429 según espera del servidor. Cancelar polling al salir.
- [ ] Replicar formulario DNI/contraseña y feedback. No persistir valores de contraseña ni códigos de autorización vencidos.
- [ ] Ante 401, coordinar una sola renovación concurrente; reemplazar refresh anterior de forma atómica y repetir como máximo una vez la solicitud elegible.
- [ ] No reintentar ciegamente una mutación cuyo resultado es incierto por timeout. Para crear playback, evitar doble lease y usar la política de la tarea 11.
- [ ] En renovación inválida: limpiar sesión y grants, volver a login con motivo. Un fallo transitorio conserva sesión y muestra recuperación de red.
- [ ] Al cambiar cuenta: cancelar solicitudes viejas, player, SSE y anuncios; descartar respuestas de la generación anterior.
- [ ] Probar cerrar/abrir app, reiniciar televisor, interrupción durante rotación y fallo/cuota de almacenamiento.

**Casos medibles:** 8 solicitudes con 401 producen 1 refresh; QR vencido no sigue sondeando; logout impide publicar respuestas atrasadas; reinicio conserva refresh válido pero ningún PIN/grant.

**Gate:** usuario llega a perfiles por QR y por formulario en LG; sesión se recupera sin compartir secretos con logs. Commit: `feat(webos): implement login and session lifecycle`.

### Tarea 8 — Perfiles, PIN y cuenta

**Crear:** `webos/src/features/profiles/ProfilesScreen.tsx`, `ProfileManagementScreen.tsx`, `ProfilePinDialog.tsx`, `AdultPinDialog.tsx`; `src/features/account/AccountScreen.tsx`; `tests/e2e/profiles.spec.ts`.

**Entrada:** sesión, templates, APIs de gestión/unlock/parental. **Salida:** perfil activo validado y grants en memoria correctamente separados.

- [ ] Replicar tarjetas, avatar, nombres, principal y tipos; respetar restricciones y plantillas que devuelve el backend.
- [ ] Implementar crear/editar, activar/desactivar y PIN solamente donde las acciones actuales de Android/API lo permitan; no inventar un DELETE de perfil inexistente.
- [ ] Mantener tres pruebas distintas: entrada al perfil, acceso adulto y gestión. Enviar cada una en su encabezado correspondiente y respetar expiración/revocación.
- [ ] Replicar generación/recuperación adulta conforme a los endpoints vigentes; no leer ni generar PIN en el cliente por cuenta propia.
- [ ] Implementar pantalla Cuenta con datos del servicio/plan y cierre de sesión. Evitar mensajes de éxito si la operación del servidor falla.
- [ ] Al cambiar perfil borrar caché visual privada y selección anterior; cancelar previews y revocar acceso según el flujo Android.

**Pruebas:** PIN incorrecto no entra; PIN de entrada no sirve como permiso adulto; error 429 respeta espera; perfil infantil nunca recibe ficha adulta de caché; Back cierra modal y devuelve foco; cancelar edición no cambia perfil.

**Gate:** mismo recorrido completo de Android con cuenta QA. Commit: `feat(webos): port profiles parental controls and account`.

### Tarea 9 — Inicio, películas, búsqueda, Mi lista y SSE

**Crear:** `webos/src/features/home/HomeScreen.tsx`, `TopNavigation.tsx`, `Hero.tsx`, `TopTenRail.tsx`, `ContinueWatchingRail.tsx`; `src/features/catalog/MovieDetailScreen.tsx`, `catalogStore.ts`; `src/features/search/SearchScreen.tsx`, `searchState.ts`; `src/features/favorites/MyListScreen.tsx`, `favoritesStore.ts`; `src/api/events.ts`; `tests/e2e/catalog.spec.ts`, `tests/e2e/favorites.spec.ts`, `tests/unit/events.test.ts`.

**Entrada:** perfil, catálogo, progreso y tokens UI. **Salida:** navegación completa de catálogo y favoritos locales tipados.

- [ ] Reproducir cabecera y todas sus pestañas, hero, top, carruseles y continuar viendo. Separar contenido seleccionado de contenido enfocado.
- [ ] Portar ficha y acciones visibles de película. Crear estados inicial/vacío/fallo/recarga siguiendo referencia.
- [ ] Implementar búsqueda por sección, texto, género y cursor. Cancelar búsqueda anterior y descartar resultados si cambia consulta/perfil. Mantener foco al anexar páginas.
- [ ] Persistir favoritos `(cuenta, perfil, tipo, id)` y resolver únicamente catálogo autorizado. Una serie sin episodio reproducible puede guardarse; no cambiar serie por ID de episodio.
- [ ] Al quitar último favorito, enfocar Explorar. Si falla storage, restaurar estado y mostrar error; no anunciar guardado exitoso.
- [ ] SSE autentica por header, procesa mensajes divididos entre chunks/CRLF, ignora comentarios y agrupa invalidaciones. Reconnect no duplicará listeners ni hará refresh continuo del player.
- [ ] Cambio desde admin en QA invalida imágenes/datos afectados sin reiniciar la app ni desplazar la selección.

**Pruebas:** guardar serie sin primer episodio; persistir tras reinicio; no compartir lista entre perfiles; búsqueda lenta antigua no pisa la nueva; actualización SSE fragmentada produce una invalidación; pérdida SSE no bloquea reproducción.

**Gate:** paridad visual de home/ficha/search/lista y actualización real desde admin de QA. Commit: `feat(webos): port catalog search and local favorites`.

### Tarea 10 — Series, episodios y canales

**Crear:** `webos/src/features/series/SeriesScreen.tsx`, `EpisodeRail.tsx`; `src/features/channels/ChannelsScreen.tsx`, `ChannelCard.tsx`; `tests/e2e/series.spec.ts`, `tests/e2e/channels.spec.ts`.

**Entrada:** catálogo autorizado y navegación. **Salida:** ContentRef correcto para reproducir y contexto de retorno estable.

- [ ] Portar ficha de serie, metadatos, temporadas, estado visto/progreso y episodios. Foco inicial coherente con continuar viendo, sin sustituir número de episodio por posición en lista.
- [ ] Deshabilitar reproducción de episodio sin `playable`; conservar la ficha y sus demás acciones autorizadas.
- [ ] Portar categorías y tarjetas de canal, actualización de artwork y variantes bloqueadas. No resolver arte adulto a partir de caché de otro perfil.
- [ ] Pasar al player ID real y tipo `EPISODE`/`CHANNEL`; obtener siguiente episodio del API en vez de sumar 1.
- [ ] Guardar contexto de temporada/fila/foco antes de navegar al reproductor.

**Pruebas:** cambio T1→T2, episodio faltante, siguiente en otra temporada, serie sin episodios, canal retirado mientras tiene foco, autorización adulta expirada y regreso al mismo episodio.

**Gate:** selección y recorrido completos con mando; selección equivocada de fuente/episodio bloquea entrega. Commit: `feat(webos): port series episodes and live catalog`.

### Tarea 11 — Autorización y reproducción de extremo a extremo

**Crear:** `webos/src/player/session.ts`, `PlayerScreen.tsx`, `progress.ts`; `tests/unit/playbackSession.test.ts`, `tests/e2e/playback.spec.ts`.

**Entrada:** ContentRef, perfil, engine y APIs. **Salida:** sesión de reproducción única que respeta leases y permisos.

- [ ] Recorrido: detalle autorizado → progreso permitido → `POST /v1/playbacks` → cargar URL recibida → reproducir → heartbeat con intervalo del servidor → guardar progreso → release.
- [ ] Mantener una generación por apertura. Si llega una autorización después de salir, liberar su lease inmediatamente y no cargar video.
- [ ] Heartbeat no depende del re-render ni de los controles. 401 renueva sesión; 403 parental/unlock presenta el flujo correcto; 404 lease perdido exige reautorización antes de continuar; 409 concurrent streams muestra límite sin tormenta de reintentos.
- [ ] Guardar progreso en segundos cada 10 s, en pausa/salida y antes de cambiar episodio; tomar duración válida del medio, no asumir que runtime de ficha coincide. Tratar directo sin duración como directo.
- [ ] Replicar regla Android de reanudación, incluido umbral actual de 30 s y manejo de final/completado; verificarla contra código de referencia. Esperar metadata/seekable antes de aplicar posición y limitarla a rango válido.
- [ ] Mantener video montado en pausa/scrub; diferenciar carga inicial de buffering posterior. Reintentos de red acotados; no crear nuevo playback por cada seek.
- [ ] Expiración de URL firmada: una reautorización coordinada, release del lease anterior, recuperación de posición y retorno a error si vuelve a fallar.
- [ ] Liberar con timeout acotado y aceptar 404 como ya liberado. Ante terminación abrupta confiar en TTL sin prometer ejecución de unload.

**Pruebas:** una apertura crea un lease; 20 seeks no crean ninguno extra; salida temprana libera autorización tardía; cambio rápido de episodio nunca reproduce el anterior; respuesta Range permite seek fuera de buffer; 403 de fuente no deriva a URL alternativa sin permiso.

**Gate:** login→perfil→video→pausa→seek→salida→reanudar funciona en LG con cuenta/API QA. Este es el primer hito funcional completo. Commit: `feat(webos): integrate authorized playback and progress`.

### Tarea 12 — Controles completos y paridad del player

**Crear:** `webos/src/player/Controls.tsx`, `Options.tsx`, `Tracks.tsx`, `controlState.ts`, `markers.ts`, `ScrubPreview.tsx`, `previewManifest.ts`, `NextEpisode.tsx`, `ExitDetails.tsx`, `trackPreferences.ts`; `tests/unit/controlState.test.ts`, `tests/unit/markers.test.ts`, `tests/unit/previewManifest.test.ts`, `tests/e2e/player-controls.spec.ts`, `tests/visual/player.spec.ts`.

**Entrada:** PlayerSnapshot y metadatos autorizados. **Salida:** misma UI y máquina de interacción de `PlayerControlState.kt`, con capacidades LG verificadas.

- [ ] Portar estados PLAYBACK/SCRUBBING/OPTIONS/SETTINGS/EXIT_DETAILS y sus decisiones Back/OK. Mantener transporte multimedia y navegación de botones separados.
- [ ] Scrub en segundos: paso 10, tras 1 s de hold paso 30, tras 3 s paso 60; continuidad de pulsación ≤350 ms. Cancelar devuelve origen, confirmar ejecuta un seek y conserva pausa/reproducción previa.
- [ ] Portar autocierre de controles y confirmación de scrub con los tiempos medidos en la referencia, no asumir que coinciden todos los planes históricos.
- [ ] Buffering posterior al primer frame: indicador discreto después de 700 ms; no pantalla de preparación al pausar. Directo oculta progreso/scrub VOD igual que Android.
- [ ] Parsear WebVTT de previews y `xywh`; resolver rutas relativas, validar límites de sprite y cachear de forma acotada. Si falla VTT, el seek sigue funcionando.
- [ ] Portar intro/créditos/siguiente: intro válida entre inicio incluido y fin excluido; siguiente al entrar a créditos o a 8 s del final cuando exista. Los marcadores inválidos no saltan.
- [ ] Implementar pistas de hls.js/dash.js o del motor nativo si las expone. WebVTT externo necesita CORS; si el formato recibido no es soportado, definir conversión autorizada en origen y probarla.
- [ ] Preferencias de idioma y subtítulos por perfil; no asumir que índices de pistas son estables entre episodios. Pista inexistente usa default/forced según contrato.
- [ ] Aspecto inicialmente contain, con opciones equivalentes certificadas. No estirar ni recortar el video por defecto. Badges HDR/resolución se presentan como metadatos de fuente, no como prueba de salida física.
- [ ] Portar salida con detalles, carrusel de episodios/similares y retorno al catálogo conservando contexto. Velocidad solo activa para valores realmente certificados.

**Ejemplo de prueba de frontera:**

```ts
import { it, expect } from 'vitest';
import { scrubStepForHold } from '../../src/player/controlState';
it('mantiene la aceleración del mando Android', () => {
  expect([0, 999, 1000, 2999, 3000].map(scrubStepForHold))
    .toEqual([10, 10, 30, 30, 60]);
});
```

Contrato: `scrubStepForHold(elapsedMs: number): number` devuelve segundos. No mezclar ms del DOM/timers con segundos del API/video.

**Gate:** matriz de controles pasa en VOD/episodio/live; audio/subtítulo se perciben realmente al seleccionarlos. Commit: `feat(webos): complete TV player controls and overlays`.

### Tarea 13 — Previews y tráilers sin competir con reproducción

**Crear:** `webos/src/features/preview/PreviewHost.tsx`, `previewPolicy.ts`; `src/features/trailer/TrailerScreen.tsx`, `trailerState.ts`; `tests/unit/previewPolicy.test.ts`, `tests/e2e/previews.spec.ts`.

**Entrada:** foco, trailer_preview_url, trailer_url y política Android. **Salida:** preview silenciado o poster, con un solo propietario de media.

- [ ] Leer prioridad exacta de clip directo y tráiler del cliente de referencia. Portar delay de foco y cancelación; detalle no inicia preview automático si la política actual Android lo prohíbe.
- [ ] Un único coordinador para hero, canal, tráiler y player. Cambio rápido de foco cancela cargas pendientes, incluso si todavía no han respondido.
- [ ] Preview silenciado; al abrir contenido principal liberar preview antes de autorizar/cargar. Salir de la app libera ambos recursos.
- [ ] YouTube no se descarga ni se convierte en URL de video. Probar embed oficial y su control de foco/origen en paquete LG; no asumir que el workaround del emulador Android aplica.
- [ ] Si YouTube es requisito de paridad y el embed no funciona en LG, registrar bloqueo y resolver con clip propio autorizado o alternativa aceptada. No marcar completado simplemente ocultando todos los tráilers.
- [ ] Telemetría de tráiler con secuencias y errores; un evento START no certifica que haya imagen.

**Pruebas:** 50 cambios de foco dejan 0 previews antiguos; autoplay rechazado conserva poster; entrada a playback deja un solo engine; salir de iframe devuelve foco; clip fallido no bloquea ficha ni película.

**Gate:** preview/tráiler verificados visualmente, sin audio fantasma ni pérdida del mando. Commit: `feat(webos): add coordinated previews and trailers`.

### Tarea 14 — Publicidad y audiencia equivalentes

**Crear:** `webos/src/advertising/Banner.tsx`, `delivery.ts`, `visibility.ts`, `outbox.ts`; `src/audience/playbackSignals.ts`, `navigationSignals.ts`; `tests/unit/adVisibility.test.ts`, `tests/unit/audienceSignals.test.ts`, `tests/e2e/advertising.spec.ts`.

**Leer:** `backend/api/audience-advertising.md`, `app/src/main/java/com/tecnocable/go/presentation/advertising/`, `app/src/main/java/com/tecnocable/go/data/remote/tv/PlaybackSignalsApi.kt`.

**Entrada:** lease, perfil, estado real de video, foreground y oportunidades del backend. **Salida:** señales ordenadas y anuncios visibles equivalentes a Android.

- [ ] Portar contexto de navegación y playback; secuencias monotónicas por sesión. Seek de 10 minutos no suma 10 minutos vistos.
- [ ] Flujo de anuncio: oportunidad→autorizar→cargar imagen→visibilidad→confirmar→finalizar. No usar el reloj local como autoridad de caducidad; anclar al server_time y tiempo monotónico con margen de RTT.
- [ ] Confirmar solo ≥50% de superficie visible durante ≥2 s continuos y playback válido sin controles/oclusiones. Hidden, pausa, buffering, modal o imagen fallida interrumpen el tramo.
- [ ] Mantener visible heartbeat y orden de confirm/finish. Cola acotada separada por cuenta/perfil; no reenviar operaciones viejas con otra cuenta.
- [ ] Replicar posición/height_fraction/recorte, transparencia, GIF y duración. No tapar subtítulos/controles ni robar foco. Fallo de anuncio nunca detiene media.
- [ ] Probar vencimiento entre autorización y carga, suspensión durante banner y respuesta incierta/reintento. No duplicar impresiones ni reiniciar animación por re-render.

**Casos de prueba de visibilidad:** 1999 ms→no confirmar; 2000 ms a 0.5 con playback activo→elegible; 0.49→no; hidden/paused/buffering→no; dos tramos de 1 s separados→no; servidor expira→finalizar sin confirmación tardía.

**Gate:** panel QA registra exposición una sola vez y consumo real; cuentas/campañas reales no se usan para pruebas. Commit: `feat(webos): integrate advertising and audience contracts`.

### Tarea 15 — Suspensión, memoria y errores recuperables

**Crear:** `webos/src/platform/lifecycle.ts`, `src/player/lifecycle.ts`; `tests/unit/lifecycle.test.ts`, `tests/e2e/recovery.spec.ts`; actualizar `media-matrix.md` con mediciones.

**Entrada:** sesión/player/ad coordinator y eventos de plataforma. **Salida:** transiciones consistentes foreground/hidden/relaunch.

- [ ] En hidden cancelar streams/timers no esenciales, pausar video, cerrar anuncio y guardar progreso. No esperar indefinidamente antes de liberar recursos.
- [ ] Al regresar restablecer API/perfil/lease y después ofrecer reanudación. No reutilizar un ticket solo porque la URL quedó en memoria.
- [ ] Suscripciones/listeners/observers tienen cleanup idempotente. Montaje doble de desarrollo no crea dos sesiones de red/media.
- [ ] Limitar imágenes/carruseles renderizados, tamaño de caché de sprites y back buffer de MSE según medición. Evitar React setState por cada frame; actualizar reloj visual solo al ritmo necesario.
- [ ] Probar ausencia de red al arrancar, pérdida durante live, caída API con CDN vivo, expiración del perfil, retorno tras 2 min/15 min y apagado abrupto.
- [ ] Registrar métricas sin URLs/tokens: arranque→interfaz útil, play→imagen/audio, seek→frame, rebuffers, cambios de engine, memoria y duración visible de anuncios.

**Objetivos QA propuestos, a medir con LAN/fixtures controlados:** foco p95 ≤100 ms, home caliente ≤2 s, inicio MP4/HLS p95 ≤5 s, seek dentro de buffer p95 ≤1 s. No atribuir al cliente la latencia de una fuente externa sin medirla.

**Estabilidad obligatoria:** 60 min VOD y 60 min live; 100 cambios de título; 50 entradas/salidas de pantallas; 10 suspensiones. Sin crash/audio residual ni crecimiento sostenido de engines/listeners/cachés; investigar memoria que no vuelve a estabilizarse tras ciclos equivalentes.

**Gate:** métricas y fallos registrados por modelo; ninguna mejora visual rompe reproducción ni mando. Commit: `perf(webos): stabilize lifecycle and media resources`.

### Tarea 16 — Paridad final, empaquetado y entrega

**Crear:** `docs/cliente-lg-webos.md`, `docs/verification/lg-webos/release-checklist.md`, `lg-results/`; `.github/workflows/webos.yml` si se adopta GitHub Actions para este repositorio. **Modificar:** `README.md` únicamente para documentar el nuevo cliente.

**Entrada:** tareas previas y APK de referencia fijado. **Salida:** `.ipk` reproducible, resultados de QA y lista explícita de versiones/modelos soportados.

- [ ] Automatizar typecheck, unit, contratos, build y E2E de cliente; conservar tests visuales con baseline versionada. Nunca regenerar snapshots automáticamente como condición de CI.
- [ ] Comparar todas las pantallas Android/LG con mismo fixture, viewport y foco. Máscaras solo para reloj/video/datos variables; no en texto, controles o errores.
- [ ] Objetivo geométrico: desviación ≤4 px a 1080p en bordes/espacios clave tras calibración; cero acciones faltantes, superposiciones o texto recortado. La rasterización distinta de fuentes se revisa visualmente, no con igualdad binaria de PNG.
- [ ] Probar al menos el modelo LG mínimo declarado y uno de generación reciente. Sin dispositivo de una familia no declararla certificada.
- [ ] Validar instalación limpia, actualización del mismo ID, persistencia de sesión/preferencias, icono/arranque, Back raíz y cierre desde sistema.
- [ ] Producir SHA-256 del `.ipk`, versión, matriz de fuentes y pasos de instalación/rollback. Documentar que Developer Mode es distribución de pruebas; publicación comercial usa el proceso LG correspondiente.
- [ ] Para tienda: comprobar disponibilidad del ID, branding/iconos, textos de privacidad, credenciales de revisión, regiones y checklist LG. Presentación a tienda es un paso posterior explícito, no parte de generar este plan.

**Comandos previstos desde raíz:**

```sh
npm --prefix webos run typecheck
npm --prefix webos test
npm --prefix webos run test:e2e
npm --prefix webos run test:visual
npm --prefix webos run build
npm --prefix webos run check:bundle
npm --prefix webos run package:webos
```

Tras registrar un dispositivo de pruebas con alias `lg-dev`, el primer paquete 0.1.0 se instala con `ares-install --device lg-dev webos/artifacts/com.tecnocable.go.webos_0.1.0_all.ipk` y se inicia con `ares-launch --device lg-dev com.tecnocable.go.webos`. Confirmar la ruta real de salida que fija `package.mjs`. [LG: CLI](https://webostv.developer.lge.com/develop/tools/cli-dev-guide).

**Gate final:** toda fila requerida está en pass o tiene excepción documentada y aceptada. Una casilla de compatibilidad no medida sigue bloqueada. Commit: `docs(webos): record parity certification and release procedure`.

## 7. Secuencia, hitos y dependencias

| Hito | Tareas | Entrega comprobable |
| --- | --- | --- |
| A. Referencia fijada | 1 | Pantallas/recorridos Android identificados |
| B. Viabilidad LG | 2, 4, 5 | `.ipk`, conexión API y video real con motor elegido |
| C. Recorrido completo inicial | 3, 6, 7, 8, 9, 10, 11 | Login→perfil→catálogo→reproducción→reanudar |
| D. Paridad de producto | 12, 13, 14 | Player completo, previews, publicidad y audiencia |
| E. Certificación | 15, 16 | Resultado visual, estabilidad y paquete entregable |

Orden recomendado: 1 → 2 → 4 → 5 → 3 → 6 → 7 → 8 → 9 → 10 → 11 → 12 → 13 → 14 → 15 → 16. La tarea 5 usa fixtures de media y auth de QA para demostrar capacidades antes de finalizar las pantallas. Se puede trabajar en tareas independientes cuando el modo de ejecución lo permita, sin adelantar contratos que aún no hayan sido comprobados.

No fijar fecha de lanzamiento antes del hito B: modelo objetivo, compatibilidad de fuentes y comportamiento del paquete pueden cambiar el esfuerzo. Después de B, estimar por tareas pendientes y resultados medidos, separando desarrollo de tiempo de certificación/tienda.

## 8. Riesgos concretos y respuesta prevista

| Riesgo | Señal verificable | Respuesta del plan |
| --- | --- | --- |
| TV LG anterior al mínimo | Versión de motor menor de Chromium 79 | Ajustar matriz/build antes de componentes; no prometer compatibilidad retroactiva |
| CORS en CDN | Manifiesto carga pero variante/segmento falla en fetch | Corregir origen autorizado o certificar ruta nativa; no proxy abierto |
| Contenido demo asociado a título comercial | Video visible no coincide con ficha | Separar fiabilidad técnica de identidad del contenido y corregir catálogo en tarea autorizada |
| IP de desarrollo incorrecta | URL final de playback no alcanza servidor desde TV | Configurar base LAN/CDN real; inspeccionar reescritura del backend |
| Pistas MP4 no seleccionables en LG | API nativa no expone audio alternativo | Entrega HLS/DASH con pistas o adaptación específica validada; no menú ficticio |
| YouTube no funciona en paquete | Pantalla negra, embed rechazado o mando capturado | Clip propio autorizado o bloqueo explícito de esa parte de paridad |
| Velocidad no soportada | Valor cambia en JS pero reproducción sigue a 1x | Capacidad deshabilitada y diferencia documentada |
| Agotamiento del decoder | Error al cambiar preview/video | Propietario único y teardown antes de nueva carga |
| Sesión persistente débil frente a Keystore | Almacenamiento web expuesto al JS del propio origen | Reducir secretos persistidos, CSP estricta y sin scripts arbitrarios; evaluar exigencias reales de distribución |
| Simulador ofrece falso positivo | Funciona en PC pero falla codec/audio en LG | Hardware obligatorio en hitos B/E |

El simulador LG sirve para interfaz, mando y parte de las APIs; sus especificaciones audiovisuales difieren de la TV y no ofrece DRM. No usar el emulador Android como emulador LG. [LG: Simulator](https://webostv.developer.lge.com/develop/tools/simulator-introduction).

## 9. Datos necesarios durante la implementación

El plan puede iniciarse con los valores provisionales. Para cerrar hito B se necesitan modelo LG, versión de webOS/firmware, acceso mediante Developer Mode y fuentes QA alcanzables desde esa TV. Para cerrar hito E se necesita hardware representativo del rango prometido y revisión de las diferencias de plataforma.

La sincronización de Mi lista Android↔LG no forma parte de la duplicación actual: requeriría endpoint de favoritos, migración del almacenamiento Android y resolución de conflictos. Se mantiene mismo comportamiento local mientras no se apruebe esa ampliación. Progreso, perfiles y catálogo sí utilizan sus servicios existentes.

## 10. Definición de terminado

- [ ] Mismo diseño y rutas esenciales, contrastados contra referencia actual.
- [ ] Login QR/manual, persistencia, refresh y salida correctos.
- [ ] Perfiles, restricciones y PIN equivalentes; sin filtración de información entre perfiles.
- [ ] Catálogo, búsqueda, Mi lista, series y canales completos.
- [ ] MP4/HLS y DASH si aplica, certificados con imagen/audio/seek/pistas en el hardware declarado.
- [ ] Reanudación, lease, límite de pantallas y recuperación correctos.
- [ ] Previews/tráilers y controles disponibles cumplen la matriz; diferencias explícitas.
- [ ] Publicidad y audiencia medidas sin duplicaciones ni falsos vistos.
- [ ] Mando convencional, Magic Remote, teclado, Back y suspensión verificados.
- [ ] `.ipk` instalable/actualizable, documentación y evidencia de pruebas entregadas.

**Primer trabajo al ejecutar:** fijar referencia Android, crear paquete mínimo y comprobar API + MP4/HLS en LG. Esa entrega decide con evidencia la base sobre la que se replica el resto del cliente.
