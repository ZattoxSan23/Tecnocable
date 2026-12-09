# Plan de implementación y publicación

## D. Prioridades, dependencias y aceptación

| Prioridad | Trabajo | Depende de | Criterio de aceptación |
| --- | --- | --- | --- |
| Crítica | Definir frontera VOD/contrato y mapa de datos | Frank, responsable legal y dueño del sistema PHP | Tabla aprobada por dato: propietario, finalidad, plazo, destino al cancelar VOD y obligación de retención. Ninguna operación TV borra facturas o contratos. |
| Crítica | Solicitud de eliminación | Mapa anterior | Página web HTTPS funcional; botón en Cuenta para las tres TVs como decisión de producto (Google exceptúa Android TV del botón dentro de la app); reautenticación; confirmación; ticket idempotente; bloqueo de sesiones; respuesta comprensible. |
| Crítica | Ejecutar supresión selectiva | Solicitud y política de retención | Tokens y sesiones revocados, perfiles e historial VOD eliminados o anonimizados según política; contratos preservados; auditoría mínima sin DNI ni tokens. Prueba de solicitud repetida y fallo parcial. |
| Crítica | Privacidad, términos, licencias | Identidad legal, inventario de datos y catálogo | URLs públicas aprobadas por asesor legal; expediente por obra y territorio; declaraciones de tienda coinciden con tratamiento real. |
| Crítica | Acceso de revisores | Servidor y cuentas de prueba | API, portadas y video accesibles a QA por HTTPS o mecanismo de acceso formalmente aceptado; usuario de prueba funcional y sin datos reales. |
| Alta | Paquetes de publicación | API final y firma | WGT Samsung con `author-signature.xml` y `signature1.xml`; IPK LG; AAB Android firmado. Verificar URL embebida, permisos, ids, versión y ausencia de secretos. |
| Alta | Validar cuentas de vendedor | Frank | Evidencia de Partner Seller aprobado para Perú, LG Seller activo y rol de publicación en Play Console. Un estado «in progress» es pendiente. |
| Alta | Pruebas físicas | Paquetes y API de prueba | Matriz de modelos/OS, login, catálogo, películas, series, D-pad, Back, pérdida de red, reproducción y cierre; capturas y resultados fechados. |
| Alta | Materiales de tienda | Marca y capturas reales | Recursos con dimensiones y peso aceptados por los tres portales, descripciones, soporte y escenario UX. |
| Media | Rendimiento y telemetría | Pruebas físicas | Arranque y navegación medidos, errores sin datos personales en logs, buffering recuperable, cupos liberados tras cierre. |
| Baja | Automatizar evidencia | Gates anteriores | Script de inventario de paquetes y hashes; checklist de subida repetible por versión. |

### Diseño propuesto para eliminación de cuenta

1. **Solicitud autenticada:** desde Cuenta → «Eliminar cuenta de Tecnocable GO» y desde una página web pública. Si el DNI sirve para varios servicios, el texto debe especificar que se solicita la baja de GO, no del servicio de internet/cable. Reautenticar con contraseña o prueba equivalente del proveedor de identidad; nunca confiar solo en `customer_ref` enviado por el cliente.
2. **Confirmación:** mostrar qué datos GO se borrarán, qué contratos pueden conservarse y por qué; exigir acción explícita. Para soporte/manual, registrar un identificador de solicitud aleatorio y estado; no guardar contraseña ni copia del token.
3. **Backend:** endpoint protegido e idempotente, transacción para marcar cuenta GO como inactiva, revocar refresh/access sessions, grants y reproducción; cola para borrar o anonimizar perfiles, progreso, historial y preferencias. Resolver dependencias FK y reintentos sin reactivar la cuenta. Proteger de condición de carrera con login/refresh concurrente.
4. **Sistema PHP:** mantener contrato/facturas bajo su responsable y plazo legal. Si PHP es fuente de la identidad, definir un estado de exclusión GO para que la sincronización no vuelva a crear automáticamente lo eliminado. La supresión del contrato se tramita por el canal legal correspondiente.
5. **Cierre:** informar estado y plazo al cliente; conservar solo registro mínimo de operación y retenciones justificadas. Política de privacidad y página web deben reflejar el proceso. Revisar con asesor peruano los plazos de respuesta y conservación.

Puntos de implementación: nuevas migraciones y repositorio en `backend/internal/auth`/`profile`; rutas en `backend/cmd/api/main.go`; pantalla Android `AccountScreen.kt`; pantalla Cuenta compartida en `packages/tv-client/src`; sitio web público para solicitud. No ejecutar borrados reales antes de pruebas con datos ficticios y aprobación de política.

## E. Checklist por tienda

### Samsung TV Seller Office

