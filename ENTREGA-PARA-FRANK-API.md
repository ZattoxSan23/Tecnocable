# Tecnocable GO: baja de acceso desde el portal PHP

La API está desplegada en **staging**. La migración de base de datos está en la versión 57. Esta ruta desactiva el acceso a GO y conserva los registros del cliente. No elimina datos personales automáticamente.

## Dirección de la API desde el servidor de Frank

`POST /v1/integrations/php/go-account-deactivations`

Frank indicó que su servidor PHP y Tecnocable GO están en **entornos separados** dentro de la misma infraestructura. Configurar en PHP la IP privada del servidor GO:

```env
GO_DEACTIVATION_URL=http://192.168.6.39:8088/v1/integrations/php/go-account-deactivations
```

Frank debe comprobar desde **su entorno PHP** que `curl --max-time 5 -o /dev/null -w '%{http_code}\n' http://192.168.6.39:8088/health/ready` devuelve `200`. Si PHP está en un contenedor, hacer la prueba dentro de ese contenedor. `127.0.0.1` apuntaría al entorno de Frank y no al servidor GO.

El puerto 443 no hace falta **en GO** para una ruta privada entre ambos entornos. Deben confirmar que el tráfico viaja por una red interna aislada o un túnel privado: la firma HMAC autentica la petición, pero **HTTP no cifra** los datos. Si la ruta cruza una red pública o no confiable, configurar HTTPS o un túnel cifrado antes de usar datos reales.

La llamada es **servidor a servidor**. El navegador nunca recibe `PHP_SYNC_SECRET`, la firma ni la URL privada. El mismo secreto ya configurado para la sincronización PHP se usa para firmar el JSON exacto con HMAC-SHA256.

## Flujo en el portal

1. El cliente inicia sesión en el portal de Frank y pulsa «Dar de baja mi acceso a GO».
2. PHP valida su sesión, el token CSRF, su pertenencia al servicio y la confirmación visible. PHP obtiene `customer_ref` y `username` de su sesión/base de datos, nunca de campos editables del navegador.
3. PHP firma la petición y la envía a GO. El cliente **no vuelve a escribir la contraseña**.
4. PHP muestra «Acceso GO dado de baja» si recibe `204`; si recibe `202`, muestra «Acceso dado de baja y solicitud de supresión registrada». `202` **no significa** que ya se eliminaron los datos.

## Cuerpo JSON

```json
{
  "customer_ref": "ID_DEL_SERVICIO",
  "username": "USUARIO_EXACTO_DEL_SERVICIO",
  "authenticated_at": 1795660800,
  "confirm": true,
  "request_data_erasure": false
}
```

`authenticated_at` debe generarse con `time()` al verificar la sesión para esta acción; se acepta hasta cinco minutos de antigüedad. `request_data_erasure` es opcional y puede ser `true` si el cliente pide además la supresión de datos.

## Ejemplo PHP del lado servidor

```php
<?php
// Llamar únicamente después de comprobar sesión, CSRF, servicio y confirmación.
// $serviceRef y $serviceUsername deben provenir de datos verificados por PHP.
$secret = getenv('PHP_SYNC_SECRET');
if (!$secret) {
    throw new RuntimeException('Falta la configuración de integración');
}
$payload = json_encode([
    'customer_ref' => $serviceRef,
    'username' => $serviceUsername,
    'authenticated_at' => time(),
    'confirm' => true,
    'request_data_erasure' => $userRequestedErasure,
], JSON_THROW_ON_ERROR);
$signature = hash_hmac('sha256', $payload, $secret);
$url = getenv('GO_DEACTIVATION_URL');
$curl = curl_init($url);
curl_setopt_array($curl, [
    CURLOPT_POST => true,
    CURLOPT_POSTFIELDS => $payload,
    CURLOPT_HTTPHEADER => [
        'Content-Type: application/json',
        'X-Tecnocable-Signature: sha256=' . $signature,
    ],
    CURLOPT_RETURNTRANSFER => true,
    CURLOPT_TIMEOUT => 15,
    CURLOPT_SSL_VERIFYPEER => true,
    CURLOPT_SSL_VERIFYHOST => 2,
]);
$result = curl_exec($curl);
if ($result === false) {
    curl_close($curl);
    throw new RuntimeException('No se pudo contactar la API GO');
}
$status = curl_getinfo($curl, CURLINFO_RESPONSE_CODE);
curl_close($curl);
// 204 = baja; 202 = baja y solicitud de supresión registrada.
// 400 = solicitud inválida; 401 = firma/hora/usuario no aceptado;
// 429 = demasiados intentos; 503 = fallo temporal, no confirmar la baja.
```

Frank configura `GO_DEACTIVATION_URL` en su servidor con la URL aplicable de arriba y configura `PHP_SYNC_SECRET` con **el mismo valor** que usa GO. Pasar ese valor por un canal privado; no incluirlo en código, capturas, chat ni archivos de entrega.

El contrato completo y las pruebas están en `docs/entrega-publicacion-tv/05-entrega-frank-eliminacion.docx`.
