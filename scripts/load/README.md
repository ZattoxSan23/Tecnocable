# Carga de control API

Para el objetivo vigente de **1 000 espectadores**, seguir los escalones, mediciones y criterios de [prueba de capacidad](../../docs/capacidad/prueba-1000-espectadores.md).

`control.k6.js` reproduce **catálogo → autorización → heartbeat → progreso → audiencia → liberación**. `video-range.k6.js` inicia una reproducción de VOD preparado, mantiene el lease y descarga intervalos MP4 con `Range` desde la URL autorizada; no mide primera imagen ni buffering del reproductor. Ambos son cargas separadas y todavía falta generar SSE y una prueba conjunta. Lee el [plan de capacidad](../../tasks/plan.md).

Requiere k6 y una **preproducción aislada** con contenido publicado y una fila por perfil distinto en un JSON local que no se suba al repositorio:

```json
[
  {
    "access_token": "TOKEN_TEMPORAL",
    "refresh_token": "TOKEN_DE_RENOVACION",
    "profile_id": "UUID_DEL_PERFIL",
    "content_type": "EPISODE",
    "content_id": "UUID_DEL_EPISODIO"
  }
]
```

Cada fila debe pertenecer a **un cliente distinto** si se quiere medir 10 000 clientes y no golpear el límite del plan de una sola cuenta. `refresh_token` es necesario para ensayos de más de 15 minutos. Los fixtures son credenciales: almacenarlos fuera de Git y eliminarlos después de la prueba. El script comprueba que los IDs de perfil no se repiten, pero no puede verificar que las cuentas sean diferentes.

Mientras el contrato PHP siga pendiente, usar exclusivamente cuentas simuladas o fixtures **de prueba** en una preproducción aislada. No interpretar sus respuestas ni límites como comportamiento del proveedor PHP real.

Ejemplo inicial de 10 perfiles durante 15 minutos:

```bash
BASE_URL=https://preproduccion.example.test FIXTURES=/ruta/privada/fixtures.json VUS=10 DURATION=15m k6 run scripts/load/control.k6.js
```

Ejemplo de video preparado con diez perfiles de prueba. `MEDIA_URL_PREFIX` debe ser el origen autorizado de video, terminado antes de la primera barra de la ruta, por ejemplo `https://preproduccion.example.test`. El script aborta si la API devuelve una URL fuera de ese origen; así evita cargar accidentalmente un tercero. Cada VU solicita por defecto 1 MiB/s ≈ 8,4 Mbit/s más cabeceras y latencia. Ajustar `RANGE_BYTES` y `RANGE_INTERVAL_SECONDS` al bitrate medido, y usar varios generadores para carga grande:

```bash
BASE_URL=https://preproduccion.example.test MEDIA_URL_PREFIX=https://preproduccion.example.test FIXTURES=/ruta/privada/fixtures-vod.json VUS=10 DURATION=15m k6 run scripts/load/video-range.k6.js
```

El script exige respuestas `206` y `Content-Range`; sirve para comparar la ruta actual Go/MinIO y una futura entrega distribuida con el **mismo** escenario. Excluye la etiqueta `url` de las métricas k6 para no publicar el ticket de acceso, conforme a las [opciones de etiquetas de k6](https://grafana.com/docs/k6/latest/using-k6/k6-options/reference/). Aún se necesitan pruebas reales de Media3, AVPlay y webOS, autorización, vencimiento y revocación antes de elegir CDN.

Para 10 000 sesiones, usar varios generadores de carga y verificar que ninguno satura CPU, memoria, red o descriptores. No interpretar una prueba `GET /health/ready` ni este script sin video como certificación de 10 000 espectadores. Guardar versión, configuración, percentiles, errores, recursos y logs por ejecución.
