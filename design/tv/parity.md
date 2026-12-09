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

## Alcance de la comprobación local

Los builds de webOS y Tizen se abrieron en el mismo navegador de escritorio, sin backend disponible y sin código de emparejamiento. En la pantalla de acceso, ambos midieron 1152 × 611 CSS px a 1280 × 720 y sus capturas fueron idénticas píxel a píxel. A 1920 × 1080 ambos midieron 1320 × 611 CSS px, pero las capturas no fueron idénticas; la causa de esa diferencia no se determinó. Esto **no** prueba la apariencia de Inicio, perfiles autenticados, detalle ni reproductor en televisores LG/Samsung.

La versión Android compiló y sus pruebas locales pasaron; no había ningún dispositivo ADB conectado para capturar pantallas o medir densidad. Por tanto, la igualdad absoluta entre Compose y las dos plataformas web sigue **sin verificar**. Para aprobarla hay que capturar cada escenario de la tabla con el mismo contenido y estado, medir geometría y foco y registrar cualquier diferencia y corrección antes de cerrar el diseño. Las diferencias de motores de video y funciones adicionales de cuenta no se deben ocultar solo para aparentar una captura idéntica.
