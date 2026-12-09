# Revisión de seguridad y publicación de los clientes TV

Revisado el 23-11-2026 contra los criterios de Samsung Tizen, LG webOS y Android TV. Este documento es una revisión técnica del código; no reemplaza la certificación ni las pruebas de los fabricantes.

## Cambios aplicados

- **webOS y Tizen:** el refresh token ya no se guarda en claro. Se cifra con AES-GCM mediante una clave no exportable de Web Crypto, guardada como `CryptoKey` en IndexedDB. La app elimina el token antiguo en texto plano al encontrarlo y conserva el número de versión de la base para permitir rollback. Si el motor de una TV no ofrece Web Crypto/IndexedDB seguro, la sesión sigue funcionando en memoria y se vuelve a pedir inicio de sesión al cerrar la app.
- **Tizen:** se eliminó `<access origin="*">`. Cada build genera permisos de red para el origen de API y para los orígenes adicionales declarados en `VITE_TIZEN_ALLOWED_ORIGINS`, sin comodín de subdominios. Los builds de producción requieren lista explícita y HTTPS.
- **Android:** tokens y grants usan Android Keystore/AES-GCM; Android Backup está desactivado y el manifest de producción no permite HTTP. Los sabores LAN/emulador solo permiten HTTP hacia `192.168.6.39` y `10.0.2.2`, respectivamente.
- **Credenciales del proveedor:** el cliente TV solo habla con la API Go. Los secretos PHP/WhatsApp permanecen en el backend y no se compilan en webOS, Tizen ni Android.

## Verificaciones necesarias en los televisores

- [ ] Verificar en el webOS más antiguo que se vaya a soportar que Web Crypto funciona bajo el esquema `file://`; si no funciona, confirmar el flujo de volver a iniciar sesión después de reiniciar la app.
- [ ] Comprobar login/logout, vencimiento de sesión, recuperación ante pérdida de red, borrado de datos al desinstalar y ausencia de tokens/contraseñas en logs.
- [ ] Samsung: confirmar que `config.xml` contiene solo los hosts usados por API, imágenes y medios; comprobar reconexión de red, inicio menor de 10 s, Return/Home, multitarea, AVPlay, subtítulos y permisos en el pretest.
- [ ] LG: completar la versión vigente del self-checklist, escenario UX, navegación con D-pad y cursor Magic Remote, estados de foco/carga y reproducción por modelo.
- [ ] Android TV: revisar el AAB firmado en Play Console, navegación con D-pad/Back, banner e icono Leanback, credenciales de revisión, 32/64 bits y compatibilidad de página de 16 KB.
- [ ] Probar que credenciales de prueba no viajan por HTTP fuera de la LAN de pruebas. HTTP en una LAN permite que otro equipo de esa red intercepte o altere el tráfico; no usar cuentas de clientes ni distribuir esos builds como servicio público.

## Puertas no cerradas

- La base LAN usa HTTP; es solo para pruebas en una red controlada. La publicación requiere un origen público HTTPS con certificado válido y todas las URLs de streaming permitidas explícitamente.
- Falta publicar política de privacidad y completar las declaraciones de datos de cada tienda.
- Falta documentar los derechos territoriales de todo el catálogo y preparar credenciales de revisión de prueba.
- `npm audit` reporta avisos en el árbol de herramientas de desarrollo: el análisis completo mostró 13 (6 moderados, 4 altos, 3 críticos), ubicados en dependencias anidadas de `@webos-tools/cli` y Vitest/Tinypool. No forman parte de los bundles TV. Quitar el aviso crítico de Tinypool requiere actualizar Vitest 3 a la versión mayor 5 y volver a probar el conjunto; no forcé ese cambio sin poder validar el conjunto en esta máquina.
- No se ejecutó un build Android en este checkout porque Gradle falla al generar sus accessors por `AccessDeniedException` en su JAR de distribución, antes de compilar el código de la app.
- No se generó WGT firmado en este checkout porque el SDK Tizen no encontró un perfil de firma disponible.

## Criterios consultados

- [Samsung Launch Checklist](https://developer.samsung.com/tv-seller-office/checklists-for-distribution/launch-checklist.html): paquete firmado, configuración/privilegios, capturas, política de privacidad cuando se recaban datos, contacto y cuenta para pruebas.
- [Samsung Development Checklist](https://developer.samsung.com/smarttv/develop/development-checklist/development-checklist.html): cuentas, conexión, reproducción, multitarea, rendimiento y privilegios; su guía da un máximo de 10 s para mostrar la primera página.
- [LG App Self Checklist](https://webostv.developer.lge.com/distribute/app-self-checklist): navegación por mando y cursor, foco visible, datos de credenciales en almacenamiento seguro o cifrado, y checklist cumplimentado para la entrega.
- [Android TV Quality](https://developer.android.com/docs/quality-guidelines/tv-app-quality): Leanback launcher, icono/banner, navegación D-pad, ejecución estable, AAB, capturas y credenciales de revisión; desde 1-08-2026 exige 32/64 bits y páginas de 16 KB.
- [Android Network Security Configuration](https://developer.android.com/privacy-and-security/security-config): limitar HTTP a los destinos de depuración necesarios y mantener HTTPS para el resto.

Foros de desarrolladores muestran reportes anecdóticos de rechazo por pantalla negra, instalación o diferencias entre emulador y televisor. No son reglas oficiales; respaldan la necesidad de probar en los modelos/firmwares declarados y entregar pasos de reproducción precisos.
