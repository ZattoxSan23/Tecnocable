# Guía para Frank: conectar PHP con Tecnocable

**Entorno disponible:** staging, migración 000056 aplicada y probada. **Base:** `http://192.168.6.39:8088`. Esta dirección es privada; funciona solo si el servidor PHP tiene ruta a esa LAN o a una VPN conectada. Para enviar datos reales, usar HTTPS o una VPN segura entre servidores. La app de TV se comunica con Tecnocable; la clave HMAC solo va en el servidor PHP.

## 1. Qué hace cada sistema

| Sistema de Frank (PHP) | Tecnocable (Go) |
| --- | --- |
| Administra clientes, pagos, cortes, reactivaciones y cobro de pantallas extras. | Crea cuentas de streaming y el perfil Principal. |
| Decide si **cada servicio** está `ACTIVE`, `SUSPENDED` o `CANCELLED`. | Aplica ese estado al login, las sesiones y las reproducciones. |
| Asigna `customer_ref`, `username`, DNI y contraseña inicial. | Mantiene la identidad, el hash bcrypt y el límite de 2 pantallas base más extras. |
| Envía cambios y reintentos a esta API. | Responde por solicitud e impide aplicar revisiones antiguas. |

**Un DNI puede tener varios servicios.** Cada uno necesita su propio `customer_ref` y un `username` único para entrar a la app. `12345678-01` es solo un ejemplo: también sirven `TC000184` o `123456789`. Frank decide el formato. El username distingue mayúsculas de minúsculas, admite de 1 a 128 **bytes UTF-8** y no debe tener espacios al principio o al final. Usar códigos ASCII evita confusiones con letras acentuadas. Evita cambiarlo una vez entregado al cliente; si lo cambias, entrará con el nuevo valor.

`customer_ref` es la referencia estable e inmutable de **ese servicio** en PHP, no la referencia general del titular. Debe ser única, de 1 a 128 bytes UTF-8 y sin espacios exteriores. No la recicles ni la cambies por renovación. El prefijo `local-customer-` está reservado por Tecnocable y no debe usarse en altas PHP. El DNI del titular se envía como texto de exactamente ocho dígitos; puede repetirse en distintos servicios y no se cambia después de crear la cuenta.

## 2. Conexión desde el servidor PHP

Primero, Frank ejecuta **desde su servidor PHP**, no desde una computadora que quizá está en otra red:

```bash
curl -i --connect-timeout 5 http://192.168.6.39:8088/health/ready
```

Debe obtener HTTP 200. `http://192.168.6.39:8088/` puede responder `NOT_FOUND` normalmente: la API no tiene página de inicio. Si `/health/ready` no conecta, revisar ruta, firewall y VPN. Ser el proveedor de Internet no da acceso automático a la IP privada `192.168.6.39`. No exponer la clave HMAC ni el padrón mientras se diagnostica la red.

En el servidor PHP, configurar variables de entorno accesibles solo al proceso PHP:

```text
TECNOCABLE_API_BASE=http://192.168.6.39:8088
PHP_SYNC_SECRET=<clave HMAC actual entregada por privado>
```

No copiar una clave de esta guía: Frank debe recibir la **clave actual** por un canal privado y cargar exactamente el mismo valor que usa el backend en staging. El secreto necesita al menos 32 bytes. No va en JavaScript, la app TV, una URL, un repositorio ni los logs. Cambiarlo de un solo lado produce HTTP 401.

## 3. Endpoints disponibles

| Método y ruta | Quién lo usa | Función |
| --- | --- | --- |
| `GET /health/ready` | PHP/operaciones | Comprobar que staging responde. Sin HMAC. |
| `POST /v1/integrations/php/customer-service` | PHP de Frank | Crear o actualizar **un servicio**. Requiere HMAC. |
| `POST /v1/integrations/php/customer-batch` | PHP de Frank | Importar o reconciliar de 1 a 100 servicios. Requiere HMAC. |
| `POST /v1/auth/login` | App/cliente, o prueba controlada | Entrar con username y contraseña. No requiere HMAC. |
| `POST /v1/integrations/php/device-approvals` | PHP de Frank, **opcional** | Aprobar un código de vinculación de TV si Frank decide ofrecer ese flujo. Requiere HMAC. No hace falta para el login normal. |

