# Tecnocable GO para Samsung Tizen

Cliente React + TypeScript que usa las pantallas y estilos de `@tecnocable/tv-client` junto con Samsung AVPlay para HLS y MP4. El objetivo provisional es Tizen 6.0 o superior (TV 2021+); la compatibilidad de un modelo exige prueba en hardware.

## Desarrollo

Desde la raíz: `npm ci`. Copia `.env.example` a `.env.local` y define `VITE_API_BASE_URL` con una dirección de la API accesible desde la TV, además de `VITE_TIZEN_ALLOWED_ORIGINS` con todos los orígenes exactos de API, medios e imágenes que usa el catálogo. Evita `localhost` y direcciones del emulador Android. Si cambia la IP del servidor, actualiza esos valores y reconstruye; lo más estable es usar un nombre DNS local fijo. El build genera permisos Tizen explícitos, sin comodines; en producción todos deben usar HTTPS.

- `npm --prefix tizen run dev`: vista de interfaz en navegador. AVPlay no está disponible ahí; la reproducción muestra un error recuperable.
- `npm --prefix tizen test`: pruebas del adaptador AVPlay y control remoto.
- `npm --prefix tizen run build`: salida estática en `tizen/dist/` con `config.xml`.
- `npm --prefix tizen run build:lan`: build de prueba LAN usando `tizen/.env.local`.
- `TIZEN_CERT_PROFILE=miPerfil npm --prefix tizen run package:tizen`: firma WGT con Tizen Studio CLI.
- `TIZEN_CERT_PROFILE=miPerfil npm --prefix tizen run package:tizen:lan`: firma el build LAN para instalarlo en un emulador/TV de prueba.
- `TIZEN_WGT=/ruta/app.wgt TIZEN_SERIAL=emulator-26101 npm --prefix tizen run install:tizen`: instala usando el serial SDB. También admite `TIZEN_TARGET=miTV` si se conoce el nombre del destino.

`tizen` y `sdb` deben proceder del SDK oficial Samsung TV Extension. El certificado de autor y distribución se crea fuera del repositorio; nunca se guarda aquí. El paquete WGT necesita firma antes de instalarse. Consulta [la CLI oficial de Samsung](https://developer.samsung.com/smarttv/develop/getting-started/using-sdk/command-line-interface.html).

## Emulador Samsung TV instalado en este equipo

El SDK completo de Tizen 10.0 y Samsung TV Emulator 10.0 están en `.tools/tizen-home/sdk-final` (ignorado por Git). En Arch Linux se ejecutan dentro del contenedor Ubuntu definido en `tizen/emulator/Dockerfile`, con acceso a KVM, GPU y la pantalla local. La VM se llama `Tecnocable-Samsung-TV` y usa 1080p con 1024 MiB de RAM.

Desde la raíz del proyecto, `./tizen/emulator/run.sh` abre el emulador o informa si ya está encendido. Para comprobar la conexión: `docker exec tecnocable-tizen-emulator /home/tizen/sdk-final/tools/sdb devices`. Para detener el entorno: `docker stop tecnocable-tizen-emulator`. El script vuelve a crear el contenedor al siguiente inicio y conserva el SDK y la VM en `.tools/tizen-home`.

El audio del emulador sale por el servidor PulseAudio compatible del anfitrión (PipeWire Pulse o PulseAudio). `run.sh` comprueba su socket, lo comparte con Docker y configura ALSA dentro del contenedor; si falta el socket, muestra un error antes de arrancar. Tras modificar `tizen/emulator/Dockerfile`, reconstruye la imagen con `docker build -t tecnocable-tizen-emulator:10.0 tizen/emulator` y vuelve a ejecutar `run.sh`. El script reemplaza el contenedor si usa una imagen anterior. Para diagnosticar el audio, busca `alsa:`, `audio:` o `Failed to create voice` en `.tools/tizen-home/sdk-final-data/emulator/vms/Tecnocable-Samsung-TV/logs/emulator.log`.

El arranque se verificó con SDB `emulator-26101` y con [una captura de la pantalla inicial](../docs/verification/samsung-tizen/emulator-boot.png). El emulador permite validar interfaz, navegación y flujo general; AVPlay, codecs y DRM necesitan también pruebas en una TV Samsung física.

Para ejecutar este cliente en el emulador Samsung TV 10.0 se necesita un **certificado Samsung**. La [política oficial de instalación](https://developer.samsung.com/smarttv/develop/getting-started/using-sdk/tv-emulator/application-install-policy.html) exige esa firma desde TV Extension 7.0.1. Este equipo ya tiene el perfil local `TecnocableSamsung` y el DUID del emulador registrado. El certificado y la sesión de Samsung son personales y están fuera de Git.

Después de crear el perfil, desde la raíz del proyecto:

```sh
./tizen/emulator/run.sh
npm --prefix tizen run build
docker exec -it tecnocable-tizen-emulator /home/tizen/sdk-final/tools/ide/bin/tizen package -t wgt -s TecnocableSamsung -- /home/zattoxsan/Documentos/Tecnocable/tizen/dist
cp 'tizen/dist/Tecnocable GO.wgt' tizen/dist/TecnocableGO.wgt
docker exec tecnocable-tizen-emulator /home/tizen/sdk-final/tools/ide/bin/tizen install-permit -s emulator-26101
docker exec tecnocable-tizen-emulator /home/tizen/sdk-final/tools/ide/bin/tizen install -s emulator-26101 --name TecnocableGO.wgt -- /home/zattoxsan/Documentos/Tecnocable/tizen/dist
docker exec tecnocable-tizen-emulator /home/tizen/sdk-final/tools/ide/bin/tizen run -s emulator-26101 -p TCGO000001.TecnocableGO
```

La API de desarrollo se configura en `tizen/.env.local` antes de compilar. Si cambia la IP de la máquina, actualiza `VITE_API_BASE_URL` y repite la compilación y el empaquetado.
El instalador del emulador rechaza archivos WGT con espacios en el nombre; por eso se copia con un nombre corto antes de instalar. Si una firma recién creada da `Certificate in signature is not valid yet`, reinicia el emulador para sincronizar su reloj. Si Tizen Studio rechaza la contraseña guardada del perfil, deja vacíos los atributos `password` de los dos certificados en su `profiles.xml` local y ejecuta el empaquetado en una terminal interactiva para introducir las claves allí.

## Backend y orígenes

El backend acepta `TIZEN_TV`. La variable `TV_ALLOWED_ORIGINS` admite una lista separada por comas de orígenes observados en Samsung; se suma a `WEBOS_ALLOWED_ORIGINS`. No pongas `*`. Antes de activar el origen empaquetado, mídelo desde la TV o el emulador. Los streams y recursos remotos requieren red disponible desde el televisor.

## Reproducción

AVPlay usa milisegundos internamente; la interfaz, progreso y API usan segundos. El motor se comparte de forma exclusiva entre player, tráiler directo y previews. Una TV Tizen 6.0 puede carecer de `disableAudioStream`; en ese caso se evita iniciar previews silenciados para impedir audio inesperado. Los tráilers de YouTube necesitan una URL directa autorizada para usar AVPlay.

El plano de video nativo, el recorte de tarjetas, los codecs y subtítulos requieren validación física por modelo. `npm run build` y los tests verifican código y bundle, pero no certifican esas capacidades.
