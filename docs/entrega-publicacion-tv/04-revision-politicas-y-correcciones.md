# Tecnocable GO: revisión de políticas y plan de corrección

Fecha de revisión: 24 de noviembre de 2026 (Perú). Basado en documentación oficial y el repositorio local. No hay acceso a Seller Office, Seller Lounge ni Play Console, por lo que el estado de sus cuentas sigue **no verificado**.

## 1. Estado técnico verificado

| Tema | Estado | Evidencia en código | Consecuencia |
| --- | --- | --- | --- |
| Inicio de sesión según servicio | Parcial | `backend/internal/auth/application/service.go` solo emite sesión cuando `CustomerSnapshot.IsActive()`; `local.go` deriva `SUSPENDED`, `CANCELLED` y `EXPIRED`; refresh también verifica estado. Se añadieron códigos y mensajes específicos para login y mapeo Android. | Faltan compilación Android y pruebas de extremo a extremo con los tres estados; la pantalla TV compartida muestra el mensaje de la API. |
| Varios servicios por DNI | Pendiente | `LocalProvider.Authenticate` rechaza un DNI con más de un registro; `AuthenticateByUsername` sí existe. El formulario TV solicita solo DNI. | Un titular con varios servicios puede no iniciar sesión desde la TV con DNI. |
| Baja de GO y supresión de datos | Parcial (código local) | La API `POST /v1/integrations/php/go-account-deactivations` desactiva el acceso y registra una solicitud de supresión opcional; conserva los registros. Falta probar esta revisión, desplegarla y publicar el formulario. | No declarar «datos eliminados» por una baja lógica. Diseñar el cumplimiento de solicitudes de supresión procedentes. |
| Admin Clientes | Implementado para consulta | `admin_customers.go` y `admin/src/main.tsx`, desplegados en staging LAN; acceso `SUPER_ADMIN`/`SUPPORT`, búsqueda, detalle y DNI parcial. | Faltan datos comerciales que pertenecen al proveedor y prueba autenticada con cuenta de soporte. |
| Transporte y acceso de QA | Bloqueo | Los artefactos LAN apuntan a `http://192.168.6.39:8088`; `prodRelease` Android exige URL HTTPS pública. | Revisores externos no pueden completar login y video con ese origen LAN. |
| Paquetes | Parcial | Existe IPK LAN webOS y APK Android de staging; no se verificó AAB `prodRelease` ni WGT firmado de publicación. | No hay paquete final para las tres tiendas. |
| Privacidad y licencias | Bloqueo | Hay borradores legales, pero no URLs públicas aprobadas ni expediente de derechos por obra. | No publicar ni presentar derechos de exhibición como comprobados. |

## 2. Requisitos oficiales por tienda

### Samsung TV Seller Office

