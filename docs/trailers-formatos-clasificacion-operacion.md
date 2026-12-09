# Publicación de videos, tráileres y clasificación

## Orden de activación

1. Respaldar PostgreSQL y aplicar las migraciones en orden. Confirmar `/health/ready` y el número de migración antes de editar el catálogo. Un respaldo no sustituye la prueba de restauración.
2. Desplegar API y panel antes de actualizar Android TV. El servidor entrega a clientes antiguos únicamente la fuente de reproducción compatible (MP4/HLS) y conserva los campos heredados del tráiler solo para enlaces directos.
3. Actualizar primero un emulador y un grupo pequeño de televisores. Probar una película y un episodio de cada tipo de entrada; confirmar publicación, reproducción, pausa, avance, cambio de audio/subtítulos y retorno al catálogo.
4. Mantener `VOD_PREPARATION_ENABLED=false` hasta confirmar capacidad de CPU, disco, MinIO, URL pública y límites. Para habilitarlo configurar `VOD_PUBLIC_BASE_URL` con el origen HTTPS de la API alcanzable desde los televisores, `VOD_MAX_BYTES`, `VOD_TIMEOUT`, `VOD_MAX_DURATION` y `VOD_CONCURRENCY`. Empezar con concurrencia 1. La URL `10.0.2.2` sirve solo al emulador Android y no debe usarse en producción.
5. Activar YouTube con `YOUTUBE_TRAILERS_ENABLED=true` por separado cuando la versión del cliente soporte el reproductor y se haya probado en los modelos objetivo. El valor predeterminado es `false`. Un tráiler puede fallar sin bloquear la película o serie.

## Reglas editoriales

- `age_rating` determina el nivel de edad del perfil. `is_adult` identifica exclusivamente el catálogo explícito y requiere su permiso/PIN. Una película `18+` ordinaria no adquiere `is_adult` automáticamente.
- Si TMDB no tiene clasificación peruana, se usa automáticamente la edad interna más restrictiva entre etiquetas reconocidas de MX, AR, ES, GB y US. La web conserva país y etiqueta originales y muestra la conversión como regla de Tecnocable; no afirma que sea una certificación peruana. Una etiqueta desconocida o una discrepancia entre certificaciones PE exige revisión editorial. OMDb es evidencia adicional, no fuente de aplicación automática.
- No publicar `UNRATED` o `UNVERIFIED`. Una nueva consulta nunca debe sustituir silenciosamente una decisión editorial. Un conflicto requiere revisión registrada.
- Revisar las reglas de equivalencia como cambio editorial versionado y probarlas antes de activarlas. No convertir R/TV-MA en una supuesta certificación oficial peruana.

## Entrada y salida de video

| Entrada | Tratamiento antes de publicar | Salida al cliente |
| --- | --- | --- |
| MP4 compatible por HTTPS | Sondeo y validación | MP4 |
| HLS VOD TS o fMP4 por HTTPS | Manifiesto, segmentos y pistas | HLS |
| MKV, WebM, AVI | Preparación privada con FFmpeg | MP4 H.264/AAC |
| DASH claro | Análisis de MPD y pistas; preparación privada | MP4 H.264/AAC |

Un borrador queda `PENDING` hasta que la preparación termina. Un reemplazo fallido conserva la fuente publicada anterior. DRM, HDR que requiera conversión tonal no validada, roles de pista no representables y estructuras DASH no admitidas terminan con error explícito y requieren una fuente alternativa. No publicar una salida parcial. La compatibilidad de un contenedor no garantiza los códecs de cada TV.

## Comprobación y reversión

