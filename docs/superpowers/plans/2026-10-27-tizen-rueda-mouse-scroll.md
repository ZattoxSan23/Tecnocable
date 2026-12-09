# Rueda del mouse en Samsung Tizen — plan de implementación

**Objetivo:** la rueda debe desplazar contenido vertical en la app Samsung como lo hace en LG, sin romper el clic ni la navegación con el mando.

**Tamaño:** pequeño; un ajuste de manifiesto, una prueba de regresión y verificación en el emulador. No requiere cambios en backend ni en el cliente LG.

## Diagnóstico y decisión

El flujo actual es `mouse → Tizen → evento wheel → initializeTizen() → contenedor desplazable`. El último tramo ya existe en `tizen/src/platform/tizen.ts` y tiene pruebas con eventos sintéticos en `tizen/src/platform/wheelScroll.test.ts`. Sin embargo, `tizen/public/config.xml` incluye `pointing-device-support="disable"`, y el WGT firmado el 27 de octubre conserva ese atributo. [Samsung define esa opción como la forma de desactivar el mouse](https://developer.samsung.com/smarttv/develop/guides/fundamentals/configuring-tv-applications.html?device=htv); también [incluye la rueda entre las entradas del mouse](https://developer.samsung.com/smarttv/design/input-methods.html). Por eso, **la hipótesis principal** es que Tizen bloquea la entrada antes de que llegue al manejador JavaScript. Aún falta confirmar el comportamiento después de instalar un WGT corregido.

| Enfoque | Resultado esperado | Decisión |
| --- | --- | --- |
| Quitar `pointing-device-support="disable"` | Permite que el sistema entregue clic y rueda; reutiliza el manejador existente | Elegido: cambio mínimo respaldado por Samsung |
| Cambiar primero el manejador `wheel` | No resuelve un evento bloqueado antes de JavaScript | Solo si la prueba en emulador demuestra un segundo fallo |
| Copiar el comportamiento de LG al código compartido | Amplía el alcance y podría afectar LG | Descartado para este fallo específico |

**Riesgo observado:** Samsung advierte [problemas de foco del mouse en el emulador](https://developer.samsung.com/smarttv/develop/getting-started/using-sdk/tv-emulator/emulator-limitations.html). Si el evento no llega tras habilitar el mouse, el diagnóstico debe distinguir entre el emulador y la app antes de añadir otra solución.

## Tarea 1 — prueba y cambio mínimo

**Dependencias:** ninguna. **Archivos:** `tizen/public/config.xml`, `tizen/src/platform/tizen.test.ts`. **Criterio de aceptación:** el manifiesto fuente y el generado permiten el mouse; las pruebas existentes de rueda siguen pasando.

- [x] Añadir a `tizen/src/platform/tizen.test.ts` esta prueba, junto con el import de `readFileSync`:

  ```ts
  import { readFileSync } from 'node:fs';

  it('no desactiva la entrada del mouse en Samsung', () => {
    const config = readFileSync(new URL('../../public/config.xml', import.meta.url), 'utf8');
    expect(config).not.toMatch(/pointing-device-support=["']disable["']/);
  });
  ```

- [x] Ejecutar `npm --prefix tizen test -- src/platform/tizen.test.ts`. **Esperado antes del cambio:** falla la prueba nueva porque el manifiesto contiene `disable`.
- [x] Quitar únicamente `pointing-device-support="disable"` del elemento `<tizen:setting>` de `tizen/public/config.xml`. Samsung habilita el mouse por defecto.
- [x] Repetir `npm --prefix tizen test -- src/platform/tizen.test.ts` y ejecutar `npm --prefix tizen test -- src/platform/wheelScroll.test.ts`. **Esperado:** ambas suites pasan.
- [x] Ejecutar `npm --prefix tizen run build` y comprobar con `rg 'pointing-device-support' tizen/dist/config.xml` que el atributo no reaparece en la salida. **Esperado:** `rg` no encuentra coincidencias.

## Tarea 2 — validar el WGT en Samsung

**Dependencia:** tarea 1. **Archivos de producto:** ninguno adicional si la hipótesis se confirma. **Criterio de aceptación:** la rueda mueve la página y el contenedor bajo el puntero en la app instalada; clic y mando siguen funcionando.

- [x] Comprobar el emulador encendido y obtener el serial mediante `docker exec tecnocable-tizen-emulator /home/tizen/sdk-final/tools/sdb devices`. Se observó `emulator-26101`.
- [x] Firmar el nuevo `tizen/dist/` con el perfil `TecnocableSamsung`. Introducir las claves en la terminal interactiva; no pasarlas como argumentos ni guardarlas en el repositorio:

  ```bash
  docker exec -it tecnocable-tizen-emulator \
    /home/tizen/sdk-final/tools/ide/bin/tizen package -t wgt \
    -s TecnocableSamsung -- \
    /home/zattoxsan/Documentos/Tecnocable/tizen/dist
  ```
- [x] Confirmar que el WGT generado contiene `author-signature.xml` y `signature1.xml`, y que su `config.xml` ya no desactiva el apuntador: `unzip -l 'tizen/dist/Tecnocable GO.wgt'` y `unzip -p 'tizen/dist/Tecnocable GO.wgt' config.xml`.
- [x] Copiar el WGT a `tizen/dist/TecnocableGO.wgt`; usar el serial mostrado por SDB para instalar y abrir el ID `TCGO000001.TecnocableGO`:

  ```bash
  cp 'tizen/dist/Tecnocable GO.wgt' tizen/dist/TecnocableGO.wgt
  serial="$(docker exec tecnocable-tizen-emulator /home/tizen/sdk-final/tools/sdb devices | awk '$2=="device" {print $1; exit}')"
  test -n "$serial"
  docker exec tecnocable-tizen-emulator /home/tizen/sdk-final/tools/ide/bin/tizen install-permit -s "$serial"
  docker exec tecnocable-tizen-emulator /home/tizen/sdk-final/tools/ide/bin/tizen install -s "$serial" --name TecnocableGO.wgt -- /home/zattoxsan/Documentos/Tecnocable/tizen/dist
  docker exec tecnocable-tizen-emulator /home/tizen/sdk-final/tools/ide/bin/tizen run -s "$serial" -p TCGO000001.TecnocableGO
  ```
- [ ] En una pantalla que realmente tenga contenido vertical fuera de la vista, girar la rueda abajo y arriba. **Esperado:** cambia la posición vertical en ambos sentidos. Probar un diálogo cuyo contenido exceda su altura. **Esperado:** se mueve el diálogo y no la página de fondo.
- [ ] Pulsar con el mouse y recorrer la misma pantalla con las flechas y OK del mando. **Esperado:** el clic selecciona y el foco del mando conserva su recorrido.

### Si la prueba manual falla

No añadir otro parche a ciegas. Abrir el Web Inspector del emulador y observar, en este orden:

1. ¿Llega `wheel` al `document` al girar la rueda? En la consola de Web Inspector, ejecutar `document.addEventListener('wheel', e => console.log('wheel', e.deltaY, e.deltaMode, e.target), { passive: true })` y girar la rueda. Si no llega, comprobar que el WGT instalado es el nuevo y repetir con mouse sobre la app enfocada; contrastar en TV Samsung física si es posible.
2. Si llega, registrar `deltaY`, `deltaMode`, `event.target` y el contenedor elegido por `initializeTizen()`.
3. Si el contenedor es correcto, comparar `scrollHeight`, `clientHeight` y `scrollTop` antes y después de un cuadro de animación. Corregir solo la condición que impide el movimiento y añadir una prueba que reproduzca ese caso.

**Cierre:** pruebas enfocadas y build correctos, WGT con ambas firmas y manifiesto corregido, y desplazamiento comprobado en el emulador. La validación en una TV física sigue siendo necesaria para afirmar compatibilidad en hardware real.
