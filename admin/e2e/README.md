# Pruebas de publicidad en navegador

Requisitos: Docker Compose, Node22 y Chrome/Chromium instalado. No se instala ningún paquete de navegador adicional.

Desde `admin/`:

```sh
CHROME_BIN=/ruta/a/chrome npm run test:e2e
```

El ejecutor levanta `compose.yaml` bajo el proyecto `tcgo-ads-e2e`, publica únicamente `127.0.0.1:18088` y crea PostgreSQL, Redis y almacenamiento de imágenes independientes. La base `ads_e2e` usa almacenamiento temporal. No lee `deploy/.env` ni acepta una dirección de producción. Al terminar detiene este proyecto de pruebas.

Se ejercitan endpoints reales, carga de imagen, creación/reintento de venta, reservas, activación y confirmación. Para ensayar el límite de una hora, únicamente se adelanta el acumulado en la base desechable. La configuración del producto conserva el mínimo de 3600 segundos.

El recorrido del operador comprueba:

- Asistente completo, búsqueda y recuperación de borradores, imagen con recorte y fallo de subida.
- Doble clic, respuesta perdida después de guardar, reintentos de reserva y liberación sin duplicar.
- Conflicto de capacidad después de una petición interrumpida: permite corregir el horario.
- Sesión vencida durante edición, explicación de acceso y recuperación de lo guardado.
- Exclusividad con capacidades de cuatro y seis partes, activación explícita.
- Resultados y CSV del mismo corte, filtros con respuestas tardías y pérdida de red.
- Configuración concurrente, conservación entre formularios, precio decimal, simulación sin impresiones reales.
- Editor de imagen simple: nombre, descripción y archivo, sin calendario duplicado.
- Configuración de ubicación, contenido y duración dentro del asistente; una imagen publicada se copia al cambiar sus reglas para conservar las ventas anteriores.
- Edición y eliminación de imágenes sin ventas, bloqueo de eliminación con ventas vinculadas.
- Navegación por teclado y reflujo en pantalla estrecha.
- GIF animado real: carga desde el editor, rechazo de un archivo corrupto, bytes y MIME conservados por la API, vista fija con movimiento reducido y guardado de la campaña.

Las pruebas unitarias de la web se ejecutan por separado con `npm test`.

## Si una ejecución se interrumpe

```sh
docker compose -f e2e/compose.yaml down
```

Este comando solo detiene el proyecto de pruebas. No uses el archivo `deploy/compose.yaml` para limpiar estos ensayos.
