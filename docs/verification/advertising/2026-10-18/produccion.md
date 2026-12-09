# Verificación de publicidad y edición para producción

## Datos y entrega comprobados

Pruebas con datos temporales en PostgreSQL y servicios aislados de Docker. La selección, autorización, confirmación y cierre utilizan la implementación real del servidor.

| Modalidad | Datos de entrada | Resultado comprobado |
|---|---|---|
| Participación en horario | 4 empresas, 1 de 4 partes cada una; 400 perfiles aptos | 100 apariciones confirmadas por empresa, 100 perfiles por empresa y 0 pendientes |
| Apariciones | Meta 1.000; 500 perfiles que completan dos ciclos | 1.000 apariciones, 500 perfiles distintos, 0 pendientes y venta completada |
| Perfiles diferentes | Meta 400; 500 perfiles candidatos | 400 confirmadas, 400 perfiles distintos, 0 pendientes y venta completada |

En estos escenarios homogéneos las confirmaciones reenviadas no duplican las cantidades. El resultado de cuatro empresas es una comprobación de reparto bajo las mismas condiciones de elegibilidad; no pronostica audiencia del negocio.

## Edición de contratos

- Navegador: ampliación de 12:00–13:00 a 12:00–15:00 cuando la hora original ya tiene sus cuatro partes ocupadas. Se conserva la parte propia, las tres partes de la otra venta y se añaden únicamente las horas nuevas.
- Conflicto real: otra empresa ocupa la nueva hora. Se informa la hora afectada y el guardado rechazado conserva versión, contadores, horario y reservas originales.
- Contratos activos de apariciones y perfiles: edición mantiene identificador, modalidad, meta e importe.
- Contratos con confirmaciones reales: ampliar el periodo mantiene las apariciones y perfiles alcanzados. La modalidad de perfiles distintos sigue excluyendo al perfil ya alcanzado; apariciones permite su siguiente ciclo válido.
- Reintento del mismo cambio: devuelve la misma versión guardada y no vuelve a comprar partes.
- Hora actual y contratos antiguos: conservar una hora previa no se trata como compra retroactiva. Se siguen rechazando horas pasadas nuevas y ampliaciones de partes en una hora actual que ya no tiene margen para mostrar el banner.

## Errores encontrados y corregidos

1. La ampliación podía rechazarse en los últimos segundos de una hora propia porque se validaba como si se estuviera comprando esa hora otra vez. Se conserva su asignación y se verifica por separado la capacidad que se añade.
2. Ventas antiguas sin `allowed_hours` podían interpretar la hora anterior como retroactiva. Se reconoce su periodo original para conservar horas completas ya incluidas.
3. La revisión final usaba el tiempo restante para declarar incompatible una reserva actual aunque la ampliación tuviera horas futuras válidas. La compatibilidad de la reserva se valida contra el contrato; la existencia de una futura oportunidad sigue comprobándose por separado.
4. La tabla podía conservar la respuesta previa al guardado. Ahora vuelve a consultar al cambiar el identificador o versión de la venta.
5. El contexto de reproducción no incluía `closed` y aceptaba ausencia de lease o el instante exacto de vencimiento. Selección y autorización ahora coinciden en excluir esos casos antes de reservar cupo.
6. El detalle de una hora recibía una fecha ISO como si fuera HH:mm. Se formatea en Perú, con fecha y fin correcto, incluso al cruzar medianoche.
7. Pausar desde el detalle actualizaba el estado visible pero conservaba la versión previa del contrato. Una edición inmediata podía rechazar el guardado por versión obsoleta. Ahora el detalle adopta la respuesta completa del servidor, incluida su nueva versión.

## Presentación del banner

El test de navegador sirve una entrada de prueba separada que importa `PlaybackAdHost`, `Banner`, su CSS, el cliente HTTP y la cola persistente reales de `packages/tv-client`. Usa un video sintético en reproducción y archivos cargados en el almacenamiento aislado. Respeta el sondeo real de 30 segundos y los dos segundos de visibilidad; no sustituye selección ni confirmación por respuestas falsas.

