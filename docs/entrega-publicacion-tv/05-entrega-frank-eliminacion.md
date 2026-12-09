# Entrega técnica para Frank: baja de Tecnocable GO y solicitud de supresión

Actualización: 27 de noviembre de 2026. Este documento sustituye la propuesta anterior de borrado automático. **La API desactiva la cuenta GO y conserva los registros. No debe presentarse como eliminación de datos completada.** La API y la migración 57 están desplegadas en el servidor de staging `192.168.6.39`.

## Dirección que puede usar Frank

- Frank indicó que el PHP y GO están en **entornos separados** de la misma infraestructura. Desde el entorno PHP, usar `http://192.168.6.39:8088/v1/integrations/php/go-account-deactivations` si esa IP es alcanzable. Probar primero `curl --max-time 5 http://192.168.6.39:8088/health/ready` desde el propio servidor o contenedor PHP y comprobar HTTP `200`.
- `127.0.0.1` no sirve si PHP corre en otra máquina virtual o contenedor. No hace falta abrir 443 en GO para una red interna aislada o túnel privado, pero HMAC no cifra los datos: si la ruta cruza una red no confiable, usar HTTPS o un túnel cifrado.

La clave `PHP_SYNC_SECRET` ya está configurada en la API de staging. Frank necesita el mismo valor en su servidor PHP, compartido por un canal privado; **no se incluye en este documento, en el navegador ni en un paquete TV**. Si ya usa la sincronización PHP de clientes, puede reutilizar esa clave para esta ruta.

## Qué hace cada parte

- Frank publica en HTTPS el formulario de baja y la política de privacidad. Su servidor comprueba que el cliente tenga una sesión PHP válida, valida un token CSRF y verifica que el servicio seleccionado le pertenece; después de la confirmación visible, firma la petición a la API. **El cliente no vuelve a escribir su contraseña ni se la entrega a Frank para esta acción.** La clave de firma nunca se entrega al navegador.
- Tecnocable GO marca el servicio `CANCELLED`, invalida sesiones y bloquea nuevas sincronizaciones. El registro del cliente, sus perfiles y datos comerciales siguen en la base de datos.
- Si el titular pide supresión de datos, la misma petición marca `erasure_requested_at`. El responsable de privacidad debe evaluar qué se elimina o anonimiza y qué se conserva por una obligación concreta; esta API no resuelve automáticamente esa evaluación.

## Contrato HTTP

**Ruta:** `POST /v1/integrations/php/go-account-deactivations`.

**Transporte:** llamada de servidor a servidor por red privada aislada o túnel cifrado; si atraviesa una red no confiable, usar HTTPS. **Firma:** encabezado `X-Tecnocable-Signature: sha256=<hex>`, con `HMAC-SHA256(PHP_SYNC_SECRET, bytes exactos del JSON)`. Se usa la variable de integración ya existente `PHP_SYNC_SECRET`, de al menos 32 bytes. No colocarla en la página ni en un paquete TV.

**Cuerpo:**

```json
{
  "customer_ref": "ID_DEL_SERVICIO",
  "username": "USUARIO_EXACTO_DEL_SERVICIO",
  "authenticated_at": 1795660800,
  "confirm": true,
  "request_data_erasure": false
}
```

`customer_ref` y `username` deben salir de la sesión y de la lista de servicios autorizados en el servidor PHP, no de campos editables del navegador. `authenticated_at` es la hora Unix en segundos en que PHP verificó la sesión para esta acción; la API acepta una firma con antigüedad máxima de cinco minutos y hasta 30 segundos de adelanto por desfase de reloj. `confirm` debe ser `true`. `request_data_erasure=true` significa que el titular pide revisar y ejecutar la supresión que proceda; **no significa que ya se borraron sus datos**.

**Respuestas:** `204` baja completada o repetida, con `request_data_erasure=false`; `202` baja completada y solicitud de supresión registrada, con `request_data_erasure=true`; `400` petición inválida; `401` firma, hora o pareja usuario/servicio inválida; `429` límite de intentos; `503` fallo de almacenamiento. La sincronización PHP del servicio dado de baja responde `410 Gone` para que Frank deje de reintentarlo. Un `503` no confirma la baja.

Ejemplo de firma en PHP, únicamente en el servidor:

```php
$payload = json_encode([
    // Obtener estos valores del lado servidor, tras validar sesión,
    // token CSRF y pertenencia del servicio; nunca confiar en el ID enviado por el navegador.
    'customer_ref' => $serviceRef,
    'username' => $serviceUsername,
    'authenticated_at' => time(),
    'confirm' => true,
    'request_data_erasure' => $userRequestedErasure,
], JSON_THROW_ON_ERROR);
$signature = hash_hmac('sha256', $payload, getenv('PHP_SYNC_SECRET'));
// Enviar el mismo $payload por la ruta privada acordada con el encabezado
// X-Tecnocable-Signature: sha256=$signature.
// No registrar el cuerpo ni la firma en logs.
```

## Efecto en la base de datos GO

La operación conserva `local_customers`, perfiles, progreso, credenciales hash y demás registros existentes. Cambia `customer_service_state.status` a `CANCELLED`, incrementa `credential_version`, revoca los refresh tokens y guarda fecha de baja en `go_account_deactivations`. El backend niega login, renovación y reproducción porque el servicio deja de estar activo. Los webhooks posteriores reciben `410`, así que no vuelven a activar el acceso. El listado normal del panel Clientes deja de mostrar estas cuentas; un `SUPER_ADMIN` puede consultarlas con `include_deactivated=true` para tramitar solicitudes. Los contratos y facturas del proveedor PHP no se modifican.

Si el usuario solicita supresión, se registra la fecha. **Pendiente de implementar:** cola de atención, decisión documentada por categoría de dato, borrado/anonimización de lo procedente, plazos, respaldos, comunicación al titular y cierre verificable de la solicitud. Conservar todos los datos porque «son valiosos» no es por sí solo un fundamento de retención.

## Estado de pruebas y puesta en servicio

1. **Hecho en staging:** se compiló el backend nuevo, se aplicó `000057_go_account_deactivations.sql` y se recreó `api`. `/health/ready` devolvió `200`; la ruta nueva rechazó una petición sin firma y una petición firmada para un usuario inexistente con `401`. No se desactivó ningún cliente real.
2. **Hecho en pruebas aisladas:** se verificó baja `204`, repetición `204`, revocación de tokens, bloqueo de resincronización `410` y registro de solicitud de supresión `202` con una cuenta ficticia.
3. **Pendiente con Frank:** probar que PHP rechaza sesión ausente, CSRF inválido y servicio ajeno antes de llamar a la API; publicar su formulario y conectar la firma HMAC.
4. **Pendiente de red:** habilitar HTTPS validado si el PHP de Frank está en otro servidor; probar la ruta desde su red. No usar el dominio HTTPS como si ya estuviera operativo.
5. **Pendiente de privacidad:** implantar la gestión y resolución de las solicitudes de supresión; la página debe decir «solicitud recibida», nunca «datos eliminados».

Fuentes: [Reglamento peruano de datos personales, artículo 82](https://cdn.www.gob.pe/uploads/document/file/7568330/6426760-decreto-supremo-n-016-2024-jus-reglamento-de-la-ley-n-29733-ley-de-proteccion-de-datos-personales-publicado-nov-2024.pdf); [Google Play, cuentas y datos asociados](https://support.google.com/googleplay/android-developer/answer/13327111).