No hay un endpoint de consulta o exportación del padrón para PHP en este contrato. Frank debe conservar sus referencias, revisiones, respuestas y cola de envíos.

## 4. Firma obligatoria en los endpoints PHP

Construir el JSON una sola vez, firmar **los bytes exactos** de ese JSON con HMAC-SHA256 y enviar exactamente esos bytes. Encabezados:

```text
Content-Type: application/json
X-Tecnocable-Signature: sha256=<firma hexadecimal>
```

En PHP:

```php
$body = json_encode($datos, JSON_UNESCAPED_UNICODE | JSON_THROW_ON_ERROR);
$firma = hash_hmac('sha256', $body, getenv('PHP_SYNC_SECRET'));
```

No volver a serializar `$datos` después de calcular `$firma`. HMAC valida autoría e integridad, pero no cifra el DNI ni el hash: para clientes reales hace falta HTTPS o VPN segura.

## 5. Campos de cada servicio

| Campo JSON | Alta | Actualización | Regla |
| --- | --- | --- | --- |
| `customer_ref` | Obligatorio | Obligatorio | ID inmutable y único del servicio, 1–128 bytes UTF-8. |
| `dni` | Obligatorio | Omitir si no cambia | Texto de 8 dígitos. Si se envía en una actualización debe coincidir con el original. |
| `username` | Obligatorio | Omitir si no cambia | Usuario único de 1–128 bytes UTF-8, sin formato fijo. |
| `display_name` | Obligatorio | Omitir si no cambia | Nombre visible, de 2–80 bytes UTF-8 tras quitar espacios exteriores. |
| `password_hash` | Obligatorio | **Solo si cambia la contraseña** | Hash bcrypt compatible con PHP: `$2y$`, `$2b$` o `$2a$`, costo 10, 11 o 12. No enviar contraseña en claro. |
| `status` | Obligatorio | Obligatorio | `ACTIVE`, `SUSPENDED` o `CANCELLED`. |
| `extra_screens` | Enviar `0` si no hay extras | Enviar valor vigente | Entero de 0 a 20 adicionales a las 2 pantallas base. Omitirlo equivale a 0. |
| `extra_screens_expires_at` | `null` si no hay extras | Enviar valor vigente | Fecha RFC3339 con zona horaria si `extra_screens > 0`. Al vencer, dejan de sumarse. |
| `revision` | Empezar en 1 | Aumentar por servicio | Entero positivo, estrictamente creciente para que se aplique un cambio. |
| `expires_at` | Omitir | Omitir | Campo antiguo aceptado, pero **ignorado para servicios administrados por PHP**. |

El JSON de actualización es un **estado completo del servicio**, no un PATCH para pantallas: siempre enviar el estado y el número vigente de extras. En una actualización pueden omitirse los datos de identidad y el hash que no cambiaron. Se rechazan campos desconocidos.

Generar contraseñas iniciales únicas y entregarlas al cliente por un canal apropiado. PHP envía únicamente el hash:

```php
$hash = password_hash($claveInicial, PASSWORD_BCRYPT, ['cost' => 10]);
```

No convertir MD5/SHA1 a bcrypt sin conocer la contraseña original. Para bcrypt, limitar la contraseña de acceso a 72 bytes. Si el hash no cambia, **reutilizar exactamente el hash guardado o, mejor, omitir `password_hash`**. Un bcrypt nuevo para la misma contraseña también parece un cambio y cerrará sesiones.

## 6. Operaciones que Frank debe programar

### Crear un servicio

`POST /v1/integrations/php/customer-service`

```json
{
  "customer_ref": "SERVICIO-001",
  "dni": "12345678",
  "username": "TC000184",
  "display_name": "Juan Perez",
  "password_hash": "REEMPLAZAR_CON_BCRYPT_REAL_GENERADO_EN_PHP",
  "status": "ACTIVE",
  "extra_screens": 0,
  "extra_screens_expires_at": null,
  "revision": 1
}
```

