# Plan de recuperación de emuladores Tizen y webOS

## Implementación del 13 de noviembre de 2026

Los dos clientes ya se ejecutan simultáneamente en **Samsung TV Web Simulator** y **webOS TV 26 Simulator**. Ambos mostraron la pantalla de acceso de Tecnocable GO con la dirección `192.168.6.39:8088`. Se cerraron y se volvieron a abrir con los lanzadores siguientes; ambos terminaron correctamente:

```powershell
powershell -ExecutionPolicy Bypass -File scripts/run-webos-simulator.ps1
powershell -ExecutionPolicy Bypass -File scripts/run-tizen-web-simulator.ps1
```

Para actualizar los clientes después de cambiar el código:

```powershell
npm --prefix webos run build
npm --prefix tizen run build
powershell -ExecutionPolicy Bypass -File scripts/package-tizen-local.ps1
powershell -ExecutionPolicy Bypass -File scripts/run-webos-simulator.ps1
powershell -ExecutionPolicy Bypass -File scripts/run-tizen-web-simulator.ps1
```

La firma Tizen pide las contraseñas de autor y distribuidor de forma interactiva. Al terminar, el script restaura `sdk.info`. No contiene contraseñas. Los lanzadores usan una unidad temporal `T:` que debe estar libre o apuntar a este proyecto.

La causa inmediata del cierre de webOS fue el proceso gráfico de Chromium: el registro indicó `GPU process isn't usable`. El lanzamiento con `--in-process-gpu` abre la app; el perfil local queda en `.tools/lg-recovery-profile`. El simulador Samsung requería un perfil escribible y `--use-angle=d3d11`; instaló el WGT y abrió la aplicación desde su lanzador.

La **VM completa de Tizen 10** sigue pendiente. Se respaldó su disco y configuración en `.tools/tizen-recovery-backup`. Se reinició y se probó con renderizado por software, pero esa combinación no inicializó los dispositivos de TV; la configuración original se restauró. Su ventana continúa sin mostrar una imagen verificable y la instalación por SDB falla. Además, `device-profile.xml` del certificado Samsung contiene un certificado PEM, no un documento XML, lo que explica el error de análisis de `install-permit`. La solución exige regenerar correctamente ese perfil con la extensión oficial de certificados y volver a validar la VM. El simulador web permite probar interfaz y navegación; no sustituye las pruebas de AVPlay, codecs y DRM en una TV o VM Tizen funcional.

Quedan sin verificar el arranque después de reiniciar Windows, la navegación posterior al inicio de sesión y la actualización de portadas en ambos clientes desde una misma modificación del panel. Estas verificaciones requieren una sesión de prueba con una cuenta válida.

## Objetivo y criterios de aceptación

Abrir simultáneamente los dos entornos gráficos, ejecutar la versión actual de Tecnocable GO en cada uno y comprobar que ambos consultan la API configurada y muestran las portadas. Repetir el arranque tras cerrar los simuladores y reiniciar Windows. Registrar versiones, comandos y resultados para que el procedimiento sea reproducible.

Una compilación o un dispositivo visible en SDB no bastan para dar el trabajo por terminado: se necesita ver la aplicación en cada ventana, navegar y comprobar una portada real. La estabilidad absoluta no puede garantizarse en todas las máquinas; se documentarán los límites observados y las pruebas realizadas.

## Estado inicial antes de la recuperación

- Tizen: SDB detecta `emulator-26101`. Existe `tizen/dist/Tecnocable GO.wgt`, firmado con el perfil local. El intento de autorización devolvió un error de análisis de `device-profile.xml` y la instalación posterior falló. Todavía no se ha identificado la ubicación o el contenido exacto que provocó ese error.
- webOS: existe `webos/artifacts/com.tecnocable.go.webos_0.1.0_all.ipk`. El proceso del simulador se cerró después de arrancar; registros anteriores muestran errores de acceso de Crashpad, pero no demuestran que sean la causa del cierre.
- Los clientes se compilaron apuntando a `http://192.168.6.39:8088`. Esa dirección requiere acceso desde la máquina y desde cada entorno de TV. Confirmar antes de cada prueba que continúa siendo la dirección deseada.

