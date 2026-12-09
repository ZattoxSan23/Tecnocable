# Validación para 1 000 espectadores simultáneos

Objetivo: antes de producción, comprobar en staging 1 000 sesiones de reproducción simultáneas, con un escalón previo de 500. La meta es 1 000 espectadores, no 5 000 ni 10 000. Una cuenta registrada no equivale a un espectador concurrente.

## Preparación

- Usar un staging aislado y representativo del despliegue previsto, con API, PostgreSQL y Redis propios. Preparar 1 000 cuentas y perfiles sintéticos distintos, contenido autorizado y tokens temporales. No usar cuentas de clientes ni publicar los tokens.
- Instalar k6 en un generador separado del servidor medido. Verificar CPU, memoria, red y descriptores del generador para que no sea el cuello de botella. El guion `scripts/load/control.k6.js` exige un perfil distinto por VU.
- Preparar un origen de video controlado. Mientras no exista, ejecutar la prueba de control por separado y registrar que no mide transferencia de video ni buffering.
- Guardar versión de código, hardware, configuración, fecha, resultados y número efectivo de sesiones activas. Activar alertas y acordar la interrupción si la latencia o los errores comprometen staging.

## Ejecución

1. Validar el recorrido con 10 cuentas durante 5 minutos: catálogo, autorización, heartbeat, progreso, audiencia y cierre.
2. Arrancar 500 sesiones de forma gradual, mantenerlas al menos 15 minutos y guardar métricas. Ejecutar como mínimo 20 minutos totales para incluir la subida. En el guion actual `VUS=500 RAMP_SECONDS=60 SESSION_SECONDS=1200 DURATION=22m`.
3. Repetir con 1 000 cuentas, subir gradualmente y mantener las 1 000 sesiones al menos 30 minutos. Ejemplo: `VUS=1000 RAMP_SECONDS=120 SESSION_SECONDS=2400 DURATION=42m`. Evitar contar VU durmiendo en la rampa como reproducción activa: comprobar inicios exitosos y leases activos durante toda la ventana.
4. Probar reconexión y caída de una instancia por separado. Tras preparar el origen, repetir incluyendo video real y realizar una reproducción en Android, Tizen y webOS para medir inicio y buffering.

Ejemplo desde el generador, con archivo privado de fixtures:

```sh
BASE_URL=https://staging.example FIXTURES=/ruta/privada/fixtures.json VUS=1000 RAMP_SECONDS=120 SESSION_SECONDS=2400 DURATION=42m k6 run scripts/load/control.k6.js
```

## Métricas y criterios propuestos

- **API:** tasa de errores inesperados inferior al 1 %, latencia p95 inferior a 500 ms y p99 inferior a 1 s en las rutas de control. Registrar por ruta; excluir SSE y descargas de las latencias de JSON. Distinguir errores de autorización esperados.
- **Go:** memoria RSS por proceso o contenedor y estadísticas Go de heap, goroutines y recolección de basura mediante instrumentación explícita o perfilado. Tomar una línea base y muestras durante y después de cada escalón. El RSS de Docker incluye memoria del contenedor y no equivale al heap de Go. Buscar crecimiento sostenido después de estabilizar la carga.
- **PostgreSQL:** medir p95/p99 de consultas reales por tipo con instrumentación del controlador o herramientas de PostgreSQL habilitadas previamente; registrar tasa, conexiones, espera del pool, locks, CPU, disco y WAL. Las métricas `tcgo_postgres_pool_empty_acquire_wait_seconds_total` y `empty_acquire_total` permiten calcular la espera media entre capturas, pero **no** son latencia de consultas ni permiten calcular p95. `scripts/load/postgres-snapshot.sql` sirve para capturas de contadores antes y después; complementarlo con métricas temporales y latencias de consulta.
- **Exactitud:** comprobar leases, máximo de pantallas, progreso y deduplicación de audiencia/publicidad. Confirmar que la cantidad de sesiones activas corresponde a las 500 o 1 000 previstas.
- **Video:** medir bitrate, tráfico del origen y distribución, inicios correctos, primera imagen y buffering en dispositivos. Definir umbrales de experiencia antes de certificar el lanzamiento.

Una prueba de control exitosa no certifica la entrega de video. El servidor actual tiene 10 vCPU y 7,7 GiB de RAM; el tamaño definitivo depende de los resultados. No se ha ejecutado todavía esta prueba de 500 o 1 000 sesiones.