El texto de `password_hash` es un marcador: hay que sustituirlo por los 60 caracteres del bcrypt real. Una alta correcta responde HTTP 200 con `{"applied":true}`. Tecnocable crea la cuenta y el perfil Principal. Si el servicio aún no debe entrar, Frank puede crearlo con `SUSPENDED`.

### Suspender por corte del servicio

Cuando el PHP decida el corte, enviar el **servicio concreto**. No suspender por DNI; otros servicios del mismo titular pueden seguir activos.

```json
{
  "customer_ref": "SERVICIO-001",
  "status": "SUSPENDED",
  "extra_screens": 0,
  "extra_screens_expires_at": null,
  "revision": 2
}
```

Tras aplicarse, se impiden nuevos logins, refresh y autorizaciones de reproducción de ese servicio. Una reproducción ya iniciada se corta en su siguiente heartbeat/autorización. Un enlace de video directo ya entregado por un proveedor externo puede seguir funcionando hasta su expiración o revocación externa.

### Reactivar después del pago o regularización

```json
{
  "customer_ref": "SERVICIO-001",
  "status": "ACTIVE",
  "extra_screens": 0,
  "extra_screens_expires_at": null,
  "revision": 3
}
```

Frank **no envía una petición por cada mensualidad pagada** mientras el servicio permanezca `ACTIVE`. Solo envía `ACTIVE` al cambiar de suspendido a activo. No necesita enviar `expires_at`. La fecha de vencimiento de cuentas creadas directamente en Tecnocable sigue siendo independiente de esta integración.

### Cancelar un servicio

Mismo endpoint y estado completo, con `"status":"CANCELLED"` y revisión mayor. `CANCELLED` bloquea acceso. Este contrato no ofrece eliminación de cuentas; conservar `customer_ref` evita reutilizar accidentalmente la identidad y el historial.

### Cambiar la contraseña

Enviar el nuevo bcrypt y revisión mayor. No es necesario repetir DNI, username ni nombre:

```json
{
  "customer_ref": "SERVICIO-001",
  "password_hash": "NUEVO_BCRYPT_REAL_GENERADO_EN_PHP",
  "status": "ACTIVE",
  "extra_screens": 0,
  "extra_screens_expires_at": null,
  "revision": 4
}
```

Cuando cambia el hash, Tecnocable revoca los refresh tokens y deja inválidos los access tokens anteriores al validarlos de nuevo. El cliente entra con la contraseña nueva. Enviar una revisión antigua o el mismo hash exacto no cambia la contraseña ni cierra sesiones.

### Cambiar el username o el nombre

Enviar `username` o `display_name` nuevos junto con estado completo y revisión mayor. Un username que ya pertenece a otro servicio responde 409. **No cambiar `customer_ref`** para hacer esta actualización; una referencia distinta es otra cuenta.

### Comprar, renovar o vencer pantallas extras

Frank cobra y decide el número contratado. El backend mantiene **2 pantallas base** por cuenta. Para agregar una pantalla hasta el 31 de enero de 2027:

```json
{
  "customer_ref": "SERVICIO-001",
  "status": "ACTIVE",
  "extra_screens": 1,
  "extra_screens_expires_at": "2027-01-31T23:59:59Z",
  "revision": 5
}
```

El límite efectivo será 3 mientras esa fecha sea futura, y volverá a 2 cuando venza. Para retirar extras, enviar `extra_screens: 0` y `extra_screens_expires_at: null` con otra revisión. El cobro y el precio de la pantalla adicional son responsabilidad del PHP de Frank; la app TV no cobra en este flujo.

### Importar clientes existentes o reconciliar por lotes

`POST /v1/integrations/php/customer-batch`. Firmar el cuerpo completo. Máximo 100 elementos y 256 KiB por solicitud; empezar con lotes de 50.