## 1. Preparación y respaldo

1. Inventariar versiones de Windows, arquitectura, memoria, espacio libre, virtualización, controladores gráficos, Node, SDK Tizen, extensión Samsung TV y simulador webOS. Comprobar requisitos de las versiones instaladas con la documentación oficial antes de actualizarlas.
2. Registrar procesos, ventanas, dispositivos SDB y configuraciones de simulador existentes; identificar cuáles corresponden a cada entorno antes de detenerlos.
3. Respaldar configuraciones locales del SDK, perfiles de emulador y certificados fuera de Git, con permisos restringidos. Verificar que el respaldo se puede leer. No registrar contraseñas ni claves en archivos de diagnóstico.
4. Confirmar conectividad de la máquina a `/health/ready` y a una imagen real del proxy del servidor. Registrar código HTTP, tipo de contenido y dirección probada.
5. Comprobar que las carpetas de trabajo, temporales y perfiles del usuario permiten lectura y escritura. Reservar una ruta sin espacios para herramientas que fallen al interpretar rutas; comprobar antes que la unidad o carpeta elegida no está ocupada.

## 2. Diagnóstico común de ventanas y procesos

1. Iniciar cada ejecutable desde una sesión gráfica interactiva de Windows y registrar su PID, código de salida, argumentos y directorio de trabajo. Comprobar si crea ventana visible y si permanece activo después de un minuto.
2. Revisar registros recientes de la aplicación, el Visor de eventos y los permisos de sus carpetas de perfil y temporales. Comparar la hora del fallo con cada entrada; no atribuir el cierre a Crashpad sin una prueba que lo vincule.
3. Identificar procesos antiguos o instancias únicas que impidan una segunda ventana. Cerrar únicamente los procesos identificados de los simuladores después de guardar cualquier trabajo abierto.
4. Comprobar aceleración gráfica, acceso a la sesión de escritorio y compatibilidad con virtualización. Probar primero la configuración normal y después, si procede, una configuración gráfica alternativa documentada. Registrar el resultado de cada cambio.

## 3. Recuperación de Samsung Tizen

1. Comprobar que el dispositivo detectado corresponde a la ventana esperada y que ha terminado de iniciar. Registrar nombre, versión de imagen y estado de SDB; si está conectado sin ventana, investigar el proceso gráfico y sus registros.
2. Ejecutar la CLI desde una ruta sin espacios y comprobar `sdk.info`, la ruta del SDK y la ruta de datos. Evitar editar la configuración original sin respaldo; restaurar cualquier ajuste temporal al finalizar.
3. Localizar el origen efectivo del `device-profile.xml` que intenta leer `install-permit`. Capturar el contexto completo del error y comprobar si el SDK lee un archivo local, un archivo generado o una respuesta del dispositivo. Inspeccionar su codificación y contenido sin publicar datos sensibles.
4. Reparar o regenerar únicamente el componente identificado mediante las herramientas oficiales de Tizen Studio y Samsung TV Extension. Verificar que la extensión y la imagen del emulador sean compatibles. Repetir la autorización y conservar su salida.
5. Usar el perfil de firma existente y el WGT firmado; si hay que reconstruirlo, introducir la contraseña interactivamente sin guardarla en scripts, comandos ni registros. Verificar la firma y el identificador de la aplicación.
6. Instalar el WGT en el dispositivo identificado. Si falla, recoger el código y los registros del gestor de paquetes y comprobar firma, fecha del emulador, permisos y compatibilidad del certificado con el dispositivo. Abrir `TCGO000001.TecnocableGO` y confirmar visualmente la aplicación.
7. Si persiste el fallo, crear un emulador nuevo con una imagen compatible y registrar su identificador para el certificado Samsung cuando corresponda. Repetir autorización, instalación y ejecución sin borrar todavía el emulador anterior.
8. Como última alternativa, reinstalar Tizen Studio y Samsung TV Extension en una ubicación sin espacios, restaurar el perfil desde el respaldo y crear una VM nueva. Desinstalar la instalación anterior solo después de verificar el respaldo y el funcionamiento de la nueva.

