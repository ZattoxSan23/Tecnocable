# Product

## Register

product

## Platform

android

## Users

Clientes autorizados de Tecnocable que consumen televisión desde Android TV o Google TV usando un control remoto. La tarea principal es entrar con sus credenciales, encontrar rápidamente un canal y comenzar a reproducirlo desde varios metros de distancia.

## Product Purpose

Tecnocable GO será el cliente comercial de streaming de Tecnocable. En el primer milestone debe demostrar el recorrido Splash, login mock, catálogo por categorías y reproducción HLS mock en un emulador Android TV, manteniendo límites claros para sustituir los adaptadores mock por la futura API de Tecnocable GO sin reescribir la UI.

## Confirmed Business Rules

- No existen cuentas comerciales independientes de Tecnocable GO. El sistema actual de Tecnocable conserva la identidad y contraseña comercial del cliente.
- Android se comunica exclusivamente con Tecnocable GO API. La integración con el sistema PHP ocurre detrás de una API interna dedicada.
- Todos los clientes autorizados reciben el mismo servicio; el plan determina el máximo de reproducciones simultáneas y el backend aplica ese límite.
- Live TV usa HLS `.m3u8`. VOD es un dominio separado con películas, series, temporadas y episodios, independientemente de que el archivo físico sea MP4 o AVI.
- El backend autoriza todo playback y conserva la sesión de reproducción. Ocultar contenido en Android nunca constituye una medida de seguridad.
- Un perfil KIDS nunca recibe contenido adulto. Un perfil ADULT requiere un grant temporal validado por backend para acceder a contenido +18.
- Las aplicaciones cliente nunca consultan directamente IMDb ni otro proveedor de metadata.

## Positioning

Acceso directo, confiable y TV-first al contenido autorizado por Tecnocable, sin exponer a la aplicación los sistemas internos ni las decisiones de infraestructura de streaming.

## Brand Personality

Sobria, clara y confiable. La interfaz debe sentirse moderna y rápida, con jerarquía legible a distancia y una identidad propia que no copie interfaces de terceros.

## Anti-references

No debe parecer una aplicación móvil ampliada, un panel administrativo, una copia de Netflix o Emby, ni una interfaz recargada con animaciones, texto, brillos o tarjetas decorativas innecesarias.

## Design Principles

- El foco siempre comunica dónde actuará el siguiente OK del control remoto.
- El contenido y la reproducción tienen prioridad sobre la decoración.
- Las decisiones de autorización, planes y streaming pertenecen al backend; la app representa sus resultados.
- Los estados de carga, vacío y error son explícitos, recuperables y comprensibles.
- La primera versión mantiene límites sustituibles sin introducir capas o módulos sin comportamiento real.

## Accessibility & Inclusion

Operación completa con D-pad, OK, Back y teclado en pantalla; foco de alto contraste; tipografía legible desde varios metros; objetivos interactivos amplios; estados no dependientes solo del color; compatibilidad con reducción de animaciones y servicios de accesibilidad de Android.