```json
{
  "customers": [
    {
      "customer_ref": "SERVICIO-001",
      "dni": "12345678",
      "username": "TC000184",
      "display_name": "Juan Perez",
      "password_hash": "BCRYPT_REAL_DEL_CLIENTE",
      "status": "ACTIVE",
      "extra_screens": 0,
      "extra_screens_expires_at": null,
      "revision": 1
    },
    {
      "customer_ref": "SERVICIO-002",
      "dni": "12345678",
      "username": "123456789",
      "display_name": "Juan Perez",
      "password_hash": "OTRO_BCRYPT_REAL",
      "status": "SUSPENDED",
      "extra_screens": 0,
      "extra_screens_expires_at": null,
      "revision": 1
    }
  ]
}
```

Los hashes de arriba son marcadores. HTTP global 200 **no significa que todos pasaron**. Cada elemento se procesa en una transacción independiente y tiene su propio resultado:

```json
{
  "results": [
    {"index": 0, "customer_ref": "SERVICIO-001", "status": 200, "applied": true},
    {"index": 1, "customer_ref": "SERVICIO-002", "status": 204, "applied": false}
  ]
}
```

`index` empieza en 0. Revisar cada `status`; reenviar solo los fallidos. Las altas del padrón real deben usar los IDs estables que Frank ya controla. Si una cuenta fue importada antes, no reiniciar su `revision` en 1: una revisión igual o menor recibe 204 y no cambia nada.

### Login de prueba

`POST /v1/auth/login`, **sin HMAC**:

```json
{"username":"TC000184","password":"ClaveDelCliente"}
```

Una respuesta 200 contiene tokens, el `customer_ref` del servicio, el perfil Principal y `max_concurrent_streams`. Contraseña incorrecta o DNI ambiguo: 401. Servicio suspendido/cancelado: 403. El login antiguo por `dni` solo funciona si ese DNI identifica **una única cuenta**; Frank debe enseñar siempre el username por servicio a sus clientes. No registrar tokens ni contraseñas de estas pruebas.

### Aprobación de TV desde un portal PHP (opcional)

Si Frank más adelante autentica al cliente en su propio portal y quiere aprobar un código mostrado por la TV, puede firmar y enviar `{"customer_ref":"SERVICIO-001","user_code":"ABCD-EFGH"}` a `POST /v1/integrations/php/device-approvals`. Responde 204 si se aprobó; 403 si el servicio no está activo; 409 si el código no está disponible. **No es necesario** implementar este flujo para registrar cuentas ni para el login normal por username y contraseña.

## 7. Cliente PHP mínimo

Este código firma y envía una solicitud. Colocarlo en un servicio PHP privado, nunca en el navegador ni la app:

