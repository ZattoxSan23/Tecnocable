# TECNOCABLE STREAMING DESIGN SYSTEM

Identidad original Tecnocable GO para Android TV, Samsung Tizen y LG webOS. No incluye activos de terceros. La fuente de tokens compartidos es `tokens.json`; `scripts/generate-tv-tokens.mjs` produce CSS y Compose. `node scripts/generate-tv-tokens.mjs --check` comprueba que coincidan.

## Fundamentos

| Rol | Token | Uso |
|---|---|---|
| Fondo | `background` | Pantallas y skeleton |
| Superficie | `surface` / `raised` | Tarjetas y capas enfocadas |
| Acción | `primary` | Botones y progreso |
| Foco | `focus` | Contorno visible sin depender solo del color |
| Texto | `text` / `secondaryText` | Titulares y metadatos |

Espaciado: 8/16/24/32/48/64; radios: tarjeta 8, botón 10, panel 20. Tipografía de sistema: hero/cuenta 52, detalle 40, sección 28, cuerpo 20 y etiqueta 18 como valores base. Estos números son tokens de referencia; Android usa sp/dp y web CSS px. Ajustar la densidad tras medir en dispositivos, nunca asumir equivalencia física 1:1. Movimiento: foco 150 ms, expansión 180 ms, navegación 200 ms como máximos orientativos, sujeto a validación de hardware.

## Componentes y estados

- Hero: imagen de fondo autorizada con degradado legible, título y dos acciones. Inicio prioriza película destacada, luego serie destacada y finalmente el primer título disponible; canal como último recurso. Una serie abre episodios; un canal protegido solicita PIN antes de reproducir y nunca inicia preview automático. Si falta imagen, conservar superficie oscura y título.
- Riel VOD: póster 2:3 en reposo y arte horizontal 16:9 en foco si existe; reservar espacio antes de expandir. Canal: arte 16:9, distintivo en vivo/protegido. Top 10: número y póster. Cada botón tiene estado normal, enfocado, seleccionado, presionado y deshabilitado.
- Navegación: el foco de D-pad debe ser único, visible, no circular en los extremos, y restaurarse al cerrar detalle/player. LG admite puntero/rueda además de cinco direcciones; Samsung conserva shims para motores antiguos. No reemplazar el motor Media3, AVPlay ni HTMLVideo/HLS.js por un motor común.
- Progreso de reproducción: barra lineal con valor y etiqueta accesible. Indicador circular solo para espera indeterminada o avatar; evitar anillos decorativos sobre arte. Error: explicación, reintento y retorno. Vacío: acción de explorar. Skeleton: geometría estable sin animación obligatoria.
- Movimiento reducido: conservar contorno de foco, suprimir escalados/transiciones no esenciales; splash Android no rota cuando el sistema desactiva las animaciones. Reducir halos y overdraw en hardware modesto.

## Paridad y comprobación pendiente

LG y Samsung comparten markup/CSS, pero tienen distintos motores de reproducción; Android replica contratos visuales con Compose. Los datos de catálogo/progreso y permisos proceden de la API existente. No añadir recomendaciones, sincronización de favoritos, DASH para web ni capacidades DRM sin contratos y pruebas reales. Comparar acceso, perfiles, Inicio, categorías, búsqueda, detalle, player, Cuenta y errores con fixtures no sensibles a 1920×1080 y 1280×720, D-pad/Back y puntero LG. La instalación y el rendimiento en televisores físicos siguen pendientes; un build correcto no los certifica.
