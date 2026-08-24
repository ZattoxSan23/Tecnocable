# Tecnocable GO: sistema visual Android TV

## Dirección

Tecnocable GO comunica señal estable y claridad a distancia. La interfaz usa una sola atmósfera azul noche; el celeste representa foco, selección y acción. El contenido tiene prioridad sobre la decoración.

El banner y el wordmark actuales son provisionales hasta recibir los activos oficiales de Tecnocable. No constituyen un rediseño del logotipo corporativo.

## Color

| Token | Valor | Uso |
| --- | --- | --- |
| Night 950 | `#040B14` | Fondo principal |
| Night 900 | `#071421` | Superficie base |
| Night 800 | `#0B2034` | Superficie elevada |
| Sky 400 | `#38BDF8` | Acción y selección |
| Sky 300 | `#7DD3FC` | Borde de foco |
| Blue 600 | `#0284C7` | Acción presionada |
| Text Primary | `#F4FAFF` | Texto principal |
| Text Secondary | `#A9C0D2` | Texto auxiliar |
| Error | `#FF6B6B` | Error recuperable |

El estado nunca depende sólo del color. El foco combina borde celeste, contraste de superficie y escala 1.04. El error combina color, texto y semántica.

## Tipografía

Se usan fuentes del sistema para evitar descargas y variación entre televisores. Títulos entre 32 y 48 sp, cuerpo entre 18 y 24 sp y labels entre 16 y 20 sp. El peso y el espacio construyen jerarquía; no se emplean mayúsculas decorativas salvo acciones breves.

## Espaciado y forma

La escala parte de 8 dp: 8, 16, 24, 32, 48 y 64 dp. Los radios son 6, 10, 14 y 20 dp. Las áreas interactivas son amplias y conservan margen para que la escala de foco no se recorte.

## Foco y D-pad

- El elemento enfocado siempre permanece visible.
- Movimiento natural: izquierda/derecha dentro de filas y arriba/abajo entre niveles.
- El foco usa borde de 3 dp, escala 1.04 y transición de 150 ms.
- Al volver de Player se restaura el canal anterior.
- No se crean motores de foco personalizados cuando las APIs oficiales resuelven el recorrido.

## Motion

Motion bajo y funcional. Las transiciones interactivas duran 120 a 180 ms, se pueden interrumpir y respetan la reducción de animaciones del sistema. Splash no tiene espera artificial.

## Estados y copy

Loading, Success, Empty y Error son estados explícitos. Los errores explican qué puede hacer la persona: “No pudimos reproducir este canal” y “Reintentar”. La copy usa español claro, frases cortas y ningún detalle técnico o stack trace.

## Anti-patrones

- No UI móvil ampliada.
- No copia de Netflix, Emby u otra marca.
- No púrpura, neón excesivo, glassmorphism ni brillos ornamentales.
- No colores o spacing hardcodeados en pantallas.
- No URLs de playback dentro de rutas o tarjetas.
- No animaciones pesadas ni listas no lazy.