- [ ] Frank confirma Seller Group y **Partner Seller aprobado** para Perú. [Política de socios](https://developer.samsung.com/tv-seller-office/guides/membership/becoming-partner.html).
- [ ] WGT firmado con el mismo autor que se usará en actualizaciones; pretest sin defectos.
- [ ] `config.xml`: versión, id, permisos Internet y orígenes reales exactos.
- [ ] Ficha: categoría Video, países, clasificación por edad, privacidad, soporte, cuenta de prueba y descripción UX.
- [ ] Iconos: logo RGBA 1920×1080 <300 KB, fondo 1920×1080 PNG/JPG <300 KB, icono PNG RGB 512×423 <300 KB; cuatro capturas JPG 1920×1080 <500 KB según la [guía de imágenes](https://developer.samsung.com/smarttv/design/app-icons-and-screenshots.html). El portal de registro también contempla algunas capturas 1280×720; validar pantalla de carga actual.
- [ ] Revisar contenido +18 contra [política Samsung](https://developer.samsung.com/tv-seller-office/checklists-for-distribution/age-rating.html): una clasificación 18+ no autoriza pornografía; no ocultar contenido a QA.
- [ ] Subir paquete en **Applications > App Package**, completar ficha y solicitar en **Applications > Distribute**. [Proceso](https://developer.samsung.com/tv-seller-office/application-publication-process.html).

### LG Seller Lounge

- [ ] Frank confirma cuenta Seller Lounge habilitada y tipo individual/empresa.
- [ ] IPK de publicación con `appinfo.json` correcto; prueba de arranque y video en TV real.
- [ ] Iconos internos PNG 80×80 (`icon`) y 130×130 (`largeIcon`); recurso de tienda de 400×400 según [LG App Resources](https://webostv.developer.lge.com/develop/getting-started/app-resources). No confundir icono interno con el cargado al Seller Lounge.
- [ ] Completar imágenes y capturas requeridas por el formulario vigente de Seller Lounge; la documentación pública consultada no fija una cantidad universal para todas las fichas webOS. Guardar captura de los requisitos exactos mostrados por el portal antes de exportar.
- [ ] Adjuntar escenario UX y [self-checklist obligatorio](https://webostv.developer.lge.com/distribute/app-approval-process) con resultados reales; facilitar cuenta de prueba y acceso a medios.
- [ ] Enviar a revisión; corregir defectos de pretest, funcionalidad o contenido y reenviar.

### Google Play / Android TV

- [ ] Frank confirma acceso a la cuenta y rol de release; comprobar si es cuenta personal nueva sujeta a prueba cerrada.
- [ ] Generar AAB firmado de `prodRelease`, con origen HTTPS público; validar `packageName`, `versionCode`, banner y compatibilidad TV. APK solo para instalación de prueba. [Calidad TV](https://support.google.com/googleplay/android-developer/answer/18058043).
- [ ] Ficha: icono Play de 512×512 PNG, gráfico de funciones 1024×500, banner TV 1280×720 JPEG/PNG sin alfa y al menos una captura TV; confirmar límites de archivo y formato en [Preview assets](https://support.google.com/googleplay/android-developer/answer/9866151).
- [ ] Política de privacidad HTTPS, formulario Data safety y [URL web de eliminación](https://support.google.com/googleplay/android-developer/answer/13327111). Para Android TV Google exceptúa la ruta dentro de la app, aunque la añadiremos como mejora de experiencia.
- [ ] En Play Console: **Test and release > Advanced settings > Form factors > Android TV**, añadir TV, captura y aceptar revisión; después cargar AAB en pista apropiada. [Guía de TV](https://support.google.com/googleplay/android-developer/answer/13295490).
- [ ] Dar credenciales y acceso completo a QA, incluida reproducción y controles parentales; evaluar política de [contenido sexual](https://support.google.com/googleplay/android-developer/answer/18265346).

## F. Pruebas de prepublicación

Automáticas necesarias: autenticación correcta/incorrecta y rate limit; refresh rotado y revocación; autorización entre clientes/perfiles; caducidad y estado del servicio; cupos concurrentes; eliminación idempotente con fallos y reintentos; escaneo de secretos en AAB/IPK/WGT; manifiestos y URL final; smoke de catálogo/medios por HTTPS. No usar datos reales.

Manuales en cada plataforma y al menos un modelo físico representativo: primer inicio; DNI/contraseña; cliente con dos servicios; suspensión/vencimiento; perfiles y PIN; 1, 2 y 3 pantallas según plan; reproducción MP4/HLS, audio/subtítulos y avance; pérdida y retorno de red; Back/Home; sesión persistente; logout; solicitud de eliminación; foco con D-pad; LG Magic Remote; rendimiento y memoria. Registrar modelo, SO, versión de app, URL, hora, resultado, captura y logs sin secretos.

## G. Inventario de recursos pendientes

- Identidad legal, contacto de privacidad/soporte y decisión sobre titularidad del servicio GO.
- Política de privacidad y términos publicados; URL de solicitud de eliminación; asesoría legal peruana.
- Evidencia de derechos por título, territorio, plazo y modalidad streaming; licencias de portadas y subtítulos.
- Acceso de QA al servidor y cuenta ficticia activa con varios perfiles, contenido y función +18 verificable sin exponer datos de clientes.
- Evidencia Partner Seller Perú, LG Seller activo, Google Play rol y estado de testing.
- WGT firmado, IPK de publicación y AAB Android; certificado/keystore bajo control de la empresa y copias seguras.
- Iconos, banners y capturas finales por plataforma; descripción de tienda en español y materiales de soporte.
