# Preparación de clientes TV para la API pública

Dominio propuesto para la API Go de Tecnocable GO: `https://vodtc.tecnocablegestion.com/`. Es distinto de la API PHP de Frank; las credenciales del servidor PHP nunca se empaquetan en los clientes.

## Puerta de red antes del envío a tiendas

Desde una red externa, comprobar `https://vodtc.tecnocablegestion.com/health/ready`: debe conectar con certificado TLS válido y responder HTTP 200. Verificar `/activate`, el login de prueba y la reproducción en hardware con una cuenta de pruebas. Resolver DNS por sí solo no prueba que el proxy, 443, certificado o backend funcionen. No publicar mientras falle esta puerta.

## Builds LG y Samsung

La variable pública `VITE_API_BASE_URL` se proporciona en el entorno del proceso de build (sin token ni secreto). Para generar builds con el dominio propuesto:

    VITE_API_BASE_URL=https://vodtc.tecnocablegestion.com/ npm run build:tv

Los builds `production` ahora rechazan HTTP, IPs, localhost, dominios de ejemplo, rutas, consultas y credenciales en esa variable. Tizen además exige `VITE_TIZEN_ALLOWED_ORIGINS` explícita con los orígenes exactos de API y medios; no se usa `origin="*"`. El build solo valida formato: no prueba conectividad ni aprobación de tienda. Para pruebas LAN se usa el modo `lan`; no enviar ese paquete a tienda. Generar los paquetes finales solo después de verificar HTTPS y hacer QA en LG y Samsung físicos.

## Android TV

Para `prodRelease` se debe proporcionar `TECNOCABLE_GO_API_BASE_URL` explícita con la misma URL pública HTTPS. Configurar firma de release y construir un AAB para Play Console; el APK de staging no sirve para publicación. No incrustar credenciales del sistema PHP.

En Windows PowerShell, la compilación de LG/Samsung se configura en la sesión, sin guardar secretos en el código:

    $env:VITE_API_BASE_URL = 'https://<dominio-publico-del-api>/'
    npm run build:tv

Android exige URL pública y keystore de publicación antes de generar `bundleProdRelease`. Define `TECNOCABLE_GO_API_BASE_URL`, `TECNOCABLE_GO_SIGNING_STORE_FILE`, `TECNOCABLE_GO_SIGNING_STORE_PASSWORD`, `TECNOCABLE_GO_SIGNING_KEY_ALIAS` y `TECNOCABLE_GO_SIGNING_KEY_PASSWORD` como variables protegidas del entorno de build. El servidor LAN `192.168.6.39:8088` no sirve como API de producción. No guardes las contraseñas en Git ni las compartas por chat. Incrementa `versionCode` en cada actualización después de la primera carga.

## Estado de publicación (23-11-2026)

La configuración de producción falla de forma explícita si falta una URL HTTPS pública o, para Android, la firma de tienda. Es una barrera para no crear por accidente una versión de producción apuntando a staging; no confirma que el dominio exista, que el API responda desde Internet, ni que haya pasado QA.

**Todavía no está lista para enviar a ninguna tienda.** Antes de marcar una plataforma como lista, cierra y registra estas puertas:

- [ ] DNS, HTTPS/TLS y `/health/ready` del dominio público pasan desde una red externa; login, perfiles, catálogo, PIN, logout y reproducción pasan usando cuentas de prueba.
- [ ] Legal confirma por escrito derechos, territorios y ventanas de cada película, serie, episodio, música, imagen y tráiler. “Dominio público” o estar alojado en Internet Archive no es evidencia suficiente por sí solo; retira cualquier título sin cadena de derechos documentada.
- [ ] Publica una política de privacidad y términos accesibles por URL pública. Documenta datos de cuenta, analítica/anuncios, retención, contacto de soporte y eliminación de cuenta/datos según corresponda. Completa las declaraciones de privacidad y contenido de cada tienda con el comportamiento real.
- [ ] Revisa branding, nombre, iconos, banners, capturas, descripción, clasificación por edades, países, soporte y credenciales de revisión. No incluyas números de cuenta, contraseñas o PIN de clientes reales.
- [ ] Samsung: acceso de socio/Seller Office, Tizen Studio y certificado de distribución; ejecutar pretest oficial, corregir fallos y completar certificación.
- [ ] LG: Seller Lounge; probar en TVs LG físicas de los años/modelos objetivo; adjuntar IPK, escenario UX y la versión vigente del self-checklist con resultados reales; completar QA de LG.
- [ ] Android TV: firmar y subir AAB en Play Console, declarar compatibilidad con Android TV, revisar 64 bits y páginas de memoria de 16 KB, completar ficha/privacidad y superar la revisión de calidad de Google Play.
- [ ] Registrar modelos, versiones de firmware, resultados, artefactos y SHA-256. Las listas físicas detalladas están en `samsung-tizen/release-checklist.md` y `lg-webos/release-checklist.md`; falta añadir una matriz equivalente para Android TV.

Las pruebas locales de compilación o un envío directo a una API no sustituyen la certificación de Samsung/LG ni la revisión de Play. La aprobación la decide cada tienda después de recibir el paquete final.

## PIN 18+ por WhatsApp

Los tres clientes llaman al backend Go para generar PIN. Existe un adaptador de WhatsApp para `POST /api_wt_new_tc_v2/enviar_pin_whatsapp.php` con JSON `pin` e `id_user`, timestamp, nonce y firma HMAC-SHA256 sobre los bytes exactos del JSON. El destinatario se deriva del `customer_ref` autenticado; el adaptador exige un ID numérico y no fija ningún ID de demo. El backend solo lo activa cuando `TC_WHATSAPP_ENABLED=true`, con `TC_API_BASE` (base HTTPS hasta `/api_wt_new_tc_v2`), `TC_API_TOKEN`, `TC_API_SECRET` y `TC_API_SIGN_HOSTS` configurados exclusivamente en el servidor. El token y el secreto compartidos en el chat deben rotarse antes de activarlo. Nunca configurarlos en el cliente TV.

El usuario corrigió la longitud del PIN 18+ a **seis dígitos**, en línea con el curl de Frank. El backend genera seis dígitos con muestreo sin sesgo y el adaptador rechaza cualquier otra longitud; los clientes LG/Samsung y Android TV admiten seis para 18+. PIN 18+ anteriores de cuatro dígitos siguen siendo válidos para verificar o cambiar, pero los nuevos requieren seis. Los PIN de entrada de perfil y el PIN parental heredado de cuenta permanecen en cuatro. **No activar el envío** hasta rotar las credenciales, confirmar la correspondencia `customer_ref` ↔ `id_user`, la firma de la ruta en el proveedor y el estado de aprobación de la plantilla. No enviar códigos reales sin autorización. El curl compartido omite `/` al concatenar `URL_BASE` y `RUTA`; el adaptador forma la ruta HTTPS completa correctamente. Ni la respuesta de un mock ni `estado=1` prueban recepción en el móvil.
