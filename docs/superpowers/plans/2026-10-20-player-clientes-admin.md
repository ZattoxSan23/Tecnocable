# Reproductor cómodo y coherente en Android TV, webOS y Tizen

**Objetivo:** permitir adelantar y retroceder con respuesta inmediata, fotogramas y foco predecible en películas y episodios; mejorar la lectura y navegación del admin que prepara ese contenido.

**Arquitectura:** conservar Media3, video/HLS y AVPlay. Compartir las reglas de búsqueda y la presentación de fotogramas entre webOS y Tizen, y aplicar el mismo contrato de interacción en Android. Mantener las API del admin como origen de catálogo, marcadores y miniaturas.

**Tecnologías:** Kotlin/Compose/Media3, React/TypeScript/CSS, Vitest, pruebas Android y navegador Chromium.

## Contrato de interacción

- Flechas con controles ocultos: abrir búsqueda en la primera pulsación; cada pulsación mueve 10 segundos. Mantener la dirección acelera a 30 y 60 segundos; invertirla recupera precisión.
- Flechas con controles visibles: navegar entre botones. Las teclas dedicadas de avance/retroceso siempre abren la búsqueda VOD.
- Al buscar se pausa el video; OK confirma una sola posición; Atrás cancela sin modificarla; Abajo cancela y oculta. Se conserva si el usuario estaba reproduciendo o en pausa.
- Búsqueda, opciones, avisos de episodio y publicidad no comparten controles activos. La línea de tiempo permanece visible durante la búsqueda.
- Atrás cierra primero opciones o búsqueda, después oculta controles y finalmente sale. Al cerrar una capa se restaura el foco.
- Canales en vivo no ofrecen búsqueda VOD. Una miniatura ausente o fallida no bloquea el avance.

## Tarea 1: reproducir y proteger las reglas

Archivos: `packages/tv-client/src/media/{controlState,Player}.test.ts*`, `tizen/src/media/TizenPlayer.test.tsx`, `app/src/test/java/com/tecnocable/go/presentation/screens/player/PlayerControlStateTest.kt`.

- [ ] Añadir regresiones para teclas dedicadas con botón enfocado, ráfagas de flechas, confirmar/cancelar, pausa, restauración de foco y cambio de dirección.
- [ ] Ejecutar las regresiones antes de implementar y comprobar que detectan los fallos.

## Tarea 2: webOS y Tizen

Archivos: `packages/tv-client/src/media/controlState.ts`, `Player.tsx`, nuevo `SeekPreview.tsx`, `playerChrome.css`, `preview.css`, `tizen/src/media/TizenPlayer.tsx`.

- [ ] Reutilizar `beginScrub`/`moveScrub` en ambos reproductores y refs para no perder pulsaciones rápidas.
- [ ] Conservar pausa/reproducción; restaurar foco al confirmar/cancelar; renovar autoocultamiento con actividad del mando o puntero.
- [ ] Abrir los fotogramas también desde los botones de avance, ocultar controles competidores y ofrecer línea de tiempo accesible al mando.
- [ ] Normalizar tamaño de fotogramas y su alternativa ante imágenes fallidas; evitar superposiciones en 720p y 1080p.
- [ ] Limpiar búsquedas/opciones/episodio anterior al cambiar de contenido o suspender la aplicación.

## Tarea 3: Android TV

Archivos: `PlayerControlState.kt`, `PlayerScreen.kt`, `components/PlayerControlsOverlay.kt`, pruebas unitarias e instrumentadas del reproductor.

- [ ] Reiniciar aceleración al invertir dirección y atender teclas multimedia aunque el foco esté en controles.
- [ ] Abrir búsqueda desde los botones de avance y ocultar transporte/acciones durante la selección del fotograma.
- [ ] Conservar foco, pausa, cancelación y línea de tiempo; verificar películas, episodios y restricciones de canales.

## Tarea 4: admin y contrato de contenido

Archivos: `admin/src/main.tsx`, `admin/src/styles.css`, pruebas pertinentes de `admin/src` y contratos existentes de backend.

- [ ] Mostrar un resumen claro del estado de preparación de video, portada y fotogramas para películas y episodios, basado en los trabajos que devuelve la API.
- [ ] Mejorar jerarquía visual, formularios, tablas, foco y pantallas estrechas usando los colores de Tecnocable.
- [ ] Comprobar que las URL de fotogramas y los marcadores mantienen el contrato compartido por las tres plataformas.

## Tarea 5: verificación y evidencia

- [ ] `npm run test:tv`, `npm run build:tv`.
- [ ] `npm test --prefix admin`, `npm run build --prefix admin`.
- [ ] `./gradlew :app:testStagingDebugUnitTest :app:assembleStagingDebug :app:assembleStagingDebugAndroidTest`.
- [ ] Pruebas del backend de reproducción y catálogo que cubren miniaturas y marcadores.
- [ ] Recorridos de navegador con mando, mouse y tamaños 1280×720, 1920×1080 y admin móvil; pruebas instrumentadas Android en dispositivo disponible.
- [ ] Registrar resultados, capturas y cualquier limitación real del entorno en `docs/verification/player-clientes-2026-10-20.md`.

La ejecución está autorizada por el usuario y continúa en esta sesión. No se publican cambios ni se modifican datos de clientes para hacer las pruebas.
