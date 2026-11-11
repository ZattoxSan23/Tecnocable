# Plan de mejora del cliente: Mi lista, cabecera y navegación

> Para la ejecución: implementar las tareas en orden, con revisión y comprobación de cada entrega. Este documento prepara el trabajo; no modifica el cliente ni despliega cambios.

**Objetivo:** que guardar una película o serie tenga un resultado visible, que Mi lista muestre el contenido guardado permitido para el perfil y que búsqueda, navegación y cuenta tengan espacio y jerarquía claros.

**Arquitectura:** conservar Compose, los ViewModel, los repositorios y DataStore actuales. La persistencia de favoritos debe ser compartida entre Inicio y la ficha de serie; la presentación de la cabecera debe adaptarse al espacio disponible mediante `ClientLayout`. Resolver primero el fallo funcional y después la distribución visual.

**Tecnologías:** Kotlin, Jetpack Compose para TV, Hilt, StateFlow, DataStore Preferences, Retrofit y backend Go.

## Restricciones globales

- Mantener los colores definidos en `presentation/theme/Color.kt`: fondo oscuro, texto claro, azul y cian.
- Diseñar para control remoto, teclado y pulsación táctil; ningún botón esencial depende de mantener OK.
- Conservar los favoritos locales existentes y su separación por perfil.
- Respetar publicación, disponibilidad y control parental del backend.
- Usar el ancho disponible en dp; 1920×1080 píxeles físicos no equivalen a 1920×1080 dp.
- No incorporar APIs experimentales ni migrar toda la navegación para resolver este trabajo.
- No afirmar sincronización entre televisores: actualmente los favoritos se guardan localmente en el dispositivo.
- Aplicar cambios sobre archivos concretos; el repositorio contiene trabajo previo sin confirmar que debe conservarse.

## 1. Evidencia del análisis

| Hallazgo | Ubicación | Consecuencia |
| --- | --- | --- |
| `publishCatalog` construye `seriesItems` filtrando `firstEpisodeId != null`. | `app/src/main/java/com/tecnocable/go/presentation/screens/home/HomeViewModel.kt` | Una serie guardada puede quedar fuera de Mi lista si ese campo no está disponible. El filtro existe; falta reproducir si explica el caso informado. |
| Mi lista es la intersección de los IDs guardados y los elementos del catálogo cargado. | Mismo archivo, rama `TopNavTab.MYLIST`. | Persistir un ID no garantiza que el usuario vea una tarjeta. Hay que distinguir guardar de resolver disponibilidad. |
| `SeriesRoute` abre `SeriesScreen`, que solo expone volver, tráiler y reproducción; no incluye favorito. | `presentation/screens/series/SeriesScreen.kt`, `presentation/navigation/TecnocableNavHost.kt`. | La serie carece de una acción visible equivalente a la ficha de película. |
| La pulsación prolongada de las tarjetas llama a `toggleFavorite(content.id)`. | `presentation/screens/home/components/ChannelPosterCard.kt`, `HomeScreen.kt`. | Existe un camino para guardar series, pero es poco descubrible. |
| `toggleFavorite` ignora el resultado de fallo y no anuncia el éxito. | `HomeViewModel.kt`. | El usuario no distingue un guardado correcto de un fallo. |
| La persistencia usa `favorite_channel_ids_<perfil>` para todos los contenidos. | `data/local/PreferencesFavoritesStore.kt`. | El nombre es histórico; por sí mismo no demuestra que se excluyan series. No renombrar la clave sin migración. |
| La prueba de alta en Mi lista guarda una película y usa un repositorio de series vacío. | `app/src/test/java/com/tecnocable/go/presentation/screens/home/HomeViewModelTest.kt`. | Falta cobertura real del síntoma de series. |
| La cabecera usa una sola fila y separación general de 8 dp o 12 dp, también entre Buscar y perfil. | `presentation/screens/home/components/TvTopNavigation.kt`. | Las acciones se perciben pegadas y compiten con las pestañas. |
| Las pestañas están dentro de un `LazyRow` con peso; búsqueda y perfil reservan espacio fuera. | Mismo archivo. | En ancho compacto parte de la navegación queda fuera de la vista. |
| Buscar desde la cabecera siempre envía `TopNavTab.HOME`. | `HomeScreen.kt`. | Desde Series o Películas puede abrirse búsqueda general en vez de la sección actual. |

**Límite de la evidencia:** revisión del código y de la captura guardada `docs/superpowers/plans/client-layout-2026-10-04/home-compact.png`. Esa captura es una referencia anterior, no una captura de la versión instalada en este turno. No se ha reproducido todavía el fallo del usuario en el televisor ni se han ejecutado nuevas pruebas durante la preparación del plan.

