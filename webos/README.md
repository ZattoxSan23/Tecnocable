# Tecnocable GO para LG webOS

Cliente React/TypeScript empaquetable, conectado al mismo API que Android TV. Estado actual: primera implementación funcional, no certificada en hardware LG.

## Desarrollo

1. Desde la raíz del repositorio, `npm ci` para instalar los workspaces LG, Samsung y el cliente TV común.
2. Configurar `VITE_API_BASE_URL` en `.env.local` con la URL del API accesible desde la TV (no `10.0.2.2`).
3. `npm --prefix webos test`, `npm --prefix webos run build`, `npm --prefix webos run dev`. El build de producción falla si falta `VITE_API_BASE_URL`; usa una URL real accesible desde LG.

Para compilar contra el servidor de la LAN, `npm --prefix webos run build:lan` usa `webos/.env.local`; `npm --prefix webos run package:webos:lan` genera el `.ipk` de prueba en `webos/artifacts/`. Ese paquete apunta al host privado configurado allí y solo funciona en una TV/emulador con acceso a esa LAN. No lo uses como paquete de tienda.

El API Go permite CORS solamente para orígenes configurados mediante `WEBOS_ALLOWED_ORIGINS`. Para la aplicación empaquetada bajo `file://`, comprobar el origen real en el dispositivo; si resulta `null`, configurar `WEBOS_ALLOWED_ORIGINS=null`. En desarrollo puede agregarse el origen local separado por coma, por ejemplo `null,http://localhost:5173`. No se habilita CORS para `/v1/admin/` ni se usan cookies. Las fuentes HLS externas también deben permitir CORS para manifiesto y segmentos si se reproducen con MSE.

`npm run build` produce `dist/` con `appinfo.json`, iconos y un único script clásico para evitar el bloqueo de módulos locales bajo `file://`. `npm run package:webos` genera un `.ipk` en `artifacts/` usando la CLI local de LG. El paquete y la reproducción deben verificarse en un televisor LG real antes de publicarse.

Las pantallas, estilos y reglas de producto ahora viven en `packages/tv-client/src/`, compartidos con Samsung. LG conserva su motor HTMLVideo/HLS.js y su base IndexedDB existente para preservar las sesiones instaladas.

## Alcance implementado

- DNI/contraseña y emparejamiento `WEBOS_TV`.
- Renovación de sesión, selección/PIN de entrada de perfil, administración con credenciales y pantalla Cuenta.
- Inicio, películas, series, canales, búsqueda paginada en servidor, SSE y favoritos locales separados por cuenta/perfil.
- Reproducción MP4 nativa y HLS sobre MSE o HLS nativo cuando corresponda, con heartbeat, progreso y liberación.
- D-pad, Back delegado a webOS en la raíz, foco visual, preview de canal y tráilers directos.
- Publicidad/audiencia, opciones de audio/subtítulos, scrub con sprites VTT, controles parentales y recuperación de reproducción según los contratos de la API.

La certificación visual y de reproducción por modelo LG sigue pendiente. La matriz exacta está en `docs/verification/lg-webos/progress.md`.