```php
<?php
declare(strict_types=1);

function enviarTecnocable(string $ruta, array $datos): array
{
    $base = rtrim((string) getenv('TECNOCABLE_API_BASE'), '/');
    $secret = (string) getenv('PHP_SYNC_SECRET');
    if ($base === '' || strlen($secret) < 32) {
        throw new RuntimeException('Falta configurar la integración');
    }
    $body = json_encode($datos, JSON_UNESCAPED_UNICODE | JSON_THROW_ON_ERROR);
    $firma = hash_hmac('sha256', $body, $secret);
    $ch = curl_init($base . $ruta);
    curl_setopt_array($ch, [
        CURLOPT_POST => true,
        CURLOPT_POSTFIELDS => $body,
        CURLOPT_RETURNTRANSFER => true,
        CURLOPT_CONNECTTIMEOUT => 5,
        CURLOPT_TIMEOUT => 30,
        CURLOPT_HTTPHEADER => [
            'Content-Type: application/json',
            'X-Tecnocable-Signature: sha256=' . $firma,
        ],
    ]);
    $response = curl_exec($ch);
    $status = (int) curl_getinfo($ch, CURLINFO_HTTP_CODE);
    $error = $response === false ? curl_error($ch) : null;
    curl_close($ch);
    if ($error !== null) {
        throw new RuntimeException('Error de conexión: ' . $error);
    }
    return [$status, $response];
}

$alta = [
    'customer_ref' => 'SERVICIO-001',
    'dni' => '12345678',
    'username' => 'TC000184',
    'display_name' => 'Juan Perez',
    'password_hash' => password_hash('ClaveInicialUnica', PASSWORD_BCRYPT, ['cost' => 10]),
    'status' => 'ACTIVE',
    'extra_screens' => 0,
    'extra_screens_expires_at' => null,
    'revision' => 1,
];
[$status, $body] = enviarTecnocable('/v1/integrations/php/customer-service', $alta);

$suspender = [
    'customer_ref' => 'SERVICIO-001', 'status' => 'SUSPENDED',
    'extra_screens' => 0, 'extra_screens_expires_at' => null, 'revision' => 2,
];
[$status, $body] = enviarTecnocable('/v1/integrations/php/customer-service', $suspender);

$reactivar = $suspender;
$reactivar['status'] = 'ACTIVE';
$reactivar['revision'] = 3;
[$status, $body] = enviarTecnocable('/v1/integrations/php/customer-service', $reactivar);

$pantallaExtra = $reactivar;
$pantallaExtra['extra_screens'] = 1;
$pantallaExtra['extra_screens_expires_at'] = '2027-01-31T23:59:59Z';
$pantallaExtra['revision'] = 4;
[$status, $body] = enviarTecnocable('/v1/integrations/php/customer-service', $pantallaExtra);

$nuevoHash = password_hash('NuevaClaveUnica', PASSWORD_BCRYPT, ['cost' => 10]);
$cambioClave = $pantallaExtra;
$cambioClave['password_hash'] = $nuevoHash;
$cambioClave['revision'] = 5;
[$status, $body] = enviarTecnocable('/v1/integrations/php/customer-service', $cambioClave);

[$status, $body] = enviarTecnocable('/v1/integrations/php/customer-batch',
    ['customers' => [$cambioClave]]);
// En un lote hay que revisar cada elemento de json_decode($body, true)['results'].
```

El ejemplo es demostrativo: generar una contraseña distinta por cliente, persistir la referencia/revisión en PHP y no imprimir ni guardar contraseñas en logs. La última llamada del ejemplo reenvía la revisión 5 y por eso puede dar 204 por elemento; una importación real debe contener los servicios que aún necesitan sincronización. Para lotes, revisar siempre `results[]`.

## 8. Respuestas y decisión de reintento

| Respuesta | Qué significa | Qué debe hacer Frank |
| --- | --- | --- |
| 200 individual | Cambio aplicado. | Marcar esa revisión como confirmada. |
| 204 individual | Revisión igual o anterior; no se aplicó. | Verificar que la revisión esperada ya se había enviado. No asumir que un cambio nuevo se aplicó. |
| 200 lote | Se procesó el sobre. | Revisar **cada** `results[i].status`; solo confirmar los elementos 200/204 correctos. |
| 400 | JSON, campos, hash o tamaño inválido. | Corregir; no repetir infinitamente el mismo mensaje. |
| 401 | Firma/secreto incorrecto. | Corregir configuración y verificar que los bytes firmados son los enviados. |
| 409 | `customer_ref`, DNI o username en conflicto. | Revisar la identidad antes de reintentar. |
| 503 | Base o integración temporalmente no disponible. | Reintentar con espera progresiva. |
| Timeout o caída de red | Resultado desconocido. | Reenviar **exactamente la misma revisión**; la idempotencia evita duplicados. |

El cuerpo individual tiene límite de 16 KiB; el lote, 256 KiB. Las respuestas de error individuales son texto simple; no asumir que siempre recibirás JSON. Nunca registrar cuerpos completos de clientes, hashes, secretos, tokens o contraseñas.

## 9. Cola, revisiones y reconciliación: trabajo imprescindible en PHP