## 2. Diseño propuesto

### Cabecera amplia: desde 760 dp

Distribución: `Logo | Inicio · Películas · Series · Canales · Mi lista | Buscar | Perfil`.

- Logo con tamaño de 28–32 dp, alineado verticalmente; marca escrita solo cuando exista espacio suficiente.
- Navegación ocupa el espacio flexible; las acciones de cuenta tienen su propio grupo.
- Separación mínima Buscar–Perfil de 24 dp en pantalla amplia y 16 dp en intermedia.
- Botón Buscar con lupa y texto. Área interactiva mínima de 48 dp de alto.
- Avatar de 48 dp; nombre del perfil a su lado cuando quepa, con una línea y elipsis.
- Cabecera de al menos 72 dp, con espacio vertical para que el contorno de foco no se recorte.
- Pestaña actual: subrayado cian. Elemento enfocado: contorno cian y superficie ligeramente elevada. Ambos estados deben distinguirse.

### Cabecera compacta: menos de 760 dp

Dos filas: primera `Logo — espacio flexible — Buscar — Perfil`; segunda `Inicio · Películas · Series · Canales · Mi lista`.

- Segunda fila desplazable con la pestaña seleccionada y la enfocada dentro de la vista.
- Separación Buscar–Perfil de 16 dp; reservar espacio para ambos controles antes de medir navegación.
- Márgenes exteriores tomados de `ClientLayout.horizontalPadding`.
- Sin reducir las áreas interactivas para hacer caber más pestañas.
- En pantallas bajas, limitar altura y contenido de la cabecera sin ocultar acciones esenciales.
- Home debe medir el alto real de la cabecera: eliminar la suposición fija de `maxHeight - 64.dp` al calcular el espacio del destacado.

### Mi lista

- Encabezado `Mi lista` y texto `Películas y series que guardaste para <perfil>`; incluir canales si están presentes.
- Mostrar contador del contenido disponible, evitando que sugiera que se borró un favorito temporalmente no disponible.
- Cada tarjeta indica `Película`, `Serie` o `Canal`, título y estado de guardado.
- Usar las mismas proporciones y márgenes de las tarjetas existentes; no introducir una expansión diferente solo para Mi lista.
- Lista vacía: `Aún no guardaste títulos` y acción visible `Explorar películas y series`.
- Al retirar la última tarjeta, mover foco al botón Explorar; al retirar otra, moverlo a la tarjeta vecina.
- Un contenido retirado del catálogo conserva su favorito local. La interfaz solo puede mostrar su ficha o indicar disponibilidad con datos autorizados por el servidor.
- No mostrar títulos, imágenes ni datos adultos que el perfil no tenga permiso para consultar.

### Fichas y respuesta de acciones

- Película y serie comparten el botón `Añadir a Mi lista` / `Quitar de Mi lista`.
- Mientras se guarda: `Guardando…`, botón temporalmente deshabilitado para impedir dobles cambios.
- Confirmación breve: `<Título> se añadió a Mi lista` o `<Título> se quitó de Mi lista`.
- Fallo: `No pudimos actualizar Mi lista. Inténtalo otra vez`; conservar el estado anterior.
- Serie: guardar siempre el ID de la serie, nunca el del episodio enfocado.
- Reproducción y favorito son acciones independientes. Una ficha autorizada sin episodios reproducibles puede conservarse guardada, con el mensaje `No hay episodios disponibles por ahora`.

## 3. Tareas de implementación

### Tarea 1: reproducir y corregir favoritos de series

**Archivos:**

- `app/src/main/java/com/tecnocable/go/presentation/screens/home/HomeViewModel.kt`
- `app/src/main/java/com/tecnocable/go/domain/repository/FavoritesRepository.kt`
- `app/src/main/java/com/tecnocable/go/data/local/FavoritesStore.kt`
- `app/src/main/java/com/tecnocable/go/data/local/PreferencesFavoritesStore.kt`
- `app/src/main/java/com/tecnocable/go/data/remote/tv/LocalFavoritesRepository.kt`
- `app/src/test/java/com/tecnocable/go/presentation/screens/home/HomeViewModelTest.kt`

**Entrada:** perfil activo, catálogo permitido, conjunto de IDs persistidos. **Salida:** Mi lista reactiva con series y películas autorizadas; resultado visible de guardado.

