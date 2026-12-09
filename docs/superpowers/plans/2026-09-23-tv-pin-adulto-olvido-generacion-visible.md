# PIN adulto en TV: hacer visibles «Generar» y «Olvidé»

## Diagnóstico comprobado

- `ProfileManagementScreen.kt`: la lista muestra «Cambiar PIN de contenido adulto» para todos los casos y solo muestra «Generar PIN adulto» si `canGenerateAdultPin` es verdadero. No hay «Olvidé» en la lista. Los botones por perfil «Generar PIN 18+» y «Olvidé el PIN 18+» sí existen, pero únicamente dentro del editor de un perfil ADULT **ya guardado**, debajo de nombre, color, Guardar/Cancelar y controles de PIN de entrada. La pantalla usa una columna desplazable y no señala que haya más opciones debajo.
- `ProfileManagementViewModel.kt`: `startPinChange()` crea un borrador sin ID y pide el PIN actual. `cancelPinEntry()` siempre publica ese borrador como editor normal. En el emulador, al volver del diálogo «Ingresa el PIN actual» apareció «Crear perfil»: el comportamiento coincide con el código. `reload()` decide el botón global «Generar» con `parentalRepository.getSettings().pinConfigured`, mientras el editor se guía por `Profile.adultPinConfigured`.
- `RemoteProfileManagementRepository.kt`: las operaciones por perfil `generateAdultPin(profileId)`, `regenerateAdultPin(profileId, dni, password)` y `setAdultPin(profileId, ...)` ya existen. La ruta global `setPin()` resuelve un perfil adulto desde la sesión y puede ser ambigua si el activo no es el Adulto deseado. `TecnocableGoTvApi.kt` reutiliza `POST /v1/parental/pin/generate` con `X-Profile-ID`; para regenerar adjunta DNI y clave. No hace falta un endpoint nuevo para esta corrección.
- `ProfileManagementScreenTest.kt` prueba el botón global de generación y el PIN pad, pero no comprueba que un Adulto configurado muestre recuperación ni que sea alcanzable con el mando. `ProfileManagementViewModelTest.kt` prueba la recuperación por perfil a nivel de ViewModel, no su descubribilidad en TV.

**Causa principal:** la recuperación está enterrada en un editor desplazable, mientras la acción prominente de la lista abre el flujo de cambio que exige conocer el PIN actual. Hay además un fallo reproducible de retorno al cancelar ese flujo. No se ha demostrado que falte la API de recuperación. La accesibilidad exacta del botón inferior con D-pad en todas las resoluciones sigue **NO VERIFICADA**.

## Objetivo y alcance

Desde «Administrar perfiles», una persona debe poder identificar en la tarjeta de cada Adulto si su PIN 18+ está configurado, entrar y ver de inmediato «Generar PIN 18+» o «Olvidé el PIN 18+», según corresponda. Recuperar exige DNI y clave de la cuenta; no exige el PIN anterior. PIN de entrada y PIN 18+ continúan separados. Corregir solo Android TV y sus pruebas; sin migración, PHP, React ni cambio de API Go.

## Plan de implementación (TDD; detenerse tras validar cada tarea)

### 1. Pruebas de navegación y estados, primero en rojo

**Archivos:** `app/src/androidTest/java/com/tecnocable/go/ProfileManagementScreenTest.kt`, `app/src/test/java/com/tecnocable/go/presentation/screens/profiles/ProfileManagementViewModelTest.kt`.

- Caso Adulto sin PIN: tarjeta identifica «Sin configurar»; al abrir editor, «Generar PIN 18+» aparece en la primera zona visible y recibe foco por D-pad. No aparece «Olvidé».
- Caso Adulto con PIN: tarjeta identifica «Configurado»; al abrir editor, «Olvidé el PIN 18+» y «Cambiar PIN 18+» son accesibles por D-pad sin recorrer las opciones de avatar y PIN de entrada. No aparece «Generar».
- Caso KIDS/TEEN: ninguna acción de PIN 18+.
- Al cancelar un diálogo PIN abierto desde una lista, volver a lista; al cancelar desde editor, volver a ese mismo editor y perfil. Añadir prueba del error observado «Crear perfil».
- Probar foco/scroll en emulador TV 720p y 1080p, además de assertions Compose. No confundir `assertExists()` con visibilidad real: verificar `assertIsDisplayed()` o captura/recorrido D-pad donde corresponda.

### 2. Aclarar la lista y eliminar la ruta global ambigua

**Archivos:** `app/src/main/java/com/tecnocable/go/presentation/screens/profiles/ProfileManagementScreen.kt`, `ProfileManagementViewModel.kt`, `app/src/main/res/values/strings.xml`, tests anteriores.