1. En la misma transacción de PHP que crea o cambia un servicio, guardar un evento pendiente en una **cola persistente/outbox** con `customer_ref`, la revisión y el estado completo que se enviará.
2. Un trabajador envía el evento firmado. Confirmarlo en la cola tras 200. Un 204 indica que la API ya tiene una revisión igual o superior; si no hay constancia previa de 200 para ese estado, **no asumir que el estado deseado quedó aplicado**: alertar o reafirmarlo con una revisión nueva. Ante timeout/503, reintentar la misma revisión con backoff y jitter, por ejemplo 5 s, 15 s, 45 s, 2 min, hasta 15 min; alertar si el retraso crece.
3. Procesar eventos de un mismo `customer_ref` **en orden**, sin dos trabajadores enviando revisiones contrapuestas a la vez. Nunca reiniciar el contador al renovar, suspender o cambiar contraseña.
4. Ante 400/401/409, poner el evento en revisión manual con alerta; no borrarlo silenciosamente.
5. Una vez al día, generar desde el padrón PHP una **foto completa del estado actual** de todos los servicios y enviarla en lotes. Como esta API no tiene GET para comparar revisiones, asignar a cada servicio una revisión **nueva y mayor** antes de enviar su foto. Incluir `customer_ref`, DNI, username, nombre y **el mismo hash bcrypt ya guardado**, además del estado completo: así se recupera incluso un alta cuya notificación se perdió. No generar un bcrypt nuevo para esta foto. Guardar el resultado individual de cada elemento y reintentar fallidos. Esta reconciliación diaria sí genera llamadas, pero evita depender de cada pago mensual.
6. Alertar si falta una ejecución diaria, hay eventos pendientes antiguos o una suspensión sigue sin confirmación. Para un corte que deba ser inmediato, marcarlo pendiente hasta que la API confirme 200/204 coherente con la revisión esperada.

**La ausencia de un evento no prueba un pago.** Si PHP nunca comunica una suspensión, Tecnocable no puede conocerla. La reconciliación periódica reduce el tiempo de divergencia, pero no sustituye el envío y la confirmación del corte.

## 10. Prueba de aceptación que Frank debe realizar

1. Comprobar `/health/ready` desde su servidor PHP.
2. Crear **dos servicios ficticios con el mismo DNI**, dos `customer_ref` y dos usernames distintos; uno puede ser `TC000184` para probar que no hay formato fijo.
3. Verificar login con cada username y que ambos muestran dos pantallas base y su propio `customer_ref`.
4. Repetir el mismo JSON y revisar HTTP 204. Probar una revisión menor y comprobar que no revierte el estado.
5. Suspender solo uno y comprobar login 403 en ese servicio y login 200 en el otro.
6. Reactivarlo con revisión mayor y comprobar login 200 sin enviar fecha mensual de vencimiento.
7. Enviar un extra con fecha futura y comprobar tres pantallas; probar el vencimiento de ese extra.
8. Cambiar contraseña con bcrypt nuevo y confirmar que la antigua deja de funcionar y que se revocan sesiones anteriores.
9. Enviar un lote mixto y revisar cada estado de `results[]`. Dejar los servicios ficticios en `CANCELLED` al terminar.

Tecnocable ya pasó estas pruebas básicas en staging con cuentas sintéticas y PostgreSQL aislado. La prueba de Frank confirma además que **su** servidor tiene ruta, secreto correcto y código PHP compatible.

## 11. Qué debe entregarnos Frank y qué le entregamos nosotros

**Frank implementa y conserva:** ID estable por servicio, username único, DNI, nombre, hash bcrypt, estado, extras y vencimiento de extras, revisión creciente, cola con reintentos, importación inicial y reconciliación diaria. También entrega al cliente su username y contraseña inicial.

**Nosotros le entregamos:** esta guía, la URL/rutas de staging y la clave HMAC **actual** por canal privado. El ejemplo ejecutable [client.php](client.php) puede ayudarle a probar las firmas. No necesita darnos un endpoint de su PHP para esta sincronización: su PHP llama a nuestros endpoints.

**Antes de datos reales:** confirmar conectividad privada segura o HTTPS, probar con una cuenta ficticia y acordar cómo se entregan las contraseñas iniciales a los clientes. No enviar un padrón real a staging por HTTP abierto.