- Para distribución en Perú, verificar que Frank tenga el grupo y permiso Partner Seller apropiados; un estado «in progress» no prueba aprobación. El flujo oficial incluye asociación, registro, pretest, certificación y corrección. [Seller Office](https://developer.samsung.com/tv-seller-office/guides/overview.html).
- El WGT debe contener manifiesto y firmas; para actualizaciones debe conservar la firma de autor. Preparar cuatro capturas, descripción, correo de soporte, política de privacidad si se recogen datos y cuenta de prueba que permita evaluar todo. [Launch Checklist](https://developer.samsung.com/tv-seller-office/checklists-for-distribution/launch-checklist.html).
- Samsung pide descripción de la interfaz y revisa cuentas, conexión, reproducción, mando, rendimiento y contenido. Revisar la clasificación por edad y el catálogo real, incluidos los títulos +18. [Descripción UI](https://developer.samsung.com/tv-seller-office/checklists-for-distribution/application-ui-description.html), [información de la aplicación](https://developer.samsung.com/tv-seller-office/guides/applications/entering-application-information.html).

### LG webOS TV

- Verificar cuenta LG Seller Lounge y tipo de vendedor; el proceso requiere IPK, recursos visuales, escenario UX y **self-checklist con resultados reales**. LG hace pretest, pruebas funcionales y revisión de contenido. [Proceso de aprobación](https://webostv.developer.lge.com/distribute/app-approval-process).
- Probar D-pad, OK, Back, Magic Remote/cursor, foco visible y controles de reproducción. La lista oficial exige navegación y selección operables; también revisa almacenamiento seguro de credenciales. [App Self Checklist](https://webostv.developer.lge.com/distribute/app-self-checklist).
- Publicar una política de privacidad que explique recogida, uso, terceros, almacenamiento y elecciones del usuario. LG indica que revisa seguridad de los paquetes enviados. [Privacy Guideline](https://webostv.developer.lge.com/develop/guides/privacy-guideline).

### Google Play / Android TV

- Subir AAB, declarar Android TV y facilitar al menos una captura TV real y credenciales que permitan probar la experiencia completa. Las reglas TV vigentes desde agosto de 2026 incluyen arquitecturas de 32 y 64 bits y páginas de 16 KB. [TV app quality](https://developer.android.com/docs/quality-guidelines/tv-app-quality).
- Completar privacidad, Data safety, anuncios, clasificación, público objetivo y App access. La política de privacidad debe estar en la ficha y en la app, en una página pública sin login y con HTTPS válido. [Preparar la revisión](https://support.google.com/googleplay/android-developer/answer/9859455).
- La regla general de Google para apps que permiten crear cuentas exige una ruta en la app y un enlace web. **Android TV es una excepción para la ruta dentro de la app**: puede ofrecer solo una opción web fácil de encontrar, pero debe registrar el enlace funcional en Play Console. El proceso debe eliminar datos asociados o justificar la retención. [Eliminación de cuentas, preguntas frecuentes sobre plataformas no móviles](https://support.google.com/googleplay/android-developer/answer/13327111).
- En producción GO recibe cuentas del proveedor y no muestra registro dentro de la TV. La aplicabilidad exacta de la condición de «creación de cuenta» debe declararse según el flujo real de la ficha; ofrecer una vía web de eliminación sigue siendo necesario para ejercer derechos y evita dejar usuarios sin canal de solicitud.

## 3. Plan de corrección, en orden de ejecución

### P0: identidad, eliminación y acceso real

1. **Aprobar el alcance de la cuenta GO.** Frank y el responsable legal documentan quién es dueño de DNI, contraseña, contratos, facturas, perfiles, historial de reproducción, tokens y auditoría; plazo y base de retención para cada dato. Criterio: mapa firmado; la baja de GO nunca elimina indiscriminadamente contratos de internet/cable.
2. **Definir bloqueo de resincronización.** Añadir una marca de exclusión GO o tombstone controlada por el proveedor; `php_sync.go` no debe recrear la cuenta GO tras la eliminación. Criterio: prueba de borrar y luego recibir el mismo webhook, sin reactivación.
3. **Implementar solicitud y ejecución de eliminación.** Endpoint con reautenticación por servicio, confirmación explícita, idempotencia y registro mínimo; revocar refresh/access tokens, grants y leases, borrar perfiles, favoritos, progreso y preferencias, y anonimizar registros VOD según el mapa. Publicar página web HTTPS; ofrecer acceso desde Cuenta en los tres clientes como decisión de producto, aunque Google no exige esa ruta dentro de Android TV. Criterio: pruebas con datos ficticios para activo, suspendido y cancelado; solicitud duplicada; error intermedio; preservación de datos contractuales.
4. **Resolver múltiples servicios.** Mostrar selección de servicio o aceptar usuario de servicio en los tres clientes; no escoger uno por DNI a ciegas. Criterio: titular con dos servicios entra al correcto y ve solo sus perfiles y cupos.
5. **Mensajes de estado claros.** Mantener bloqueo central en backend; devolver códigos diferenciados tras validar contraseña y mostrar en clientes: suspendido (contactar soporte), cancelado (cuenta sin acceso), vencido (regularizar). Criterio: login y refresh no permiten catálogo ni reproducción en ninguno de esos estados.

### P1: infraestructura, privacidad y catálogo

6. **HTTPS accesible a revisores.** Publicar API, imágenes y medios bajo dominio HTTPS con certificado válido y controles de acceso; crear cuenta ficticia activa para QA. Criterio: login, portadas y reproducción desde red externa de prueba; paquetes sin URL `192.168.*`, `localhost` ni claves privadas.
7. **Documentos legales aprobados y publicados.** Convertir borradores en páginas HTML públicas: privacidad, términos, eliminación y soporte; completar Data safety y fichas conforme al tratamiento real. Criterio: URLs accesibles sin login desde fuera de la LAN y revisadas por asesoría legal peruana.
8. **Licencias de obras.** Inventario por película, episodio, portada, subtítulo y música: titular de derechos, territorio Perú, modalidad streaming, vigencia y prueba documental. Criterio: solo contenido con expediente aprobable aparece en QA/producción.
9. **Rotar secretos expuestos.** Renovar credenciales API y servidor compartidas durante pruebas, sacar claves de archivos distribuidos y limitar acceso administrativo. Criterio: escaneo de AAB/WGT/IPK y repositorio sin secretos; credenciales anteriores revocadas.

### P2: certificación y entrega

10. **Paquetes finales.** Generar WGT firmado con identidad de autor conservada, IPK de Seller Lounge y AAB `prodRelease` firmado; revisar identificadores, versiones, permisos, origen HTTPS y recursos. Criterio: instalación y smoke en TV real por plataforma.
11. **Pruebas de tienda.** Matriz por modelo/versión: inicio QR y DNI/usuario, múltiples servicios, estados, perfiles, PIN, navegación, reproducción, subtítulos, errores de red, cierre, eliminación, rendimiento y retorno desde suspensión. Criterio: evidencia con capturas, logs sin datos sensibles y sin defectos críticos.
12. **Subida.** Frank confirma Partner Seller Perú, Seller Lounge y Play Console; registra ficha, materiales y credenciales QA; ejecuta pretests y corrige defectos antes de reenviar. Criterio: capturas de estado del portal y número de versión aprobado. No se puede inferir aprobación de tienda desde un build local.

## 4. Pruebas mínimas antes de declarar «lista para publicación»

- Backend: `ACTIVE` entra; `SUSPENDED`, `CANCELLED` y `EXPIRED` no reciben sesión ni pueden renovar o reproducir; cambios de estado revocan acceso; un DNI con dos servicios no cruza datos.
- Eliminación: reautenticación, confirmación, doble solicitud, purga selectiva y fallo con reintento; webhook PHP posterior no reactiva GO; contratos y facturas sobreviven.
- TV: pruebas físicas de foco, Back, mando, video y recuperación de red en Samsung, LG y Android; revisar paquete y permisos reales, no solo código fuente.
- Publicación: páginas legales y servicio accesibles por HTTPS externo; cuenta QA sin datos reales; catálogo con evidencia de licencias; recursos de tienda ajustados al formulario vigente.

**Actualización del 25-11-2026:** por indicación de Frank, la API de borrado físico fue sustituida en el código local por una baja lógica y registro de solicitudes de supresión. Esta revisión de código aún requiere prueba de integración; siguen pendientes la aprobación legal de retención, el formulario HTTPS de Frank y el despliegue. No se borraron clientes reales. Véanse [entrega técnica](05-entrega-frank-eliminacion.md) y [política para Frank](06-politica-privacidad-frank.md).
