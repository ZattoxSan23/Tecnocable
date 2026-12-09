# Validación del cliente TV · 4 de octubre de 2026

- Variante instalada: `stagingDebug`, paquete `com.tecnocable.go`.
- Dispositivo: emulador Android TV `Television_720p`, Android 11, densidad 213 dpi.
- Resoluciones revisadas: 1280×720 px (aprox. 960×540 dp) y 960×720 px (aprox. 720×540 dp). La resolución original quedó restaurada.
- Pruebas: `HomeViewModelTest` y `SeriesViewModelTest` en `testStagingDebugUnitTest`; cuatro pruebas instrumentadas de `ClientLayoutScreenTest` ejecutadas en el emulador (todas pasaron). También compiló `prodDebug`.
- Recorrido con D-pad: perfil Principal → Inicio → Mi lista. El estado vacío dejó el foco en «Explorar películas y series».
- Capturas: `mi-lista-1280x720.png` y `mi-lista-960x720.png`.

Los favoritos siguen almacenados localmente por perfil en DataStore; no hay sincronización entre televisores. No se comprobó en un televisor físico.