- En `ManagementProfileCard`, mostrar para ADULT «PIN 18+: Configurado/Sin configurar» y una indicación corta «Selecciona para gestionar». Mantener borde cyan y foco existente.
- Quitar de la lista el botón global «Cambiar PIN de contenido adulto», que exige el PIN actual y no identifica el perfil destino. Dejar las acciones por perfil en el editor. Revisar si el botón global «Generar PIN adulto» debe retirarse para evitar dos rutas de estado divergentes; conservar únicamente generación por `profileId` explícito si las pruebas confirman que cubre el primer Adulto. Actualizar o retirar pruebas del flujo global obsoleto, sin borrar cobertura útil de `setAdultPin(profileId, ...)`.
- No cambiar el `ProfileManagementRepository` ni el contrato HTTP salvo que las pruebas descubran dependencia real. Cualquier eliminación de método global se limita a usos comprobados; no hacer refactor general.

### 3. Priorizar acciones de PIN 18+ en el editor

**Archivos:** `ProfileManagementScreen.kt`, tests de pantalla.

- Para ADULT guardado, mover el bloque «PIN de canales 18+» inmediatamente bajo el título/estado, antes de nombre, color, Guardar/Cancelar y PIN de entrada. Mostrar una sola acción principal contextual: «Generar» si no configurado; «Olvidé / Regenerar» y «Cambiar» si configurado.
- Al abrir recuperación, enfocar DNI y llevarlo a la zona visible (`BringIntoViewRequester` o disposición equivalente). Permitir Back/cancelar sin perder el perfil ni filtrar la clave. Conservar el aviso `DEV_ONLY_NOT_SENT` solo como prueba, sin decir que WhatsApp entregó un mensaje real.
- Confirmar con mando que Enter ejecuta la acción esperada, Up/Down no salta al contenido posterior y el foco vuelve a la acción al cerrar el formulario.

### 4. Estado y retorno correctos

**Archivos:** `ProfileManagementViewModel.kt`, `ProfileManagementScreen.kt`, tests ViewModel/pantalla.

- Si se mantiene alguna entrada al PIN pad desde lista, registrar su origen y hacer que `cancelPinEntry()` vuelva a la lista. Si se elimina esa entrada, simplificar la ruta y probar que el PIN pad por perfil vuelve al mismo editor.
- Guiar la visibilidad por `Profile.adultPinConfigured` del perfil concreto; tras generar/regenerar, actualizar estado y mensaje del mismo perfil. Evitar usar el ajuste global `ParentalSettings.pinConfigured` para decidir si cada Adulto puede generar su PIN.
- Traducir errores: credenciales incorrectas, sesión/grant vencido, red/no entrega y PIN ya configurado; el usuario debe saber cuál ocurrió sin recibir el PIN en logs ni en producción.

### 5. Validación final de esta corrección

**Comandos previstos:** pruebas unitarias específicas de `ProfileManagementViewModelTest`, pruebas instrumentadas específicas de `ProfileManagementScreenTest`, luego `:app:compileDebugKotlin` y recorrido manual en emulador con D-pad. Resumir resultados, no logs completos.

**Escenarios:** primer Adulto sin PIN → Generar; Adulto con PIN olvidado → DNI/clave correctos → regeneración; DNI/clave erróneos → error y PIN anterior intacto; KIDS/TEEN → sin acciones; PIN de entrada del perfil no cambia; Back vuelve al perfil adecuado; emulador 720p/1080p muestra CTA y foco; `DEV_ONLY_NOT_SENT` no se presenta como WhatsApp enviado.

## Criterios de aceptación

1. Las acciones para crear o recuperar el PIN 18+ son visibles y alcanzables en TV desde un Adulto concreto, sin conocimiento del PIN anterior para recuperar.
2. Nunca aparece «Crear perfil» al cancelar el cambio del PIN de un perfil existente.
3. No se ofrece PIN 18+ a perfiles KIDS/TEEN ni se mezcla con el PIN de entrada.
4. No hay botón global ambiguo que pueda operar sobre otro perfil activo.
5. La app distingue generación DEV de entrega real; no expone claves ni PIN en producción.
6. No cambian backend, base de datos, navegación general ni reproducción.

## Riesgo y condición externa

La entrega real por WhatsApp sigue bloqueada hasta disponer del proveedor; esta corrección no la simula. Si el backend de pruebas responde `DEV_ONLY_NOT_SENT`, la TV debe mostrarlo claramente para poder verificar el PIN sin atribuirlo a WhatsApp. La disponibilidad de DNI/clave válidos del gateway PHP debe verificarse en integración; no se inventan credenciales.