- [ ] Crear una serie de prueba con `firstEpisodeId` válido, guardarla mediante `toggleFavorite(seriesId)` y abrir `MYLIST`. Verificar ID de serie y persistencia.
- [ ] Repetir con `firstEpisodeId = null`; demostrar explícitamente dónde se elimina la tarjeta.
- [ ] Repetir con una serie abierta desde Búsqueda para comprobar que su ID existe en el catálogo de Inicio y en el almacenamiento.
- [ ] Capturar durante reproducción perfil, ID solicitado, resultado del repositorio y presencia en el catálogo. No registrar tokens ni contraseñas.
- [ ] Separar la colección de series autorizadas de la colección usada para reproducción inmediata. Mi lista no debe depender únicamente de `firstEpisodeId`.
- [ ] Cuando un favorito no esté en la colección general, resolver su ficha con `SeriesRepository.getSeriesDetail(profileId, seriesId)` solo si se conoce que es una serie; conservar restricciones del servidor y cancelar al cambiar de perfil.
- [ ] Si la evidencia requiere guardar el tipo, introducir una referencia `(tipo, id)` con migración compatible del conjunto histórico. No asumir el tipo ni borrar IDs antiguos; resolverlos por coincidencia autorizada del catálogo.
- [ ] Renombrar parámetros `channelId` a `contentId` donde representan contenido genérico, conservando la clave DataStore histórica salvo migración explícita.
- [ ] Capturar el perfil al comenzar una operación y comprobarlo antes de publicar resultado: `if (activeProfileId != profileId) return@launch`.
- [ ] Añadir estado de operación por ID para evitar pulsaciones duplicadas y presentar éxito o error según `AppResult`.

Prueba esencial que debe añadirse a la infraestructura existente:

```kotlin
viewModel.toggleFavorite("series-one")
advanceUntilIdle()
viewModel.onTabSelected(TopNavTab.MYLIST)
val state = requireSuccess(viewModel.uiState.value)
assertTrue(state.sections.flatMap { it.items }.any {
    it is HomeContentItem.VodSeries && it.id == "series-one"
})
```

Ejecutar la variante real existente del módulo, consultando primero `./gradlew :app:tasks --all`; localizar las tareas `test…UnitTest` y ejecutar el filtro `--tests '*HomeViewModelTest'`. La prueba debe fallar con el caso reproducido y pasar con la corrección.

### Tarea 2: botón visible de Mi lista en series

**Archivos:** `presentation/screens/series/SeriesViewModel.kt`, `SeriesScreen.kt`, `presentation/navigation/TecnocableNavHost.kt`, `app/src/main/res/values/strings.xml`. Pruebas: crear `app/src/test/java/com/tecnocable/go/presentation/screens/series/SeriesViewModelTest.kt` si no existe y una prueba de pantalla en `app/src/androidTest/java/com/tecnocable/go/`.

**Entrada:** `seriesId`, perfil activo y `FavoritesRepository`. **Salida:** estado observado de favorito y callback de guardado en la ficha.

- [ ] Hacer que `SeriesViewModel` observe los favoritos del perfil y exponga `favorite`, `favoritePending` y el mensaje de resultado en su estado.
- [ ] Implementar `toggleFavorite()` usando el `seriesId` de la ruta; no conectar la ficha a un HomeViewModel que dependa de un back stack determinado.
- [ ] Añadir botón junto a las acciones de la serie con filas que se ajusten mediante `FlowRow`.
- [ ] Confirmar que Inicio refleja el cambio mediante el flujo de DataStore al volver.
- [ ] Cubrir alta, baja, error de escritura, doble pulsación y cambio de perfil durante el guardado.

### Tarea 3: cabecera adaptable y foco predecible

**Archivos:** `presentation/screens/home/components/TvTopNavigation.kt`, `presentation/screens/home/HomeScreen.kt`, `presentation/theme/ClientLayout.kt`, `presentation/theme/Spacing.kt`. Pruebas: `app/src/androidTest/java/com/tecnocable/go/ClientLayoutScreenTest.kt` y `HomeScreenTest.kt`.

**Entrada:** ancho y alto disponibles, pestaña actual y perfil. **Salida:** disposición de una o dos filas y navegación completa por mando.

- [ ] Extraer el grupo Buscar–Perfil dentro de la cabecera, con separación propia de 16/24 dp.
- [ ] Aplicar una fila desde 760 dp y dos filas por debajo; medir su altura en lugar de restar 64 dp en Home.
- [ ] Desplazar la fila de pestañas a la seleccionada al cambiar de sección y a la enfocada al navegar.
- [ ] Configurar izquierda/derecha dentro de cada grupo; abajo hacia filtros o primera acción visible; arriba hacia el control válido más cercano.
- [ ] Si Mi lista está vacía, abajo debe enfocar Explorar y no un `heroPlayRequester` inexistente.
- [ ] Cambiar búsqueda de cabecera a `onOpenSearch(state.currentTab)`; Películas abre Películas y Series abre Series.
- [ ] Conservar las etiquetas semánticas `home-search`, `home-account` y `home-tab-*` para comprobar foco y posiciones.