- Observar fallos por formato, modelo, decodificador y proveedor de tráiler; tiempo hasta iniciar video, buffering, duración de cola, espacio de trabajo y clasificaciones pendientes/conflictivas. Los registros no deben contener URLs firmadas, tickets ni claves de proveedor.
- Probar enlace expirado, interrupción de red, pausa/seek, reingreso, cambio de perfil, límite de edad y contenido explícito. Verificar que las métricas de tráiler no incrementan tiempo VOD ni entregas publicitarias.
- Si se acumulan conversiones o falla la preparación, desactivar `VOD_PREPARATION_ENABLED`; los títulos ya listos conservan su fuente publicada. Si falla YouTube, poner `YOUTUBE_TRAILERS_ENABLED=false` sin tocar los tráileres directos.

Al guardar un tráiler en una película o serie publicada, la API emite un evento de catálogo. El cliente vuelve a consultar el catálogo y, si ese título sigue seleccionado, reproduce el tráiler silenciado dentro de su miniatura tras una breve pausa de foco. Las vistas previas directas usan MP4/HLS; las de YouTube usan el reproductor insertado y requieren `YOUTUBE_TRAILERS_ENABLED=true` y un WebView con códecs compatibles en el televisor. Si el reproductor falla, la miniatura conserva la imagen y libera el recurso de vista previa.

Para ampliar compatibilidad entre Android TV, cargar en **Clip para miniatura en TV** un archivo propio MP4 con video H.264 y audio AAC, servido por HTTPS (o HLS si el proveedor no ofrece MP4). Este clip tiene prioridad sobre el enlace del tráiler y se reproduce silenciado al seleccionar la tarjeta. Si falla, el cliente intenta el tráiler principal cuando está habilitado y conserva la imagen si tampoco funciona. No se descarga ni convierte un video de YouTube automáticamente: el administrador debe aportar un clip del que tenga derechos. Guardar el clip emite el mismo evento de catálogo, por lo que la miniatura seleccionada se actualiza sin reinstalar la app. La reproducción en todos los modelos físicos no puede garantizarse solo con el formato: hay que verificar el archivo y la red en los modelos objetivo.
- No ejecutar un rollback de migraciones sobre datos ya publicados sin plan de restauración. Mantener el respaldo y la versión anterior de la fuente hasta cerrar la ventana de observación.

## Estado de certificación local

El 27/09/2026 se probó localmente la preparación de seis formatos con PostgreSQL, Redis y MinIO, y un AVI convertido a MP4 llegó a `0:30 / 0:30` en un emulador Android TV. La prueba usó límites reducidos, un servidor de fixtures temporal y `VOD_PUBLIC_BASE_URL=http://10.0.2.2:8088`.

En el emulador AOSP TV x86 Android 16, un tráiler YouTube de ejemplo notificó `PLAYING`, pero WebView mostró negro. El registro muestra intentos de usar `c2.goldfish.h264.decoder` y liberaciones del códec; no demuestra que se hayan dibujado cuadros. `START` refleja el estado informado por IFrame; no certifica imagen ni audio. Al abrir el mismo enlace en la aplicación YouTube del emulador, esta muestra «YouTube is not supported on this device». Se probó además un emulador Android TV 13 con SwiftShader: la miniatura también quedó negra. El cliente ahora conserva la imagen del catálogo en esos emuladores en vez de abrir una vista previa negra, y la pantalla completa indica que YouTube no está disponible allí. Probar WebView/audio/foco en televisores físicos compatibles antes de afirmar reproducción; registrar modelos y resultados por equipo.

La API local usa `VOD_PREPARATION_ENABLED=true`, `VOD_MAX_BYTES=2147483648` (2 GiB por entrada y salida), `VOD_CONCURRENCY=1` y `YOUTUBE_TRAILERS_ENABLED=true`. El límite de 2 GiB es operativo solo para este equipo y no indica capacidad de producción. La app LAN instalada sigue apuntando al emulador (`10.0.2.2:8088`). Al enfocar la tarjeta de Snoopy en este emulador, la imagen permanece visible porque se evita iniciar el reproductor no compatible. La reproducción real desde YouTube sigue pendiente de validación en una TV física.
