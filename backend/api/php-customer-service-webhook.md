# Integración PHP de Frank: contrato por servicio

Para instrucciones operativas completas dirigidas a Frank, ver [GUIA-COMPLETA-PARA-FRANK.md](frank/GUIA-COMPLETA-PARA-FRANK.md).

Frank administra clientes, pagos y estados. Esta API guarda una cuenta de streaming por `customer_ref` y controla el acceso, los perfiles y las pantallas. **El contrato nuevo está desplegado y probado en staging con la migración 000056.** Base de staging: `http://192.168.6.39:8088` desde LAN o VPN. `GET /health/ready` comprueba disponibilidad; `/` puede responder `NOT_FOUND`.

## Endpoints

| Método | Ruta | Uso |
| --- | --- | --- |
| POST | `/v1/integrations/php/customer-service` | Alta o actualización de un servicio |
| POST | `/v1/integrations/php/customer-batch` | Hasta 100 servicios por lote |
| POST | `/v1/auth/login` | Login de la app con username y contraseña |

## Identidad y JSON definitivo

Un DNI puede tener varias cuentas. Frank asigna un `username` **único** (1 a 128 caracteres sin espacios exteriores, sensible a mayúsculas) por servicio. Puede usar `12345678-01`, pero él define el formato. `customer_ref` es el ID estable e inmutable del servicio; no se recicla para otro DNI. DNI son exactamente ocho dígitos y conserva ceros iniciales.

```json
{
  "customer_ref": "SERVICIO-001",
  "dni": "12345678",
  "username": "12345678-01",
  "display_name": "Juan Perez",
  "password_hash": "HASH_BCRYPT_VALIDO_GENERADO_EN_PHP",
  "status": "ACTIVE",
  "extra_screens": 0,
  "extra_screens_expires_at": null,
  "revision": 1
}
```

`password_hash` es un marcador en este ejemplo. Generar un bcrypt real en PHP con `password_hash($password, PASSWORD_BCRYPT, ['cost' => 10])`. Se aceptan `$2y$`, `$2b$` y `$2a$`, costo 10 a 12. Alta: requiere referencia, DNI, username, nombre, hash, estado y revisión. Actualización: se pueden omitir DNI, username, nombre y hash si no cambian; si se envía DNI, debe coincidir. No regenerar bcrypt en cada sincronización. Cada solicitud debe representar el estado **completo** del servicio: `status`, `extra_screens` (0 a 20), `extra_screens_expires_at` y `revision` positiva y creciente. Omitir `extra_screens` equivale a cero. Si hay extras, la fecha RFC3339 de vencimiento es obligatoria; sin extras, enviar `null`.

`ACTIVE` autoriza, `SUSPENDED` y `CANCELLED` bloquean. Frank envía altas y cambios relevantes, no cada pago mensual. `expires_at` antiguo se ignora en servicios PHP; no hace falta enviarlo. Las cuentas creadas directamente en la plataforma conservan su vencimiento. Cada cuenta tiene dos pantallas base; las extras solo se suman mientras `extra_screens_expires_at` siga vigente. El alta crea el perfil `Principal`.

Login:

```json
{"username":"12345678-01","password":"ClaveDelCliente"}
```

El login anterior con `dni` sigue disponible únicamente si ese DNI identifica una sola cuenta. Con dos servicios, devuelve 401: el cliente debe usar username. La aprobación de dispositivos acepta username. Perfiles, sesiones, refresh tokens y reproducciones se vinculan al `customer_ref` del servicio.

## Firma HMAC y respuestas

Ambos endpoints PHP exigen el mismo `PHP_SYNC_SECRET` de al menos 32 bytes en ambos servidores. No ponerlo en código, logs ni app TV. Firmar los **bytes exactos** del JSON enviado:

```text
Content-Type: application/json
X-Tecnocable-Signature: sha256=<hash_hmac('sha256', $body, $secret) en hexadecimal>
```

HTTP 200: aplicado; 204: revisión igual o anterior, sin cambios; 400: datos inválidos; 401: firma incorrecta; 409: identidad/username en conflicto; 503: error transitorio. El endpoint individual limita 16 KiB. El lote limita 100 elementos y 256 KiB; responde HTTP 200 con `results[]`, donde **cada** `status` debe revisarse. Cada elemento confirma su propia transacción. Reenviar una revisión ya aplicada es idempotente. El historial `customer_service_sync_audit` registra revisión, estado y extras sin credenciales.

