# Panel Admin Tecnocable GO

Interfaz **súper sencilla** para que cualquier persona (sin conocimientos técnicos) pueda subir:

- 🎬 Películas
- 📺 Series (con temporadas y episodios)
- 📡 Canales en vivo

## Cómo usarlo (fácil)

**Importante:** La web admin está AQUÍ (en esta carpeta `admin/`). No uses http://localhost:8088/admin/ (eso es un servicio viejo del compose).

1. Levanta el backend (en otra terminal):
   ```bash
   cd deploy
   docker compose --env-file .env up -d
   ```
   API disponible en http://localhost:8080

2. En la carpeta `admin`:
   ```bash
   npm install
   npm run dev
   ```
3. Abre http://localhost:5174
4. Entra con admin / tecnocable-admin (o credenciales bootstrap del backend).

El Vite proxy manda /v1 al backend en 8080.

## Flujo intuitivo

**Películas:**
- Botón grande "+ Agregar película"
- 3 pasos claros con botones "Siguiente"
- Pega el enlace del video, prueba con un clic, agrega poster
- "Guardar y publicar ahora"

**Series:**
- Asistente paso a paso para crear la serie
- "+ Agregar temporada" (automático el número)
- Para cada temporada:
  - "+ Episodio" (uno por uno)
  - O "📋 Pegar varios de una vez" → pega una lista como:
    ```
    1|El piloto|https://...video.m3u8
    2|El segundo|https://...
    ```
- Botón "Probar" en cada episodio
- Detección de intro incluida para quien la necesite

**Canales:**
- Solo 3 campos: nombre, logo (opcional), enlace del stream
- Botón probar
- Se publica al instante

## Tips para no técnicos
- Siempre usa el botón **▶ Probar** antes de guardar
- Los enlaces deben terminar en `.m3u8` (HLS) o `.mp4`
- Las imágenes deben ser URLs públicas (puedes subirlas a imgur, tu servidor, etc)
- Después de guardar marca "Publicar" si no está visible

## Configuración (avanzado)
- Levanta el backend Go (ver ../backend y deploy/compose.yaml)
- `VITE_API_BASE_URL` en `.env` si tu API no está en el mismo origen
- Proxy en vite.config.ts apunta a :8080 por defecto

El admin ahora usa el contrato real del servidor Go:
- Login: /v1/admin/auth/login
- Listas siempre {items: [...]}
- Usa publish / playback_url / category_id
- No expone URLs de streaming en listados por seguridad

¡Listo! Cualquier persona de la oficina puede subir contenido sin pedir ayuda al técnico. Publica y aparecerá (cuando el cliente remoto esté cableado).
