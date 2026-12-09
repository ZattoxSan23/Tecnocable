# Pruebas de la API de baja GO — 28 de noviembre de 2026

Servidor de staging: `192.168.6.39:8088`. Ruta: `POST /v1/integrations/php/go-account-deactivations`. No se usó ni modificó ninguna cuenta real.

## Endpoint desplegado

| Prueba | Respuesta observada | Resultado |
| --- | ---: | --- |
| `/health/ready` | `200` | API disponible |
| Petición sin firma | `401` | Rechazada |
| Firma HMAC incorrecta | `401` | Rechazada |
| Petición firmada sin confirmación | `400` | Rechazada |
| Petición firmada con hora vencida | `401` | Rechazada |
| Petición firmada para cuenta inexistente | `401` | Rechazada |

## Flujo completo aislado

Se levantó PostgreSQL temporal en una red Docker separada y se ejecutaron los tests Go con una cuenta ficticia. El contenedor y la red se eliminaron al terminar.

- `TestDeactivateGOAccountRejectsUnsignedUnconfirmedAndStale`: pasó.
- `TestDeactivateGOAccountRetainsDataRevokesAccessAndBlocksResync`: pasó. Verifica `204` en la baja y repetición, estado `CANCELLED`, conservación del cliente y perfil, revocación del refresh token, `410` en un webhook posterior y `202` al registrar una solicitud de supresión.
- `TestPHPSyncLifecycle`: pasó.
- `TestLoginRejectsInactiveCustomerBeforeIssuingTokens/CANCELLED`: pasó. El servicio de autenticación no emite tokens a una cuenta cancelada.

Después de las pruebas, la API de staging seguía respondiendo `200` en `/health/ready`.

## Alcance pendiente

No se probó el formulario PHP de Frank ni el acceso desde su entorno separado. Frank debe validar sesión, CSRF, propiedad del servicio y confirmación antes de firmar la llamada. Tampoco se ejecutó una baja real en staging. La opción `request_data_erasure=true` registra la solicitud; no borra automáticamente datos personales.

Contrato para Frank: [05-entrega-frank-eliminacion.md](05-entrega-frank-eliminacion.md).