El cambio de hash con revisión mayor incrementa `credential_version`, revoca refresh tokens y hace fallar los access tokens antiguos en su siguiente validación. Omitir hash o reenviar el mismo valor no invalida sesiones. La suspensión bloquea nuevos logins, refresh y autorizaciones; una reproducción activa se corta en el siguiente heartbeat/autorización. Un enlace directo externo ya entregado puede permanecer utilizable hasta que expire o el proveedor lo revoque.

La firma HMAC autentica e impide alterar el cuerpo, pero **no cifra**. Para clientes reales usar HTTPS o túnel/VPN seguro entre servidores. Una solicitud firmada capturada puede reenviarse; la revisión evita reaplicarla, pero la protección de transporte y del secreto sigue siendo necesaria.

## Ejemplos PHP

```php
<?php
function enviar(string $ruta, array $datos, string $base, string $secret): array {
    $body = json_encode($datos, JSON_UNESCAPED_UNICODE | JSON_THROW_ON_ERROR);
    $firma = hash_hmac('sha256', $body, $secret);
    $ch = curl_init(rtrim($base, '/') . $ruta);
    curl_setopt_array($ch, [
        CURLOPT_POST => true, CURLOPT_POSTFIELDS => $body,
        CURLOPT_RETURNTRANSFER => true, CURLOPT_CONNECTTIMEOUT => 5,
        CURLOPT_TIMEOUT => 30,
        CURLOPT_HTTPHEADER => ['Content-Type: application/json', 'X-Tecnocable-Signature: sha256=' . $firma],
    ]);
    $respuesta = curl_exec($ch);
    $codigo = (int) curl_getinfo($ch, CURLINFO_HTTP_CODE);
    curl_close($ch);
    return [$codigo, $respuesta];
}

$base = getenv('TECNOCABLE_API_BASE');
$secret = getenv('PHP_SYNC_SECRET');
$alta = [
    'customer_ref' => 'SERVICIO-001', 'dni' => '12345678',
    'username' => '12345678-01', 'display_name' => 'Juan Perez',
    'password_hash' => password_hash('ClaveInicialUnica', PASSWORD_BCRYPT, ['cost' => 10]),
    'status' => 'ACTIVE', 'extra_screens' => 0,
    'extra_screens_expires_at' => null, 'revision' => 1,
];
[$codigo, $respuesta] = enviar('/v1/integrations/php/customer-service', $alta, $base, $secret);

$suspender = ['customer_ref' => 'SERVICIO-001', 'status' => 'SUSPENDED',
    'extra_screens' => 0, 'extra_screens_expires_at' => null, 'revision' => 2];
[$codigo, $respuesta] = enviar('/v1/integrations/php/customer-service', $suspender, $base, $secret);

$reactivar = ['customer_ref' => 'SERVICIO-001', 'status' => 'ACTIVE',
    'extra_screens' => 0, 'extra_screens_expires_at' => null, 'revision' => 3];
[$codigo, $respuesta] = enviar('/v1/integrations/php/customer-service', $reactivar, $base, $secret);

[$codigo, $respuesta] = enviar('/v1/integrations/php/customer-batch',
    ['customers' => [$alta]], $base, $secret);
// En lotes, inspeccionar json_decode($respuesta, true)['results'] elemento a elemento.
```

También hay un cliente de línea de comandos en `frank/client.php` que firma archivos JSON.

## Entrega confiable y reconciliación

Frank debe guardar cada cambio en una cola persistente/outbox dentro de la misma transacción que modifica el servicio. Confirmar la cola solo tras HTTP 200 o 204. Ante timeout o 503, reintentar con backoff exponencial y jitter (por ejemplo 5 s, 15 s, 45 s, 2 min, máximo 15 min). Ante 400/409/401, detener ese mensaje y alertar. Mantener revisiones por `customer_ref`, sin reiniciarlas. Para lotes, reintentar solo los elementos fallidos.

Reconciliar **todo el padrón diariamente** contra las revisiones/estados de esta API y reenviar diferencias con revisión mayor. Alertar si la cola crece, falta una ejecución o hay divergencias. Si se pierde una notificación de suspensión, el acceso puede continuar hasta el reintento o la reconciliación; el backend no puede deducir una suspensión nunca comunicada. La ausencia de una notificación tampoco demuestra que se pagó. Para un corte inmediato, Frank debe esperar la confirmación 200/204 o marcar el cambio pendiente hasta recibirla.

## Cambios respecto del contrato anterior

- DNI deja de ser único; se añade username único por servicio.
- `customer_ref` sigue identificando el servicio de forma inmutable.
- `expires_at` deja de controlar servicios PHP; Frank comunica estados al cambiar. No se actualiza vencimiento por cada pago mensual.
- El vencimiento de pantallas adicionales continúa vigente.
