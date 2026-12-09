# Escenarios de capacidad: datos disponibles y pendientes

Fecha: 28 de octubre de 2026. Este inventario no contiene URLs ni secretos de fuentes.

## Inventario local comprobado

Consulta de solo lectura sobre `playback_sources` en PostgreSQL local:

| Tipo de fuente | Estado de preparación | Cantidad |
|---|---|---:|
| HLS | PENDING | 2 |
| HLS | READY | 4 |
| MP4 | PENDING | 1 |
| MP4 | READY | 5 |

El esquema no contiene un bitrate por fuente. `READY` es el estado del registro de preparación y **no demuestra** que una CDN pueda servirlo. Este inventario local no representa necesariamente el catálogo productivo.

## Escenarios provisionales para probar

| Escenario | TV abiertas | Video activo | Bitrate supuesto | Control API esperado |
|---|---:|---:|---:|---:|
| Navegación | 10 000 | 0 | No aplica | SSE + catálogo/búsqueda |
| Reproducción nominal | 10 000 | 5 000 | 3–8 Mbit/s | ≈833 solicitudes/s de progreso, heartbeat y audiencia |
| Objetivo máximo | 10 000 | 10 000 | 3–8 Mbit/s | ≈1 666 solicitudes/s de esas tres clases, más inicios/anuncios/catálogo |
| Margen | 12 000 | 12 000 | 3–8 Mbit/s | ≈2 000 solicitudes/s de esas tres clases |

Los valores son **supuestos de prueba**, no métricas ni promesas. Para el objetivo máximo, solo el video supone 30–80 Gbit/s si la infraestructura propia entrega todos los bytes.

## Información necesaria para cerrar T1

- Bitrate p50/p95, códecs y protocolos de una muestra representativa del catálogo productivo.
- Porcentaje de fuentes externas frente a VOD propio y límites/contratos de cada proveedor.
- Mezcla esperada de Android, Samsung y LG; horario pico, dispositivos abiertos y reproduciendo.
- Ventana máxima permitida para revocar acceso a un MP4 en curso y a nuevos segmentos HLS.
- Objetivo de inicio de video y buffering por plataforma, región y calidad.
- Presupuesto por TB de salida y estrategia de origen/CDN.

Hasta contar con esos datos, el plan usa estos escenarios como estímulo de carga y no dimensiona una compra definitiva.
