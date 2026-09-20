# Guía simple: usar Tecnocable en el emulador o en una TV real

Esta guía explica cómo cambiar entre el emulador Android y una TV Android real sin editar clases Kotlin ni tocar la base de datos.

La regla más importante es esta:

> El emulador y una TV real no viven en el mismo lugar de la red. Por eso cada uno usa una dirección distinta para llegar a tu laptop.

---

## 1. La idea con un ejemplo sencillo

Imagina que la laptop es una casa y Tecnocable tiene dos puertas:

```text
Laptop
│
├─ puerta 8088: API, catálogo, login, activación y portadas
│
└─ puerta 8081: archivos de video de Descargas
```

La app TV necesita conocer ambas puertas:

```text
TV / emulador
      │
      ├─ pide catálogo y crea la reproducción → puerto 8088
      │
      └─ descarga el MP4 o HLS para verlo     → puerto 8081
```

La base de datos, Redis y MinIO no se conectan desde la TV. Se quedan dentro de Docker en la laptop.

---

## 2. Por qué la TV no reproducía

El catálogo sí cargaba porque la TV alcanzaba correctamente:

```text
http://192.168.0.105:8088
```

Pero, al pulsar reproducir, el backend entregaba un video con esta dirección antigua:

```text
http://192.168.1.108:8081/MRLNAS02E01.mp4
```

La TV está en la red `192.168.0.x`, no en la antigua `192.168.1.x`. Esperaba 10 segundos intentando llegar a una puerta inexistente y Media3 mostraba un error de conexión.

La corrección no cambia los videos guardados ni reescribe la base de datos. Ahora, cada vez que se solicita una reproducción, el backend cambia la **dirección de salida** de una fuente local de puerto `8081` por la dirección actual de la laptop.

```text
URL guardada antigua                 URL que recibe la TV ahora
──────────────────────────────────   ──────────────────────────────────
192.168.1.108:8081/serie/E01.mp4  →  192.168.0.105:8081/serie/E01.mp4
```

La ruta y el nombre del archivo se conservan. Solo cambia la casa a la que la TV llama.

---

## 3. Las tres direcciones que debes entender

| Nombre | Qué hace | TV real | Emulador Android |
| --- | --- | --- | --- |
| `API_BASE_URL` | Catálogo, login y llamadas al API | `http://IP_DE_LAPTOP:8088/` | `http://10.0.2.2:8088/` |
| `LOCAL_MEDIA_PUBLIC_BASE_URL` | Dirección del MP4/HLS que entrega el backend | `http://IP_DE_LAPTOP:8081` | `http://10.0.2.2:8081` |
| `DEVICE_AUTH_VERIFICATION_URL` | Página que abre el QR en el celular | `http://IP_DE_LAPTOP:8088/activate` | Déjala con la IP de la laptop si el celular escanea el QR |

`10.0.2.2` es una dirección especial que solo entiende el emulador Android: significa “mi computadora anfitriona”. Una TV física no entiende `10.0.2.2`.

---

## 4. Dónde se corrigió la IP del video

Esta es la cadena completa, en orden:

```text
deploy/.env
    │ define LOCAL_MEDIA_PUBLIC_BASE_URL
    ▼
deploy/compose.yaml
    │ entrega esa variable al contenedor API
    ▼
backend/internal/platform/config/config.go
    │ la lee como Config.LocalMediaPublicBaseURL
    ▼
backend/cmd/api/main.go
    │ la entrega a la política de reproducción
    ▼
backend/internal/playback/adapters/source/resolver.go
    │ cambia solo URLs HTTP privadas que usan el puerto 8081
    ▼
respuesta POST /v1/playbacks
    │
    ▼
Media3 en la TV abre el video correcto
```

La parte que hace el cambio se llama `URLPolicy.PublicURL` dentro de `resolver.go`.

No tienes que editar esa clase para pasar de TV a emulador. Solo cambias una variable en `deploy/.env` y reinicias el API.

---

## 5. Cómo saber la IP actual de la laptop

La IP puede cambiar si reinicias el router, cambias de Wi‑Fi o DHCP asigna otra dirección.

Para ver las IP disponibles:

```bash
hostname -I
```

