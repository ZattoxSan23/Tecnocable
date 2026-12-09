# Tecnocable GO: preparación para tiendas TV

Revisión documental y del repositorio: 24-11-2026; actualización de la API de baja: 25-11-2026. Alcance: código local y documentación oficial; no se accedió a las cuentas de Frank ni al servidor de producción. **Estado global: no apto aún para enviar a certificación.** La API de baja lógica está en código local, pendiente de pruebas tras el cambio y de conexión al formulario HTTPS de Frank. Esta baja no elimina datos personales.

## A. Resumen ejecutivo

| Cliente | Estado comprobado | Bloqueo principal |
| --- | --- | --- |
| Samsung Tizen | Bundle LAN generado; `tizen/public/config.xml` declara Internet y los orígenes se generan sin comodín. | No existe WGT de producción firmado. El perfil local `Tecnocable` aparece en la CLI al montar `T:`, pero la firma solicita la contraseña de autor. Partner Seller para Perú y cuenta de Frank **no verificados**. |
| LG webOS | IPK LAN generado en `webos/artifacts/`; `appinfo.json` define id, iconos y versión. | IPK usa API LAN; cuenta Seller Lounge **no verificada**; pruebas en TV y self-checklist pendientes. |
| Android TV | Manifest Leanback, Internet, backup desactivado y HTTP desactivado para producción. | No hay AAB firmado de producción; Gradle falla antes de compilar con `AccessDeniedException` sobre `gradle-core-api-9.4.1.jar`. Cuenta Google indicada por Frank, **sin verificación independiente**. |

Riesgos críticos: la API de baja aún no está desplegada ni existe una URL web pública para solicitarla; no hay política de privacidad ni términos publicados verificados; el origen LAN `192.168.6.39:8088` no es accesible para revisores externos; falta expediente de derechos de distribución del catálogo. El dominio `vodtc.tecnocablegestion.com` respondía por HTTP en el puerto 8088 dentro de la LAN, pero no por HTTPS/443 al revisarlo el 23-11-2026. Esta comprobación no prueba el DNS público exterior.

