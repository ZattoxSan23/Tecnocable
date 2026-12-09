# Matriz de reproducción Tecnocable GO

Estado basado en código fuente; no certifica codecs, DRM, CORS, rendimiento ni estabilidad en hardware. El servidor y los contratos API no se modifican.

| Cliente | Motor implementado | Protocolos declarados en cliente | Controles/recuperación | Verificación pendiente |
|---|---|---|---|---|
| Android TV | Media3 ExoPlayer (`app/.../player/TvPlayerConfig.kt`) | HLS, DASH, progresivo | Retry acotado, avance, pistas según fuente, leases | Modelo, firmware, codecs, subtítulos, manifest real, reproducción larga |
| LG webOS | HTMLVideo y HLS.js cuando MSE está disponible (`packages/tv-client/src/media/Player.tsx`, `source.ts`) | MP4/progresivo, HLS nativo o MSE | Error/reintento, heartbeat, progreso, subtítulos si expuestos | TV física, versión de webOS, codecs y CORS de cada fuente |
| Samsung Tizen | AVPlay (`tizen/src/media/AvPlayEngine.ts`, `TizenPlayer.tsx`) | HLS, MP4/progresivo | Error/reintento, heartbeat, progreso, pistas si AVPlay las expone | TV física, audio silenciado en preview, recorte, subtítulos y codecs |

Prueba por equipo: perfil QA y contenido autorizado de cada protocolo realmente disponible; inicio, buffering, seek, cambio de pista, error de red, retry, suspensión y liberación de lease. Medir carga inicial, memoria y fluidez. No instalar soporte DASH web ni DRM por paridad cosmética: requiere necesidad del catálogo y validación del dispositivo. El simulador Tizen usa reproductor web en iframe y no demuestra comportamiento AVPlay físico (`tizen/src/main.tsx`).