Si aparece más de una IP, usa este comando con la IP de tu TV para saber cuál debe usar la laptop:

```bash
ip route get 192.168.0.113
```

Busca la parte que dice `src`. Por ejemplo:

```text
192.168.0.113 dev wlp48s0 src 192.168.0.105
```

En ese ejemplo la IP correcta de la laptop es:

```text
192.168.0.105
```

En esta guía usaré `192.168.0.105` como ejemplo. Si un día tu comando muestra otra IP, reemplaza solamente esa parte.

---

## 6. Modo A: probar en una TV física

Usa este modo cuando la TV está conectada al mismo Wi‑Fi que la laptop.

### Paso 1: editar `deploy/.env`

Abre este archivo:

```text
deploy/.env
```

Busca o deja estas dos líneas usando la IP actual de la laptop:

```env
LOCAL_MEDIA_PUBLIC_BASE_URL=http://192.168.0.105:8081
DEVICE_AUTH_VERIFICATION_URL=http://192.168.0.105:8088/activate
```

No cambies `LOCAL_MEDIA_DIR`: esa variable solo dice dónde están físicamente tus videos en la laptop, por ejemplo `~/Descargas`.

### Paso 2: reiniciar el API

Desde la carpeta `deploy` ejecuta:

```bash
cd /home/zattoxsan/Documentos/Tecnocable/deploy
docker compose --env-file .env up -d --force-recreate api
```

Esto no borra catálogo, usuarios, portadas ni videos. Solo reinicia el servicio que entrega las URLs correctas.

Si además cambiaste código Go, usa esta variante que primero recompila el backend:

```bash
docker compose --env-file .env up -d --build --force-recreate api
```

### Paso 3: compilar el APK para TV

Desde la raíz del proyecto ejecuta:

```bash
cd /home/zattoxsan/Documentos/Tecnocable
./gradlew :app:assembleLanDebug -PTECNOCABLE_GO_LAN_API_BASE_URL=http://192.168.0.105:8088/
```

El APK se crea aquí:

```text
app/build/outputs/apk/lan/debug/app-lan-debug.apk
```

### Paso 4: instalarlo en la TV

Primero habilita **Depuración inalámbrica** en las opciones de desarrollador de la TV y acepta el mensaje de autorización cuando aparezca.

Luego, desde la laptop:

```bash
adb connect 192.168.0.113:5555
adb devices -l
```

Debes ver algo parecido a esto:

```text
192.168.0.113:5555  device
```

Después instala la app:

```bash
adb -s 192.168.0.113:5555 install -r app/build/outputs/apk/lan/debug/app-lan-debug.apk
```

`-r` significa actualizar: conserva los datos de la app en la TV.

Para abrirla desde la consola:

```bash
adb -s 192.168.0.113:5555 shell am start -W -n com.tecnocable.go/.MainActivity
```

---

## 7. Modo B: volver a probar en el emulador

Para el emulador, `10.0.2.2` reemplaza a la IP de la laptop. No pongas la IP de la TV.

### Paso 1: cambiar solo la URL pública del video

En `deploy/.env`, cambia esta línea:

```env
LOCAL_MEDIA_PUBLIC_BASE_URL=http://10.0.2.2:8081
```

Mantén esta línea con la IP LAN de la laptop si vas a escanear el QR desde un celular real:

```env
DEVICE_AUTH_VERIFICATION_URL=http://192.168.0.105:8088/activate
```

El QR se abre en el celular, no dentro del emulador. Por eso el celular necesita una dirección LAN real y no `10.0.2.2`.

### Paso 2: reiniciar solo el API

```bash
cd /home/zattoxsan/Documentos/Tecnocable/deploy
docker compose --env-file .env up -d --force-recreate api
```

### Paso 3: compilar para emulador

```bash
cd /home/zattoxsan/Documentos/Tecnocable
./gradlew :app:assembleLanDebug -PTECNOCABLE_GO_LAN_API_BASE_URL=http://10.0.2.2:8088/
```

### Paso 4: instalar en el emulador

Primero mira el nombre del emulador conectado:

```bash
adb devices -l
```

Normalmente se verá como `emulator-5554`. Instala con ese nombre:

