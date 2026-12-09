# Material de imagen sin horario duplicado

**Objetivo:** El formulario para cargar material pide imagen y datos de identificación. La ubicación, destino, duración y calendario se configuran desde el asistente comercial.

**Arquitectura:** El material nuevo usa valores internos seguros y sin límites de fecha. El asistente muestra y guarda las reglas de presentación vinculadas al material antes de guardar la venta. Al reutilizar una imagen ya vendida con reglas distintas, crea un material independiente que comparte el archivo, para proteger las ventas anteriores.

**Tecnología:** React, TypeScript, Go/PostgreSQL existente, pruebas de navegador aisladas.

## Tareas

- [x] Añadir una prueba de navegador que demuestre la duplicación actual en el formulario de imagen.
- [x] Convertir el formulario de imagen en una sola pantalla para nombre, descripción accesible, archivo y recorte.
- [x] Llevar ubicación, destino y duración al asistente de venta; guardar la configuración antes de avanzar.
- [x] Dejar el calendario comercial como único control de fechas para materiales nuevos y mostrar una explicación corta para materiales antiguos con límites.
- [x] Probar creación, edición, reutilización de imagen, conflictos y compilación; actualizar la guía operativa.
