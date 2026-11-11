# Cliente LG webOS

El cliente está en `webos/`. Usa React/TypeScript, video HTML5 para MP4, hls.js/MSE o HLS nativo según capacidad, y la biblioteca oficial webOSTV.js 1.2.13. Comparte el API Go con Android TV; no comparte el almacenamiento local de favoritos.

Para desarrollo: `cd webos`, `npm ci`, configurar `VITE_API_BASE_URL` en `.env.local` con una URL HTTPS/LAN alcanzable desde la TV y ejecutar `npm run typecheck`, `npm test`, `npm run build`. `npm run package:webos` produce un `.ipk` bajo `webos/artifacts/`. No usar `localhost`, `10.0.2.2` ni el IP de Android como URL de API sin comprobar la ruta desde LG.

Antes de instalar, configurar `WEBOS_ALLOWED_ORIGINS` en el backend según el Origin medido en el paquete. Si el Origin del paquete es `null`, se autoriza exactamente `null`; no abrir CORS con `*`. El manifiesto y cada segmento HLS externo también requieren CORS al usar MSE. El paquete de prueba generado con `https://api.example.invalid` solo valida empaquetado, no conecta ni reproduce.

La [matriz de avance](verification/lg-webos/progress.md), la [matriz de media](verification/lg-webos/media-matrix.md) y el [checklist de entrega](verification/lg-webos/release-checklist.md) son la fuente de estado. Hasta medir imagen/audio y navegación en hardware LG, el cliente no está certificado ni es equivalente al Android.
