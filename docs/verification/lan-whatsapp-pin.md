# PIN 18+ por WhatsApp en la red LAN (preparación; no activado)

Ruta del cliente TV → API Go en LAN: `http://vodtc.tecnocablegestion.com:8088/v1/parental/pin/generate`. La API Go → API PHP de Tecnocable: `https://apitecnocable.tecnocablegestion.com/api_wt_new_tc_v2/enviar_pin_whatsapp.php`. Las claves de PHP solo existen en el servidor Go, nunca en el cliente TV. El botón ya invoca la primera ruta; el servidor genera un PIN de seis dígitos y firma la solicitud a la segunda. El código de ejemplo del proveedor es una muestra, **no** un PIN permanente.

## Identidad requerida

Frank debe sincronizar el servicio del titular por `/v1/integrations/php/customer-service` con `customer_ref` igual al `id_user` numérico de ese servicio en su API y un `username` único. El DNI y la contraseña no son el `id_user`; no se debe asociar un ID de demostración a todas las cuentas ni registrar una correspondencia manual basada solo en el DNI. El backend toma `customer_ref` del token de la cuenta autenticada y verifica que el perfil adulto le pertenezca antes de notificar. Un cliente con dos servicios debe ingresar por username. El entorno de LAN actual usa `CUSTOMER_PROVIDER=simulated` por defecto: para cuentas sincronizadas hay que pasar explícitamente a `CUSTOMER_PROVIDER=synced` **después** de verificar que Frank creó la cuenta correcta. Este cambio puede invalidar el acceso a cuentas simuladas, por lo que no debe aplicarse sin coordinar la prueba.

## Configuración segura en el servidor

`deploy/compose.staging.yaml` deja `TC_WHATSAPP_ENABLED=false` por defecto. Tras revocar y reemplazar las credenciales divulgadas, verificar el estado de la plantilla y el mapeo individual, el operador podrá proporcionar al servidor `TC_WHATSAPP_ENABLED=true`, `CUSTOMER_PROVIDER=synced`, `TC_API_BASE=https://apitecnocable.tecnocablegestion.com/api_wt_new_tc_v2`, `TC_API_SIGN_HOSTS=apitecnocable.tecnocablegestion.com` y **nuevos** `TC_API_TOKEN` y `TC_API_SECRET` por su gestor de secretos. No copiar las claves del chat ni ponerlas en el repo, paquetes TV, builds, comandos compartidos o documentación. El backend rechaza un envío habilitado con proveedor de clientes simulado o configuración incompleta.

Si todavía no existe PIN 18+ del perfil adulto, el botón «Generar PIN 18+» solicita el envío. Si ya existe, se exige el PIN actual para cambiarlo o la reautenticación del titular para recuperarlo: no reenviar libremente con el mismo botón. Una aceptación del proveedor no confirma que el móvil haya recibido el mensaje.

## Prueba directa del proveedor (independiente de la cuenta TV)

`backend/cmd/whatsapp-smoke` permite al operador hacer **un único POST** a PHP para un `id_user` de prueba verificado, sin crear una cuenta ficticia ni modificar la base de datos Go. Requiere `--send --id-user <ID_VERIFICADO>` y `TC_API_BASE`, `TC_API_SIGN_HOSTS`, `TC_API_TOKEN`, `TC_API_SECRET` de reemplazo instalados de forma segura en el proceso. Sin `--send` no contacta al proveedor. Genera un PIN nuevo de seis dígitos y no imprime PIN, teléfono, token ni secreto. Una respuesta aceptada requiere confirmación por el titular en el móvil; no valida el botón ni el vínculo de la cuenta.

Una vez que Frank sincronice los servicios con `customer_ref` igual al `id_user` numérico, la API Go utilizará esa referencia autenticada automáticamente; no cambiar el código ni fijar el ID de la demo como destinatario universal. Antes de actualizar un servidor existente, revisar las migraciones pendientes y hacer copia segura: la migración `000056` no tiene reversión automática.

## Puertas antes de una prueba real

1. Confirmar cuenta sincronizada y `customer_ref` ↔ `id_user` con Frank sin revelar contraseña ni PIN; cambiar también la contraseña compartida en el chat.
2. Confirmar aprobación de la plantilla, ruta canónica exacta para la firma HMAC, validez de las credenciales rotadas y autorización para **una sola prueba** sobre la cuenta indicada.
3. Aplicar la configuración solo en LAN por el operador autorizado; iniciar sesión en el TV y solicitar un único PIN; verificar estado del proveedor y llegada al móvil sin registrar el código ni el número completo.
4. Sin esta prueba, los tests contra un servidor TLS local y `GET /health/ready` solo demuestran código y conectividad LAN; **no demuestran entrega de WhatsApp**. No desplegar ni publicar en tiendas como parte de esta guía.
