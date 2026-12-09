# Estado de implementación Samsung Tizen

Fecha: 2026-10-14.

## Implementado

- API de emparejamiento `TIZEN_TV`, CORS con `TV_ALLOWED_ORIGINS` y compatibilidad LG.
- Un paquete React compartido para LG/Samsung, con namespace IndexedDB independiente y la misma UI de login, perfiles, catálogo, cuenta y búsqueda.
- Entrada Tizen, `config.xml`, recursos locales, build clásico dirigido a Chromium 76, scripts de empaquetado e instalación.
- Teclas Return/PlayPause, registro multimedia y salida de aplicación.
- AVPlay para reproducción principal y tráilers directos, lease, heartbeat, progreso, reanudación, señales de audiencia, controles, selección de pistas, marcadores y sprites.
- Preview AVPlay exclusivo para canal y tráilers directos cuando se puede silenciar el audio; protección de canal gestionada por el controlador común.
- Tokens de diseño CSS/Kotlin y fallback de foco y flex gap para motor web antiguo.

## Verificación local

`npm --prefix webos test`: 171/171. `npm --prefix tizen test`: 6/6. `npm ci`, typecheck de ambos clientes y build LG/Tizen: correctos. Pruebas Go afectadas: correctas. `:app:testLanDebugUnitTest` ejecutó 356 pruebas, con un fallo previo ajeno a los tokens visuales: `SessionAuthenticatorTest.invalidRefreshDoesNotLoopOrDiscardPendingSessionOnNetworkFailure` espera HTTP 401, mientras el autenticador lanza IOException para refresh HTTP 503. La compilación Android sí pasó.

Se instaló Tizen Studio completo 10.0 con Samsung TV Emulator 10.0 en `.tools/tizen-home/sdk-final`, mediante Ubuntu 22.04 en Docker porque el host usa Arch Linux. La imagen oficial descargada coincide con SHA-256 `bc76f40e6809a0c6006318eed7e0cbc8963a3a0a32701de0166def8491dbab1a`. La VM `Tecnocable-Samsung-TV` se creó a 1080p, 1024 MiB, KVM y GL. `em-cli launch` confirmó el arranque, QEMU siguió activo y `sdb devices` mostró `emulator-26101 device Tecnocable-Samsung-TV`. [Captura de arranque](emulator-boot.png). El comando reproducible es `./tizen/emulator/run.sh`.

El 14 de octubre se reconstruyó el cliente y pasaron sus pruebas. Se instaló Samsung Certificate Extension 2.0.75, se creó el perfil `TecnocableSamsung` con el DUID del emulador, y se generó un WGT con firmas de autor y distribuidor. El emulador rechazó primero el nombre del WGT por contener espacios y luego el certificado porque su reloj estaba atrasado; al copiar el archivo como `TecnocableGO.wgt` y reiniciar la VM, la instalación y el arranque con `tizen run` concluyeron correctamente. La API local se actualizó para aceptar `TIZEN_TV` y devolvió HTTP 201 al crear un código de vinculación. Se añadió el logo de login al paquete Tizen.

Se corrigió la navegación de fotogramas en Android, webOS y Tizen: izquierda/derecha siguen moviendo la vista previa aunque el chrome esté visible, la selección no se confirma automáticamente tras dos segundos, y Abajo la cancela y oculta los controles. Pasaron 172 pruebas webOS, 7 pruebas Tizen y la prueba unitaria Android del estado del reproductor; compilaron los tres clientes. La versión final Tizen se volvió a firmar, instalar y lanzar en el emulador. Una captura de la app abierta mostró los cuatro perfiles con sus colores.

## Pendiente de dispositivo y distribución

`tizen` y `sdb` están en el contenedor Ubuntu, no en el PATH del host Arch. Quedan por medir el origen CORS empaquetado y verificar la reproducción con contenido real en la app instalada. No hay pruebas todavía en un televisor físico de codecs/AVPlay, recorte de video en tarjetas, subtítulos por fuente o estabilidad prolongada. La paridad visual con capturas de Samsung sigue pendiente.