```bash
adb -s emulator-5554 install -r app/build/outputs/apk/lan/debug/app-lan-debug.apk
adb -s emulator-5554 shell am start -W -n com.tecnocable.go/.MainActivity
```

Si tu emulador tiene otro nombre, reemplaza `emulator-5554` por el que mostró `adb devices -l`.

---

## 8. Resumen: qué cambiar según dónde pruebes

### Para TV real

```env
# deploy/.env
LOCAL_MEDIA_PUBLIC_BASE_URL=http://IP_DE_LAPTOP:8081
DEVICE_AUTH_VERIFICATION_URL=http://IP_DE_LAPTOP:8088/activate
```

```bash
./gradlew :app:assembleLanDebug -PTECNOCABLE_GO_LAN_API_BASE_URL=http://IP_DE_LAPTOP:8088/
```

### Para emulador

```env
# deploy/.env
LOCAL_MEDIA_PUBLIC_BASE_URL=http://10.0.2.2:8081
# El QR puede seguir usando IP_DE_LAPTOP para que el celular lo abra.
```

```bash
./gradlew :app:assembleLanDebug -PTECNOCABLE_GO_LAN_API_BASE_URL=http://10.0.2.2:8088/
```

Después de cualquier cambio en `.env`, siempre ejecuta:

```bash
cd deploy
docker compose --env-file .env up -d --force-recreate api
```

Después de cambiar `TECNOCABLE_GO_LAN_API_BASE_URL`, siempre vuelve a compilar e instalar el APK. Esa dirección queda escrita dentro del APK durante la compilación.

---

## 9. Qué no debes tocar

Para alternar entre emulador y TV **no edites**:

- `RemoteRepositoryModule.kt`
- `AndroidManifest.xml`
- `resolver.go`
- PostgreSQL ni tablas de fuentes
- las URLs guardadas de cada episodio
- `LOCAL_MEDIA_DIR`

Solo usa:

```text
deploy/.env
```

y el comando Gradle correcto para crear el APK del destino que estás probando.

---

## 10. Comprobar que todo está encendido antes de culpar a la app

Desde la laptop:

```bash
cd /home/zattoxsan/Documentos/Tecnocable/deploy
docker compose --env-file .env ps
```

Debe aparecer `api`, `nginx` y `local-media` como activos.

Comprueba que el API responde por la red:

```bash
curl -fsS http://192.168.0.105:8088/health/ready
```

El resultado esperado es:

```json
{"status":"ready"}
```

Si el catálogo no carga, revisa primero el puerto `8088` y la `API_BASE_URL` del APK.

Si el catálogo carga pero el video queda cargando unos 10 segundos, revisa primero `LOCAL_MEDIA_PUBLIC_BASE_URL` y que use el puerto `8081` correcto.

Si el QR no abre en el celular, revisa `DEVICE_AUTH_VERIFICATION_URL`. El celular debe estar en el mismo Wi‑Fi que la laptop.

---

## 11. Tabla de diagnóstico rápido

| Lo que ves | Qué significa normalmente | Qué revisar |
| --- | --- | --- |
| “No pudimos cargar los canales” | La app no alcanza el API | `TECNOCABLE_GO_LAN_API_BASE_URL`, Wi‑Fi, puerto 8088 |
| Catálogo carga, video demora 10 s y falla | La app alcanza el API, pero no llega al video | `LOCAL_MEDIA_PUBLIC_BASE_URL`, puerto 8081 |
| El QR abre una página que no existe | La dirección de activación está mal | `DEVICE_AUTH_VERIFICATION_URL` |
| El video abre pero no tiene imagen o audio | El archivo puede tener un códec no compatible | Revisar ese MP4 con `ffprobe`; no es un problema de IP |
| El video funcionaba ayer y hoy no | La IP de la laptop cambió | Repetir la sección 5 y actualizar `.env` |

---

## 12. Regla final para recordar

```text
TV real      = IP de la laptop, por ejemplo 192.168.0.105
Emulador     = 10.0.2.2
Videos       = puerto 8081
API / QR     = puerto 8088
```

Si recuerdas esas cinco líneas, podrás cambiar de TV a emulador sin tocar código.
