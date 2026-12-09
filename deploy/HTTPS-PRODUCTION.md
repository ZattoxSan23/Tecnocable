# HTTPS de la API

Estado actual: staging responde en http://192.168.6.39:8088. No hay dominio ni
certificado público configurados. Ser proveedor de Internet no implica tener una
ruta hacia esta IP privada. No exponer este puerto públicamente para enviar datos reales.

La configuración `nginx/nginx.production.conf` está preparada y probada para:

- TLS 1.2/1.3 en 443.
- Integración PHP por HTTPS; la misma ruta en HTTP devuelve 426.
- Redirección del resto de rutas HTTP a HTTPS.
- Certificado en `deploy/tls/fullchain.pem` y clave en `deploy/tls/privkey.pem`.

Para activar el servicio público faltan:

1. Confirmar el dominio/subdominio controlado por Tecnocable.
2. Configurar DNS y la ruta/firewall o proxy hasta el servidor.
3. Emitir un certificado válido para ese nombre, instalar su cadena completa y
   su clave privada y dejar automatizada la renovación.
4. Configurar TECNOCABLE_GO_HOST, las URLs públicas HTTPS y secretos exclusivos
   de producción, incluido un PHP_SYNC_SECRET nuevo entregado a Frank por privado.
5. Desplegar la configuración de producción y verificar desde la red de Frank
   `https://<dominio>/health/ready`, sin desactivar la validación TLS.

El nombre api.tecnocable.test y el certificado temporal usados en las pruebas no
son un dominio ni un certificado de producción. Se probaron en puertos de loopback
aislados y se retiró el contenedor al finalizar; no se sustituyó Nginx de staging.

Frank debe usar directamente la URL HTTPS definitiva y recalcular la firma sobre
el JSON exacto como hasta ahora. No cambian rutas, campos ni algoritmo HMAC.
