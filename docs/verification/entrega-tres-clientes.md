# Entrega de los tres clientes TV

## Estado de los instaladores LAN (23 de noviembre de 2026)

| Plataforma | Archivo que se entrega | Estado en esta máquina |
| --- | --- | --- |
| LG webOS | `webos/artifacts/com.tecnocable.go.webos_0.1.0_all.ipk` | Generado para `http://192.168.6.39:8088`. SHA-256: `9CDFAA992FD92C6B36F27BD7295C4CC59C0FC779DEFBC5DA7687FED634FE442F`. |
| Samsung Tizen | `.wgt` firmado | El build web LAN existe en `tizen/dist`. Al montar temporalmente la unidad `T:`, la CLI reconoce el perfil `Tecnocable`, pero la firma se detiene en `Author password`: faltan los archivos de contraseña referidos por el perfil. No hay WGT firmado para entregar. |
| Android TV | `app-lan-debug.apk` | La compilación Gradle falla al generar clases del catálogo por un error de acceso a archivos de Windows. El APK `staging` existente usa la dirección del emulador y no sirve como instalador LAN. |

Los instaladores LAN son para pruebas en dispositivos conectados a la misma red que el servidor. Para las tiendas se requiere una API HTTPS pública, pruebas en televisores reales y artefactos de publicación firmados. El panel Tecnocable `/admin/` no sustituye los portales de publicación.

## Publicación oficial

1. **Samsung:** crear la app en [Samsung TV Seller Office](https://developer.samsung.com/tv-seller-office/application-publication-process.html), subir el `.wgt` firmado en **Applications > App Package**, completar imágenes, idiomas, países y datos de prueba; solicitar distribución en **Applications > Distribute**. [Guía de carga](https://developer.samsung.com/tv-seller-office/guides/applications/registering-application.html).
2. **LG:** registrarse como vendedor y enviar el `.ipk` junto con imágenes, escenario de uso y lista de verificación en [LG Seller Lounge](https://webostv.developer.lge.com/distribute/app-approval-process). LG hace revisión funcional y de contenido.
3. **Android TV:** generar y firmar un **AAB** de producción; crear una versión en [Google Play Console](https://support.google.com/googleplay/android-developer/answer/13295490), habilitar Android TV y enviar la app a revisión. Un APK de depuración sirve para pruebas privadas, no para publicación.

## Cierre antes de enviar al jefe

- Conseguir un perfil Samsung que la CLI de Tizen reconozca y generar el WGT firmado.
- Resolver el error de acceso de Gradle y generar el APK LAN; instalarlo en una TV Android para comprobar inicio, inicio de sesión y reproducción.
- Instalar el IPK en una TV LG real y comprobar inicio, inicio de sesión y reproducción.
- Confirmar que las tres TVs alcanzan `192.168.6.39:8088` desde la LAN.
