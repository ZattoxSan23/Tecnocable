# Audiencia y publicidad: implementación y verificación

Plan de referencia: `2026-09-25-publicidad-franjas-reproduccion-dashboard.md`.

## Entregado

- Audiencia autenticada por perfil y sesión; estados de reproducción/navegación, reloj monotónico, deduplicación de secuencias, crédito limitado y unión entre dispositivos.
- Presencia con caducidad de 90 segundos, muestras por minuto y sección **Audiencia y consumo** independiente. Resumen de perfiles actuales, pico observado y horas vistas de hoy en dashboard.
- Histórico por hora de Perú, mapa de calor, secciones, contenidos, únicos deduplicados, comparación de horas completas, CSV, rangos personalizados y copias de reportes con fecha de corte (hasta 20 por usuario en este navegador; exportables a JSON).
- Análisis descriptivo con muestra y cobertura. Rango histórico de demanda cuando existen al menos cuatro semanas comparables; datos insuficientes se muestran explícitamente.
- Pedidos por participación horaria, impresiones y perfiles únicos; inventario de cuatro participaciones, reserva/liberación atómica, exclusividad y contadores de cuota autoritativos en PostgreSQL.
- Ritmo inmediato o distribuido, fechas, precio acordado, topes por perfil, estados, resultados, reservas inciertas y extras sin cobro.
- Frecuencia global versionada de 1/2/3/4 horas por perfil, mínimo una hora acreditada, gracia de entrada, una oportunidad por ciclo y pausa global. El endpoint antiguo ya no entrega anuncios de reproducción.
- Renovación de sesión cliente ante vencimiento del token: endpoint de refresh y autenticador Android con reintento único, sin transferir permisos PIN antiguos. Necesario para reproducción y publicidad por encima de los 15 minutos del token de acceso.
- Recuperación del PIN de perfil vencido durante reproducción: solicita nuevamente el PIN y conserva la posición local de la película aunque falle el guardado remoto; libera únicamente sesiones propias. Confirmación/finalización de evidencia pendiente conserva control de propiedad y no exige reutilizar un permiso PIN vencido.
- Android TV: precarga, autorización breve del servidor, confirmación tras dos segundos de visibilidad, finalización al interrumpirse y cola durable separada por cuenta/perfil. Los rechazos permanentes se apartan para no atascar la cola.
- Evidencia comercial idempotente y auditoría de cambios; permisos administrativos diferenciados entre lectura, gestión comercial y configuración/conciliación.
- Retención: 90 días de detalle por perfil y 24 meses de agregados anónimos, con reparto por inicio de sesión principal y consultas históricas de únicos nulos cuando no son medibles.
- Migraciones 34–36 y contrato en `backend/api/audience-advertising.md`.

## Verificaciones realizadas

- Backend completo: `go test ./...` aprobado.
- PostgreSQL aislado: concurrencia por último cupo y cuarta participación, umbral 3599/3600 segundos, exclusividad, idempotencia, evidencia imposible, límite entre horas y edición de una meta ya cumplida.
- Ráfaga de 4000 perfiles: 4000 señales válidas, 120000 segundos acreditados, ~565 señales/s y p95 ~130 ms en este equipo.
- Ráfaga de 8000 perfiles: 8000 señales válidas, 240000 segundos acreditados, ~579 señales/s y p95 ~127 ms. Son pruebas de almacenamiento con 40 trabajadores, no una certificación de capacidad HTTP sostenida ni de latencia del autorizador.
- Android: `:app:testLanDebugUnitTest` y `:app:assembleLanDebug` aprobados. APK instalada en `emulator-5554`, API `http://10.0.2.2:8088/`.
- Verificación final de renovación: pruebas de refresh, reintento sin permisos antiguos, fallo transitorio y recuperación con PIN/posición local aprobadas. En el emulador se recuperó la navegación con la cuenta existente tras vencer el token, sin repetir la vinculación.
- Emulador: vinculación de cuenta de desarrollo, navegación y reproducción; señales PLAYING/STOPPED recibidas y 30,9 segundos reales acreditados. La pantalla segura existente impide capturar el video; no se deshabilitó.
- Web: compilación aprobada y pruebas nuevas de métricas aprobadas. Chromium comprobó las pantallas de audiencia, horarios, contenidos, pedidos, calendario, resultados y política sin excepciones ni desbordamiento horizontal a 1440 px.
- Sin autenticación, audiencia administrativa y solicitud de anuncios responden 401.
- La suite web completa: 106 pruebas aprobadas de 108; conserva dos fallos previos en pruebas de texto de `ProfileTemplates`, ajenos a estos módulos.

## Precisiones operativas

- “Televidentes” representa perfiles reproduciendo, no personas físicas verificadas. La vista del anuncio depende de evidencia del cliente autenticado y no certifica atención humana.
- Tiempo y frecuencia tienen precisión de heartbeat; pausas/buffering no acreditan tiempo. Un intervalo al cambiar de estado puede descartarse conservadoramente.
- Presencia se mantiene en PostgreSQL con caducidad, junto al contador durable; no necesita Redis para conservar cuotas comerciales.
- Los reportes almacenados en navegador son copias locales, no un archivo compartido entre administradores.
- La previsión visible es de consumo histórico. No promete inventario publicitario futuro, fechas garantizadas de entrega, tarifas automáticas ni compensaciones automáticas.
- La activación comercial requiere campañas publicadas y pedidos explícitos; campañas antiguas no se convierten automáticamente en contratos pagados.
- La configuración ofrece las opciones comerciales y de frecuencia descritas. Los invariantes de medición (2 segundos, 50 %, cuatro participaciones y mínimo una hora) permanecen protegidos.

No se hicieron commits ni se descartaron cambios preexistentes del espacio de trabajo.
