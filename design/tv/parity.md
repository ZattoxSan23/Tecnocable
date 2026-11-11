# Paridad de diseño TV

Android Compose es la referencia. LG y Samsung comparten el mismo árbol React en `packages/tv-client/src/`; por eso login, perfiles, búsqueda, catálogo, cuenta y tarjetas usan el mismo markup y CSS. Los colores base y de avatar viven en `design/tv/tokens.json`, que genera CSS y constantes Kotlin.

## Escenarios para comparar a 1920×1080 y 1280×720

| Vista | Estado/foco a capturar | Criterio |
|---|---|---|
| Acceso | QR, DNI/clave, código expirado, error | Columnas, logo, textos y foco |
| Perfiles | Selección y administración con credenciales | Orden, colores guardados y tamaño |
| Inicio | Hero y filas | Orden, separación y foco |
| Películas y series | Póster y tarjeta expandida | Backdrop, información y progreso |
| Canales | Canal protegido y permitido con foco | Tarjeta horizontal y preview silenciado |
| Buscar | Consulta, filtros y vacío | Teclado, resultados y mensajes |
| Detalle | Acciones, temporadas y episodios | Medidas y orden |
| Player | Reproducción, scrub, opciones y error | Controles, tiempo, sprites y foco |
| Mi cuenta | Servicio, perfiles y cerrar sesión | Jerarquía y navegación |
| Publicidad | Banner visible y oculto | Posición y tamaño |

Se admiten diferencias de rasterización de fuente y fotogramas de video. La geometría objetivo en LG/Samsung es ±2 CSS px al mismo viewport. Compose dp se compara tras medir densidad y escala reales del dispositivo Android. No hay capturas Samsung reales en este entorno todavía; se registrarán en `docs/verification/samsung-tizen/captures/`.