Se comprobaron cuatro banners de participación, dos apariciones del mismo perfil en ciclos distintos y la deduplicación de dos dispositivos del mismo perfil. Los casos de perfiles distintos se confirman con perfiles diferentes. Una imagen ausente debe terminar sin banner visible, sin vista confirmada y sin cupo pendiente.

El tiempo de consumo inicial y los ciclos adicionales se acreditan directamente en la base desechable para no esperar horas. La prueba espera el cierre confirmado por el servidor antes de acreditar el ciclo siguiente. Esto verifica el componente compartido de TV en Chromium; no representa una sesión manual en hardware LG, Samsung o Android.

## Interfaz final

Se retiraron «Comprobar un caso de espectador», su acceso «Cambiar frecuencia global» y el ensayo «Simular configuración». Configuración conserva las reglas reales de frecuencia. Las entradas auxiliares de E2E no forman parte del build del panel ni se publican en el despliegue.

## Comprobaciones

- Go completo de publicidad y audiencia con PostgreSQL: pasó con `-tags=integration`.
- Metas, elegibilidad y ampliaciones con `-race`: pasaron sin carreras detectadas.
- Contratos con confirmaciones previas y ampliación con `-race`: pasaron para IMPRESSIONS y REACH.
- 17 casos donde no debe reservarse anuncio: consumo insuficiente, pausa, buffering, segundo plano, sesión cerrada, presencia caducada y su límite exacto, lease ausente/caducada y su límite exacto, gracia de entrada, pausa global, material sin publicar/archivado, contenido incompatible, edad insuficiente y horario no vigente.
- Cliente compartido: 11 pruebas publicitarias pasaron.
- Admin: 251 pruebas pasaron; TypeScript y Vite compilaron correctamente. Continúa el aviso previo de bundle superior a 500 kB.
- Última ejecución E2E completa: 37 pruebas aprobadas, 0 fallos; incluye las tres modalidades, banners reales, imagen ausente, ampliaciones, conflictos y pausar/editar inmediatamente.

Se corrigió además una condición de arranque del ejecutor E2E: espera a que Chromium publique su pestaña antes de conectarse. Un fallo de arranque del navegador no se interpreta como un error del negocio.

## Entorno local actualizado

Se reconstruyeron API y panel del compose local de desarrollo. Tras recrear los servicios, se recargó Nginx para renovar sus direcciones de destino. La comprobación final devolvió `{"status":"ready"}` y el panel sirve `/admin/assets/index-gFGoP6Lb.js`.

El acceso de administrador, capacidades v3 y compilación de una hora futura respondieron correctamente. El intervalo guardado continúa en 3.600 segundos. Los archivos JavaScript finales no contienen los simuladores retirados ni la entrada de pruebas `mountAds`. Las ventas de prueba se ejecutaron en bases aisladas; el entorno local de negocio no recibió esas ventas. Los servicios temporales se eliminaron al finalizar.

## Evidencias

- [37 pruebas de navegador](produccion/navegador.log), [servidor con PostgreSQL](produccion/servidor.log), [concurrencia](produccion/concurrencia.log) y [edición con historial confirmado](produccion/edicion-con-historial.log).
- [251 pruebas del panel](produccion/admin-unit.log) y [compilación final](produccion/admin-build.log).
- [Ampliación de 12 a 15](produccion/ampliacion-12-a-15.png), [participaciones visibles](produccion/participaciones-visibles.png), [apariciones](produccion/apariciones-visibles.png), [repetición en otro ciclo](produccion/apariciones-repetidas.png) y [perfiles distintos](produccion/perfiles-visibles.png).

Comandos principales:

```sh
npm --prefix admin test
npm --prefix admin run build
npm run test --workspace=@tecnocable/tv-client -- src/advertising
```

Desde backend, usando la base temporal de pruebas:

```sh
go test -tags=integration ./internal/advertising/... ./internal/audience/... -count=1
go test -race -tags=integration ./internal/advertising/delivery -run 'TestCommercialModesDeliverActualGoals|TestPlaybackEligibilityPreventsUnwantedAds|TestExtendSaleKeepsStartedHours|TestExtendActiveSaleCountsOwnSlotsAndRollsBackRealConflict' -count=1 -v
```

Desde la raíz, con `CHROME_BIN` configurado:

```sh
npm --prefix admin run test:e2e
```