## 4. Recuperación de LG webOS

1. Registrar versión y ruta del simulador, comando exacto, directorio de trabajo, perfil de usuario, PID y código de salida. Iniciarlo con una carpeta de aplicación válida y comprobar si aparece la ventana y permanece abierta.
2. Reunir registros nuevos y eventos de Windows de ese arranque. Comprobar permisos del perfil, carpetas temporales y componente de informes de fallos. Probar un perfil nuevo en una carpeta con permisos de escritura y comparar el resultado.
3. Probar el simulador en una ruta sin espacios y con la configuración gráfica admitida por esa versión. Cambiar una sola variable por intento y registrar el resultado. No desactivar protecciones del sistema como solución permanente.
4. Confirmar el procedimiento de la versión instalada para abrir el directorio `webos/dist` o instalar el IPK: el simulador y un emulador o televisor con CLI pueden utilizar flujos distintos. Ejecutar el flujo adecuado y verificar visualmente la versión recién compilada.
5. Si continúa cerrándose, instalar una copia limpia de una versión compatible del simulador desde la fuente oficial, en una carpeta nueva. Probar primero una aplicación mínima oficial y después Tecnocable GO para localizar el fallo.
6. Si la instalación limpia falla también con la aplicación mínima, investigar dependencias de Windows, gráficos y perfil de usuario; probar una sesión de Windows nueva o una máquina de desarrollo separada si es necesario. Mantener los datos anteriores hasta verificar la sustitución.

## 5. API, portadas y actualización sincronizada

1. Confirmar en ambos clientes compilados la dirección de API configurada y que el emulador puede acceder a ella. Comprobar que la API responde desde la misma red utilizada por los simuladores.
2. En el panel administrativo, guardar o actualizar una película de prueba con portada válida. Comprobar que la respuesta del catálogo contiene una URL accesible desde ambos clientes y que el recurso devuelve una imagen.
3. Abrir o actualizar el catálogo en cada cliente y observar la misma película y portada. Medir cuándo aparece el cambio y revisar solicitudes, errores y caché si no coincide. Definir e implementar el mecanismo de refresco necesario según el comportamiento observado.
4. Repetir con una portada modificada para comprobar la invalidación de caché; verificar también el comportamiento ante una imagen que no esté disponible.

## 6. Verificación final y entrega

- [ ] Samsung: ventana visible, aplicación instalada y abierta, navegación funcional y portada cargada.
- [ ] LG: ventana visible, aplicación actual abierta, navegación funcional y portada cargada.
- [ ] Ambos abiertos al mismo tiempo y conectados a la API prevista.
- [ ] Un cambio del panel aparece en ambos dentro del intervalo de actualización acordado y comprobado.
- [ ] Cierre y reapertura de ambos; repetición después de reiniciar Windows.
- [ ] Documentación de versiones, rutas, comandos de arranque, actualización e instalación, registros y solución de problemas frecuentes, sin credenciales.
- [ ] Respaldos y configuración temporal revisados; configuración original restaurada cuando corresponda.

## Orden de ejecución

Completar primero el inventario y los respaldos. Diagnosticar Tizen y webOS por separado hasta conseguir ventanas estables; después instalar y abrir cada cliente. Finalmente comprobar simultaneidad, API, portadas, cambios desde el panel y arranque tras reinicio. Pasar a reinstalaciones o a una máquina separada solo cuando los registros y las pruebas anteriores indiquen que son necesarias.