No confundir revisión de tienda con auditoría integral del código: las tiendas reciben el paquete, datos de la ficha y credenciales de revisión; no se ha encontrado un requisito general de entregarles el repositorio o acceso administrativo a la base de datos. Samsung describe pretest y revisión; LG describe pretest, pruebas funcionales y de contenido; Google documenta revisión de políticas. No hay evidencia oficial de que las tres decisiones sean tomadas solo por IA. [Samsung](https://developer.samsung.com/tv-seller-office/application-publication-process.html), [LG](https://webostv.developer.lge.com/distribute/app-approval-process), [Google](https://support.google.com/googleplay/android-developer/answer/9859751).

No hay espera obligatoria oficial de dos o tres meses en Google Play. Google indica que algunas revisiones pueden tardar horas o hasta siete días, y más en casos excepcionales; una cuenta personal nueva puede necesitar 12 evaluadores durante 14 días antes de solicitar acceso a producción, con una revisión adicional que normalmente toma siete días o menos. [Revisión](https://support.google.com/googleplay/android-developer/answer/9859654), [cuentas personales nuevas](https://support.google.com/googleplay/android-developer/answer/14151465).

## B. Matriz de cumplimiento

| Requisito | Plataforma | Estado | Evidencia | Acción necesaria | Prioridad |
| --- | --- | --- | --- | --- | --- |
| Baja lógica de cuenta y solicitud de supresión | Android TV; recomendable en las tres | Parcial | Código local desactiva acceso y registra solicitud; no ejecuta supresión de datos. Google exime a Android TV de la ruta dentro de la app cuando aplica la política de cuentas | Aprobar retención, implementar resolución real de solicitudes, conectar formulario HTTPS y publicar URL web | Crítica |
| Separación entre cuenta VOD y contrato de telecomunicaciones | Todas | Parcial | La baja lógica GO modifica solo el estado local y bloquea la resincronización; no toca contratos PHP | Definir propietario y alcance de cada dato para atender solicitudes de supresión | Crítica |
| Política de privacidad pública y declaración de datos | Todas | Pendiente | No se verificó URL publicada ni formulario de tiendas | Aprobar texto legal, publicar URL HTTPS, declarar datos reales | Crítica |
| Derechos de explotación audiovisual por título y territorio | Todas | No verificado | No se encontró dossier de licencias por obra en esta revisión | Inventario de titular, licencia, territorio Perú, plazo y evidencia | Crítica |
| API y medios HTTPS accesibles a QA | Todas | Pendiente | Configuración LAN; HTTPS/443 no respondió desde este equipo el 23-11-2026 | Publicar acceso controlado HTTPS o acordar acceso de revisores a red restringida | Crítica |
| Firma y paquete de tienda | Samsung | Pendiente | `tizen/dist` sin WGT firmado válido; CLI pide contraseña de autor | Recuperar perfil Samsung y producir/inspeccionar WGT | Alta |
| Firma y paquete de tienda | Android | Pendiente | `app/build.gradle.kts` exige URL HTTPS y firma; Gradle falla antes de compilar | Resolver Gradle, configurar upload key y generar AAB | Alta |
| Paquete de tienda | LG | Parcial | Existe IPK LAN; `webos/public/appinfo.json` | Reconstruir con API aprobada, probar TV y preparar IPK de publicación | Alta |
| Partner Seller para Perú | Samsung | No verificado | Captura relatada «Commercial Distribution Request in Progress» no acredita Partner Seller | Frank debe mostrar estado aprobado en Seller Office; Samsung limita Public Seller a EE. UU. | Alta |
| Cuentas de vendedor | LG, Google | No verificado | Solo relato de Frank | Confirmar acceso y permisos de carga en cada portal sin compartir contraseñas | Alta |
| Protección de tokens y secretos | Todas | Parcial | `app/.../AndroidKeystoreTokenStore.kt`, `packages/tv-client/src/platform/storage.ts`; secretos del proveedor en backend | Revisar paquetes finales, logs, backups y dispositivos reales | Alta |
| Autenticación y límites | Todas | Parcial | `backend/cmd/api/main.go` aplica rate limit a login/refresh; proveedor local/PHP | Probar DNI, contraseña, varias suscripciones, suspensión y expiración | Alta |
| Pantallas simultáneas y reproducción | Todas | Parcial | `backend/internal/playback/application/service.go` define límite; rutas protegidas en `main.go` | Prueba integrada con dos o más TVs, cierre inesperado y recuperación de cupo | Alta |
| Recursos gráficos y pruebas UX | Todas | Parcial | Iconos y banner existentes; no se verificó carpeta completa de capturas finales | Exportar dimensiones por tienda; probar D-pad, Back, cursor LG y reproducción real | Alta |
| Cuentas GO en panel web | Administración | Parcial | `GET /v1/admin/customers` y vista Clientes muestran páginas de 50 registros a SUPER_ADMIN/SUPPORT; desplegados y verificados en staging LAN | Confirmar con una sesión de soporte que sincronización PHP cubre todas las cuentas y sus servicios | Alta |
| Documentos y contacto de soporte | Todas | Pendiente | No se verificaron URLs públicas | Aprobar borradores, publicar enlaces y completar fichas | Alta |

## C. Código y arquitectura revisados

- API y rutas: `backend/cmd/api/main.go`; autenticación y refresh: `backend/internal/auth/application/service.go`, `backend/internal/auth/adapters/http/handler.go` y `refresh_handler.go`; cliente sincronizado: `backend/internal/auth/adapters/customer/php_sync.go`.
- Perfiles, PIN y grants: `backend/internal/profile/application/service.go`; PostgreSQL: `backend/internal/profile/adapters/postgres/repository.go`; reproducción y cupos: `backend/internal/playback/application/service.go`.
- Android: `app/build.gradle.kts`, `app/src/main/AndroidManifest.xml`, `app/src/main/java/com/tecnocable/go/data/remote/auth/AndroidKeystoreTokenStore.kt`, `app/src/main/java/com/tecnocable/go/presentation/screens/account/AccountScreen.kt`.
- webOS/Tizen comparten UI en `packages/tv-client/src`; persistencia de sesión en `platform/storage.ts`; metadatos de tienda en `webos/public/appinfo.json` y `tizen/public/config.xml`.
- Despliegue: `deploy/compose.yaml`, `deploy/compose.staging.yaml`, `deploy/compose.production.yaml`; `docs/verification/tv-client-security-review.md` documenta defensas ya agregadas y límites de verificación.
- Consulta de cuentas GO agregada en `backend/cmd/api/admin_customers.go` y `admin/src/main.tsx`: solo lectura, con paginación y búsqueda, protegida por sesión administrativa. No presenta contraseñas ni hashes. El panel está desplegado en staging LAN; los paquetes Go de autenticación y HTTP pasaron pruebas en contenedor del servidor. Falta prueba de la vista con una sesión de soporte y datos reales.

No se probaron de extremo a extremo cuentas reales, varias suscripciones, vencimientos, reproducción en las tres TVs ni seguridad de producción. La presencia de una ruta o clase no equivale a una prueba funcional.

## Fuentes normativas y de políticas

- [Google: eliminación de cuentas](https://support.google.com/googleplay/android-developer/answer/13327111); [Samsung: checklist de publicación](https://developer.samsung.com/tv-seller-office/checklists-for-distribution/launch-checklist.html); [LG: proceso de aprobación](https://webostv.developer.lge.com/distribute/app-approval-process).
- [Samsung: Partner Seller para países fuera de EE. UU.](https://developer.samsung.com/tv-seller-office/guides/membership/becoming-partner.html); [Google: Android TV y AAB](https://support.google.com/googleplay/android-developer/answer/18058043).
- [Perú: Reglamento de Protección de Datos Personales vigente desde 31-03-2025](https://www.gob.pe/institucion/anpd/campa%C3%B1as/128319-nuevo-reglamento-de-proteccion-de-datos-personales); [derechos ARCO](https://www.gob.pe/9270-que-son-los-derechos-arco). El alcance de retención contractual requiere revisión legal peruana específica.

Continúa en [plan y checklists](02-plan-y-checklists.md), [borradores legales](03-borradores-legales.md), [revisión de políticas y correcciones](04-revision-politicas-y-correcciones.md), [entrega técnica a Frank](05-entrega-frank-eliminacion.md) y [política de privacidad para completar](06-politica-privacidad-frank.md). La revisión aclara la excepción de Android TV para la ruta de eliminación dentro de la app.