Geometría propuesta para la regla de adaptación:

```kotlin
val twoRows = maxWidth < 760.dp
val actionsGap = if (maxWidth < 960.dp) 16.dp else 24.dp
```

No basar el orden de foco únicamente en la proximidad visual: verificar toda la secuencia con eventos D-pad.

### Tarea 4: presentación clara de Mi lista y búsqueda

**Archivos:** `HomeScreen.kt`, `HomeViewModel.kt`, `presentation/screens/search/SearchScreen.kt`, `presentation/screens/home/components/ChannelRail.kt`, `ChannelPosterCard.kt`, `app/src/main/res/values/strings.xml`.

- [ ] Añadir encabezado y contador coherentes con el perfil actual.
- [ ] Diseñar lista vacía y errores como estados diferentes: un fallo de catálogo nunca debe anunciar que no existen favoritos.
- [ ] Restablecer foco tras quitar una tarjeta; conservarlo al volver de su ficha.
- [ ] Mantener filtros activos de búsqueda visibles y permitir Borrar y Volver sin perderse en el teclado.
- [ ] Mostrar títulos de tarjeta en máximo dos líneas; botones y metadatos en una línea cuando sea posible.
- [ ] Mantener fondo `StreamingBlack`, tarjetas `StreamingSurface`, foco `StreamingRaised`, textos claros y cian para selección.
- [ ] Revisar destacado y tarjetas en pantalla baja: la información y los botones deben caber sin desplazar la navegación fuera de pantalla.
- [ ] Comprobar Inicio, Películas, Series, Canales, Mi lista, Búsqueda, ficha y cuenta con los mismos márgenes y estados de foco.

### Tarea 5: validación y entrega

- [ ] Ejecutar pruebas unitarias de favoritos y ViewModel; compilar las variantes de cliente utilizadas antes de instalar.
- [ ] Verificar en emulador TV y televisor real. Guardar capturas actuales en `docs/superpowers/plans/client-mi-lista-cabecera-2026-10-04/` durante la implementación.
- [ ] Comprobar tamaños disponibles de 480×800, 960×540 y 1280×720 dp, más una ventana baja; registrar también la densidad del dispositivo.
- [ ] Recorrer todo con mando: cabecera → filtros → tarjeta → ficha → guardar → volver → Mi lista → quitar.
- [ ] Reiniciar la aplicación y cambiar de perfil para comprobar persistencia y aislamiento.
- [ ] Revisar capturas con foco en Buscar y perfil: sin superposición, recorte ni áreas pegadas.
- [ ] Documentar variante, versión instalada, dispositivo y pruebas ejecutadas; indicar limitaciones de sincronización local.

## 4. Matriz de aceptación

| Caso | Resultado requerido |
| --- | --- |
| Guardar serie desde Inicio | Aparece una sola vez en Mi lista. |
| Guardar serie desde su ficha abierta desde búsqueda | Guarda el ID de serie y aparece al volver. |
| Serie con primer episodio ausente | La disponibilidad se distingue del estado guardado; sin botón de reproducción engañoso. |
| Película y serie guardadas | Ambas aparecen con etiqueta de tipo. |
| Reiniciar aplicación | Los favoritos del mismo perfil permanecen. |
| Cambiar de perfil | Cada perfil ve sus favoritos permitidos; una operación anterior no contamina el nuevo. |
| Fallo de DataStore | Mensaje visible y estado anterior conservado. |
| Quitar última tarjeta | Estado vacío y foco en Explorar. |
| Serie despublicada o bloqueada por madurez | No se filtran datos restringidos; no se borra silenciosamente la selección local. |
| Buscar desde Series | Filtro Series seleccionado al abrir búsqueda. |
| Buscar y perfil enfocados | Separación suficiente y contorno completo. |
| Pantalla estrecha | Dos filas, todas las pestañas alcanzables. |
| Pantalla baja | Acciones y contenido inicial utilizables sin recortes. |

## 5. Orden de trabajo y cierre

1. Reproducir y corregir favoritos de series.
2. Incorporar acción visible en la ficha y confirmaciones de guardado.
3. Mejorar cabecera y recorrido del foco.
4. Pulir Mi lista, búsqueda y coherencia visual.
5. Validar en emulador y televisor y entregar la versión del cliente.

El trabajo se acepta cuando guardar una serie puede comprobarse visualmente al abrir Mi lista, los favoritos persisten por perfil y Buscar y Perfil resultan independientes y cómodos de usar en todos los anchos comprobados.
